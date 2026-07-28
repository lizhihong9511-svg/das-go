package history_task

import (
	"context"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/options"
	historystore "git.utapp.cn/das-go/internal/das-config-server/store/history"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

// CreateShardTableJob 创建分表任务
type CreateShardTableJob struct {
	config options.CreateShardTableJobConfig
}

// NewCreateShardTableJob 创建任务实例
func NewCreateShardTableJob(cfg options.CreateShardTableJobConfig) *CreateShardTableJob {
	return &CreateShardTableJob{
		config: cfg,
	}
}

// Run 执行任务
func (j *CreateShardTableJob) Run() {
	start := time.Now()
	defer func() {
		duration := time.Since(start)
		log.Infof("任务 create-shard-table-job 执行完成，耗时: %v", duration)
		if r := recover(); r != nil {
			log.Errorf("任务 create-shard-table-job 执行异常: %v", r)
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()

	log.Info("开始执行分表创建任务")

	store := historystore.Default()
	if store == nil {
		log.Error("history store未初始化，无法执行分区维护任务")
		return
	}
	if err := store.Maintain(ctx, time.Now()); err != nil {
		log.Errorf("分表创建任务执行失败: %v", err)
		return
	}

	log.Info("分表创建任务执行完成")
}
