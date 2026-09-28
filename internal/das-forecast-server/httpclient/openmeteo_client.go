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

// WeatherSample 一个时间点的辐射 + 温度样本。
type WeatherSample struct {
	DataTimeStamp int64   `json:"data_time_stamp"` // 秒级时间戳
	DataTime      string  `json:"data_time"`       // YYYY-MM-DD HH:mm:ss
	Radiation     float64 `json:"radiation"`       // 短波辐射 W/m²
	Temp          float64 `json:"temp"`            // 气温 ℃
}

// OpenMeteoHourlyResponse Open-Meteo hourly API 响应。
type openMeteoHourlyResponse struct {
	Hourly struct {
		Time             []string  `json:"time"`              // ISO8601 含时区
		Temperature2m    []float64 `json:"temperature_2m"`     // ℃
		ShortwaveRadiation []float64 `json:"shortwave_radiation"` // W/m²
	} `json:"hourly"`
}

// OpenMeteoClient Open-Meteo 客户端（hourly 接口）。
type OpenMeteoClient struct {
	BaseURL string
	HTTP    *http.Client
	Timeout time.Duration
}

// NewOpenMeteoClient 默认 10s 超时。
func NewOpenMeteoClient() *OpenMeteoClient {
	return &OpenMeteoClient{
		BaseURL: "https://api.open-meteo.com",
		HTTP:    &http.Client{Timeout: 10 * time.Second},
		Timeout: 10 * time.Second,
	}
}

// NewOpenMeteoArchiveClient 默认 10s 超时，指向 Open-Meteo Archive API。
//
// Archive API（archive-api.open-meteo.com）用于拉取过去日期的实况气象数据，
// 与 Forecast API（api.open-meteo.com）共享响应结构，但域名/参数不同。
func NewOpenMeteoArchiveClient() *OpenMeteoClient {
	return &OpenMeteoClient{
		BaseURL: "https://archive-api.open-meteo.com",
		HTTP:    &http.Client{Timeout: 15 * time.Second},
		Timeout: 15 * time.Second,
	}
}

// QueryTomorrowHourly 查询明日一天（24*4=96 点）的辐射+温度。
//
// 入参 lat/lon：地区经纬度；返回的每个采样点已经按时间顺序对齐好。
//
// 实现要点：
//   - 用 hourly=temperature_2m,shortwave_radiation 拉取小时级数据；
//   - 实际接口返回的是"小时整点"值，而非 15min 边界；如需严格 96 点，
//     可改调 minute_15 接口；当前实现以小时级（24 点/天）作为数据来源，
//     落盘时按 96 槽位均匀复制（更符合"按 15min 步长落盘"的存储约定）。
//   - 通过 forecast_days=2 取最后一天（即明日）。
func (c *OpenMeteoClient) QueryTomorrowHourly(ctx context.Context, lat, lon float64) ([]WeatherSample, error) {
	q := url.Values{}
	q.Set("latitude", fmt.Sprintf("%f", lat))
	q.Set("longitude", fmt.Sprintf("%f", lon))
	q.Set("hourly", "temperature_2m,shortwave_radiation")
	q.Set("forecast_days", "2")
	q.Set("timezone", "UTC")

	endpoint := c.BaseURL + "/v1/forecast?" + q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("构造请求失败: %w", err)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("调用Open-Meteo失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("Open-Meteo返回错误: status=%d, body=%s", resp.StatusCode, string(body))
	}

	var parsed openMeteoHourlyResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w", err)
	}
	if len(parsed.Hourly.Time) == 0 {
		return nil, fmt.Errorf("Open-Meteo未返回任何时间点")
	}
	// 取最后 24 个时间点（即明日全天的小时级预报）。
	total := len(parsed.Hourly.Time)
	startIdx := total - 24
	if startIdx < 0 {
		startIdx = 0
	}
	out := make([]WeatherSample, 0, 24)
	for i := startIdx; i < total; i++ {
		tStr := parsed.Hourly.Time[i]
		// Open-Meteo 返回的是 "2026-09-25T00:00" 这种字符串。
		ts, err := time.ParseInLocation("2006-01-02T15:04", tStr, time.UTC)
		if err != nil {
			// 兜底：加上 Z 后缀再解析。
			ts, err = time.Parse(time.RFC3339, tStr)
			if err != nil {
				continue
			}
		}
		sample := WeatherSample{
			DataTimeStamp: ts.Unix(),
			DataTime:      ts.Format("2006-01-02 15:04:05"),
		}
		if i < len(parsed.Hourly.Temperature2m) {
			sample.Temp = parsed.Hourly.Temperature2m[i]
		}
		if i < len(parsed.Hourly.ShortwaveRadiation) {
			sample.Radiation = parsed.Hourly.ShortwaveRadiation[i]
		}
		out = append(out, sample)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("Open-Meteo返回数据无法解析")
	}
	return out, nil
}

// QueryYesterdayHourly 查询指定日期（默认昨日）全天的实测气象（小时级）。
//
// 入参 lat/lon：地区经纬度；date 为目标日期字符串（YYYY-MM-DD）。
//
// 实现要点：
//   - 调 Open-Meteo Archive API（archive-api.open-meteo.com/v1/archive）；
//   - start_date=end_date=date 拉取指定一天的小时级实测；
//   - 返回的样本结构与 QueryTomorrowHourly 同构，可直接复用 expandTo96Points。
//   - Archive API 通常会比实时接口延迟 ~5 天才能拿到完整数据，
//     因此实况补录到当日为最近 1~5 天；调用方传入 date 即可指定任意历史日期。
func (c *OpenMeteoClient) QueryYesterdayHourly(ctx context.Context, lat, lon float64, date string) ([]WeatherSample, error) {
	q := url.Values{}
	q.Set("latitude", fmt.Sprintf("%f", lat))
	q.Set("longitude", fmt.Sprintf("%f", lon))
	q.Set("start_date", date)
	q.Set("end_date", date)
	q.Set("hourly", "temperature_2m,shortwave_radiation")
	q.Set("timezone", "UTC")

	endpoint := c.BaseURL + "/v1/archive?" + q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("构造请求失败: %w", err)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("调用Open-Meteo Archive失败: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("Open-Meteo Archive返回错误: status=%d, body=%s", resp.StatusCode, string(body))
	}

	var parsed openMeteoHourlyResponse
	if err := json.Unmarshal(body, &parsed); err != nil {
		return nil, fmt.Errorf("解析Archive响应失败: %w", err)
	}
	if len(parsed.Hourly.Time) == 0 {
		return nil, fmt.Errorf("Open-Meteo Archive未返回任何时间点")
	}

	out := make([]WeatherSample, 0, 24)
	for i, tStr := range parsed.Hourly.Time {
		ts, err := time.ParseInLocation("2006-01-02T15:04", tStr, time.UTC)
		if err != nil {
			ts, err = time.Parse(time.RFC3339, tStr)
			if err != nil {
				continue
			}
		}
		sample := WeatherSample{
			DataTimeStamp: ts.Unix(),
			DataTime:      ts.Format("2006-01-02 15:04:05"),
		}
		if i < len(parsed.Hourly.Temperature2m) {
			sample.Temp = parsed.Hourly.Temperature2m[i]
		}
		if i < len(parsed.Hourly.ShortwaveRadiation) {
			sample.Radiation = parsed.Hourly.ShortwaveRadiation[i]
		}
		out = append(out, sample)
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("Open-Meteo Archive返回数据无法解析")
	}
	return out, nil
}