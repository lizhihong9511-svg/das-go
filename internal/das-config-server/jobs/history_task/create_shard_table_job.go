package history_task

import (
	"context"
	"sync/atomic"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/options"
	historystore "git.utapp.cn/das-go/internal/das-config-server/store/history"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

// CreateShardTableJob 预创建历史分区并清理完全过期的分区。
type CreateShardTableJob struct {
	config  options.CreateShardTableJobConfig
	running atomic.Bool
}

// NewCreateShardTableJob 创建任务实例
func NewCreateShardTableJob(cfg options.CreateShardTableJobConfig) *CreateShardTableJob {
	return &CreateShardTableJob{
		config: cfg,
	}
}

// Run 执行任务
func (j *CreateShardTableJob) Run() {
	if !j.running.CompareAndSwap(false, true) {
		log.Warn("历史分区维护仍在执行，跳过本次调度")
		return
	}
	defer j.running.Store(false)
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

	log.Info("开始执行历史分区维护任务")

	store := historystore.Default()
	if store == nil {
		log.Error("history store未初始化，无法执行分区维护任务")
		return
	}
	if err := store.Maintain(ctx, time.Now()); err != nil {
		log.Errorf("历史分区维护任务执行失败: %v", err)
		return
	}

	log.Info("历史分区维护任务执行完成")
}
