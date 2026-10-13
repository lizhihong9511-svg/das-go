package yfkclient

import (
	"context"
	"fmt"
	"net/http"

	"git.utapp.cn/das-go/internal/das-config-server/api/station"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
)

type baseStation struct {
	*baseClient
	addr string
}

func newBaseStation(c *baseClient) httpclient.BaseStationService {
	return &baseStation{
		baseClient: c,
		addr:       c.addr + "/config/base/station",
	}
}

func (c *baseStation) GetById(ctx context.Context, mrid string) (*station.StationPageVO, error) {
	req, err := http.NewRequestWithContext(ctx, "POST", fmt.Sprintf("%s/getByStationId?mrid=%s", c.addr, mrid), nil)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	data, err := executeHttpRequest[*station.StationPageVO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}
