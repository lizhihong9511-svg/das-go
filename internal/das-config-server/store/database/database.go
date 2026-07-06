package database

import (
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/das-go/internal/pkg/options"
	"gorm.io/gorm"
	"sync"

	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
)

// 定义一个存储层的实现 使用的是关系型数据库
type datastore struct {
	name string
	conf *options.MySQLOptions
	db   *gorm.DB
	// 这里可以包含多rdb数据库实例
}

func (ds *datastore) Close() error {
	dbIns, err := ds.db.DB()
	if err != nil {
		return errors.Wrap(err, "get gorm db instance failed")
	}

	return dbIns.Close()
}

func (ds *datastore) GetGORMDB() *gorm.DB {
	return ds.db
}

var (
	// 数据库实例(单例)
	rdsFactory store.Factory
	once       sync.Once
)

// GetRDSFactory 创建关系型数据库实例(单例)
func GetRDSFactory() (store.Factory, error) {
	once.Do(func() {
		db, err := datasource.GetDataSourceManager().GetInstance("config")
		if err != nil {
			panic("config db instance not found")
		}
		conf, _ := datasource.GetDataSourceManager().GetDataSourceConfig("config")
		rdsFactory = &datastore{"config", conf, db}
	})
	return rdsFactory, nil
}
func (ds *datastore) AutoMigrate() error {
	if ds.conf != nil && ds.conf.AutoMigrate {
		return migrateDatabase(ds.db)
	}
	return nil
}

// WithTransaction 封装带事务的操作
func (ds *datastore) WithTransaction(fn func(store.Factory) error) error {
	return ds.db.Transaction(func(tx *gorm.DB) error {
		txDatastore := &datastore{db: tx}
		return fn(txDatastore)
	})
}

func (ds *datastore) EquipmentRepository() store.EquipmentRepository {
	return NewEquipmentRepository(ds)
}
func (ds *datastore) VoltageBaseRepository() store.VoltageBaseRepository {
	return NewVoltageBaseRepository(ds)
}

func (ds *datastore) VoltageLevelRepository() store.VoltageLevelRepository {
	return NewVoltageLevelRepository(ds)
}

func (ds *datastore) EquipmentTypeRepository() store.EquipmentTypeRepository {
	return NewEquipmentTypeRepository(ds)
}
func (ds *datastore) EquipmentSmallTypeRepository() store.EquipmentSmallTypeRepository {
	return NewEquipmentSmallTypeRepository(ds)
}
func (ds *datastore) StationRepository() store.StationRepository {
	return NewStationRepository(ds)
}

func (ds *datastore) RegionRepository() store.RegionRepository {
	return NewRegionRepository(ds)
}

func (ds *datastore) SubregionRepository() store.SubregionRepository {
	return NewSubregionRepository(ds)
}

func (ds *datastore) FeederRepository() store.FeederRepository {
	return NewFeederRepository(ds)
}

func (ds *datastore) RadioAreaRepository() store.RadioAreaRepository {
	return NewRadioAreaRepository(ds)
}

func (ds *datastore) RadioAreaTypeRepository() store.RadioAreaTypeRepository {
	return NewRadioAreaTypeRepository(ds)
}
func (ds *datastore) PowerAreaTypeRepository() store.PowerAreaTypeRepository {
	return NewPowerAreaTypeRepository(ds)
}

func (ds *datastore) CalculationRepository() store.CalculationRepository {
	return NewCalculationRepository(ds)
}
func (ds *datastore) YcRepository() store.YcRepository {
	return NewYcRepository(ds)
}
func (ds *datastore) StatisticsCfgRepository() store.StatisticsCfgRepository {
	return NewStatisticsCfgRepository(ds)
}
func (ds *datastore) CalculationYcAlarmRepository() store.CalculationYcAlarmRepository {
	return NewCalculationYcAlarmRepository(ds)
}

func (ds *datastore) CalculationYxAlarmRepository() store.CalculationYxAlarmRepository {
	return NewCalculationYxAlarmRepository(ds)
}

func (ds *datastore) ElectricityUserRepository() store.ElectricityUserRepository {
	return NewElectricityUserRepository(ds)
}

func (ds *datastore) ElectricityUserTypeRepository() store.ElectricityUserTypeRepository {
	return NewElectricityUserTypeRepository(ds)
}

func (ds *datastore) PowerAreaRepository() store.PowerAreaRepository {
	return NewPowerAreaRepository(ds)
}

func (ds *datastore) ScadaYcTypeRepository() store.ScadaYcTypeRepository {
	return NewScadaYcTypeRepository(ds)
}

func (ds *datastore) ScadaYxTypeRepository() store.ScadaYxTypeRepository {
	return NewScadaYxTypeRepository(ds)
}
func (ds *datastore) ScadaYkTypeRepository() store.ScadaYkTypeRepository {
	return NewScadaYkTypeRepository(ds)
}
func (ds *datastore) ScadaYkGlossaryRepository() store.ScadaYkGlossaryRepository {
	return NewScadaYkGlossaryRepository(ds)
}

func (ds *datastore) ScadaYcGlossaryRepository() store.ScadaYcGlossaryRepository {
	return NewScadaYcGlossaryRepository(ds)
}

func (ds *datastore) ScadaYxGlossaryRepository() store.ScadaYxGlossaryRepository {
	return NewScadaYxGlossaryRepository(ds)
}
func (ds *datastore) ScadaDdRepository() store.ScadaDdRepository {
	return NewScadaDdRepository(ds)
}

func (ds *datastore) SubregionTypeRepository() store.SubregionTypeRepository {
	return NewSubregionTypeRepository(ds)
}

func (ds *datastore) StationTypeRepository() store.StationTypeRepository {
	return NewStationTypeRepository(ds)
}
func (ds *datastore) FeederTypeRepository() store.FeederTypeRepository {
	return NewFeederTypeRepository(ds)
}

func (ds *datastore) EquipmentClassRepository() store.EquipmentClassRepository {
	return NewEquipmentClassRepository(ds)
}

/*--------------------------公共配置相关---------------------------*/

func (ds *datastore) AlarmLevelConfigRepository() store.AlarmLevelConfigRepository {
	return NewAlarmLevelConfigRepository(ds)
}

func (ds *datastore) AlarmCategoryConfigRepository() store.AlarmCategoryConfigRepository {
	return NewAlarmCategoryConfigRepository(ds)
}
func (ds *datastore) MridTypeRepository() store.MridTypeRepository {
	return NewMridTypeRepository(ds)
}
func (ds *datastore) AlarmTypeConfigRepository() store.AlarmTypeConfigRepository {
	return NewAlarmTypeConfigRepository(ds)
}
func (ds *datastore) SysSettingConfigRepository() store.SysSettingConfigRepository {
	return NewSysSettingConfigRepository(ds)
}
func (ds *datastore) MapInfoRepository() store.MapInfoRepository {
	return NewMapInfoRepository(ds)
}

/*--------------------------SCADA相关---------------------------*/

func (ds *datastore) ScadaYxRepository() store.ScadaYxRepository {
	return NewScadaYxRepository(ds)
}
func (ds *datastore) ScadaYxAlarmRepository() store.ScadaYxAlarmRepository {
	return NewScadaYxAlarmRepository(ds)
}

func (ds *datastore) ScadaYcRepository() store.ScadaYcRepository {
	return NewScadaYcRepository(ds)
}

func (ds *datastore) ScadaYcAlarmRepository() store.ScadaYcAlarmRepository {
	return NewScadaYcAlarmRepository(ds)
}

func (ds *datastore) ScadaYkRepository() store.ScadaYkRepository {
	return NewScadaYkRepository(ds)
}
func (ds *datastore) ScadaSetRepository() store.ScadaSetRepository {
	return NewScadaSetRepository(ds)
}

func (ds *datastore) SysTableRepository() store.SysTableRepository {
	return NewSysTableRepository(ds)
}
func (ds *datastore) RoleSubregionRepository() store.RoleSubregionRepository {
	return NewRoleSubregionRepository(ds)
}

func (ds *datastore) BasicAlarmRepository() store.BasicAlarmRepository {
	return NewBasicAlarmRepository(ds)
}

func (ds *datastore) HistoryAlarmRepository() store.HistoryAlarmRepository {
	return NewHistoryAlarmRepository(ds)
}

func (ds *datastore) RingAlarmRepository() store.RingAlarmRepository {
	return NewRingAlarmRepository(ds)
}

func (ds *datastore) IntelligentAlarmRuleRepository() store.IntelligentAlarmRuleRepository {
	return NewIntelligentAlarmRuleRepository(ds)
}

func (ds *datastore) AlarmStatisticVORepository() store.AlarmStatisticVORepository {
	return NewAlarmStatisticVORepository(ds)
}

func (ds *datastore) FrequentAlarmRepository() store.FrequentAlarmRepository {
	return NewFrequentAlarmRepository(ds)
}

func (ds *datastore) RadioAreaErrorRepository() store.RadioAreaErrorRepository {
	return NewRadioAreaErrorRepository(ds)
}

func (ds *datastore) MessageHistoryRepository() store.MessageHistoryRepository {
	return NewMessageHistoryRepository(ds)
}

func (ds *datastore) HistoryOperateRepository() store.HistoryOperateRepository {
	return NewHistoryOperateRepository(ds)
}
