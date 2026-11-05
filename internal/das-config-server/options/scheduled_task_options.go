package options

// BaseJobConfig 任务基础配置
type BaseJobConfig struct {
	Enabled bool   `json:"enabled" mapstructure:"enabled"`
	Cron    string `json:"cron" mapstructure:"cron"`
}

// ClearDataJobConfig 清理数据任务配置
type ClearDataJobConfig struct {
	BaseJobConfig `json:",inline" mapstructure:",squash"`
	// RetentionYears 历史告警/操作记录保留年限，早于该年限的数据会被删除（必须 >= 1）
	RetentionYears int `json:"retention-years" mapstructure:"retention-years"`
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

	// 高级性能调优参数（可选）
	RedisBatchSize     int            `json:"redis-batch-size" mapstructure:"redis-batch-size"`
	DbCommitThreshold  int            `json:"db-commit-threshold" mapstructure:"db-commit-threshold"`
	DbInsertBatchSize  int            `json:"db-insert-batch-size" mapstructure:"db-insert-batch-size"`
	ChanCapacityFactor int            `json:"chan-capacity-factor" mapstructure:"chan-capacity-factor"`
	Workers            map[string]int `json:"workers" mapstructure:"workers"`
}

// FillDefaults 填充默认值（防呆机制）
func (c *StorageTaskConfig) FillDefaults() {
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
	BaseJobConfig      `json:",inline" mapstructure:",squash"`
	LogEnabled         *bool  `json:"log-enabled,omitempty" mapstructure:"log-enabled"`                   // nil保持原有日志行为；false仅关闭同步运行日志
	LogIntervalSeconds int    `json:"log-interval-seconds,omitempty" mapstructure:"log-interval-seconds"` // 同一张表失败日志最小间隔，默认60秒
	RedisName          string `json:"redis-name" mapstructure:"redis-name"`
	TableName          string `json:"table-name" mapstructure:"table-name"` // Redis key前缀，如 t_sys_table
}

// LoadCalcTaskConfig 负荷计算任务配置（台区微网共用）
type LoadCalcTaskConfig struct {
	Enabled bool   `json:"enabled" mapstructure:"enabled"` // 是否启用
	Cron    string `json:"cron" mapstructure:"cron"`       // cron表达式
}

// CalcEvalTaskConfig 逻辑点定时计算任务配置
type CalcEvalTaskConfig struct {
	Enabled          bool   `json:"enabled" mapstructure:"enabled"`                       // 是否启用
	RedisName        string `json:"redis-name" mapstructure:"redis-name"`                 // Redis实例名
	MinPeriodSec     int    `json:"min-period-sec" mapstructure:"min-period-sec"`         // 最小计算周期（秒）
	MaxPeriodSec     int    `json:"max-period-sec" mapstructure:"max-period-sec"`         // 最大计算周期（秒）
	DefaultPeriodSec int    `json:"default-period-sec" mapstructure:"default-period-sec"` // 默认周期（period<=0时使用）
	ReloadInterval   int    `json:"reload-interval" mapstructure:"reload-interval"`       // 配置重载间隔（秒）
}

// ScheduledTaskConfig 定时任务配置
type ScheduledTaskConfig struct {
	Enabled               bool                        `json:"enabled" mapstructure:"enabled"`
	ClearDataJob          ClearDataJobConfig          `json:"clear-data-job" mapstructure:"clear-data-job"`
	RejectedTaskRetryJob  RejectedTaskRetryJobConfig  `json:"rejected-task-retry-job" mapstructure:"rejected-task-retry-job"`
	UpdateListenJob       UpdateListenJobConfig       `json:"update-listen-job" mapstructure:"update-listen-job"`
	CreateShardTableJob   CreateShardTableJobConfig   `json:"create-shard-table-job" mapstructure:"create-shard-table-job"`
	StorageTask           StorageTaskConfig           `json:"storage-task" mapstructure:"storage-task"`
	RadioAreaErrorSyncJob RadioAreaErrorSyncJobConfig `json:"radio-area-error-sync-job" mapstructure:"radio-area-error-sync-job"`
	// 负荷计算任务配置（台区微网共用，单个实例）
	LoadCalcTask           LoadCalcTaskConfig        `json:"load-calc-task" mapstructure:"load-calc-task"`
	TableVersionSyncJob    TableVersionSyncJobConfig `json:"table-version-sync-job" mapstructure:"table-version-sync-job"`
	AcqTableVersionSyncJob TableVersionSyncJobConfig `json:"acq-table-version-sync-job" mapstructure:"acq-table-version-sync-job"`
	CalcEvalTask           CalcEvalTaskConfig        `json:"calc-eval-task" mapstructure:"calc-eval-task"`
}

// NewScheduledTaskConfig 创建配置实例
func NewScheduledTaskConfig() *ScheduledTaskConfig {
	cfg := &ScheduledTaskConfig{
		Enabled: true,
		StorageTask: StorageTaskConfig{
			Enabled: true,
		},
		CalcEvalTask: CalcEvalTaskConfig{
			Enabled:          true,
			RedisName:        "DB0",
			MinPeriodSec:     1,
			MaxPeriodSec:     86400,
			DefaultPeriodSec: 60,
			ReloadInterval:   300,
		},
	}
	cfg.StorageTask.FillDefaults() // 填充默认值
	return cfg
}
