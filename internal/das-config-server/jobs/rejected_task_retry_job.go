package jobs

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
)

// RejectedTaskRetryJob 被拒绝任务重试定时任务
// 对应Java: RejectedTaskRetryJob
type RejectedTaskRetryJob struct {
	redisClient         *redispkg.Redis
	historyAlarmService srv_interface.HistoryAlarmService
	config              options.RejectedTaskRetryJobConfig
}

// Redis重试队列Key（与拒绝策略中一致）
const RedisRejectedKey = "alarm:rejected:task:queue"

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
	start := time.Now()
	defer func() {
		duration := time.Since(start)
		log.Debugf("rejected-task-retry-job 执行完成，耗时: %v", duration)
		if r := recover(); r != nil {
			log.Errorf("rejected-task-retry-job 执行异常: %v", r)
		}
	}()

	log.Info("开始执行被拒绝任务重试定时任务")

	// 1. 从Redis中取出所有被拒绝的任务（一次取100条，避免阻塞）
	// 对应Java: redisUtil.getRedisTemplate().opsForList().range(REDIS_REJECTED_KEY, 0, 99)
	if j.redisClient == nil {
		log.Warn("redisClient未初始化，跳过被拒绝任务重试")
		return
	}

	ctx := context.Background()
	taskJsonList, err := j.redisClient.Client.LRange(ctx, RedisRejectedKey, 0, 99).Result()
	if err != nil {
		log.Errorf("从Redis读取被拒绝任务失败: %v", err)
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
			Type:           alarmData.AlarmType,      // 告警类型
			MridType:       alarmData.MridType,       // 点类型
			MeasureType:    alarmData.MeasureType,    // 测量类型
			Mrid:           alarmData.Mrid,           // 点标识
			Time:           alarmData.Time,           // 告警时间
			Content:        alarmData.Desc,           // 告警内容
			AckFlag:        alarmData.AckFlag,        // 告警确认标识
			AckUser:        alarmData.AckUser,        // 告警确认人
			AckTime:        alarmData.AckTime,        // 告警确认时间
			Level:          alarmData.AlarmLevel,     // 告警级别
			StationMrid:    alarmData.StationMrid,    // 告警点所属厂站
			Value:          alarmData.AlarmValue,     // 告警值
			State:          alarmData.AlarmState,     // 告警状态
			Extend:         alarmData.Extend,         // 拓展字段
			EquipmentMrid:  alarmData.EquipmentMrid,  // 设备ID
			ProfessionType: alarmData.ProfessionType, // 业务类型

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
		log.Warn("没有可重试的被拒绝任务")
		return
	}

	// 3. 批量保存到数据库
	// 对应Java: historyAlarmService.saveOrUpdateBatch(alarmDataList)
	res, err := j.historyAlarmService.SaveOrUpdateBatch(nil, alarmDataList)
	if err != nil {
		log.Errorf("批量保存被拒绝任务失败: %v", err)
		return
	}

	// 4. 保存成功后，从Redis队列中移除已处理的任务
	// 对应Java: redisUtil.getRedisTemplate().opsForList().trim(REDIS_REJECTED_KEY, taskJsonList.size(), -1)
	if res {
		// LTRIM: 保留从index开始的元素，-1表示到列表末尾
		// trim(start, end): 保留start到end之间的元素
		// 我们要删除0到taskJsonList.size()-1的元素，所以保留从taskJsonList.size()开始的元素
		err = j.redisClient.Client.LTrim(ctx, RedisRejectedKey, int64(len(taskJsonList)), -1).Err()
		if err != nil {
			log.Errorf("从Redis队列移除已处理任务失败: %v", err)
			return
		}

		log.Infof("成功重试并保存 %d 条被拒绝任务，已从Redis队列移除", len(alarmDataList))
	} else {
		log.Errorf("批量保存被拒绝任务失败，不从Redis队列移除")
	}
}
