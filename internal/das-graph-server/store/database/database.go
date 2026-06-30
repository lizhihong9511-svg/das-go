package database

import (
	"git.utapp.cn/das-go/internal/das-graph-server/store"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"gorm.io/gorm"
	"sync"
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
func GetRDSFactory() (store.Factory, error) {
	once.Do(func() {
		db, err := datasource.GetDataSourceManager().GetInstance("graph")
		if err != nil {
			panic("graph db instance not found")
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

func (ds *datastore) TopoGraphRepository() store.TopoGraphRepository {
	return newTopoGraphRepository(ds)
}

func (ds *datastore) FileDirectoryRepository() store.FileDirectoryRepository {
	return newFileDirectoryRepository(ds)
}

func (ds *datastore) TopoFileRepository() store.TopoFileRepository {
	return newTopoFileRepository(ds)
}
