package yfkclient

import (
	"bytes"
	"encoding/json"
	"git.utapp.cn/das-go/internal/das-config-server/api/radio_area"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"net/http"
)

type baseRadioArea struct {
	*baseClient
	addr string
}

func newBaseRadioArea(c *baseClient) httpclient.BaseRadioAreaService {
	return &baseRadioArea{
		baseClient: c,
		addr:       c.addr + "/config/base/baseRadioArea",
	}
}

func (c *baseRadioArea) List(data *radio_area.RadioAreaQueryDTO) ([]*radio_area.BaseRadioAreaDTO, error) {
	// 序列化为 JSON
	jsonData, err := json.Marshal(data)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	// 创建 HTTP 请求
	req, err := http.NewRequest("POST", c.addr+"/list", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, errors.WithStack(err)
	}
	req.Header.Set("Content-Type", "application/json")

	// 发送请求并解析响应
	resp, err := executeHttpRequest[[]*radio_area.BaseRadioAreaDTO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return resp, nil
}
