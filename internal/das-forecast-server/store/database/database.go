// @File database.go
// @Description forecast 数据库实现
// @Author  wuhanqin

package database

import (
	"sync"

	"git.utapp.cn/das-go/internal/das-forecast-server/store"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/das-go/internal/pkg/options"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"gorm.io/gorm"
)

// datastore 是 forecast 数据源对应的关系型数据库实现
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
	rdsFactory store.Factory
	once       sync.Once
)

// GetRDSFactory 创建关系型数据库实例(单例)
func GetRDSFactory() (store.Factory, error) {
	once.Do(func() {
		db, err := datasource.GetDataSourceManager().GetInstance("forecast")
		if err != nil {
			panic("forecast db instance not found")
		}
		conf, _ := datasource.GetDataSourceManager().GetDataSourceConfig("forecast")
		rdsFactory = &datastore{"forecast", conf, db}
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

// DeviceForecastRepository 返回预测任务仓储实例
func (ds *datastore) DeviceForecastRepository() store.DeviceForecastRepository {
	return NewDeviceForecastRepository(ds)
}