package datasource

import (
	"fmt"
	"git.utapp.cn/das-go/internal/pkg/options"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/db"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormloggerx"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/spf13/viper"
	"gorm.io/gorm"
	"sync"
)

var (
	dataSources map[string]*options.MySQLOptions
	dbInstances map[string]*gorm.DB
	initOnce    sync.Once
	mutex       sync.RWMutex
)

// InitDataSource 初始化数据源配置并创建数据库连接
func InitDataSource() {
	initOnce.Do(func() {
		dataSources = make(map[string]*options.MySQLOptions)
		dbInstances = make(map[string]*gorm.DB)

		// 使用 viper 读取 redis 配置数组
		var databaseInstances []*options.MySQLOptions
		if err := viper.UnmarshalKey("datasource", &databaseInstances); err != nil {

		}

		// 如果没有配置实例，记录警告并返回
		if len(databaseInstances) == 0 {
			log.Warn("未配置Datasource实例")
		}
		for idx, opt := range databaseInstances {
			initSingleDataSource(idx, opt)
		}
		log.Infof("成功初始化 %d 个数据源", len(dataSources))
		for name, ds := range dataSources {
			log.Infof("  - 数据源 [%s]: database=%s, host=%s, type=%s",
				name, ds.Database, ds.Host, ds.DatabaseType)
		}
	})
}

// initSingleDataSource 初始化单个数据源
func initSingleDataSource(index int, opt *options.MySQLOptions) {
	log.Debugf("开始解析第 %d 个数据源配置", index+1)
	// 构建 MySQLOptions
	opts := &options.MySQLOptions{
		Database:              opt.Database,
		Host:                  opt.Host,
		Username:              opt.Username,
		Password:              opt.Password,
		MaxIdleConnections:    opt.MaxIdleConnections,
		MaxConnectionLifeTime: opt.MaxConnectionLifeTime,
		MaxOpenConnections:    opt.MaxOpenConnections,
		LogLevel:              opt.LogLevel,
		DatabaseType:          opt.DatabaseType,
	}

	// 打印配置摘要
	log.Debugf("   ✓ 配置解析完成:")
	log.Debugf("     - Name: %s", opt.Name)
	log.Debugf("     - Database: %s", opts.Database)
	log.Debugf("     - Host: %s", opts.Host)
	log.Debugf("     - Type: %s", opts.DatabaseType)
	log.Debugf("     - Connections: idle=%d, open=%d", opts.MaxIdleConnections, opts.MaxOpenConnections)

	// 保存到全局映射
	dataSources[opt.Name] = opts

	// 创建数据库连接
	if err := createDBInstance(opt.Name, opts); err != nil {
		log.Panicf("创建数据源 [%s] 连接失败: %v", opt.Name, err)
	}

	log.Infof("✓ 数据源 [%s] 初始化完成", opt.Name)
}

// createDBInstance 创建数据库实例
func createDBInstance(name string, opts *options.MySQLOptions) error {
	log.Debugf("正在创建数据源 [%s] 的数据库连接...", name)

	dbOptions := &db.Options{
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

	dbIns, err := db.New(dbOptions)
	if err != nil {
		return fmt.Errorf("连接数据库失败: %w", err)
	}

	mutex.Lock()
	dbInstances[name] = dbIns
	mutex.Unlock()

	log.Infof("数据源 [%s] 连接成功: %s/%s", name, opts.Host, opts.Database)
	return nil
}

// GetDBInstance 获取指定名称的数据库实例
func GetDBInstance(name string) (*gorm.DB, bool) {
	mutex.RLock()
	defer mutex.RUnlock()

	dbIns, ok := dbInstances[name]
	return dbIns, ok
}

// GetAllDBInstances 获取所有数据库实例
func GetAllDBInstances() map[string]*gorm.DB {
	mutex.RLock()
	defer mutex.RUnlock()

	result := make(map[string]*gorm.DB)
	for k, v := range dbInstances {
		result[k] = v
	}

	return result
}

// CloseAll 关闭所有数据库连接
func CloseAll() error {
	mutex.Lock()
	defer mutex.Unlock()

	var lastErr error
	for name, dbIns := range dbInstances {
		sqlDB, err := dbIns.DB()
		if err != nil {
			log.Errorf("关闭数据源 [%s] 失败: %v", name, err)
			lastErr = err
			continue
		}

		if err := sqlDB.Close(); err != nil {
			log.Errorf("关闭数据源 [%s] 连接池失败: %v", name, err)
			lastErr = err
		} else {
			log.Infof("数据源 [%s] 已关闭", name)
		}
	}

	dbInstances = make(map[string]*gorm.DB)
	return lastErr
}
