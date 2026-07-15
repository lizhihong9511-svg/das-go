package options

import "time"

// BaseJobConfig 任务基础配置
type BaseJobConfig struct {
	Enabled bool   `json:"enabled" mapstructure:"enabled"`
	Cron    string `json:"cron" mapstructure:"cron"`
}

// ClearDataJobConfig 清理数据任务配置
type ClearDataJobConfig struct {
	BaseJobConfig `json:",inline" mapstructure:",squash"`
	RedisName     string `json:"redis-name" mapstructure:"redis-name"`
}

// RejectedTaskRetryJobConfig 被拒绝任务重试任务配置
type RejectedTaskRetryJobConfig struct {
	BaseJobConfig `json:",inline" mapstructure:",squash"`
	RedisName     string `json:"redis-name" mapstructure:"redis-name"`
}

// UpdateListenJobConfig 监听更新任务配置
type UpdateListenJobConfig struct {
	BaseJobConfig   `json:",inline" mapstructure:",squash"`
	ListenRedisName string `json:"listen-redis-name" mapstructure:"listen-redis-name"`
	ConfigRedisName string `json:"config-redis-name" mapstructure:"config-redis-name"`
	DatasourceName  string `json:"datasource-name" mapstructure:"datasource-name"`
}

// CreateShardTableJobConfig 创建分表任务配置
type CreateShardTableJobConfig struct {
	BaseJobConfig  `json:",inline" mapstructure:",squash"`
	DatasourceName string `json:"datasource-name" mapstructure:"datasource-name"`
	LogicTable     string `json:"logic-table" mapstructure:"logic-table"`
	TablePrefix    string `json:"table-prefix" mapstructure:"table-prefix"`
	StartDate      string `json:"start-date" mapstructure:"start-date"`
	IntervalDays   int    `json:"interval-days" mapstructure:"interval-days"`
	RangeYears     int    `json:"range-years" mapstructure:"range-years"`
}

// StorageTaskConfig 存储任务配置
type StorageTaskConfig struct {
	Enabled        bool   `json:"enabled" mapstructure:"enabled"`
	DatasourceName string `json:"datasource-name" mapstructure:"datasource-name"`
	RedisName      string `json:"redis-name" mapstructure:"redis-name"` // 读取配置的Redis实例名称

	// 季度DB配置（新增）
	DatabaseDir    string `json:"database-dir" mapstructure:"database-dir"`       // DB文件存储目录
	DatabasePrefix string `json:"database-prefix" mapstructure:"database-prefix"` // DB文件名前缀
	DbPastYears    int    `json:"db-past-years" mapstructure:"db-past-years"`     // 加载过去N年已存在的DB
	DbFutureYears  int    `json:"db-future-years" mapstructure:"db-future-years"` // 预创建未来N年的DB

	// 季度DB连接池配置（新增）
	DbMaxIdleConns       int           `json:"db-max-idle-conns" mapstructure:"db-max-idle-conns"`             // 每个DB实例最大空闲连接
	DbMaxOpenConns       int           `json:"db-max-open-conns" mapstructure:"db-max-open-conns"`             // 每个DB实例最大打开连接
	DbConnectionLifeTime time.Duration `json:"db-connection-life-time" mapstructure:"db-connection-life-time"` // 连接最大存活时间
	DbLogLevel           int           `json:"db-log-level" mapstructure:"db-log-level"`                       // GORM日志级别
	DbAutoMigrate        bool          `json:"db-auto-migrate" mapstructure:"db-auto-migrate"`                 // 自动迁移表结构

	// 高级性能调优参数（可选）
	RedisBatchSize     int            `json:"redis-batch-size" mapstructure:"redis-batch-size"`
	DbCommitThreshold  int            `json:"db-commit-threshold" mapstructure:"db-commit-threshold"`
	DbInsertBatchSize  int            `json:"db-insert-batch-size" mapstructure:"db-insert-batch-size"`
	ChanCapacityFactor int            `json:"chan-capacity-factor" mapstructure:"chan-capacity-factor"`
	Workers            map[string]int `json:"workers" mapstructure:"workers"`
}

// FillDefaults 填充默认值（防呆机制）
func (c *StorageTaskConfig) FillDefaults() {
	// 季度DB配置默认值
	if c.DatabaseDir == "" {
		c.DatabaseDir = "D:/data"
	}
	if c.DatabasePrefix == "" {
		c.DatabasePrefix = "data_server"
	}
	if c.DbPastYears <= 0 {
		c.DbPastYears = 1
	}
	if c.DbFutureYears <= 0 {
		c.DbFutureYears = 1
	}

	// 季度DB连接池配置默认值
	if c.DbMaxIdleConns <= 0 {
		c.DbMaxIdleConns = 2
	}
	if c.DbMaxOpenConns <= 0 {
		c.DbMaxOpenConns = 5
	}
	if c.DbConnectionLifeTime <= 0 {
		c.DbConnectionLifeTime = 30 * time.Minute
	}
	if c.DbLogLevel <= 0 {
		c.DbLogLevel = 2 // error级别
	}
	// DbAutoMigrate 默认 false，避免每次启动都检查表结构

	// 高级性能调优参数默认值
	if c.RedisBatchSize <= 0 {
		c.RedisBatchSize = 4000
	}
	if c.DbCommitThreshold <= 0 {
		c.DbCommitThreshold = 3600
	}
	if c.DbInsertBatchSize <= 0 {
		c.DbInsertBatchSize = 300
	}
	if c.ChanCapacityFactor <= 0 {
		c.ChanCapacityFactor = 1
	}
	if c.Workers == nil {
		c.Workers = make(map[string]int)
	}
	if c.Workers["yc"] <= 0 {
		c.Workers["yc"] = 6
	}
	if c.Workers["calc"] <= 0 {
		c.Workers["calc"] = 1
	}
	if c.Workers["statistics"] <= 0 {
		c.Workers["statistics"] = 1
	}
}

// RadioAreaErrorSyncJobConfig 台区错误信息同步任务配置
type RadioAreaErrorSyncJobConfig struct {
	BaseJobConfig `json:",inline" mapstructure:",squash"`
	RedisName     string `json:"redis-name" mapstructure:"redis-name"`
}

// TableVersionSyncJobConfig 表版本同步任务配置
type TableVersionSyncJobConfig struct {
	BaseJobConfig `json:",inline" mapstructure:",squash"`
	RedisName     string `json:"redis-name" mapstructure:"redis-name"`
	TableName     string `json:"table-name" mapstructure:"table-name"` // Redis key前缀，如 t_sys_table
}

// ScheduledTaskConfig 定时任务配置
type ScheduledTaskConfig struct {
	Enabled                bool                        `json:"enabled" mapstructure:"enabled"`
	ClearDataJob           ClearDataJobConfig          `json:"clear-data-job" mapstructure:"clear-data-job"`
	RejectedTaskRetryJob   RejectedTaskRetryJobConfig  `json:"rejected-task-retry-job" mapstructure:"rejected-task-retry-job"`
	UpdateListenJob        UpdateListenJobConfig       `json:"update-listen-job" mapstructure:"update-listen-job"`
	CreateShardTableJob    CreateShardTableJobConfig   `json:"create-shard-table-job" mapstructure:"create-shard-table-job"`
	StorageTask            StorageTaskConfig           `json:"storage-task" mapstructure:"storage-task"`
	RadioAreaErrorSyncJob  RadioAreaErrorSyncJobConfig `json:"radio-area-error-sync-job" mapstructure:"radio-area-error-sync-job"`
	TableVersionSyncJob    TableVersionSyncJobConfig   `json:"table-version-sync-job" mapstructure:"table-version-sync-job"`
	AcqTableVersionSyncJob TableVersionSyncJobConfig   `json:"acq-table-version-sync-job" mapstructure:"acq-table-version-sync-job"`
}

// NewScheduledTaskConfig 创建配置实例
func NewScheduledTaskConfig() *ScheduledTaskConfig {
	cfg := &ScheduledTaskConfig{
		Enabled: true,
		StorageTask: StorageTaskConfig{
			Enabled: true,
		},
	}
	cfg.StorageTask.FillDefaults() // 填充默认值
	return cfg
}
