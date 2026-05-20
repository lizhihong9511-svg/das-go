package history_task

import (
	"context"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/constant"
	"git.utapp.cn/das-go/internal/das-config-server/enums"
	"git.utapp.cn/das-go/internal/das-config-server/options"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	redispkg "git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
)

// ClearDataJob 历史数据清除任务
type ClearDataJob struct {
	historyAlarmService   srv_interface.HistoryAlarmService
	historyOperateService srv_interface.HistoryOperateService
	redisClient           *redispkg.Redis
	config                options.ClearDataJobConfig
}

// NewClearDataJob 创建任务实例
func NewClearDataJob(
	historyAlarmService srv_interface.HistoryAlarmService,
	historyOperateService srv_interface.HistoryOperateService,
	redisClient *redispkg.Redis,
	cfg options.ClearDataJobConfig,
) *ClearDataJob {
	return &ClearDataJob{
		historyAlarmService:   historyAlarmService,
		historyOperateService: historyOperateService,
		redisClient:           redisClient,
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

	// 关键修复: 使用带超时的 Context,防止协程僵死
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	log.Info("历史数据清除检测开始")

	code := enums.DISK_USE.String()
	diskUseInfo := utils.NewMonitorUtil().GetInfo(code)

	if diskUseInfo == nil || diskUseInfo[code] == nil {
		log.Info("历史数据清除检测结束")
		return
	}

	diskUse, ok := diskUseInfo[code].(float64)
	if !ok {
		log.Info("历史数据清除检测结束")
		return
	}

	canDelete := false
	diskUseFromRedis := 80.0

	// 检查 Redis 中是否有硬盘使用率配置
	hasDiskUse := j.hasRedisKey(ctx, constant.T_SYS_SETTING_DISK_USE)
	if hasDiskUse {
		val, err := j.getRedisFloat(ctx, constant.T_SYS_SETTING_DISK_USE, constant.FIELD_VALUE)
		if err == nil && val > 20 {
			diskUseFromRedis = val
		}
	}

	// 硬盘使用率大于设定值时，执行清除
	if diskUseFromRedis > 20 && diskUse > diskUseFromRedis {
		canDelete = true
	}

	// 检查最短和最长保留时间
	minHoldMonths := int64(3)  // 默认值
	maxHoldMonths := int64(12) // 默认值

	hasMinHoldTime := j.hasRedisKey(ctx, constant.T_SYS_SETTING_MIN_HOLD_TIME)
	hasMaxHoldTime := j.hasRedisKey(ctx, constant.T_SYS_SETTING_MAX_HOLD_TIME)

	if hasMinHoldTime {
		val := j.getRedisInt(ctx, constant.T_SYS_SETTING_MIN_HOLD_TIME, constant.FIELD_VALUE)
		if val > 0 {
			minHoldMonths = val
		}
	}

	if hasMaxHoldTime {
		val := j.getRedisInt(ctx, constant.T_SYS_SETTING_MAX_HOLD_TIME, constant.FIELD_VALUE)
		if val > 0 {
			maxHoldMonths = val
		}
	}

	var beginTime, endTime int64
	var beginDateTimeStr, endDateTimeStr string
	if minHoldMonths > 1 && maxHoldMonths > 3 && maxHoldMonths > minHoldMonths {
		now := time.Now()
		yesterday := now.AddDate(0, 0, -1)

		dateFormat := yesterday.Format("2006-01-02")
		lastDayBeginStr := dateFormat + " 00:00:00"
		lastDayEndStr := dateFormat + " 23:59:59.999"

		layout := "2006-01-02 15:04:05"

		lastDayBegin, _ := time.ParseInLocation(layout, lastDayBeginStr, time.Local)
		lastDayEnd, _ := time.ParseInLocation(layout, lastDayEndStr, time.Local)

		beginDateTime := lastDayBegin.AddDate(0, -int(maxHoldMonths), 0)
		endDateTime := lastDayEnd.AddDate(0, -int(minHoldMonths), 0)

		beginDateTimeStr = beginDateTime.Format("2006-01-02 15:04:05.000")
		endDateTimeStr = endDateTime.Format("2006-01-02 15:04:05.000")

		beginTime = beginDateTime.UnixMilli()
		endTime = endDateTime.UnixMilli()
		canDelete = true
	}

	if canDelete {
		log.Infof("删除参数：开始时间:%s(%d),结束时间:%s(%d),硬盘使用率 (%%):%.2f(设定值:%.2f)",
			beginDateTimeStr, beginTime, endDateTimeStr, endTime, diskUse, diskUseFromRedis)

		// 删除告警历史数据
		j.checkAndDeleteHistoryAlarmData(ctx, beginTime, endTime)

		// 删除操作(遥控)历史数据
		j.checkAndDeleteHistoryOperateData(ctx, beginTime, endTime)
	}

	log.Info("历史数据清除检测结束")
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

// ===== Redis 辅助方法 =====

func (j *ClearDataJob) hasRedisKey(ctx context.Context, key string) bool {
	if j.redisClient == nil {
		return false
	}
	exists := j.redisClient.Client.Exists(ctx, key).Val()
	return exists > 0
}

func (j *ClearDataJob) getRedisFloat(ctx context.Context, key, field string) (float64, error) {
	if j.redisClient == nil {
		return 0, nil
	}
	// 使用 go-redis 原生方法,替代 fmt.Sscanf
	return j.redisClient.Client.HGet(ctx, key, field).Float64()
}

func (j *ClearDataJob) getRedisInt(ctx context.Context, key, field string) int64 {
	if j.redisClient == nil {
		return 0
	}
	//  使用 go-redis 原生方法,替代 fmt.Sscanf
	val, err := j.redisClient.Client.HGet(ctx, key, field).Int64()
	if err != nil {
		log.Warnf("读取Redis字段失败 key=%s field=%s: %v", key, field, err)
		return 0
	}
	return val
}
