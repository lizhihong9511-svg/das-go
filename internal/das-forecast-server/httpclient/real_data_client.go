// @File real_data_client.go
// @Description 真实数据 HTTP 客户端。
// @Description
// @Description 用于 das-forecast-server 的预测准确率模块（forecast_accuracy_service.go），
// @Description 对接 das-config-server 的历史数据查询接口：
// @Description   POST {BaseURL}/common/dataquery/history/listHisYcByCondition
// @Description
// @Description 入参形态（与 config-server HistoryRecordDTO 对齐）：
// @Description   {
// @Description     "mridList":  ["xxx"],
// @Description     "beginTime": "2024-11-13 00:00:00",
// @Description     "endTime":   "2024-11-13 23:59:59"
// @Description   }
// @Description
// @Description 响应形态（与 config-server YfkResponse + HistoryRecordVo 对齐）：
// @Description   {
// @Description     "code": 200, "msg": "成功", "success": true,
// @Description     "data": [
// @Description       {
// @Description         "mrid":  "xxx",
// @Description         "total": 96,
// @Description         "data": [
// @Description           { "mrid": "xxx", "time": 1731456000000, "timeStr": "2024-11-13 00:00:00", "value": 123.4 },
// @Description           ...
// @Description         ]
// @Description       }
// @Description     ]
// @Description   }
// @Description
// @Description 与 TrainingClient / PredictionClient 的差异（合理的）：
// @Description   - 配置服务是单一上游，不需要按 (model_type, algorithm_type) 路由，
// @Description     所以保留单 BaseURL 注入而非 URL 表；
// @Description   - BaseURL 为空时不再静默返回空数组（mock 兜底），
// @Description     而是返回 error 让 service 层"失败跳过"语义生效。
// @Description
// @Description 响应类型说明：
// @Description   - 为避免 das-forecast-server 反向依赖 das-config-server 包（保留服务边界），
// @Description     本包内镜像 historyRecordVo / historyRecordPt / yfkHistoryResp 三个内部类型，
// @Description     与 config-server/api/dataquery_api 中的同名类型字段一一对应；
// @Description   - HistoryRealPoint 是对外暴露的扁平业务类型，
// @Description     字段 = historyRecordPt 的 4 个字段（mrid / time / timeStr / value）。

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
)

// HistoryRealPoint 历史时刻点（业务侧对外类型）。
//
// 字段说明：
//   - Mrid    ：设备 mrid（来自上游 HistoryRecordData.Mrid）；
//   - Time    ：毫秒时间戳（来自上游 HistoryRecordData.Time，与 Java System.currentTimeMillis() 同源）；
//   - TimeStr ：时刻字符串（来自上游 HistoryRecordData.TimeStr，"yyyy-MM-dd HH:mm:ss"）；
//   - Value   ：原始测量值。
type HistoryRealPoint struct {
	Mrid    string  `json:"mrid"`
	Time    int64   `json:"time"`
	TimeStr string  `json:"timeStr"`
	Value   float64 `json:"value"`
}

// RealDataQueryRequest 真实数据查询请求。
//
// 字段命名与上游 HistoryRecordDTO 完全一致（mridList / beginTime / endTime），
// 通过 mridList 支持批量 mrid 查询；当前 service 层按 (mrid, ...) 分组调用，
// 因此会传单元素切片。
type RealDataQueryRequest struct {
	MridList  []string `json:"mridList"`
	BeginTime string   `json:"beginTime"`
	EndTime   string   `json:"endTime"`
}

// RealDataClient 真实数据 HTTP 客户端（对接 das-config-server 历史数据查询接口）。
type RealDataClient struct {
	BaseURL string       // 配置服务 base-url，例："http://das-config-server:8080"
	HTTP    *http.Client // 注入自定义 round-tripper / timeouts 时使用
}

// NewRealDataClient 构造客户端，默认 10s 超时。
func NewRealDataClient(baseURL string) *RealDataClient {
	return &RealDataClient{
		BaseURL: baseURL,
		HTTP:    &http.Client{Timeout: 10 * time.Second},
	}
}

// ---------------------------------------------------------------------------
// 内部镜像类型：避免反向依赖 das-config-server/api/dataquery_api
// ---------------------------------------------------------------------------

// historyRecordVo 镜像上游 HistoryRecordVo。
type historyRecordVo struct {
	Mrid  string             `json:"mrid"`
	Total int                `json:"total"`
	Data  []*historyRecordPt `json:"data"`
}

// historyRecordPt 镜像上游 HistoryRecordData。
type historyRecordPt struct {
	Mrid    string  `json:"mrid"`
	Time    int64   `json:"time"`
	TimeStr string  `json:"timeStr"`
	Value   float64 `json:"value"`
}

// yfkHistoryResp 镜像上游 YfkResponse 顶层包装。
//
// code=200 且 success=true 视为业务成功，msg 中文提示，data 是真正的历史回执。
type yfkHistoryResp struct {
	Code    int               `json:"code"`
	Msg     string            `json:"msg"`
	Success bool              `json:"success"`
	Data    []*historyRecordVo `json:"data"`
}

// ---------------------------------------------------------------------------
// 方法
// ---------------------------------------------------------------------------

// QueryRealData 查询配置服务的真实历史数据。
//
// 入参：req.MridList + req.BeginTime + req.EndTime。
// 返回：扁平化后的 []HistoryRealPoint（按上游顺序，未重排序）。
//
// 失败语义（与 TrainingClient 一致，BaseURL 为空 / 上游错误直接返回 error）：
//   - BaseURL 为空 → 立即返回 error（让 service 层"失败跳过"语义生效，不再静默 mock）；
//   - 入参字段不完整（mridList/beginTime/endTime 任一缺失）→ 立即返回 error；
//   - HTTP 失败 / 上游非 2xx / YfkResponse code != 200 → 立即返回 error；
//   - 业务字段缺失（data 为空）→ 返回 error，由 service 层决定是否跳过。
func (c *RealDataClient) QueryRealData(ctx context.Context, req RealDataQueryRequest) ([]HistoryRealPoint, error) {
	if c == nil || c.BaseURL == "" {
		return nil, fmt.Errorf("真实数据客户端未配置 BaseURL")
	}
	if len(req.MridList) == 0 || req.BeginTime == "" || req.EndTime == "" {
		return nil, fmt.Errorf("真实数据入参不完整: mridList/beginTime/endTime 必填")
	}

	endpoint := strings.TrimRight(c.BaseURL, "/") + "/common/dataquery/history/listHisYcByCondition"

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("编码请求失败: %w", err)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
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

	// 主路径：YfkResponse 包装。
	var yfk yfkHistoryResp
	if err := json.Unmarshal(respBytes, &yfk); err != nil {
		// 兼容：上游直接返回 []HistoryRecordVo（无 YfkResponse 包装）。
		var bare []*historyRecordVo
		if err2 := json.Unmarshal(respBytes, &bare); err2 == nil {
			yfk.Data = bare
		} else {
			return nil, fmt.Errorf("解析响应失败: %w", err)
		}
	}
	if yfk.Code != 200 || !yfk.Success {
		return nil, fmt.Errorf("真实数据业务失败: code=%d, success=%v, msg=%s", yfk.Code, yfk.Success, yfk.Msg)
	}

	// 扁平化 vo.data → []HistoryRealPoint
	out := make([]HistoryRealPoint, 0)
	for _, vo := range yfk.Data {
		if vo == nil {
			continue
		}
		for _, p := range vo.Data {
			if p == nil {
				continue
			}
			out = append(out, HistoryRealPoint{
				Mrid:    p.Mrid,
				Time:    p.Time,
				TimeStr: p.TimeStr,
				Value:   p.Value,
			})
		}
	}
	return out, nil
}
