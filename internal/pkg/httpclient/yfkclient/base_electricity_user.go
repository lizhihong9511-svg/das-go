package yfkclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"git.utapp.cn/das-go/internal/das-config-server/api/electricity_user"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseelectricityuser"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/das-go/internal/pkg/httpclient/api"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
)

type baseElectricityUser struct {
	*baseClient
	addr string
}

func newBaseElectricityUser(c *baseClient) httpclient.BaseElectricityUserService {
	return &baseElectricityUser{
		baseClient: c,
		addr:       c.addr + "/config/base/baseElectricityUser",
	}
}

func (c *baseElectricityUser) GetUserDetailByRadioAreaMrid(ctx context.Context, mrid string, t int) ([]*api.ElectricityUserGroupDTO, error) {
	// 构建 query 参数
	params := url.Values{}
	params.Set("mrid", mrid)
	params.Set("type", fmt.Sprintf("%d", t))

	// 构建完整 URL
	fullURL := fmt.Sprintf("%s/getUserDetailByRadioAreaMrid?%s",
		c.addr,
		params.Encode())
	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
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
func (c *baseElectricityUser) GetUserAndEquipmentDetail(ctx context.Context, mrid string, t int) ([]*api.NewEnergyInfoConfigs, error) {
	params := url.Values{}
	params.Set("mrid", mrid)
	params.Set("type", fmt.Sprintf("%d", t))

	fullURL := fmt.Sprintf("%s/getUserAndEquipmentDetail?%s", c.addr, params.Encode())
	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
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

func (c *baseElectricityUser) GetAllShellBreaker(ctx context.Context, mrid string, t int) ([]*api.BreakerInfoVO, error) {
	params := url.Values{}
	params.Set("mrid", mrid)
	params.Set("type", fmt.Sprintf("%d", t))

	fullURL := fmt.Sprintf("%s/getAllShellBreaker?%s", c.addr, params.Encode())
	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeHttpRequest[[]*api.BreakerInfoVO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

func (c *baseElectricityUser) GetUserDetail(ctx context.Context, userIds []string) ([]*api.ElectricityUserGroupDTO, error) {

	fullURL := fmt.Sprintf("%s/getUserDetail", c.addr)
	// 将 userIds 直接序列化为 JSON 数组作为请求体
	jsonBody, err := json.Marshal(userIds)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", fullURL, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeHttpRequest[[]*api.ElectricityUserGroupDTO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}
func (c *baseElectricityUser) UserBindGraph(ctx context.Context, electricityUserId string, graphId string) (bool, error) {

	params := url.Values{}
	params.Set("electricityUserId", electricityUserId)
	params.Set("graphId", graphId)

	fullURL := fmt.Sprintf("%s/userBindGraph?%s", c.addr, params.Encode())

	req, err := http.NewRequestWithContext(ctx, "GET", fullURL, nil)
	if err != nil {
		return false, err
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeHttpRequest[bool](c.httpClient, req)
	if err != nil {
		return false, errors.WithStack(err)
	}
	return data, nil
}
func (c *baseElectricityUser) ListBaseElectricityUser(ctx context.Context, dto *electricity_user.BaseElectricityUserQueryDTO) ([]*tbaseelectricityuser.TBaseElectricityUser, error) {
	// 序列化为 JSON
	jsonData, err := json.Marshal(dto)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	// 创建 HTTP 请求
	req, err := http.NewRequestWithContext(ctx, "POST", c.addr+"/listBaseElectricityUser", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, errors.WithStack(err)
	}
	req.Header.Set("Content-Type", "application/json")

	// 发送请求并解析响应
	return executeHttpRequest[[]*tbaseelectricityuser.TBaseElectricityUser](c.httpClient, req)
}