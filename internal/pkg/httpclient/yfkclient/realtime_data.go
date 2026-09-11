package yfkclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"git.utapp.cn/das-go/internal/das-config-server/api/dataquery_api"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
)

/**
 * @author wangshuo1
 * @time 2026/6/5 10:10
 * @desc
 * @version 1.0
 */

type realtimeDataQuery struct {
	*baseClient
	addr string
}

func newRealtimeDataQuery(c *baseClient) httpclient.RealtimeDataQueryService {
	return &realtimeDataQuery{
		baseClient: c,
		addr:       c.addr + "/common/dataquery/realtime",
	}
}

func (r realtimeDataQuery) GetRealtimeData(ctx context.Context, typeParam string, mridList string) (*dataquery_api.RealTimeData, error) {
	reqBody := map[string]string{
		"type":     typeParam,
		"mridList": mridList,
	}
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, r.addr+"/data", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	respData, err := executeHttpRequest[*dataquery_api.RealTimeData](r.httpClient, req)
	if err != nil {
		return nil, err
	}
	return respData, nil
}

func (r realtimeDataQuery) GetDtYxPage(ctx context.Context, yxPageQueryDTO dataquery_api.YxPageQueryDTO) ([]*dataquery_api.YxPageVo, error) {
	// 1. 拼接请求查询参数
	params := url.Values{}
	params.Set("page", strconv.Itoa(yxPageQueryDTO.Page))
	params.Set("rows", strconv.Itoa(yxPageQueryDTO.Rows))

	if yxPageQueryDTO.StationMrid != "" {
		params.Set("stationMrid", yxPageQueryDTO.StationMrid)
	}
	if yxPageQueryDTO.BayMrids != "" {
		params.Set("bayMrids", yxPageQueryDTO.BayMrids)
	}
	if yxPageQueryDTO.EquipmentMrids != "" {
		params.Set("equipmentMrids", yxPageQueryDTO.EquipmentMrids)
	}
	if yxPageQueryDTO.Types != "" {
		params.Set("types", yxPageQueryDTO.Types)
	}
	if yxPageQueryDTO.Keyword != "" {
		params.Set("keyword", yxPageQueryDTO.Keyword)
	}
	if yxPageQueryDTO.SourceType != 0 {
		params.Set("sourceType", strconv.Itoa(yxPageQueryDTO.SourceType))
	}

	// 2. 拼接完整请求地址
	fullURL := fmt.Sprintf("%s/getDtYxPage?%s", r.addr, params.Encode())

	// 3. 构建GET请求
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return nil, err
	}

	// 4. 发起请求，泛型解析返回统一分页结果
	respData, err := executeHttpRequest[[]*dataquery_api.YxPageVo](r.httpClient, req)
	if err != nil {
		return nil, err
	}

	return respData, nil
}