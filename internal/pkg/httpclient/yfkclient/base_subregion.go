package yfkclient

import (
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
	addr string
}

func newSubregionConfig(c *baseClient) httpclient.BaseSubregionService {
	return &subregionConfig{
		baseClient: c,
		addr:       c.addr + "/config/base/subregion",
	}
}

func (s subregionConfig) GetRouteByMrid(mrid string, tmp string) (*subregion.RouteVo, error) {
	// 构建 query 参数
	params := url.Values{}
	params.Set("mrid", mrid)
	params.Set("type", tmp)
	// 构建完整 URL
	fullURL := fmt.Sprintf("%s/getRouteByMrid?%s",
		s.addr,
		params.Encode())

	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return nil, err
	}
	// 发送请求并解析响应
	return executeHttpRequest[*subregion.RouteVo](s.httpClient, req)
}
