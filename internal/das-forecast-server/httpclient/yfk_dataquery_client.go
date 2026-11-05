// @File yfk_dataquery_client.go
// @Description yfk-common-dataquery（das-config-server 子集）HTTP 客户端。
// @Description
// @Description 用于 das-forecast-server 的历史负荷查询：
// @Description   GET {BaseURL}/monitor/radioArea/getHistroyUserList?beginTime=...&endTime=...&mrid=...
// @Description
// @Description 入参（query string）：
// @Description   mrid      ：设备/台区 mrid；
// @Description   beginTime ：开始时间，格式 "yyyy-MM-dd HH:mm:ss"；
// @Description   endTime   ：结束时间，格式 "yyyy-MM-dd HH:mm:ss"。
// @Description
// @Description 响应形态（YfkResponse 信封 + HistoryRecordVo 列表，与 config-server 端定义一致）：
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
// @Description 与 RealDataClient / PredictionClient / TrainingClient 的差异：
// @Description   - 上游是 config-server 的 radioAreaMonitor 子模块，不是 alg-train；
// @Description   - 接口为 GET + query string（非 POST JSON），路由 "/monitor/radioArea/getHistroyUserList"；
// @Description     注意 upstream 路径里有 "Histroy" 拼写错误，必须原样保留。
// @Description   - BaseURL 走 "yfk-common-dataquery.http.base-path"，与 config-server 主 base-path 不同。
// @Description
// @Description 响应类型说明：
// @Description   - 镜像 yfkHistoryRecordVo / yfkHistoryRecordData 两个内部类型，
// @Description     避免 das-forecast-server 反向依赖 das-config-server 的 dataquery_api 包（保留服务边界）；
// @Description   - YfkHistoryRecordData 是对外暴露的扁平业务类型，
// @Description     字段 = upstream historyRecordData 的 4 个字段（mrid / time / timeStr / value）。

package httpclient

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// YfkHistoryRecordData 历史时刻点（业务侧对外类型）。
//
// 字段说明：
//   - Mrid    ：设备 mrid（来自上游 HistoryRecordData.Mrid）；
//   - Time    ：毫秒时间戳（来自上游 HistoryRecordData.Time，与 Java System.currentTimeMillis() 同源）；
//   - TimeStr ：时刻字符串（来自上游 HistoryRecordData.TimeStr，"yyyy-MM-dd HH:mm:ss"）；
//   - Value   ：原始测量值。
type YfkHistoryRecordData struct {
	Mrid    string  `json:"mrid"`
	Time    int64   `json:"time"`
	TimeStr string  `json:"timeStr"`
	Value   float64 `json:"value"`
}

// YfkDataQueryClient 真实历史数据查询 HTTP 客户端（对接 yfk-common-dataquery 服务的 radioArea 模块）。
type YfkDataQueryClient struct {
	BaseURL string       // 配置服务 base-path，例："http://das-config-server:8080"
	HTTP    *http.Client // 注入自定义 round-tripper / timeouts 时使用
}

// NewYfkDataQueryClient 构造客户端，baseURL 从 viper key "yfk-common-dataquery.http.base-path" 读取。
//
// 与 pkg/httpclient/yfkclient.newBaseClient 一致：service 构造时机远晚于 viper 初始化，
// 因此懒读 viper 是安全的；调用方可再用 WithBaseURL / WithHTTP 显式覆盖。
func NewYfkDataQueryClient() *YfkDataQueryClient {
	return &YfkDataQueryClient{
		BaseURL: viper.GetString("yfk-common-dataquery.http.base-path"),
		HTTP:    &http.Client{Timeout: 30 * time.Second},
	}
}

// WithBaseURL 显式覆盖 baseURL（测试 / 跨服务调用时用）。
func (c *YfkDataQueryClient) WithBaseURL(baseURL string) *YfkDataQueryClient {
	if c == nil {
		return nil
	}
	c.BaseURL = baseURL
	return c
}

// WithHTTP 注入自定义 http.Client（中间件 / mock 测试用）。
func (c *YfkDataQueryClient) WithHTTP(h *http.Client) *YfkDataQueryClient {
	if c == nil {
		return nil
	}
	c.HTTP = h
	return c
}

// ---------------------------------------------------------------------------
// 内部镜像类型：避免反向依赖 das-config-server/api/dataquery_api
// ---------------------------------------------------------------------------

// yfkHistoryRecordVo 镜像上游 HistoryRecordVo。
type yfkHistoryRecordVo struct {
	Mrid  string                  `json:"mrid"`
	Total int                     `json:"total"`
	Data  []*YfkHistoryRecordData `json:"data"`
}

// yfkHistoryResp 镜像上游 YfkResponse 顶层包装。
//
// code=200 且 success=true 视为业务成功，msg 中文提示，data 是真正的历史回执。
// 注意 yfkHistoryResp 的 data 字段是 interface{}，以便同时支持
//   - 数据为 []HistoryRecordVo 的情况（接口返回 vo 列表）；
//   - 数据为 nil / 其他形态的兜底。
type yfkRadioAreaHistoryResp struct {
	Code    int         `json:"code"`
	Msg     string      `json:"msg"`
	Success bool        `json:"success"`
	Data    interface{} `json:"data"`
}

// ---------------------------------------------------------------------------
// 方法
// ---------------------------------------------------------------------------

// GetRadioAreaHistoryUserList 调 yfk-common-dataquery 的台区用户历史数据接口，
// 按 mrid + [beginTime, endTime] 拉取该设备/台区下所有光储充等设备的历史测量点。
//
// 上游返回的 data 块按设备类型（变压器 / 光伏 / 储能 等）分组，每个分组是一个 HistoryRecordVo：
//   - HistoryRecordVo.Mrid = 类型标识字符串（如 "TRANSFORMER" / "PHOTOVOLTAIC" / "STORAGE"）；
//   - HistoryRecordVo.Data  = 该类型下所有设备的测点。
//
// deviceTypes 变参：按 HistoryRecordVo.Mrid 白名单过滤（区分大小写、精确匹配）；
//   - 不传或全空 → 不过滤，返回所有类型；
//   - 常见取值："PHOTOVOLTAIC"（光伏）、"STORAGE"（储能）、"TRANSFORMER"（变压器）。
//     注意：vo.Mrid 取值是 upstream 约定字符串常量，由 service 层按业务场景显式传入。
//
// 返回：扁平化后的 []YfkHistoryRecordData（按 upstream 顺序，未重排序）；
//
//	仅包含 vo.Mrid 在 deviceTypes 白名单内的测点（若 deviceTypes 非空）。
//
// 失败语义（与 RealDataClient.QueryRealData 一致）：
//   - BaseURL 为空 → 立即返回 error（让 service 层"失败跳过"语义生效，不再静默 mock）；
//   - 入参字段不完整（mrid/beginTime/endTime 任一缺失）→ 立即返回 error；
//   - HTTP 失败 / 上游非 2xx / YfkResponse code != 200 → 立即返回 error；
//   - data 为空切片 → 仍返回成功（无数据 ≠ 接口失败），由 service 层自行判断。
func (c *YfkDataQueryClient) GetRadioAreaHistoryUserList(
	ctx context.Context,
	mrid, beginTime, endTime string,
	deviceTypes ...string,
) ([]YfkHistoryRecordData, error) {
	if c == nil || c.BaseURL == "" {
		return nil, fmt.Errorf("yfk-common-dataquery 客户端未配置 BaseURL")
	}
	if mrid == "" || beginTime == "" || endTime == "" {
		return nil, fmt.Errorf("真实历史数据入参不完整: mrid/beginTime/endTime 必填")
	}

	// 归一化白名单：去重 + 过滤空串；wanted 为空 → 不过滤。
	wanted := make(map[string]struct{}, len(deviceTypes))
	for _, t := range deviceTypes {
		if t == "" {
			continue
		}
		wanted[t] = struct{}{}
	}

	// 注意 upstream 路径里 "Histroy" 是拼写错误，必须原样保留。
	endpoint := strings.TrimRight(c.BaseURL, "/") + "/monitor/radioArea/getHistroyUserList"
	q := url.Values{}
	q.Set("beginTime", beginTime)
	q.Set("endTime", endTime)
	q.Set("mrid", mrid)

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?"+q.Encode(), nil)
	if err != nil {
		return nil, fmt.Errorf("构造请求失败: %w", err)
	}
	httpReq.Header.Set("Accept", "application/json")

	resp, err := c.HTTP.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("调用 yfk-common-dataquery 失败: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("yfk-common-dataquery 返回错误: status=%d, body=%s", resp.StatusCode, string(respBytes))
	}
	return parseAndFlattenYfkHistoryResp(respBytes, wanted)
}

// GetYcHistoryByCondition 调 das-config-server 的通用遥测历史查询接口（POST JSON）。
//
// 路由：POST {BaseURL}/common/dataquery/history/listHisYcByCondition
// 入参（JSON body，与 config-server 端 dataquery_api.HistoryRecordDTO 对齐）：
//   - mridList ：采集点 mrid 列表（注意是"采集点"级，如 "{设备mrid}:TotW"）；
//   - beginTime / endTime ："yyyy-MM-dd HH:mm:ss"。
//
// 响应与 getHistroyUserList 同一套 YfkResponse 信封 + []HistoryRecordVo 形态，
// 复用 parseAndFlattenYfkHistoryResp 解析；不做 vo.Mrid 分组过滤（入参已是采集点级）。
//
// 失败语义与 GetRadioAreaHistoryUserList 一致：
// BaseURL 为空 / 入参不完整 / HTTP 失败 / 业务 code != 200 → 返回 error；
// data 为空切片 → 仍返回成功。
func (c *YfkDataQueryClient) GetYcHistoryByCondition(
	ctx context.Context,
	mridList []string,
	beginTime, endTime string,
) ([]YfkHistoryRecordData, error) {
	if c == nil || c.BaseURL == "" {
		return nil, fmt.Errorf("yfk-common-dataquery 客户端未配置 BaseURL")
	}
	if len(mridList) == 0 || beginTime == "" || endTime == "" {
		return nil, fmt.Errorf("遥测历史查询入参不完整: mridList/beginTime/endTime 必填")
	}

	endpoint := strings.TrimRight(c.BaseURL, "/") + "/common/dataquery/history/listHisYcByCondition"
	body := map[string]interface{}{
		"mridList":  mridList,
		"beginTime": beginTime,
		"endTime":   endTime,
	}
	bodyBytes, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("构造请求体失败: %w", err)
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(string(bodyBytes)))
	if err != nil {
		return nil, fmt.Errorf("构造请求失败: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Accept", "application/json")

	resp, err := c.HTTP.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("调用 listHisYcByCondition 失败: %w", err)
	}
	defer resp.Body.Close()

	respBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("listHisYcByCondition 返回错误: status=%d, body=%s", resp.StatusCode, string(respBytes))
	}
	// wanted 为 nil：不过滤 vo.Mrid 分组（入参 mridList 已经是采集点级，分组无意义）。
	return parseAndFlattenYfkHistoryResp(respBytes, nil)
}

// parseAndFlattenYfkHistoryResp 解析 YfkResponse 信封并扁平化 data 块为 []YfkHistoryRecordData。
//
//   - wanted 非空时：只保留 vo.Mrid 命中的分组（白名单过滤）；
//   - wanted 为 nil / 空 map：不过滤，全部分组扁平化。
//
// 兼容形态：
//   - data 是 []yfkHistoryRecordVo 列表（主路径，config-server 返回）；
//   - data 直接是 []YfkHistoryRecordData 平铺（无 vo 包装的兜底）。
func parseAndFlattenYfkHistoryResp(respBytes []byte, wanted map[string]struct{}) ([]YfkHistoryRecordData, error) {
	var yfk yfkRadioAreaHistoryResp
	if err := json.Unmarshal(respBytes, &yfk); err != nil {
		return nil, fmt.Errorf("解析响应失败: %w, body=%s", err, string(respBytes))
	}
	if yfk.Code != 200 || !yfk.Success {
		return nil, fmt.Errorf("yfk-common-dataquery 业务失败: code=%d, success=%v, msg=%s", yfk.Code, yfk.Success, yfk.Msg)
	}

	raw, err := json.Marshal(yfk.Data)
	if err != nil {
		return nil, fmt.Errorf("序列化 data 块失败: %w", err)
	}
	var vos []*yfkHistoryRecordVo
	if err := json.Unmarshal(raw, &vos); err != nil {
		var pts []*YfkHistoryRecordData
		if err2 := json.Unmarshal(raw, &pts); err2 == nil {
			vos = []*yfkHistoryRecordVo{{Data: pts}}
		} else {
			return nil, fmt.Errorf("解析 data 块失败: %w, raw=%s", err, string(raw))
		}
	}

	out := make([]YfkHistoryRecordData, 0)
	for _, vo := range vos {
		if vo == nil {
			continue
		}
		if len(wanted) > 0 {
			if _, ok := wanted[vo.Mrid]; !ok {
				continue
			}
		}
		for _, p := range vo.Data {
			if p == nil {
				continue
			}
			out = append(out, *p)
		}
	}
	return out, nil
}
