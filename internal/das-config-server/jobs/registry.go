package jobs

import (
	"fmt"

	"git.utapp.cn/das-go/internal/das-config-server/jobs/alarm_task"
	"git.utapp.cn/das-go/internal/das-config-server/jobs/dataquery_task"
	"git.utapp.cn/das-go/internal/das-config-server/jobs/history_task"
	"git.utapp.cn/das-go/internal/das-config-server/jobs/version_sync_task"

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

// RuntimeDependencies 保存必须由服务生命周期统一管理的运行时实例。
type RuntimeDependencies struct {
	StorageTask *history_task.StorageTask
}

type RuntimeJobFactory func(
	svc srv_interface.Service,
	config *options.ScheduledTaskConfig,
	runtime RuntimeDependencies,
) (cron.Job, error)

// JobDefinition 任务定义
type JobDefinition struct {
	Name              string
	DefaultCron       string
	AllowCronOverride bool

	Config         func(*options.ScheduledTaskConfig) options.BaseJobConfig
	Factory        JobFactory
	RuntimeFactory RuntimeJobFactory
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

	// ********************* 历史服务相关定时任务***********************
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

	// update-listen-job
	RegisterJob(JobDefinition{
		Name:              "update-listen-job",
		DefaultCron:       "0/10 * * * * *",
		AllowCronOverride: true,
		Config: func(c *options.ScheduledTaskConfig) options.BaseJobConfig {
			return c.UpdateListenJob.BaseJobConfig
		},
		RuntimeFactory: BuildUpdateListenJob,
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

	// ********************* 历史服务相关定时任务***********************

	// ********************* 告警服务相关定时任务***********************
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

	// ********************* 告警服务相关定时任务***********************

	// *********************表版本同步定时任务***********************
	// table-version-sync-job
	RegisterJob(JobDefinition{
		Name:              "table-version-sync-job",
		DefaultCron:       "0/5 * * * * *", // 每5秒执行一次
		AllowCronOverride: true,
		Config: func(c *options.ScheduledTaskConfig) options.BaseJobConfig {
			return c.TableVersionSyncJob.BaseJobConfig
		},
		Factory: BuildTableVersionSyncJob,
	})
	RegisterJob(JobDefinition{
		Name:              "acq-table-version-sync-job",
		DefaultCron:       "0/5 * * * * *",
		AllowCronOverride: true,
		Config: func(c *options.ScheduledTaskConfig) options.BaseJobConfig {
			return c.AcqTableVersionSyncJob.BaseJobConfig
		},
		Factory: BuildAcqTableVersionSyncJob,
	})
	// *********************表版本同步定时任务***********************

	// *********************DataQuery 通用查询服务相关定时任务***********************
	registryDataQueryTask()
	// *********************DataQuery 通用查询服务相关定时任务***********************
}

// ********************* 历史服务相关定时任务***********************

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

	return history_task.NewClearDataJob(
		svc.HistoryAlarmService(),
		svc.HistoryOperateService(),
		redisClient,
		cfg,
	), nil
}

// BuildUpdateListenJob 构建监听更新任务
func BuildUpdateListenJob(
	svc srv_interface.Service,
	config *options.ScheduledTaskConfig,
	runtime RuntimeDependencies,
) (cron.Job, error) {
	cfg := config.UpdateListenJob
	redisMgr := datasource.GetRedisManager()
	if runtime.StorageTask == nil {
		return nil, fmt.Errorf("StorageTask未初始化，无法创建更新监听任务")
	}

	listenRedis, err := redisMgr.GetClient(cfg.ListenRedisName)
	if err != nil {
		return nil, fmt.Errorf("获取监听Redis失败: %w", err)
	}

	if cfg.ConfigRedisName != "" && cfg.ConfigRedisName != config.StorageTask.RedisName {
		return nil, fmt.Errorf("update-listen-job.config-redis-name=%s 与 storage-task.redis-name=%s 不一致",
			cfg.ConfigRedisName, config.StorageTask.RedisName)
	}

	updateListen := history_task.NewUpdateListen(
		listenRedis.Client,
		runtime.StorageTask,
	)

	return history_task.NewUpdateListenJob(updateListen), nil
}

// BuildCreateShardTableJob 构建创建分表任务
func BuildCreateShardTableJob(
	svc srv_interface.Service,
	config *options.ScheduledTaskConfig,
) (cron.Job, error) {
	cfg := config.CreateShardTableJob

	return history_task.NewCreateShardTableJob(cfg), nil
}

// ********************* 告警服务相关定时任务***********************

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

	return alarm_task.NewRadioAreaErrorSyncJob(svc.RadioAreaErrorService(), redisClient), nil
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

	return alarm_task.NewRejectedTaskRetryJob(
		svc.HistoryAlarmService(),
		redisClient,
		cfg,
	), nil
}

// BuildTableVersionSyncJob 构建表版本同步任务
func BuildTableVersionSyncJob(
	svc srv_interface.Service,
	config *options.ScheduledTaskConfig,
) (cron.Job, error) {
	cfg := config.TableVersionSyncJob

	redisClient, err := datasource.GetRedisManager().GetClient(cfg.RedisName)
	if err != nil {
		return nil, fmt.Errorf("获取Redis失败 redisName=%s: %w", cfg.RedisName, err)
	}

	// 如果未配置TableName,使用默认值
	tableName := cfg.TableName
	if tableName == "" {
		tableName = "t_sys_table"
	}

	// 获取数据库连接
	db := svc.Store().GetGORMDB()

	task := version_sync_task.NewTableVersionSyncTask(
		svc.Store(),
		redisClient,
		tableName,
		db,
	)
	if cfg.LogEnabled != nil {
		task.SetLogEnabled(*cfg.LogEnabled)
	}
	task.SetLogIntervalSeconds(cfg.LogIntervalSeconds)
	return task, nil
}

// BuildAcqTableVersionSyncJob builds the ACQ table version sync job.
func BuildAcqTableVersionSyncJob(
	svc srv_interface.Service,
	config *options.ScheduledTaskConfig,
) (cron.Job, error) {
	cfg := config.AcqTableVersionSyncJob

	redisClient, err := datasource.GetRedisManager().GetClient(cfg.RedisName)
	if err != nil {
		return nil, fmt.Errorf("get ACQ redis failed [redisName=%s]: %w", cfg.RedisName, err)
	}

	tableName := cfg.TableName
	if tableName == "" {
		tableName = "t_sys_table"
	}

	task := version_sync_task.NewAcqTableVersionSyncTask(
		redisClient,
		tableName,
		svc.AcqStore().GetGORMDB(),
	)
	if cfg.LogEnabled != nil {
		task.SetLogEnabled(*cfg.LogEnabled)
	}
	task.SetLogIntervalSeconds(cfg.LogIntervalSeconds)
	return task, nil
}

// ********************* 告警服务相关定时任务***********************
func registryDataQueryTask() {
	// *********************DataQuery 通用查询服务相关定时任务***********************
	// *********************光伏
	/**
	 * 任务 1：每天 00:00 执行，将当日数据累加到周数据
	 * 增加月数据，孝感只有日和累计，周和月都需要计算
	 */
	RegisterJob(JobDefinition{
		Name:              "photovoltaic_AggregateDailyDataToWeekly",
		DefaultCron:       "0 58 23 * * ?",
		AllowCronOverride: false,
		Config: func(c *options.ScheduledTaskConfig) options.BaseJobConfig {
			return options.BaseJobConfig{Enabled: true}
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
		AllowCronOverride: false,
		Config: func(c *options.ScheduledTaskConfig) options.BaseJobConfig {
			return options.BaseJobConfig{Enabled: true}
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
		AllowCronOverride: false,
		Config: func(c *options.ScheduledTaskConfig) options.BaseJobConfig {
			return options.BaseJobConfig{Enabled: true}
		},
		Factory: func(svc srv_interface.Service, config *options.ScheduledTaskConfig) (cron.Job, error) {
			t := dataquery_task.NewPhotovoltaicTask(svc)
			return FuncJob(func() {
				t.ClearWeeklyData()
			}), nil
		},
	})
	// *********************光伏
	// *********************储能
	/**
	 * 每15分钟 执行的定时任务
	 * 日充电次数:Chad_Count_Day、日放电次数:DisChad_Count_Day、存盘
	 */
	RegisterJob(JobDefinition{
		Name:              "Storage_ExecuteDailyTask",
		DefaultCron:       "0 0/15 * * * ?",
		AllowCronOverride: false,
		Config: func(c *options.ScheduledTaskConfig) options.BaseJobConfig {
			return options.BaseJobConfig{Enabled: true}
		},
		Factory: func(svc srv_interface.Service, config *options.ScheduledTaskConfig) (cron.Job, error) {
			t := dataquery_task.NewStorageTask(svc)
			return FuncJob(func() {
				t.ExecuteDailyTask()
			}), nil
		},
	})
	/**
	 * 任务 1：每天 23:58 执行，将当日数据累加到周数据，（将当日累加到月数据，累计数据）
	 * 1.1周充电电量:Chad_Wh_Week、周放电:DisChad_Wh_Week
	 * 1.2周充电次数:Chad_Count_Week、周放电:DisChad_Count_Week
	 * 1.3周充电次数:Chad_Count_Month、周放电:DisChad_Count_Month
	 * 1.4累计充电次数:Chad_Count_Tot、累计放电:DisChad_Count_Tot
	 */
	RegisterJob(JobDefinition{
		Name:              "Storage_AggregateDailyDataToWeekly",
		DefaultCron:       "0 58 23 * * ?",
		AllowCronOverride: false,
		Config: func(c *options.ScheduledTaskConfig) options.BaseJobConfig {
			return options.BaseJobConfig{Enabled: true}
		},
		Factory: func(svc srv_interface.Service, config *options.ScheduledTaskConfig) (cron.Job, error) {
			t := dataquery_task.NewStorageTask(svc)
			return FuncJob(func() {
				t.AggregateDailyDataToWeekly()
			}), nil
		},
	})

	/**
	 * 任务 2：每周一 0:0 清空周数据
	 */
	RegisterJob(JobDefinition{
		Name:              "Storage_ClearWeeklyData",
		DefaultCron:       "0 0 0 ? * MON",
		AllowCronOverride: false,
		Config: func(c *options.ScheduledTaskConfig) options.BaseJobConfig {
			return options.BaseJobConfig{Enabled: true}
		},
		Factory: func(svc srv_interface.Service, config *options.ScheduledTaskConfig) (cron.Job, error) {
			t := dataquery_task.NewStorageTask(svc)
			return FuncJob(func() {
				t.ClearWeeklyData()
			}), nil
		},
	})
	/**
	 * 每月 0:0 执行的定时任务（每月 1 号 00:00）
	 * 月充电电量:Chad_Wh_Month、月放电电量:DisChad_Wh_Month
	 * 月充电次数:Chad_Count_Month、月放电次数:DisChad_Count_Month、
	 */
	RegisterJob(JobDefinition{
		Name:              "Storage_MonthlyTask",
		DefaultCron:       "0 0 0 1 * ?",
		AllowCronOverride: false,
		Config: func(c *options.ScheduledTaskConfig) options.BaseJobConfig {
			return options.BaseJobConfig{Enabled: true}
		},
		Factory: func(svc srv_interface.Service, config *options.ScheduledTaskConfig) (cron.Job, error) {
			t := dataquery_task.NewStorageTask(svc)
			return FuncJob(func() {
				t.MonthlyTask()
			}), nil
		},
	})
	// *********************储能

	// *********************配变
	/**
	 * 任务 1：每天 00:05 执行，将当日正向有功电能和反向有功电能保存，以便于根据日期计算日、周、月有功电能
	 * 查询有功电能并保存
	 */
	RegisterJob(JobDefinition{
		Name:              "PowerTransformer_SaveDailyData",
		DefaultCron:       "0 5 0 * * ?",
		AllowCronOverride: false,
		Config: func(c *options.ScheduledTaskConfig) options.BaseJobConfig {
			return options.BaseJobConfig{Enabled: true}
		},
		Factory: func(svc srv_interface.Service, config *options.ScheduledTaskConfig) (cron.Job, error) {
			t := dataquery_task.NewTransformerTask(svc)
			return FuncJob(func() {
				t.SaveDailyData()
			}), nil
		},
	})
	/**
	 * 任务 2：每15分钟 计算当日电量
	 */
	RegisterJob(JobDefinition{
		Name:              "PowerTransformer_CalcDailyData",
		DefaultCron:       "0 0/15 * * * ?",
		AllowCronOverride: false,
		Config: func(c *options.ScheduledTaskConfig) options.BaseJobConfig {
			return options.BaseJobConfig{Enabled: true}
		},
		Factory: func(svc srv_interface.Service, config *options.ScheduledTaskConfig) (cron.Job, error) {
			t := dataquery_task.NewTransformerTask(svc)
			return FuncJob(func() {
				t.CalcDailyData()
			}), nil
		},
	})
	/**
	 * 任务 3：每天00:00执行 将当日电量累加到周、月
	 */
	RegisterJob(JobDefinition{
		Name:              "PowerTransformer_AggregateDailyDataToWeekly",
		DefaultCron:       "0 58 23 * * ?",
		AllowCronOverride: false,
		Config: func(c *options.ScheduledTaskConfig) options.BaseJobConfig {
			return options.BaseJobConfig{Enabled: true}
		},
		Factory: func(svc srv_interface.Service, config *options.ScheduledTaskConfig) (cron.Job, error) {
			t := dataquery_task.NewTransformerTask(svc)
			return FuncJob(func() {
				t.AggregateDailyDataToWeekly()
			}), nil
		},
	})
	/**
	 * 任务 4：每周一 00:00 清空周数据
	 */
	RegisterJob(JobDefinition{
		Name:              "PowerTransformer_ClearWeeklyData",
		DefaultCron:       "0 0 0 ? * MON",
		AllowCronOverride: false,
		Config: func(c *options.ScheduledTaskConfig) options.BaseJobConfig {
			return options.BaseJobConfig{Enabled: true}
		},
		Factory: func(svc srv_interface.Service, config *options.ScheduledTaskConfig) (cron.Job, error) {
			t := dataquery_task.NewTransformerTask(svc)
			return FuncJob(func() {
				t.ClearWeeklyData()
			}), nil
		},
	})
	/**
	 * 任务 5：每月 00:00 执行的定时任务（每月 1 号 00:00） 清空月数据
	 */
	RegisterJob(JobDefinition{
		Name:              "PowerTransformer_MonthlyTask",
		DefaultCron:       "0 0 0 1 * ?",
		AllowCronOverride: false,
		Config: func(c *options.ScheduledTaskConfig) options.BaseJobConfig {
			return options.BaseJobConfig{Enabled: true}
		},
		Factory: func(svc srv_interface.Service, config *options.ScheduledTaskConfig) (cron.Job, error) {
			t := dataquery_task.NewTransformerTask(svc)
			return FuncJob(func() {
				t.MonthlyTask()
			}), nil
		},
	})
	// *********************配变
	// *********************风机
	/**
	 * 任务 1：每天 00:05 执行，将当日累计电量保存，以便于实时累计电量根据日期计算日、周、月电量
	 * 查询累计电量并保存
	 */
	RegisterJob(JobDefinition{
		Name:              "WindTask_MonthlyTask",
		DefaultCron:       "0 5 0 * * ?",
		AllowCronOverride: false,
		Config: func(c *options.ScheduledTaskConfig) options.BaseJobConfig {
			return options.BaseJobConfig{Enabled: true}
		},
		Factory: func(svc srv_interface.Service, config *options.ScheduledTaskConfig) (cron.Job, error) {
			t := dataquery_task.NewWindTask(svc)
			return FuncJob(func() {
				t.SaveDailyData()
			}), nil
		},
	})
	/**
	 * 任务 2：每15分钟 计算当日电量
	 */
	RegisterJob(JobDefinition{
		Name:              "WindTask_CalcDailyData",
		DefaultCron:       "0 0/15 * * * ?",
		AllowCronOverride: false,
		Config: func(c *options.ScheduledTaskConfig) options.BaseJobConfig {
			return options.BaseJobConfig{Enabled: true}
		},
		Factory: func(svc srv_interface.Service, config *options.ScheduledTaskConfig) (cron.Job, error) {
			t := dataquery_task.NewWindTask(svc)
			return FuncJob(func() {
				t.CalcDailyData()
			}), nil
		},
	})
	/**
	 * 任务 3：每天00:00执行 将当日电量累加到周、月
	 */
	RegisterJob(JobDefinition{
		Name:              "WindTask_AggregateDailyDataToWeekly",
		DefaultCron:       "0 58 23 * * ?",
		AllowCronOverride: false,
		Config: func(c *options.ScheduledTaskConfig) options.BaseJobConfig {
			return options.BaseJobConfig{Enabled: true}
		},
		Factory: func(svc srv_interface.Service, config *options.ScheduledTaskConfig) (cron.Job, error) {
			t := dataquery_task.NewWindTask(svc)
			return FuncJob(func() {
				t.AggregateDailyDataToWeekly()
			}), nil
		},
	})

	/**
	 * 任务 4：每周一 00:00 清空周数据
	 */
	RegisterJob(JobDefinition{
		Name:              "WindTask_ClearWeeklyData",
		DefaultCron:       "0 0 0 ? * MON",
		AllowCronOverride: false,
		Config: func(c *options.ScheduledTaskConfig) options.BaseJobConfig {
			return options.BaseJobConfig{Enabled: true}
		},
		Factory: func(svc srv_interface.Service, config *options.ScheduledTaskConfig) (cron.Job, error) {
			t := dataquery_task.NewWindTask(svc)
			return FuncJob(func() {
				t.ClearWeeklyData()
			}), nil
		},
	})
	/**
	 * 任务 5：每月 00:00 执行的定时任务（每月 1 号 00:00） 清空月数据
	 */
	RegisterJob(JobDefinition{
		Name:              "WindTask_MonthlyTask",
		DefaultCron:       "0 0 0 1 * ?",
		AllowCronOverride: false,
		Config: func(c *options.ScheduledTaskConfig) options.BaseJobConfig {
			return options.BaseJobConfig{Enabled: true}
		},
		Factory: func(svc srv_interface.Service, config *options.ScheduledTaskConfig) (cron.Job, error) {
			t := dataquery_task.NewWindTask(svc)
			return FuncJob(func() {
				t.MonthlyTask()
			}), nil
		},
	})
	// *********************风机
	// *********************负荷
	/**
	 * 计算今日绿电占用比并且存入redis
	 */
	// 每天23:30:00执行（CRON表达式）
	RegisterJob(JobDefinition{
		Name:              "ConventionLoadTask_ExecuteDailyTask",
		DefaultCron:       "0 30 23 * * ?",
		AllowCronOverride: false,
		Config: func(c *options.ScheduledTaskConfig) options.BaseJobConfig {
			return options.BaseJobConfig{Enabled: true}
		},
		Factory: func(svc srv_interface.Service, config *options.ScheduledTaskConfig) (cron.Job, error) {
			t := dataquery_task.NewConventionLoadTask(svc)
			return FuncJob(func() {
				t.ExecuteDailyTask()
			}), nil
		},
	})
	// *********************负荷
	// *********************充电桩
	RegisterJob(JobDefinition{
		Name:              "ChargingTask_ExecuteDailyTask",
		DefaultCron:       "0 0/15 * * * ?",
		AllowCronOverride: false,
		Config: func(c *options.ScheduledTaskConfig) options.BaseJobConfig {
			return options.BaseJobConfig{Enabled: true}
		},
		Factory: func(svc srv_interface.Service, config *options.ScheduledTaskConfig) (cron.Job, error) {
			t := dataquery_task.NewChargingTask(svc)
			return FuncJob(func() {
				t.ExecuteDailyTask()
			}), nil
		},
	})
	// *********************充电桩
	// *********************沼气
	/**
	 * 任务 1：每天 00:05 执行，将当日累计电量保存，以便于实时累计电量根据日期计算日、周、月电量
	 * 查询累计电量并保存
	 */
	RegisterJob(JobDefinition{
		Name:              "BiogasTask_SaveDailyData",
		DefaultCron:       "0 5 0 * * ?",
		AllowCronOverride: false,
		Config: func(c *options.ScheduledTaskConfig) options.BaseJobConfig {
			return options.BaseJobConfig{Enabled: true}
		},
		Factory: func(svc srv_interface.Service, config *options.ScheduledTaskConfig) (cron.Job, error) {
			t := dataquery_task.NewBiogasTask(svc)
			return FuncJob(func() {
				t.SaveDailyData()
			}), nil
		},
	})
	/**
	 * 任务 2：每15分钟 计算当日电量
	 */
	RegisterJob(JobDefinition{
		Name:              "BiogasTask_CalcDailyData",
		DefaultCron:       "0 0/15 * * * ?",
		AllowCronOverride: false,
		Config: func(c *options.ScheduledTaskConfig) options.BaseJobConfig {
			return options.BaseJobConfig{Enabled: true}
		},
		Factory: func(svc srv_interface.Service, config *options.ScheduledTaskConfig) (cron.Job, error) {
			t := dataquery_task.NewBiogasTask(svc)
			return FuncJob(func() {
				t.CalcDailyData()
			}), nil
		},
	})
	/**
	 * 任务 3：每天00:00执行 将当日电量累加到周、月
	 */
	RegisterJob(JobDefinition{
		Name:              "BiogasTask_AggregateDailyDataToWeekly",
		DefaultCron:       "0 58 23 * * ?",
		AllowCronOverride: false,
		Config: func(c *options.ScheduledTaskConfig) options.BaseJobConfig {
			return options.BaseJobConfig{Enabled: true}
		},
		Factory: func(svc srv_interface.Service, config *options.ScheduledTaskConfig) (cron.Job, error) {
			t := dataquery_task.NewBiogasTask(svc)
			return FuncJob(func() {
				t.AggregateDailyDataToWeekly()
			}), nil
		},
	})
	/**
	 * 任务 4：每周一 00:00 清空周数据
	 */
	RegisterJob(JobDefinition{
		Name:              "BiogasTask_ClearWeeklyData",
		DefaultCron:       "0 0 0 ? * MON",
		AllowCronOverride: false,
		Config: func(c *options.ScheduledTaskConfig) options.BaseJobConfig {
			return options.BaseJobConfig{Enabled: true}
		},
		Factory: func(svc srv_interface.Service, config *options.ScheduledTaskConfig) (cron.Job, error) {
			t := dataquery_task.NewBiogasTask(svc)
			return FuncJob(func() {
				t.ClearWeeklyData()
			}), nil
		},
	})
	/**
	 * 任务 5：每月 00:00 执行的定时任务（每月 1 号 00:00） 清空月数据
	 */
	RegisterJob(JobDefinition{
		Name:              "BiogasTask_MonthlyTask",
		DefaultCron:       "0 0 0 1 * ?",
		AllowCronOverride: false,
		Config: func(c *options.ScheduledTaskConfig) options.BaseJobConfig {
			return options.BaseJobConfig{Enabled: true}
		},
		Factory: func(svc srv_interface.Service, config *options.ScheduledTaskConfig) (cron.Job, error) {
			t := dataquery_task.NewBiogasTask(svc)
			return FuncJob(func() {
				t.MonthlyTask()
			}), nil
		},
	})
	// *********************沼气
	// *********************馈线监视定时任务
	/**
	 * 馈线负载类型的定时任务
	 * 每十分钟执行一次
	 */
	RegisterJob(JobDefinition{
		Name:              "FeederLoadTask_SyncCXFTULoad",
		DefaultCron:       "0 */10 * * * ?",
		AllowCronOverride: false,
		Config: func(c *options.ScheduledTaskConfig) options.BaseJobConfig {
			return options.BaseJobConfig{Enabled: true}
		},
		Factory: func(svc srv_interface.Service, config *options.ScheduledTaskConfig) (cron.Job, error) {
			t := dataquery_task.NewFeederLoadTask(svc)
			return FuncJob(func() {
				t.SyncCXFTULoad()
			}), nil
		},
	})
	/**
	 * 每天0点执行一次
	 * 清楚两个月前的馈线合格率数据
	 */
	RegisterJob(JobDefinition{
		Name:              "FeederLoadTask_ClearFeederQualifiedData",
		DefaultCron:       "0 0 0 * * ?",
		AllowCronOverride: false,
		Config: func(c *options.ScheduledTaskConfig) options.BaseJobConfig {
			return options.BaseJobConfig{Enabled: true}
		},
		Factory: func(svc srv_interface.Service, config *options.ScheduledTaskConfig) (cron.Job, error) {
			t := dataquery_task.NewFeederLoadTask(svc)
			return FuncJob(func() {
				t.ClearFeederQualifiedData()
			}), nil
		},
	})
	/**
	 * 馈线合格率的定时任务
	 * 每2小时执行一次
	 */
	RegisterJob(JobDefinition{
		Name:              "FeederLoadTask_SyncFeederQualified",
		DefaultCron:       "0 0 0/2 * * ?",
		AllowCronOverride: false,
		Config: func(c *options.ScheduledTaskConfig) options.BaseJobConfig {
			return options.BaseJobConfig{Enabled: true}
		},
		Factory: func(svc srv_interface.Service, config *options.ScheduledTaskConfig) (cron.Job, error) {
			t := dataquery_task.NewFeederLoadTask(svc)
			return FuncJob(func() {
				t.SyncFeederQualified()
			}), nil
		},
	})
	// *********************馈线监视定时任务
	// *********************DataQuery 通用查询服务相关定时任务***********************
}
