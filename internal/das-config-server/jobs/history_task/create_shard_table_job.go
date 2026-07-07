package history_task

import (
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/options"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

// CreateShardTableJob 创建季度DB任务（原分表任务改造）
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

	log.Info("开始执行季度DB预创建任务")

	// 获取全局季度DB管理器
	manager := datasource.GetQuarterlyDBManager()
	if manager == nil {
		log.Error("季度DB管理器未初始化，无法执行预创建任务")
		return
	}

	// 执行预创建
	if err := manager.PreCreateFutureDBs(); err != nil {
		log.Errorf("季度DB预创建任务执行失败: %v", err)
		return
	}

	log.Infof("季度DB预创建任务执行完成，当前DB数量: %d", manager.GetDBCount())
}
