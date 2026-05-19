package jobs

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/jobs/dataquery_task"

	"git.utapp.cn/das-go/internal/das-config-server/options"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/datasource"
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

	// radio-area-error-sync-job
	RegisterJob(JobDefinition{
		Name:              "radio-area-error-sync-job",
		DefaultCron:       "0 */1 * * * ?",
		AllowCronOverride: true,
		Config: func(c *options.ScheduledTaskConfig) options.BaseJobConfig {
			return c.RadioAreaErrorSyncJob.BaseJobConfig
		},
		Factory: BuildRadioAreaErrorSyncJob,
	})
	// *********************DataQuery 通用查询服务相关定时任务***********************
	/**
	 * 任务 1：每天 00:00 执行，将当日数据累加到周数据
	 * 增加月数据，孝感只有日和累计，周和月都需要计算
	 */
	RegisterJob(JobDefinition{
		Name:              "photovoltaic_AggregateDailyDataToWeekly",
		DefaultCron:       "0 58 23 * * ?",
		AllowCronOverride: true,
		Config: func(c *options.ScheduledTaskConfig) options.BaseJobConfig {
			return c.RadioAreaErrorSyncJob.BaseJobConfig
		},
		Factory: func(svc srv_interface.Service, config *options.ScheduledTaskConfig) (cron.Job, error) {
			t := dataquery_task.NewPhotovoltaicTask(svc)
			return FuncJob(func() {
				t.AggregateDailyDataToWeekly()
			}), nil
		},
	})
	/**
	 * 任务 2：每周一 00:00 清空周数据
	 */
	RegisterJob(JobDefinition{
		Name:              "photovoltaic_ClearWeeklyData",
		DefaultCron:       "0 0 0 ? * MON",
		AllowCronOverride: true,
		Config: func(c *options.ScheduledTaskConfig) options.BaseJobConfig {
			return c.RadioAreaErrorSyncJob.BaseJobConfig
		},
		Factory: func(svc srv_interface.Service, config *options.ScheduledTaskConfig) (cron.Job, error) {
			t := dataquery_task.NewPhotovoltaicTask(svc)
			return FuncJob(func() {
				t.ClearWeeklyData()
			}), nil
		},
	})
	/**
	 * 每月 00:00 执行的定时任务（每月 1 号 00:00）
	 * 清空月数据
	 */
	RegisterJob(JobDefinition{
		Name:              "photovoltaic_MonthlyTask",
		DefaultCron:       "0 0 0 1 * ?",
		AllowCronOverride: true,
		Config: func(c *options.ScheduledTaskConfig) options.BaseJobConfig {
			return c.RadioAreaErrorSyncJob.BaseJobConfig
		},
		Factory: func(svc srv_interface.Service, config *options.ScheduledTaskConfig) (cron.Job, error) {
			t := dataquery_task.NewPhotovoltaicTask(svc)
			return FuncJob(func() {
				t.ClearWeeklyData()
			}), nil
		},
	})
	// *********************DataQuery 通用查询服务相关定时任务***********************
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
	storageTask := NewStorageTask(storageManager, configRedis.Client, cfg.DatasourceName, cfg.Enabled)

	updateListen := NewUpdateListen(
		listenRedis.Client,
		configRedis.Client,
		storageTask,
	)

	return NewUpdateListenJob(updateListen, storageTask), nil
}

// BuildCreateShardTableJob 构建创建分表任务
func BuildCreateShardTableJob(
	svc srv_interface.Service,
	config *options.ScheduledTaskConfig,
) (cron.Job, error) {
	cfg := config.CreateShardTableJob

	return NewCreateShardTableJob(cfg), nil
}

// BuildRadioAreaErrorSyncJob 构建台区错误信息同步任务
func BuildRadioAreaErrorSyncJob(
	svc srv_interface.Service,
	config *options.ScheduledTaskConfig,
) (cron.Job, error) {
	cfg := config.RadioAreaErrorSyncJob

	redisClient, err := datasource.GetRedisManager().GetClient(cfg.RedisName)
	if err != nil {
		return nil, fmt.Errorf("获取Redis失败 redisName=%s: %w", cfg.RedisName, err)
	}

	return NewRadioAreaErrorSyncJob(svc.RadioAreaErrorService(), redisClient), nil
}
