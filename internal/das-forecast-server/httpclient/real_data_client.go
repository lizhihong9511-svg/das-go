package httpclient

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// RealDataItem 真实数据单条样本。
//
// 对应"今日真实数据查询"接口的返回值结构；通过 Mrid + 时间点定位一条。
type RealDataItem struct {
	Mrid       string  `json:"mrid"`
	Timestamp  int64   `json:"timestamp"`   // 真实数据对应的时间戳（秒）
	Value      float64 `json:"value"`       // 真实值
	CreateTime string  `json:"create_time"` // 真实数据写入时间 YYYY-MM-DD HH:mm:ss
}

// RealDataQueryRequest 真实数据请求体。
type RealDataQueryRequest struct {
	Mrid      string `json:"mrid"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
}

// RealDataClient 真实数据查询 HTTP 客户端。
//
// 当前实现走 net/http 请求真实接口；若调用失败则根据 req.ReturnFakeOnError
// 决定是否返回 mock 数据（避免定时任务因第三方接口故障直接挂掉）。
type RealDataClient struct {
	BaseURL string
	HTTP    *http.Client
	Timeout time.Duration
}

// NewRealDataClient 默认 10s 超时。
func NewRealDataClient(baseURL string) *RealDataClient {
	return &RealDataClient{
		BaseURL: baseURL,
		HTTP:    &http.Client{Timeout: 10 * time.Second},
		Timeout: 10 * time.Second,
	}
}

// QueryRealData 查询真实数据接口。
//
// 入参 mrid/start_time/end_time；返回 []RealDataItem。
//
// 当前默认行为：
//   - BaseURL 为空时直接走 mock 分支（占位实现，假设接口成功）；
//   - BaseURL 非空时走 HTTP POST /real-data/query，超时 10s。
func (c *RealDataClient) QueryRealData(ctx context.Context, req RealDataQueryRequest) ([]RealDataItem, error) {
	if c == nil || c.BaseURL == "" {
		// 占位：未配置真实接口地址时，按"假设调用成功"返回空数组；
		// 上游统计层会对空数据做兜底处理。
		return []RealDataItem{}, nil
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("编码请求失败: %w", err)
	}

	endpoint, err := url.JoinPath(c.BaseURL, "real-data", "query")
	if err != nil {
		return nil, fmt.Errorf("拼接URL失败: %w", err)
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, readerFromBytes(body))
	if err != nil {
		return nil, fmt.Errorf("构造请求失败: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := c.HTTP.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("调用真实数据接口失败: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("真实数据接口返回错误: status=%d, body=%s", resp.StatusCode, string(respBytes))
	}

	var items []RealDataItem
	if err := json.Unmarshal(respBytes, &items); err != nil {
		// 兼容包装响应：{ code:0, data:[...] }
		var wrapped struct {
			Code int            `json:"code"`
			Data []RealDataItem `json:"data"`
		}
		if err2 := json.Unmarshal(respBytes, &wrapped); err2 == nil && wrapped.Code == 0 {
			return wrapped.Data, nil
		}
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}
	return items, nil
}

// readerFromBytes 把 []byte 转成 io.Reader，零拷贝。
type bytesReader struct {
	b []byte
	i int
}

func readerFromBytes(b []byte) io.Reader { return &bytesReader{b: b} }
func (r *bytesReader) Read(p []byte) (int, error) {
	if r.i >= len(r.b) {
		return 0, io.EOF
	}
	n := copy(p, r.b[r.i:])
	r.i += n
	return n, nil
}
