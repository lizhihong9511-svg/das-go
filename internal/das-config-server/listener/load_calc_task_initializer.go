package listener

import (
	"context"

	"git.utapp.cn/das-go/internal/das-config-server/jobs/history_task"
	"git.utapp.cn/das-go/internal/das-config-server/options"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

// InitLoadCalcTasksOnStartup 启动时初始化负荷计算任务（台区微网共用）
func InitLoadCalcTasksOnStartup(
	srv srv_interface.Service,
	storageTask *history_task.StorageTask,
	taskConfigs []options.LoadCalcTaskConfig,
) {
	log.Infof("开始初始化 %d 个负荷计算任务...", len(taskConfigs))

	// 获取Redis客户端（使用硬编码常量）
	redisMgr := datasource.GetRedisManager()
	redisClient, err := redisMgr.GetClient(history_task.LoadCalcRedisName)
	if err != nil {
		log.Errorf("获取Redis %s 失败: %v", history_task.LoadCalcRedisName, err)
		return
	}

	initializedCount := 0
	for i, taskConfig := range taskConfigs {
		// 检查是否启用
		if !taskConfig.Enabled {
			log.Infof("负荷计算任务[%d]已禁用，跳过", i)
			continue
		}

		// 验证必要配置
		if taskConfig.Cron == "" {
			log.Warnf("负荷计算任务[%d]cron表达式为空，跳过", i)
			continue
		}

		// 转换配置（台区微网共用，无需AreaType）
		loadCalcConfig := &history_task.LoadCalcTaskConfig{
			Enabled:  taskConfig.Enabled,
			CronExpr: taskConfig.Cron,
		}

		// 创建负荷计算任务
		loadCalcTask := history_task.NewLoadCalcTask(redisClient.Client, loadCalcConfig, storageTask)
		if loadCalcTask == nil {
			log.Errorf("负荷计算任务[%d]创建失败", i)
			continue
		}

		// 启动任务
		ctx := context.Background()
		if err := loadCalcTask.Start(ctx); err != nil {
			log.Errorf("负荷计算任务[%d]启动失败: err=%v", i, err)
			continue
		}

		initializedCount++
		log.Infof("✓ 负荷计算任务[%d]已启动: cron=%s (台区+微网共用)",
			i, taskConfig.Cron)
	}

	log.Infof("负荷计算任务初始化完成: 成功%d个, 总计%d个", initializedCount, len(taskConfigs))
}
