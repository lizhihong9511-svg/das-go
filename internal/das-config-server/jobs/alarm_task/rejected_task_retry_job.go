package alarm_task

import (
	"context"
	"encoding/json"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/api/alarm_mq"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_history_alarm"
	"git.utapp.cn/das-go/internal/das-config-server/options"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	redispkg "git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"github.com/google/uuid"
	goredis "github.com/redis/go-redis/v9"
)

// RejectedTaskRetryJob 被拒绝任务重试定时任务
// 对应Java: RejectedTaskRetryJob
type RejectedTaskRetryJob struct {
	redisClient         *redispkg.Redis
	historyAlarmService srv_interface.HistoryAlarmService
	config              options.RejectedTaskRetryJobConfig
}

const (
	// RedisRejectedKey Redis重试队列Key（与拒绝策略中一致）。LPUSH保证最新消息位于队首。
	RedisRejectedKey = "alarm:rejected:task:queue"
	processingKey    = RedisRejectedKey + ":processing"
	jobLockKey       = RedisRejectedKey + ":job-lock"
	retryBatchSize   = 2000
	jobLockTTL       = 5 * time.Minute
)

var (
	// 原子恢复上次未完成的批次，并从队首领取本批次，避免LRANGE和LTRIM之间的新消息被误删。
	claimTasksScript = goredis.NewScript(`
local stale = redis.call('LRANGE', KEYS[2], 0, -1)
if #stale > 0 then
    redis.call('DEL', KEYS[2])
    for i = 1, #stale do
        redis.call('RPUSH', KEYS[1], stale[i])
    end
end

local tasks = redis.call('LRANGE', KEYS[1], 0, tonumber(ARGV[1]) - 1)
if #tasks > 0 then
    redis.call('LTRIM', KEYS[1], #tasks, -1)
    for i = 1, #tasks do
        redis.call('RPUSH', KEYS[2], tasks[i])
    end
end
return tasks
`)
	restoreTasksScript = goredis.NewScript(`
local tasks = redis.call('LRANGE', KEYS[2], 0, -1)
if #tasks > 0 then
    redis.call('DEL', KEYS[2])
    for i = 1, #tasks do
        redis.call('RPUSH', KEYS[1], tasks[i])
    end
end
return #tasks
`)
	unlockScript = goredis.NewScript(`
if redis.call('GET', KEYS[1]) == ARGV[1] then
    return redis.call('DEL', KEYS[1])
end
return 0
`)
)

// NewRejectedTaskRetryJob 创建被拒绝任务重试定时任务实例
func NewRejectedTaskRetryJob(
	historyAlarmService srv_interface.HistoryAlarmService,
	redisClient *redispkg.Redis,
	cfg options.RejectedTaskRetryJobConfig,
) *RejectedTaskRetryJob {
	return &RejectedTaskRetryJob{
		redisClient:         redisClient,
		historyAlarmService: historyAlarmService,
		config:              cfg,
	}
}

// Run 执行定时任务
// 对应Java: @Scheduled(fixedRate = 10000) - 每10秒执行一次
func (j *RejectedTaskRetryJob) Run() {
	log.Info("开始执行被拒绝任务重试定时任务")

	if j.redisClient == nil {
		log.Warn("redisClient未初始化，跳过被拒绝任务重试")
		return
	}

	ctx := context.Background()
	lockToken := uuid.NewString()
	locked, err := j.redisClient.Client.SetNX(ctx, jobLockKey, lockToken, jobLockTTL).Result()
	if err != nil {
		log.Errorf("获取被拒绝任务重试锁失败: %v", err)
		return
	}
	if !locked {
		log.Warn("已有实例正在处理被拒绝任务，本次跳过")
		return
	}
	defer func() {
		if err := unlockScript.Run(ctx, j.redisClient.Client, []string{jobLockKey}, lockToken).Err(); err != nil {
			log.Errorf("释放被拒绝任务重试锁失败: %v", err)
		}
	}()

	// 1. 原子领取最新的任务。进程异常退出时，processing中的任务会在下次执行时恢复。
	taskJsonList, err := claimTasksScript.Run(
		ctx,
		j.redisClient.Client,
		[]string{RedisRejectedKey, processingKey},
		retryBatchSize,
	).StringSlice()
	if err != nil {
		log.Errorf("从Redis领取被拒绝任务失败: %v", err)
		return
	}

	if len(taskJsonList) == 0 {
		// 没有需要重试的任务
		return
	}

	log.Infof("开始重试被拒绝的任务，共 %d 条", len(taskJsonList))

	// 2. 遍历任务，转换为HistoryAlarm实体
	alarmDataList := make([]*t_history_alarm.THistoryAlarm, 0, len(taskJsonList))
	for _, taskJson := range taskJsonList {
		// 解析JSON
		var alarmData alarm_mq.AlarmData
		if err := json.Unmarshal([]byte(taskJson), &alarmData); err != nil {
			log.Errorf("解析被拒绝任务JSON失败: %v, json: %s", err, taskJson)
			continue
		}
		// 转换为HistoryAlarm实体（对应Java的BeanUtil.copyProperties + 手动赋值）
		historyAlarm := &t_history_alarm.THistoryAlarm{
			// 基础字段映射
			Type:                alarmData.AlarmType,           // 告警类型
			MridType:            alarmData.MridType,            // 点类型
			MeasureType:         alarmData.MeasureType,         // 测量类型
			Mrid:                alarmData.Mrid,                // 点标识
			Time:                alarmData.Time,                // 告警时间
			Content:             alarmData.Desc,                // 告警内容
			AckFlag:             alarmData.AckFlag,             // 告警确认标识
			AckUser:             alarmData.AckUser,             // 告警确认人
			AckTime:             alarmData.AckTime,             // 告警确认时间
			Level:               alarmData.AlarmLevel,          // 告警级别
			StationMrid:         alarmData.StationMrid,         // 告警点所属厂站
			Value:               alarmData.AlarmValue,          // 告警值
			State:               alarmData.AlarmState,          // 告警状态
			Extend:              alarmData.Extend,              // 拓展字段
			EquipmentMrid:       alarmData.EquipmentMrid,       // 设备ID
			SecondEquipmentMrid: alarmData.SecondEquipmentMrid, // 二次设备ID
			ProfessionType:      alarmData.ProfessionType,      // 业务类型

			// 20240620添加的字段
			AreaMrid:      alarmData.AreaMrid,      // 责任区
			RegionMrid:    alarmData.RegionMrid,    // 所属区域
			SubregionMrid: alarmData.SubregionMrid, // 所属子区域

			// 20241021添加的字段
			FeederMrid:    alarmData.FeederMrid,    // 馈线
			RadioAreaMrid: alarmData.RadioAreaMrid, // 台区
			EquipmentName: alarmData.EquipmentName, // 设备名称
			AlarmCategory: alarmData.AlarmCategory, // 告警类别

			// 详情字段
			DetailType:    alarmData.DetailType,    // 详情类型
			DetailContent: alarmData.DetailContent, // 详情参数
		}

		// 生成ID（对应Java: IDGenerator.nextId()）
		// 注意：这里使用雪花算法生成ID，需要确保项目中已实现
		historyAlarm.Id = utils.GenerateSnowflakeID()

		alarmDataList = append(alarmDataList, historyAlarm)
	}

	if len(alarmDataList) == 0 {
		log.Warn("本批被拒绝任务均无法解析，已从重试队列移除")
		j.ackTasks(ctx)
		return
	}

	// 3. 批量保存到数据库
	// 对应Java: historyAlarmService.saveOrUpdateBatch(alarmDataList)
	res, err := j.historyAlarmService.SaveOrUpdateBatch(ctx, alarmDataList)
	if err != nil {
		log.Errorf("批量保存被拒绝任务失败: %v", err)
		j.restoreTasks(ctx)
		return
	}

	// 4. 保存成功后确认本批任务；失败则归还到队尾，让更新的消息保持优先。
	if res {
		if !j.ackTasks(ctx) {
			return
		}

		log.Infof("成功重试并保存 %d 条被拒绝任务，已从Redis队列移除", len(alarmDataList))
	} else {
		log.Error("批量保存被拒绝任务失败，任务将归还Redis队列")
		j.restoreTasks(ctx)
	}
}

func (j *RejectedTaskRetryJob) ackTasks(ctx context.Context) bool {
	if err := j.redisClient.Client.Del(ctx, processingKey).Err(); err != nil {
		log.Errorf("确认被拒绝任务处理完成失败: %v", err)
		return false
	}
	return true
}

func (j *RejectedTaskRetryJob) restoreTasks(ctx context.Context) {
	count, err := restoreTasksScript.Run(
		ctx,
		j.redisClient.Client,
		[]string{RedisRejectedKey, processingKey},
	).Int64()
	if err != nil {
		log.Errorf("归还被拒绝任务到Redis失败: %v", err)
		return
	}
	log.Warnf("已将 %d 条被拒绝任务归还Redis队列: key=%s", count, RedisRejectedKey)
}
