package history_task

import (
	"context"
	"sync/atomic"
	"time"

	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

// UpdateListenJob 更新监听定时任务
type updateExecutor interface {
	ExecuteUpdateTask(ctx context.Context) error
}

type UpdateListenJob struct {
	updateListen updateExecutor
	running      atomic.Bool
}

// NewUpdateListenJob 创建 UpdateListenJob 实例
func NewUpdateListenJob(updateListen updateExecutor) *UpdateListenJob {
	return &UpdateListenJob{
		updateListen: updateListen,
	}
}

// Run 执行任务
func (j *UpdateListenJob) Run() {
	if !j.running.CompareAndSwap(false, true) {
		log.Warn("UpdateListenJob 上一轮仍在执行，跳过本轮")
		return
	}
	defer j.running.Store(false)
	log.Info("===== 开始执行 UpdateListenJob =====")

	// 历史存储重启最多会等待旧任务12分钟，监听上下文需覆盖完整重启过程。
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()

	defer func() {
		if r := recover(); r != nil {
			log.Errorf("UpdateListenJob 执行异常: %v", r)
		}
	}()

	// 执行更新监听任务
	if err := j.updateListen.ExecuteUpdateTask(ctx); err != nil {
		log.Errorf("UpdateListenJob 执行失败: %v", err)
		return
	}

	log.Info("===== UpdateListenJob 执行完成 =====")
}
