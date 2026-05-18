package jobs

import (
	"fmt"

	"git.utapp.cn/das-go/internal/das-config-server/options"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/robfig/cron/v3"
)

// JobFactory 任务工厂函数
type JobFactory func(
	svc srv_interface.Service,
	config *options.ScheduledTaskConfig,
) (cron.Job, error)

// JobDefinition 任务定义
type JobDefinition struct {
	Name              string
	DefaultCron       string
	AllowCronOverride bool

	Config  func(*options.ScheduledTaskConfig) options.BaseJobConfig
	Factory JobFactory
}

// jobRegistry 任务注册中心
var jobRegistry = map[string]JobDefinition{}

// RegisterJob 注册任务
func RegisterJob(def JobDefinition) {
	jobRegistry[def.Name] = def
}

// ListJobDefinitions 获取所有任务定义
func ListJobDefinitions() []JobDefinition {
	list := make([]JobDefinition, 0, len(jobRegistry))
	for _, def := range jobRegistry {
		list = append(list, def)
	}
	return list
}

// init 注册内置任务
func init() {
	// clear-data-job
	RegisterJob(JobDefinition{
		Name:              "clear-data-job",
		DefaultCron:       "0 0/15 * * * *",
		AllowCronOverride: true,
		Config: func(c *options.ScheduledTaskConfig) options.BaseJobConfig {
			return c.ClearDataJob.BaseJobConfig
		},
		Factory: BuildClearDataJob,
	})

	// rejected-task-retry-job
	RegisterJob(JobDefinition{
		Name:              "rejected-task-retry-job",
		DefaultCron:       "0/10 * * * * *", // 每10秒执行一次
		AllowCronOverride: true,
		Config: func(c *options.ScheduledTaskConfig) options.BaseJobConfig {
			return c.RejectedTaskRetryJob.BaseJobConfig
		},
		Factory: BuildRejectedTaskRetryJob,
	})

	// update-listen-job
	RegisterJob(JobDefinition{
		Name:              "update-listen-job",
		DefaultCron:       "0/10 * * * * *",
		AllowCronOverride: true,
		Config: func(c *options.ScheduledTaskConfig) options.BaseJobConfig {
			return c.UpdateListenJob.BaseJobConfig
		},
		Factory: BuildUpdateListenJob,
	})

	// storage-dispatch-job
	RegisterJob(JobDefinition{
		Name:              "storage-dispatch-job",
		DefaultCron:       "0 * * * * *",
		AllowCronOverride: false,
		Config: func(c *options.ScheduledTaskConfig) options.BaseJobConfig {
			return c.StorageDispatchJob.BaseJobConfig
		},
		Factory: BuildStorageDispatchJob,
	})

	// create-shard-table-job
	RegisterJob(JobDefinition{
		Name:              "create-shard-table-job",
		DefaultCron:       "0 0 23 * * *",
		AllowCronOverride: true,
		Config: func(c *options.ScheduledTaskConfig) options.BaseJobConfig {
			return c.CreateShardTableJob.BaseJobConfig
		},
		Factory: BuildCreateShardTableJob,
	})
}

// BuildClearDataJob 构建清理数据任务
func BuildClearDataJob(
	svc srv_interface.Service,
	config *options.ScheduledTaskConfig,
) (cron.Job, error) {
	cfg := config.ClearDataJob

	redisClient, err := datasource.GetRedisManager().GetClient(cfg.RedisName)
	if err != nil {
		return nil, fmt.Errorf("获取Redis失败 redisName=%s: %w", cfg.RedisName, err)
	}

	return NewClearDataJob(
		svc.HistoryAlarmService(),
		svc.HistoryOperateService(),
		redisClient,
		cfg,
	), nil
}

// BuildRejectedTaskRetryJob 构建被拒绝任务重试任务
func BuildRejectedTaskRetryJob(
	svc srv_interface.Service,
	config *options.ScheduledTaskConfig,
) (cron.Job, error) {
	cfg := config.RejectedTaskRetryJob

	redisClient, err := datasource.GetRedisManager().GetClient(cfg.RedisName)
	if err != nil {
		return nil, fmt.Errorf("获取Redis失败 redisName=%s: %w", cfg.RedisName, err)
	}

	return NewRejectedTaskRetryJob(
		svc.HistoryAlarmService(),
		redisClient,
		cfg,
	), nil
}

// BuildUpdateListenJob 构建监听更新任务
func BuildUpdateListenJob(
	svc srv_interface.Service,
	config *options.ScheduledTaskConfig,
) (cron.Job, error) {
	cfg := config.UpdateListenJob
	redisMgr := datasource.GetRedisManager()

	listenRedis, err := redisMgr.GetClient(cfg.ListenRedisName)
	if err != nil {
		return nil, fmt.Errorf("获取监听Redis失败: %w", err)
	}

	configRedis, err := redisMgr.GetClient(cfg.ConfigRedisName)
	if err != nil {
		return nil, fmt.Errorf("获取配置Redis失败: %w", err)
	}

	storageManager := NewStorageManager()
	storageTask := NewStorageTask(storageManager, configRedis.Client)

	updateListen := NewUpdateListen(
		listenRedis.Client,
		configRedis.Client,
		storageTask,
	)

	return NewUpdateListenJob(updateListen, storageTask), nil
}

// BuildStorageDispatchJob 构建存储调度任务
func BuildStorageDispatchJob(
	svc srv_interface.Service,
	config *options.ScheduledTaskConfig,
) (cron.Job, error) {
	// TODO: 等待业务逻辑整理后再实现
	log.Warn("storage-dispatch-job 尚未实现，跳过")
	return nil, nil
}

// BuildCreateShardTableJob 构建创建分表任务
func BuildCreateShardTableJob(
	svc srv_interface.Service,
	config *options.ScheduledTaskConfig,
) (cron.Job, error) {
	cfg := config.CreateShardTableJob

	return NewCreateShardTableJob(cfg), nil
}
