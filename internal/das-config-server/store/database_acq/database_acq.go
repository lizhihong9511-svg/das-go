package database_acq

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
	rdsFactory store.AcqFactory
	once       sync.Once
)

// GetRDSFactory 创建关系型数据库实例(单例)
func GetRDSFactory() (store.AcqFactory, error) {

	once.Do(func() {
		db, err := datasource.GetDataSourceManager().GetInstance("acq")
		if err != nil {
			panic("acq db instance not found")
		}
		conf, _ := datasource.GetDataSourceManager().GetDataSourceConfig("acq")
		rdsFactory = &datastore{"acq", conf, db}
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
func (ds *datastore) WithTransaction(fn func(factory store.AcqFactory) error) error {
	return ds.db.Transaction(func(tx *gorm.DB) error {
		txDatastore := &datastore{db: tx}
		return fn(txDatastore)
	})
}

func (ds *datastore) AcqYxRepository() store.AcqYxRepository {
	return NewAcqYxRepository(ds)
}
func (ds *datastore) AcqYcRepository() store.AcqYcRepository {
	return NewAcqYcRepository(ds)
}
func (ds *datastore) AcqYkRepository() store.AcqYkRepository {
	return NewAcqYkRepository(ds)
}

func (ds *datastore) AcqSetRepository() store.AcqSetRepository {
	return NewAcqSetRepository(ds)
}
func (ds *datastore) AcqDdRepository() store.AcqDdRepository {
	return NewAcqDdRepository(ds)
}
func (ds *datastore) AcqNodeRepository() store.AcqNodeRepository {
	return NewAcqNodeRepository(ds)
}
func (ds *datastore) AcqProtocolRepository() store.AcqProtocolRepository {
	return NewAcqProtocolRepository(ds)
}
func (ds *datastore) AcqCchRepository() store.AcqCchRepository {
	return NewAcqCchRepository(ds)
}

func (ds *datastore) AcqRtuRepository() store.AcqRtuRepository {
	return NewAcqRtuRepository(ds)
}

func (ds *datastore) AcqSysTableRepository() store.AcqSysTableRepository {
	return NewAcqSysTableRepository(ds)
}
func (ds *datastore) AcqTransmitRtuRepository() store.AcqTransmitRtuRepository {
	return NewAcqTransmitRtuRepository(ds)
}
func (ds *datastore) AcqTransmitCchRepository() store.AcqTransmitCchRepository {
	return NewAcqTransmitCchRepository(ds)
}

func (ds *datastore) AcqTransmitProtocolRepository() store.AcqTransmitProtocolRepository {
	return NewAcqTransmitProtocolRepository(ds)
}
func (ds *datastore) AcqTransmitYxRepository() store.AcqTransmitYxRepository {
	return NewAcqTransmitYxRepository(ds)
}
func (ds *datastore) AcqTransmitYcRepository() store.AcqTransmitYcRepository {
	return NewAcqTransmitYcRepository(ds)
}
func (ds *datastore) AcqTransmitYkRepository() store.AcqTransmitYkRepository {
	return NewAcqTransmitYKRepository(ds)
}
func (ds *datastore) AcqTransmitSetRepository() store.AcqTransmitSetRepository {
	return NewAcqTransmitSetRepository(ds)
}
func (ds *datastore) AcqTransmitDdRepository() store.AcqTransmitDdRepository {
	return NewAcqTransmitDdRepository(ds)
}
