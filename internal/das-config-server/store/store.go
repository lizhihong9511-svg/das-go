package store

import (
	"gorm.io/gorm"
)

var client Factory

// Factory defines 定义仓库层接口
type Factory interface {
	Close() error
	AutoMigrate() error
	GetGORMDB() *gorm.DB
	WithTransaction(func(Factory) error) error
	EquipmentRepository() EquipmentRepository
	VoltageBaseRepository() VoltageBaseRepository
	VoltageLevelRepository() VoltageLevelRepository
	EquipmentTypeRepository() EquipmentTypeRepository
	StationRepository() StationRepository
	RegionRepository() RegionRepository
	SubregionRepository() SubregionRepository
	FeederRepository() FeederRepository
	RadioAreaRepository() RadioAreaRepository
	CalculationRepository() CalculationRepository
	StatisticsCfgRepository() StatisticsCfgRepository
	CalculationYcAlarmRepository() CalculationYcAlarmRepository
	YcRepository() YcRepository
	CalculationYxAlarmRepository() CalculationYxAlarmRepository
	ElectricityUserRepository() ElectricityUserRepository
	ElectricityUserTypeRepository() ElectricityUserTypeRepository
	EquipmentSmallTypeRepository() EquipmentSmallTypeRepository
	PowerAreaRepository() PowerAreaRepository
	ScadaYcTypeRepository() ScadaYcTypeRepository
	ScadaYxTypeRepository() ScadaYxTypeRepository
	ScadaYkTypeRepository() ScadaYkTypeRepository
	ScadaYcGlossaryRepository() ScadaYcGlossaryRepository
	ScadaYxGlossaryRepository() ScadaYxGlossaryRepository
	ScadaYkGlossaryRepository() ScadaYkGlossaryRepository
	SubregionTypeRepository() SubregionTypeRepository
	StationTypeRepository() StationTypeRepository
	FeederTypeRepository() FeederTypeRepository
	RadioAreaTypeRepository() RadioAreaTypeRepository
	PowerAreaTypeRepository() PowerAreaTypeRepository
	EquipmentClassRepository() EquipmentClassRepository
	AlarmLevelConfigRepository() AlarmLevelConfigRepository
	AlarmCategoryConfigRepository() AlarmCategoryConfigRepository
	MridTypeRepository() MridTypeRepository
	AlarmTypeConfigRepository() AlarmTypeConfigRepository
	SysSettingConfigRepository() SysSettingConfigRepository
	MapInfoRepository() MapInfoRepository

	ScadaYxRepository() ScadaYxRepository
	ScadaYxAlarmRepository() ScadaYxAlarmRepository
	ScadaYcRepository() ScadaYcRepository
	ScadaYcAlarmRepository() ScadaYcAlarmRepository
	ScadaYkRepository() ScadaYkRepository
	ScadaSetRepository() ScadaSetRepository
	ScadaDdRepository() ScadaDdRepository
	SysTableRepository() SysTableRepository

	RoleSubregionRepository() RoleSubregionRepository
	BasicAlarmRepository() BasicAlarmRepository
	HistoryAlarmRepository() HistoryAlarmRepository
	RingAlarmRepository() RingAlarmRepository
	IntelligentAlarmRuleRepository() IntelligentAlarmRuleRepository
	AlarmStatisticVORepository() AlarmStatisticVORepository
	FrequentAlarmRepository() FrequentAlarmRepository
	RadioAreaErrorRepository() RadioAreaErrorRepository
	MessageHistoryRepository() MessageHistoryRepository
	HistoryOperateRepository() HistoryOperateRepository
}

// Client 返回仓库层实例
func Client() Factory {
	return client
}

// SetClient 设置仓库层实例
func SetClient(factory Factory) {
	client = factory
}
