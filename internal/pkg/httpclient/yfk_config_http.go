package httpclient

import (
	das_config_api "git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/dataquery_api"
	"git.utapp.cn/das-go/internal/das-config-server/api/electricity_user"
	"git.utapp.cn/das-go/internal/das-config-server/api/equipment"
	"git.utapp.cn/das-go/internal/das-config-server/api/feeder"
	"git.utapp.cn/das-go/internal/das-config-server/api/power_area"
	"git.utapp.cn/das-go/internal/das-config-server/api/radio_area"
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/api/subregion"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/model"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseelectricityuser"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasefeeder"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasepowerarea"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseradioarea"
	"git.utapp.cn/das-go/internal/pkg/httpclient/api"
)

type YfkHttpClient interface {
	BaseElectricityUserService() BaseElectricityUserService
	BaseEquipmentTypeService() BaseEquipmentTypeService
	SettingService() SettingService
	QueryEquipmentService() QueryEquipmentService
	EquipmentService() EquipmentService
	BaseRadioAreaService() BaseRadioAreaClient
	BaseFeederService() BaseFeederService
	BasePowerAreaService() BasePowerAreaClient
	GraphConfigService() GraphConfigService
	BaseStationService() BaseStationService
	RealtimeDataQueryService() RealtimeDataQueryService
	BaseSubregionService() BaseSubregionService
	ScadaYkService() ScadaYkService
	RemoteControlService() RemoteControlService
}

type SettingService interface {
	Page(page, rows int, code, name, value, groups string) ([]*api.Setting, error)
}

type BaseEquipmentTypeService interface {
	QueryModel() ([]*api.BaseEquipmentTypeDto, error)
}

type QueryEquipmentService interface {
	ListSwitch(params *api.SwitchQueryVO) ([]*api.SwitchEquipmentVO, error)
	GetListByTypes(params *api.GetListByTypesDTO) ([]*api.BaseEquipment, error)
	ListAllBindSecondEquipment(params *api.BindSecondFeederDTO) ([]*api.BindSecondEquipment, error)
	GetStatisticData(stationMrid, feederMrid, radioAreaMrid string) (*api.StatisticsDataVO, error)
	ListPointInfoByDevices(params *api.ObjectDataDTO) ([]*api.DeviceObject, error)
	GetDtYc(stationMrid, bayMrids, equipmentMrids, types, keyword string) ([]*api.YcPageVo, error)
	GetRangeData(stationMrid, feederMrid, radioAreaMrid string) (*api.RangeDataVO, error)
	GetAdjustRange(powerAreaMrid string) (*api.RangeDataVO, error)
	GetHistoryRecordVoList(mridList []string, beginTime, endTime string) ([]*api.HistoryRecordVo, error)
	TransformerPowerLine(beginTime, endTime, lineId string) ([]*api.HistoryRecordData, error)
	QueryEquipmentRatedCurrent(ids []string) ([]*api.EquipmentRatedCurrent, error)
	GetRadioAreaByType(dto *api.RadioAreaDTO) ([]*api.RadioAreaAndTransformerVO, error)
	StrategyList(microgridMrid string) ([]*das_config_api.EconomicStrategyVo, error)
	GetNetworkDataVo(powerAreaMrid string) (*dataquery_api.NetworkDataVO, error)
}

// BaseElectricityUserService 用户配置服务
type BaseElectricityUserService interface {
	// GetUserDetailByRadioAreaMrid 根据mrid获取用户详情
	// t = 1 台区
	// t = 2 变压器
	GetUserDetailByRadioAreaMrid(mrid string, t int) ([]*api.ElectricityUserGroupDTO, error)
	GetUserAndEquipmentDetail(mrid string, t int) ([]*api.NewEnergyInfoConfigs, error)
	GetAllShellBreaker(mrid string, t int) ([]*api.BreakerInfoVO, error)
	GetUserDetail(userIds []string) ([]*api.ElectricityUserGroupDTO, error)
	UserBindGraph(electricityUserId string, graphId string) (bool, error)
	ListBaseElectricityUser(*electricity_user.BaseElectricityUserQueryDTO) ([]*tbaseelectricityuser.TBaseElectricityUser, error)
}

// EquipmentService 设备服务
type EquipmentService interface {
	QueryRadioAreaPTFList(ids []string) ([]*api.PowerTransformerDTO, error)
	ImportEquipment(data *api.ImportEquipmentDto) error
	ListLedgerCaseByEquipmentMrid(equipmentMrid string, psrType *string) (*api.BaseEquipmentSmalltypeDto, error)
	ListVo(mrid string) (*equipment.EquipmentPageVO, error)
	QueryEquipmentRatedCurrent(equipmentIdList []string) ([]*equipment.EquipmentRatedCurrent, error)
	List(dto *equipment.EquipmentQueryOneDTO) ([]*equipment.EquipmentVO, error)
}

type BaseRadioAreaService interface {
	List(req *radio_area.RadioAreaQueryDTO) ([]*radio_area.BaseRadioAreaDTO, error)
	ListByFeederHasTransfer(feederMrid string) ([]*radio_area.RadioAreaTransformerVO, error)
}

// BaseRadioAreaClient 台区基础数据客户端（扩展 BaseRadioAreaService）
type BaseRadioAreaClient interface {
	BaseRadioAreaService
	GetRadioAreaById(mrid string) (*tbaseradioarea.TBaseRadioArea, error)
}

// BaseFeederService 馈线基础数据服务
type BaseFeederService interface {
	ListByMridList(data *feeder.FeederQueryDTO) ([]*tbasefeeder.TBaseFeeder, error)
	GetFeeder(mrid string) (*tbasefeeder.TBaseFeeder, error)
}

type BaseStationService interface {
}

type RealtimeDataQueryService interface {
	GetDtYxPage(dto dataquery_api.YxPageQueryDTO) ([]*dataquery_api.YxPageVo, error)
	GetRealtimeData(typeParam string, mridList string) (*dataquery_api.RealTimeData, error)
}

// GraphConfigService 图形配置服务
type GraphConfigService interface {
	UpdateGraphId(dto *das_config_api.UpdateGraphIdDTO) (bool, error)
	GetBalanceConfig(dto *das_config_api.ActiveBalanceDTO) (*das_config_api.ActiveBalanceVO, error)
}

type BaseSubregionService interface {
	GetRouteByMrid(mrid string, tmp string) (*subregion.RouteVo, error)
}

// BasePowerAreaClient 供区基础数据客户端
type BasePowerAreaClient interface {
	List(data *power_area.PowerAreaQueryDTO) ([]*tbasepowerarea.TBasePowerArea, error)
}
type ScadaYkService interface {
	Page(dto *scada_api.ScadaYkPageQueryDTO) ([]*scada_api.YkPageVO, error)
}

type RemoteControlService interface {
	SendPwYkCmd(ctrlReqInfo *model.CtrlReqInfo) (string, error)
	SendPwParamCmd(paramReqInfo *model.PWParamReqInfo) (string, error)
}
