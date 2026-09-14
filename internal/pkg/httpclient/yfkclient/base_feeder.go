package yfkclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"git.utapp.cn/das-go/internal/das-config-server/api/feeder"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasefeeder"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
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

func (c *baseFeeder) ListByMridList(ctx context.Context, data *feeder.FeederQueryDTO) ([]*tbasefeeder.TBaseFeeder, error) {
	// 序列化为 JSON
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	// 创建 HTTP 请求
	req, err := http.NewRequestWithContext(ctx, "POST", c.addr+"/listByMridList", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, errors.WithStack(err)
	}
	req.Header.Set("Content-Type", "application/json")

	// 发送请求并解析响应
	resp, err := executeHttpRequest[[]*tbasefeeder.TBaseFeeder](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return resp, nil
}

func (b baseFeeder) GetFeeder(ctx context.Context, mrid string) (*tbasefeeder.TBaseFeeder, error) {
	// 构建 query 参数
	params := url.Values{}
	params.Set("feedrId", mrid)
	// 构建完整 URL
	fullURL := fmt.Sprintf("%s/getFeeder?%s",
		b.addr,
		params.Encode())

	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, err
	}
	// 发送请求并解析响应
	return executeHttpRequest[*tbasefeeder.TBaseFeeder](b.httpClient, req)

}