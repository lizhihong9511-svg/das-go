package yfkclient

import (
	"context"
	"fmt"
	"net/http"
	"net/url"

	"git.utapp.cn/das-go/internal/das-config-server/api/radio_area"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseradioarea"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
)

type baseRadioArea struct {
	*baseClient
	addr string
}

func newBaseRadioArea(c *baseClient) httpclient.BaseRadioAreaClient {
	return &baseRadioArea{
		baseClient: c,
		addr:       c.addr + "/config/base/baseRadioArea",
	}
}
func (c *baseRadioArea) ListByFeederHasTransfer(ctx context.Context, feederMrid string) ([]*radio_area.RadioAreaTransformerVO, error) {
	u := c.addr + "/listByFeederHasTransfer"
	queryParams := url.Values{}
	queryParams.Set("feederMrid", feederMrid)

	if len(queryParams) > 0 {
		u = u + "?" + queryParams.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	resp, err := executeHttpRequest[[]*radio_area.RadioAreaTransformerVO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return resp, nil
}
func (c *baseRadioArea) List(ctx context.Context, data *radio_area.RadioAreaQueryDTO) ([]*radio_area.BaseRadioAreaDTO, error) {
	u := c.addr + "/list"
	queryParams := url.Values{}
	if data.RegionMrid != "" {
		queryParams.Set("regionMrid", data.RegionMrid)
	}
	if data.SubregionMrid != "" {
		queryParams.Set("subregionMrid", data.SubregionMrid)
	}
	if data.StationMrid != "" {
		queryParams.Set("stationMrid", data.StationMrid)
	}
	if data.FeederMrid != "" {
		queryParams.Set("feederMrid", data.FeederMrid)
	}
	if data.AreaMrid != "" {
		queryParams.Set("areaMrid", data.AreaMrid)
	}
	if data.SubregionChildMrid != "" {
		queryParams.Set("subregionChildMrid", data.SubregionChildMrid)
	}
	if data.GridMrid != "" {
		queryParams.Set("gridMrid", data.GridMrid)
	}
	if data.GridUnitMrid != "" {
		queryParams.Set("gridUnitMrid", data.GridUnitMrid)
	}
	if data.Keyword != "" {
		queryParams.Set("keyword", data.Keyword)
	}
	for _, t := range data.TypeList {
		if t != nil {
			queryParams.Add("typeList", fmt.Sprintf("%d", *t))
		}
	}
	for _, s := range data.StationList {
		queryParams.Add("stationList", s)
	}
	for _, m := range data.MridSet {
		queryParams.Add("mridSet", m)
	}
	if len(queryParams) > 0 {
		u = u + "?" + queryParams.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	resp, err := executeHttpRequest[[]*radio_area.BaseRadioAreaDTO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return resp, nil
}

func (c *baseRadioArea) GetRadioAreaById(ctx context.Context, mrid string) (*tbaseradioarea.TBaseRadioArea, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", c.addr+"/getRadioAreaById?mrid="+mrid, nil)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	resp, err := executeHttpRequest[*tbaseradioarea.TBaseRadioArea](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return resp, nil
}