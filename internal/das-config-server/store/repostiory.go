package store

import (
	"context"

	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/basicAlarm"
	"git.utapp.cn/das-go/internal/das-config-server/api/electricity_user"
	"git.utapp.cn/das-go/internal/das-config-server/api/equipment"
	"git.utapp.cn/das-go/internal/das-config-server/api/feeder"
	"git.utapp.cn/das-go/internal/das-config-server/api/radio_area"
	"git.utapp.cn/das-go/internal/das-config-server/api/region"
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
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseradioarea"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseradioareatype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseregion"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasestation"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasesubregion"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tcalculation"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tcalculationycalarm"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tcalculationyxalarm"
	"github.com/gin-gonic/gin"
)

// 设备表访问接口
type EquipmentRepository interface {
	PageOne(ctx context.Context, filter *api.EquipmentReq) ([]*api.EquipmentVO, int64, error)
	PageSecond(ctx *gin.Context, filter *api.EquipmentReq) ([]*api.EquipmentVO, int64, error)
	Delete(c *gin.Context, mrid string) (bool, error)
	BatchDelete(c *gin.Context, mrids []string) (bool, error)
	Add(c *gin.Context, t *tbaseequipment.TBaseEquipment) (bool, error)
	UpdateEquipment(c *gin.Context, t *tbaseequipment.TBaseEquipment) (bool, error)
	GetById(c *gin.Context, mrid string) (*tbaseequipment.TBaseEquipment, error)
	GetOneByDTO(c *gin.Context, dto equipment.EquipmentQueryOneDTO) (*tbaseequipment.TBaseEquipment, error)
	GetListByDTO(c *gin.Context, dto equipment.EquipmentQueryOneDTO) ([]*tbaseequipment.TBaseEquipment, error)
	GetEquipmentAndTypeList(c *gin.Context, mrid string) ([]*electricity_user.NewEnergyInfo, error)
}

type EquipmentTypeRepository interface {
	GetEquipmentTypeIds(ctx context.Context, equipmentClass int) ([]*tbaseequipmenttype.TBaseEquipmentType, error)
}

type EquipmentSmallTypeRepository interface {
	GetEquipmentSmallTypeIdsByAliasName(ctx context.Context, aliasName []string) ([]*tbaseequipmentsmalltype.TBaseEquipmentSmalltype, error)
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
}

type RegionRepository interface {
	Add(c *gin.Context, t *tbaseregion.TBaseRegion) (bool, error)
	Update(c *gin.Context, t *tbaseregion.TBaseRegion) (bool, error)
	Delete(c *gin.Context, mrid string) (bool, error)
	BatchDelete(c *gin.Context, mrids []string) (bool, error)
	List(c *gin.Context, name string, aliasName string) ([]*tbaseregion.TBaseRegion, error)
	Page(c *gin.Context, dto region.RegionPageQueryDTO) ([]*tbaseregion.TBaseRegion, int64, error)
	ListRegion(c *gin.Context, dto region.RegionPageQueryDTO) ([]*tbaseregion.TBaseRegion, error)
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
}

type RadioAreaTypeRepository interface {
	ListAll(c *gin.Context) ([]*tbaseradioareatype.TBaseRadioAreaType, error)
	FindById(c *gin.Context, id int64) (*tbaseradioareatype.TBaseRadioAreaType, error)
}

type CalculationRepository interface {
	GetByMrids(set []string) ([]*tcalculation.TCalculation, error)
	SaveOrUpdateBatch(list []*tcalculation.TCalculation) (bool, error)
}

type CalculationYcAlarmRepository interface {
	SaveOrUpdateBatch(list []*tcalculationycalarm.TCalculationYcAlarm) (bool, error)
}

type CalculationYxAlarmRepository interface {
	SaveOrUpdateBatch(list []*tcalculationyxalarm.TCalculationYxAlarm) (bool, error)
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
}

type ElectricityUserTypeRepository interface {
	ListAll(c *gin.Context) ([]*tbaseelectricityusertype.TBaseElectricityUserType, error)
}

// -----原告警服务相关----------
type BasicAlarmRepository interface {
	Add(c *gin.Context, t *t_basic_alarm.TBasicAlarm) (bool, error)
	Update(c *gin.Context, t *t_basic_alarm.TBasicAlarm) (bool, error)
	Delete(c *gin.Context, mrid string) (bool, error)
	BatchDelete(c *gin.Context, mrids []string) (bool, error)
	List(c *gin.Context, name string, aliasName string) ([]*t_basic_alarm.TBasicAlarm, error)
	Page(c *gin.Context, req basicAlarm.BasicAlarmReqPage) ([]*t_basic_alarm.TBasicAlarm, int64, error)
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
