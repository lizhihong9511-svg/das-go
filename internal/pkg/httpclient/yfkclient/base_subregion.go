package yfkclient

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"git.utapp.cn/das-go/internal/das-config-server/api/subregion"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
)

/**
 * @author wangshuo1
 * @time 2026/6/16 15:38
 * @desc
 * @version 1.0
 */

type subregionConfig struct {
	*baseClient
	addr1 string
	addr2 string
}

func newSubregionConfig(c *baseClient) httpclient.BaseSubregionService {
	return &subregionConfig{
		baseClient: c,
		addr1:      c.addr + "/config/base/subregion",
		addr2:      c.addr + "/config/tree/base",
	}
}

func (s subregionConfig) GetRouteByMrid(ctx context.Context, mrid string, tmp string) (*subregion.RouteVo, error) {
	// 构建 query 参数
	params := url.Values{}
	params.Set("mrid", mrid)
	params.Set("type", tmp)
	// 构建完整 URL
	fullURL := fmt.Sprintf("%s/getRouteByMrid?%s",
		s.addr2,
		params.Encode())

	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, err
	}
	// 发送请求并解析响应
	return executeHttpRequest[*subregion.RouteVo](s.httpClient, req)
}