package yfkclient

import (
	"context"
	"net/http"

	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/das-go/internal/pkg/httpclient/api"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
)

type baseEquipmentType struct {
	*baseClient
}

func newBaseEquipmentType(c *baseClient) httpclient.BaseEquipmentTypeService {
	return &baseEquipmentType{
		baseClient: c,
	}
}

func (c *baseEquipmentType) QueryModel(ctx context.Context) ([]*api.BaseEquipmentTypeDto, error) {
	// 创建 HTTP 请求
	req, err := http.NewRequestWithContext(ctx, "GET", c.addr+"/config/param/base/equipment/type/queryModel", nil)
	if err != nil {
		return nil, err
	}
	data, err := executeHttpRequest[[]*api.BaseEquipmentTypeDto](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}