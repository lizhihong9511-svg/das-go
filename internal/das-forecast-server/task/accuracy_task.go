// @File accuracy_task.go
// @Description 每日 00:20:00 触发（排在 00:05 历史实时数据补数任务之后），
// @Description 统计昨日预测准确率；昨日真实数据直接查本地历史实时库
// @Description （history_real_data_YYYYMM），不走上游 HTTP 历史接口。

package task

import (
	"context"
	"sync"
	"time"

	"git.utapp.cn/das-go/internal/das-forecast-server/service/srv_interface"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

// AccuracyTaskOptions 准确率定时任务配置。
type AccuracyTaskOptions struct {
	Enable bool   // 是否启用
	Cron   string // cron 表达式（6段式：秒 分 时 日 月 周）；默认 "0 20 0 * * *"（每日 00:20）
}

// defaultAccuracyCron 每日 00:20:00。
//
// 排班依赖：00:05 历史实时数据补数任务先把昨日历史落库，
// 00:20 再基于本地历史实时库计算昨日预测准确率（补数 → 准确率 → 00:30 预测）。
const defaultAccuracyCron = "0 20 0 * * *"

// AccuracyTask 预测准确率定时任务。
type AccuracyTask struct {
	accuracyService srv_interface.ForecastAccuracyService
	config          *AccuracyTaskOptions

	timer *time.Timer
	stop  chan struct{}
	once  sync.Once
}

// NewAccuracyTask 构造定时任务实例。
func NewAccuracyTask(accuracyService srv_interface.ForecastAccuracyService, config *AccuracyTaskOptions) *AccuracyTask {
	if config == nil {
		config = &AccuracyTaskOptions{Enable: true, Cron: defaultAccuracyCron}
	}
	if config.Cron == "" {
		config.Cron = defaultAccuracyCron
	}
	return &AccuracyTask{
		accuracyService: accuracyService,
		config:          config,
		stop:            make(chan struct{}),
	}
}

// Start 启动调度。
func (t *AccuracyTask) Start() {
	if t.config == nil || !t.config.Enable {
		log.Info("accuracy task disabled")
		return
	}
	log.Infof("启动预测准确率定时任务, cron=%s", t.config.Cron)

	// 立即执行一次（首次启动时补做昨日统计，避免遗漏）。
	t.runOnce()

	// 计算下一次触发时间。
	wait := nextRunDuration(time.Now(), t.config.Cron)
	t.timer = time.AfterFunc(wait, t.schedule)
}

// Stop 停止调度。
func (t *AccuracyTask) Stop() {
	if t.timer != nil {
		t.timer.Stop()
	}
	t.once.Do(func() { close(t.stop) })
	log.Info("停止预测准确率定时任务")
}

// schedule 周期性调度。
func (t *AccuracyTask) schedule() {
	select {
	case <-t.stop:
		return
	default:
	}
	t.runOnce()
	wait := nextRunDuration(time.Now(), t.config.Cron)
	t.timer = time.AfterFunc(wait, t.schedule)
}

// runOnce 执行一次统计。
func (t *AccuracyTask) runOnce() {
	defer func() {
		if r := recover(); r != nil {
			log.Errorf("accuracy task panic: %v", r)
		}
	}()
	// 统计昨日：昨日 00:00:00 ~ 23:59:59 的预测数据与真实历史（本地历史实时库）。
	statDate := time.Now().AddDate(0, 0, -1).Format("2006-01-02")
	log.Infof("执行预测准确率统计, stat_date=%s (昨日)", statDate)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()

	if _, err := t.accuracyService.CalculateDailyAccuracy(ctx, statDate); err != nil {
		log.Errorf("accuracy task failed: %v", err)
	}
}

// nextRunDuration 计算距下次触发时间。
//
// 简化版：仅识别 "秒 分 时 日 月 周" 中"日/月/周"全为 * 且分/时为固定值的格式；
// 如 "0 50 23 * * *" -> 每天 23:50:00。
func nextRunDuration(now time.Time, cronExpr string) time.Duration {
	// 解析 cron（极简实现）：仅支持每天固定 HH:MM:SS。
	fields := splitFields(cronExpr)
	if len(fields) != 6 {
		// 不识别的表达式兜底为 24h。
		return 24 * time.Hour
	}
	sec, min, hr := atoiSafe(fields[0]), atoiSafe(fields[1]), atoiSafe(fields[2])
	day, mon, wk := fields[3], fields[4], fields[5]
	if day != "*" || mon != "*" || wk != "*" {
		return 24 * time.Hour
	}
	next := time.Date(now.Year(), now.Month(), now.Day(), hr, min, sec, 0, now.Location())
	if !next.After(now) {
		next = next.Add(24 * time.Hour)
	}
	return next.Sub(now)
}

// 工具方法：解析 cron 字段、空格分隔。
func splitFields(expr string) []string {
	out := make([]string, 0, 6)
	cur := make([]byte, 0, 8)
	for i := 0; i < len(expr); i++ {
		c := expr[i]
		if c == ' ' || c == '\t' {
			if len(cur) > 0 {
				out = append(out, string(cur))
				cur = cur[:0]
			}
			continue
		}
		cur = append(cur, c)
	}
	if len(cur) > 0 {
		out = append(out, string(cur))
	}
	return out
}

func atoiSafe(s string) int {
	n := 0
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0
		}
		n = n*10 + int(s[i]-'0')
	}
	return n
}
