package yfk

import (
	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
)

// Client YFK客户端接口
type Client interface {
	ConfigDataService() ConfigDataService
	DataQueryService() DataQueryService
	TopoService() TopoService
}

// ConfigDataService 配置数据服务接口（yfk-config-service）
type ConfigDataService interface {
	// SettingService 系统配置服务
	Page(page, rows int, code, name, value, groups string) ([]*api.Setting, error)

	// BaseEquipmentTypeService 基础设备类型服务
	QueryModel() ([]*api.BaseEquipmentTypeDto, error)

	// QueryEquipmentService 设备查询服务
	ListAllBindSecondEquipment(params *api.BindSecondFeederDTO) ([]*api.BindSecondEquipment, error)

	// EquipmentService 设备服务
	QueryRadioAreaPTFList(ids []string) ([]*api.PowerTransformerDTO, error)

	// BaseElectricityUserService 基础电力用户服务
	GetUserDetailByRadioAreaMrid(mrid string, t int) ([]*api.ElectricityUserGroupDTO, error)
	GetUserAndEquipmentDetail(mrid string, t int) ([]*api.NewEnergyInfoConfigs, error)

	// GetDeviceById 根据ID获取设备信息
	GetDeviceById(tokenId, deviceId string) (*api.DeviceDTO, error)

	// GetLineById 根据ID获取线路信息
	GetLineById(tokenId, lineId string) (*api.LineInfo, error)

	// ListSwitch 查询线路下的开关设备
	ListSwitch(lineId string) ([]*api.SwitchEquipmentVO, error)

	// GetControlZoneByLine 查询线路下的可控台区
	GetControlZoneByLine(tokenId, lineId string) ([]api.ZoneInfo, error)
}

// DataQueryService 数据查询服务接口（yfk-dataquery-service）
type DataQueryService interface {
	// ListHistoryYc 查询历史遥测数据
	ListHistoryYc(terminalIds []string, propertyName string, startTime, endTime string) ([]*api.HistoryYcVo, error)

	// GetRangeData 获取调节范围数据
	GetRangeData(tenantId, lineId, courtsId string) (*api.RangeDataVO, error)

	// GetVoltageOverTime 获取电压合格率
	GetVoltageOverTime(tokenId, deviceId string) (*float32, error)

	// GetDtYc 查询实时遥测数据
	GetDtYc(deviceId string) (float32, error)

	// GetPowerById 根据ID获取功率信息
	GetPowerById(tokenId, stationMrid, feederMrid, radioAreaMrid string) (*api.PowerInfo, error)

	// TransformerPowerLine 查询馈线下配变功率曲线
	TransformerPowerLine(beginTime, endTime, lineId string) ([]*api.HistoryRecordData, error)

	// GetRadioAreaByType 按类型查询台区
	GetRadioAreaByType(dto *api.RadioAreaDTO) ([]*api.RadioAreaAndTransformerVO, error)
}

// TopoService 拓扑服务接口（yfk-topo-service）
type TopoService interface {
	// QueryOutputSwitchByFeederId 根据馈线ID查询出线开关
	QueryOutputSwitchByFeederId(feederId string) (*api.SwitchDTO, error)

	// QueryRelationShipByGraphId 根据图形ID查询关系
	QueryRelationShipByGraphId(graphId, snapName string) (*api.TreeNodeDTO, error)

	// QueryRelatedSwitchByTransformerId 根据变压器查找直接关联的开关
	QueryRelatedSwitchByTransformerId(transformerId string) (*api.SwitchDTO, error)
}
