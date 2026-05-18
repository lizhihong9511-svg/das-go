package options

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
}

// StorageDispatchJobConfig 存储调度任务配置
type StorageDispatchJobConfig struct {
	BaseJobConfig     `json:",inline" mapstructure:",squash"`
	RealtimeRedisName string `json:"realtime-redis-name" mapstructure:"realtime-redis-name"`
}

// CreateShardTableJobConfig 创建分表任务配置
type CreateShardTableJobConfig struct {
	BaseJobConfig `json:",inline" mapstructure:",squash"`
	LogicTable    string `json:"logic-table" mapstructure:"logic-table"`
	TablePrefix   string `json:"table-prefix" mapstructure:"table-prefix"`
	StartDate     string `json:"start-date" mapstructure:"start-date"`
	IntervalDays  int    `json:"interval-days" mapstructure:"interval-days"`
	RangeYears    int    `json:"range-years" mapstructure:"range-years"`
}

// ScheduledTaskConfig 定时任务配置
type ScheduledTaskConfig struct {
	Enabled              bool                       `json:"enabled" mapstructure:"enabled"`
	ClearDataJob         ClearDataJobConfig         `json:"clear-data-job" mapstructure:"clear-data-job"`
	RejectedTaskRetryJob RejectedTaskRetryJobConfig `json:"rejected-task-retry-job" mapstructure:"rejected-task-retry-job"`
	UpdateListenJob      UpdateListenJobConfig      `json:"update-listen-job" mapstructure:"update-listen-job"`
	StorageDispatchJob   StorageDispatchJobConfig   `json:"storage-dispatch-job" mapstructure:"storage-dispatch-job"`
	CreateShardTableJob  CreateShardTableJobConfig  `json:"create-shard-table-job" mapstructure:"create-shard-table-job"`
}

// NewScheduledTaskConfig 创建默认配置
func NewScheduledTaskConfig() *ScheduledTaskConfig {
	return &ScheduledTaskConfig{
		Enabled: true,
	}
}
