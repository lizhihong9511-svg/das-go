// @File service.go
// @Description 定义服务层接口
// @Author  wuhanqin
// @Create  2023/2/11 18:15

package service

import (
	"git.utapp.cn/das-go/internal/das-config-server/service/baseType"
	"git.utapp.cn/das-go/internal/das-config-server/service/scada"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/das-config-server/store/database"
	"git.utapp.cn/das-go/internal/das-config-server/store/rocketmqclient"
)

type Service struct {
	store    store.Factory
	mqClient *rocketmqclient.Client // 消息队列客户端
	// 需要的依赖可以继续添加
	// ...
}

func NewService() *Service {
	storeIns, _ := database.GetRDSFactory(nil)
	mq, _ := rocketmqclient.GetClientIns(nil)
	return &Service{
		store:    storeIns,
		mqClient: mq,
	}
}

func (service *Service) EquipmentService() EquipmentService {
	return newEquipmentService(service.store.EquipmentRepository(), service.store.EquipmentTypeRepository())
}

func (service *Service) EquipmentTypeService() EquipmentTypeService {
	return newEquipmentTypeService(service.store.EquipmentTypeRepository())
}

func (service *Service) StationService() StationService {
	return newStationService(service.store.StationRepository())
}

func (service *Service) RegionService() RegionService {
	return newRegionService(service.store.RegionRepository())
}

func (service *Service) SubregionService() SubregionService {
	return newSubregionService(service.store.SubregionRepository(), service.store.StationRepository(), service.store.FeederRepository(), service.store.RadioAreaRepository())
}

func (service *Service) FeederService() FeederService {
	return newFeederService(service.store.FeederRepository())
}

func (service *Service) RadioAreaService() RadioAreaService {
	return newRadioAreaService(service.store.RadioAreaRepository(), service.store.RadioAreaTypeRepository(), service.store.StationRepository(), service.store.EquipmentRepository())
}

func (service *Service) CalculationService() CalculationService {
	return newCalculationService(service.store.CalculationRepository())
}

func (service *Service) CalculationYcAlarmService() CalculationYcAlarmService {
	return newCalculationYcAlarmService(service.store.CalculationYcAlarmRepository())
}

func (service *Service) CalculationYxAlarmService() CalculationYxAlarmService {
	return newCalculationYxAlarmService(service.store.CalculationYxAlarmRepository())
}

func (service *Service) ElectricityUserService() ElectricityUserService {
	return newElectricityUserService(service.store.ElectricityUserRepository(), service.store.ElectricityUserTypeRepository(), service.store.EquipmentRepository(),
		service.store.RadioAreaRepository(), service.store.EquipmentSmallTypeRepository())
}

func (service *Service) EquipmentSmallTypeService() EquipmentSmallTypeService {
	return newEquipmentSmallTypeService(service.store.EquipmentSmallTypeRepository())
}

func (service *Service) PowerAreaService() PowerAreaService {
	return newPowerAreaService(service.store.PowerAreaRepository())
}

func (service *Service) ScadaYcTypeService() scada.ScadaYcTypeService {
	return scada.NewScadaYcTypeService(service.store.ScadaYcTypeRepository(), service.ScadaYcGlossaryService())
}

func (service *Service) ScadaYxTypeService() scada.ScadaYxTypeService {
	return scada.NewScadaYxTypeService(service.store.ScadaYxTypeRepository(), service.ScadaYxGlossaryService())
}
func (service *Service) ScadaYkTypeService() scada.ScadaYkTypeService {
	return scada.NewScadaYkTypeService(service.store.ScadaYkTypeRepository(), service.ScadaYkGlossaryService())
}

func (service *Service) ScadaYcGlossaryService() scada.ScadaYcGlossaryService {
	return scada.NewScadaYcGlossaryService(service.store.ScadaYcGlossaryRepository())
}
func (service *Service) ScadaYxGlossaryService() scada.ScadaYxGlossaryService {
	return scada.NewScadaYxGlossaryService(service.store.ScadaYxGlossaryRepository())
}

func (service *Service) ScadaYkGlossaryService() scada.ScadaYkGlossaryService {
	return scada.NewScadaYkGlossaryService(service.store.ScadaYkGlossaryRepository())
}

func (service *Service) SubregionTypeService() baseType.SubregionTypeService {
	return baseType.NewSubregionTypeService(service.store.SubregionTypeRepository())
}
func (service *Service) StationTypeService() baseType.StationTypeService {
	return baseType.NewStationTypeService(service.store.StationTypeRepository())
}
func (service *Service) FeederTypeService() baseType.FeederTypeService {
	return baseType.NewFeederTypeService(service.store.FeederTypeRepository())
}

func (service *Service) RadioAreaTypeService() baseType.RadioAreaTypeService {
	return baseType.NewRadioAreaTypeService(service.store.RadioAreaTypeRepository())
}
func (service *Service) ElectricityUserTypeService() baseType.ElectricityUserTypeService {
	return baseType.NewElectricityUserTypeService(service.store.ElectricityUserTypeRepository())
}

func (service *Service) PowerAreaTypeService() baseType.PowerAreaTypeService {
	return baseType.NewPowerAreaTypeService(service.store.PowerAreaTypeRepository())
}

func (service *Service) BasicAlarmService() BasicAlarmService {
	return newBasicAlarmService(service.store.BasicAlarmRepository())
}

func (service *Service) HistoryAlarmService() HistoryAlarmService {
	return newHistoryAlarmService(service.store.HistoryAlarmRepository())
}

func (service *Service) RingAlarmService() RingAlarmService {
	return newRingAlarmService(service.store.RingAlarmRepository(), service.StationService())
}

func (service *Service) IntelligentAlarmRuleService() IntelligentAlarmRuleService {
	return newIntelligentAlarmRuleService(service.store.IntelligentAlarmRuleRepository())
}

func (service *Service) StatisticAlarmService() StatisticAlarmService {
	return newStatisticAlarmService(service.EquipmentService(), service.RegionService(), service.EquipmentSmallTypeService(), service.HistoryAlarmService())
}
