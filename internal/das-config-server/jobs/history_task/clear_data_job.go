package history_task

import (
	"context"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/options"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

// ClearDataJob 历史数据清除任务
//
// 清理策略：只保留最近 retention-years 年的数据，早于截止时间的历史告警
// （t_history_alarm）与历史操作（t_history_operate）记录全部删除。
// 保留年限来自配置文件 scheduled-tasks.clear-data-job.retention-years，
// 不再读取 Redis 中的运行期配置，也不再依赖磁盘使用率阈值。
type ClearDataJob struct {
	historyAlarmService   srv_interface.HistoryAlarmService
	historyOperateService srv_interface.HistoryOperateService
	config                options.ClearDataJobConfig
}

// NewClearDataJob 创建任务实例
func NewClearDataJob(
	historyAlarmService srv_interface.HistoryAlarmService,
	historyOperateService srv_interface.HistoryOperateService,
	cfg options.ClearDataJobConfig,
) *ClearDataJob {
	return &ClearDataJob{
		historyAlarmService:   historyAlarmService,
		historyOperateService: historyOperateService,
		config:                cfg,
	}
}

// Run 执行任务（实现 cron.Job 接口）
func (j *ClearDataJob) Run() {
	start := time.Now()
	defer func() {
		duration := time.Since(start)
		log.Infof("任务 clear-data-job 执行完成，耗时: %v", duration)
		if r := recover(); r != nil {
			log.Errorf("任务 clear-data-job 执行异常: %v", r)
		}
	}()

	retentionYears := j.config.RetentionYears
	// 防呆：保留年限必须 >= 1 年，否则截止时间会落在未来，导致全量数据被删除
	if retentionYears < 1 {
		log.Errorf("任务 clear-data-job 配置项 retention-years 非法（当前值:%d），为避免误删历史数据，本次不执行清理", retentionYears)
		return
	}

	// 关键修复: 使用带超时的 Context,防止协程僵死
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer cancel()

	beginTime, endTime, deadline := calcClearTimeRange(retentionYears)
	if endTime <= beginTime {
		log.Errorf("任务 clear-data-job 计算出的删除时间范围非法（begin:%d, end:%d），本次不执行清理", beginTime, endTime)
		return
	}

	log.Infof("历史数据清除开始，保留年限:%d 年，删除 %s 及之前的数据（begin:%d, end:%d）",
		retentionYears, deadline.Format("2006-01-02 15:04:05.000"), beginTime, endTime)

	// 删除告警历史数据
	j.checkAndDeleteHistoryAlarmData(ctx, beginTime, endTime)

	// 删除操作(遥控)历史数据
	j.checkAndDeleteHistoryOperateData(ctx, beginTime, endTime)

	log.Info("历史数据清除结束")
}

// calcClearTimeRange 计算待删除数据的时间范围（左闭右闭，单位：毫秒时间戳）
//
// 截止时间取"今天 0 点往前推 retentionYears 年"，早于该时刻的数据全部删除，
// 因此 beginTime 固定为 0（不设下限），endTime 即截止时间。
func calcClearTimeRange(retentionYears int) (beginTime, endTime int64, deadline time.Time) {
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	deadline = todayStart.AddDate(-retentionYears, 0, 0)

	beginTime = 0
	endTime = deadline.UnixMilli()
	return beginTime, endTime, deadline
}

// checkAndDeleteHistoryAlarmData 删除告警历史数据
func (j *ClearDataJob) checkAndDeleteHistoryAlarmData(ctx context.Context, beginTime, endTime int64) {
	count, err := j.historyAlarmService.CountByTimeRange(ctx, beginTime, endTime)
	if err != nil {
		log.Errorf("查询告警历史数据数量失败：%v", err)
		return
	}

	log.Infof("需要删除的告警历史数据有:%d 条", count)
	if count > 0 {
		deletedCount, err := j.historyAlarmService.DeleteByTimeRange(ctx, beginTime, endTime)
		if err != nil {
			log.Errorf("删除告警历史数据(t_history_alarm)失败：%v", err)
		} else if deletedCount != count {
			log.Infof("实际删除%d条，与预期数量%d不一致", deletedCount, count)
		}
	}
}

// checkAndDeleteHistoryOperateData 删除操作(遥控)历史数据
func (j *ClearDataJob) checkAndDeleteHistoryOperateData(ctx context.Context, beginTime, endTime int64) {
	count, err := j.historyOperateService.CountByTimeRange(ctx, beginTime, endTime)
	if err != nil {
		log.Errorf("查询历史操作数据数量失败：%v", err)
		return
	}

	log.Infof("需要删除操作(遥控)历史数据有:%d 条", count)
	if count > 0 {
		deletedCount, err := j.historyOperateService.DeleteByTimeRange(ctx, beginTime, endTime)
		if err != nil {
			log.Errorf("删除历史操作数据(t_history_operate)失败：%v", err)
		} else if deletedCount != count {
			log.Infof("实际删除%d条，与预期数量%d不一致", deletedCount, count)
		}
	}
}
