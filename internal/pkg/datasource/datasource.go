package datasource

import (
	"fmt"
	"os"
	"strings"
	"sync"

	"git.utapp.cn/das-go/internal/pkg/options"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/db"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormloggerx"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/spf13/viper"
	"gorm.io/gorm"
)

// DataSourceManager 数据源管理器
type DataSourceManager struct {
	mu          sync.RWMutex
	dataSources map[string]*options.MySQLOptions // name -> 配置
	dbInstances map[string]*gorm.DB              // name -> 数据库实例
}

var (
	dataSourceManagerInstance *DataSourceManager
	dataSourceManagerOnce     sync.Once
)

// GetDataSourceManager 获取数据源管理器单例
func GetDataSourceManager() *DataSourceManager {
	dataSourceManagerOnce.Do(func() {
		dataSourceManagerInstance = &DataSourceManager{
			dataSources: make(map[string]*options.MySQLOptions),
			dbInstances: make(map[string]*gorm.DB),
		}
	})
	return dataSourceManagerInstance
}

// InitFromViper 通过Viper读取配置并初始化所有数据源
func (m *DataSourceManager) InitFromViper() error {
	// 使用 viper 读取 datasource 配置数组
	var databaseInstances []*options.MySQLOptions
	if err := viper.UnmarshalKey("datasource", &databaseInstances); err != nil {
		return fmt.Errorf("读取datasource配置失败: %w", err)
	}

	// 如果没有配置实例，记录警告并返回
	if len(databaseInstances) == 0 {
		log.Warn("未配置Datasource实例")
		return nil
	}

	log.Infof("检测到 %d 个数据源配置", len(databaseInstances))

	for idx, opt := range databaseInstances {
		// The optional translation store has its own schema and lifecycle. Keep
		// default-off and explicit legacy-config deployments free of new DB I/O.
		if opt.Name == "i18n" {
			if !viper.GetBool("i18n.enabled") || strings.TrimSpace(viper.GetString("i18n.datasource")) == "config" {
				continue
			}
			copy := *opt
			opt = &copy
			if database := os.Getenv("DAS_I18N_DATABASE"); database != "" {
				opt.Database = database
			}
		}
		if err := m.initSingleDataSource(idx, opt); err != nil {
			return err
		}
	}

	log.Infof("成功初始化 %d 个数据源", len(m.dataSources))
	for name, ds := range m.dataSources {
		log.Infof("  - 数据源 [%s]: database=%s, host=%s, type=%s",
			name, ds.Database, ds.Host, ds.DatabaseType)
	}

	return nil
}

// initSingleDataSource 初始化单个数据源
func (m *DataSourceManager) initSingleDataSource(index int, opt *options.MySQLOptions) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	log.Debugf("开始解析第 %d 个数据源配置", index+1)

	// 检查是否已初始化
	if _, exists := m.dataSources[opt.Name]; exists {
		log.Warnf("数据源 [%s] 已存在，跳过初始化", opt.Name)
		return nil
	}

	// 构建 MySQLOptions
	opts := &options.MySQLOptions{
		Name:                  opt.Name,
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

	// SQLite history storage is a directory containing quarterly database files,
	// so it is registered here and opened by the history store instead of as one
	// ordinary SQLite connection.
	if opt.Name == "history" && string(opt.DatabaseType) == "sqlite" {
		m.dataSources[opt.Name] = opts
		log.Infof("数据源 [%s] 注册为季度SQLite数据源: dir=%s", opt.Name, opt.Database)
		return nil
	}

	// 打印配置摘要
	log.Debugf("   ✓ 配置解析完成:")
	log.Debugf("     - Name: %s", opt.Name)
	log.Debugf("     - Database: %s", opt.Database)
	log.Debugf("     - Host: %s", opt.Host)
	log.Debugf("     - Type: %s", opt.DatabaseType)
	log.Debugf("     - Connections: idle=%d, open=%d", opt.MaxIdleConnections, opt.MaxOpenConnections)

	// 创建数据库连接
	if err := m.createDBInstance(opt.Name, opt); err != nil {
		return fmt.Errorf("创建数据源 [%s] 连接失败: %w", opt.Name, err)
	}

	log.Infof("✓ 数据源 [%s] 初始化完成", opt.Name)
	return nil
}

// createDBInstance 创建数据库实例
func (m *DataSourceManager) createDBInstance(name string, opts *options.MySQLOptions) error {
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
	if dbOptions.DatabaseType == "sqlite" {
		dbIns.Exec("PRAGMA journal_mode=WAL")
		dbIns.Exec("PRAGMA busy_timeout=10000")
		// WAL文件达到此限制时，SQLite会自动清理旧日志
		dbIns.Exec("PRAGMA journal_size_limit=67108864")
	}

	// 保存到管理器中
	m.dataSources[name] = opts
	m.dbInstances[name] = dbIns

	log.Infof("数据源 [%s] 连接成功: %s/%s", name, opts.Host, opts.Database)
	return nil
}

// GetInstance 根据名称获取数据库实例
func (m *DataSourceManager) GetInstance(name string) (*gorm.DB, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	dbIns, exists := m.dbInstances[name]
	if !exists {
		return nil, fmt.Errorf("数据源 [%s] 不存在", name)
	}

	return dbIns, nil
}

// GetOptions returns a copy of the named data source configuration.
func (m *DataSourceManager) GetOptions(name string) (*options.MySQLOptions, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	opt, exists := m.dataSources[name]
	if !exists {
		return nil, fmt.Errorf("数据源 [%s] 不存在", name)
	}
	copy := *opt
	return &copy, nil
}

// GetDefaultInstance 获取默认数据库实例（第一个或名为"default"的实例）
func (m *DataSourceManager) GetDefaultInstance() (*gorm.DB, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// 优先返回名为 "default" 的实例
	if dbIns, exists := m.dbInstances["default"]; exists {
		return dbIns, nil
	}

	// 否则返回第一个可用的实例
	for name, dbIns := range m.dbInstances {
		log.Debugf("使用默认数据源: %s", name)
		return dbIns, nil
	}

	return nil, fmt.Errorf("没有可用的数据源")
}

// HasInstance 检查指定名称的数据源是否存在
func (m *DataSourceManager) HasInstance(name string) bool {
	m.mu.RLock()
	defer m.mu.RUnlock()

	_, exists := m.dbInstances[name]
	return exists
}

// ListInstances 列出所有已初始化的数据源名称
func (m *DataSourceManager) ListInstances() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	names := make([]string, 0, len(m.dbInstances))
	for name := range m.dbInstances {
		names = append(names, name)
	}
	return names
}

// CloseAll 关闭所有数据库连接
func (m *DataSourceManager) CloseAll() error {
	m.mu.Lock()
	defer m.mu.Unlock()

	var lastErr error
	for name, dbIns := range m.dbInstances {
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

		delete(m.dbInstances, name)
		delete(m.dataSources, name)
	}

	return lastErr
}

// GetDataSourceConfig 获取指定数据源的配置
func (m *DataSourceManager) GetDataSourceConfig(name string) (*options.MySQLOptions, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	config, exists := m.dataSources[name]
	if !exists {
		return nil, fmt.Errorf("数据源 [%s] 配置不存在", name)
	}

	return config, nil
}

// GetAllDataSourceConfigs 获取所有数据源的配置
func (m *DataSourceManager) GetAllDataSourceConfigs() map[string]*options.MySQLOptions {
	m.mu.RLock()
	defer m.mu.RUnlock()

	// 创建副本以防止外部修改
	configs := make(map[string]*options.MySQLOptions, len(m.dataSources))
	for name, config := range m.dataSources {
		configs[name] = config
	}

	return configs
}
