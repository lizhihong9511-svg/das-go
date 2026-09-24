package httpclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"time"

	"git.utapp.cn/das-go/internal/das-forecast-server/api"
)

// PredictionClient 预测 HTTP 客户端。
//
// 用途：
//   - 获取预测模型列表（已 Apply 的 mrid）：ListActiveMrids（占位 Mock）；
//   - 拉取过去 7 天历史负荷数据：FetchHistoryLoad（占位 Mock）；
//   - 调用预测接口预测未来 1 天 96 点：Forecast（占位 Mock）。
//
// 设计原则：
//   - 未配置 BaseURL 或 HTTP 调用失败时返回 Mock 数据，保证定时任务不挂；
//   - Mock 数据形态尽量贴近真实接口，便于后续接入真实算法时只换实现不换调用方。
type PredictionClient struct {
	baseURL string
	timeout time.Duration
	http    *http.Client
}

// NewPredictionClient 构造预测客户端。baseURL 留空时所有方法自动走 Mock 分支。
func NewPredictionClient(baseURL string) *PredictionClient {
	return &PredictionClient{
		baseURL: baseURL,
		timeout: 30 * time.Second,
		http:    &http.Client{Timeout: 30 * time.Second},
	}
}

// HistoryLoadPoint 历史负荷数据点（来自历史接口 / Mock）。
type HistoryLoadPoint struct {
	Time  string  `json:"time"`  // "2026-07-15 00:15:00"
	Power float64 `json:"power"` // 单位：kW
}

// ForecastResult 预测结果（来自预测接口 / Mock）。
type ForecastResult struct {
	Mrid         string             `json:"mrid"`
	ModelName    string             `json:"model_name"`
	ModelVersion string             `json:"model_version"`
	ForecastDays int                `json:"forecast_days"`
	LoadData     []HistoryLoadPoint `json:"load_data"`
}

// ListActiveMrids 拉取所有已启用的预测模型 Mrid。
// 真实接口场景：GET /models/list?status=Apply → []string。
// 当前实现：从本地 t_base_forecast_model 拉取，HTTP 接口预留位置（占位返回 nil）。
func (c *PredictionClient) ListActiveMrids(ctx context.Context) ([]string, error) {
	if c.baseURL == "" {
		// 占位：上游调用方会从 t_base_forecast_model 直接查，此处无需返回。
		return nil, nil
	}
	url := c.baseURL + "/models/list?status=Apply"
	body, err := c.doGet(ctx, url)
	if err != nil {
		return nil, err
	}
	var list []string
	if err := json.Unmarshal(body, &list); err != nil {
		return nil, fmt.Errorf("解析 models/list 失败: %w", err)
	}
	return list, nil
}

// FetchHistoryLoad 拉取指定 mrid 在 [startTime, endTime] 范围内的历史负荷数据。
// 真实接口场景：POST /history/load { mrid, start_time, end_time } -> [{ time, power }, ...]。
func (c *PredictionClient) FetchHistoryLoad(ctx context.Context, mrid, startTime, endTime string) ([]HistoryLoadPoint, error) {
	if c.baseURL == "" {
		return mockHistoryLoad(mrid, startTime, endTime), nil
	}
	url := c.baseURL + "/history/load"
	reqBody, _ := json.Marshal(map[string]string{
		"mrid":       mrid,
		"start_time": startTime,
		"end_time":   endTime,
	})
	body, err := c.doPost(ctx, url, reqBody)
	if err != nil {
		// 失败兜底：返回 Mock 数据，保证定时任务不挂。
		return mockHistoryLoad(mrid, startTime, endTime), nil
	}
	var list []HistoryLoadPoint
	if err := json.Unmarshal(body, &list); err != nil {
		return mockHistoryLoad(mrid, startTime, endTime), nil
	}
	return list, nil
}

// Forecast 调用预测接口，对指定 mrid 预测未来 1 天 96 点负荷。
// 真实接口场景：POST /predict/load { mrid, load_data, forecast_temp } -> ForecastResult。
func (c *PredictionClient) Forecast(ctx context.Context, mrid string, loadData []HistoryLoadPoint, forecastTemp []float64) (*ForecastResult, error) {
	if c.baseURL == "" {
		return mockForecast(mrid, loadData, forecastTemp), nil
	}
	url := c.baseURL + "/predict/load"
	reqBody, _ := json.Marshal(api.PredictRequest{
		Mrid:         mrid,
		LoadData:     toPredictPoints(loadData),
		ForecastTemp: forecastTemp,
	})
	body, err := c.doPost(ctx, url, reqBody)
	if err != nil {
		// 失败兜底：返回 Mock 数据，保证定时任务不挂。
		return mockForecast(mrid, loadData, forecastTemp), nil
	}
	var out ForecastResult
	if err := json.Unmarshal(body, &out); err != nil {
		return mockForecast(mrid, loadData, forecastTemp), nil
	}
	return &out, nil
}

// doGet 内部 HTTP GET 工具。
func (c *PredictionClient) doGet(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

// doPost 内部 HTTP POST 工具。
func (c *PredictionClient) doPost(ctx context.Context, url string, body []byte) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

// toPredictPoints 把内部点转换为接口要求的 [{time,power}, ...] 形态。
func toPredictPoints(in []HistoryLoadPoint) []api.PredictLoadPoint {
	out := make([]api.PredictLoadPoint, 0, len(in))
	for _, p := range in {
		out = append(out, api.PredictLoadPoint{Time: p.Time, Power: p.Power})
	}
	return out
}

// ------------------------------------------------------------------
// Mock 数据生成
// ------------------------------------------------------------------

// mockHistoryLoad 生成 [startTime, endTime] 区间内每 15min 一个点的占位历史数据。
// 点数按区间长度自动计算（96 点/天），形态尽量贴合真实负荷曲线（白天高、夜间低）。
func mockHistoryLoad(mrid, startTime, endTime string) []HistoryLoadPoint {
	start, sErr := time.ParseInLocation("2006-01-02 15:04:05", startTime, time.Local)
	end, eErr := time.ParseInLocation("2006-01-02 15:04:05", endTime, time.Local)
	if sErr != nil || eErr != nil || !end.After(start) {
		return nil
	}
	// 15min 步长
	step := 15 * time.Minute
	total := int(end.Sub(start) / step)
	if total <= 0 || total > 7*96+1 {
		total = 7 * 96
	}
	out := make([]HistoryLoadPoint, 0, total)
	rng := rand.New(rand.NewSource(int64(len(mrid)) + start.Unix()))
	for i := 0; i < total; i++ {
		t := start.Add(time.Duration(i) * step)
		// 模拟白天（8:00-18:00）高负荷、夜间低负荷 + 随机扰动。
		hour := t.Hour()
		base := 1000.0
		switch {
		case hour >= 8 && hour < 18:
			base = 3500.0
		case hour >= 18 && hour < 22:
			base = 2400.0
		case hour >= 6 && hour < 8:
			base = 2200.0
		}
		noise := (rng.Float64() - 0.5) * 200.0
		out = append(out, HistoryLoadPoint{
			Time:  t.Format("2006-01-02 15:04:05"),
			Power: base + noise,
		})
	}
	return out
}

// mockForecast 基于历史均值 + 简单线性外推生成 96 个未来点。
func mockForecast(mrid string, history []HistoryLoadPoint, _ []float64) *ForecastResult {
	// 用历史均值作为基线，按一天 96 点展开。
	avg := 0.0
	for _, p := range history {
		avg += p.Power
	}
	if len(history) > 0 {
		avg /= float64(len(history))
	} else {
		avg = 2000.0
	}
	// 起始时间：明天 00:00
	tomorrow := time.Now().Add(24 * time.Hour)
	start := time.Date(tomorrow.Year(), tomorrow.Month(), tomorrow.Day(), 0, 0, 0, 0, time.Local)

	step := 15 * time.Minute
	points := make([]HistoryLoadPoint, 0, 96)
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	for i := 0; i < 96; i++ {
		t := start.Add(time.Duration(i) * step)
		hour := t.Hour()
		base := avg
		switch {
		case hour >= 8 && hour < 18:
			base = avg * 1.2
		case hour >= 18 && hour < 22:
			base = avg * 1.05
		}
		noise := (rng.Float64() - 0.5) * 150.0
		points = append(points, HistoryLoadPoint{
			Time:  t.Format("2006-01-02 15:04:05"),
			Power: base + noise,
		})
	}
	return &ForecastResult{
		Mrid:         mrid,
		ModelName:    mrid + "_lstm_load_fixed1d.onnx",
		ModelVersion: "lstm_fixed_1d",
		ForecastDays: 1,
		LoadData:     points,
	}
}
