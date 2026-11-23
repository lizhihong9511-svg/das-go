package srv_interface

import (
	"context"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tblackstartprocess"

	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/api/alarm_mq"
	"git.utapp.cn/das-go/internal/das-config-server/api/alarm_rpc"
	"git.utapp.cn/das-go/internal/das-config-server/api/alarm_statistic"
	"git.utapp.cn/das-go/internal/das-config-server/api/auto_balance"
	"git.utapp.cn/das-go/internal/das-config-server/api/black_strat"
	"git.utapp.cn/das-go/internal/das-config-server/api/common_config"
	"git.utapp.cn/das-go/internal/das-config-server/api/electricity_user"
	"git.utapp.cn/das-go/internal/das-config-server/api/equipment"
	"git.utapp.cn/das-go/internal/das-config-server/api/equipment_info"
	"git.utapp.cn/das-go/internal/das-config-server/api/feeder"
	"git.utapp.cn/das-go/internal/das-config-server/api/frequent_alarm"
	"git.utapp.cn/das-go/internal/das-config-server/api/history"
	"git.utapp.cn/das-go/internal/das-config-server/api/iot_api"
	"git.utapp.cn/das-go/internal/das-config-server/api/power_area"
	"git.utapp.cn/das-go/internal/das-config-server/api/radio_area"
	"git.utapp.cn/das-go/internal/das-config-server/api/region"
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/api/station"
	"git.utapp.cn/das-go/internal/das-config-server/api/subregion"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/event"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqsystable"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_basic_alarm"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_frequent_alarm"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_history_alarm"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_history_operate"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_intelligent_alarm_rule"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_message_history"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_radio_area_error"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_ring_alarm"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasealarmcategory"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasealarmlevel"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasealarmtype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasebay"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseelectricityuser"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseelectricityusertype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipmentclass"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipmentsmalltype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipmenttype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasefeeder"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasefeedertype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasemridtype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasepowerarea"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasepowerareatype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasepowergrid"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasepowergridunit"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseprofessiontype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseradioarea"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseradioareatype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseregion"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasestation"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasestationtype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasesubregion"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasesubregiontype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasetag"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasevoltagebase"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasevoltagelevel"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tblackstarthistory"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tcalculation"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tcalculationycalarm"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tcalculationyxalarm"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tmapinfo"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/trolemap"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/trolesubregion"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadadd"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadaset"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadasettype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayc"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadaycalarm"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadaycglossary"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayctype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayk"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadaykglossary"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayktype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayx"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayxalarm"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayxglossary"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayxtype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tsyssetting"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
)

// Service 总服务接口
type Service interface {
	Store() store.Factory
	AcqStore() store.AcqFactory
	EquipmentService() EquipmentService
	QueryEquipmentService() QueryEquipmentService
	EquipmentTypeService() EquipmentTypeService
	StationService() StationService
	RegionService() RegionService
	SubregionService() SubregionService
	FeederService() FeederService
	// BlackStartService 黑启动服务获取。
	// 返回 error 用于让调用方主动处理依赖（Redis/NATS/ControlService）初始化的失败，
	// 避免历史上"吞掉失败 → 后续流程 panic"的隐患。
	BlackStartService() (BlackStartService, error)
	AutoBalanceService() (AutoBalanceService, error)
	IotLedgerService() IotLedgerService
	MicrogridConfigService() MicrogridConfigService
	GraphConfigService() GraphConfigService
	RadioAreaService() RadioAreaService
	CalculationService() CalculationService
	CalculationYcAlarmService() CalculationYcAlarmService
	CalculationYxAlarmService() CalculationYxAlarmService
	ElectricityUserService() ElectricityUserService
	EquipmentSmallTypeService() EquipmentSmallTypeService
	PowerAreaService() PowerAreaService
	ScadaYcTypeService() ScadaYcTypeService
	ScadaYxTypeService() ScadaYxTypeService
	ScadaYkTypeService() ScadaYkTypeService
	ScadaYcGlossaryService() ScadaYcGlossaryService
	ScadaYxGlossaryService() ScadaYxGlossaryService
	ScadaYkGlossaryService() ScadaYkGlossaryService
	ScadaYxService() ScadaYxService
	ScadaYxAlarmService() ScadaYxAlarmService
	ScadaYcAlarmService() ScadaYcAlarmService
	ScadaYcService() ScadaYcService
	ScadaYkService() ScadaYkService
	ScadaSetService() ScadaSetService
	ScadaDdService() ScadaDdService
	BaseScadaService() BaseScadaService
	SubregionTypeService() SubregionTypeService
	StationTypeService() StationTypeService
	FeederTypeService() FeederTypeService
	RadioAreaTypeService() RadioAreaTypeService
	ElectricityUserTypeService() ElectricityUserTypeService
	PowerAreaTypeService() PowerAreaTypeService
	EquipmentClassService() EquipmentClassService
	AlarmLevelConfigService() AlarmLevelConfigService
	AlarmTypeConfigService() AlarmTypeConfigService
	AlarmCategoryConfigService() AlarmCategoryConfigService
	SysSettingConfigService() SysSettingConfigService
	MapInfoService() MapInfoService
	MridTypeService() MridTypeService
	SysTableConfigService() SysTableConfigService
	VoltageLevelService() VoltageLevelService
	VoltageBaseService() VoltageBaseService
	BuiltInService() BuiltInService
	RoleSubregionService() RoleSubregionService
	BasicAlarmService() BasicAlarmService
	HistoryAlarmService() HistoryAlarmService
	RingAlarmService() RingAlarmService
	IntelligentAlarmRuleService() IntelligentAlarmRuleService
	StatisticAlarmService() StatisticAlarmService
	AlarmStatisticVOService() AlarmStatisticVOService
	FrequentAlarmService() FrequentAlarmService
	EquipmentInfoApi() EquipmentInfoApi
	RadioAreaErrorService() RadioAreaErrorService
	MessageHistoryService() MessageHistoryService
	HistoryOperateService() HistoryOperateService
	UnifiedHistoryService() UnifiedHistoryService
	DataQueryService() DataQueryService
	AcqService() AcqService
	AlarmService() AlarmService
	CacheService() CacheService
	ConfigVersionDb0Service() ConfigVersionDb0Service
	BaseTagService() BaseTagService
}

// EquipmentTypeService 设备类型服务接口
type EquipmentTypeService interface {
	GetEquipmentTypeIds(ctx *gin.Context, equipmentClass int) ([]*tbaseequipmenttype.TBaseEquipmentType, error)
	Add(c *gin.Context, e *equipment.BaseEquipmentTypeDTO) (bool, error)
	Update(c *gin.Context, e *equipment.BaseEquipmentTypeDTO) (bool, error)
	Delete(c *gin.Context, id string) (bool, error)
	List(c *gin.Context, class string, keyword string) ([]*tbaseequipmenttype.TBaseEquipmentType, error)
	QueryModelByid(c *gin.Context, id string) (*equipment.BaseEquipmentTypeDTO, error)
	IsUsedOfSmallType(c *gin.Context, mrid string) (bool, error)
	QueryModel(c *gin.Context) ([]*equipment.EquipmentTypeModelDTO, error)
}

// SubregionTypeService 子区域类型服务接口
type SubregionTypeService interface {
	Add(context *gin.Context, s *subregion.SubregionTypeDTO) (bool, error)
	Update(context *gin.Context, s *subregion.SubregionTypeDTO) (bool, error)
	Delete(context *gin.Context, id string) (bool, error)
	IsUsedOfSmallType(context *gin.Context, mrid string) (bool, error)
	BatchDelete(context *gin.Context, list []string) (bool, error)
	List(context *gin.Context) ([]*tbasesubregiontype.TBaseSubregionType, error)
	QueryModelByid(context *gin.Context, id string) (*subregion.SubregionTypeDTO, error)
	Page(context *gin.Context, page string, size int64, keyword string) ([]*subregion.SubregionTypeVO, int, error)
}

type EquipmentService interface {
	PageOne(ctx *gin.Context, filter *api.EquipmentReq) ([]*api.EquipmentVO, int64, error)
	PageSecond(ctx *gin.Context, filter *api.EquipmentReq) ([]*api.EquipmentVO, int64, error)
	Delete(c *gin.Context, mrid string) (bool, error)
	BatchDelete(c *gin.Context, mrids string) (bool, error)
	Add(c *gin.Context, t *tbaseequipment.TBaseEquipment) (bool, error)
	UpdateEquipment(c *gin.Context, t *tbaseequipment.TBaseEquipment) (bool, error)
	List(c *gin.Context, stationMrid, bayMrid string, equclassid, equipmentType, equipmentSmallType *int64,
		voltageBaseMrid string, professionType *int64, keyword, regionMrid, subregionMrid, feederMrid,
		areaMrid, gridMrid, gridUnitMrid, radioAreaMrid, electricityUserMrid, ip string) ([]*tbaseequipment.TBaseEquipment, error)
	ListByQueryDTO(c *gin.Context, queryDTO *equipment.EquipmentQueryOneDTO) ([]*equipment.EquipmentVO, error)
	//根据设备mrid删除设备点表
	DeleteScadaByMrid(c *gin.Context, mrid string) (bool, error)
	ListEquipmentByMrids(c *gin.Context, equipmentMridSet []string) ([]*tbaseequipment.TBaseEquipment, error)
	AddAndUpdateCase(c *gin.Context, e *equipment.BaseEquipmentCaseDTO) (bool, error)
	AddEquipmentAndCaseRPC(c *gin.Context, e *equipment.AddEquipmentRpcDTO) (*tbaseequipment.TBaseEquipment, error)
	AddEquipmentAndCase(c *gin.Context, e *equipment.AddEquipmentAndCase) (bool, error)
	AddEquipmentAndCaseCipherRPC(c *gin.Context, e *equipment.AddEquipmentRpcDTO) (*tbaseequipment.TBaseEquipment, error)
	AddEquipmentAndCaseCipherNew(c *gin.Context, e *equipment.AddEquipmentAndCase) (bool, error)
	ListCaseByMrid(c *gin.Context, mrid string) (*equipment.BaseEquipmentSmalltypeDTO, error)
	GetSimpleList(c *gin.Context, subRegionMrid string, name string, countInt64 int64) ([]equipment.EquipmentSimpleVO, error)
	GetSimpleListByFileds(c *gin.Context, e *equipment.EquipmentSimpleQueryDTO) ([]equipment.EquipmentSimpleVO, error)
	UpdateEquipmentAndCase(c *gin.Context, e *equipment.UpdataEquipmentAndCase) (bool, error)
	//这个不会删除acq点
	DeleteScadaByModelCase(c *gin.Context, mrid string) (string, error)
	//这个删除会同步删除五遥的acq点
	DeletePointByModelCase(c *gin.Context, mrid string) (bool, error)
	AutoAddAcqScadaSync(c *gin.Context, andCase equipment.AddEquipmentAndCase) (bool, error)
	UpdateEquipmentRPC(c *gin.Context, e *equipment.UpdateEquipmentDTO) (bool, error)
	BatchUpdate(c *gin.Context, e *equipment.UpdateEquipmentAndStationDTO) (bool, error)
	UpdatePointStation(c *gin.Context, mrid string, station string) (bool, error)
	PageOneNew(c *gin.Context, e *equipment.EquipmentQueryNewDTO) ([]*equipment.EquipmentPageVO, int, error)
	PageSecondNew(c *gin.Context, e *equipment.EquipmentQueryNewDTO) ([]*equipment.EquipmentPageVO, int, error)
	Clone(c *gin.Context, mrid string) (*equipment.EquipmentPageVO, error)
	ListVo(c *gin.Context, mrid string) (*equipment.EquipmentPageVO, error)
	ListByMridList(c *gin.Context, dto equipment.EquipmentQueryDTO) ([]*equipment.EquipmentVO, error)
	ImportEquipment(c *gin.Context, dto equipment.ImportEquipmentDTO) (bool, error)
	ListCaseByEquipmentTypeId(c *gin.Context, mrid string) (equipment.BaseEquipmentTypeVO, error)
	GetChildren(c *gin.Context, stationMrid string, mrid string) ([]*tbaseequipment.TBaseEquipment, error)
	DeletePointByMrids(c *gin.Context, mrids []string) (bool, error)
	GetExcelExportList(c *gin.Context, equclassid int, stationMrid string) ([]*tbaseequipment.TBaseEquipment, error)
	GetBreakerByFeeders(c *gin.Context, feeders []string) ([]*tbaseequipment.TBaseEquipment, error)
	GetListByTypes(c *gin.Context, dto equipment.GetListByTypesDTO) ([]*tbaseequipment.TBaseEquipment, error)
	BatchUpdateEquipmentLedgerCase(c *gin.Context, dto equipment.BatchUpdateLedgerCaseDTO) (bool, error)
	QueryBoundEquipmentList(c *gin.Context, dto equipment.QueryBoundEquipmentListDTO) ([]*equipment.EquipmentPageVO, int, error)
	ListByBays(c *gin.Context, dto equipment.ListByBaysDTO) ([]*equipment.EquipNameDescriptionVO, error)
	QueryMainPTF(c *gin.Context, subregionMrid string, stationMrid string, name string, returnMaxCount int64) ([]*equipment.EquipmentSimpleVO, error)
	ImportRadioAssetFile(c *gin.Context, assets []equipment.RadioAreaAsset) (bool, error)
	QueryEquipmentRatedCurrent(c *gin.Context, equipmentIdList []string) ([]equipment.EquipmentRatedCurrent, error)
	ImportPowerTransformerAssetFile(c *gin.Context, assets []equipment.PowerTransformerAsset) (bool, error)
	ListLedgerCaseByEquipmentMrid(c *gin.Context, mrid string) (*equipment.BaseEquipmentSmalltypeDTO, error)
	UpdateEquipmentOperationStatus(c *gin.Context, list []string, status string) (bool, error)
	QueryPTFList(c *gin.Context, mrid string) ([]*equipment.SpecificPowerTransformer, error)
	QueryRadioAreaPTFList(c *gin.Context, feederMridList []string) ([]*equipment.SpecificPowerTransformer, error)
	QuerySpecificPTFList(c *gin.Context, feederMrid string) ([]*equipment.SpecificPTFInfo, error)
	GetSimpleListByFiledsNew(c *gin.Context, dto *equipment.EquipmentSimpleQueryDTO) ([]*equipment.EquipmentSimpleVO, error)
}

type QueryEquipmentService interface {
	ListSwitch(c *gin.Context, vo equipment.SwitchQueryVO) ([]*equipment.SwitchEquipmentVO, error)
	QueryCourtsScuId(c *gin.Context, id string) ([]*string, error)
	ListAllBindSecondEquipment(c *gin.Context, dto equipment.BindSecondFeederDTO) ([]*equipment.BindSecondEquipmentVO, error)
	QuerySeconEquipmentHaveOne(c *gin.Context, dto equipment.QueryEquipmentDTO) ([]*tbaseequipment.TBaseEquipment, error)
	QueryAllMicroSwitch(c *gin.Context, dto equipment.QueryEquipmentDTO) ([]*tbaseequipment.TBaseEquipment, error)
	PageOneNoParent(c *gin.Context, dto equipment.QueryEquipmentDTO) ([]*equipment.EquipmentPageVO, int, error)
	DeleteEquipmentPartPoint(c *gin.Context, dto equipment.DeleteEquipmentPartPointDTO) (bool, error)
	QueryTerminalSecondLedger(c *gin.Context, dto equipment.QueryEquipmentDTO) ([]*equipment.TerminalSecondLedgerVO, error)
	QueryPhotovoltaicCapacity(c *gin.Context, radioAreaMrid string, mrid string) (float64, error)
}

// StationService 厂站服务接口
type StationService interface {
	Add(context *gin.Context, t *tbasestation.TBaseStation) (bool, error)
	Delete(context *gin.Context, id string) (bool, error)
	BatchDelete(context *gin.Context, mrids string) (bool, error)
	List(context *gin.Context, subregionMrid string, level int, name string) ([]*tbasestation.TBaseStation, int64, error)
	Page(context *gin.Context, s *station.StationQueryDTO) ([]*station.StationPageVO, int64, error)
	GetStationList(context *gin.Context, s *station.StationQueryDTO) ([]*station.StationPageVO, int64, error)
	BatchCreateOrUpdate(context *gin.Context, stations []tbasestation.TBaseStation) (bool, error)
	Update(context *gin.Context, t *tbasestation.TBaseStation) (bool, error)
	GetById(context *gin.Context, mrid string) (*tbasestation.TBaseStation, bool)
	ListByRegion(c *gin.Context, regionMrid string, subregionMrid string) ([]*tbasestation.TBaseStation, error)
}

// RegionService 区域服务接口
type RegionService interface {
	Add(context *gin.Context, t *tbaseregion.TBaseRegion) (bool, error)
	Update(context *gin.Context, t *tbaseregion.TBaseRegion) (bool, error)
	Delete(context *gin.Context, mrid string) (bool, error)
	BatchDelete(context *gin.Context, mrids string) (bool, error)
	List(context *gin.Context, name string, aliasName string) ([]*tbaseregion.TBaseRegion, error)
	Page(context *gin.Context, dto region.RegionPageQueryDTO) ([]*tbaseregion.TBaseRegion, int64, error)
	ListRegion(context *gin.Context, dto region.RegionPageQueryDTO) ([]*tbaseregion.TBaseRegion, error)
}

// SubregionService 子区域服务接口
type SubregionService interface {
	Add(context *gin.Context, t *tbasesubregion.TBaseSubregion) (bool, error)
	Update(context *gin.Context, t *tbasesubregion.TBaseSubregion) (bool, error)
	Delete(context *gin.Context, mrid string) (bool, error)
	BatchDelete(context *gin.Context, mrids string) (bool, error)
	List(context *gin.Context, mrid string, name string, aliasName string) ([]*subregion.SubregionVO, error)
	GetSubregion(context *gin.Context, mrid string) (*subregion.SubregionVO, error)
	Page(context *gin.Context, s *subregion.SubregionQueryDTO) ([]*subregion.SubregionVO, int, error)
	ListSubregion(context *gin.Context, s *subregion.SubregionQueryDTO) ([]*subregion.SubregionVO, error)
	GetSubregionTree(context *gin.Context, mrid string) ([]*subregion.BaseDataTreeNode, error)
	GetSubregionTreeForZD(context *gin.Context, mrid string) (*subregion.BaseDataTreeNode, error)
	ListSubregionAreaChild(context *gin.Context, s *subregion.SubregionQueryDTO) ([]*subregion.SubregionChildVo, error)
	ListSubregionAreaChildPage(context *gin.Context, s *subregion.SubregionQueryDTO) ([]*subregion.SubregionChildVo, int, error)
	GetSubregionAreaChildList(context *gin.Context, mrid string) ([]*subregion.SubregionVO, error)
	GetSubregionAreaChildByStation(context *gin.Context, mrid string) (subregion.SubregionVO, error)
	GetSubregionAreaTreeRPC(context *gin.Context, mrid string, flag bool) (*subregion.BaseMonitorTreeNode, error)
	GetById(c *gin.Context, mrid string) (*tbasesubregion.TBaseSubregion, error)
	GetRouteByMrid(c *gin.Context, mrid string, tmp string) (subregion.RouteVo, error)
	GetRouteByEquipmentMrid(c *gin.Context, mrids []*string) ([]*subregion.EquipmentRouteVO, error)
	GetSubregionTreeForRZ(c *gin.Context, temp int, mrid string) (subregion.BaseDataTreeNode, error)
	GetSubregionCase(c *gin.Context, mrid string) (common.XmlTypeDto, error)
	AddSubregionAreaChild(c *gin.Context, t *tbasesubregion.TBaseSubregion) (bool, error)
}

// FeederService 馈线服务接口
type FeederService interface {
	Add(context *gin.Context, i *tbasefeeder.TBaseFeeder) (bool, error)
	Update(context *gin.Context, t *tbasefeeder.TBaseFeeder) (bool, error)
	Delete(context *gin.Context, mrid string) (bool, error)
	BatchDelete(context *gin.Context, mrids string) (bool, error)
	List(context *gin.Context, f *feeder.FeederQueryDTO) ([]*tbasefeeder.TBaseFeeder, error)
	GetFeeder(context *gin.Context, mrid string) (*tbasefeeder.TBaseFeeder, error)
	GetAllFeeder(context *gin.Context, f *feeder.FeederQueryDTO) ([]*tbasefeeder.TBaseFeeder, error)
	PageNew(context *gin.Context, f *feeder.FeederQueryDTO) ([]*tbasefeeder.TBaseFeeder, int, error)
	BatchCreateOrUpdate(context *gin.Context, feeders []tbasefeeder.TBaseFeeder) (bool, error)
	ListByMridList(context *gin.Context, f *feeder.FeederQueryDTO) ([]*tbasefeeder.TBaseFeeder, error)
	TreeByFeederMrid(context *gin.Context, mrid string) ([]*subregion.BaseDataTreeNode, error)
	GetBaseFeederCase(c *gin.Context, mrid string) (common.XmlTypeDto, error)
}

type IotLedgerService interface {
	ListEdgeEquipmentsByFilter(c *gin.Context, dto iot_api.ListEdgeEquipmentFilterDTO) (*iot_api.IotEquipmentInfoVO, error)
	EdgeEquipmentsByMrid(c *gin.Context, mrid string) (iot_api.IotEquipmentVO, error)
	UpdateEquipmentInfo(c *gin.Context, dto equipment.UpdateEquipmentDTO) (bool, error)
	PutEquipmentIntoOperation(c *gin.Context, mrid string) (bool, error)
	GetEdgeEquipmentConfig(c *gin.Context, mrid string) (iot_api.IotEquipmentConfigVO, error)
	TerminalAccountExportExcel(c *gin.Context, dto iot_api.ListEdgeEquipmentFilterDTO) ([]*iot_api.IotEquipmentVO, error)
	BatchDeleteEdgeEquipments(c *gin.Context, list []string) (bool, error)
	GetHomeFeederStatic(c *gin.Context, feederMrid string, stationMrid string) (*iot_api.IotFeederStaticVO, error)
	UpdateEquipmentObjectModelLedger(c *gin.Context, dto iot_api.UpdateEquipmentObjectModelLedgerDTO) (bool, error)
	GetEdgeRunInfo(c *gin.Context, mrid string) (*iot_api.IotI6183nfo, error)
	ListTerminalEquipments(c *gin.Context, dto iot_api.ListEdgeEquipmentFilterDTO) (*iot_api.IotTerminalEquipments, error)
	ListPageEquipments(c *gin.Context, dto iot_api.ListEdgeEquipmentFilterDTO) (*iot_api.IotTerminalEquipments, error)
	GetEquipmentProperties(c *gin.Context, id string, controlType string, keyword string) ([]*iot_api.IotEquipmentPropertiesVO, error)
	GetSubregionTreeForZD(c *gin.Context, mrid string) (*subregion.BaseDataTreeNode, error)
	GetEdgeEquipmentDetail(c *gin.Context, mrid string) (*iot_api.IotEquipmentVO, error)
	ListFeederInstallPlansPage(c *gin.Context, dto iot_api.FeederInstallPlanDTO) (*iot_api.FeederInstallPlanPageVO, error)
	SyncPlansByFeederTable(c *gin.Context) (string, error)
	UpdateFeederLineInstallationPlan(c *gin.Context, request iot_api.UpdateFeederLineInstallationPlanRequest) (string, error)
	RenameSecondaryDeviceUnitInterval(c *gin.Context, r iot_api.RenameDTUUnitIntervalNameReqDto) (bool, error)
	SaveEquipmentReport(c *gin.Context, req iot_api.CreateEquipmentReportRequest) (bool, error)
}

type MicrogridConfigService interface {
	StrategyAdd(c *gin.Context, list []*api.EconomicStrategyVo) (bool, error)
	StrategyList(c *gin.Context, microgridMrid string) ([]*api.EconomicStrategyVo, error)
}

// GraphConfigService 图形配置服务接口
type GraphConfigService interface {
	UpdateGraphId(c *gin.Context, dto api.UpdateGraphIdDTO) (bool, error)
	GetBalanceConfig(c *gin.Context, dto api.ActiveBalanceDTO) (*api.ActiveBalanceVO, error)
}

// RadioAreaService 无线区域服务接口
type RadioAreaService interface {
	Add(context *gin.Context, area *radio_area.BaseRadioAreaDTO) (bool, error)
	Update(context *gin.Context, area *radio_area.BaseRadioAreaDTO) (bool, error)
	Delete(context *gin.Context, mrid string) (bool, error)
	BatchDelete(context *gin.Context, list []string) (bool, error)
	List(context *gin.Context, dto radio_area.RadioAreaQueryDTO) ([]*tbaseradioarea.TBaseRadioArea, error)
	ListCommonList(context *gin.Context, dto radio_area.RadioAreaQueryDTO) ([]*tbaseradioarea.TBaseRadioArea, error)
	Page(context *gin.Context, dto radio_area.RadioAreaPageDTO) ([]*tbaseradioarea.TBaseRadioArea, int, error)
	PageNew(context *gin.Context, dto radio_area.RadioAreaPageDTO) ([]*tbaseradioarea.TBaseRadioArea, int, error)
	BatchCreateOrUpdate(context *gin.Context, areas []tbaseradioarea.TBaseRadioArea) (bool, error)
	ListByMridList(context *gin.Context, dto radio_area.RadioAreaQueryDTO) ([]*tbaseradioarea.TBaseRadioArea, error)
	GetBaseRadioAreaCase(context *gin.Context, mrid string) (common.XmlTypeDto, error)
	RadioBindGraph(context *gin.Context, powerTransformId string, graphId string) (bool, error)
	GetRadioAreaById(context *gin.Context, mrid string) (*tbaseradioarea.TBaseRadioArea, error)
	GetRadioAreaBreakerNumber(c *gin.Context, mrid string) (radio_area.RadioAreaConfigVO, error)
	QueryPhotovoltaicRadio(c *gin.Context, mrid string) ([]*tbaseradioarea.TBaseRadioArea, error)
	ListByFeederHasTransfer(c *gin.Context, feederMrid string) ([]*radio_area.RadioAreaTransformerVO, error)
}

// CalculationService 计算服务接口
type CalculationService interface {
	GetByMrids(set []string) ([]*tcalculation.TCalculation, error)
	SaveOrUpdateBatch(list []*tcalculation.TCalculation) (bool, error)
	SelectDigitalPage(context *gin.Context, dto scada_api.CalculationPageDTO) ([]*scada_api.CalculationPageVO, int, error)
	GetOneById(context *gin.Context, mrid string) (*tcalculation.TCalculation, error)
	Check(context *gin.Context, dto scada_api.CheckExpressionDTO) (bool, error)
	Add(context *gin.Context, calculation tcalculation.TCalculation) (bool, error)
	Update(context *gin.Context, calculation tcalculation.TCalculation) (bool, error)
	Delete(context *gin.Context, mrid string) (bool, error)
	BatchDelete(context *gin.Context, mrids string) (bool, error)
	Page(context *gin.Context, dto scada_api.CalculationPageQueryDTO) ([]*scada_api.CalculationPageVO, int, error)
	SelectPointPage(context *gin.Context, dto scada_api.CalculationPageDTO) ([]*scada_api.CalculationPageVO, int, error)
	GetExprDesc(context *gin.Context, expr string) (string, error)
	FindByMrid(context *gin.Context, mrid string) (*scada_api.CalculationPageVO, error)
}

// CalculationYcAlarmService 遥测告警计算服务接口
type CalculationYcAlarmService interface {
	SaveOrUpdateBatch(list []*tcalculationycalarm.TCalculationYcAlarm) (bool, error)
	RemoveById(context *gin.Context, mrid string) (bool, error)
	RemoveBatchByIds(context *gin.Context, list []string) (bool, error)
	Add(c *gin.Context, alarm tcalculationycalarm.TCalculationYcAlarm) (bool, error)
	Update(c *gin.Context, alarm tcalculationycalarm.TCalculationYcAlarm) (bool, error)
	Delete(c *gin.Context, mrid string) (bool, error)
	BatchDelete(c *gin.Context, mrids string) (bool, error)
	GetById(c *gin.Context, mrid string) (*tcalculationycalarm.TCalculationYcAlarm, error)
}

// CalculationYxAlarmService 遥信告警计算服务接口
type CalculationYxAlarmService interface {
	SaveOrUpdateBatch(list []*tcalculationyxalarm.TCalculationYxAlarm) (bool, error)
	RemoveById(context *gin.Context, mrid string) (bool, error)
	RemoveBatchByIds(context *gin.Context, list []string) (bool, error)
	Add(c *gin.Context, alarm tcalculationyxalarm.TCalculationYxAlarm) (bool, error)
	Update(c *gin.Context, alarm tcalculationyxalarm.TCalculationYxAlarm) (bool, error)
	Delete(c *gin.Context, mrid string) (bool, error)
	BatchDelete(c *gin.Context, mrids string) (bool, error)
	GetById(c *gin.Context, mrid string) (*tcalculationyxalarm.TCalculationYxAlarm, error)
}

// ElectricityUserService 电力用户服务接口
type ElectricityUserService interface {
	Save(context *gin.Context, e *electricity_user.BaseElectricityUserDTO) (bool, error)
	Update(context *gin.Context, e *electricity_user.BaseElectricityUserDTO) (bool, error)
	Delete(context *gin.Context, mrid string) (bool, error)
	BatchDelete(context *gin.Context, list []string) (bool, error)
	List(context *gin.Context, dto electricity_user.BaseElectricityUserQueryDTO) ([]*tbaseelectricityuser.TBaseElectricityUser, error)
	Page(context *gin.Context, dto electricity_user.BaseElectricityUserPageDTO) ([]*tbaseelectricityuser.TBaseElectricityUser, int, error)
	GetBaseElectricityUserCase(context *gin.Context, mrid string) (common.XmlTypeDto, error)
	ListBaseElectricityUser(context *gin.Context, dto electricity_user.BaseElectricityUserQueryDTO) ([]*tbaseelectricityuser.TBaseElectricityUser, error)
	BatchCreateOrUpdate(context *gin.Context, users []tbaseelectricityuser.TBaseElectricityUser) (bool, error)
	GetUserDetailByRadioAreaMrid(context *gin.Context, mrid string, typeInt int) ([]*electricity_user.ElectricityUserGroupVO, error)
	GetUserAndEquipmentDetail(context *gin.Context, mrid string, typeInt int) ([]*electricity_user.NewEnergyInfoConfigVO, error)
	GetAllShellBreaker(context *gin.Context, mrid string, typeInt int) ([]*electricity_user.BreakerInfoVO, error)
	UserBindGraph(context *gin.Context, electricityUserId string, graphId string) (bool, error)
}

// EquipmentSmallTypeService 设备小类型服务接口
type EquipmentSmallTypeService interface {
	ListByEquipmentType(c *gin.Context, equipmentType string, keyword string) ([]*equipment.BaseEquipmentSmalltypeDTO, error)
	Add(c *gin.Context, e *equipment.BaseEquipmentSmalltypeDTO) (bool, error)
	Update(c *gin.Context, e *equipment.BaseEquipmentSmalltypeDTO) (bool, error)
	Delete(context *gin.Context, mrid string) (bool, error)
	BatchDelete(context *gin.Context, list []int64) (bool, error)
	List(context *gin.Context) ([]*tbaseequipmentsmalltype.TBaseEquipmentSmalltype, error)
	QueryModelByid(context *gin.Context, id string) (*equipment.BaseEquipmentSmalltypeDTO, error)
	ListByEquipmentClass(context *gin.Context, class string) ([]equipment.BaseEquipmentSmalltypeDTO, error)
	ListNew(context *gin.Context, equipmentType string, keyword string, class string) ([]*tbaseequipmentsmalltype.TBaseEquipmentSmalltype, error)
	Page(context *gin.Context, dto equipment.EquipmentSmallTypeQueryDTO) ([]equipment.BaseEquipmentSmalltypeDTO, int, error)
	IsUsedOfSmallType(context *gin.Context, mrid string) (bool, error)
}

// PowerAreaService 电源区域服务接口
type PowerAreaService interface {
	Add(context *gin.Context, t *tbasepowerarea.TBasePowerArea) (bool, error)
	Update(context *gin.Context, t *tbasepowerarea.TBasePowerArea) (bool, error)
	Delete(context *gin.Context, mrid string) (bool, error)
	BatchDelete(b *gin.Context, list []string) (bool, error)
	List(context *gin.Context, p *power_area.PowerAreaQueryDTO) ([]*tbasepowerarea.TBasePowerArea, error)
	ListByRegion(context *gin.Context, p *power_area.PowerAreaQueryDTO) ([]*tbasepowerarea.TBasePowerArea, error)
	Page(context *gin.Context, p *power_area.PowerAreaPageDTO) ([]*tbasepowerarea.TBasePowerArea, int, error)
	GetById(context *gin.Context, id string) (*tbasepowerarea.TBasePowerArea, error)
	ListGridByRegion(c *gin.Context, regionMrid string, subRegionMrid string, stationMrid string) ([]*tbasepowergrid.TBasePowerGrid, error)
	ListUnitByGrid(c *gin.Context, feederMrid string, powerAreaMrid string, powerGridMrid string, keyword string) ([]*tbasepowergridunit.TBasePowerGridUnit, error)
	GridList(c *gin.Context, feederMrid string, powerAreaMrid string, keyword string) ([]*tbasepowergrid.TBasePowerGrid, error)
}

// ScadaYcTypeService 遥测类型服务接口
type ScadaYcTypeService interface {
	Add(context *gin.Context, t *tscadayctype.TScadaYcType) (bool, error)
	AddTypeAndGlossary(context *gin.Context, dto *scada_api.ScadaYcTypeDTO) (bool, error)
	Update(context *gin.Context, t *tscadayctype.TScadaYcType) (bool, error)
	UpdateTypeAndGlossary(context *gin.Context, s *scada_api.ScadaYcTypeDTO) (bool, error)
	Delete(context *gin.Context, id string) (bool, error)
	BatchDelete(context *gin.Context, list []string) (bool, error)
	SearchGlossary(context *gin.Context, idInt int64) ([]*tscadaycglossary.TScadaYcGlossary, error)
	List(context *gin.Context, keyword string) ([]*tscadayctype.TScadaYcType, error)
	Page(context *gin.Context, dto scada_api.ScadaYcTypePageDTO) ([]*tscadayctype.TScadaYcType, int, error)
	SearchGlossaryList(context *gin.Context, ids []int64) ([]*tscadaycglossary.TScadaYcGlossary, error)
	ImportAndUpdate(context *gin.Context, list []*tscadayctype.TScadaYcType) (bool, error)
	ImportAndUpdateGlossary(context *gin.Context, list []*tscadaycglossary.TScadaYcGlossary) (bool, error)
}

// ScadaYxTypeService 遥信类型服务接口
type ScadaYxTypeService interface {
	Add(context *gin.Context, t *tscadayxtype.TScadaYxType) (bool, error)
	AddTypeAndGlossary(context *gin.Context, s *scada_api.ScadaYxTypeDto) (bool, error)
	Update(context *gin.Context, t *tscadayxtype.TScadaYxType) (bool, error)
	UpdateTypeAndGlossary(context *gin.Context, s *scada_api.ScadaYxTypeDto) (bool, error)
	Delete(context *gin.Context, id string) (bool, error)
	BatchDelete(context *gin.Context, list []string) (bool, error)
	SearchGlossary(context *gin.Context, idInt int64) ([]*tscadayxglossary.TScadaYxGlossary, error)
	List(context *gin.Context, keyword string) ([]*tscadayxtype.TScadaYxType, error)
	Page(context *gin.Context, dto scada_api.ScadaYcTypePageDTO) ([]*tscadayxtype.TScadaYxType, int, error)
	SearchGlossaryList(context *gin.Context, ids []int64) ([]*tscadayxglossary.TScadaYxGlossary, error)
	ImportAndUpdate(context *gin.Context, list []*tscadayxtype.TScadaYxType) (bool, error)
	ImportAndUpdateGlossary(context *gin.Context, list []*tscadayxglossary.TScadaYxGlossary) (bool, error)
}

// ScadaYkTypeService 遥控类型服务接口
type ScadaYkTypeService interface {
	Add(context *gin.Context, t *tscadayktype.TScadaYkType) (bool, error)
	AddTypeAndGlossary(context *gin.Context, s *scada_api.ScadaYkTypeDto) (bool, error)
	Update(context *gin.Context, t *tscadayktype.TScadaYkType) (bool, error)
	UpdateAndGlossary(context *gin.Context, s *scada_api.ScadaYkTypeDto) (bool, error)
	Delete(context *gin.Context, id string) (bool, error)
	BatchDelete(context *gin.Context, list []string) (bool, error)
	SearchGlossary(context *gin.Context, idInt int64) ([]*tscadaykglossary.TScadaYkGlossary, error)
	List(context *gin.Context, keyword string) ([]*tscadayktype.TScadaYkType, error)
	Page(context *gin.Context, dto scada_api.ScadaYcTypePageDTO) ([]*tscadayktype.TScadaYkType, int, error)
	SearchGlossaryList(context *gin.Context, ids []int64) ([]*tscadaykglossary.TScadaYkGlossary, error)
	ImportAndUpdate(context *gin.Context, list []*tscadayktype.TScadaYkType) (bool, error)
	ImportAndUpdateGlossary(context *gin.Context, list []*tscadaykglossary.TScadaYkGlossary) (bool, error)
}

// ScadaYcGlossaryService 遥测术语服务接口
type ScadaYcGlossaryService interface {
	CheckAndInsertGlossary(context *gin.Context, list []*tscadaycglossary.TScadaYcGlossary) (bool, error)
	ListByType(context *gin.Context, id int64) ([]*tscadaycglossary.TScadaYcGlossary, error)
	BatchUpdate(context *gin.Context, list []*tscadaycglossary.TScadaYcGlossary) (bool, error)
	DeleteByType(context *gin.Context, id int64) (bool, error)
	DeleteByTypeBatch(context *gin.Context, ids []int64) (bool, error)
	ListByTypeBatch(context *gin.Context, ids []int64) ([]*tscadaycglossary.TScadaYcGlossary, error)
	ImportAndUpdateGlossary(context *gin.Context, list []*tscadaycglossary.TScadaYcGlossary) (bool, error)
	Add(context *gin.Context, t *tscadaycglossary.TScadaYcGlossary) (bool, error)
	Update(context *gin.Context, t *tscadaycglossary.TScadaYcGlossary) (bool, error)
	Delete(context *gin.Context, idInt int64) (bool, error)
}

// ScadaYxGlossaryService 遥信术语服务接口
type ScadaYxGlossaryService interface {
	CheckAndInsertGlossary(context *gin.Context, list []*tscadayxglossary.TScadaYxGlossary) (bool, error)
	DeleteByType(context *gin.Context, i int32) (bool, error)
	DeleteByTypeBatch(context *gin.Context, ids []int64) (bool, error)
	ListByType(context *gin.Context, idInt int64) ([]*tscadayxglossary.TScadaYxGlossary, error)
	ListByTypeBatch(context *gin.Context, ids []int64) ([]*tscadayxglossary.TScadaYxGlossary, error)
	ImportAndUpdateGlossary(context *gin.Context, list []*tscadayxglossary.TScadaYxGlossary) (bool, error)
}

// ScadaYkGlossaryService 遥控术语服务接口
type ScadaYkGlossaryService interface {
	CheckAndInsertGlossary(context *gin.Context, list []*tscadaykglossary.TScadaYkGlossary) (bool, error)
	ListByType(context *gin.Context, id int32) ([]*tscadaykglossary.TScadaYkGlossary, error)
	DeleteByType(context *gin.Context, id int32) (bool, error)
	CheckAndUpdateGlossary(context *gin.Context, list []*tscadaykglossary.TScadaYkGlossary) (bool, error)
	DeleteByTypeBatch(context *gin.Context, ids []int64) (bool, error)
	ListByTypeBatch(context *gin.Context, ids []int64) ([]*tscadaykglossary.TScadaYkGlossary, error)
	ImportAndUpdateGlossary(context *gin.Context, list []*tscadaykglossary.TScadaYkGlossary) (bool, error)
}

// StationTypeService 厂站类型服务接口
type StationTypeService interface {
	Add(context *gin.Context, t *tbasestationtype.TBaseStationType) (bool, error)
	Update(context *gin.Context, t *tbasestationtype.TBaseStationType) (bool, error)
	Delete(context *gin.Context, id string) (bool, error)
	BatchDelete(context *gin.Context, list []string) (bool, error)
	List(context *gin.Context, keyword string) ([]*tbasestationtype.TBaseStationType, error)
	Page(context *gin.Context, page string, rows int64, keyword string) ([]*tbasestationtype.TBaseStationType, int, error)
	BatchCreateOrUpdate(context *gin.Context, types []tbasestationtype.TBaseStationType) (bool, error)
}

// FeederTypeService 馈线类型服务接口
type FeederTypeService interface {
	Add(context *gin.Context, f *feeder.BaseFeederTypeDTO) (bool, error)
	Update(context *gin.Context, f *feeder.BaseFeederTypeDTO) (bool, error)
	Delete(context *gin.Context, id string) (bool, error)
	IsUsedOfSmallType(context *gin.Context, mrid string) (bool, error)
	BatchDelete(context *gin.Context, list []string) (bool, error)
	List(context *gin.Context) ([]*tbasefeedertype.TBaseFeederType, error)
	QueryModelByid(context *gin.Context, id string) (*feeder.BaseFeederTypeDTO, error)
	Page(context *gin.Context, page string, rows int64, keyword string) ([]*feeder.BaseFeederTypeDTO, int, error)
}

// RadioAreaTypeService 无线区域类型服务接口
type RadioAreaTypeService interface {
	Add(context *gin.Context, r *radio_area.RadioAreaTypeDto) (bool, error)
	Update(context *gin.Context, r *radio_area.RadioAreaTypeDto) (bool, error)
	Delete(context *gin.Context, id string) (bool, error)
	IsUsedOfSmallType(context *gin.Context, mrid string) (bool, error)
	BatchDelete(context *gin.Context, list []string) (bool, error)
	List(context *gin.Context) ([]*tbaseradioareatype.TBaseRadioAreaType, error)
	QueryModelByid(context *gin.Context, id string) (*radio_area.RadioAreaTypeDto, error)
	Page(context *gin.Context, page string, rows int64, keyword string) ([]*radio_area.RadioAreaTypeDto, int, error)
}

// ElectricityUserTypeService 电力用户类型服务接口
type ElectricityUserTypeService interface {
	Add(context *gin.Context, dto *electricity_user.BaseElectricityUserTypeDTO) (bool, error)
	Update(context *gin.Context, dto *electricity_user.BaseElectricityUserTypeDTO) (bool, error)
	Delete(context *gin.Context, id string) (bool, error)
	IsUsedOfSmallType(context *gin.Context, mrid string) (bool, error)
	BatchDelete(context *gin.Context, list []string) (bool, error)
	List(context *gin.Context) ([]*tbaseelectricityusertype.TBaseElectricityUserType, error)
	QueryModelByid(context *gin.Context, id string) (*electricity_user.BaseElectricityUserTypeDTO, error)
	Page(context *gin.Context, page string, rows int64, keyword string) ([]*electricity_user.BaseElectricityUserTypeDTO, int, error)
}

// PowerAreaTypeService 电源区域类型服务接口
type PowerAreaTypeService interface {
	Add(context *gin.Context, r *power_area.BasePowerAreaTypeDTO) (bool, error)
	Update(context *gin.Context, r *power_area.BasePowerAreaTypeDTO) (bool, error)
	Delete(context *gin.Context, id string) (bool, error)
	IsUsedOfSmallType(context *gin.Context, mrid string) (bool, error)
	BatchDelete(context *gin.Context, list []string) (bool, error)
	List(context *gin.Context) ([]*tbasepowerareatype.TBasePowerAreaType, error)
	QueryModelByid(context *gin.Context, id string) (*power_area.BasePowerAreaTypeDTO, error)
	Page(context *gin.Context, page string, rows int64, keyword string) ([]*power_area.BasePowerAreaTypeDTO, int, error)
}

// EquipmentClassService 设备分类服务接口
type EquipmentClassService interface {
	List(context *gin.Context) ([]*tbaseequipmentclass.TBaseEquipmentClass, error)
}

/*-------------------------------公共配置相关----------------------------------*/

// AlarmLevelConfigService 告警等级配置服务接口
type AlarmLevelConfigService interface {
	List(context *gin.Context) ([]*tbasealarmlevel.TBaseAlarmLevel, error)
	Page(context *gin.Context, page int, rows int, name string) ([]*tbasealarmlevel.TBaseAlarmLevel, int, error)
	Update(context *gin.Context, config tbasealarmlevel.TBaseAlarmLevel) (bool, error)
	ResetColor(context *gin.Context, id string) (string, error)
}

// AlarmTypeConfigService 告警类型配置服务接口
type AlarmTypeConfigService interface {
	List(context *gin.Context, mridType string) ([]*tbasealarmtype.TBaseAlarmType, error)
}

// AlarmCategoryConfigService 告警类别配置服务接口
type AlarmCategoryConfigService interface {
	List(context *gin.Context) ([]*tbasealarmcategory.TBaseAlarmCategory, error)
	Save(context *gin.Context, dto common_config.AlarmCategoryDTO) (bool, error)
	Delete(context *gin.Context, id string, category string) (bool, error)
	ListAlarmCategoryById(context *gin.Context, id string) (*common_config.AlarmCategoryVO, error)
	ListAlarmCategoryByCategory(context *gin.Context, category string) ([]*common_config.CategoryVO, error)
	UpdateWebUseFlag(context *gin.Context, dto common_config.UpdateAlarmCategoryWebUserFlagDTO) (bool, error)
	UpdateCUseFlag(context *gin.Context, dto common_config.UpdateAlarmCategoryClientUserFlagDTO) (bool, error)
}

// SysSettingConfigService 系统设置配置服务接口
type SysSettingConfigService interface {
	Add(context *gin.Context, setting tsyssetting.TSysSetting) (bool, error)
	Update(context *gin.Context, setting tsyssetting.TSysSetting) (bool, error)
	Delete(context *gin.Context, dto common_config.SettingDeleteByIdDTO) (bool, error)
	BatchDelete(context *gin.Context, dto common_config.SettingDeleteByIdDTO) (bool, error)
	Page(context *gin.Context, dto common_config.SettingPageDTO) ([]*tsyssetting.TSysSetting, int, error)
	ListGroups(context *gin.Context) ([]*string, error)
}

// SysTableConfigService 系统表配置服务接口
type SysTableConfigService interface {
	Release(c *gin.Context) (bool, error)
	AssignRelease(c *gin.Context, dto acq.UpdateSysTableDTO) (bool, error)
	Page(c *gin.Context, dto api.PageQueryDTO) ([]*tacqsystable.TSysTable, int, error)
}
type VoltageLevelService interface {
	ListVoltageLevel(c *gin.Context, mrid string, base *int64, name string) ([]*tbasevoltagelevel.TBaseVoltageLevel, error)
}
type VoltageBaseService interface {
	List(context *gin.Context) ([]*tbasevoltagebase.TBaseVoltageBase, error)
}

type BuiltInService interface {
	List(c *gin.Context, name string) ([]*tbaseprofessiontype.TBaseProfessionType, error)
	ListPointInfoByDevices(c *gin.Context, data api.ObjectDataDTO) ([]*api.DeviceObject, error)
	BayList(c *gin.Context, stationMrid string, voltageLevelMrid string, name string) ([]*tbasebay.TBaseBay, error)
	SetTypeList(c *gin.Context) ([]*tscadasettype.TScadaSetType, error)
	ScadaPage(c *gin.Context, dto api.ScadaPageDTO) (interface{}, int, error)
}

// MapInfoService 地图信息配置服务接口
type MapInfoService interface {
	Add(context *gin.Context, info tmapinfo.TMapInfo) (bool, error)
	Update(context *gin.Context, info tmapinfo.TMapInfo) (bool, error)
	Delete(context *gin.Context, acode string) (bool, error)
	GeoJson(context *gin.Context, code string) (*tmapinfo.TMapInfo, error)
	List(context *gin.Context) ([]*tmapinfo.TMapInfo, error)
}

// MrIdTypeService Mrid类型服务接口
type MridTypeService interface {
	List(context *gin.Context) ([]*tbasemridtype.TBaseMridType, error)
}

// ScadaYxService 遥信服务接口
type ScadaYxService interface {
	Add(context *gin.Context, yx tscadayx.TScadaYx) (bool, error)
	Update(context *gin.Context, yx tscadayx.TScadaYx) (bool, error)
	BatchUpdateDeploy(context *gin.Context, yxdto scada_api.BatchUpdateYXDTO) (bool, error)
	Delete(context *gin.Context, mrids string) (bool, error)
	BatchDelete(context *gin.Context, mrids string) (bool, error)
	Page(context *gin.Context, dto scada_api.ScadaYxPageQueryDTO) ([]*scada_api.YxPageVO, int, error)
	FindByMrid(context *gin.Context, mrids string) (*scada_api.YxPageVO, error)
	QueryList(context *gin.Context, mrid string, typeNew int64) ([]*scada_api.YxPageVO, error)
	GetOneById(context *gin.Context, mrid string) (*tscadayx.TScadaYx, error)
	ListByIds(context *gin.Context, list []string) ([]*tscadayx.TScadaYx, error)
	ListLeftJoin(c *gin.Context, mrid string) ([]string, error)
	SaveOrUpdateBatch(c *gin.Context, yxs []*tscadayx.TScadaYx) (bool, error)
	RemoveBatchByIds(c *gin.Context, list []string) (bool, error)
	UpdatePointStation(c *gin.Context, mrid string, station string) (bool, error)
	BatchUpdate(c *gin.Context, attr scada_api.BatchUpdateYcAttr) (bool, error)
}

type ScadaYxAlarmService interface {
	Add(context *gin.Context, alarm tscadayxalarm.TScadaYxAlarm) (bool, error)
	Update(context *gin.Context, alarm tscadayxalarm.TScadaYxAlarm) (bool, error)
	Delete(context *gin.Context, mrids string) (bool, error)
	BatchDelete(context *gin.Context, mrids string) (bool, error)
	GetById(context *gin.Context, mrids string) (*tscadayxalarm.TScadaYxAlarm, error)
	BatchDeleteByList(c *gin.Context, list []string) (bool, error)
	SaveOrUpdateBatch(c *gin.Context, list []*tscadayxalarm.TScadaYxAlarm) (bool, error)
}

type ScadaYcAlarmService interface {
	Add(context *gin.Context, alarm tscadaycalarm.TScadaYcAlarm) (bool, error)
	Update(context *gin.Context, alarm tscadaycalarm.TScadaYcAlarm) (bool, error)
	Delete(context *gin.Context, mrid string) (bool, error)
	BatchDelete(context *gin.Context, mrids string) (bool, error)
	GetById(context *gin.Context, mrid string) (*tscadaycalarm.TScadaYcAlarm, error)
	BatchDeleteByList(c *gin.Context, list []string) (bool, error)
}

// ScadaYcService 遥测服务接口
type ScadaYcService interface {
	Add(context *gin.Context, yc tscadayc.TScadaYc) (bool, error)
	Update(context *gin.Context, yc tscadayc.TScadaYc) (bool, error)
	BatchUpdateDeploy(context *gin.Context, ycdto scada_api.BatchUpdateYCDTO) (bool, error)
	Delete(context *gin.Context, mrid string) (bool, error)
	BatchDelete(context *gin.Context, mrids string) (bool, error)
	Page(context *gin.Context, dto scada_api.ScadaYxPageQueryDTO) ([]*scada_api.YcPageVO, int, error)
	FindByMrid(context *gin.Context, mrid string) (*scada_api.YcPageVO, error)
	FindByMridLists(context *gin.Context, mrids string) ([]*tscadayc.TScadaYc, error)
	GetOneById(context *gin.Context, mrid string) (*tscadayc.TScadaYc, error)
	ListByIds(context *gin.Context, list []string) ([]*tscadayc.TScadaYc, error)
	ListLeftJoin(c *gin.Context, mrid string) ([]string, error)
	SaveOrUpdateBatch(c *gin.Context, ycs []*tscadayc.TScadaYc) (bool, error)
	RemoveBatchByIds(c *gin.Context, list []string) (bool, error)
	UpdatePointStation(c *gin.Context, mrid string, station string) (bool, error)
	BatchUpdate(c *gin.Context, attr scada_api.BatchUpdateYcAttr) (bool, error)
}

type ScadaYkService interface {
	Add(context *gin.Context, yk tscadayk.TScadaYk) (bool, error)
	Update(context *gin.Context, yk tscadayk.TScadaYk) (bool, error)
	BatchUpdateDeploy(context *gin.Context, dto scada_api.BatchUpdateYkDTO) (bool, error)
	Delete(context *gin.Context, mrid string) (bool, error)
	BatchDelete(context *gin.Context, mrids string) (bool, error)
	Page(context *gin.Context, dto scada_api.ScadaYkPageQueryDTO) ([]*scada_api.YkPageVO, int, error)
	FindByMrid(context *gin.Context, mrid string) (*scada_api.YkPageVO, error)
	GetOffOnAllowDesc(context *gin.Context, offAllow string, onAllow string) (scada_api.YkOffOnAllowVo, error)
	ListLeftJoin(c *gin.Context, mrid string) ([]string, error)
	SaveOrUpdateBatch(c *gin.Context, yks []*tscadayk.TScadaYk) (bool, error)
	RemoveBatchByIds(c *gin.Context, list []string) (bool, error)
	UpdatePointStation(c *gin.Context, mrid string, station string) (bool, error)
}

type ScadaSetService interface {
	Add(context *gin.Context, set tscadaset.TScadaSet) (bool, error)
	Update(context *gin.Context, set tscadaset.TScadaSet) (bool, error)
	BatchUpdateDeploy(context *gin.Context, setdto scada_api.BatchUpdateSetDTO) (bool, error)
	Delete(context *gin.Context, mrid string) (bool, error)
	BatchDelete(context *gin.Context, mrids string) (bool, error)
	Page(context *gin.Context, dto scada_api.ScadaYkPageQueryDTO) ([]*scada_api.SetPageVo, int, error)
	FindByMrid(context *gin.Context, mrid string) (*scada_api.SetPageVo, error)
	ListLeftJoin(c *gin.Context, mrid string) ([]string, error)
	SaveOrUpdateBatch(c *gin.Context, sets []*tscadaset.TScadaSet) (bool, error)
	RemoveBatchByIds(c *gin.Context, list []string) (bool, error)
	UpdatePointStation(c *gin.Context, mrid string, station string) (bool, error)
}

type ScadaDdService interface {
	Add(context *gin.Context, dd tscadadd.TScadaDd) (bool, error)
	Update(context *gin.Context, dd tscadadd.TScadaDd) (bool, error)
	Delete(context *gin.Context, mrid string) (bool, error)
	BatchDelete(context *gin.Context, mrids string) (bool, error)
	Page(context *gin.Context, dto scada_api.ScadaYkPageQueryDTO) ([]*scada_api.DdPageVo, int, error)
	FindByMrid(context *gin.Context, mrid string) (*scada_api.DdPageVo, error)
	ListByIds(context *gin.Context, list []string) ([]*tscadadd.TScadaDd, error)
	ListLeftJoin(c *gin.Context, mrid string) ([]string, error)
	SaveOrUpdateBatch(c *gin.Context, dds []*tscadadd.TScadaDd) (bool, error)
	RemoveBatchByIds(c *gin.Context, list []string) (bool, error)
	UpdatePointStation(c *gin.Context, mrid string, station string) (bool, error)
}

type BaseScadaService interface {
	SetSaveOrUpdateTmpRedis(context *gin.Context, mrids []string, operation, key, tableName string)
	SetDelTmpRedis(context *gin.Context, mrids []string, key, tableName string)
	SetStringSaveOrUpdateTmpRedis(context *gin.Context, mrid, operation, key, tableName string)
	SetStringDelTmpRedis(context *gin.Context, mrid, key, tableName string)
	SetAlarmTmpRedis(context *gin.Context, mrids []string, operation, key, tableName string)
}

// RoleSubregionService 角色子区域服务接口
type RoleSubregionService interface {
	Add(context *gin.Context, dto common_config.RoleSubregionDTO) (bool, error)
	List(context *gin.Context, id string) ([]*trolesubregion.TRoleSubregion, error)
	SubregionByRoleIds(context *gin.Context, dto common_config.RolesDTO) (common_config.RoleSubregionVO, error)
	GetRoleList(context *gin.Context, dto common_config.RolesDTO) ([]*int64, error)
	AddRoleMap(context *gin.Context, dto common_config.RoleMapDTO) (bool, error)
	GetRoleMapList(context *gin.Context, dto common_config.RolesDTO) ([]*trolemap.TRoleMap, error)
}

// HistoryAlarmService 历史告警服务接口
type HistoryAlarmService interface {
	// Page 根据时间范围和厂站ID分页查询历史告警
	Page(c *gin.Context, stationMrid string, beginTimestamp, endTimestamp, page, rows int64) ([]*t_history_alarm.THistoryAlarm, int64, error)
	// PageByMrids 根据条件分页查询历史告警
	PageByMrids(c *gin.Context, realAlarm *api.StatisticsDetailRealAlarmReqPage) ([]*t_history_alarm.THistoryAlarm, int64, error)
	// GetRealTimeAlarmTotal 获取实时告警统计（批量查询）
	GetRealTimeAlarmTotal(c *gin.Context, mridList []string, startOfDayTimestamp, endOfDayTimestamp, startOfWeekTimestamp, endOfWeekTimestamp, startOfMonthTimestamp, endOfMonthTimestamp, startOfYearTimestamp, endOfYearTimestamp int64) (*api.RealAlarmTotal, error)
	// GetRealTimeAlarm 查询用户实时告警数据（分页）
	GetRealTimeAlarm(c *gin.Context, mridList []string, page, rows int64) ([]*t_history_alarm.THistoryAlarm, int64, error)
	// QueryHistoryAlarmByDeviceMrid 根据设备MRID列表分页查询历史告警
	QueryHistoryAlarmByDeviceMrid(c *gin.Context, deviceMridList []string, page, rows int64) ([]*t_history_alarm.THistoryAlarm, int64, error)
	// QueryHistoryAlarmListByFeederId 根据馈线ID查询历史告警列表
	QueryHistoryAlarmListByFeederId(c *gin.Context, feederId, beginTime, endTime string) ([]*t_history_alarm.THistoryAlarm, error)
	// QueryHistoryAlarm 通过条件查询历史告警数据
	QueryHistoryAlarm(c *gin.Context, page, size int64, startTime, endTime, subregionMrid, feederMrid, stationMrid string) ([]*t_history_alarm.THistoryAlarm, error)
	// CountByEquipmentMridsAndState 根据设备MRID列表和状态统计告警数量
	CountByEquipmentMridsAndState(c *gin.Context, equipmentMrids []string, state int) (int64, error)
	// PageByEquipmentMridsAndState 根据设备MRID列表和状态分页查询告警
	PageByEquipmentMridsAndState(c *gin.Context, equipmentMrids []string, state int, page, rows int64) ([]*t_history_alarm.THistoryAlarm, int64, error)
	// GetHistoryAlarmByCondition 根据条件查询告警历史记录,告警分析页面专用
	GetHistoryAlarmByCondition(c *gin.Context, historyAlarmCondition *api.HistoryAlarmCondition) ([]*t_history_alarm.THistoryAlarm, int64, error)
	// GetHistoryAlarmByIds 根据id列表查询历史告警记录
	GetHistoryAlarmByIds(c *gin.Context, ids []string, page, size int) ([]*t_history_alarm.THistoryAlarm, int64, error)
	// GetHistoryAlarmByMrids 根据条件查询告警历史记录,统计告警明细页面专用
	GetHistoryAlarmByMrids(c *gin.Context, statisticsDetailRealAlarmVO *api.StatisticsDetailRealAlarmVO, page, size int) ([]*t_history_alarm.THistoryAlarm, int64, error)
	// GetStatistisc 根据统计点的mrid查询统计告警明细记录,C端要获取统计明细专用
	GetStatistisc(c *gin.Context, detailDto *api.StatisticsDetailDto) ([]*api.HistoryAlarmVO, int64, error)
	// QueryHistoryAlarmPage 分页查询历史告警-配网
	QueryHistoryAlarmPage(c *gin.Context, alarmRequest *api.AlarmRequest) ([]*api.HistoryAlarmVO, int64, error)
	// GetByConditionForSOE SOE 统一历史专用：忽略入参分页，固定 page=1 取前 limit 条
	// （limit 上限为 service.SOEMergeLimitAlarm）。用于 unifiedHistoryService 按需预取。
	GetByConditionForSOE(c *gin.Context, src *api.AlarmRequest, limit int64) ([]*api.HistoryAlarmVO, int64, error)
	// GetAlarmByPowerId 根据电源ID获取告警信息
	GetAlarmByPowerId(c *gin.Context, pageIndex, pageSize int, id string) ([]*api.HistoryAlarmVO, int64, error)
	// ConfirmAlarm 告警确认
	ConfirmAlarm(c *gin.Context, alarmConfirmVO *api.AlarmConfirmVO) (bool, error)
	// GetRealTimeAlarmByMridList 用户侧设备实时告警列表
	GetRealTimeAlarmByMridList(c *gin.Context, mridList []string) ([]*t_history_alarm.THistoryAlarm, error)
	// GetHistoryAlarm 根据条件查询历史告警
	GetHistoryAlarm(c *gin.Context, getHistoryAlarmInfo *api.GetHistoryAlarmInfo) *alarm_rpc.RcvHistoryAlarmInfo
	// GetHistoryAlarmFromRepo 从Repository查询历史告警（内部使用）
	GetHistoryAlarmFromRepo(c *gin.Context, getHistoryAlarmInfo *api.GetHistoryAlarmInfo) ([]*t_history_alarm.THistoryAlarm, int64, error)
	// SendUpdateHistoryAlarmMqReqInfo 发送更新历史告警确认信息到MQ
	SendUpdateHistoryAlarmMqReqInfo(alarmMessageOperatorInfo *alarm_mq.AlarmMessageOperatorInfo)
	// SendSaveHistoryAlarm 发送历史告警消息（保存历史告警）
	SendSaveHistoryAlarm(alarmData *alarm_mq.AlarmData)
	// DeleteByTimeRange 根据时间范围删除历史告警记录（定时任务使用）
	DeleteByTimeRange(ctx context.Context, beginTime, endTime int64) (int64, error)
	// CountByTimeRange 根据时间范围统计历史告警记录数量（定时任务使用）
	CountByTimeRange(ctx context.Context, beginTime, endTime int64) (int64, error)
	// SaveOrUpdateBatch 批量保存或更新历史告警记录
	SaveOrUpdateBatch(ctx context.Context, alarmList []*t_history_alarm.THistoryAlarm) (bool, error)
}

// RingAlarmService 合环告警服务接口
type RingAlarmService interface {
	// Page 根据条件分页查询合环告警
	Page(c *gin.Context, subregionMrid, stationMrid, feederMrid, keyword, startTime, endTime string, page int64, rows int64) ([]*t_ring_alarm.TRingAlarm, int64, error)
	// HandleMQTTMessage 处理合环告警MQTT消息
	HandleMQTTMessage(payload string) error
}

// IntelligentAlarmRuleService 智能告警规则服务接口
type IntelligentAlarmRuleService interface {
	// Enabled 启用/禁用规则
	Enabled(c *gin.Context, dto *api.EnableRuleDTO) error
	// SaveOrUpdateRule 保存或更新规则（保证一个设备类型只有一个关联点告警类型的规则）
	SaveOrUpdateRule(c *gin.Context, rule *t_intelligent_alarm_rule.TIntelligentAlarmRule) error
	// PageRule 分页查询规则
	PageRule(c *gin.Context, page, rows int64) ([]*t_intelligent_alarm_rule.TIntelligentAlarmRule, int64, error)
	// Delete 删除规则
	Delete(c *gin.Context, id string) error
	// BatchDelete 批量删除规则
	BatchDelete(c *gin.Context, ids []string) error
}

// StatisticAlarmService 告警统计服务接口

type StatisticAlarmService interface {
	//告警统计
	RecordStatistic(c *gin.Context, equipmenttypeId string, subRegionMrid string) (map[string]int64, error)
	// 根据条件查询分页
	PageRecord(c *gin.Context, page int64, rows int64, equipmenttypeId string, subRegionMrid string) ([]*api.AlarmStatisticDto, int64, int64, error)
	// 告警统计-配网
	AlarmStatistic(c *gin.Context) (*alarm_statistic.AlarmStatisticVO, error)
	// 根据条件统计告警-配网
	AlarmStatisticQuery(c *gin.Context, request *api.AlarmRequest) (*alarm_statistic.AlarmStatisticVO, error)
	// 查询台区异常数据
	GetZoneAreaErrors(c *gin.Context, zoneAreaId string) ([]*alarm_statistic.ZoneAreaErrorVO, error)
	//查询指定时间内台区异常数据
	GetZoneErrorStaticsByTime(c *gin.Context, dto *api.ZoneErrorDTO) ([]*alarm_statistic.ZoneAreaErrorVO, error)
	//查询台区异常数据
	GetZoneAreaErrorsByTime(c *gin.Context, zoneAreaIds []string, startTime, endTime, errorType string) ([]*t_radio_area_error.TRadioAreaError, error)
	//查询用户实时告警数据
	GetRealTimeAlarm(c *gin.Context, realTimeDTO *api.RealTimeDTO) (*api.PaginateVO, error)
	//查询用户实时告警统计数据
	GetRealTimeAlarmTotal(c *gin.Context, mridList []string) (*api.RealAlarmTotal, error)
}

// AlarmStatisticVOService 告警统计服务接口
type AlarmStatisticVOService interface {
	// 查询告警统计数据
	AlarmStatistic(c *gin.Context) (*alarm_statistic.AlarmStatisticVO, error)

	// 根据条件查询告警统计数据
	AlarmStatisticQuery(c *gin.Context, subregionMrid string, stationMrid string, feederMrid string, radioAreaMrid string, startTime int64, endTime int64) (*alarm_statistic.AlarmStatisticVO, error)
}

// FrequentAlarmService 频繁告警服务接口
type FrequentAlarmService interface {
	// 分页查询频繁告警
	PageFrequentAlarm(c *gin.Context, query *api.FrequentAlarmQuery) (*frequent_alarm.PageResult, error)

	// 根据ID列表恢复告警
	RestoreAlarm(c *gin.Context, ids []string) (bool, error)

	// GetById 根据ID获取频繁告警
	GetById(c *gin.Context, id int64) (*t_frequent_alarm.TFrequentAlarm, error)

	// SaveOrUpdate 保存或更新频繁告警
	SaveOrUpdate(c *gin.Context, alarm *t_frequent_alarm.TFrequentAlarm) (bool, error)

	// UpdateById 根据ID更新频繁告警
	UpdateById(c *gin.Context, alarm *t_frequent_alarm.TFrequentAlarm) (bool, error)
}

// EquipmentInfoApi 设备信息API接口
type EquipmentInfoApi interface {
	// 获取馈线信息
	GetFeederInfos(query *equipment_info.FeederQuery) (map[string]string, error)

	// 获取厂站信息
	GetStationInfos(query *equipment_info.StationQuery) (map[string]string, error)
}

// RadioAreaErrorService 台区错误信息服务接口
type RadioAreaErrorService interface {
	// GetZoneAreaErrors 获取台区错误信息
	GetZoneAreaErrors(c *gin.Context, zoneAreaId string) ([]*alarm_statistic.ZoneAreaErrorVO, error)

	// GetZoneErrorStaticsByTime 根据时间范围获取台区错误统计
	GetZoneErrorStaticsByTime(c *gin.Context, dto *api.ZoneErrorDTO) ([]*alarm_statistic.ZoneAreaErrorVO, error)

	// GetZoneAreaErrorsByTime 根据时间范围和类型获取台区错误信息
	GetZoneAreaErrorsByTime(c *gin.Context, zoneAreaIds []string, startTime, endTime, errorType string) ([]*t_radio_area_error.TRadioAreaError, error)

	// List 获取所有台区错误信息列表（对应MyBatis-Plus的list方法）
	List(c *gin.Context) ([]*t_radio_area_error.TRadioAreaError, error)

	// SaveOrUpdateBatch 批量保存或更新台区错误信息（定时任务/MQ消费者使用）
	SaveOrUpdateBatch(c context.Context, errors []*t_radio_area_error.TRadioAreaError) (bool, error)
}

// MessageHistoryService 消息历史服务接口
type MessageHistoryService interface {
	// GetById 根据ID获取消息历史
	GetById(c *gin.Context, id string) (*t_message_history.TMessageHistory, error)
	// SaveOrUpdate 保存或更新消息历史
	SaveOrUpdate(c *gin.Context, messageHistory *t_message_history.TMessageHistory) (bool, error)
}

// HistoryOperateService 历史操作服务接口
type HistoryOperateService interface {
	// GetByCondition 根据条件查询历史操作记录（Controller 使用）
	GetByCondition(ctx *gin.Context, req *history.OperationReqDTO) ([]*t_history_operate.THistoryOperate, error)
	// DeleteByTimeRange 根据时间范围删除历史操作记录（定时任务使用）
	DeleteByTimeRange(ctx context.Context, beginTime, endTime int64) (int64, error)
	// CountByTimeRange 根据时间范围统计历史操作记录数量（定时任务使用）
	CountByTimeRange(ctx context.Context, beginTime, endTime int64) (int64, error)
	// GetById 根据ID获取遥控历史记录
	GetById(c *gin.Context, id int64) (*t_history_operate.THistoryOperate, error)
	// SaveOrUpdate 保存或更新遥控历史记录
	SaveOrUpdate(c *gin.Context, historyOperate *t_history_operate.THistoryOperate) (bool, error)
	// SaveBatch 批量保存遥控历史记录
	SaveBatch(c *gin.Context, historyOperates []*t_history_operate.THistoryOperate) (bool, error)
	GetHisOperateData(c *gin.Context, dto history.OperationHistoryDTO) (*history.IPageTHistoryOperateVO, error)
	// PageByCondition 按条件分页查询历史操作记录（SOE 统一历史用；返回 ORM 实体 + 总数）
	PageByCondition(c *gin.Context, dto history.OperationHistoryDTO) ([]*t_history_operate.THistoryOperate, int64, error)
	// GetByConditionForSOE SOE 统一历史专用：忽略入参分页，固定 page=1 取前 limit 条
	// （limit 上限为 service.SOEMergeLimitOperate）。用于 unifiedHistoryService 按需预取。
	GetByConditionForSOE(c *gin.Context, src history.OperationHistoryDTO, limit int64) ([]*t_history_operate.THistoryOperate, int64, error)
}

// UnifiedHistoryService 统一历史记录服务（SOE 聚合查询）。
//
// 数据来源：
//   - 告警  t_history_alarm          → DB
//   - 操作  t_history_operate        → DB
//   - 故障  t_fault_recovery_record  → HTTP 调 das-fault-server
//
// 行为：3 源并发按需预取（每源 need=pageIndex*pageSize 条）→ 转 UnifiedHistoryRecordDTO
// → 按 Time 倒序 → 按候选集长度切片返回当前页；total 取三源 Count 之和。
type UnifiedHistoryService interface {
	// QuerySOERecord 查询统一历史记录（SOE）。
	//
	// 流程：
	//  1. 归一化 pageIndex/pageSize，计算每源预取量 need（并受单源上限约束）
	//  2. 告警：historyAlarmService.GetByConditionForSOE(limit)
	//  3. 操作：historyOperateService.GetByConditionForSOE(limit)
	//  4. 故障：faultClient 循环物理分页，取到 limit 条为止
	//  5. 3 源并发执行，单源失败降级为空集
	//  6. 转 DTO → 按 Time 倒序 → 取第 pageIndex 页返回
	QuerySOERecord(ctx *gin.Context, req *history.UnifiedHistoryReqDTO) (*history.IPageUnifiedHistoryRecordVO, error)
}

// BasicAlarmService 基础告警服务接口
type BasicAlarmService interface {
	// GetById 根据ID获取基础告警
	GetById(c *gin.Context, id string) (*t_basic_alarm.TBasicAlarm, error)
	// GetOne 获取单个基础告警
	GetOne(c *gin.Context, condition map[string]interface{}) (*t_basic_alarm.TBasicAlarm, error)
	// Save 保存基础告警
	Save(c *gin.Context, basicAlarm *t_basic_alarm.TBasicAlarm) (bool, error)
	// Update 更新基础告警
	Update(c *gin.Context, basicAlarm *t_basic_alarm.TBasicAlarm) (bool, error)
	// SaveOrUpdate 保存或更新基础告警
	SaveOrUpdate(c *gin.Context, basicAlarm *t_basic_alarm.TBasicAlarm) (bool, error)
	// Page 分页查询基础告警
	Page(c *gin.Context, pageNum, pageSize int, stationMrid, subregionMrid, radioAreaMrid, feederMrid *string, operationType, alarmState *int, keyword *string) ([]*t_basic_alarm.TBasicAlarm, int64, error)
	// CountType 统计不同类型的基础告警
	CountType(c *gin.Context, stationMrid, subregionMrid, radioAreaMrid, feederMrid *string, operationType, alarmState *int, keyword *string) (*api.TBasicAlarmDTO, error)
	// BasicAlarmInfo 获取基础告警信息
	BasicAlarmInfo(c *gin.Context, pageNum, pageSize int, stationMrid, subregionMrid, radioAreaMrid, feederMrid *string, operationType, alarmState *int, keyword *string) (*api.TBasicAlarmDTO, error)
}

// AlarmService 告警服务RPC接口
// 对应Java: AlarmServiceImpl
type AlarmService interface {
	// SetAlarmInhibition 设置告警抑制
	SetAlarmInhibition(c *gin.Context, jsonStr string) (string, error)
	// SetAlarmInhibitionCancel 取消告警抑制
	SetAlarmInhibitionCancel(c *gin.Context, jsonStr string) (string, error)
	// SetAlarmAck 设置告警确认
	SetAlarmAck(c *gin.Context, jsonStr string) (string, error)
	// SetAllAlarmAck 设置全部告警确认
	SetAllAlarmAck(c *gin.Context, jsonStr string) (string, error)
	// SetAlarmDelete 设置告警删除
	SetAlarmDelete(c *gin.Context, jsonStr string) (string, error)
	// SetAllAlarmDelete 设置全部告警删除
	SetAllAlarmDelete(c *gin.Context, jsonStr string) (string, error)
	// GetInhibitionStatus 获取抑制状态
	GetInhibitionStatus(c *gin.Context, jsonStr string) (string, error)
	// GetRealAlarm 获取实时告警
	GetRealAlarm(c *gin.Context, jsonStr string) (string, error)
	// GetHisAlarm 获取历史告警
	GetHisAlarm(c *gin.Context, jsonStr string) (string, error)
	// GetHisAlarmByCondition 根据条件获取历史告警
	GetHisAlarmByCondition(c *gin.Context, jsonStr string) (string, error)
	// GetHisAlarmByMrids 根据mrid列表获取历史告警
	GetHisAlarmByMrids(c *gin.Context, jsonStr string) (string, error)
	// GetHisAlarmByIds 根据id列表获取历史告警
	GetHisAlarmByIds(c *gin.Context, jsonStr string) (string, error)
	// GetStatistics 获取统计数据
	GetStatistics(c *gin.Context, jsonStr string) (string, error)
	// GetPageBasicAlarm 分页查询基础告警
	GetPageBasicAlarm(c *gin.Context, jsonStr string) (string, error)
}

// CacheService 缓存服务接口
type CacheService interface {
	// QueryDataByKey 根据key前缀从缓存中查询数据
	// 参数 key: 缓存key前缀
	// 返回: 匹配的缓存数据列表
	QueryDataByKey(key string) []map[string]interface{}
	// Start 启动基础名称缓存的周期同步任务（幂等）。
	Start()
	// Stop 停止周期同步任务（幂等）。
	Stop()
	// ReloadTables 从Redis重新加载指定表，并原子替换对应缓存快照。
	ReloadTables(ctx context.Context, tableKeys []string) error
}

// ManagerRealAlarmInfoService 实时告警管理服务接口
type ManagerRealAlarmInfoService interface {
	// InsertRealAlarm 插入实时告警
	InsertRealAlarm(c *gin.Context, alarmData *alarm_mq.AlarmData) bool
	// GetAllRealAlarm 获取所有实时告警值
	GetAllRealAlarm(c *gin.Context) []string
	// ConfirmRealAlarm 确认实时告警（删除）
	ConfirmRealAlarm(c *gin.Context, alarmDataList []*alarm_mq.AlarmData) []*alarm_mq.OperatorData
	// SelectRealAlarm 查询实时告警
	SelectRealAlarm(c *gin.Context, getRealAlarmInfo *alarm_rpc.GetRealAlarmInfo) *alarm_rpc.RcvRealAlarmInfo
	// RpcComfirmRealAlarm RPC确认实时告警
	RpcComfirmRealAlarm(c *gin.Context, alarmRpcOperaotorInfo *alarm_rpc.AlarmRpcOperaotorInfo, alarmMessageOperatorInfo *alarm_mq.AlarmMessageOperatorInfo) *alarm_rpc.RcvAlarmRpcOperatorInfo
	// ConfirmAllAlarm 确认所有告警
	ConfirmAllAlarm(c *gin.Context, alarmRpcOperaotorInfo *alarm_rpc.AlarmRpcOperaotorInfo, alarmMessageOperatorInfo *alarm_mq.AlarmMessageOperatorInfo) *alarm_rpc.RcvAlarmRpcOperatorInfo
	// ProcessDeleteAlarm 处理删除告警
	ProcessDeleteAlarm(c *gin.Context, alarmRpcOperaotorInfo *alarm_rpc.AlarmRpcOperaotorInfo)
}

// ManagerInhibitionInfoService 告警抑制管理服务接口
type ManagerInhibitionInfoService interface {
	// InsertInhibitionMessage 插入告警抑制消息
	InsertInhibitionMessage(c *gin.Context, setAlarmInhibitionInfo *alarm_rpc.SetAlarmInhibitionInfo) *alarm_rpc.RcvAlarmInhibitionInfo
	// RemoveInhibition 删除告警抑制
	RemoveInhibition(c *gin.Context, setAlarmInhibitionInfo *alarm_rpc.SetAlarmInhibitionInfo) *alarm_rpc.RcvAlarmInhibitionInfo
	// SelectAllInhibitionInfoStatus 查询所有告警抑制状态
	SelectAllInhibitionInfoStatus(c *gin.Context) *alarm_rpc.GetPointInhibitionStatus
	// GetAllInhibitionInfo 获取所有告警抑制信息
	GetAllInhibitionInfo(c *gin.Context) map[string]*alarm_rpc.MemInhibitionDataInfo
	// DeleteOneKey 删除单个key
	DeleteOneKey(c *gin.Context, mrid string, mridType int) bool
	// HaveInhibition 检查是否有抑制
	HaveInhibition(c *gin.Context, mrid string, mridType int) bool
	// SelectInhibition 查询告警抑制
	SelectInhibition(c *gin.Context, getPointInhibitionRequest *alarm_rpc.GetPointInhibitionRequest) *alarm_rpc.GetPointInhibitionStatus
}

// BlackStartService 黑启动服务接口
type BlackStartService interface {
	HandleMQTTMessage(payload string) error
	OfflineProcess(c context.Context, switchList string)
	OnlineProcess(c context.Context, powerAreaMrid string)
	QueryBigPowerAndPv(c context.Context, mrid string) (*black_strat.BigPowerAndPv, error)
	QueryInitial(c context.Context, mrid string) (*black_strat.InitialDataVO, error)
	QueryHistory(c context.Context, dto black_strat.BlackHistoryDTO) (*tblackstarthistory.TBlackStartHistory, error)
	QueryHistoryPage(c context.Context, dto black_strat.BlackHistoryDTO) ([]*tblackstarthistory.TBlackStartHistory, int64, error)
	QueryProcessNow(c *gin.Context, mrid string) (*tblackstartprocess.TBlackStartProcess, error)
	QueryProcessPage(c *gin.Context, dto black_strat.BlackHistoryDTO) ([]*black_strat.HistoryProcessVO, int64, error)
	DownProcess(c *gin.Context, mrid string) (bool, error)
	QueryByProcess(c *gin.Context, dto black_strat.BlackHistoryDTO) (*tblackstarthistory.TBlackStartHistory, error)
	PublishUploadMsg(c context.Context, controller *tbaseequipment.TBaseEquipment, status string)
	StartBlackStart(c context.Context, microgridMrid string) error
	StartGridConnection(c context.Context, microgridMrid string) error
}

// AutoBalanceService 储能自平衡服务接口
type AutoBalanceService interface {
	// Start 启动指定微网的自平衡服务
	Start(ctx context.Context, microgridMrid string) error
	// Stop 停止指定微网的自平衡服务
	// 注意：Stop 只停止调控，不会取消光伏限功率；需要恢复光伏满发时须显式调用 CancelPVLimPower
	Stop(microgridMrid string)
	// CancelPVLimPower 取消指定微网的光伏限功率（恢复光伏满发）
	CancelPVLimPower(microgridMrid string)
	// GetState 获取指定微网的自平衡状态
	GetState(microgridMrid string) string
	// TriggerCycle 手动触发一次调控周期(用于测试)
	TriggerCycle(microgridMrid string)
	// GetOverview 获取指定微网的自平衡实时总览数据
	GetOverview(microgridMrid string) (*auto_balance.OverviewVO, error)
	// QueryHistory 分页查询自平衡调控记录
	QueryHistory(ctx *gin.Context, dto *auto_balance.AutoBalanceHistoryQueryDTO) (*auto_balance.AutoBalanceHistoryPageVO, error)
	// StartGridSOCMaintenance 启动指定微网的并网SOC维护服务
	StartGridSOCMaintenance(ctx context.Context, microgridMrid string) error
	// StartWithProcess 启动自平衡并登记所属整体流程ID
	// 内部 L3 状态持久化:sessionMrid 不再每次新生成,而是从 t_auto_balance_history
	//   按 processMrid 维度 GROUP BY session_mrid 取段维度最新一段(MAX(cycle_time) DESC),
	//   命中复用(续接)/未命中新生成。
	// 如需显式控制 sessionMrid(如重试场景主动开新段),调 StartWithProcessAndSession。
	StartWithProcess(ctx context.Context, microgridMrid, processMrid string) error
	// StartGridSOCMaintenanceWithProcess 启动并网SOC维护并登记所属整体流程ID
	// 语义同 StartWithProcess(sessionMrid 同样 L3 恢复)。
	StartGridSOCMaintenanceWithProcess(ctx context.Context, microgridMrid, processMrid string) error
	// StartWithProcessAndSession 显式控制 sessionMrid 的变体,完全跳过 L3 恢复。
	// 适用:业务上需要"我指定一个新段 ID"(如同 processMrid 下重试,主动切到新段)。
	// sessionMrid 必须显式传入非空值(本方法不做 L3 兜底,避免业务意图被隐式覆盖)。
	StartWithProcessAndSession(ctx context.Context, microgridMrid, processMrid, sessionMrid string) error
	// StartGridSOCMaintenanceWithProcessAndSession 同上,用于并网SOC维护。
	StartGridSOCMaintenanceWithProcessAndSession(ctx context.Context, microgridMrid, processMrid, sessionMrid string) error
	// StartWithProcessFreshSession 业务段切换场景:同 processMrid 主动切到新段(并网失败/离网成功/并网成功等),
	//   强制生成新 sessionMrid(GenerateSnowflakeIDStr),完全跳过 L3 续接。
	// 与 StartWithProcess(L3 续接)的关键区别:
	//   - StartWithProcess: 用于 service 异常重启恢复,业务段没变,应续接老 sm 让前端按 sm 聚合的历史保持连续。
	//   - StartWithProcessFreshSession: 用于业务主动段切换(订阅黑启动状态机步骤回调),业务段变了,必须新 sm 让前端按 sm 看到"断点"。
	// 不接受外部传入 sm(避免调用方误用),统一由方法内部生成。
	StartWithProcessFreshSession(ctx context.Context, microgridMrid, processMrid string) error
	// StartGridSOCMaintenanceWithProcessFreshSession 同上,并网SOC维护版本。
	StartGridSOCMaintenanceWithProcessFreshSession(ctx context.Context, microgridMrid, processMrid string) error
	// StopGridSOCMaintenance 停止指定微网的并网SOC维护服务
	StopGridSOCMaintenance(microgridMrid string)
	// GetMode 获取指定微网的当前运行模式
	GetMode(microgridMrid string) string
	// MarkBSState 持久化黑启动状态机记录的稳态（用于服务重启时按此恢复）
	// mode 取值: "auto_balance" / "grid_soc_maintenance"
	// 传 "" 表示清空记录(过渡态)
	// 注: 用 string 而非 service.AutoBalanceMode 是为避免 srv_interface → service 循环依赖
	MarkBSState(microgridMrid string, mode string)
	// GetStorageStatus 获取指定微网下全部储能设备的实时状态
	GetStorageStatus(microgridMrid string) (*auto_balance.StorageStatusVO, error)
	// Shutdown 释放服务后台资源（停止缓存清理定时器等），供进程优雅关停时调用
	Shutdown()
}

// ConfigVersionDb0Service 配置版本DB0服务接口
// 针对内存库0号库表版本判断
// 对应Java: ConfigVersionDb0Service
type ConfigVersionDb0Service interface {
	// GetConfiguration 获取单个key的表信息
	// 参数 tableKey: key
	// 返回: ConfigVersionEntity表信息类
	GetConfiguration(tableKey string) *api.ConfigVersionEntity

	// GetConfigurationMatchKey 模糊查询key,获取匹配的所有表的信息
	// 参数 matchKey: 要匹配的key
	// 返回: 匹配的所有表的信息
	GetConfigurationMatchKey(matchKey string) map[string]*api.ConfigVersionEntity

	// GetVersion 获取单个key的表版本
	// 参数 tableKey: 表名（key）
	// 返回: 版本
	GetVersion(tableKey string) *int

	// GetVersionMatchKey 模糊查询key,获取匹配的所有表的版本
	// 参数 matchKey: 要匹配的key
	// 返回: 匹配的所有表版本
	GetVersionMatchKey(matchKey string) map[string]int

	// SetKeyListenerList 设置要关注的表名列表
	// 参数 tableList: 表名列表,如：t_sys_table:t_alarm_rule
	SetKeyListenerList(tableList []string)

	// SetCron 重新设置定时器的cron表达式
	// 参数 cron: 表达式
	SetCron(cron string)

	// Subscribe 订阅配置版本变化事件
	// 参数 handler: 事件处理器
	Subscribe(handler event.ConfigVersionEventHandler)

	// Stop 停止配置版本轮询任务
	Stop()
}

type BaseTagService interface {
	// Add 新增自定义标识牌
	Add(c *gin.Context, t *tbasetag.TBaseTag) (bool, error)
	// Update 更新自定义标识牌
	Update(c *gin.Context, t *tbasetag.TBaseTag) (bool, error)
	// Delete 根据 mrid 删除单条标识牌
	Delete(c *gin.Context, mrid string) (bool, error)
	// Page 分页查询标识牌（支持 typeCode / keyword / logicFactorCode / builtIn 多条件）
	Page(c *gin.Context, dto *tbasetag.TBaseTagQueryDTO) ([]*tbasetag.TBaseTag, int64, error)
	// List 全量/条件查询标识牌（不分页，支持 typeCode / keyword / logicFactorCode）
	List(c *gin.Context, dto *tbasetag.TBaseTagQueryDTO) ([]*tbasetag.TBaseTag, error)
	// GetById 按 mrid 查询单条标识牌
	GetById(c *gin.Context, mrid string) (*tbasetag.TBaseTag, bool, error)
	// GetBatchByIds 批量按 mrid 查询标识牌
	GetBatchByIds(c *gin.Context, mrids []string) ([]*tbasetag.TBaseTag, error)
}
