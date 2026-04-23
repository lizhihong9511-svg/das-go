package datasource

import (
	"fmt"
	"sync"
	"time"

	"git.utapp.cn/das-go/internal/pkg/options"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/db"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormloggerx"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/spf13/viper"
	"gorm.io/gorm"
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

		// 直接获取 datasource 配置
		dsConfig := viper.Get("datasource")
		if dsConfig == nil {
			log.Warn("未配置 datasource")
			return
		}

		log.Infof("datasource 配置类型: %T", dsConfig)

		// 判断是数组还是单个对象
		switch v := dsConfig.(type) {
		case []interface{}:
			// 数组格式
			log.Infof("检测到数组格式的 datasource，共 %d 个配置", len(v))
			for i, item := range v {
				if itemMap, ok := item.(map[string]interface{}); ok {
					initSingleDataSource(i, itemMap)
				} else {
					log.Errorf("第 %d 个配置项类型错误: %T", i+1, item)
				}
			}
		case map[string]interface{}:
			// 单个对象格式
			log.Info("检测到对象格式的 datasource")
			initSingleDataSource(0, v)
		default:
			log.Errorf("不支持的 datasource 类型: %T", v)
		}

		log.Infof("成功初始化 %d 个数据源", len(dataSources))
		for name, ds := range dataSources {
			log.Infof("  - 数据源 [%s]: database=%s, host=%s, type=%s",
				name, ds.Database, ds.Host, ds.DatabaseType)
		}
	})
}

// initSingleDataSource 初始化单个数据源
func initSingleDataSource(index int, configMap map[string]interface{}) {
	log.Debugf("开始解析第 %d 个数据源配置", index+1)

	// 辅助函数：安全获取字符串值
	getString := func(key string, required bool) string {
		if val, ok := configMap[key].(string); ok {
			return val
		}
		if required {
			log.Warnf("   必需字段 [%s] 未配置或类型错误", key)
		}
		return ""
	}

	// 辅助函数：安全获取整数值（支持 int 和 float64）
	getInt := func(key string, defaultValue int) int {
		if val, ok := configMap[key]; ok {
			switch v := val.(type) {
			case int:
				return v
			case float64:
				return int(v)
			}
		}
		return defaultValue
	}

	// 构建 MySQLOptions
	opts := &options.MySQLOptions{
		Database:           getString("database", true),
		Host:               getString("host", true),
		Username:           getString("username", false),
		Password:           getString("password", false),
		MaxIdleConnections: getInt("max-idle-connections", 100),
		MaxOpenConnections: getInt("max-open-connections", 100),
		LogLevel:           getInt("log-level", 4),
	}

	// 处理 database-type
	if dbType := getString("database-type", false); dbType != "" {
		opts.DatabaseType = db.DatabaseType(dbType)
	}

	// 处理 max-connection-life-time
	if connLifeTime := getString("max-connection-life-time", false); connLifeTime != "" {
		duration, err := time.ParseDuration(connLifeTime)
		if err != nil {
			log.Warnf("   MaxConnectionLifeTime 解析失败 '%s': %v，使用默认值 10s", connLifeTime, err)
			opts.MaxConnectionLifeTime = 10 * time.Second
		} else {
			opts.MaxConnectionLifeTime = duration
		}
	}

	// 获取数据源名称
	name := getString("name", false)
	if name == "" {
		name = fmt.Sprintf("datasource-%d", index+1)
		log.Warnf("   未配置 name，使用默认名称: %s", name)
	}

	// 打印配置摘要
	log.Debugf("   ✓ 配置解析完成:")
	log.Debugf("     - Name: %s", name)
	log.Debugf("     - Database: %s", opts.Database)
	log.Debugf("     - Host: %s", opts.Host)
	log.Debugf("     - Type: %s", opts.DatabaseType)
	log.Debugf("     - Connections: idle=%d, open=%d", opts.MaxIdleConnections, opts.MaxOpenConnections)

	// 保存到全局映射
	dataSources[name] = opts

	// 创建数据库连接
	if err := createDBInstance(name, opts); err != nil {
		log.Panicf("创建数据源 [%s] 连接失败: %v", name, err)
	}

	log.Infof("✓ 数据源 [%s] 初始化完成", name)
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

// GetDataSource 获取指定名称的数据源配置
func GetDataSource(name string) (*options.MySQLOptions, bool) {
	mutex.RLock()
	defer mutex.RUnlock()

	ds, ok := dataSources[name]
	return ds, ok
}

// GetDBInstance 获取指定名称的数据库实例
func GetDBInstance(name string) (*gorm.DB, bool) {
	mutex.RLock()
	defer mutex.RUnlock()

	dbIns, ok := dbInstances[name]
	return dbIns, ok
}

// GetAllDataSources 获取所有数据源配置
func GetAllDataSources() map[string]*options.MySQLOptions {
	mutex.RLock()
	defer mutex.RUnlock()

	result := make(map[string]*options.MySQLOptions)
	for k, v := range dataSources {
		result[k] = v
	}

	return result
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

// GetDefaultDataSource 获取默认数据源配置
func GetDefaultDataSource() (*options.MySQLOptions, bool) {
	if ds, ok := GetDataSource("default"); ok {
		return ds, true
	}

	for _, ds := range dataSources {
		return ds, true
	}

	return nil, false
}

// GetDefaultDBInstance 获取默认数据库实例
func GetDefaultDBInstance() (*gorm.DB, bool) {
	if dbIns, ok := GetDBInstance("default"); ok {
		return dbIns, true
	}

	for _, dbIns := range dbInstances {
		return dbIns, true
	}

	return nil, false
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
