package history_task

import (
	"context"
	"time"

	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

// UpdateListenJob 更新监听定时任务
type UpdateListenJob struct {
	updateListen *UpdateListen
	storageTask  *StorageTask
}

// NewUpdateListenJob 创建 UpdateListenJob 实例
func NewUpdateListenJob(updateListen *UpdateListen, storageTask *StorageTask) *UpdateListenJob {
	return &UpdateListenJob{
		updateListen: updateListen,
		storageTask:  storageTask,
	}
}

// Run 执行任务
func (j *UpdateListenJob) Run() {
	log.Info("===== 开始执行 UpdateListenJob =====")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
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
