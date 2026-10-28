package yfkclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"

	equipmentapi "git.utapp.cn/das-go/internal/das-config-server/api/equipment"
	"git.utapp.cn/das-go/internal/pkg/bizerr"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/das-go/internal/pkg/httpclient/api"
	"git.utapp.cn/das-go/internal/pkg/locale"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
)

type equipment struct {
	*baseClient
	addr string
}

func newEquipment(c *baseClient) httpclient.EquipmentService {
	return &equipment{
		baseClient: c,
		addr:       c.addr + "/config/base/equipment",
	}
}

func (c *equipment) QueryRadioAreaPTFList(ctx context.Context, ids []string) ([]*api.PowerTransformerDTO, error) {
	// 序列化为 JSON
	jsonData, err := json.Marshal(ids)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	// 创建 HTTP 请求
	req, err := http.NewRequestWithContext(ctx, "POST", c.addr+"/queryRadioAreaPTFList", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, errors.WithStack(err)
	}
	req.Header.Set("Content-Type", "application/json")

	// 发送请求并解析响应
	data, err := executeHttpRequest[[]*api.SpecificPowerTransformer](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	// 转换为 PowerTransformerDTO
	var powerTransformerDTOS []*api.PowerTransformerDTO
	for _, item := range data {
		powerTransformerDTO := &api.PowerTransformerDTO{
			PowerTransformerId:   item.PowerTransformerId,
			PowerTransformerName: item.PowerTransformerName,
			RadioAreaMrid:        item.RadioAreaMrid,
		}
		powerTransformerDTOS = append(powerTransformerDTOS, powerTransformerDTO)
	}

	return powerTransformerDTOS, nil
}

func (c *equipment) ImportEquipment(ctx context.Context, data *api.ImportEquipmentDto) error {
	// 序列化为 JSON
	jsonData, err := json.Marshal(data)
	if err != nil {
		return errors.WithStack(err)
	}

	// 创建 HTTP 请求
	req, err := http.NewRequestWithContext(ctx, "POST", c.addr+"/importEquipment", bytes.NewBuffer(jsonData))
	if err != nil {
		return errors.WithStack(err)
	}
	req.Header.Set("Content-Type", "application/json")

	// 发送请求并解析响应
	ok, err := executeHttpRequest[bool](c.httpClient, req)
	if err != nil {
		return errors.WithStack(err)
	}
	if !ok {
		return errors.New("生成模型台账、点表失败")
	}
	return nil
}

func (c *equipment) ListLedgerCaseByEquipmentMrid(ctx context.Context, equipmentMrid string, psrType *string) (*api.BaseEquipmentSmalltypeDto, error) {
	url := c.addr + "/listLedgerCaseByEquipmentMrid?mrid=" + equipmentMrid
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	resp, err := executeHttpRequest[*api.BaseEquipmentSmalltypeDto](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	if resp == nil {
		return nil, errors.New("获取设备台账模板信息为空")
	}

	return resp, nil
}

func (c *equipment) ListVo(ctx context.Context, mrid string) (*equipmentapi.EquipmentPageVO, error) {
	// 1. 拼接GET请求地址（把mrid作为URL参数传递）
	url := c.addr + "/listVo?mrid=" + mrid

	// 2. 创建GET请求
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	// 3. 发送请求并解析响应为 EquipmentPageVO 结构体
	resp, err := executeHttpRequest[*equipmentapi.EquipmentPageVO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	// 4. 校验返回结果
	if resp == nil {
		return nil, errors.New("获取设备列表信息为空")
	}

	return resp, nil
}

func (c *equipment) QueryEquipmentRatedCurrent(ctx context.Context, equipmentIdList []string) ([]*equipmentapi.EquipmentRatedCurrent, error) {
	fullURL := fmt.Sprintf("%s/queryEquipmentRatedCurrent", c.addr)
	// 将 userIds 直接序列化为 JSON 数组作为请求体
	jsonBody, err := json.Marshal(equipmentIdList)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", fullURL, bytes.NewBuffer(jsonBody))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeHttpRequest[[]*equipmentapi.EquipmentRatedCurrent](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

func (c *equipment) List(ctx context.Context, dto *equipmentapi.EquipmentQueryOneDTO) ([]*equipmentapi.EquipmentVO, error) {
	u := c.addr + "/list"
	queryParams := url.Values{}
	if dto.StationMrid != "" {
		queryParams.Set("stationMrid", dto.StationMrid)
	}
	if dto.BayMrid != "" {
		queryParams.Set("bayMrid", dto.BayMrid)
	}
	if dto.Equclassid != nil {
		queryParams.Set("equclassid", strconv.FormatInt(*dto.Equclassid, 10))
	}
	if dto.EquipmentType != 0 {
		queryParams.Set("equipmentType", strconv.FormatInt(dto.EquipmentType, 10))
	}
	if dto.EquipmentSmallType != nil {
		queryParams.Set("equipmentSmallType", strconv.FormatInt(*dto.EquipmentSmallType, 10))
	}
	if dto.VoltageBaseMrid != "" {
		queryParams.Set("voltageBaseMrid", dto.VoltageBaseMrid)
	}
	if dto.ProfessionType != nil {
		queryParams.Set("professionType", strconv.FormatInt(*dto.ProfessionType, 10))
	}
	if dto.Keyword != "" {
		queryParams.Set("keyword", dto.Keyword)
	}
	if dto.RegionMrid != "" {
		queryParams.Set("regionMrid", dto.RegionMrid)
	}
	if dto.SubregionMrid != "" {
		queryParams.Set("subregionMrid", dto.SubregionMrid)
	}
	if dto.FeederMrid != "" {
		queryParams.Set("feederMrid", dto.FeederMrid)
	}
	if dto.AreaMrid != "" {
		queryParams.Set("areaMrid", dto.AreaMrid)
	}
	if dto.GridMrid != "" {
		queryParams.Set("gridMrid", dto.GridMrid)
	}
	if dto.GridUnitMrid != "" {
		queryParams.Set("gridUnitMrid", dto.GridUnitMrid)
	}
	if dto.RadioAreaMrid != "" {
		queryParams.Set("radioAreaMrid", dto.RadioAreaMrid)
	}
	if dto.ElectricityUserMrid != "" {
		queryParams.Set("electricityUserMrid", dto.ElectricityUserMrid)
	}
	if dto.Ip != "" {
		queryParams.Set("ip", dto.Ip)
	}
	for _, v := range dto.EquipmentTypeList {
		queryParams.Add("equipmentTypeList", strconv.FormatInt(v, 10))
	}
	for _, v := range dto.EquipmentSmallTypeList {
		queryParams.Add("equipmentSmallTypeList", strconv.FormatInt(v, 10))
	}
	if len(queryParams) > 0 {
		u = u + "?" + queryParams.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	resp, err := executeHttpRequest[[]*equipmentapi.EquipmentVO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	return resp, nil
}

func (c *equipment) PageOneNew(ctx context.Context, dto *equipmentapi.EquipmentQueryNewDTO) ([]*equipmentapi.EquipmentPageVO, int, error) {
	return c.pageNew(ctx, "/pageOneNew", dto)
}

func (c *equipment) PageSecondNew(ctx context.Context, dto *equipmentapi.EquipmentQueryNewDTO) ([]*equipmentapi.EquipmentPageVO, int, error) {
	return c.pageNew(ctx, "/pageSecondNew", dto)
}

func (c *equipment) pageNew(ctx context.Context, path string, dto *equipmentapi.EquipmentQueryNewDTO) ([]*equipmentapi.EquipmentPageVO, int, error) {
	params := url.Values{}
	if dto.Page != nil {
		params.Set("page", strconv.FormatInt(*dto.Page, 10))
	}
	if dto.Rows != nil {
		params.Set("rows", strconv.FormatInt(*dto.Rows, 10))
	}
	if dto.SubregionMrid != "" {
		params.Set("subregionMrid", dto.SubregionMrid)
	}
	if dto.StationMrid != "" {
		params.Set("stationMrid", dto.StationMrid)
	}
	if dto.FeederMrid != "" {
		params.Set("feederMrid", dto.FeederMrid)
	}
	if dto.RadioAreaMrid != "" {
		params.Set("radioAreaMrid", dto.RadioAreaMrid)
	}
	if dto.ParentMrid != "" {
		params.Set("parentMrid", dto.ParentMrid)
	}
	if dto.RtuMrid != "" {
		params.Set("rtuMrid", dto.RtuMrid)
	}
	if dto.EquipmentType != nil {
		params.Set("equipmentType", strconv.FormatInt(*dto.EquipmentType, 10))
	}
	if dto.SnId != "" {
		params.Set("snId", dto.SnId)
	}
	if dto.EquipmentSmallType != nil {
		params.Set("equipmentSmallType", strconv.FormatInt(*dto.EquipmentSmallType, 10))
	}
	if dto.ElectricityUserMrid != "" {
		params.Set("electricityUserMrid", dto.ElectricityUserMrid)
	}
	if dto.Keyword != "" {
		params.Set("keyword", dto.Keyword)
	}

	fullURL := c.addr + path
	if len(params) > 0 {
		fullURL = fullURL + "?" + params.Encode()
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fullURL, nil)
	if err != nil {
		return nil, 0, errors.WithStack(err)
	}

	var respBody []byte
	prepareInternalRequest(req)
	if contentType := req.Header.Get("Content-Type"); contentType == "" {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	respBody, err = io.ReadAll(resp.Body)
	if err != nil {
		return nil, 0, err
	}

	var responseData struct {
		Code    int                             `json:"code"`
		Msg     string                          `json:"msg"`
		Data    []*equipmentapi.EquipmentPageVO `json:"data"`
		Success bool                            `json:"success"`
		Pages   int                             `json:"pages"`
		Total   int                             `json:"total"`
	}
	if err := json.Unmarshal(respBody, &responseData); err != nil {
		return nil, 0, err
	}
	if responseData.Code != 200 {
		errMsg := responseData.Msg
		if errMsg == "" {
			errMsg = "请求失败:" + req.URL.Path
		}
		remote := bizerr.NewRemote(resp, req, responseData.Code, errMsg, "das-config-server", false)
		if responseData.Msg == "" {
			// The fallback text is generated here, independently of downstream metadata.
			remote.Language = locale.Chinese
		}
		return nil, 0, remote
	}
	return responseData.Data, responseData.Total, nil
}
