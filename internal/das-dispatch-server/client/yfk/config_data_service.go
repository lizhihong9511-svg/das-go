package yfk

import (
	"bytes"
	"encoding/json"
	"fmt"
	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"net/http"
	"net/url"
)

// configDataService 配置数据服务实现
type configDataService struct {
	httpClient *http.Client
	addr       string
}

// Page 系统配置分页查询
func (s *configDataService) Page(page, rows int, code, name, value, groups string) ([]*api.Setting, error) {
	params := url.Values{}
	params.Set("page", fmt.Sprintf("%d", page))
	params.Set("rows", fmt.Sprintf("%d", rows))
	if code != "" {
		params.Set("code", code)
	}
	if name != "" {
		params.Set("name", name)
	}
	if value != "" {
		params.Set("value", value)
	}
	if groups != "" {
		params.Set("groups", groups)
	}

	fullURL := fmt.Sprintf("%s/config/base/setting/page?%s", s.addr, params.Encode())
	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	data, err := executeRequest[[]*api.Setting](s.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

// QueryModel 查询基础设备类型模型
func (s *configDataService) QueryModel() ([]*api.BaseEquipmentTypeDto, error) {
	fullURL := fmt.Sprintf("%s/config/base/baseEquipmentType/queryModel", s.addr)
	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	data, err := executeRequest[[]*api.BaseEquipmentTypeDto](s.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

// ListAllBindSecondEquipment 查询所有绑定二次设备的设备
func (s *configDataService) ListAllBindSecondEquipment(params *api.BindSecondFeederDTO) ([]*api.BindSecondEquipment, error) {
	jsonData, err := json.Marshal(params)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	fullURL := fmt.Sprintf("%s/config/base/queryEquipment/listAllBindSecondEquipment", s.addr)
	req, err := http.NewRequest("POST", fullURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, errors.WithStack(err)
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeRequest[[]*api.BindSecondEquipment](s.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

// QueryRadioAreaPTFList 查询台区变压器列表
func (s *configDataService) QueryRadioAreaPTFList(ids []string) ([]*api.PowerTransformerDTO, error) {
	jsonData, err := json.Marshal(ids)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	fullURL := fmt.Sprintf("%s/config/base/equipment/queryRadioAreaPTFList", s.addr)
	req, err := http.NewRequest("POST", fullURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, errors.WithStack(err)
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeRequest[[]*api.PowerTransformerDTO](s.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

// GetUserDetailByRadioAreaMrid 根据台区MRID获取用户详情
func (s *configDataService) GetUserDetailByRadioAreaMrid(mrid string, t int) ([]*api.ElectricityUserGroupDTO, error) {
	params := url.Values{}
	params.Set("mrid", mrid)
	params.Set("type", fmt.Sprintf("%d", t))

	fullURL := fmt.Sprintf("%s/config/base/baseElectricityUser/getUserDetailByRadioAreaMrid?%s",
		s.addr, params.Encode())
	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	data, err := executeRequest[[]*api.ElectricityUserGroupDTO](s.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

// GetUserAndEquipmentDetail 获取用户和设备详情
func (s *configDataService) GetUserAndEquipmentDetail(mrid string, t int) ([]*api.NewEnergyInfoConfigs, error) {
	params := url.Values{}
	params.Set("mrid", mrid)
	params.Set("type", fmt.Sprintf("%d", t))

	fullURL := fmt.Sprintf("%s/config/base/baseElectricityUser/getUserAndEquipmentDetail?%s",
		s.addr, params.Encode())
	req, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	data, err := executeRequest[[]*api.NewEnergyInfoConfigs](s.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	return data, nil
}

// GetDeviceById 根据ID获取设备信息
func (s *configDataService) GetDeviceById(tokenId, deviceId string) (*api.DeviceDTO, error) {
	reqBody := map[string]interface{}{
		"type": "data_device",
		"data": []map[string]interface{}{
			{
				"mrid":         deviceId,
				"analogs":      []string{"A_phsA", "PhV_phsA", "LinV_phsAB", "TotW", "TotVar", "TotPF", "LoadRate"},
				"calculations": []string{""},
				"digitals":     []string{""},
				"ledger":       []string{"RatedVoltage", "RatedCurrent", "RatedPower"},
				"statics":      []string{""},
			},
		},
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	fullURL := fmt.Sprintf("%s/config/base/device/getDeviceById", s.addr)
	req, err := http.NewRequest("POST", fullURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, errors.WithStack(err)
	}
	req.Header.Set("Content-Type", "application/json")

	data, err := executeRequest[[]api.DeviceObject](s.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	return parseDeviceObjectToDTO(data), nil
}

// GetLineById 根据ID获取线路信息
func (s *configDataService) GetLineById(tokenId, lineId string) (*api.LineInfo, error) {
	// 构造请求体（对应Java的MridListDTO）
	reqBody := map[string]interface{}{
		"mridSet": []string{lineId},
	}
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	fullURL := fmt.Sprintf("%s/config/base/feeder/listByMridList", s.addr)
	req, err := http.NewRequest("POST", fullURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, errors.WithStack(err)
	}
	req.Header.Set("Content-Type", "application/json")

	// 解析响应为BaseFeeder列表
	data, err := executeRequest[[]api.BaseFeeder](s.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	// 转换为LineInfo
	return parseBaseFeederToLineInfo(data), nil
}

// parseBaseFeederToLineInfo 将BaseFeeder列表转换为LineInfo
func parseBaseFeederToLineInfo(feeders []api.BaseFeeder) *api.LineInfo {
	if len(feeders) == 0 {
		return nil
	}

	feeder := feeders[0]
	return &api.LineInfo{
		Mrid:                      feeder.Mrid,
		Name:                      feeder.Name,
		StationMrid:               feeder.StationMrid,
		SubregionMrid:             feeder.SubregionMrid,
		MonitorGraph:              feeder.MonitorGraph,
		ActiveBalanceGraph:        feeder.ActiveBalanceGraph,
		ReactivePowerControlGraph: feeder.ReactivePowerControlGraph,
	}
}

// ListSwitch 查询线路下的开关设备
func (s *configDataService) ListSwitch(lineId string) ([]*api.SwitchEquipmentVO, error) {
	// 构造请求体（对应Java的SwitchQueryVO）
	reqBody := map[string]interface{}{
		"feederMrid":        lineId,
		"filterSecondEmpty": true,
	}
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	fullURL := fmt.Sprintf("%s/queryEquipment/listSwitch", s.addr)
	req, err := http.NewRequest("POST", fullURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, errors.WithStack(err)
	}
	req.Header.Set("Content-Type", "application/json")

	// 解析响应为SwitchEquipmentVO列表
	data, err := executeRequest[[]*api.SwitchEquipmentVO](s.httpClient, req)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	// 过滤掉不在线的开关（SecondActive为true的保留）
	return filterOnlineSwitches(data), nil
}

// filterOnlineSwitches 过滤在线的开关设备
func filterOnlineSwitches(switches []*api.SwitchEquipmentVO) []*api.SwitchEquipmentVO {
	res := make([]*api.SwitchEquipmentVO, 0)
	for _, vo := range switches {
		if vo != nil && vo.SecondActive {
			res = append(res, vo)
		}
	}
	return res
}

// GetControlZoneByLine 查询线路下的可控台区
func (s *configDataService) GetControlZoneByLine(tokenId, lineId string) ([]api.ZoneInfo, error) {
	// 第一步：获取储能、光伏设备类型对应的台区ID列表
	//equipmentTypes := []string{"STORAGE", "PHOTOVOLTAIC"}
	//queryParams := url.Values{}
	//queryParams.Set("feederMrid", lineId)
	//queryParams.Set("types", equipmentTypes)
	//
	//equipmentURL := fmt.Sprintf("%s/config/base/equipment/getListByTypes?%s", s.addr, queryParams.Encode())
	//equipmentReq, err := http.NewRequest("GET", equipmentURL, nil)
	//if err != nil {
	//	return nil, errors.WithStack(err)
	//}
	reqBody := map[string]interface{}{
		"feederMrid": lineId,
		"types":      []string{"10012", "10014"},
	}
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	equipmentURL := fmt.Sprintf("%s/config/base/equipment/getListByTypes", s.addr)
	equipmentReq, err := http.NewRequest("GET", equipmentURL, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, errors.WithStack(err)
	}
	equipmentReq.Header.Set("Content-Type", "application/json")

	equipments, err := executeRequest[[]api.Equipment](s.httpClient, equipmentReq)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	// 收集有储能或光伏设备的台区ID
	radioAreaIds := make(map[string]bool)
	for _, eq := range equipments {
		if eq.RadioAreaMrid != "" {
			radioAreaIds[eq.RadioAreaMrid] = true
		}
	}

	// 第二步：查询线路下的所有台区
	paramsZone := url.Values{}
	paramsZone.Set("feederMrid", lineId)
	fullURL := fmt.Sprintf("%s/config/base/baseRadioArea/list?%s", s.addr, paramsZone.Encode())
	zoneReq, err := http.NewRequest("GET", fullURL, nil)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	radioAreas, err := executeRequest[[]api.BaseRadioArea](s.httpClient, zoneReq)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	// 过滤出有储能或光伏设备的台区
	res := make([]api.ZoneInfo, 0)
	for _, area := range radioAreas {
		if radioAreaIds[area.Mrid] {
			res = append(res, api.ZoneInfo{
				Mrid:          area.Mrid,
				Name:          area.Name,
				FeederMrid:    area.FeederMrid,
				StationMrid:   area.StationMrid,
				SubregionMrid: area.SubregionMrid,
			})
		}
	}

	return res, nil
}

// parseDeviceObjectToDTO 将 DeviceObject 列表解析为 DeviceDTO
func parseDeviceObjectToDTO(deviceObjects []api.DeviceObject) *api.DeviceDTO {
	if len(deviceObjects) == 0 {
		return nil
	}

	dto := &api.DeviceDTO{}
	device := deviceObjects[0]

	for _, analog := range device.Analogs {
		switch analog.Name {
		case "A_phsA":
			dto.Current = parseFloat32(analog.Value)
		case "PhV_phsA", "LinV_phsAB":
			dto.Voltage = parseFloat32(analog.Value)
		case "TotW":
			dto.ActivePower = parseFloat32(analog.Value)
		case "TotVar":
			dto.ReactivePower = parseFloat32(analog.Value)
		case "TotPF":
			dto.Cos = parseFloat32(analog.Value)
		case "LoadRate":
			dto.LoadRate = parseFloat32(analog.Value)
		}
	}

	for _, led := range device.Ledger {
		switch led.Name {
		case "RatedVoltage":
			dto.RatedVoltage = parseFloat32(led.Value)
		case "RatedCurrent":
			dto.RatedCurrent = parseFloat32(led.Value)
		case "RatedPower":
			dto.RatedPower = parseFloat32(led.Value)
		}
	}

	return dto
}
