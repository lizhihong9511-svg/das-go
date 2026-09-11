package yfkclient

import (
	"context"
	"net/http"
	"net/url"

	"git.utapp.cn/das-go/internal/das-config-server/api/power_area"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasepowerarea"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
)

type basePowerArea struct {
	*baseClient
	addr string
}

func newBasePowerArea(c *baseClient) httpclient.BasePowerAreaClient {
	return &basePowerArea{
		baseClient: c,
		addr:       c.addr + "/config/base/power/area",
	}
}

func (c *basePowerArea) List(ctx context.Context, data *power_area.PowerAreaQueryDTO) ([]*tbasepowerarea.TBasePowerArea, error) {
	queryParams := url.Values{}
	if data.SubregionMrid != "" {
		queryParams.Set("subregionMrid", data.SubregionMrid)
	}
	if data.FeederMrid != "" {
		queryParams.Set("feederMrid", data.FeederMrid)
	}
	if data.RadioAreaMrid != "" {
		queryParams.Set("radioAreaMrid", data.RadioAreaMrid)
	}
	if data.StationMrid != "" {
		queryParams.Set("stationMrid", data.StationMrid)
	}
	if data.RegionMrid != "" {
		queryParams.Set("regionMrid", data.RegionMrid)
	}
	if data.Keyword != "" {
		queryParams.Set("keyword", data.Keyword)
	}

	u := c.addr + "/list"
	if len(queryParams) > 0 {
		u = u + "?" + queryParams.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	resp, err := executeHttpRequest[[]*tbasepowerarea.TBasePowerArea](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return resp, nil
}