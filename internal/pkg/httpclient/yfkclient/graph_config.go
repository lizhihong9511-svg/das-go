package yfkclient

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"

	das_config_api "git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
)

type graphConfig struct {
	*baseClient
	addr string
}

func newGraphConfig(c *baseClient) httpclient.GraphConfigService {
	return &graphConfig{
		baseClient: c,
		addr:       c.addr + "/config/base/graph",
	}
}
func (c *graphConfig) UpdateGraphId(ctx context.Context, dto *das_config_api.UpdateGraphIdDTO) (bool, error) {
	// 序列化为 JSON
	jsonData, err := json.Marshal(dto)
	if err != nil {
		return false, errors.WithStack(err)
	}

	// 创建 HTTP 请求
	req, err := http.NewRequestWithContext(ctx, "POST", c.addr+"/updateGraphId", bytes.NewBuffer(jsonData))
	if err != nil {
		return false, errors.WithStack(err)
	}
	req.Header.Set("Content-Type", "application/json")

	// 发送请求并解析响应
	ok, err := executeHttpRequest[bool](c.httpClient, req)
	if err != nil {
		return false, errors.WithStack(err)
	}
	if !ok {
		return false, errors.New("更新图形配置失败")
	}
	return true, nil
}
func (c *graphConfig) GetBalanceConfig(ctx context.Context, dto *das_config_api.ActiveBalanceDTO) (*das_config_api.ActiveBalanceVO, error) {
	// 序列化为 JSON
	jsonData, err := json.Marshal(dto)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	// 创建 HTTP 请求
	req, err := http.NewRequestWithContext(ctx, "POST", c.addr+"/getBalanceConfig", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, errors.WithStack(err)
	}
	req.Header.Set("Content-Type", "application/json")

	// 发送请求并解析响应
	data, err := executeHttpRequest[*das_config_api.ActiveBalanceVO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}