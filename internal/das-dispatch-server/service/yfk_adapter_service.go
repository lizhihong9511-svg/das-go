package service

import (
	"context"

	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/client/yfk"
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
	// GetLineById 根据ID获取线路信息
	GetLineById(ctx context.Context, tokenId, lineId string) (*api.LineInfo, error)
	// ListSwitch 查询线路下的开关设备
	ListSwitch(ctx context.Context, lineId string) ([]*api.SwitchEquipmentVO, error)
	// ListHistoryYc 查询历史遥测数据
	ListHistoryYc(ctx context.Context, terminalIds []string, propertyName string, startTime, endTime string) ([]*api.HistoryYcVo, error)
	// TransformerPowerLine 查询馈线下交换功率历史数据
	TransformerPowerLine(ctx context.Context, lineId string, startTime, endTime string) ([]*api.HistoryRecordData, error)
	// GetPowerById 根据ID获取功率信息
	GetPowerById(ctx context.Context, tokenId, stationMrid, feederMrid, radioAreaMrid string) (*api.PowerInfo, error)
	// SendSetParamCmd 发送设置参数命令
	SendSetParamCmd(ctx context.Context, controlId, tokenId, propertyName, value string, execType int, execId, execSource string) error

	// GetControlZoneByLine 查询线路下的可控台区
	GetControlZoneByLine(ctx context.Context, tokenId, lineId string) ([]api.ZoneInfo, error)
	// GetRangeData 获取调节范围数据（从Redis或实时数据服务）
	GetRangeData(ctx context.Context, tenantId, lineId, courtsId string) (*api.RangeDataVO, error)

	// GetRadioAreaByType 按类型查询台区
	GetRadioAreaByType(ctx context.Context, dto *api.RadioAreaDTO) ([]*api.RadioAreaAndTransformerVO, error)
	// GetListByTypes 按类型查询设备列表
	GetListByTypes(ctx context.Context, tokenId, lineId string, types []string) ([]*api.Equipment, error)
	// QueryEquipmentRatedCurrent 查询设备额定电流
	QueryEquipmentRatedCurrent(ctx context.Context, tokenId string, ids []string) ([]*api.EquipmentRatedCurrent, error)
	// ListSwitchByQuery 根据查询条件查询开关设备
	ListSwitchByQuery(ctx context.Context, tokenId string, queryVO *api.SwitchQueryVO) ([]*api.SwitchEquipmentVO, error)
}

// ==================== 以下方法待统一实现 ====================

// yfkAdapterService 云辅控适配器服务实现
type yfkAdapterService struct {
	yfkClient yfk.Client
}

// NewYfkAdapterService 创建云辅控适配器服务实例
func NewYfkAdapterService() IYfkAdapterService {
	return &yfkAdapterService{
		yfkClient: yfk.NewClient(),
	}
}

// GetTransformerById 根据ID获取配变信息（从 device_repository.go 合并）
func (s *yfkAdapterService) GetTransformerById(ctx context.Context, tokenId, areaId string) (*api.DeviceInfo, error) {
	// TODO: 实现从云辅控获取配变信息
	// 目前返回模拟数据
	return &api.DeviceInfo{
		Id:          areaId,
		Name:        "配变-" + areaId,
		ActivePower: 0,
		RatedPower:  1000,
	}, nil
}

// GetRangeById 获取调节范围信息（从 power_repository.go 合并）
func (s *yfkAdapterService) GetRangeById(ctx context.Context, tokenId, areaId string) (*api.RangeInfo, error) {
	// TODO: 实现从云辅控获取调节范围信息
	// 目前返回模拟数据
	storageUpper := float32(500)
	storageLower := float32(-500)
	pvUpper := float32(1000)
	pvLower := float32(0)
	chargeUpper := float32(300)
	chargeLower := float32(-300)

	return &api.RangeInfo{
		StorageUpper:         storageUpper,
		StorageLower:         storageLower,
		PhotovoltaicUpper:    pvUpper,
		PhotovoltaicLower:    pvLower,
		ChargingPileGunUpper: chargeUpper,
		ChargingPileGunLower: chargeLower,
	}, nil
}

// GetVoltageOverTime 获取电压合格率
// 作用：从 yfk-dataquery-service 获取设备的电压合格率
// 必要性：用于线路平衡计算中的电压合格率分析
func (s *yfkAdapterService) GetVoltageOverTime(ctx context.Context, tokenId, deviceId string) (*float32, error) {
	return s.yfkClient.DataQueryService().GetVoltageOverTime(tokenId, deviceId)
}

// GetOverLoadValue 获取过载值
func (s *yfkAdapterService) GetOverLoadValue(ctx context.Context, tokenId, deviceId string) (*float32, error) {
	deviceId = deviceId + ":LoadRate"
	value, err := s.yfkClient.DataQueryService().GetDtYc(deviceId)
	if err != nil {
		return nil, err
	}
	return &value, nil
}

// GetDeviceById 根据ID获取设备信息
// 作用：从 yfk-config-service 获取设备详细信息
func (s *yfkAdapterService) GetDeviceById(ctx context.Context, tokenId, deviceId string) (*api.DeviceDTO, error) {
	return s.yfkClient.ConfigDataService().GetDeviceById(tokenId, deviceId)
}

// GetLineById 根据ID获取线路信息
func (s *yfkAdapterService) GetLineById(ctx context.Context, tokenId, lineId string) (*api.LineInfo, error) {
	return s.yfkClient.ConfigDataService().GetLineById(tokenId, lineId)
}

// ListSwitch 查询线路下的开关设备
func (s *yfkAdapterService) ListSwitch(ctx context.Context, lineId string) ([]*api.SwitchEquipmentVO, error) {
	return s.yfkClient.ConfigDataService().ListSwitch(lineId)
}

// ListHistoryYc 查询历史遥测数据
// 方法作用：从云辅控服务获取指定终端的历史遥测数据
// 必要性：用于线路平衡计算中的电压合格率、负载率等历史数据分析
func (s *yfkAdapterService) ListHistoryYc(ctx context.Context, terminalIds []string, propertyName string, startTime, endTime string) ([]*api.HistoryYcVo, error) {
	return s.yfkClient.DataQueryService().ListHistoryYc(terminalIds, propertyName, startTime, endTime)
}

// TransformerPowerLine 查询馈线下配变功率曲线
func (s *yfkAdapterService) TransformerPowerLine(ctx context.Context, lineId string, startTime, endTime string) ([]*api.HistoryRecordData, error) {
	return s.yfkClient.DataQueryService().TransformerPowerLine(startTime, endTime, lineId)
}

// GetPowerById 根据ID获取功率信息
func (s *yfkAdapterService) GetPowerById(ctx context.Context, tokenId, stationMrid, feederMrid, radioAreaMrid string) (*api.PowerInfo, error) {
	return s.yfkClient.DataQueryService().GetPowerById(tokenId, stationMrid, feederMrid, radioAreaMrid)
}

// SendSetParamCmd 发送设置参数命令（待实现）
func (s *yfkAdapterService) SendSetParamCmd(ctx context.Context, controlId, tokenId, propertyName, value string, execType int, execId, execSource string) error {
	// TODO: 实现发送设置参数命令到云辅控
	return nil
}

// GetControlZoneByLine 查询线路下的可控台区
func (s *yfkAdapterService) GetControlZoneByLine(ctx context.Context, tokenId, lineId string) ([]api.ZoneInfo, error) {
	return s.yfkClient.ConfigDataService().GetControlZoneByLine(tokenId, lineId)
}

// GetRangeData 获取调节范围数据（从Redis或实时数据服务）
func (s *yfkAdapterService) GetRangeData(ctx context.Context, tenantId, lineId, courtsId string) (*api.RangeDataVO, error) {
	return s.yfkClient.DataQueryService().GetRangeData(tenantId, lineId, courtsId)
}

// GetRadioAreaByType 按类型查询台区
func (s *yfkAdapterService) GetRadioAreaByType(ctx context.Context, dto *api.RadioAreaDTO) ([]*api.RadioAreaAndTransformerVO, error) {
	return s.yfkClient.DataQueryService().GetRadioAreaByType(dto)
}

// GetListByTypes 按类型查询设备列表
func (s *yfkAdapterService) GetListByTypes(ctx context.Context, tokenId, lineId string, types []string) ([]*api.Equipment, error) {
	// TODO: 实现从云辅控按类型查询设备列表
	return nil, nil
}

// QueryEquipmentRatedCurrent 查询设备额定电流
func (s *yfkAdapterService) QueryEquipmentRatedCurrent(ctx context.Context, tokenId string, ids []string) ([]*api.EquipmentRatedCurrent, error) {
	// TODO: 实现从云辅控查询设备额定电流
	return nil, nil
}

// ListSwitchByQuery 根据查询条件查询开关设备
func (s *yfkAdapterService) ListSwitchByQuery(ctx context.Context, tokenId string, queryVO *api.SwitchQueryVO) ([]*api.SwitchEquipmentVO, error) {
	// TODO: 实现从云辅控按条件查询开关设备
	return nil, nil
}
