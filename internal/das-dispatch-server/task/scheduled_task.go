package task

import (
	"context"
	"git.utapp.cn/das-go/internal/das-dispatch-server/energy/service"
	"git.utapp.cn/das-go/internal/das-dispatch-server/options"
	dispatchService "git.utapp.cn/das-go/internal/das-dispatch-server/service"
	"log"
	"strconv"
	"strings"
	"time"
)

// ScheduledTask 定时任务
type ScheduledTask struct {
	// 依赖服务
	courtsBalanceService dispatchService.CourtsBalanceService
	balanceConfigService dispatchService.BalanceConfigService
	lineBalanceTask      dispatchService.LineBalanceTask
	lineBalanceHelper    dispatchService.LineBalanceHelper
	regulationService    service.RegulationService

	// 配置
	config *options.BalanceScheduledTaskOptions

	// 定时器控制
	timers map[string]*time.Timer
	done   chan struct{}
}

// NewScheduledTask 创建定时任务实例
func NewScheduledTask(
	courtsBalanceService dispatchService.CourtsBalanceService,
	balanceConfigService dispatchService.BalanceConfigService,
	lineBalanceTask dispatchService.LineBalanceTask,
	lineBalanceHelper dispatchService.LineBalanceHelper,
	regulationService service.RegulationService,
	config *options.BalanceScheduledTaskOptions,
) *ScheduledTask {
	if config == nil {
		config = &options.BalanceScheduledTaskOptions{
			Enable:               true,
			LbCron:               "0 */5 * * * *",
			CourtsBalanceCron:    "0 */5 * * * *",
			StorageDischargeCron: "0 0 22 * * *",
			StorageChargeCron:    "0 0 16 * * *",
			ClearCacheCron:       "0 0 2 * * *",
			EnergyRegulateCron:   "0 */5 * * * *",
		}
	}
	return &ScheduledTask{
		courtsBalanceService: courtsBalanceService,
		balanceConfigService: balanceConfigService,
		lineBalanceTask:      lineBalanceTask,
		lineBalanceHelper:    lineBalanceHelper,
		regulationService:    regulationService,
		config:               config,
		timers:               make(map[string]*time.Timer),
		done:                 make(chan struct{}),
	}
}

// Start 启动所有定时任务
func (t *ScheduledTask) Start() {
	if t.config == nil || !t.config.Enable {
		log.Println("定时任务已禁用")
		return
	}

	log.Println("启动定时任务...")

	// 线路主动平衡计算 - 从配置读取 cron 表达式
	t.startCronTask("lineBalance", t.config.LbCron, t.scheduledCalculateLineBalance)

	// 台区主动平衡计算 - 从配置读取 cron 表达式
	t.startCronTask("courtsBalance", t.config.CourtsBalanceCron, t.scheduledCalculateCourtsBalance)

	// 夜间储能放电 - 从配置读取 cron 表达式
	t.startCronTask("storageDischarge", t.config.StorageDischargeCron, t.storageDischarge)

	// 白天储能充电 - 从配置读取 cron 表达式
	t.startCronTask("storageCharge", t.config.StorageChargeCron, t.storageCharge)

	// 清除本地缓存 - 从配置读取 cron 表达式
	t.startCronTask("clear", t.config.ClearCacheCron, t.clear)

	// 能源调控 - 从配置读取 cron 表达式
	t.startCronTask("energyRegulate", t.config.EnergyRegulateCron, t.scheduledEnergyRegulate)
}

// Stop 停止所有定时任务
func (t *ScheduledTask) Stop() {
	log.Println("停止定时任务...")
	close(t.done)

	for name, timer := range t.timers {
		if timer != nil {
			timer.Stop()
			log.Printf("停止定时任务: %s\n", name)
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
	log.Printf("启动定时任务 [%s], 表达式: %s, 间隔: %v\n", name, cronExpr, interval)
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
			log.Printf("定时任务 [%s] 执行异常: %v\n", name, r)
		}
	}()

	log.Printf("执行定时任务 [%s] at %s\n", name, time.Now().Format("2006-01-02 15:04:05"))
	task()
}

// parseCronToDuration 将Cron表达式转换为Duration（通用解析版）
// 支持的格式: "秒 分 时 日 月 周"
// 支持: */n 分钟间隔、每天固定时间
func (t *ScheduledTask) parseCronToDuration(cronExpr string) time.Duration {
	parts := strings.Fields(cronExpr)
	if len(parts) != 6 {
		log.Printf("Cron表达式格式错误 [%s]，期望6个字段，使用默认5分钟", cronExpr)
		return 5 * time.Minute
	}

	second, minute, hour := parts[0], parts[1], parts[2]
	day, month, weekday := parts[3], parts[4], parts[5]

	// 检查是否是每天固定时间执行（秒和分为固定值，时为固定值，日月周为*）
	if day == "*" && month == "*" && weekday == "*" {
		// 检查是否为 */n 分钟间隔
		if strings.HasPrefix(minute, "*/") {
			intervalStr := strings.TrimPrefix(minute, "*/")
			interval, err := strconv.Atoi(intervalStr)
			if err == nil && interval > 0 {
				if second == "0" && hour == "*" {
					log.Printf("解析Cron为每%d分钟执行: %s", interval, cronExpr)
					return time.Duration(interval) * time.Minute
				}
				if second == "0" && strings.HasPrefix(hour, "*/") {
					hourIntervalStr := strings.TrimPrefix(hour, "*/")
					hourInterval, err := strconv.Atoi(hourIntervalStr)
					if err == nil && hourInterval > 0 {
						log.Printf("解析Cron为每%d小时%d分钟执行: %s", hourInterval, interval, cronExpr)
						return time.Duration(hourInterval*60+interval) * time.Minute
					}
				}
			}
		}

		// 检查是否为固定分钟（如 0 0 * * * * 即每分钟）
		if minute == "0" && second == "0" && hour == "*" {
			log.Printf("解析Cron为每小时执行: %s", cronExpr)
			return time.Hour
		}

		// 每天固定时间执行
		if minute != "*" && hour != "*" {
			_, minErr := strconv.Atoi(minute)
			_, hourErr := strconv.Atoi(hour)
			if minErr == nil && hourErr == nil && second == "0" {
				log.Printf("解析Cron为每天固定时间执行: %s", cronExpr)
				return 24 * time.Hour
			}
		}
	}

	log.Printf("未识别的Cron表达式 [%s]，使用默认5分钟", cronExpr)
	return 5 * time.Minute
}

// ==================== 定时任务方法 ====================

// scheduledCalculateLineBalance 线路主动平衡计算
// 直接指定时间间隔 5分钟
func (t *ScheduledTask) scheduledCalculateLineBalance() {
	if t.lineBalanceTask == nil {
		log.Println("线路平衡任务未初始化，跳过执行")
		return
	}

	err := t.lineBalanceTask.LineBalance()
	if err != nil {
		log.Printf("线路主动平衡计算异常: %v\n", err)
	}
}

// scheduledCalculateCourtsBalance 台区主动平衡计算
// 直接指定时间间隔 5分钟
// 方法作用：定时生成台区BalanceManager记录
// 必要性：与线路平衡保持一致，支持台区最新/历史数据查询
func (t *ScheduledTask) scheduledCalculateCourtsBalance() {
	if t.courtsBalanceService == nil {
		log.Println("台区平衡服务未初始化，跳过执行")
		return
	}

	err := t.courtsBalanceService.CalcCourtsBalance()
	if err != nil {
		log.Printf("台区主动平衡计算异常: %v\n", err)
	}
}

// storageDischarge 夜间储能放电
// 定时: 每天22:00
func (t *ScheduledTask) storageDischarge() {
	if t.lineBalanceHelper == nil {
		log.Println("线路平衡辅助器未初始化，跳过执行")
		return
	}

	log.Println("执行夜间储能放电...")
	t.lineBalanceHelper.StorageDischarge()
}

// storageCharge 白天储能充电
// 定时: 每天16:00
func (t *ScheduledTask) storageCharge() {
	if t.lineBalanceHelper == nil {
		log.Println("线路平衡辅助器未初始化，跳过执行")
		return
	}

	log.Println("执行白天储能充电...")
	t.lineBalanceHelper.StorageCharge()
}

// clear 清除本地缓存，保持最佳运行状态
// 定时: 每天凌晨两点
func (t *ScheduledTask) clear() {
	if t.lineBalanceHelper == nil {
		log.Println("线路平衡辅助器未初始化，跳过执行")
		return
	}

	log.Println("执行清除本地缓存...")
	t.lineBalanceHelper.Clear()
}

// scheduledEnergyRegulate 能源调控定时任务
// 定时: 每5分钟
func (t *ScheduledTask) scheduledEnergyRegulate() {
	if t.regulationService == nil {
		log.Println("能源调控服务未初始化，跳过执行")
		return
	}

	ctx := context.Background()
	err := t.regulationService.RegulateEnergy(ctx)
	if err != nil {
		log.Printf("能源调控执行异常: %v\n", err)
	}
}
