package httpclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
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
func NewTrainingClient(urls map[string]string) *TrainingClient {
	return &TrainingClient{
		urls:    urls,
		timeout: 30 * time.Second,
		http:    &http.Client{Timeout: 30 * time.Second},
	}
}

// TrainResult 上游训练接口返回。
//
// 字段命名为通用形态（success / message / model_id 等），具体含义以
// 上游训练服务实际响应为准；解析失败时将原始 body 放在 Raw 字段中。
type TrainResult struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	ModelID string `json:"model_id"`
	Raw     string `json:"-"`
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
	key := modelType + ":" + algorithmType
	url, ok := c.urls[key]
	if !ok || url == "" {
		return nil, fmt.Errorf("未找到训练路由: %s", key)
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
		if err := json.Unmarshal(respBody, &out); err != nil {
			// 响应体不是 JSON 也允许，记到 Raw 不报错（按成功处理）。
			out.Success = true
			out.Raw = string(respBody)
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
