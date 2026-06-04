package yfkclient

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasefeeder"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"net/http"
	"net/url"
)

type baseFeeder struct {
	*baseClient
	addr string
}

func newBaseFeeder(c *baseClient) httpclient.BaseFeederService {
	return &baseFeeder{
		baseClient: c,
		addr:       c.addr + "/config/base/feeder",
	}
}
func (b baseFeeder) GetFeeder(mrid string) (*tbasefeeder.TBaseFeeder, error) {
	// 构建 query 参数
	params := url.Values{}
	params.Set("feedrId", mrid)
	// 构建完整 URL
	fullURL := fmt.Sprintf("%s/getFeeder?%s",
		b.addr,
		params.Encode())

	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return nil, err
	}
	// 发送请求并解析响应
	return executeHttpRequest[*tbasefeeder.TBaseFeeder](b.httpClient, req)

}
