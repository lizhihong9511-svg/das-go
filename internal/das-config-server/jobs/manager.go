package jobs

import (
	"fmt"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/options"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/robfig/cron/v3"
)

type FuncJob func()

func (f FuncJob) Run() {
	f()
}

// Manager 定时任务管理器（参考 das-dispatch-server）
type Manager struct {
	// 依赖服务
	service srv_interface.Service

	// 配置
	config  *options.ScheduledTaskConfig
	runtime RuntimeDependencies

	// Cron 调度器
	cron *cron.Cron

	// 任务列表
	jobs map[string]cron.EntryID
}

// NewManager 创建定时任务管理器
func NewManager(
	svc srv_interface.Service,
	config *options.ScheduledTaskConfig,
	runtime RuntimeDependencies,
) *Manager {
	if config == nil {
		config = options.NewScheduledTaskConfig()
	}

	manager := &Manager{
		service: svc,
		config:  config,
		runtime: runtime,
		cron:    cron.New(cron.WithSeconds()), // 支持 6 位 cron 表达式（秒分时日月周）
		jobs:    make(map[string]cron.EntryID),
	}
	//// 初始化存储任务服务，传入manager指针
	//manager.storageTask = NewStorageTask(manager, svc.RedisClient())

	return manager
}

// Start 启动所有定时任务
func (m *Manager) Start() {
	if m.config == nil || !m.config.Enabled {
		log.Info("定时任务未启用，跳过")
		return
	}

	log.Info("启动定时任务...")

	// 创建支持秒级的 cron parser
	parser := cron.NewParser(
		cron.Second |
			cron.Minute |
			cron.Hour |
			cron.Dom |
			cron.Month |
			cron.Dow |
			cron.Descriptor,
	)

	// 遍历注册的任务
	for _, def := range ListJobDefinitions() {
		// 获取任务配置
		baseCfg := def.Config(m.config)

		// 检查是否启用
		if !baseCfg.Enabled {
			log.Infof("任务未启用: %s", def.Name)
			continue
		}

		// 确定 cron 表达式
		finalCron := def.DefaultCron
		if def.AllowCronOverride && baseCfg.Cron != "" {
			finalCron = baseCfg.Cron
		}

		// 校验 cron 表达式
		if _, err := parser.Parse(finalCron); err != nil {
			log.Errorf("任务 %s 的cron表达式无效 '%s': %v", def.Name, finalCron, err)
			continue
		}

		// 创建任务
		var job cron.Job
		var err error
		if def.RuntimeFactory != nil {
			job, err = def.RuntimeFactory(m.service, m.config, m.runtime)
		} else if def.Factory != nil {
			job, err = def.Factory(m.service, m.config)
		} else {
			err = fmt.Errorf("任务工厂未配置")
		}
		if err != nil {
			log.Errorf("创建任务 %s 失败: %v", def.Name, err)
			continue
		}
		if job == nil {
			log.Warnf("任务 %s 返回nil，跳过", def.Name)
			continue
		}

		// 注册到 cron 调度器
		entryID, err := m.cron.AddJob(finalCron, FuncJob(func() {
			start := time.Now()
			defer func() {
				duration := time.Since(start)
				log.Debugf("%s 执行完成，耗时: %v", def.Name, duration)
				if r := recover(); r != nil {
					log.Errorf("%s 执行异常: %v", def.Name, r)
				}
			}()
			log.Debugf("开始执行任务: %s,cron: %s", def.Name, finalCron)
			job.Run()
		}))
		if err != nil {
			log.Errorf("注册任务 %s 失败: %v", def.Name, err)
			continue
		}

		m.jobs[def.Name] = entryID
		log.Infof("任务已注册: %s (cron: %s, EntryID: %d)", def.Name, finalCron, entryID)
	}

	// 启动 Cron 调度器
	m.cron.Start()
	log.Info("定时任务调度器已启动")
}

// Stop 停止所有定时任务
func (m *Manager) Stop() {
	log.Info("停止定时任务...")

	// 先移除所有任务
	for name, entryID := range m.jobs {
		m.cron.Remove(entryID)
		log.Infof("移除任务 [%s] EntryID: %d\n", name, entryID)
	}

	// 再停止调度器
	ctx := m.cron.Stop()
	<-ctx.Done()

	log.Info("所有定时任务已停止")
}

// StorageTask 返回存储任务服务实例
//func (m *Manager) StorageTask() *StorageTask {
//	return m.storageTask
//}
