package yfkclient

import (
	"bytes"
	"encoding/json"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/das-go/internal/pkg/httpclient/api"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"net/http"
)

type queryEquipment struct {
	*baseClient
}

func newQueryEquipment(c *baseClient) httpclient.QueryEquipmentService {
	return &queryEquipment{
		baseClient: c,
	}
}

func (c *queryEquipment) ListAllBindSecondEquipment(params *api.BindSecondFeederDTO) ([]*api.BindSecondEquipment, error) {
	// 序列化为 JSON
	jsonData, err := json.Marshal(params)
	if err != nil {
		return nil, err
	}
	// 创建 HTTP 请求
	req, err := http.NewRequest("POST", c.addr+"/queryEquipment/listAllBindSecondEquipment", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	data, err := executeHttpRequest[[]*api.BindSecondEquipment](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}
