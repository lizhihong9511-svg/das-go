package store

import (
	"context"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqsystable"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasevoltagebase"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasevoltagelevel"

	"git.utapp.cn/das-go/internal/das-config-server/api/alarm_statistic"
	"git.utapp.cn/das-go/internal/das-config-server/api/common_config"
	"git.utapp.cn/das-go/internal/das-config-server/api/dataquery_api"
	"git.utapp.cn/das-go/internal/das-config-server/api/frequent_alarm"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_frequent_alarm"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_history_operate"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_message_history"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_radio_area_error"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasealarmcategory"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasealarmlevel"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasealarmtype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipmentclass"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasefeedertype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasemridtype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasepowerareatype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasestationtype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasesubregiontype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tmapinfo"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/trolemap"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/trolesubregion"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadadd"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadaset"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayc"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadaycalarm"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayk"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadaykglossary"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayktype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayx"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayxalarm"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayxglossary"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tsyssetting"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tsystable"

	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/electricity_user"
	"git.utapp.cn/das-go/internal/das-config-server/api/equipment"
	"git.utapp.cn/das-go/internal/das-config-server/api/feeder"
	"git.utapp.cn/das-go/internal/das-config-server/api/history"
	"git.utapp.cn/das-go/internal/das-config-server/api/power_area"
	"git.utapp.cn/das-go/internal/das-config-server/api/radio_area"
	"git.utapp.cn/das-go/internal/das-config-server/api/region"
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/api/station"
	"git.utapp.cn/das-go/internal/das-config-server/api/subregion"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_basic_alarm"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_history_alarm"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_intelligent_alarm_rule"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_ring_alarm"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseelectricityuser"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseelectricityusertype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipmentsmalltype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipmenttype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasefeeder"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasepowerarea"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseradioarea"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseradioareatype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseregion"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasestation"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasesubregion"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tcalculation"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tcalculationycalarm"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tcalculationyxalarm"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadaycglossary"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayctype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayxtype"
	"github.com/gin-gonic/gin"
)

type VoltageBaseRepository interface {
	GetAllMrid(c *gin.Context) []*tbasevoltagebase.TBaseVoltageBase
	List(c *gin.Context) ([]*tbasevoltagebase.TBaseVoltageBase, error)
}

type VoltageLevelRepository interface {
	ListVoltageLevel(c *gin.Context, mrid string, base *int64, name string) ([]*tbasevoltagelevel.TBaseVoltageLevel, error)
}

// 设备表访问接口
type EquipmentRepository interface {
	PageOne(ctx context.Context, filter *api.EquipmentReq) ([]*api.EquipmentVO, int64, error)
	PageSecond(ctx *gin.Context, filter *api.EquipmentReq) ([]*api.EquipmentVO, int64, error)
	Delete(c *gin.Context, mrid string) (bool, error)
	BatchDelete(c *gin.Context, mrids []string) (bool, error)
	Add(c *gin.Context, t *tbaseequipment.TBaseEquipment) (bool, error)
	UpdateEquipment(c *gin.Context, t *tbaseequipment.TBaseEquipment) (bool, error)
	GetById(c *gin.Context, mrid string) (*tbaseequipment.TBaseEquipment, error)
	GetByIdContext(c context.Context, mrid string) (*tbaseequipment.TBaseEquipment, error)
	GetListByType(c *gin.Context, equipmentType *int64, equipmentSmallType *int64) ([]*tbaseequipment.TBaseEquipment, error)
	GetOneByDTO(c *gin.Context, dto equipment.EquipmentQueryOneDTO) (*tbaseequipment.TBaseEquipment, error)
	GetListByDTO(c *gin.Context, dto equipment.EquipmentQueryOneDTO) ([]*tbaseequipment.TBaseEquipment, error)
	GetEquipmentAndTypeList(c *gin.Context, mrid string) ([]*electricity_user.NewEnergyInfo, error)
	ListVO(c *gin.Context, mrid string) (*equipment.EquipmentPageVO, error)
	ListEquipmentByMrids(c *gin.Context, equipmentMridSet []string) ([]*tbaseequipment.TBaseEquipment, error)
	// GetChildren 根据父设备MRID和厂站MRID查询子设备列表（排除object_case和ledger_case字段）
	GetChildren(c *gin.Context, stationMrid, mrid string) ([]*tbaseequipment.TBaseEquipment, error)
	AddAndUpdateCase(c *gin.Context, mrid string, objectCase string, ledgerCase string) (bool, error)
	GetSimpleList(c *gin.Context, mrid string, name string, countInt64 int64) ([]equipment.EquipmentSimpleVO, error)
	GetSimpleListByFileds(c *gin.Context, dto *equipment.EquipmentSimpleQueryDTO) ([]equipment.EquipmentSimpleVO, error)
	UpdateEquipmentRPC(c *gin.Context, equipmentNew tbaseequipment.TBaseEquipment) (bool, error)
	BatchUpdate(c *gin.Context, entity tbaseequipment.TBaseEquipment, list []string, dto equipment.UpdateMarkEquipmentAndStationDTO) (bool, error)
	ListByQueryDTO(c *gin.Context, dto *equipment.EquipmentQueryOneDTO, list []int32) ([]*equipment.EquipmentVO, error)
	PageOneNew(c *gin.Context, dto *equipment.EquipmentQueryNewDTO, list []int32) ([]*equipment.EquipmentPageVO, int, error)
	PageSecondNew(c *gin.Context, dto *equipment.EquipmentQueryNewDTO, list []int32) ([]*equipment.EquipmentPageVO, int, error)
	PageVO(c *gin.Context, mrid string) (*equipment.EquipmentPageVO, error)
	ListByMridList(c *gin.Context, dto equipment.EquipmentQueryDTO, list []int32) ([]*equipment.EquipmentVO, error)
	GetAllMrid(c *gin.Context) []*string
	BatchCreateOrUpdate(c *gin.Context, add []*tbaseequipment.TBaseEquipment) (bool, error)
	BatchAdd(c *gin.Context, add []*tbaseequipment.TBaseEquipment) (bool, error)
	ListOneEquipment(c *gin.Context, mrid string, specialType bool, isSpecialType bool, id int) ([]*tbaseequipment.TBaseEquipment, error)
	ListSecondEquipment(c *gin.Context, parentOfOneMrids []string, switchTeminalEquipmentTypeIds []int64, switchSmallTypeIds []int64) ([]*tbaseequipment.TBaseEquipment, error)
	QueryCourtsScuId(c *gin.Context, courtsId string, scuEquipmentTypeIds []int64, scuSmallTypeIds []int64) ([]*tbaseequipment.TBaseEquipment, error)
	ListAllBindSecondEquipment(c *gin.Context, feederMrids []string) ([]*tbaseequipment.TBaseEquipment, error)
	QuerySeconEquipmentHaveOne(c *gin.Context, dto equipment.QueryEquipmentDTO) ([]*tbaseequipment.TBaseEquipment, error)
	QueryAllMicroSwitch(c *gin.Context, dto equipment.QueryEquipmentDTO) ([]*tbaseequipment.TBaseEquipment, error)
	PageOneNoParent(c *gin.Context, dto equipment.QueryEquipmentDTO, types []int64) ([]*equipment.EquipmentPageVO, int, error)
	UpdateObjectModel(c *gin.Context, model string, mrids []string) (bool, error)
	QueryTerminalSecondLedger(c *gin.Context, dto equipment.QueryEquipmentDTO, types []int64) ([]*equipment.EquipmentPageVO, error)
	QueryTerminalOneLedger(c *gin.Context, dto equipment.QueryEquipmentDTO, types []int64) ([]*equipment.TerminalSecondLedgerVO, error)
	GetExcelExportList(c *gin.Context, types []int64, stationMrid string) ([]*tbaseequipment.TBaseEquipment, error)
	GetBreakerByFeeders(c *gin.Context, feeders []string) ([]*tbaseequipment.TBaseEquipment, error)
	GetListByTypes(c *gin.Context, dto equipment.GetListByTypesDTO) ([]*tbaseequipment.TBaseEquipment, error)
	GetListByTypesWithContext(ctx context.Context, dto equipment.GetListByTypesDTO) ([]*tbaseequipment.TBaseEquipment, error)
	QueryBoundEquipmentList(c *gin.Context, dto equipment.QueryBoundEquipmentListDTO, ids []int32) ([]*equipment.EquipmentPageVO, int, error)
	QueryMainPTF(c *gin.Context, mrid string, mrid2 string, name string, types []int64, count int64) ([]*tbaseequipment.TBaseEquipment, error)
}

type EquipmentTypeRepository interface {
	GetEquipmentTypeIds(ctx *gin.Context, equipmentClass int) ([]*tbaseequipmenttype.TBaseEquipmentType, error)
	GetMaxId(ctx *gin.Context, equipmentClass int32) (*tbaseequipmenttype.TBaseEquipmentType, error)
	Add(c *gin.Context, equipmentType *tbaseequipmenttype.TBaseEquipmentType) (bool, error)
	Update(c *gin.Context, equipmentType *tbaseequipmenttype.TBaseEquipmentType) (bool, error)
	Delete(c *gin.Context, id int64) (bool, error)
	List(c *gin.Context, id int64, keyword string) ([]*tbaseequipmenttype.TBaseEquipmentType, error)
	QueryModelByid(c *gin.Context, id int64) (*tbaseequipmenttype.TBaseEquipmentType, error)
	IsUsedOfSmallType(c *gin.Context, id int64) (bool, error)
	GetAllHasPsrtypeId(c *gin.Context) []*tbaseequipmenttype.TBaseEquipmentType
}

type EquipmentSmallTypeRepository interface {
	GetEquipmentSmallTypeIdsByAliasName(c *gin.Context, aliasName []string) ([]*tbaseequipmentsmalltype.TBaseEquipmentSmalltype, error)
	GetMaxId(c *gin.Context) (*tbaseequipmentsmalltype.TBaseEquipmentSmalltype, error)
	GetOneById(c *gin.Context, id int64) (*tbaseequipmentsmalltype.TBaseEquipmentSmalltype, error)
	Add(c *gin.Context, smallType *tbaseequipmentsmalltype.TBaseEquipmentSmalltype) (bool, error)
	Update(c *gin.Context, smallType *tbaseequipmentsmalltype.TBaseEquipmentSmalltype) (bool, error)
	Delete(c *gin.Context, id int64) (bool, error)
	BatchDelete(c *gin.Context, ids []int64) (bool, error)
	List(c *gin.Context) ([]*tbaseequipmentsmalltype.TBaseEquipmentSmalltype, error)
	ListByEquipmentClass(c *gin.Context, class int64) ([]*tbaseequipmentsmalltype.TBaseEquipmentSmalltype, error)
	ListByEquipmentType(c *gin.Context, etype int64, keyword string) ([]*tbaseequipmentsmalltype.TBaseEquipmentSmalltype, error)
	ListNew(c *gin.Context, etype int64, keyword string, eclass int64) ([]*tbaseequipmentsmalltype.TBaseEquipmentSmalltype, error)
	Page(c *gin.Context, dto equipment.EquipmentSmallTypeQueryDTO) ([]*tbaseequipmentsmalltype.TBaseEquipmentSmalltype, int64, error)
	IsUsedOfSmallType(c *gin.Context, id int64) (bool, error)
	GetAllHasPsrtypeId(c *gin.Context) []*tbaseequipmentsmalltype.TBaseEquipmentSmalltype
	GetOneByAliasName(c *gin.Context, s string) (*tbaseequipmentsmalltype.TBaseEquipmentSmalltype, error)
}

type StationRepository interface {
	Add(c *gin.Context, t *tbasestation.TBaseStation) (bool, error)
	Delete(c *gin.Context, id string) (bool, error)
	BatchDelete(c *gin.Context, mrids []string) (bool, error)
	List(c *gin.Context, subregionMrid string, level int, name string) ([]*tbasestation.TBaseStation, int64, error)
	ListBySubregionChildMrid(c *gin.Context, subregionChildMrid string) ([]*tbasestation.TBaseStation, error)
	Page(c *gin.Context, dto *station.StationQueryDTO) ([]*station.StationPageVO, int64, error)
	GetStationList(c *gin.Context, dto *station.StationQueryDTO) ([]*station.StationPageVO, int64, error)
	BatchCreateOrUpdate(c *gin.Context, stations []tbasestation.TBaseStation) (bool, error)
	Update(c *gin.Context, t *tbasestation.TBaseStation) (bool, error)
	GetById(c *gin.Context, mrid string) (*tbasestation.TBaseStation, bool)
	GetAllMrid(c *gin.Context) []*string
	GetByName(c *gin.Context, name string) (*tbasestation.TBaseStation, bool)
	ListByRegion(c *gin.Context, mrid string, mrid2 string) ([]*tbasestation.TBaseStation, error)
}

type RegionRepository interface {
	Add(c *gin.Context, t *tbaseregion.TBaseRegion) (bool, error)
	Update(c *gin.Context, t *tbaseregion.TBaseRegion) (bool, error)
	Delete(c *gin.Context, mrid string) (bool, error)
	BatchDelete(c *gin.Context, mrids []string) (bool, error)
	List(c *gin.Context, name string, aliasName string) ([]*tbaseregion.TBaseRegion, error)
	Page(c *gin.Context, dto region.RegionPageQueryDTO) ([]*tbaseregion.TBaseRegion, int64, error)
	ListRegion(c *gin.Context, dto region.RegionPageQueryDTO) ([]*tbaseregion.TBaseRegion, error)
	GetAllMrid(c *gin.Context) []*string
	GetByName(c *gin.Context, name string) (*tbaseregion.TBaseRegion, error)
}

type SubregionRepository interface {
	Add(c *gin.Context, t *tbasesubregion.TBaseSubregion) (bool, error)
	Update(c *gin.Context, t *tbasesubregion.TBaseSubregion) (bool, error)
	Delete(c *gin.Context, mrid string) (bool, error)
	BatchDelete(c *gin.Context, mrids []string) (bool, error)
	List(c *gin.Context, mrid string, name string, aliasName string) ([]*subregion.SubregionVO, error)
	GetSubregion(c *gin.Context, mrid string) (*subregion.SubregionVO, error)
	Page(c *gin.Context, dto *subregion.SubregionQueryDTO) ([]*subregion.SubregionVO, int, error)
	ListSubregion(c *gin.Context, dto *subregion.SubregionQueryDTO) ([]*subregion.SubregionVO, error)
	//通过父级mrid查询子区域列表
	GetSubregionByParentMrid(c *gin.Context, mrid string) ([]*subregion.SubregionVO, error)
	GetSubregionByStation(c *gin.Context, mrid string) (subregion.SubregionVO, error)
	GetById(c *gin.Context, mrid string) (*tbasesubregion.TBaseSubregion, error)
	GetAllMrid(c *gin.Context) []*string
	GetByName(c *gin.Context, name string) (*tbasesubregion.TBaseSubregion, bool)
	GetRouteByMrid(c *gin.Context, mrid string) (subregion.RouteVo, error)
	GetRouteByEquipmentMrid(c *gin.Context, mrids []*string) ([]*subregion.EquipmentRouteVO, error)
}

type FeederRepository interface {
	ListAll(c *gin.Context) ([]*tbasefeeder.TBaseFeeder, error)
	//查询厂站下的馈线
	ListByStationMrid(c *gin.Context, stationMrid string) ([]*tbasefeeder.TBaseFeeder, error)
	Add(c *gin.Context, i *tbasefeeder.TBaseFeeder) (bool, error)
	Update(c *gin.Context, t *tbasefeeder.TBaseFeeder) (bool, error)
	Delete(c *gin.Context, mrid string) (bool, error)
	BatchDelete(c *gin.Context, mrids []string) (bool, error)
	List(c *gin.Context, f *feeder.FeederQueryDTO) ([]*tbasefeeder.TBaseFeeder, error)
	GetFeeder(c *gin.Context, mrid string) (*tbasefeeder.TBaseFeeder, error)
	GetAllFeeder(c *gin.Context, f *feeder.FeederQueryDTO) ([]*tbasefeeder.TBaseFeeder, error)
	PageNew(c *gin.Context, f *feeder.FeederQueryDTO) ([]*tbasefeeder.TBaseFeeder, int, error)
	BatchCreateOrUpdate(c *gin.Context, feeders []tbasefeeder.TBaseFeeder) (bool, error)
	ListByMridList(c *gin.Context, f *feeder.FeederQueryDTO) ([]*tbasefeeder.TBaseFeeder, error)
	Page(c *gin.Context, f *feeder.FeederQueryDTO) ([]*tbasefeeder.TBaseFeeder, int, error)
	GetAllMrid(c *gin.Context) []*string
	GetFeederByPsrType(c *gin.Context, psrType string) (*tbasefeeder.TBaseFeeder, error)
	GetByName(c *gin.Context, name string) (*tbasefeeder.TBaseFeeder, error)
	GetRouteByMrid(c *gin.Context, mrid string) (subregion.RouteVo, error)
}

type RadioAreaRepository interface {
	ListAll(c *gin.Context) ([]*tbaseradioarea.TBaseRadioArea, error)
	Add(c *gin.Context, area tbaseradioarea.TBaseRadioArea) (bool, error)
	Update(c *gin.Context, area tbaseradioarea.TBaseRadioArea) (bool, error)
	Delete(c *gin.Context, mrid string) (bool, error)
	BatchDelete(c *gin.Context, list []string) (bool, error)
	List(c *gin.Context, dto radio_area.RadioAreaQueryDTO) ([]*tbaseradioarea.TBaseRadioArea, error)
	Page(c *gin.Context, dto radio_area.RadioAreaPageDTO) ([]*tbaseradioarea.TBaseRadioArea, int, error)
	BatchCreateOrUpdate(c *gin.Context, areas []tbaseradioarea.TBaseRadioArea) (bool, error)
	ListByMridList(c *gin.Context, dto radio_area.RadioAreaQueryDTO) ([]*tbaseradioarea.TBaseRadioArea, error)
	GetById(c *gin.Context, mrid string) (*tbaseradioarea.TBaseRadioArea, error)
	GetAllMrid(c *gin.Context) []*string
	GetRouteByMrid(c *gin.Context, mrid string) (subregion.RouteVo, error)
}

type RadioAreaTypeRepository interface {
	ListAll(c *gin.Context) ([]*tbaseradioareatype.TBaseRadioAreaType, error)
	FindById(c *gin.Context, id int64) (*tbaseradioareatype.TBaseRadioAreaType, error)
	GetMaxId(c *gin.Context) (*tbaseradioareatype.TBaseRadioAreaType, error)
	Add(c *gin.Context, areaType *tbaseradioareatype.TBaseRadioAreaType) (bool, error)
	Update(c *gin.Context, areaType *tbaseradioareatype.TBaseRadioAreaType) (bool, error)
	Delete(c *gin.Context, id int64) (bool, error)
	IsUsedOfSmallType(c *gin.Context, id int64) (bool, error)
	BatchDelete(c *gin.Context, list []int64) (bool, error)
	Page(c *gin.Context, i *int64, i2 *int64, keyword string) ([]*tbaseradioareatype.TBaseRadioAreaType, int, error)
	GetByAliasName(c *gin.Context, typ string) (*tbaseradioareatype.TBaseRadioAreaType, error)
}

type PowerAreaTypeRepository interface {
	ListAll(c *gin.Context) ([]*tbasepowerareatype.TBasePowerAreaType, error)
	FindById(c *gin.Context, id int64) (*tbasepowerareatype.TBasePowerAreaType, error)
	GetMaxId(c *gin.Context) (*tbasepowerareatype.TBasePowerAreaType, error)
	Add(c *gin.Context, areaType *tbasepowerareatype.TBasePowerAreaType) (bool, error)
	Update(c *gin.Context, areaType *tbasepowerareatype.TBasePowerAreaType) (bool, error)
	Delete(c *gin.Context, id int64) (bool, error)
	IsUsedOfSmallType(c *gin.Context, id int64) (bool, error)
	BatchDelete(c *gin.Context, list []int64) (bool, error)
	Page(c *gin.Context, i *int64, i2 *int64, keyword string) ([]*tbasepowerareatype.TBasePowerAreaType, int, error)
}

type CalculationRepository interface {
	GetByMrids(set []string) ([]*tcalculation.TCalculation, error)
	SaveOrUpdateBatch(list []*tcalculation.TCalculation) (bool, error)
	List(c context.Context, keyword string, stationMrid string, equipmentMrid string) ([]*tcalculation.TCalculation, error)
	PageQuery(c context.Context, page *int64, rows *int64, keyword string, stationMrid string, equipmentMrids []string, evalTypes []int32) ([]*dataquery_api.CalcPageVO, int, error)
	SelectDigitalPage(c *gin.Context, dto scada_api.CalculationPageDTO) ([]*scada_api.CalculationPageVO, int, error)
	GetOneById(c *gin.Context, mrid string) (*tcalculation.TCalculation, error)
	Add(c *gin.Context, calculation tcalculation.TCalculation) (bool, error)
	Update(c *gin.Context, calculation tcalculation.TCalculation) (bool, error)
	Delete(c *gin.Context, mrid string) (bool, error)
	BatchDelete(c *gin.Context, list []string) (bool, error)
	Page(c *gin.Context, dto scada_api.CalculationPageQueryDTO) ([]*scada_api.CalculationPageVO, int, error)
	FindByMrid(c *gin.Context, mrid string) (*scada_api.CalculationPageVO, error)
}

type CalculationYcAlarmRepository interface {
	SaveOrUpdateBatch(list []*tcalculationycalarm.TCalculationYcAlarm) (bool, error)
	RemoveById(c *gin.Context, mrid string) (bool, error)
	RemoveBatchByIds(c *gin.Context, list []string) (bool, error)
	Add(c *gin.Context, alarm tcalculationycalarm.TCalculationYcAlarm) (bool, error)
	Update(c *gin.Context, alarm tcalculationycalarm.TCalculationYcAlarm) (bool, error)
	Delete(c *gin.Context, mrid string) (bool, error)
	BatchDelete(c *gin.Context, list []string) (bool, error)
	GetById(c *gin.Context, mrid string) (*tcalculationycalarm.TCalculationYcAlarm, error)
}

type CalculationYxAlarmRepository interface {
	SaveOrUpdateBatch(list []*tcalculationyxalarm.TCalculationYxAlarm) (bool, error)
	RemoveById(c *gin.Context, mrid string) (bool, error)
	RemoveBatchByIds(c *gin.Context, list []string) (bool, error)
	Add(c *gin.Context, alarm tcalculationyxalarm.TCalculationYxAlarm) (bool, error)
	Update(c *gin.Context, alarm tcalculationyxalarm.TCalculationYxAlarm) (bool, error)
	Delete(c *gin.Context, mrid string) (bool, error)
	BatchDelete(c *gin.Context, list []string) (bool, error)
	GetById(c *gin.Context, mrid string) (*tcalculationyxalarm.TCalculationYxAlarm, error)
}

type ElectricityUserRepository interface {
	Save(c *gin.Context, e tbaseelectricityuser.TBaseElectricityUser) (bool, error)
	Update(c *gin.Context, user tbaseelectricityuser.TBaseElectricityUser) (bool, error)
	Delete(c *gin.Context, mrid string) (bool, error)
	BatchDelete(c *gin.Context, list []string) (bool, error)
	List(c *gin.Context, dto electricity_user.BaseElectricityUserQueryDTO) ([]*tbaseelectricityuser.TBaseElectricityUser, error)
	Page(c *gin.Context, dto electricity_user.BaseElectricityUserPageDTO) ([]*tbaseelectricityuser.TBaseElectricityUser, int, error)
	GetById(c *gin.Context, mrid string) (*tbaseelectricityuser.TBaseElectricityUser, error)
	BatchCreateOrUpdate(c *gin.Context, users []tbaseelectricityuser.TBaseElectricityUser) (bool, error)
	GetRouteByMrid(c *gin.Context, mrid string) (subregion.RouteVo, error)
}

type ElectricityUserTypeRepository interface {
	ListAll(c *gin.Context) ([]*tbaseelectricityusertype.TBaseElectricityUserType, error)
	GetMaxId(c *gin.Context) (*tbaseelectricityusertype.TBaseElectricityUserType, error)
	Add(c *gin.Context, userType *tbaseelectricityusertype.TBaseElectricityUserType) (bool, error)
	Update(c *gin.Context, userType *tbaseelectricityusertype.TBaseElectricityUserType) (bool, error)
	Delete(c *gin.Context, id int64) (bool, error)
	IsUsedOfSmallType(c *gin.Context, id int64) (bool, error)
	BatchDelete(c *gin.Context, list []int64) (bool, error)
	GetOneById(c *gin.Context, id int64) (*tbaseelectricityusertype.TBaseElectricityUserType, error)
	Page(c *gin.Context, i *int64, i2 *int64, keyword string) ([]*tbaseelectricityusertype.TBaseElectricityUserType, int, error)
}

type PowerAreaRepository interface {
	Add(c *gin.Context, t *tbasepowerarea.TBasePowerArea) (bool, error)
	Update(c *gin.Context, t *tbasepowerarea.TBasePowerArea) (bool, error)
	Delete(c *gin.Context, mrid string) (bool, error)
	BatchDelete(c *gin.Context, list []string) (bool, error)
	List(c *gin.Context, p *power_area.PowerAreaQueryDTO) ([]*tbasepowerarea.TBasePowerArea, error)
	ListByRegion(c *gin.Context, p *power_area.PowerAreaQueryDTO) ([]*tbasepowerarea.TBasePowerArea, error)
	Page(c *gin.Context, p *power_area.PowerAreaPageDTO) ([]*tbasepowerarea.TBasePowerArea, int, error)
	GetById(c *gin.Context, id string) (*tbasepowerarea.TBasePowerArea, error)
}

type StatisticsCfgRepository interface {
	PageQuery(ctx context.Context, page int64, rows int64, stationMrid string, equipmentMrids []string, types []int32, keyword string) ([]*dataquery_api.StatisticsPageVO, int, error)
}
type YcRepository interface {
	// PageQuery 分页查询遥测配置
	PageQuery(ctx context.Context, page int64, rows int64, stationMrid string, equipmentMrids []string, types []int, keyword string) ([]*dataquery_api.YcPageVO, int, error)

	// ListQuery 列表查询遥测配置
	ListQuery(ctx context.Context, stationMrid string, equipmentMrids []string, types []int, keyword string) ([]*dataquery_api.YcPageVO, error)

	// PageQueryByEquipment 按设备分页查询遥测配置(关键字对名称/mrid做包含匹配)
	PageQueryByEquipment(ctx context.Context, page int, rows int, equipmentMrid string, keyword string) ([]*dataquery_api.YcPageVO, int, error)
}

/*---------------------量测类型相关接口----------------------------*/

type ScadaYcTypeRepository interface {
	Add(c *gin.Context, t *tscadayctype.TScadaYcType) (bool, error)
	GetMaxId(c *gin.Context) (*tscadayctype.TScadaYcType, error)
	Update(c *gin.Context, t *tscadayctype.TScadaYcType) (bool, error)
	Delete(c *gin.Context, id int64) (bool, error)
	BatchDelete(c *gin.Context, ids []int64) (bool, error)
	List(c *gin.Context, keyword string) ([]*tscadayctype.TScadaYcType, error)
	Page(c *gin.Context, dto scada_api.ScadaYcTypePageDTO) ([]*tscadayctype.TScadaYcType, int, error)
	ImportAndUpdate(c *gin.Context, list []*tscadayctype.TScadaYcType) (bool, error)
}

type ScadaYxTypeRepository interface {
	MaxId(c *gin.Context) (*tscadayxtype.TScadaYxType, error)
	Add(c *gin.Context, t *tscadayxtype.TScadaYxType) (bool, error)
	Update(c *gin.Context, t *tscadayxtype.TScadaYxType) (bool, error)
	Delete(c *gin.Context, id int64) (bool, error)
	BatchDelete(c *gin.Context, ids []int64) (bool, error)
	List(c *gin.Context, keyword string) ([]*tscadayxtype.TScadaYxType, error)
	Page(c *gin.Context, dto scada_api.ScadaYcTypePageDTO) ([]*tscadayxtype.TScadaYxType, int, error)
	ImportAndUpdate(c *gin.Context, list []*tscadayxtype.TScadaYxType) (bool, error)
}

type ScadaYcGlossaryRepository interface {
	DeleteByType(c *gin.Context, id int64) (bool, error)
	GetMaxId(c *gin.Context) (*tscadaycglossary.TScadaYcGlossary, error)
	BatchSave(c *gin.Context, list []*tscadaycglossary.TScadaYcGlossary) (bool, error)
	ListByType(c *gin.Context, id int64) ([]*tscadaycglossary.TScadaYcGlossary, error)
	BatchUpdate(c *gin.Context, list []*tscadaycglossary.TScadaYcGlossary) (bool, error)
	ImportAndUpdateGlossary(c *gin.Context, list []*tscadaycglossary.TScadaYcGlossary) (bool, error)
	DeleteByTypeBatch(c *gin.Context, ids []int64) (bool, error)
	ListByTypeBatch(c *gin.Context, ids []int64) ([]*tscadaycglossary.TScadaYcGlossary, error)
	Add(c *gin.Context, t *tscadaycglossary.TScadaYcGlossary) (bool, error)
	Update(c *gin.Context, t *tscadaycglossary.TScadaYcGlossary) (bool, error)
	Delete(c *gin.Context, idInt int64) (bool, error)
}

type ScadaYxGlossaryRepository interface {
	DeleteByType(c *gin.Context, id int32) (bool, error)
	GetMaxId(c *gin.Context) (*tscadayxglossary.TScadaYxGlossary, error)
	BatchSave(c *gin.Context, list []*tscadayxglossary.TScadaYxGlossary) (bool, error)
	DeleteByTypeBatch(c *gin.Context, ids []int64) (bool, error)
	ListByType(c *gin.Context, idInt int64) ([]*tscadayxglossary.TScadaYxGlossary, error)
	ListByTypeBatch(c *gin.Context, ids []int64) ([]*tscadayxglossary.TScadaYxGlossary, error)
	ImportAndUpdateGlossary(c *gin.Context, list []*tscadayxglossary.TScadaYxGlossary) (bool, error)
}

type ScadaYkTypeRepository interface {
	MaxId(c *gin.Context) (*tscadayktype.TScadaYkType, error)
	Add(c *gin.Context, t *tscadayktype.TScadaYkType) (bool, error)
	Update(c *gin.Context, t *tscadayktype.TScadaYkType) (bool, error)
	Delete(c *gin.Context, id int64) (bool, error)
	BatchDelete(c *gin.Context, ids []int64) (bool, error)
	List(c *gin.Context, keyword string) ([]*tscadayktype.TScadaYkType, error)
	Page(c *gin.Context, dto scada_api.ScadaYcTypePageDTO) ([]*tscadayktype.TScadaYkType, int, error)
	ImportAndUpdate(c *gin.Context, list []*tscadayktype.TScadaYkType) (bool, error)
}

type ScadaYkGlossaryRepository interface {
	DeleteByType(c *gin.Context, id int32) (bool, error)
	GetMaxId(c *gin.Context) (*tscadaykglossary.TScadaYkGlossary, error)
	BatchSave(c *gin.Context, list []*tscadaykglossary.TScadaYkGlossary) (bool, error)
	ListByType(c *gin.Context, id int32) ([]*tscadaykglossary.TScadaYkGlossary, error)
	BatchUpdate(c *gin.Context, list []*tscadaykglossary.TScadaYkGlossary) (bool, error)
	DeleteByTypeBatch(c *gin.Context, ids []int64) (bool, error)
	ListByTypeBatch(c *gin.Context, ids []int64) ([]*tscadaykglossary.TScadaYkGlossary, error)
	ImportAndUpdateGlossary(c *gin.Context, list []*tscadaykglossary.TScadaYkGlossary) (bool, error)
}

/*---------------------基础数据类型相关接口----------------------------*/
type SubregionTypeRepository interface {
	GetMaxId(c *gin.Context) (*tbasesubregiontype.TBaseSubregionType, error)
	Add(c *gin.Context, subregionType *tbasesubregiontype.TBaseSubregionType) (bool, error)
	Update(c *gin.Context, subregionType *tbasesubregiontype.TBaseSubregionType) (bool, error)
	Delete(c *gin.Context, id int64) (bool, error)
	IsUsedOfSmallType(c *gin.Context, mrid int64) (bool, error)
	BatchDelete(c *gin.Context, list []int64) (bool, error)
	List(c *gin.Context) ([]*tbasesubregiontype.TBaseSubregionType, error)
	QueryModelByid(c *gin.Context, id int64) (*tbasesubregiontype.TBaseSubregionType, error)
	Page(c *gin.Context, page *int64, size *int64, keyword string) ([]*tbasesubregiontype.TBaseSubregionType, int, error)
}

type StationTypeRepository interface {
	GetMaxId(c *gin.Context) (*tbasestationtype.TBaseStationType, error)
	Add(c *gin.Context, t *tbasestationtype.TBaseStationType) (bool, error)
	Update(c *gin.Context, t *tbasestationtype.TBaseStationType) (bool, error)
	Delete(c *gin.Context, newid int64) (bool, error)
	BatchDelete(c *gin.Context, list []string) (bool, error)
	List(c *gin.Context, keyword string) ([]*tbasestationtype.TBaseStationType, error)
	Page(c *gin.Context, page *int64, rows *int64, keyword string) ([]*tbasestationtype.TBaseStationType, int, error)
	BatchCreateOrUpdate(c *gin.Context, types []tbasestationtype.TBaseStationType) (bool, error)
}

type FeederTypeRepository interface {
	GetMaxId(c *gin.Context) (*tbasefeedertype.TBaseFeederType, error)
	Add(c *gin.Context, feederType *tbasefeedertype.TBaseFeederType) (bool, error)
	Update(c *gin.Context, feederType *tbasefeedertype.TBaseFeederType) (bool, error)
	Delete(c *gin.Context, id int64) (bool, error)
	IsUsedOfSmallType(c *gin.Context, mrid int64) (bool, error)
	BatchDelete(c *gin.Context, list []int64) (bool, error)
	List(c *gin.Context) ([]*tbasefeedertype.TBaseFeederType, error)
	GetOne(c *gin.Context, id int64) (*tbasefeedertype.TBaseFeederType, error)
	Page(c *gin.Context, i *int64, i2 *int64, keyword string) ([]*tbasefeedertype.TBaseFeederType, int, error)
}

type EquipmentClassRepository interface {
	List(c *gin.Context) ([]*tbaseequipmentclass.TBaseEquipmentClass, error)
}

type AlarmLevelConfigRepository interface {
	List(c *gin.Context) ([]*tbasealarmlevel.TBaseAlarmLevel, error)
	Page(c *gin.Context, page *int64, rows *int64, name string) ([]*tbasealarmlevel.TBaseAlarmLevel, int, error)
	Update(c *gin.Context, config tbasealarmlevel.TBaseAlarmLevel) (bool, error)
	ResetColor(c *gin.Context, id int32) (*tbasealarmlevel.TBaseAlarmLevel, error)
}

/*---------------------公共配置相关接口----------------------------*/

type AlarmCategoryConfigRepository interface {
	List(c *gin.Context) ([]*tbasealarmcategory.TBaseAlarmCategory, error)
	SaveOrUpdate(c *gin.Context, category *tbasealarmcategory.TBaseAlarmCategory) (bool, error)
	GetById(c *gin.Context, id int) (*tbasealarmcategory.TBaseAlarmCategory, error)
	UpdateCategoryById(c *gin.Context, id int, str string) (bool, error)
	UpdateWebUseFlag(c *gin.Context, id int32, flag int32) (bool, error)
	UpdateCUseFlag(c *gin.Context, id int32, flag int32) (bool, error)
}

type MridTypeRepository interface {
	List(c *gin.Context) ([]*tbasemridtype.TBaseMridType, error)
}

type AlarmTypeConfigRepository interface {
	List(c *gin.Context) ([]*tbasealarmtype.TBaseAlarmType, error)
	ListByMridType(c *gin.Context, mridType string) ([]*tbasealarmtype.TBaseAlarmType, error)
}

type SysSettingConfigRepository interface {
	Add(c *gin.Context, setting tsyssetting.TSysSetting) (bool, error)
	Update(c *gin.Context, setting tsyssetting.TSysSetting) (bool, error)
	Delete(c *gin.Context, code string) (bool, error)
	BatchDelete(c *gin.Context, list []string) (bool, error)
	Page(c *gin.Context, dto common_config.SettingPageDTO) ([]*tsyssetting.TSysSetting, int, error)
	ListGroups(c *gin.Context) ([]*tsyssetting.TSysSetting, error)
}

type MapInfoRepository interface {
	Add(c *gin.Context, info tmapinfo.TMapInfo) (bool, error)
	Update(c *gin.Context, info tmapinfo.TMapInfo) (bool, error)
	Delete(c *gin.Context, adcode string) (bool, error)
	GeoJson(c *gin.Context, code string) (*tmapinfo.TMapInfo, error)
	List(c *gin.Context) ([]*tmapinfo.TMapInfo, error)
}

type ScadaYxRepository interface {
	Add(c *gin.Context, yx tscadayx.TScadaYx) (bool, error)
	Update(c *gin.Context, yx tscadayx.TScadaYx) (bool, error)
	UpdateByMrids(c *gin.Context, yxdto scada_api.BatchUpdateYXDTO) (bool, error)
	Delete(c *gin.Context, mrids string) (bool, error)
	BatchDelete(c *gin.Context, list []string) (bool, error)
	Page(c *gin.Context, dto scada_api.ScadaYxPageQueryDTO) ([]*scada_api.YxPageVO, int, error)
	FindByMrid(c *gin.Context, mrids string) (*scada_api.YxPageVO, error)
	QueryList(c *gin.Context, mrid string, typeNew int64) ([]*scada_api.YxPageVO, error)
	ListQuery(ctx context.Context, stationMrid string, equipmentMrids []string, types []string, keyword string, sourceType int) ([]*dataquery_api.YxPageVo, error)
	PageQuery(ctx context.Context, page int, rows int, stationMrid string, equipmentMrids []string, types []string, keyword string, sourceType int) ([]*dataquery_api.YxPageVo, int, error)
	// PageQueryByEquipment 按设备分页查询遥信配置(关键字对名称/mrid做包含匹配)
	PageQueryByEquipment(ctx context.Context, page int, rows int, equipmentMrid string, keyword string) ([]*dataquery_api.YxPageVo, int, error)
	GetOneById(c *gin.Context, mrid string) (*tscadayx.TScadaYx, error)
	ListByIds(c *gin.Context, list []string) ([]*tscadayx.TScadaYx, error)
	ListLeftJoin(c *gin.Context, mrid string) ([]string, error)
	SaveOrUpdateBatch(c *gin.Context, yxs []*tscadayx.TScadaYx) (bool, error)
	RemoveBatchByIds(c *gin.Context, list []string) (bool, error)
	UpdatePointStation(c *gin.Context, mrid string, station string) (bool, error)
}

type ScadaYxAlarmRepository interface {
	Update(c *gin.Context, yxAlarm tscadayxalarm.TScadaYxAlarm) (bool, error)
	ListMridsByMrids(c *gin.Context, mrids []string) ([]string, error)
	SaveBatch(c *gin.Context, list []*tscadayxalarm.TScadaYxAlarm) (bool, error)
	DeleteByMrids(c *gin.Context, mrids []string) (bool, error)
	UpdateByMrids(c *gin.Context, mrids []string, alarm *tscadayxalarm.TScadaYxAlarm, mark *scada_api.BatchUpdateMarkYXAlarmDTO) (bool, error)
	DeleteByMrid(c *gin.Context, mrids string) (bool, error)
	Add(c *gin.Context, alarm tscadayxalarm.TScadaYxAlarm) (bool, error)
	GetById(c *gin.Context, mrids string) (*tscadayxalarm.TScadaYxAlarm, error)
	SaveOrUpdateBatch(c *gin.Context, list []*tscadayxalarm.TScadaYxAlarm) (bool, error)
}

type ScadaYcRepository interface {
	Add(c *gin.Context, yc tscadayc.TScadaYc) (bool, error)
	Update(c *gin.Context, yc tscadayc.TScadaYc) (bool, error)
	UpdateByMrids(c *gin.Context, ycdto scada_api.BatchUpdateYCDTO) (bool, error)
	Delete(c *gin.Context, mrid string) (bool, error)
	BatchDelete(c *gin.Context, list []string) (bool, error)
	Page(c *gin.Context, dto scada_api.ScadaYxPageQueryDTO) ([]*scada_api.YcPageVO, int, error)
	FindByMrid(c *gin.Context, mrid string) (*scada_api.YcPageVO, error)
	FindByMridLists(c *gin.Context, list []string) ([]*tscadayc.TScadaYc, error)
	GetOneById(c *gin.Context, mrid string) (*tscadayc.TScadaYc, error)
	ListLeftJoin(c *gin.Context, mrid string) ([]string, error)
	SaveOrUpdateBatch(c *gin.Context, ycs []*tscadayc.TScadaYc) (bool, error)
	UpdatePointStation(c *gin.Context, mrid string, station string) (bool, error)
}

type ScadaYcAlarmRepository interface {
	UpdateByMrids(c *gin.Context, mrids []string, alarm *tscadaycalarm.TScadaYcAlarm, mark *scada_api.BatchUpdateMarkYCAlarmDTO) (bool, error)
	SaveBatch(c *gin.Context, alarms []*tscadaycalarm.TScadaYcAlarm) (bool, error)
	DeleteByMrids(c *gin.Context, list []string) (bool, error)
	Add(c *gin.Context, alarm tscadaycalarm.TScadaYcAlarm) (bool, error)
	Update(c *gin.Context, alarm tscadaycalarm.TScadaYcAlarm) (bool, error)
	Delete(c *gin.Context, mrid string) (bool, error)
	BatchDelete(c *gin.Context, list []string) (bool, error)
	GetById(c *gin.Context, mrid string) (*tscadaycalarm.TScadaYcAlarm, error)
}

type ScadaYkRepository interface {
	Add(c *gin.Context, yk tscadayk.TScadaYk) (bool, error)
	Update(c *gin.Context, yk tscadayk.TScadaYk) (bool, error)
	UpdateByMrids(c *gin.Context, dto scada_api.BatchUpdateYkDTO) (bool, error)
	Delete(c *gin.Context, mrid string) (bool, error)
	BatchDelete(c *gin.Context, list []string) (bool, error)
	Page(c *gin.Context, dto scada_api.ScadaYkPageQueryDTO) ([]*scada_api.YkPageVO, int, error)
	// PageQueryByEquipment 按设备分页查询遥控配置(关键字对名称/mrid做包含匹配)
	PageQueryByEquipment(ctx context.Context, page int, rows int, equipmentMrid string, keyword string) ([]*scada_api.YkPageVO, int, error)
	FindByMrid(c *gin.Context, mrid string) (*scada_api.YkPageVO, error)
	ListLeftJoin(c *gin.Context, mrid string) ([]string, error)
	SaveOrUpdateBatch(c *gin.Context, yks []*tscadayk.TScadaYk) (bool, error)
	UpdatePointStation(c *gin.Context, mrid string, station string) (bool, error)
}

type ScadaSetRepository interface {
	Add(c *gin.Context, set tscadaset.TScadaSet) (bool, error)
	Update(c *gin.Context, set tscadaset.TScadaSet) (bool, error)
	UpdateByMrids(c *gin.Context, dto scada_api.BatchUpdateSetDTO) (bool, error)
	Delete(c *gin.Context, mrid string) (bool, error)
	BatchDelete(c *gin.Context, list []string) (bool, error)
	Page(c *gin.Context, dto scada_api.ScadaYkPageQueryDTO) ([]*scada_api.SetPageVo, int, error)
	FindByMrid(c *gin.Context, mrid string) (*scada_api.SetPageVo, error)
	ListLeftJoin(c *gin.Context, mrid string) ([]string, error)
	SaveOrUpdateBatch(c *gin.Context, sets []*tscadaset.TScadaSet) (bool, error)
	UpdatePointStation(c *gin.Context, mrid string, station string) (bool, error)
}

type ScadaDdRepository interface {
	PageByEquipmentMRID(c context.Context, page int64, rows int64, equipmentMRID string, keyword string) ([]*dataquery_api.DtYmVO, int, error)
	Add(c *gin.Context, dd tscadadd.TScadaDd) (bool, error)
	Update(c *gin.Context, dd tscadadd.TScadaDd) (bool, error)
	Delete(c *gin.Context, mrid string) (bool, error)
	BatchDelete(c *gin.Context, list []string) (bool, error)
	Page(c *gin.Context, dto scada_api.ScadaYkPageQueryDTO) ([]*scada_api.DdPageVo, int, error)
	FindByMrid(c *gin.Context, mrid string) (*scada_api.DdPageVo, error)
	ListByIds(c *gin.Context, list []string) ([]*tscadadd.TScadaDd, error)
	ListLeftJoin(c *gin.Context, mrid string) ([]string, error)
	SaveOrUpdateBatch(c *gin.Context, dds []*tscadadd.TScadaDd) (bool, error)
	UpdatePointStation(c *gin.Context, mrid string, station string) (bool, error)
}

type SysTableRepository interface {
	GetById(table string) (*tsystable.TSysTable, error)
	ListAll(ctx context.Context) ([]*tsystable.TSysTable, error)
	UpdatePublishFlag(ctx context.Context, tableName string, flag int64) error
	Publish(table string) (bool, error)
	Release(c *gin.Context) (bool, error)
	AssignRelease(c *gin.Context, names []string) (bool, error)
	Page(c *gin.Context, dto api.PageQueryDTO) ([]*tacqsystable.TSysTable, int, error)
}

type RoleSubregionRepository interface {
	DeleteByRoleId(c *gin.Context, id int64) (bool, error)
	BatchCreate(c *gin.Context, subregions []*trolesubregion.TRoleSubregion) (bool, error)
	List(c *gin.Context, id int64) ([]*trolesubregion.TRoleSubregion, error)
	GetRoleList(c *gin.Context, ids []int64, mrid string) ([]*int64, error)
	DeleteMapByRoleId(c *gin.Context, id int64) (bool, error)
	CreateMap(c *gin.Context, t *trolemap.TRoleMap) (bool, error)
	GetRoleMapList(c *gin.Context, roles []int64) ([]*trolemap.TRoleMap, error)
}

type HistoryAlarmRepository interface {
	Page(c *gin.Context, stationMrid string, beginTimestamp, endTimestamp, page, rows int64) ([]*t_history_alarm.THistoryAlarm, int64, error)
	PageByMrids(c *gin.Context, realAlarm *api.StatisticsDetailRealAlarmReqPage) ([]*t_history_alarm.THistoryAlarm, int64, error)
	GetRealTimeAlarmTotal(c *gin.Context, mridList []string, startOfDayTimestamp, endOfDayTimestamp, startOfWeekTimestamp, endOfWeekTimestamp, startOfMonthTimestamp, endOfMonthTimestamp, startOfYearTimestamp, endOfYearTimestamp int64) (*api.RealAlarmTotal, error)
	// GetRealTimeAlarm 查询用户实时告警数据（分页）
	GetRealTimeAlarm(c *gin.Context, mridList []string, page, rows int64) ([]*t_history_alarm.THistoryAlarm, int64, error)
	QueryHistoryAlarmByDeviceMrid(c *gin.Context, deviceMridList []string, page, rows int64) ([]*t_history_alarm.THistoryAlarm, int64, error)
	QueryHistoryAlarmListByFeederId(c *gin.Context, feederId, beginTime, endTime string) ([]*t_history_alarm.THistoryAlarm, error)
	// CountByEquipmentMridsAndState 根据设备MRID列表和状态统计告警数量
	CountByEquipmentMridsAndState(c *gin.Context, equipmentMrids []string, state int) (int64, error)
	// PageByEquipmentMridsAndState 根据设备MRID列表和状态分页查询告警
	PageByEquipmentMridsAndState(c *gin.Context, equipmentMrids []string, state int, page, rows int64) ([]*t_history_alarm.THistoryAlarm, int64, error)
	QueryHistoryAlarm(c *gin.Context, page, size int64, startTime, endTime, subregionMrid, feederMrid, stationMrid string) ([]*t_history_alarm.THistoryAlarm, error)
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
	// GetAlarmByPowerId 根据电源ID获取告警信息
	GetAlarmByPowerId(c *gin.Context, pageIndex, pageSize int, id string) ([]*api.HistoryAlarmVO, int64, error)
	// ConfirmAlarm 告警确认
	ConfirmAlarm(c *gin.Context, alarmConfirmVO *api.AlarmConfirmVO) (bool, error)
	// GetRealTimeAlarmByMridList 用户侧设备实时告警列表
	GetRealTimeAlarmByMridList(c *gin.Context, mridList []string) ([]*t_history_alarm.THistoryAlarm, error)
	// QueryHistoryAlarmByDeviceMridEx 根据设备MRID列表分页查询历史告警(重载方法)
	QueryHistoryAlarmByDeviceMridEx(c *gin.Context, objectPage interface{}, deviceMridList []string) ([]*t_history_alarm.THistoryAlarm, int64, error)
	// SaveOrUpdate 保存或更新历史告警
	SaveOrUpdate(c context.Context, historyAlarm *t_history_alarm.THistoryAlarm) (bool, error)
	// GetHistoryAlarm 根据条件查询历史告警（RPC接口专用）
	GetHistoryAlarm(c *gin.Context, getHistoryAlarmInfo *api.GetHistoryAlarmInfo) ([]*t_history_alarm.THistoryAlarm, int64, error)
	// DeleteByTimeRange 根据时间范围删除历史告警记录
	DeleteByTimeRange(ctx context.Context, beginTime, endTime int64) (int64, error)
	// CountByTimeRange 根据时间范围统计历史告警记录数量
	CountByTimeRange(ctx context.Context, beginTime, endTime int64) (int64, error)
	// SaveOrUpdateBatch 批量保存或更新历史告警记录
	SaveOrUpdateBatch(ctx context.Context, alarmList []*t_history_alarm.THistoryAlarm) (bool, error)
}

type RingAlarmRepository interface {
	Page(c *gin.Context, stationMridList []string, stationMrid, feederMrid, keyword string, startTime, endTime int64, page int64, rows int64) ([]*t_ring_alarm.TRingAlarm, int64, error)
	// Create 创建合环告警记录
	Create(c *gin.Context, ringAlarm *t_ring_alarm.TRingAlarm) error
}

type IntelligentAlarmRuleRepository interface {
	// Page 分页查询智能告警规则
	Page(c *gin.Context, page, rows int64) ([]*t_intelligent_alarm_rule.TIntelligentAlarmRule, int64, error)
	// GetByID 根据ID查询规则
	GetByID(c *gin.Context, id string) (*t_intelligent_alarm_rule.TIntelligentAlarmRule, error)
	// ListByAlarmTypeAndDeviceType 根据告警类型和设备类型查询规则列表
	ListByAlarmTypeAndDeviceType(c *gin.Context, alarmType string, deviceType int) ([]*t_intelligent_alarm_rule.TIntelligentAlarmRule, error)
	// Create 创建规则
	Create(c *gin.Context, rule *t_intelligent_alarm_rule.TIntelligentAlarmRule) error
	// Update 更新规则
	Update(c *gin.Context, rule *t_intelligent_alarm_rule.TIntelligentAlarmRule) error
	// SaveOrUpdate 保存或更新规则
	SaveOrUpdate(c *gin.Context, rule *t_intelligent_alarm_rule.TIntelligentAlarmRule) error
	// Delete 删除规则
	Delete(c *gin.Context, id string) error
	// BatchDelete 批量删除规则
	BatchDelete(c *gin.Context, ids []string) error
}

// AlarmStatisticVORepository 告警统计仓储接口
type AlarmStatisticVORepository interface {

	// 查询告警统计数据
	AlarmStatistic(c *gin.Context) (*alarm_statistic.AlarmStatisticVO, error)

	// 根据条件查询告警统计数据
	AlarmStatisticQuery(c *gin.Context, subregionMrid string, stationMrid string, feederMrid string, radioAreaMrid string, startTime int64, endTime int64) (*alarm_statistic.AlarmStatisticVO, error)
}

// FrequentAlarmRepository 频繁告警仓储接口
type FrequentAlarmRepository interface {
	// 分页查询频繁告警
	PageFrequentAlarm(c *gin.Context, query *api.FrequentAlarmQuery) (*frequent_alarm.PageResult, error)

	// 根据ID列表恢复告警
	RestoreAlarm(c *gin.Context, ids []string) (bool, error)

	// 根据ID列表获取频繁告警记录
	GetFrequentAlarmsByIds(c *gin.Context, ids []string) ([]*t_frequent_alarm.TFrequentAlarm, error)

	// GetById 根据ID获取频繁告警
	GetById(c *gin.Context, id int64) (*t_frequent_alarm.TFrequentAlarm, error)

	// SaveOrUpdate 保存或更新频繁告警
	SaveOrUpdate(c *gin.Context, alarm *t_frequent_alarm.TFrequentAlarm) (bool, error)

	// UpdateById 根据ID更新频繁告警
	UpdateById(c *gin.Context, alarm *t_frequent_alarm.TFrequentAlarm) (bool, error)
}

// RadioAreaErrorRepository 台区错误信息仓储接口
type RadioAreaErrorRepository interface {
	// GetByZoneAreaId 根据台区ID获取错误信息
	GetByZoneAreaId(ctx context.Context, zoneAreaId string) ([]*t_radio_area_error.TRadioAreaError, error)

	// GetByZoneIdsAndTime 根据台区ID列表和时间范围获取错误信息
	GetByZoneIdsAndTime(ctx context.Context, startTime, endTime *string, zoneIds []string) ([]*t_radio_area_error.TRadioAreaError, error)

	// GetByZoneId 根据台区ID获取错误信息
	GetByZoneId(ctx context.Context, zoneId string) ([]*t_radio_area_error.TRadioAreaError, error)

	// GetByZoneIdsAndTimeAndType 根据台区ID列表、时间范围和类型获取错误信息
	GetByZoneIdsAndTimeAndType(ctx context.Context, zoneAreaIds []string, startTime, endTime, errorType string) ([]*t_radio_area_error.TRadioAreaError, error)

	// List 获取所有台区错误信息列表（对应MyBatis-Plus的list方法）
	List(c *gin.Context) ([]*t_radio_area_error.TRadioAreaError, error)

	// GetByDeviceAndType 根据设备ID和错误类型获取最新的错误信息（end_time为NULL）
	GetByDeviceAndType(ctx context.Context, deviceID string, errorType string) ([]*t_radio_area_error.TRadioAreaError, error)

	// SaveOrUpdateBatch 批量保存或更新台区错误信息
	SaveOrUpdateBatch(ctx context.Context, errors []*t_radio_area_error.TRadioAreaError) (bool, error)
}

// MessageHistoryRepository 消息历史仓储接口
type MessageHistoryRepository interface {
	// GetById 根据ID获取消息历史
	GetById(c *gin.Context, id string) (*t_message_history.TMessageHistory, error)
	// SaveOrUpdate 保存或更新消息历史
	SaveOrUpdate(c *gin.Context, messageHistory *t_message_history.TMessageHistory) (bool, error)
}

// HistoryOperateRepository 遥控历史操作仓储接口
type HistoryOperateRepository interface {
	// GetById 根据ID获取遥控历史记录
	GetById(c *gin.Context, id int64) (*t_history_operate.THistoryOperate, error)
	// SaveOrUpdate 保存或更新遥控历史记录
	SaveOrUpdate(c *gin.Context, historyOperate *t_history_operate.THistoryOperate) (bool, error)
	// SaveBatch 批量保存遥控历史记录
	SaveBatch(c *gin.Context, historyOperates []*t_history_operate.THistoryOperate) (bool, error)

	GetByCondition(ctx *gin.Context, req *history.OperationReqDTO) ([]*t_history_operate.THistoryOperate, error)
	// PageByCondition 按条件分页查询历史操作记录（SOE 统一历史全量预取用）
	PageByCondition(ctx *gin.Context, dto history.OperationHistoryDTO) ([]*t_history_operate.THistoryOperate, int64, error)
	// DeleteByTimeRange 根据时间范围删除历史操作记录
	DeleteByTimeRange(ctx context.Context, beginTime, endTime int64) (int64, error)
	// CountByTimeRange 根据时间范围统计历史操作记录数量
	CountByTimeRange(ctx context.Context, beginTime, endTime int64) (int64, error)
}

// BasicAlarmRepository 基础告警仓储接口
type BasicAlarmRepository interface {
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
}
