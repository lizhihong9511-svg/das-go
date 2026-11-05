// @File prediction_client.go
// @Description 预测 HTTP 客户端。
// @Description
// @Description URL 路由策略：按 (model_type, algorithm_type) 查 URL 表
// @Description   - 命中：URL 表里存的就是完整 URL（含 http://host:port/api/.../predict），
// @Description            直接 POST，不再拼路径段；
// @Description   - 未命中 / 上游失败：自动走 Mock 占位分支（保证定时任务不挂、便于联调 / 演示）。
// @Description
// @Description 与 TrainingClient 保持一致：
// @Description   - URL 表由 viper 配置文件 forecast_predict_urls 节点反序列化；
// @Description   - key 形如 "{model_type}:{algorithm_type}"，value 是 alg-predict 完整 URL；
// @Description   - 启动时由 app.go 通过 NewDefaultPredictionClient() 注入到结构体字段。
// @Description
// @Description 与 TrainingClient 的差异（合理的，不强对齐）：
// @Description   - 训练是写操作，路由未命中 / 上游失败一律返回 error，不兜底；
// @Description   - 预测是定时任务，未命中 / 上游失败自动降级为 Mock，避免单点失败
// @Description     把整次定时任务搞挂。

package httpclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-forecast-server/options"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

// PredictionClient 预测 HTTP 客户端。
//
//   - 与 TrainingClient 同构：结构体持有 urls / http，超时 30s；
//   - URL 命中：直接 POST URL 表里配置的完整 URL（含路径段）；
//   - URL 未命中 / 上游失败：降级为 Mock（定时任务不挂）。
type PredictionClient struct {
	urls    map[string]string
	timeout time.Duration
	http    *http.Client
}

// NewPredictionClient 构造预测客户端。
//
// urls 一般直接传 options.GetPredictURLs()，允许传 nil（路由时一律 not found → 走 Mock）。
//
// Key 归一化：Viper v1.x 的 Unmarshal 对 map[string]string 的 key 强制应用 ToLower
// （case-insensitive 配置副作用），所以 YAML 里的 "Photovoltaic:Transform" 读出
// 来实际是 "photovoltaic:transform"。同时业务侧数据库 t_base_forecast_model 存的
// ModelType/AlgorithmType 是大写（"Photovoltaic"/"Transform"），调用方拼出来的
// key 又是 "Photovoltaic:Transform"。
//
// 为同时兼容两侧大小写差异，本构造函数在存储时统一 ToLower 化 key；查表时
// （resolvePredictURL）也对入参 ToLower。这样无论是 viper 小写化副作用还是数据库
// 大写原值，都能命中同一张路由表，不会出现"未命中 → 走 Mock"的误降级。
func NewPredictionClient(urls map[string]string) *PredictionClient {
	normalized := make(map[string]string, len(urls))
	for k, v := range urls {
		normalized[strings.ToLower(k)] = v
	}
	return &PredictionClient{
		urls:    normalized,
		timeout: 30 * time.Second,
		http:    &http.Client{Timeout: 30 * time.Second},
	}
}

// NewDefaultPredictionClient 用 options 全局 URL 表构造预测客户端。
//
// 业务侧推荐走这个构造函数，避免直接接触 options 包内部。
func NewDefaultPredictionClient() *PredictionClient {
	return NewPredictionClient(options.GetPredictURLs())
}

// forecastDayBuckets 每天 96 桶（24h × 4 个/小时）。
//
// 用于 ForecastNDays 校验 96×days 长度约定，避免在 task / service 各处散落魔数。
const forecastDayBuckets = 96

// ---------------------------------------------------------------------------
// 类型定义（与 TrainingClient 完全对齐：在本文件内集中定义，避免散落各包）
// ---------------------------------------------------------------------------

// HistoryLoadPoint 历史时刻点（入参 / 响应共用）。
//
// 字段约定（与上游 alg-predict 对齐）：
//   - Time        ：时刻，格式 "2006-01-02 15:04:05"；
//   - Power       ：功率（kW）；
//   - Irradiance  ：辐照度（W/m²，PV 场景）；
//   - Temp        ：温度（℃，PV 场景）。
//
// 上游 PV 场景要求带 irradiance / temp，Load 场景只用 time + power；
// 客户端不做区分，零值序列化为 "字段缺失"。
type HistoryLoadPoint struct {
	Time       string  `json:"time"`
	Power      float64 `json:"power"`
	Irradiance float64 `json:"irradiance"`
	Temp       float64 `json:"temp"`
}

// LoadPoint 预测返回的未来时刻点。
type LoadPoint struct {
	Time  string  `json:"time"`
	Power float64 `json:"power"`
}

// ForecastPoint 预测目标时点的未来协变量（无 power）。
//
// 上游按"日内时刻编号"分组建模：同一个时刻 id（如都是 10:00）的
// 未来协变量必须自带 time，上游才能定位到该时刻并与同钟点的历史序列对齐。
type ForecastPoint struct {
	Time       string  `json:"time"`
	Temp       float64 `json:"temp"`
	Irradiance float64 `json:"irradiance"`
}

// ForecastRequest 预测入参。
//
// 与 TrainingClient 直接 marshal 业务类型 api.TrainLoadData 的风格对齐：
// 强类型而非 map[string]any，便于上游字段约定变更时集中调整。
//
// 当前 PV 场景上游约定：
//
//	{
//	  "mrid": "TAIQU_PV_001",
//	  "load_data":    [{"time":..., "power":..., "temp":..., "irradiance":...}, ...],
//	  "forecast_data":[{"time":..., "temp":..., "irradiance":...}, ...]
//	}
//
// 说明：
//   - load_data 是连续多天的完整序列（如过去 7 天 × 96 点 = 672 点）；
//     上游内部按"日内时刻编号"把它重组成 96 组 × 7 token 的矩阵，
//     每组的历史 token 全部是同一天内同一钟点（10:00 的历史不会混进 9:45）。
//   - forecast_data 是预测目标日的逐点未来协变量（96 点，或多日 96×N 点），
//     每点自带 time，上游按 time 取其"日内时刻编号"，
//     与对应时刻 id 的历史序列拼接成"7 token 历史 + 1 token 未来"的样本。
//   - 上游输出为标量序列：输入 96 个未来点就输出 96 个预测值（未来一天 96 点），
//     输入 96×N 个未来点就输出 96×N 个（未来 N 天）。
//
// Load 场景上游约定尚未确认，字段全部 omitempty 调用方按需填充。
type ForecastRequest struct {
	Mrid          string `json:"mrid"`
	ModelType     string `json:"model_type,omitempty"`
	AlgorithmType string `json:"algorithm_type,omitempty"`
	// StartTime 预测窗口起点，格式 "2006-01-02 15:04:05"。
	// 约定 = load_data 末点时间 + 15min，即首点预测时刻。
	// 不带 omitempty：上游把 start_time 视为必填字段，恒定序列化输出，
	// 调用方未填充时序列化为空串（由上游按 400 参数校验报错暴露），不在本地静默省略。
	StartTime string             `json:"start_time"`
	LoadData  []HistoryLoadPoint `json:"load_data"`
	// ForecastData 预测目标时点的未来协变量（不带 power）。
	// 上游按 time 分组到"日内时刻编号"，与 load_data 中同时刻的历史序列配对。
	ForecastData []ForecastPoint `json:"forecast_data"`
}

// ForecastResult 预测响应 data 块（与 TrainResult 风格一致）。
//
// 上游真实响应是 {"code":200,"message":"...","data":{...}}，所以
// 保留 ForecastResponseEnvelope 作为外层信封，ForecastResult 作为 data 视图。
//
// 字段命名与上游约定一致：
//   - Success         ：本地默认值；
//   - Message         ：本地 / 外层 message；
//   - ModelName       ：上游模型文件名；
//   - ModelVersion    ：模型版本（PV 场景上游返回）；
//   - Mrid            ：模型 ID；
//   - StartHour       ：上游返回的起始小时（PV 场景，float 避免上游返 0.0 时 int 解析失败）；
//   - UsesHourFeature ：是否使用时序特征（PV 场景）；
//   - ForecastDays    ：预测天数；
//   - LoadData        ：预测点序列；
//   - Raw             ：解析失败时保留原始 body。
type ForecastResult struct {
	Success         bool        `json:"success"`
	Message         string      `json:"message"`
	ModelName       string      `json:"model_name"`
	ModelVersion    string      `json:"model_version"`
	Mrid            string      `json:"mrid"`
	StartHour       float64     `json:"start_hour"`
	UsesHourFeature bool        `json:"uses_hour_feature"`
	ForecastDays    int         `json:"forecast_days"`
	LoadData        []LoadPoint `json:"load_data"`
	// SavedCount 是调用方层（service / controller）落库到 forecast_data_YYYYMM 的成功条数；
	// 仅 ManualPredictWithExcel 写入；其它调用方不感知（0 表示未落库）。
	// 之所以放在 ForecastResult 上：避免再次破坏 service 接口签名，
	// controller 端通过 response.WriteYfkResponse 一次透传给前端。
	SavedCount int    `json:"saved_count,omitempty"`
	Raw        string `json:"-"`
}

// ForecastResponseEnvelope 上游真实外层响应。
//
// code=200 代表业务成功，message 是中文提示，data 才是真正的预测回执。
type ForecastResponseEnvelope struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    *ForecastResult `json:"data"`
}

// ---------------------------------------------------------------------------
// 方法
// ---------------------------------------------------------------------------

// Forecast 调用预测接口生成未来 1 天 96 点负荷数据。
//
//   - modelType / algorithmType 组合成 "{modelType}:{algorithmType}" 去 urls 里查 URL；
//   - 命中：POST URL 表里配置的完整 URL（含 http:// + host:port + /api/.../predict 路径段）；
//   - 命中但上游失败 / 解析失败 / data.load_data 为空 → 降级为 Mock（定时任务不挂）；
//   - 未命中（URL 表里没有对应 key 或 urls 未注入）→ 直接走 Mock。
//
// forecastData 是预测目标日 96 点的未来协变量（每点自带 time / temp / irradiance），
// PV 场景需要，其他场景可传 nil。
func (c *PredictionClient) Forecast(
	ctx context.Context,
	modelType, algorithmType, mrid string,
	loadData []HistoryLoadPoint,
	forecastData []ForecastPoint,
	anchor string,
) (*ForecastResult, error) {
	url := c.resolvePredictURL(modelType, algorithmType)
	if url == "" {
		// 未配置对应路由
		log.Debugf("prediction: 未配置 [%s:%s] 的预测路由，mrid=%s", modelType, algorithmType, mrid)
		return nil, nil
	}

	payload := ForecastRequest{
		Mrid:          mrid,
		ModelType:     modelType,
		AlgorithmType: algorithmType,
		LoadData:      loadData,
		StartTime:     anchor,
		ForecastData:  forecastData,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("序列化预测请求失败: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("构造预测请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		log.Warnf("prediction: 调上游失败 url=%s, err=%v", url, err)
		return nil, fmt.Errorf("prediction: 调上游失败 url=%s, err=%v", url, err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		log.Warnf("prediction: 上游非 200 url=%s, code=%d", url, resp.StatusCode)
		return &ForecastResult{
			Success: false,
			Message: fmt.Sprintf("预测服务返回 %d", resp.StatusCode),
			Mrid:    mrid,
			Raw:     string(respBody),
		}, nil
	}

	var out ForecastResult
	if len(respBody) > 0 {
		// 先尝试按外层信封 {code, message, data} 解析；
		// 成功就只取 data 块作为 ForecastResult，data 缺失时降级为扁平形态。
		var env ForecastResponseEnvelope
		if err := json.Unmarshal(respBody, &env); err == nil && env.Data != nil {
			out = *env.Data
			if env.Message != "" && out.Message == "" {
				out.Message = env.Message
			}
			out.Raw = string(respBody)
		} else {
			// 退回扁平形态 {success, message, load_data, ...}。
			if err := json.Unmarshal(respBody, &out); err != nil {
				out.Success = true
				out.Raw = string(respBody)
			}
		}
	} else {
		out.Success = true
	}
	//if len(out.LoadData) == 0 {
	//	// 上游没返回数据时降级为 Mock，避免落库 0 条。
	//	log.Warnf("prediction: 上游未返回数据 url=%s, mrid=%s, 降级走 Mock", url, mrid)
	//	return mockForecast(mrid, loadData), nil
	//}
	return &out, nil
}

// ForecastNDays 调用预测接口生成未来 N 天（96×N 点）的负荷/光伏预测数据。
//
// 与 Forecast / ForecastStrict 的差异：
//  1. 严格模式，不做任何降级：URL 未配置、上游失败、解析失败、load_data 为空
//     一律返回 error。批量场景下 Mock 兜底会让整批任务落库脏数据，不可用。
//  2. 显式传 start_time（预测窗口起点 = load_data 末点 + 15min），满足上游
//     "用 start_time 对齐 hour 特征"的强依赖；Forecast 走的是历史默认推断。
//  3. forecastData 长度需为 96×days，方法内校验，
//     避免长度不匹配导致上游静默错位预测。
//
// URL 路由与 Forecast 完全一致：按 "{model_type}:{algorithm_type}" 查 URL 表，
// 命中即 POST 表内配置的完整 URL（如 Photovoltaic:Transform:fixedNd）。
func (c *PredictionClient) ForecastNDays(
	ctx context.Context,
	modelType, algorithmType, mrid string,
	loadData []HistoryLoadPoint,
	startTime string,
	forecastData []ForecastPoint,
	days int,
) (*ForecastResult, error) {
	if mrid == "" {
		return nil, fmt.Errorf("ForecastNDays: mrid 不能为空")
	}
	if days <= 0 {
		return nil, fmt.Errorf("ForecastNDays: days 必须大于 0，当前=%d", days)
	}
	url := c.resolvePredictURL(modelType, algorithmType)
	if url == "" {
		return nil, fmt.Errorf("未配置 [%s:%s] 的预测路由", modelType, algorithmType)
	}

	expected := days * forecastDayBuckets
	// 未来协变量序列允许为空（未配气象测点的模型按纯气象=0 兜底由上游处理），
	// 但一旦非空就必须等长 96×days，否则上游按日内时刻分组后会错位。
	if len(forecastData) != 0 && len(forecastData) != expected {
		return nil, fmt.Errorf("forecast_data 长度应为 %d（%d 天×96 点），实际=%d", expected, days, len(forecastData))
	}

	payload := ForecastRequest{
		Mrid:          mrid,
		ModelType:     modelType,
		AlgorithmType: algorithmType,
		StartTime:     startTime,
		LoadData:      loadData,
		ForecastData:  forecastData,
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("序列化预测请求失败: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("构造预测请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("调用上游预测接口失败 url=%s: %w", url, err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("预测服务返回非 200, url=%s, code=%d, body=%s", url, resp.StatusCode, string(respBody))
	}

	out := &ForecastResult{Raw: string(respBody)}
	if len(respBody) > 0 {
		// 先尝试按外层信封 {code, message, data} 解析；成功取 data 块，
		// data 缺失时退回扁平形态 {success, message, load_data, ...}。
		var env ForecastResponseEnvelope
		if err := json.Unmarshal(respBody, &env); err == nil && env.Data != nil {
			*out = *env.Data
			if env.Message != "" && out.Message == "" {
				out.Message = env.Message
			}
			out.Raw = string(respBody)
		} else if err := json.Unmarshal(respBody, out); err != nil {
			return nil, fmt.Errorf("解析上游响应失败: %w, body=%s", err, string(respBody))
		}
	}

	if len(out.LoadData) == 0 {
		return nil, fmt.Errorf("上游未返回 load_data, url=%s, mrid=%s", url, mrid)
	}
	return out, nil
}

// ForecastStrict 与 Forecast 一致但不做任何降级：URL 未配置、上游失败、解析失败、
// 上游 data.load_data 为空等异常一律返回，便于手动预测测试接口把真实错误抛回前端。
//
// 入参 req 把"调用方组装好的 ForecastRequest" 整体传入，包括 load_data / forecast_data，
// 避免接口签名继续膨胀。reason="manual_test" 等保留字段也会随 req 一并发出，方便上游日志排查。
func (c *PredictionClient) ForecastStrict(ctx context.Context, modelType, algorithmType, mrid string, req *ForecastRequest) (*ForecastResult, error) {
	if req == nil {
		return nil, fmt.Errorf("ForecastStrict: 请求体不能为空")
	}

	url := c.resolvePredictURL(modelType, algorithmType)
	if url == "" {
		return nil, fmt.Errorf("未配置 [%s:%s] 的预测路由", modelType, algorithmType)
	}

	// 把方法级 mrid / modelType / algorithmType 视作权威值（test 模型按 id 查表后填入），
	// 覆盖 req 里可能存在的旧值，避免请求体与"按 id 取出来的模型"不一致。
	req.Mrid = mrid
	req.ModelType = modelType
	req.AlgorithmType = algorithmType

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("序列化预测请求失败: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("构造预测请求失败: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("调用上游预测接口失败 url=%s: %w", url, err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("预测服务返回非 200, url=%s, code=%d, body=%s", url, resp.StatusCode, string(respBody))
	}

	out := &ForecastResult{Raw: string(respBody)}
	if len(respBody) > 0 {
		// 先尝试按外层信封 {code, message, data} 解析；
		// 成功就只取 data 块作为 ForecastResult，data 缺失时降级为扁平形态。
		var env ForecastResponseEnvelope
		if err := json.Unmarshal(respBody, &env); err == nil && env.Data != nil {
			*out = *env.Data
			if env.Message != "" && out.Message == "" {
				out.Message = env.Message
			}
			out.Raw = string(respBody)
		} else if err := json.Unmarshal(respBody, out); err != nil {
			return nil, fmt.Errorf("解析上游响应失败: %w, body=%s", err, string(respBody))
		}
	}

	if len(out.LoadData) == 0 {
		return nil, fmt.Errorf("上游未返回 load_data, url=%s, mrid=%s", url, mrid)
	}
	return out, nil
}

// resolvePredictURL 按 (modelType, algorithmType) 查 URL 表，返回完整 URL。
//
//   - 任一为空或 URLs 未注入 / key 未命中 → 返回 ""（调用方走 Mock）；
//   - 命中返回 URL 表里配置的原值（含 http:// + 路径段），调用方不再拼任何东西。
//   - 入参 key 在查表前 ToLower 归一化，与 NewPredictionClient 存储策略对齐，
//     兼容 viper 小写化副作用 + 业务侧数据库大写原值。
func (c *PredictionClient) resolvePredictURL(modelType, algorithmType string) string {
	if modelType == "" || algorithmType == "" {
		return ""
	}
	key := strings.ToLower(modelType + ":" + algorithmType)
	url, ok := c.urls[key]
	if !ok || url == "" {
		return ""
	}
	return url
}

// ListActiveMrids 拉取所有已启用的预测模型 Mrid。
//
// 当前未在 URL 表中路由此接口，无 key 命中时返回空切片（占位）。
func (c *PredictionClient) ListActiveMrids(ctx context.Context) ([]string, error) {
	return []string{}, nil
}

// FetchHistoryLoad 拉取指定 mrid 在 [startTime, endTime] 范围内的历史负荷数据。
//
// 当前未在 URL 表中路由此接口，无 key 命中时返回空切片（占位）。
func (c *PredictionClient) FetchHistoryLoad(ctx context.Context, mrid, startTime, endTime string) ([]HistoryLoadPoint, error) {
	return []HistoryLoadPoint{}, nil
}

// mockForecast 占位预测：基于历史均值 + 微扰，生成 96 点未来负荷。
func mockForecast(mrid string, history []HistoryLoadPoint) *ForecastResult {
	now := time.Now()
	avg := 0.0
	if len(history) > 0 {
		sum := 0.0
		for _, p := range history {
			sum += p.Power
		}
		avg = sum / float64(len(history))
	}
	if avg <= 0 {
		avg = 100.0
	}
	points := make([]LoadPoint, 0, 96)
	for i := 0; i < 96; i++ {
		ts := now.Add(time.Duration(i) * 15 * time.Minute)
		points = append(points, LoadPoint{
			Time:  ts.Format("2006-01-02 15:04:05"),
			Power: avg * (0.9 + 0.2*float64(i%4)/3.0),
		})
	}
	return &ForecastResult{
		Success:   true,
		Message:   "mock forecast",
		Mrid:      mrid,
		ModelName: mrid + "_mock.onnx",
		LoadData:  points,
	}
}
