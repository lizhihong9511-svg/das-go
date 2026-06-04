package yfkclient

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/radio_area"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"net/http"
	"net/url"
	"strconv"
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
	params := url.Values{}
	params.Set("regionMrid", data.RegionMrid)
	params.Set("subregionMrid", data.SubregionMrid)
	params.Set("stationMrid", data.StationMrid)
	params.Set("feederMrid", data.FeederMrid)
	params.Set("areaMrid", data.AreaMrid)
	params.Set("subregionChildMrid", data.SubregionChildMrid)
	params.Set("gridMrid", data.GridMrid)
	params.Set("gridUnitMrid", data.GridUnitMrid)
	params.Set("keyword", data.Keyword)

	// 处理切片类型的参数
	for _, v := range data.TypeList {
		params.Add("typeList", strconv.FormatInt(*v, 10))
	}
	for _, v := range data.StationList {
		params.Add("stationList", v)
	}
	for _, v := range data.MridSet {
		params.Add("mridSet", v)
	}

	// 构建完整 URL
	fullURL := fmt.Sprintf("%s/list?%s",
		c.addr,
		params.Encode())
	// 创建 HTTP 请求
	req, err := http.NewRequest("GET", fullURL, nil)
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
