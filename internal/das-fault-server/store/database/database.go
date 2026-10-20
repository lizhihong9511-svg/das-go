package database

import (
	"sync"

	"git.utapp.cn/das-go/internal/das-fault-server/store"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"gorm.io/gorm"
)

// 定义一个存储层的实现 使用的是关系型数据库
type datastore struct {
	db *gorm.DB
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
		db, err := datasource.GetDataSourceManager().GetInstance("fault")
		if err != nil {
			panic("fault db instance not found")
		}
		migrateErr := migrateDatabase(db)
		if migrateErr != nil {
			log.Errorf("数据库自动迁移错误: %v", migrateErr)
		}
		rdsFactory = &datastore{db}
	})
	return rdsFactory, nil
}

// WithTransaction 封装带事务的操作
func (ds *datastore) WithTransaction(fn func(store.Factory) error) error {
	return ds.db.Transaction(func(tx *gorm.DB) error {
		txDatastore := &datastore{db: tx}
		return fn(txDatastore)
	})
}

func (ds *datastore) OperationRepository() store.OperationRepository {
	return NewOperationRepository(ds)
}

func (ds *datastore) FaultRecoveryRecordRepository() store.FaultRecoveryRecordRepository {
	return NewFaultRecoveryRecordRepository(ds)
}

func (ds *datastore) FaultSimulationRecordRepository() store.FaultSimulationRecordRepository {
	return NewFaultSimulationRecordRepository(ds)
}

func (ds *datastore) FaultConfigRepository() store.FaultConfigRepository {
	return NewFaultConfigRepository(ds)
}

func (ds *datastore) LoadStatisticsStatusRepository() store.LoadStatisticsStatusRepository {
	return NewLoadStatisticsStatusRepository(ds)
}

func (ds *datastore) LoadStatisticsRepository() store.LoadStatisticsRepository {
	return NewLoadStatisticsRepository(ds)
}

func (ds *datastore) TransferLinePriorityRepository() store.TransferLinePriorityRepository {
	return NewTransferLinePriorityRepository(ds)
}

func (ds *datastore) SectionRecordRepository() store.SectionRecordRepository {
	return NewSectionRecordRepository(ds)
}

func (ds *datastore) SectionDataRepository() store.SectionDataRepository {
	return NewSectionDataRepository(ds)
}

func (ds *datastore) SectionYcDataRepository() store.SectionYcDataRepository {
	return NewSectionYcDataRepository(ds)
}

func (ds *datastore) SectionYxDataRepository() store.SectionYxDataRepository {
	return NewSectionYxDataRepository(ds)
}

func (ds *datastore) SectionDeviceHangTagRepository() store.SectionDeviceHangTagRepository {
	return NewSectionDeviceHangTagRepository(ds)
}

func (ds *datastore) SectionRemoteCtlRepository() store.SectionRemoteCtlRepository {
	return NewSectionRemoteCtlRepository(ds)
}
