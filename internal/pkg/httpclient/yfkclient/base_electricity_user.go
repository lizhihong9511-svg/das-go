package yfkclient

import (
	"fmt"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/das-go/internal/pkg/httpclient/api"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"net/http"
	"net/url"
)

type baseElectricityUser struct {
	*baseClient
}

func newBaseElectricityUser(c *baseClient) httpclient.BaseElectricityUserService {
	return &baseElectricityUser{
		baseClient: c,
	}
}

func (c *baseElectricityUser) GetUserDetailByRadioAreaMrid(mrid string, t int) ([]*api.ElectricityUserGroupDTO, error) {
	// 构建 query 参数
	params := url.Values{}
	params.Set("mrid", mrid)
	params.Set("type", fmt.Sprintf("%d", t))

	// 构建完整 URL
	fullURL := fmt.Sprintf("%s/config/base/baseElectricityUser/getUserDetailByRadioAreaMrid?%s",
		c.addr,
		params.Encode())
	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	// 发送请求并解析响应
	data, err := executeHttpRequest[[]*api.ElectricityUserGroupDTO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}
func (c *baseElectricityUser) GetUserAndEquipmentDetail(mrid string, t int) ([]*api.NewEnergyInfoConfigs, error) {
	params := url.Values{}
	params.Set("mrid", mrid)
	params.Set("type", fmt.Sprintf("%d", t))

	fullURL := fmt.Sprintf("%s/config/base/baseElectricityUser/getUserAndEquipmentDetail?%s",
		c.addr,
		params.Encode())
	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeHttpRequest[[]*api.NewEnergyInfoConfigs](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}
