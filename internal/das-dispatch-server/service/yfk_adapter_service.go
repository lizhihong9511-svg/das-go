package service

import (
	"context"
	"fmt"
	equipmentapi "git.utapp.cn/das-go/internal/das-config-server/api/equipment"
	"git.utapp.cn/das-go/internal/das-config-server/api/radio_area"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/model"
	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	httpclientApi "git.utapp.cn/das-go/internal/pkg/httpclient/api"
	"git.utapp.cn/das-go/internal/pkg/httpclient/yfkclient"
	"log"
	"strconv"
	"time"
)

// IYfkAdapterService 云辅控适配器服务接口
type IYfkAdapterService interface {
	// GetVoltageOverTime 获取电压合格率
	GetVoltageOverTime(ctx context.Context, tokenId, deviceId string) (*float32, error)
	// GetOverLoadValue 获取过载值
	GetOverLoadValue(ctx context.Context, tokenId, deviceId string) (*float32, error)
	// GetTransformerById 根据ID获取配变信息
	GetTransformerById(ctx context.Context, tokenId, areaId string) (*api.DeviceInfo, error)
	// GetDeviceById 根据ID获取设备信息
	GetDeviceById(ctx context.Context, tokenId, deviceId string) (*api.DeviceDTO, error)
	// GetRangeById 获取调节范围信息（从 power_repository.go 合并）
	GetRangeById(ctx context.Context, tokenId, areaId string) (*api.RangeInfo, error)
	// GetAdjustRange 获取微电网可调能力范围（HTTP调用）
	GetAdjustRange(ctx context.Context, tokenId, areaId string) (*api.RangeInfo, error)
	// ListSwitch 查询线路下的开关设备
	ListSwitch(ctx context.Context, lineId string) ([]*api.SwitchEquipmentVO, error)
	// ListHistoryYc 查询历史遥测数据
	ListHistoryYc(ctx context.Context, terminalIds []string, propertyName string, startTime, endTime string) ([]*api.HistoryYcVo, error)
	// TransformerPowerLine 查询馈线下交换功率历史数据
	TransformerPowerLine(ctx context.Context, lineId string, startTime, endTime string) ([]*api.HistoryRecordData, error)
	// GetStatisticData 查询统计数据
	GetStatisticData(ctx context.Context, stationMrid, feederMrid, radioAreaMrid string) (*api.StatisticsDataVO, error)
	// SendSetParamCmd 发送设置参数命令
	SendSetParamCmd(ctx context.Context, controlId, operator, tokenId, propertyName, value string, execType int, execId string) error

	// GetControlZoneByLine 查询线路下的可控台区
	GetControlZoneByLine(ctx context.Context, tokenId, lineId string) ([]api.ZoneInfo, error)
	// GetZoneByLine 查询线路下的台区
	GetZoneByLine(ctx context.Context, lineId string, subregionMrid string) ([]api.ZoneInfo, error)
	// GetRangeData 获取调节范围数据（从Redis或实时数据服务）
	GetRangeData(ctx context.Context, tenantId, lineId, courtsId string) (*api.RangeDataVO, error)

	// GetRadioAreaByType 按类型查询台区
	GetRadioAreaByType(ctx context.Context, dto *api.RadioAreaDTO) ([]*api.RadioAreaAndTransformerVO, error)
	// GetListByTypes 按类型查询设备列表
	GetListByTypes(ctx context.Context, tokenId, lineId string, areaId string, types []string) ([]*api.Equipment, error)
	// QueryEquipmentRatedCurrent 查询设备额定电流
	QueryEquipmentRatedCurrent(ctx context.Context, tokenId string, ids []string) ([]*api.EquipmentRatedCurrent, error)
	// GetPowerByNetId 获取微电网功率数据
	GetPowerByNetId(ctx context.Context, tokenId, netId string) (*api.StatisticsDataVO, error)
	// GetTransformerByNetId 获取微电网下配变信息
	GetTransformerByNetId(ctx context.Context, tokenId, netId string) (*api.DeviceInfo, error)
	// GetNetworkDataVo 获取微电网实时数据
	GetNetworkDataVo(ctx context.Context, areaId string) (*api.NetworkDataVO, error)
	// GetEconomicStrategies 获取经济策略列表
	GetEconomicStrategies(ctx context.Context, areaId string) ([]*api.EconomicStrategyVo, error)
	// QueryCourtsScuId 查询台区的SCU设备ID
	QueryCourtsScuId(ctx context.Context, courtsId string) (string, error)
}

// ==================== 以下方法待统一实现 ====================

// yfkAdapterService 云辅控适配器服务实现
type yfkAdapterService struct {
}

// NewYfkAdapterService 创建云辅控适配器服务实例
func NewYfkAdapterService() IYfkAdapterService {
	return &yfkAdapterService{}
}

// GetTransformerById 根据ID获取配变信息（从 device_repository.go 合并）
func (s *yfkAdapterService) GetTransformerById(ctx context.Context, tokenId, areaId string) (*api.DeviceInfo, error) {
	equipments, err := yfkclient.NewYfkHttpClient().QueryEquipmentService().GetListByTypes(ctx, &httpclientApi.GetListByTypesDTO{
		RadioAreaMrid: areaId,
		Types:         []string{"10001"},
	})
	if err != nil {
		return nil, err
	}
	return &api.DeviceInfo{
		Id:          equipments[0].Mrid,
		Name:        equipments[0].Name,
		ActivePower: 0,
		RatedPower:  1000,
	}, nil
}

// GetRangeById 获取调节范围信息（从 power_repository.go 合并）
func (s *yfkAdapterService) GetRangeById(ctx context.Context, tokenId, areaId string) (*api.RangeInfo, error) {
	data, err := yfkclient.NewYfkHttpClient().QueryEquipmentService().GetRangeData(ctx, "", "", areaId)
	if err != nil {
		return nil, err
	}
	return &api.RangeInfo{
		StorageUpper:         float32(data.StorageUp),
		StorageLower:         float32(data.StorageDown),
		PhotovoltaicUpper:    float32(data.PhotovoltaicUp),
		PhotovoltaicLower:    float32(data.PhotovoltaicDown),
		Photovoltaic:         float32(data.Photovoltaic),
		PhotovoltaicRated:    float32(data.PhotovoltaicRated),
		ChargingPileGunUpper: float32(data.ChargingUp),
		ChargingPileGunLower: float32(data.ChargingDown),
		BiogasUpper:          float32(data.BiogasUp),
		BiogasLower:          float32(data.BiogasDown),
		LoadUpper:            float32(data.LoadUp),
		LoadLower:            float32(data.LoadDown),
	}, nil
}

// GetAdjustRange 获取微电网可调能力范围（HTTP调用）
func (s *yfkAdapterService) GetAdjustRange(ctx context.Context, tokenId, areaId string) (*api.RangeInfo, error) {
	data, err := yfkclient.NewYfkHttpClient().QueryEquipmentService().GetAdjustRange(ctx, areaId)
	if err != nil {
		return nil, err
	}
	return &api.RangeInfo{
		StorageUpper:         float32(data.StorageUp),
		StorageLower:         float32(data.StorageDown),
		PhotovoltaicUpper:    float32(data.PhotovoltaicUp),
		PhotovoltaicLower:    float32(data.PhotovoltaicDown),
		ChargingPileGunUpper: float32(data.ChargingUp),
		ChargingPileGunLower: float32(data.ChargingDown),
		BiogasUpper:          float32(data.BiogasUp),
		BiogasLower:          float32(data.BiogasDown),
		LoadUpper:            float32(data.LoadUp),
		LoadLower:            float32(data.LoadDown),
	}, nil
}

// GetVoltageOverTime 获取电压合格率
// 作用：从 yfk-dataquery-service 获取设备的电压合格率
// 必要性：用于线路平衡计算中的电压合格率分析
func (s *yfkAdapterService) GetVoltageOverTime(ctx context.Context, tokenId, deviceId string) (*float32, error) {
	data, err := yfkclient.NewYfkHttpClient().RealtimeDataQueryService().GetRealtimeData(ctx, "data_yc", deviceId+":PhVPassDay_phsA")
	if err != nil {
		return nil, err
	}
	if data != nil && len(data.Data) > 0 {
		if item, ok := data.Data[0].(map[string]interface{}); ok {
			// 判断质量码是否为1（有效数据）
			if quality, ok := item["quality"].(float64); ok && quality != 1 {
				return nil, nil
			}
			if valueStr, ok := item["value"].(string); ok && valueStr != "" {
				var value float64
				if _, err := fmt.Sscanf(valueStr, "%f", &value); err == nil {
					v := float32(value)
					return &v, nil
				}
			}
		}
	}
	return nil, nil
}

// GetOverLoadValue 获取过载值
func (s *yfkAdapterService) GetOverLoadValue(ctx context.Context, tokenId, deviceId string) (*float32, error) {
	data, err := yfkclient.NewYfkHttpClient().RealtimeDataQueryService().GetRealtimeData(ctx, "data_yc", deviceId+":LoadRate")
	if err != nil {
		return nil, err
	}
	if data != nil && len(data.Data) > 0 {
		if item, ok := data.Data[0].(map[string]interface{}); ok {
			// 判断质量码是否为1（有效数据）
			if quality, ok := item["quality"].(float64); ok && quality != 1 {
				return nil, nil
			}
			if valueStr, ok := item["value"].(string); ok && valueStr != "" {
				var value float64
				if _, err := fmt.Sscanf(valueStr, "%f", &value); err == nil {
					v := float32(value)
					return &v, nil
				}
			}
		}
	}
	return nil, nil
}

// GetDeviceById 根据ID获取设备信息
// 作用：从 yfk-config-service 获取设备详细信息
func (s *yfkAdapterService) GetDeviceById(ctx context.Context, tokenId, deviceId string) (*api.DeviceDTO, error) {
	data, err := yfkclient.NewYfkHttpClient().QueryEquipmentService().ListPointInfoByDevices(ctx, &httpclientApi.ObjectDataDTO{
		Type: "data_device",
		Data: []*httpclientApi.DevicesObjectDTO{
			{
				Mrid:    deviceId,
				Analogs: []string{"A_phsA", "PhV_phsA", "LinV_phsAB", "TotW", "TotVar", "TotPF", "LoadRate"},
				Ledger:  []string{"RatedVoltage", "RatedCurrent", "RatedPower"},
			},
		},
	})
	if err != nil {
		return nil, err
	}
	if len(data) == 0 {
		return nil, nil
	}
	device := data[0]
	dto := &api.DeviceDTO{}
	for _, analog := range device.Analogs {
		switch analog.AttrName {
		case "A_phsA":
			v := float32(analog.Value)
			dto.Current = &v
		case "PhV_phsA", "LinV_phsAB":
			v := float32(analog.Value)
			dto.Voltage = &v
		case "TotW":
			v := float32(analog.Value)
			dto.ActivePower = &v
		case "TotVar":
			v := float32(analog.Value)
			dto.ReactivePower = &v
		case "TotPF":
			v := float32(analog.Value)
			dto.Cos = &v
		case "LoadRate":
			v := float32(analog.Value)
			dto.LoadRate = &v
		case "PhVPassDay_phsA":
			v := float32(analog.Value)
			dto.NowLoad = &v
		}
	}
	for _, led := range device.Ledger {
		switch led.Name {
		case "RatedVoltage":
			v, _ := strconv.ParseFloat(led.Value, 64)
			fv := float32(v)
			dto.RatedVoltage = &fv
		case "RatedCurrent":
			v, _ := strconv.ParseFloat(led.Value, 64)
			fv := float32(v)
			dto.RatedCurrent = &fv
		case "RatedPower":
			v, _ := strconv.ParseFloat(led.Value, 64)
			fv := float32(v)
			dto.RatedPower = &fv
		}
	}
	return dto, nil
}

// ListSwitch 查询线路下的开关设备
func (s *yfkAdapterService) ListSwitch(ctx context.Context, lineId string) ([]*api.SwitchEquipmentVO, error) {
	data, err := yfkclient.NewYfkHttpClient().QueryEquipmentService().ListSwitch(ctx, &httpclientApi.SwitchQueryVO{
		FeederMrid:        lineId,
		FilterSecondEmpty: true,
	})
	if err != nil {
		return nil, err
	}
	// 过滤掉不在线的开关（SecondActive为true的保留）
	res := make([]*api.SwitchEquipmentVO, 0)
	for _, vo := range data {
		if vo != nil && vo.SecondActive {
			//if vo != nil {
			res = append(res, &api.SwitchEquipmentVO{
				Name:             vo.Name,
				UpperLimitU:      vo.UpperLimitU,
				LowLimitU:        vo.LowLimitU,
				RatedVoltage:     float32(vo.RatedVoltage),
				RatedVoltageUnit: vo.RatedVoltageUnit,
				RatedCurrent:     float32(vo.RatedCurrent),
				RatedCurrentUnit: vo.RatedCurrentUnit,
				FirstMrid:        vo.FirstMrid,
				SecondMrid:       vo.SecondMrid,
				RadioAreaMrid:    vo.RadioAreaMrid,
				StationMrid:      vo.StationMrid,
				SecondActive:     vo.SecondActive,
				IsOutputSwitch:   vo.IsOutputSwitch,
			})
		}
	}
	return res, nil
}

// ListHistoryYc 查询历史遥测数据
// 方法作用：从云辅控服务获取指定终端的历史遥测数据
// 必要性：用于线路平衡计算中的电压合格率、负载率等历史数据分析
func (s *yfkAdapterService) ListHistoryYc(ctx context.Context, terminalIds []string, propertyName string, startTime, endTime string) ([]*api.HistoryYcVo, error) {
	mridList := make([]string, 0, len(terminalIds))
	for _, terminalId := range terminalIds {
		mridList = append(mridList, terminalId+":"+propertyName)
	}

	records, err := yfkclient.NewYfkHttpClient().QueryEquipmentService().GetHistoryRecordVoList(ctx, mridList, startTime, endTime)
	if err != nil {
		return nil, err
	}

	result := make([]*api.HistoryYcVo, 0, len(records))
	for _, r := range records {
		data := make([]api.HistoryRecordData, 0, len(r.Data))
		for _, d := range r.Data {
			if d != nil {
				data = append(data, api.HistoryRecordData{
					Mrid:    d.Mrid,
					Time:    d.Time,
					TimeStr: d.TimeStr,
					Value:   d.Value,
				})
			}
		}
		result = append(result, &api.HistoryYcVo{
			Mrid:  r.Mrid,
			Total: r.Total,
			Data:  data,
		})
	}
	return result, nil
}

// TransformerPowerLine 查询馈线下配变功率曲线
func (s *yfkAdapterService) TransformerPowerLine(ctx context.Context, lineId string, startTime, endTime string) ([]*api.HistoryRecordData, error) {
	data, err := yfkclient.NewYfkHttpClient().QueryEquipmentService().TransformerPowerLine(ctx, startTime, endTime, lineId)
	if err != nil {
		return nil, err
	}
	result := make([]*api.HistoryRecordData, 0, len(data))
	for _, d := range data {
		if d != nil {
			result = append(result, &api.HistoryRecordData{
				Mrid:    d.Mrid,
				Time:    d.Time,
				TimeStr: d.TimeStr,
				Value:   d.Value,
			})
		}
	}
	return result, nil
}

// GetStatisticData 查询统计数据
func (s *yfkAdapterService) GetStatisticData(ctx context.Context, stationMrid, feederMrid, radioAreaMrid string) (*api.StatisticsDataVO, error) {
	data, err := yfkclient.NewYfkHttpClient().QueryEquipmentService().GetStatisticData(ctx, stationMrid, feederMrid, radioAreaMrid)
	if err != nil {
		return nil, err
	}
	if data == nil {
		return nil, nil
	}
	return &api.StatisticsDataVO{
		GenPac:          data.GenPac,
		PhotovoltaicPac: data.PhotovoltaicPac,
		WindPac:         data.WindPac,
		StoragePac:      data.StoragePac,
		ChargingPac:     data.ChargingPac,
		LoadPac:         data.LoadPac,
		NormalLoadPac:   data.NormalLoadPac,
		BiogasPac:       data.BiogasPac,
		TransformerPac:  data.TransformerPac,
		UpValuePac:      data.UpValuePac,
	}, nil
}

// SendSetParamCmd 发送设置参数命令
// 作用：通过HTTP调用云辅控的参数设置接口，下发储能控制指令
// 必要性：用于主动平衡时向储能设备下发功率调节命令
func (s *yfkAdapterService) SendSetParamCmd(ctx context.Context, controlId, operator, tokenId,
	propertyName, value string, execType int, execId string) error {
	// 构建参数设置请求
	paramReq := &model.PWParamReqInfo{
		ReqInfo: model.ReqInfo{
			Code:     "PWParamSetReq", // 参数设置请求码
			Time:     time.Now().UnixMilli(),
			UUID:     execId, // 使用execId作为UUID
			Operator: operator,
			Token:    tokenId,
		},
		Data: model.PWParamReqData{
			PWBaseData: model.PWBaseData{
				DeviceId: controlId,
				Paras: map[string]any{
					propertyName: value,
				},
			},
			Area:       "0",
			IsActivate: 1, // 1-激活参数
			Type:       1, // 1-参数设置
		},
	}

	// 调用HTTP接口发送参数设置命令
	_, err := yfkclient.NewYfkHttpClient().RemoteControlService().SendPwParamCmd(ctx, paramReq)
	if err != nil {
		log.Printf("发送参数设置命令失败: %v, controlId=%s, propertyName=%s, value=%s", err, controlId, propertyName, value)
		return fmt.Errorf("发送参数设置命令失败: %w", err)
	}

	log.Printf("发送参数设置命令成功: controlId=%s, propertyName=%s, value=%s, execId=%s", controlId, propertyName, value, execId)
	return nil
}

// GetControlZoneByLine 查询线路下的可控台区
func (s *yfkAdapterService) GetControlZoneByLine(ctx context.Context, tokenId, lineId string) ([]api.ZoneInfo, error) {
	equipments, err := yfkclient.NewYfkHttpClient().QueryEquipmentService().GetListByTypes(ctx, &httpclientApi.GetListByTypesDTO{
		FeederMrid: lineId,
		Types:      []string{"10012", "10014"},
	})
	if err != nil {
		return nil, err
	}
	// 收集有储能或光伏设备的台区ID
	radioAreaIds := make(map[string]bool)
	for _, eq := range equipments {
		if eq.RadioAreaMrid != "" {
			radioAreaIds[eq.RadioAreaMrid] = true
		}
	}
	radioAreas, err := yfkclient.NewYfkHttpClient().BaseRadioAreaService().List(ctx, &radio_area.RadioAreaQueryDTO{
		FeederMrid: lineId,
	})
	if err != nil {
		return nil, err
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

// GetZoneByLine 查询线路下的台区
func (s *yfkAdapterService) GetZoneByLine(ctx context.Context, lineId, subregionMrid string) ([]api.ZoneInfo, error) {

	radioAreas, err := yfkclient.NewYfkHttpClient().BaseRadioAreaService().List(ctx, &radio_area.RadioAreaQueryDTO{
		SubregionMrid: subregionMrid,
		FeederMrid:    lineId,
	})
	if err != nil {
		return nil, err
	}
	// 过滤出有储能或光伏设备的台区
	res := make([]api.ZoneInfo, 0)
	for _, area := range radioAreas {
		res = append(res, api.ZoneInfo{
			Mrid:          area.Mrid,
			Name:          area.Name,
			FeederMrid:    area.FeederMrid,
			StationMrid:   area.StationMrid,
			SubregionMrid: area.SubregionMrid,
		})
	}
	return res, nil
}

// GetRangeData 获取调节范围数据（从Redis或实时数据服务）
func (s *yfkAdapterService) GetRangeData(ctx context.Context, tenantId, lineId, courtsId string) (*api.RangeDataVO, error) {
	data, err := yfkclient.NewYfkHttpClient().QueryEquipmentService().GetRangeData(ctx, "", lineId, courtsId)
	if err != nil {
		return nil, err
	}
	return &api.RangeDataVO{
		StorageUp:        data.StorageUp,
		StorageDown:      data.StorageDown,
		PhotovoltaicUp:   data.PhotovoltaicUp,
		PhotovoltaicDown: data.PhotovoltaicDown,
		ChargingUp:       data.ChargingUp,
		ChargingDown:     data.ChargingDown,
		BiogasUp:         data.BiogasUp,
		BiogasDown:       data.BiogasDown,
		LoadUp:           data.LoadUp,
		LoadDown:         data.LoadDown,
	}, nil
}

// GetRadioAreaByType 按类型查询台区
func (s *yfkAdapterService) GetRadioAreaByType(ctx context.Context, dto *api.RadioAreaDTO) ([]*api.RadioAreaAndTransformerVO, error) {
	types := make([]string, 0, len(dto.Types))
	for _, t := range dto.Types {
		if t != nil {
			types = append(types, t.JavaName)
		}
	}
	data, err := yfkclient.NewYfkHttpClient().QueryEquipmentService().GetRadioAreaByType(ctx, &httpclientApi.RadioAreaDTO{
		FeederMrid: dto.FeederMrid,
		Types:      types,
	})
	if err != nil {
		return nil, err
	}
	result := make([]*api.RadioAreaAndTransformerVO, 0, len(data))
	for _, d := range data {
		if d != nil {
			result = append(result, &api.RadioAreaAndTransformerVO{
				RadioAreaMrid:  d.RadioAreaMrid,
				TransformerIds: d.TransformerIds,
			})
		}
	}
	return result, nil
}

// GetListByTypes 按类型查询设备列表
func (s *yfkAdapterService) GetListByTypes(ctx context.Context, tokenId, lineId string, areaId string, types []string) ([]*api.Equipment, error) {
	data, err := yfkclient.NewYfkHttpClient().QueryEquipmentService().GetListByTypes(ctx, &httpclientApi.GetListByTypesDTO{
		FeederMrid:    lineId,
		RadioAreaMrid: areaId,
		Types:         types,
	})
	if err != nil {
		return nil, err
	}
	// 如果按FeederMrid查不到，尝试按RadioAreaMrid查询（兼容台区ID传入）
	if len(data) == 0 && lineId != "" {
		data, err = yfkclient.NewYfkHttpClient().QueryEquipmentService().GetListByTypes(ctx, &httpclientApi.GetListByTypesDTO{
			RadioAreaMrid: lineId,
			Types:         types,
		})
		if err != nil {
			return nil, err
		}
	}
	res := make([]*api.Equipment, 0, len(data))
	for _, item := range data {
		if item != nil {
			res = append(res, &api.Equipment{
				Mrid:          item.Mrid,
				Name:          item.Name,
				RadioAreaMrid: item.RadioAreaMrid,
				EquipmentType: int(item.EquipmentType),
			})
		}
	}
	return res, nil
}

// QueryEquipmentRatedCurrent 查询设备额定电流
func (s *yfkAdapterService) QueryEquipmentRatedCurrent(ctx context.Context, tokenId string, ids []string) ([]*api.EquipmentRatedCurrent, error) {
	data, err := yfkclient.NewYfkHttpClient().QueryEquipmentService().QueryEquipmentRatedCurrent(ctx, ids)
	if err != nil {
		return nil, err
	}
	result := make([]*api.EquipmentRatedCurrent, 0, len(data))
	for _, d := range data {
		if d != nil {
			item := &api.EquipmentRatedCurrent{
				EquipmentMrid: d.EquipmentMrid,
			}
			if d.RatedVoltage != "" {
				item.RatedVoltage = &d.RatedVoltage
			}
			if d.RatedCurrent != "" {
				item.RatedCurrent = &d.RatedCurrent
			}
			result = append(result, item)
		}
	}
	return result, nil
}

// GetPowerByNetId 获取微电网功率数据
// 作用：从 yfk-dataquery-service 获取微电网的负荷、光伏等功率数据
func (s *yfkAdapterService) GetPowerByNetId(ctx context.Context, tokenId, netId string) (*api.StatisticsDataVO, error) {
	data, err := yfkclient.NewYfkHttpClient().QueryEquipmentService().GetStatisticData(ctx, "", "", netId)
	if err != nil {
		return nil, err
	}
	if data == nil {
		return nil, nil
	}
	return &api.StatisticsDataVO{
		GenPac:          data.GenPac,
		PhotovoltaicPac: data.PhotovoltaicPac,
		WindPac:         data.WindPac,
		StoragePac:      data.StoragePac,
		ChargingPac:     data.ChargingPac,
		LoadPac:         data.LoadPac,
		NormalLoadPac:   data.NormalLoadPac,
		BiogasPac:       data.BiogasPac,
		TransformerPac:  data.TransformerPac,
		UpValuePac:      data.UpValuePac,
	}, nil
}

// GetTransformerByNetId 获取微电网下配变信息
// 作用：查询微电网下的配变设备
func (s *yfkAdapterService) GetTransformerByNetId(ctx context.Context, tokenId, netId string) (*api.DeviceInfo, error) {
	equipments, err := yfkclient.NewYfkHttpClient().EquipmentService().List(ctx, &equipmentapi.EquipmentQueryOneDTO{
		AreaMrid:      netId,
		EquipmentType: 10001,
	})
	if err != nil {
		return nil, err
	}
	if len(equipments) == 0 || equipments[0] == nil {
		return nil, nil
	}
	return &api.DeviceInfo{
		Id:          equipments[0].Mrid,
		Name:        equipments[0].Name,
		ActivePower: 0,
		RatedPower:  1000,
	}, nil
}

// GetNetworkDataVo 获取微电网实时数据
// 作用：查询微电网的储能功率、交换功率等实时数据
func (s *yfkAdapterService) GetNetworkDataVo(ctx context.Context, areaId string) (*api.NetworkDataVO, error) {
	data, err := yfkclient.NewYfkHttpClient().QueryEquipmentService().GetNetworkDataVo(ctx, areaId)
	if err != nil {
		return nil, err
	}
	if data == nil {
		return nil, nil
	}
	return &api.NetworkDataVO{
		PhotovoltaicPac:     data.PhotovoltaicPac,
		PhotovoltaicRatePac: data.PhotovoltaicRatePac,
		StoragePac:          data.StoragePac,
		StorageSoc:          data.StorageSoc,
		StorageRatePac:      data.StorageRatePac,
		LoadPac:             data.LoadPac,
		LoadMinPac:          data.LoadMinPac,
		LoadMaxPac:          data.LoadMaxPac,
		BiogasPac:           data.BiogasPac,
		BiogasRatePac:       data.BiogasRatePac,
		TransformerPac:      data.TransformerPac,
	}, nil
}

// GetEconomicStrategies 获取经济策略列表
// 作用：查询微电网的经济策略配置
func (s *yfkAdapterService) GetEconomicStrategies(ctx context.Context, areaId string) ([]*api.EconomicStrategyVo, error) {
	list, err := yfkclient.NewYfkHttpClient().QueryEquipmentService().StrategyList(ctx, areaId)
	if err != nil {
		return nil, err
	}

	var result []*api.EconomicStrategyVo
	for _, item := range list {
		vo := &api.EconomicStrategyVo{
			ID:               item.Id,
			AreaId:           item.MicrogridMrid,
			RegulationTarget: item.RegulationTarget,
			StartTime:        item.StartTime,
			EndTime:          item.EndTime,
			ElectricityPrice: item.ElectricityPrice,
		}
		if len(item.EconomicStrategyInfos) > 0 {
			vo.Priority = int(item.EconomicStrategyInfos[0].Priority)
		}
		for _, info := range item.EconomicStrategyInfos {
			vo.EconomicStrategyInfos = append(vo.EconomicStrategyInfos, &api.EconomicStrategyInfoDTO{
				Id:                 info.Id,
				StrategyId:         info.StrategyId,
				RegulationResource: info.RegulationResource,
				TargetStatus:       info.TargetStatus,
				Priority:           int(info.Priority),
				OperationUser:      info.OperationUser,
			})
		}
		result = append(result, vo)
	}
	return result, nil
}

// QueryCourtsScuId 查询台区的SCU设备ID
// 作用：根据台区ID查询对应的SCU（Station Control Unit）设备ID
// 必要性：用于下发控制指令时确定目标设备
func (s *yfkAdapterService) QueryCourtsScuId(ctx context.Context, courtsId string) (string, error) {
	// 查询台区下的SCU设备（类型20002为SCU设备）
	equipments, err := yfkclient.NewYfkHttpClient().QueryEquipmentService().GetListByTypes(ctx, &httpclientApi.GetListByTypesDTO{
		RadioAreaMrid: courtsId,
		Types:         []string{"20002"},
	})
	if err != nil {
		return "", err
	}
	if len(equipments) == 0 {
		return "", nil
	}
	// 返回第一个SCU设备的MRID
	return equipments[0].Mrid, nil
}
