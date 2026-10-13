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

	"git.utapp.cn/das-go/internal/das-forecast-server/api"
	"git.utapp.cn/das-go/internal/das-forecast-server/options"
)

// TrainingClient 训练 HTTP 客户端。
//
// 用途：
//   - 把解析出来的训练数据 {mrid, load_data} POST 到上游训练服务；
//   - 上游 URL 通过 (model_type, algorithm_type) 组合在 options.GetTrainURLs() 中查询；
//   - 未配置 URL 或调用失败时返回错误，由调用方决定是否降级。
//
// 设计原则：
//   - 与 PredictionClient 类似，但 URL 来源不同（按组合 key 路由，不走单一 BaseURL）；
//   - 默认 30s 超时，单点失败立即返回错误（训练接口是写操作，不兜底 Mock）。
type TrainingClient struct {
	urls    map[string]string
	timeout time.Duration
	http    *http.Client
}

// NewTrainingClient 构造训练客户端。
//
// urls 一般直接传 options.GetTrainURLs()，允许传 nil（路由时一律 not found）。
//
// Key 归一化：Viper v1.x 的 Unmarshal 对 map[string]string 的 key 强制应用 ToLower
// （case-insensitive 配置副作用），所以 YAML 里的 "Photovoltaic:Transform" 读出
// 来实际是 "photovoltaic:transform"。同时业务侧数据库 t_base_forecast_model 存的
// ModelType/AlgorithmType 是大写（"Photovoltaic"/"Transform"），调用方拼出来的
// key 又是 "Photovoltaic:Transform"。
//
// 为同时兼容两侧大小写差异，本构造函数在存储时统一 ToLower 化 key；Train() 查表
// 时也对入参 ToLower。这样无论是 viper 小写化副作用还是数据库大写原值，都能命中
// 同一张路由表，不会出现"未找到训练路由"误报。
func NewTrainingClient(urls map[string]string) *TrainingClient {
	normalized := make(map[string]string, len(urls))
	for k, v := range urls {
		normalized[strings.ToLower(k)] = v
	}
	return &TrainingClient{
		urls:    normalized,
		timeout: 30 * time.Second,
		http:    &http.Client{Timeout: 30 * time.Second},
	}
}

// TrainResult 上游训练接口返回。
//
// 字段命名为通用形态（success / message / model_id 等），具体含义以
// 上游训练服务实际响应为准；解析失败时将原始 body 放在 Raw 字段中。
//
// 注意：上游真实响应是 {"code":200,"message":"训练已入队","data":{...}}，
// 所以这里包一层 rawEnvelope 用于反序列化最外层，并保留 TrainResult
// 作为"data 块（或扁平形态）"的视图（ModelName / TaskID 在 data 里）。
type TrainResult struct {
	Success   bool   `json:"success"`
	Message   string `json:"message"`
	ModelID   string `json:"model_id"`
	ModelName string `json:"model_name"`
	TaskID    string `json:"task_id"`
	Mrid      string `json:"mrid"`
	Raw       string `json:"-"`
}

// TrainResponseEnvelope 上游真实外层响应。
// code=200 代表业务成功，message 是中文提示，data 才是真正的训练入队回执。
// 保留 Raw 字段存放未成功解析的原始 body。
type TrainResponseEnvelope struct {
	Code    int          `json:"code"`
	Message string       `json:"message"`
	Data    *TrainResult `json:"data"`
}

// Train 向训练服务发起 POST 请求。
//
//   - modelType / algorithmType  组合成 "{modelType}:{algorithmType}" 去 urls 里查 URL；
//   - 命中空字符串 / URL 配置缺失 → 直接返回业务错误 "未找到训练路由"；
//   - 上游返回非 200 → 返回 HTTP 错误（不兜底）。
func (c *TrainingClient) Train(ctx context.Context, modelType, algorithmType string, payload api.TrainLoadData) (*TrainResult, error) {
	if c.urls == nil {
		return nil, fmt.Errorf("训练路由表为空")
	}
	// 查表时也对入参 ToLower，与 NewTrainingClient 归一化策略对齐：
	// 容忍数据库大写原值 / YAML 大写约定 / viper 小写化副作用三种来源。
	key := strings.ToLower(modelType + ":" + algorithmType)
	url, ok := c.urls[key]
	if !ok || url == "" {
		return nil, fmt.Errorf("未找到训练路由: %s（modelType=%s algorithmType=%s）", key, modelType, algorithmType)
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("序列化训练请求失败: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("构造训练请求失败: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("调用训练服务失败: %w", err)
	}
	defer resp.Body.Close()

	respBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return &TrainResult{
			Success: false,
			Message: fmt.Sprintf("训练服务返回 %d", resp.StatusCode),
			Raw:     string(respBody),
		}, fmt.Errorf("训练服务返回非 200: %d", resp.StatusCode)
	}

	var out TrainResult
	if len(respBody) > 0 {
		// 先尝试按外层信封 {code, message, data} 解析；
		// 成功就只取 data 块作为 TrainResult，data 缺失时降级为扁平形态。
		var env TrainResponseEnvelope
		if err := json.Unmarshal(respBody, &env); err == nil && env.Data != nil {
			out = *env.Data
			if env.Message != "" && out.Message == "" {
				out.Message = env.Message
			}
			out.Raw = string(respBody)
		} else {
			// 退回扁平形态 {success, message, model_id, ...}。
			if err := json.Unmarshal(respBody, &out); err != nil {
				out.Success = true
				out.Raw = string(respBody)
			}
		}
	} else {
		out.Success = true
	}
	return &out, nil
}

// NewDefaultTrainingClient 用 options 全局 URL 表构造训练客户端。
//
// 业务侧推荐走这个构造函数，避免直接接触 options 包内部。
func NewDefaultTrainingClient() *TrainingClient {
	return NewTrainingClient(options.GetTrainURLs())
}
