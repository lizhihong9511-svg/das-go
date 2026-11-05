package yfkclient

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/url"

	das_config_api "git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/dataquery_api"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/das-go/internal/pkg/httpclient/api"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
)

type queryEquipment struct {
	*baseClient
}

func newQueryEquipment(c *baseClient) httpclient.QueryEquipmentService {
	return &queryEquipment{
		baseClient: c,
	}
}

func (c *queryEquipment) ListSwitch(ctx context.Context, params *api.SwitchQueryVO) ([]*api.SwitchEquipmentVO, error) {
	jsonData, err := json.Marshal(params)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", c.addr+"/queryEquipment/listSwitch", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	data, err := executeHttpRequest[[]*api.SwitchEquipmentVO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

func (c *queryEquipment) GetListByTypes(ctx context.Context, params *api.GetListByTypesDTO) ([]*api.BaseEquipment, error) {
	u := c.addr + "/config/base/equipment/getListByTypes"
	queryParams := url.Values{}
	if params.StationMrid != "" {
		queryParams.Set("stationMrid", params.StationMrid)
	}
	if params.FeederMrid != "" {
		queryParams.Set("feederMrid", params.FeederMrid)
	}
	if params.RadioAreaMrid != "" {
		queryParams.Set("radioAreaMrid", params.RadioAreaMrid)
	}
	for _, t := range params.Types {
		queryParams.Add("types", t)
	}
	if len(queryParams) > 0 {
		u = u + "?" + queryParams.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return nil, err
	}
	data, err := executeHttpRequest[[]*api.BaseEquipment](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

func (c *queryEquipment) ListAllBindSecondEquipment(ctx context.Context, params *api.BindSecondFeederDTO) ([]*api.BindSecondEquipment, error) {
	// 序列化为 JSON
	jsonData, err := json.Marshal(params)
	if err != nil {
		return nil, err
	}
	// 创建 HTTP 请求
	req, err := http.NewRequestWithContext(ctx, "POST", c.addr+"/queryEquipment/listAllBindSecondEquipment", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, err
	}
	data, err := executeHttpRequest[[]*api.BindSecondEquipment](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

func (c *queryEquipment) GetStatisticData(ctx context.Context, stationMrid, feederMrid, radioAreaMrid string) (*api.StatisticsDataVO, error) {
	u := c.addr + "/common/dataquery/realtime/getStatisticData"
	req, err := http.NewRequestWithContext(ctx, "GET", u+"?stationMrid="+url.QueryEscape(stationMrid)+"&feederMrid="+url.QueryEscape(feederMrid)+"&radioAreaMrid="+url.QueryEscape(radioAreaMrid), nil)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	resp, err := executeHttpRequest[*api.StatisticsDataVO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return resp, nil
}

func (c *queryEquipment) ListPointInfoByDevices(ctx context.Context, params *api.ObjectDataDTO) ([]*api.DeviceObject, error) {
	jsonData, err := json.Marshal(params)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	req, err := http.NewRequestWithContext(ctx, "POST", c.addr+"/config/peiwang/devices/dataquery/listPointInfoByDevices", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, errors.WithStack(err)
	}
	req.Header.Set("Content-Type", "application/json")
	data, err := executeHttpRequest[[]*api.DeviceObject](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

func (c *queryEquipment) GetDtYc(ctx context.Context, stationMrid, bayMrids, equipmentMrids, types, keyword string) ([]*api.YcPageVo, error) {
	u := c.addr + "/common/dataquery/realtime/getDtYc"
	queryParams := url.Values{}
	if stationMrid != "" {
		queryParams.Set("stationMrid", stationMrid)
	}
	if bayMrids != "" {
		queryParams.Set("bayMrids", bayMrids)
	}
	if equipmentMrids != "" {
		queryParams.Set("equipmentMrids", equipmentMrids)
	}
	if types != "" {
		queryParams.Set("types", types)
	}
	if keyword != "" {
		queryParams.Set("keyword", keyword)
	}
	if len(queryParams) > 0 {
		u = u + "?" + queryParams.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	data, err := executeHttpRequest[[]*api.YcPageVo](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

// GetDtYx 查询遥信实时数据
func (c *queryEquipment) GetDtYx(ctx context.Context, stationMrid, bayMrids, equipmentMrids, types, keyword string) ([]*dataquery_api.YxPageVo, error) {
	u := c.addr + "/common/dataquery/realtime/getDtYx"
	queryParams := url.Values{}
	if stationMrid != "" {
		queryParams.Set("stationMrid", stationMrid)
	}
	if bayMrids != "" {
		queryParams.Set("bayMrids", bayMrids)
	}
	if equipmentMrids != "" {
		queryParams.Set("equipmentMrids", equipmentMrids)
	}
	if types != "" {
		queryParams.Set("types", types)
	}
	if keyword != "" {
		queryParams.Set("keyword", keyword)
	}
	if len(queryParams) > 0 {
		u = u + "?" + queryParams.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	data, err := executeHttpRequest[[]*dataquery_api.YxPageVo](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

func (c *queryEquipment) GetRangeData(ctx context.Context, stationMrid, feederMrid, radioAreaMrid string) (*api.RangeDataVO, error) {
	u := c.addr + "/common/dataquery/realtime/getRangeData"
	queryParams := url.Values{}
	if stationMrid != "" {
		queryParams.Set("stationMrid", stationMrid)
	}
	if feederMrid != "" {
		queryParams.Set("feederMrid", feederMrid)
	}
	if radioAreaMrid != "" {
		queryParams.Set("radioAreaMrid", radioAreaMrid)
	}
	if len(queryParams) > 0 {
		u = u + "?" + queryParams.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	data, err := executeHttpRequest[*api.RangeDataVO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

func (c *queryEquipment) GetAdjustRange(ctx context.Context, powerAreaMrid string) (*api.RangeDataVO, error) {
	u := c.addr + "/common/dataquery/micro-network/getAdjustRange?powerAreaMrid=" + url.QueryEscape(powerAreaMrid)
	req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	data, err := executeHttpRequest[*api.RangeDataVO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

func (c *queryEquipment) GetHistoryRecordVoList(ctx context.Context, mridList []string, beginTime, endTime string) ([]*api.HistoryRecordVo, error) {
	reqBody := map[string]interface{}{
		"mridList":  mridList,
		"beginTime": beginTime,
		"endTime":   endTime,
	}
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	req, err := http.NewRequestWithContext(ctx, "POST", c.addr+"/common/dataquery/history/listHisYcByCondition", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, errors.WithStack(err)
	}
	req.Header.Set("Content-Type", "application/json")
	data, err := executeHttpRequest[[]*api.HistoryRecordVo](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

func (c *queryEquipment) TransformerPowerLine(ctx context.Context, beginTime, endTime, lineId string) ([]*api.HistoryRecordData, error) {
	u := c.addr + "/common/dataquery/statistics/transformerPowerLine"
	queryParams := url.Values{}
	queryParams.Set("beginTime", beginTime)
	queryParams.Set("endTime", endTime)
	queryParams.Set("lineId", lineId)
	u = u + "?" + queryParams.Encode()
	req, err := http.NewRequestWithContext(ctx, "GET", u, nil)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	data, err := executeHttpRequest[[]*api.HistoryRecordData](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

func (c *queryEquipment) GetRadioAreaByType(ctx context.Context, dto *api.RadioAreaDTO) ([]*api.RadioAreaAndTransformerVO, error) {
	jsonData, err := json.Marshal(dto)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	req, err := http.NewRequestWithContext(ctx, "POST", c.addr+"/common/dataquery/realtime/getRadioAreaByType", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, errors.WithStack(err)
	}
	req.Header.Set("Content-Type", "application/json")
	data, err := executeHttpRequest[[]*api.RadioAreaAndTransformerVO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

func (c *queryEquipment) QueryEquipmentRatedCurrent(ctx context.Context, ids []string) ([]*api.EquipmentRatedCurrent, error) {
	jsonData, err := json.Marshal(ids)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	req, err := http.NewRequestWithContext(ctx, "POST", c.addr+"/config/base/equipment/queryEquipmentRatedCurrent", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, errors.WithStack(err)
	}
	req.Header.Set("Content-Type", "application/json")
	data, err := executeHttpRequest[[]*api.EquipmentRatedCurrent](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

func (c *queryEquipment) GetNetworkDataVo(ctx context.Context, powerAreaMrid string) (*dataquery_api.NetworkDataVO, error) {
	u := c.addr + "/common/dataquery/network/getNetworkDataVo?powerAreaMrid=" + powerAreaMrid
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	resp, err := executeHttpRequest[*dataquery_api.NetworkDataVO](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	return resp, nil
}

func (c *queryEquipment) StrategyList(ctx context.Context, microgridMrid string) ([]*das_config_api.EconomicStrategyVo, error) {
	u := c.addr + "/microgrid/config/strategyList?microgridMrid=" + microgridMrid
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	resp, err := executeHttpRequest[[]*das_config_api.EconomicStrategyVo](c.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	return resp, nil
}
