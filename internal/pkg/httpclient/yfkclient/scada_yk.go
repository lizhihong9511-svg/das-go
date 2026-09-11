package yfkclient

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
)

/**
 * @author wangshuo1
 * @time 2026/6/17 15:21
 * @desc
 * @version 1.0
 */

type scadaYk struct {
	*baseClient
	addr string
}

func newScadaYk(c *baseClient) httpclient.ScadaYkService {
	return &scadaYk{
		baseClient: c,
		addr:       c.addr + "/config/scada/yk",
	}
}

func (s scadaYk) Page(ctx context.Context, dto *scada_api.ScadaYkPageQueryDTO) ([]*scada_api.YkPageVO, error) {
	// 1. 拼接请求查询参数
	params := url.Values{}

	// 分页参数
	if dto.Page != nil {
		params.Set("page", strconv.FormatInt(*dto.Page, 10))
	}
	if dto.Rows != nil {
		params.Set("rows", strconv.FormatInt(*dto.Rows, 10))
	}

	// 字符串类参数，非空才拼接
	if dto.StationMrid != "" {
		params.Set("stationMrid", dto.StationMrid)
	}
	if dto.EquipmentMrid != "" {
		params.Set("equipmentMrid", dto.EquipmentMrid)
	}
	if dto.EquipmentName != "" {
		params.Set("equipmentName", dto.EquipmentName)
	}
	if dto.FeederMrid != "" {
		params.Set("feederMrid", dto.FeederMrid)
	}
	if dto.RadioAreaMrid != "" {
		params.Set("radioAreaMrid", dto.RadioAreaMrid)
	}
	if dto.Keyword != "" {
		params.Set("keyword", dto.Keyword)
	}

	// 指针数值类型，不为nil则拼接
	if dto.Type != nil {
		params.Set("type", strconv.FormatInt(*dto.Type, 10))
	}
	if dto.SourceType != nil {
		params.Set("sourceType", strconv.FormatInt(*dto.SourceType, 10))
	}

	// mridList 数组参数，多个值同名key拼接
	for _, mrid := range dto.MridList {
		if mrid != nil && *mrid != "" {
			params.Add("mridList", *mrid)
		}
	}

	// 2. 拼接完整请求地址
	fullURL := fmt.Sprintf("%s/getDtYkPage?%s", s.addr, params.Encode())

	// 3. 构建GET请求
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return nil, err
	}

	respData, err := executeHttpRequest[[]*scada_api.YkPageVO](s.httpClient, req)
	if err != nil {
		return nil, err
	}

	return respData, nil
}