package listener

import (
	"context"

	"git.utapp.cn/das-go/internal/das-config-server/jobs/calc_task"
	"git.utapp.cn/das-go/internal/das-config-server/options"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

// InitCalcEvalTaskOnStartup 启动时初始化逻辑点定时计算任务
func InitCalcEvalTaskOnStartup(
	srv srv_interface.Service,
	config *options.CalcEvalTaskConfig,
) {
	log.Info("开始初始化逻辑点定时计算任务...")

	// 获取Redis客户端
	redisName := config.RedisName
	if redisName == "" {
		redisName = "DB0"
	}
	redisMgr := datasource.GetRedisManager()
	redisClient, err := redisMgr.GetClient(redisName)
	if err != nil {
		log.Errorf("获取Redis %s 失败: %v", redisName, err)
		return
	}

	// 获取 GORM DB
	db := srv.Store().GetGORMDB()

	taskConfig := &calc_task.CalcEvalTaskConfig{
		Enabled:          config.Enabled,
		MinPeriodSec:     config.MinPeriodSec,
		MaxPeriodSec:     config.MaxPeriodSec,
		DefaultPeriodSec: config.DefaultPeriodSec,
		ReloadInterval:   config.ReloadInterval,
	}

	task := calc_task.NewCalcEvalTask(redisClient.Client, db, taskConfig)
	if task == nil {
		log.Error("逻辑点定时计算任务创建失败")
		return
	}

	ctx := context.Background()
	if err := task.Start(ctx); err != nil {
		log.Errorf("逻辑点定时计算任务启动失败: %v", err)
		return
	}

	log.Info("✓ 逻辑点定时计算任务已启动")
}
