package database

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/db"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"gorm.io/gorm"
	"sync"

	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormloggerx"

	genericoptions "git.utapp.cn/das-go/internal/pkg/options"
)

// 定义一个存储层的实现 使用的是关系型数据库
type datastore struct {
	db *gorm.DB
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
func GetRDSFactory(opts *genericoptions.MySQLOptions) (store.Factory, error) {
	if opts == nil && rdsFactory == nil {
		return nil, fmt.Errorf("failed to get database store fatory")
	}

	var err error
	var dbIns *gorm.DB
	once.Do(func() {
		options := &db.Options{
			DatabaseType:          opts.DatabaseType,
			Host:                  opts.Host,
			Username:              opts.Username,
			Password:              opts.Password,
			Database:              opts.Database,
			MaxIdleConnections:    opts.MaxIdleConnections,
			MaxOpenConnections:    opts.MaxOpenConnections,
			MaxConnectionLifeTime: opts.MaxConnectionLifeTime,
			LogLevel:              opts.LogLevel,
			Logger:                gormloggerx.New(opts.LogLevel),
		}
		dbIns, err = db.New(options)

		// uncomment the following line if you need auto migration the given models
		// not suggested in production environment.
		migrateErr := migrateDatabase(dbIns)
		if migrateErr != nil {
			log.Errorf("数据库自动迁移错误: %v", migrateErr)
		}

		rdsFactory = &datastore{dbIns}
	})

	if rdsFactory == nil || err != nil {
		return nil, fmt.Errorf("failed to get database store fatory, rdsFactory: %+v, error: %w", rdsFactory, err)
	}

	return rdsFactory, nil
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
