package task

import (
	"context"
	"time"

	"git.utapp.cn/das-go/internal/das-fault-server/options"
	"git.utapp.cn/das-go/internal/das-fault-server/service"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

/**
 * @author wangshuo1
 * @time 2026/6/22 09:42
 * @desc
 * @version 1.0
 */

// ScheduledTask 定时任务
type ScheduledTask struct {
	// 依赖服务
	faultDelayProcessService service.FaultDelayProcessService
	// 配置
	config *options.ScheduledTaskOptions

	// 定时器控制
	timers map[string]*time.Timer
	done   chan struct{}
}

// NewScheduledTask 创建定时任务实例
func NewScheduledTask(
	faultDelayProcessService service.FaultDelayProcessService,
	config *options.ScheduledTaskOptions,
) *ScheduledTask {
	if config == nil {
		config = options.NewScheduledTaskOptions()
	}
	return &ScheduledTask{
		faultDelayProcessService: faultDelayProcessService,
		config:                   config,
		timers:                   make(map[string]*time.Timer),
		done:                     make(chan struct{}),
	}
}

// Start 启动所有定时任务
func (t *ScheduledTask) Start() {
	if t.config == nil || !t.config.Enable {
		log.Info("定时任务已禁用")
		return
	}

	log.Info("启动定时任务...")

	// 延迟处理故障任务 - 从配置读取 cron 表达式
	//t.startCronTask("delayProcessFault", t.config.DelayProcessFaultCron, t.scheduledDelayProcessFault)

}

// Stop 停止所有定时任务
func (t *ScheduledTask) Stop() {
	log.Info("停止定时任务...")
	close(t.done)

	for name, timer := range t.timers {
		if timer != nil {
			timer.Stop()
			log.Infof("停止定时任务: %s", name)
		}
	}
}

// startCronTask 启动一个定时任务
// cronExpr 格式: "秒 分 时 日 月 周"
func (t *ScheduledTask) startCronTask(name, cronExpr string, task func()) {
	interval := t.parseCronToDuration(cronExpr)

	t.runTask(name, task)

	timer := time.AfterFunc(interval, func() {
		t.runPeriodicTask(name, interval, task)
	})

	t.timers[name] = timer
	log.Infof("启动定时任务 [%s], 表达式: %s, 间隔: %v", name, cronExpr, interval)
}

// runPeriodicTask 周期性执行任务
func (t *ScheduledTask) runPeriodicTask(name string, interval time.Duration, task func()) {
	select {
	case <-t.done:
		return
	default:
		t.runTask(name, task)

		timer := time.AfterFunc(interval, func() {
			t.runPeriodicTask(name, interval, task)
		})
		t.timers[name] = timer
	}
}

// runTask 执行任务并处理异常
func (t *ScheduledTask) runTask(name string, task func()) {
	defer func() {
		if r := recover(); r != nil {
			log.Infof("定时任务 [%s] 执行异常: %v", name, r)
		}
	}()

	log.Infof("执行定时任务 [%s] at %s", name, time.Now().Format("2006-01-02 15:04:05"))
	task()
}

// parseCronToDuration 将Cron表达式转换为Duration（简化版）
// 支持的格式: "秒 分 时 日 月 周"
func (t *ScheduledTask) parseCronToDuration(cronExpr string) time.Duration {
	// 简化的解析，实际项目中建议使用 github.com/robfig/cron
	// 这里处理常见的几种情况

	switch cronExpr {
	case "*/5 * * * * *":
		// 每5秒
		return 5 * time.Second
	case "0 */5 * * * *":
		// 每5分钟
		return 5 * time.Minute
	case "0 */15 * * * *":
		// 每15分钟
		return 15 * time.Minute
	case "0 0 22 * * *":
		// 每天22:00
		return 24 * time.Hour
	case "0 0 16 * * *":
		// 每天16:00
		return 24 * time.Hour
	case "0 0 2 * * *":
		// 每天02:00
		return 24 * time.Hour
	default:
		// 默认5分钟
		return 5 * time.Minute
	}
}

// ==================== 定时任务方法 ====================

// scheduledDelayProcessFault 延迟处理故障任务
func (t *ScheduledTask) scheduledDelayProcessFault() {

	if t.faultDelayProcessService == nil {
		log.Errorf("延迟处理故障任务服务未初始化，跳过执行")
		return
	}
	err := t.faultDelayProcessService.DelayProcessRun(context.Background())
	if err != nil {
		log.Errorf("延迟处理故障任务执行失败: %v", err)
	}
}
