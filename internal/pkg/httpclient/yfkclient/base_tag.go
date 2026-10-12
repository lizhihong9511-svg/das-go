package yfkclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"git.utapp.cn/das-go/internal/das-basic-server/api"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
)

type baseTagClient struct {
	*baseClient
	addr string
}

func newBaseTag(c *baseClient) httpclient.BaseTagService {
	return &baseTagClient{
		baseClient: c,
		addr:       c.addr + "/config/tag",
	}
}

func (c *baseTagClient) GetById(ctx context.Context, mrid string) (*api.BaseTagDTO, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("%s/getById?mrid=%s", c.addr, mrid), nil)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	data, err := executeHttpRequest[*api.BaseTagDTO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

func (c *baseTagClient) GetBatchByIds(ctx context.Context, mrids []string) ([]*api.BaseTagDTO, error) {
	reqBody := struct {
		Mrids []string `json:"mrids"`
	}{Mrids: mrids}
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", c.addr+"/getBatchByIds", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, errors.WithStack(err)
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeHttpRequest[[]*api.BaseTagDTO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}
