// @File service.go
// @Description 定义服务层接口
// @Author  wuhanqin
// @Create  2023/2/11 18:15

package service

import (
	"sync"

	"git.utapp.cn/das-go/internal/das-config-server/service/acq"
	"git.utapp.cn/das-go/internal/das-config-server/service/baseType"
	"git.utapp.cn/das-go/internal/das-config-server/service/common_config"
	"git.utapp.cn/das-go/internal/das-config-server/service/dataquery"
	"git.utapp.cn/das-go/internal/das-config-server/service/scada"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/das-config-server/store/database"
	"git.utapp.cn/das-go/internal/das-config-server/store/database_acq"
	"git.utapp.cn/das-go/internal/das-config-server/store/rocketmqclient"
)

type service struct {
	store    store.Factory
	acqStore store.AcqFactory
	mqClient *rocketmqclient.Client // 消息队列客户端
	// 需要的依赖可以继续添加
	// ...
}

func NewService() *service {
	storeIns, _ := database.GetRDSFactory()
	acqStoreIns, _ := database_acq.GetRDSFactory()
	mq, _ := rocketmqclient.GetClientIns(nil)
	return &service{
		store:    storeIns,
		acqStore: acqStoreIns,
		mqClient: mq,
	}
}
func (service *service) Store() store.Factory {
	return service.store
}
func (service *service) AcqStore() store.AcqFactory {
	return service.acqStore
}

func (service *service) EquipmentService() srv_interface.EquipmentService {
	return newEquipmentService(service)
}
func (service *service) QueryEquipmentService() srv_interface.QueryEquipmentService {
	return newQueryEquipmentService(service)
}

func (service *service) EquipmentTypeService() srv_interface.EquipmentTypeService {
	return baseType.NewEquipmentTypeService(service)
}

func (service *service) StationService() srv_interface.StationService {
	return newStationService(service)
}

func (service *service) RegionService() srv_interface.RegionService {
	return newRegionService(service)
}

func (service *service) SubregionService() srv_interface.SubregionService {
	return newSubregionService(service)
}

func (service *service) FeederService() srv_interface.FeederService {
	return newFeederService(service)
}

var (
	blackStartOnce sync.Once
	blackStartIns  srv_interface.BlackStartService
	blackStartErr  error

	autoBalanceOnce sync.Once
	autoBalanceIns  srv_interface.AutoBalanceService
)

// BlackStartService 黑启动服务采用单例+错误返回：
// 与 AutoBalanceService 保持一致的初始化校验语义，避免依赖初始化失败时仍然返回半成品实例，
// 调用方在依赖不可用时可直接降级或选择 panic，而非流程跑到一半再 nil 解引用。
func (service *service) BlackStartService() (srv_interface.BlackStartService, error) {
	blackStartOnce.Do(func() {
		blackStartIns, blackStartErr = newBlackStartService(service)
	})
	// 如果 Once 已执行但实例仍为 nil（之前初始化失败），尝试重新创建
	if blackStartIns == nil {
		blackStartIns, blackStartErr = newBlackStartService(service)
	}
	if blackStartErr != nil {
		return nil, blackStartErr
	}
	return blackStartIns, nil
}

func (service *service) AutoBalanceService() (srv_interface.AutoBalanceService, error) {
	var initErr error
	autoBalanceOnce.Do(func() {
		autoBalanceIns, initErr = newAutoBalanceService(service)
	})
	// 如果 Once 已执行但实例仍为 nil（之前初始化失败），尝试重新创建
	if autoBalanceIns == nil {
		autoBalanceIns, initErr = newAutoBalanceService(service)
	}
	if initErr != nil {
		return nil, initErr
	}
	return autoBalanceIns, nil
}
func (service *service) IotLedgerService() srv_interface.IotLedgerService {
	return newIotLedgerService(service)
}
func (service *service) MicrogridConfigService() srv_interface.MicrogridConfigService {
	return newMicrogridConfigService(service)
}
func (service *service) GraphConfigService() srv_interface.GraphConfigService {
	return newGraphConfigService(service)
}

func (service *service) RadioAreaService() srv_interface.RadioAreaService {
	return newRadioAreaService(service)
}

func (service *service) CalculationYcAlarmService() srv_interface.CalculationYcAlarmService {
	return scada.NewCalculationYcAlarmService(service)
}

func (service *service) CalculationYxAlarmService() srv_interface.CalculationYxAlarmService {
	return scada.NewCalculationYxAlarmService(service)
}

func (service *service) ElectricityUserService() srv_interface.ElectricityUserService {
	return newElectricityUserService(service)
}

func (service *service) EquipmentSmallTypeService() srv_interface.EquipmentSmallTypeService {
	return baseType.NewEquipmentSmallTypeService(service)
}

func (service *service) PowerAreaService() srv_interface.PowerAreaService {
	return newPowerAreaService(service)
}

/**------------------------SCADA相关-------------------------------*/

func (service *service) ScadaYcTypeService() srv_interface.ScadaYcTypeService {
	return scada.NewScadaYcTypeService(service)
}

func (service *service) ScadaYxTypeService() srv_interface.ScadaYxTypeService {
	return scada.NewScadaYxTypeService(service)
}

func (service *service) ScadaYkTypeService() srv_interface.ScadaYkTypeService {
	return scada.NewScadaYkTypeService(service)
}
func (service *service) ScadaYcGlossaryService() srv_interface.ScadaYcGlossaryService {
	return scada.NewScadaYcGlossaryService(service)
}

func (service *service) ScadaYxGlossaryService() srv_interface.ScadaYxGlossaryService {
	return scada.NewScadaYxGlossaryService(service)
}

func (service *service) ScadaYkGlossaryService() srv_interface.ScadaYkGlossaryService {
	return scada.NewScadaYkGlossaryService(service)
}

func (service *service) ScadaYxService() srv_interface.ScadaYxService {
	return scada.NewScadaYxService(service)
}
func (service *service) ScadaYxAlarmService() srv_interface.ScadaYxAlarmService {
	return scada.NewScadaYxAlarmService(service)
}

func (service *service) ScadaYcAlarmService() srv_interface.ScadaYcAlarmService {
	return scada.NewScadaYcAlarmService(service)
}

func (service *service) ScadaYcService() srv_interface.ScadaYcService {
	return scada.NewScadaYcService(service)
}
func (service *service) ScadaSetService() srv_interface.ScadaSetService {
	return scada.NewScadaSetService(service)
}
func (service *service) ScadaDdService() srv_interface.ScadaDdService {
	return scada.NewScadaDdService(service)
}

func (service *service) CalculationService() srv_interface.CalculationService {
	return scada.NewCalculationService(service)
}

func (service *service) ScadaYkService() srv_interface.ScadaYkService {
	return scada.NewScadaYkService(service)
}

func (service *service) BaseScadaService() srv_interface.BaseScadaService {
	return scada.NewBaseScadaService(service)
}
func (service *service) SubregionTypeService() srv_interface.SubregionTypeService {
	return baseType.NewSubregionTypeService(service)
}
func (service *service) StationTypeService() srv_interface.StationTypeService {
	return baseType.NewStationTypeService(service)
}

func (service *service) FeederTypeService() srv_interface.FeederTypeService {
	return baseType.NewFeederTypeService(service)
}
func (service *service) RadioAreaTypeService() srv_interface.RadioAreaTypeService {
	return baseType.NewRadioAreaTypeService(service)
}

func (service *service) ElectricityUserTypeService() srv_interface.ElectricityUserTypeService {
	return baseType.NewElectricityUserTypeService(service)
}

func (service *service) PowerAreaTypeService() srv_interface.PowerAreaTypeService {
	return baseType.NewPowerAreaTypeService(service)
}

/*------------------------公共配置相关-------------------------------*/

func (service *service) EquipmentClassService() srv_interface.EquipmentClassService {
	return baseType.NewEquipmentClassService(service)
}

func (service *service) AlarmLevelConfigService() srv_interface.AlarmLevelConfigService {
	return common_config.NewAlarmLevelConfigService(service)
}

func (service *service) AlarmTypeConfigService() srv_interface.AlarmTypeConfigService {
	return common_config.NewAlarmTypeConfigService(service)
}

func (service *service) AlarmCategoryConfigService() srv_interface.AlarmCategoryConfigService {
	return common_config.NewAlarmCategoryConfigService(service)
}
func (service *service) SysSettingConfigService() srv_interface.SysSettingConfigService {
	return common_config.NewSysSettingConfigService(service)
}
func (service *service) MapInfoService() srv_interface.MapInfoService {
	return common_config.NewMapInfoService(service)
}
func (service *service) MridTypeService() srv_interface.MridTypeService {
	return common_config.NewMridTypeService(service)
}
func (service *service) SysTableConfigService() srv_interface.SysTableConfigService {
	return common_config.NewSysTableConfigService(service)
}
func (service *service) VoltageLevelService() srv_interface.VoltageLevelService {
	return common_config.NewVoltageLevelService(service)
}
func (service *service) VoltageBaseService() srv_interface.VoltageBaseService {
	return common_config.NewVoltageBaseService(service)
}

func (service *service) BuiltInService() srv_interface.BuiltInService {
	return common_config.NewBuiltInService(service)
}

func (service *service) RoleSubregionService() srv_interface.RoleSubregionService {
	return common_config.NewRoleSubregionService(service)
}

func (service *service) HistoryAlarmService() srv_interface.HistoryAlarmService {
	return newHistoryAlarmService(service)
}

func (service *service) RingAlarmService() srv_interface.RingAlarmService {
	return newRingAlarmService(service)
}

func (service *service) IntelligentAlarmRuleService() srv_interface.IntelligentAlarmRuleService {
	return newIntelligentAlarmRuleService(service)
}

func (service *service) StatisticAlarmService() srv_interface.StatisticAlarmService {
	return newStatisticAlarmService(service)
}

func (service *service) AlarmStatisticVOService() srv_interface.AlarmStatisticVOService {
	return newAlarmStatisticVOService(service)
}

func (service *service) EquipmentInfoApi() srv_interface.EquipmentInfoApi {
	return NewEquipmentInfoApiService(service)
}

func (service *service) FrequentAlarmService() srv_interface.FrequentAlarmService {
	return newFrequentAlarmService(service)
}

func (service *service) RadioAreaErrorService() srv_interface.RadioAreaErrorService {
	return NewRadioAreaErrorService(service)
}

func (service *service) MessageHistoryService() srv_interface.MessageHistoryService {
	return NewMessageHistoryService(service)
}

func (service *service) HistoryOperateService() srv_interface.HistoryOperateService {
	return NewHistoryOperateService(service)
}

// UnifiedHistoryService 统一历史（SOE）聚合查询服务。
//
// 三源依赖（告警 / 操作 / 故障）都在此装配：
//   - 告警、操作：DB 直查（historyAlarmService / historyOperateService）
//   - 故障：HTTP 调 das-fault-server（httpclient.NewFaultClient）
func (service *service) UnifiedHistoryService() srv_interface.UnifiedHistoryService {
	return newUnifiedHistoryService(service)
}

func (service *service) BasicAlarmService() srv_interface.BasicAlarmService {
	return NewBasicAlarmService(service)
}

func (service *service) CacheService() srv_interface.CacheService {
	return NewCacheService(service)
}
func (service *service) ConfigVersionDb0Service() srv_interface.ConfigVersionDb0Service {
	return NewConfigVersionDb0Service(service)
}
func (service *service) BaseTagService() srv_interface.BaseTagService {
	return newBaseTagService(service)
}

// ------------------------数据查询相关-------------------------------
func (service *service) DataQueryService() srv_interface.DataQueryService {
	return dataquery.NewDataQueryService(service)
}

/*--------------------acq服务相关---------------------------------*/

func (service *service) AcqService() srv_interface.AcqService {
	return acq.NewAcqService(service)
}

func (service *service) AlarmService() srv_interface.AlarmService {
	return NewAlarmService(service)
}
