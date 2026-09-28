package yfkclient

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"

	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
)

type scadaYx struct {
	*baseClient
	addr string
}

func newScadaYx(c *baseClient) httpclient.ScadaYxService {
	return &scadaYx{
		baseClient: c,
		addr:       c.addr + "/config/scada/yx",
	}
}

func (s scadaYx) FindByMrid(ctx context.Context, mrid string) (*scada_api.YxPageVO, error) {
	reqBody := map[string]string{
		"mrids": mrid,
	}
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.addr+"/findByMrid", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, errors.WithStack(err)
	}
	respData, err := executeHttpRequest[*scada_api.YxPageVO](s.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return respData, nil
}
