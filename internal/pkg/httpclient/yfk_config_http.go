package httpclient

import (
	"context"

	dasbasicapi "git.utapp.cn/das-go/internal/das-basic-server/api"
	das_config_api "git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/dataquery_api"
	"git.utapp.cn/das-go/internal/das-config-server/api/electricity_user"
	"git.utapp.cn/das-go/internal/das-config-server/api/equipment"
	"git.utapp.cn/das-go/internal/das-config-server/api/feeder"
	"git.utapp.cn/das-go/internal/das-config-server/api/power_area"
	"git.utapp.cn/das-go/internal/das-config-server/api/radio_area"
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/api/station"
	"git.utapp.cn/das-go/internal/das-config-server/api/subregion"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/model"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseelectricityuser"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasefeeder"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasepowerarea"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseradioarea"
	topoapi "git.utapp.cn/das-go/internal/das-graph-server/api"
	graphmodel "git.utapp.cn/das-go/internal/das-graph-server/model"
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
	BaseTagService() BaseTagService
	NewTagService() NewTagService
	TopoToolboxService() TopoToolboxService
	TopoGraphService() TopoGraphService
}

type SettingService interface {
	Page(ctx context.Context, page, rows int, code, name, value, groups string) ([]*api.Setting, error)
}

type BaseEquipmentTypeService interface {
	QueryModel(ctx context.Context) ([]*api.BaseEquipmentTypeDto, error)
}

type QueryEquipmentService interface {
	ListSwitch(ctx context.Context, params *api.SwitchQueryVO) ([]*api.SwitchEquipmentVO, error)
	GetListByTypes(ctx context.Context, params *api.GetListByTypesDTO) ([]*api.BaseEquipment, error)
	ListAllBindSecondEquipment(ctx context.Context, params *api.BindSecondFeederDTO) ([]*api.BindSecondEquipment, error)
	GetStatisticData(ctx context.Context, stationMrid, feederMrid, radioAreaMrid string) (*api.StatisticsDataVO, error)
	ListPointInfoByDevices(ctx context.Context, params *api.ObjectDataDTO) ([]*api.DeviceObject, error)
	GetDtYc(ctx context.Context, stationMrid, bayMrids, equipmentMrids, types, keyword string) ([]*api.YcPageVo, error)
	GetDtYx(ctx context.Context, stationMrid, bayMrids, equipmentMrids, types, keyword string) ([]*dataquery_api.YxPageVo, error)
	GetRangeData(ctx context.Context, stationMrid, feederMrid, radioAreaMrid string) (*api.RangeDataVO, error)
	GetAdjustRange(ctx context.Context, powerAreaMrid string) (*api.RangeDataVO, error)
	GetHistoryRecordVoList(ctx context.Context, mridList []string, beginTime, endTime string) ([]*api.HistoryRecordVo, error)
	TransformerPowerLine(ctx context.Context, beginTime, endTime, lineId string) ([]*api.HistoryRecordData, error)
	QueryEquipmentRatedCurrent(ctx context.Context, ids []string) ([]*api.EquipmentRatedCurrent, error)
	GetRadioAreaByType(ctx context.Context, dto *api.RadioAreaDTO) ([]*api.RadioAreaAndTransformerVO, error)
	StrategyList(ctx context.Context, microgridMrid string) ([]*das_config_api.EconomicStrategyVo, error)
	GetNetworkDataVo(ctx context.Context, powerAreaMrid string) (*dataquery_api.NetworkDataVO, error)
}

// BaseElectricityUserService 用户配置服务
type BaseElectricityUserService interface {
	// GetUserDetailByRadioAreaMrid 根据mrid获取用户详情
	// t = 1 台区
	// t = 2 变压器
	GetUserDetailByRadioAreaMrid(ctx context.Context, mrid string, t int) ([]*api.ElectricityUserGroupDTO, error)
	GetUserAndEquipmentDetail(ctx context.Context, mrid string, t int) ([]*api.NewEnergyInfoConfigs, error)
	GetAllShellBreaker(ctx context.Context, mrid string, t int) ([]*api.BreakerInfoVO, error)
	GetUserDetail(ctx context.Context, userIds []string) ([]*api.ElectricityUserGroupDTO, error)
	UserBindGraph(ctx context.Context, electricityUserId string, graphId string) (bool, error)
	ListBaseElectricityUser(ctx context.Context, dto *electricity_user.BaseElectricityUserQueryDTO) ([]*tbaseelectricityuser.TBaseElectricityUser, error)
}

// EquipmentService 设备服务
type EquipmentService interface {
	QueryRadioAreaPTFList(ctx context.Context, ids []string) ([]*api.PowerTransformerDTO, error)
	ImportEquipment(ctx context.Context, data *api.ImportEquipmentDto) error
	ListLedgerCaseByEquipmentMrid(ctx context.Context, equipmentMrid string, psrType *string) (*api.BaseEquipmentSmalltypeDto, error)
	ListVo(ctx context.Context, mrid string) (*equipment.EquipmentPageVO, error)
	QueryEquipmentRatedCurrent(ctx context.Context, equipmentIdList []string) ([]*equipment.EquipmentRatedCurrent, error)
	List(ctx context.Context, dto *equipment.EquipmentQueryOneDTO) ([]*equipment.EquipmentVO, error)
	PageOneNew(ctx context.Context, dto *equipment.EquipmentQueryNewDTO) ([]*equipment.EquipmentPageVO, int, error)
	PageSecondNew(ctx context.Context, dto *equipment.EquipmentQueryNewDTO) ([]*equipment.EquipmentPageVO, int, error)
}

type BaseRadioAreaService interface {
	List(ctx context.Context, req *radio_area.RadioAreaQueryDTO) ([]*radio_area.BaseRadioAreaDTO, error)
	ListByFeederHasTransfer(ctx context.Context, feederMrid string) ([]*radio_area.RadioAreaTransformerVO, error)
}

// BaseRadioAreaClient 台区基础数据客户端（扩展 BaseRadioAreaService）
type BaseRadioAreaClient interface {
	BaseRadioAreaService
	GetRadioAreaById(ctx context.Context, mrid string) (*tbaseradioarea.TBaseRadioArea, error)
}

// BaseFeederService 馈线基础数据服务
type BaseFeederService interface {
	ListByMridList(ctx context.Context, data *feeder.FeederQueryDTO) ([]*tbasefeeder.TBaseFeeder, error)
	GetFeeder(ctx context.Context, mrid string) (*tbasefeeder.TBaseFeeder, error)
}

type BaseStationService interface {
	GetById(ctx context.Context, mrid string) (*station.StationPageVO, error)
}

type RealtimeDataQueryService interface {
	GetDtYxPage(ctx context.Context, dto dataquery_api.YxPageQueryDTO) ([]*dataquery_api.YxPageVo, error)
	GetRealtimeData(ctx context.Context, typeParam string, mridList string) (*dataquery_api.RealTimeData, error)
}

// GraphConfigService 图形配置服务
type GraphConfigService interface {
	UpdateGraphId(ctx context.Context, dto *das_config_api.UpdateGraphIdDTO) (bool, error)
	GetBalanceConfig(ctx context.Context, dto *das_config_api.ActiveBalanceDTO) (*das_config_api.ActiveBalanceVO, error)
}

type BaseSubregionService interface {
	GetRouteByMrid(ctx context.Context, mrid string, tmp string) (*subregion.RouteVo, error)
}

// BasePowerAreaClient 供区基础数据客户端
type BasePowerAreaClient interface {
	List(ctx context.Context, data *power_area.PowerAreaQueryDTO) ([]*tbasepowerarea.TBasePowerArea, error)
}
type ScadaYkService interface {
	Page(ctx context.Context, dto *scada_api.ScadaYkPageQueryDTO) ([]*scada_api.YkPageVO, error)
}

type ScadaYxService interface {
	FindByMrid(ctx context.Context, mrid string) (*scada_api.YxPageVO, error)
}

type RemoteControlService interface {
	SendYkCmd(ctx context.Context, ctrlReqInfo *model.CtrlReqInfo) (string, error)
	SendPwYkCmd(ctx context.Context, ctrlReqInfo *model.CtrlReqInfo) (string, error)
	SendPwParamCmd(ctx context.Context, paramReqInfo *model.PWParamReqInfo) (string, error)
}

type BaseTagService interface {
	GetById(ctx context.Context, mrid string) (*dasbasicapi.BaseTagDTO, error)
	GetBatchByIds(ctx context.Context, mrids []string) ([]*dasbasicapi.BaseTagDTO, error)
}

type NewTagService interface {
	QueryTagsByDeviceId(ctx context.Context, status, deviceId string) ([]*dasbasicapi.TagDTO, error)
	QueryTagsByDeviceIds(ctx context.Context, status string, deviceIds []string) ([]*dasbasicapi.BaseTagDeviceDTO, error)
	QueryTagsByGraphId(ctx context.Context, graphId string) ([]*dasbasicapi.BaseTagDeviceDTO, error)
}

type TopoToolboxService interface {
	QueryGraphById(ctx context.Context, graphId string, level int) (*graphmodel.Graph, error)
}

type TopoGraphService interface {
	GetGraphInfoByGraphId(ctx context.Context, graphId string) (*topoapi.TopoGraphVO, error)
}
