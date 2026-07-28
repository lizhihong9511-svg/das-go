package listener

import (
	"context"

	"git.utapp.cn/das-go/internal/das-config-server/jobs/history_task"
	"git.utapp.cn/das-go/internal/das-config-server/options"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

// StorageTaskInitializer 存储任务初始化器
// 对应Java: ConfigVersionListen.init() 中的 storageTask.restartTask()
type StorageTaskInitializer struct {
	storageTask *history_task.StorageTask
}

// NewStorageTaskInitializer 创建存储任务初始化器
func NewStorageTaskInitializer(storageTask *history_task.StorageTask) *StorageTaskInitializer {
	return &StorageTaskInitializer{
		storageTask: storageTask,
	}
}

// Init 初始化存储任务（程序启动时调用一次）
// 对应Java: @PostConstruct init() 中的 storageTask.restartTask()
func (s *StorageTaskInitializer) Init() {
	log.Info("初始化存储任务（启动时加载配置）...")

	ctx := context.Background()
	if err := s.storageTask.RestartTask(ctx); err != nil {
		log.Errorf("启动时初始化存储任务失败: %v", err)
		return
	}

	log.Info("存储任务初始化完成")
}

// InitStorageTaskOnStartup 启动时初始化存储任务的便捷函数
func InitStorageTaskOnStartup(svc srv_interface.Service, datasourceName string, redisName string, enabled bool) *history_task.StorageTask {
	log.Info("启动时初始化存储任务...")

	// 获取Redis实例
	redisMgr := datasource.GetRedisManager()
	configRedis, err := redisMgr.GetClient(redisName)
	if err != nil {
		log.Errorf("获取Redis %s失败: %v", redisName, err)
		return nil
	}

	// 创建默认配置（使用默认值）
	config := &options.StorageTaskConfig{
		Enabled:        enabled,
		DatasourceName: datasourceName,
		RedisName:      redisName,
	}
	config.FillDefaults() // 填充默认值

	// 创建StorageTask
	storageManager := history_task.NewStorageManager()
	storageTask := history_task.NewStorageTask(storageManager, configRedis.Client, config)
	history_task.SetDefaultStorageTask(storageTask)

	// 初始化
	initializer := NewStorageTaskInitializer(storageTask)
	initializer.Init()

	return storageTask
}
