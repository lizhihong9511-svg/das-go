package database

import (
	"fmt"
	"sync"

	"git.utapp.cn/das-go/internal/das-fault-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/db"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"gorm.io/gorm"

	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormloggerx"

	genericoptions "git.utapp.cn/das-go/internal/pkg/options"
)

// 定义一个存储层的实现 使用的是关系型数据库
type datastore struct {
	db          *gorm.DB
	redisClient *redis.Redis
	// 这里可以包含多rdb数据库实例
}

// SetRedisClient 设置Redis客户端
func (ds *datastore) SetRedisClient(client *redis.Redis) {
	ds.redisClient = client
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
		return nil, fmt.Errorf("failed to get database store factory")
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

		rdsFactory = &datastore{db: dbIns}
	})

	if rdsFactory == nil || err != nil {
		return nil, fmt.Errorf("failed to get database store factory, rdsFactory: %+v, error: %w", rdsFactory, err)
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

func (ds *datastore) OperationRepository() store.OperationRepository {
	return NewOperationRepository(ds)
}

func (ds *datastore) FaultRecoveryRecordRepository() store.FaultRecoveryRecordRepository {
	return NewFaultRecoveryRecordRepository(ds)
}

func (ds *datastore) FaultSimulationRecordRepository() store.FaultSimulationRecordRepository {
	return NewFaultSimulationRecordRepository(ds)
}

func (ds *datastore) BaseEquipmentRepository() store.BaseEquipmentRepository {
	return NewBaseEquipmentRepository(ds)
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
