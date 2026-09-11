package yfkclient

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/das-go/internal/pkg/httpclient/api"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
)

type settingClient struct {
	*baseClient
}

func newSettingClient(c *baseClient) httpclient.SettingService {
	return &settingClient{
		baseClient: c,
	}
}
func (c *settingClient) Page(ctx context.Context, page, rows int, code, name, value, groups string) ([]*api.Setting, error) {
	// 构建 query 参数
	params := url.Values{}
	params.Set("page", strconv.Itoa(page))
	params.Set("rows", strconv.Itoa(rows))
	params.Set("code", code)
	params.Set("name", name)
	params.Set("value", value)
	params.Set("groups", groups)
	// 构建完整 URL
	fullURL := fmt.Sprintf("%s/config/sys/setting/page?%s",
		c.addr,
		params.Encode())

	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, err
	}

	// 发送请求并解析响应
	data, err := executeHttpRequest[[]*api.Setting](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	return data, nil
}