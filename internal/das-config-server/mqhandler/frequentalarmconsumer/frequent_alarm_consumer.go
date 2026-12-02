package frequentalarmconsumer

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/enums/Interval_unit_enum"
	"git.utapp.cn/das-go/internal/das-config-server/enums/alarm_status"
	"git.utapp.cn/das-go/internal/das-config-server/enums/alarm_type_enum"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_frequent_alarm"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_intelligent_alarm_rule"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_message_history"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store/rocketmqclient"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/queue/rocketmqx"
	"github.com/apache/rocketmq-client-go/v2/consumer"
	"github.com/apache/rocketmq-client-go/v2/primitive"
	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

const (
	// 消费者组名称
	ConsumerGroup = "frequentAlarmYxGroup"
	// 主题名称
	Topic = "ZNYFK_DTCHG"
	// TAG表达式
	TagExpression = "YXCHG"
	// Redis Key前缀
	RedisKeyPrefix = "fq_alarm:"
	// 常量字段名
	FirstJitterTime = "firstJitterTime"
	ActionCount     = "actionCount"
	LastTimestamp   = "LastTimestamp"
	FrequentAlarmId = "frequentAlarmId"
)

var handler func(srv srv_interface.Service) func(ctx context.Context, msgs ...*primitive.MessageExt) (consumer.ConsumeResult, error)

func init() {
	handler = func(srv srv_interface.Service) func(ctx context.Context, msgs ...*primitive.MessageExt) (consumer.ConsumeResult, error) {
		return func(ctx context.Context, msgs ...*primitive.MessageExt) (consumer.ConsumeResult, error) {
			for i := range msgs {
				if err := handleMessage(ctx, srv, msgs[i]); err != nil {
					log.Errorf("消费频繁告警消息失败，跳过: %v, MsgId: %s", err, msgs[i].MsgId)
					// 跳过失败消息，继续处理下一条
					continue
				}
			}
			// 所有消息都确认（包括失败的）
			return consumer.ConsumeSuccess, nil
		}
	}
}

// handleMessage 处理单条消息
func handleMessage(ctx context.Context, srv srv_interface.Service, msg *primitive.MessageExt) error {
	return HandleMessage(ctx, srv, msg.Body)
}

// HandleMessage processes a frequent alarm payload from any message transport.
func HandleMessage(ctx context.Context, srv srv_interface.Service, body []byte) error {
	message := string(body)
	log.Infof("接收到频繁告警MQ==> %s", message)

	// 解析消息
	var yxChangeInfo api.YxChangeInfo
	if err := json.Unmarshal([]byte(message), &yxChangeInfo); err != nil {
		log.Errorf("解析yx变化消息失败: %v", err)
		return err
	}

	// 获取消息字段
	if yxChangeInfo.Time == nil || yxChangeInfo.Uuid == nil || yxChangeInfo.Code == nil {
		log.Errorf("消息字段不完整: %s", message)
		return nil
	}

	timeStamp := *yxChangeInfo.Time
	uuid := *yxChangeInfo.Uuid
	code := *yxChangeInfo.Code
	yxInfos := yxChangeInfo.Data

	// 消息去重检查
	messageHistoryService := srv.MessageHistoryService()
	// 创建有效的 gin.Context 用于 Service 层调用
	ginCtx := &gin.Context{}
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, "http://localhost/health", nil)
	ginCtx.Request = req
	messageHistory, err := messageHistoryService.GetById(ginCtx, uuid)
	if err != nil {
		log.Errorf("查询消息历史失败: %v", err)
		return err
	}

	// 判断消息是否已经处理过
	if messageHistory != nil && messageHistory.HandleSuccessFlag {
		log.Infof("消息已处理过，跳过: %s", uuid)
		return nil
	}

	// 创建消息历史对象
	if messageHistory == nil {
		messageHistory = &t_message_history.TMessageHistory{
			Id:                uuid,
			MessageTime:       timestampToTime(timeStamp),
			CreateTime:        timestampToTime(time.Now().UnixMilli()),
			HandleSuccessFlag: false,
		}
	}

	// 注意code一定是YXCHG
	if code != TagExpression {
		log.Errorf("监听编号的yx信号：code指令错误：%s", code)
		return nil
	}

	// 读取所有的频繁告警类型的规则
	intelligentAlarmRuleService := srv.IntelligentAlarmRuleService()
	rules, total, err := intelligentAlarmRuleService.PageRule(ginCtx, 1, 1000)
	if err != nil {
		log.Errorf("查询智能告警规则失败: %v", err)
		return err
	}
	log.Infof("查询到规则总数: %d, 规则列表: %+v", total, rules)

	// 过滤频繁告警类型的规则，构建设备类型到规则的映射
	equipmentType2Rule := make(map[int]*t_intelligent_alarm_rule.TIntelligentAlarmRule)
	for _, rule := range rules {
		log.Infof("规则ID: %s, 告警类型: %s, 设备类型: %d", rule.Id, rule.RelatedPointAlarmType, rule.RelatedDeviceType)
		if rule.RelatedPointAlarmType == alarm_type_enum.FREQUENT_ALARM.Code {
			equipmentType2Rule[int(rule.RelatedDeviceType)] = rule
			log.Infof("添加频繁告警规则: 设备类型=%d, 规则ID=%s", rule.RelatedDeviceType, rule.Id)
		}
	}
	log.Infof("频繁告警规则映射表大小: %d, 内容: %+v", len(equipmentType2Rule), equipmentType2Rule)

	// 收集设备MRID
	equipmentMridList := make([]string, 0)
	for _, info := range yxInfos {
		if info.EquipmentMrid != nil && *info.EquipmentMrid != "" {
			equipmentMridList = append(equipmentMridList, *info.EquipmentMrid)
		}
	}

	// 查询设备信息
	equipmentService := srv.EquipmentService()
	equipments, err := equipmentService.ListEquipmentByMrids(ginCtx, equipmentMridList)
	if err != nil {
		log.Errorf("查询设备信息失败: %v", err)
		return err
	}

	// 构建MRID到设备的映射
	equipmentMap := make(map[string]*tbaseequipment.TBaseEquipment)
	for _, eq := range equipments {
		equipmentMap[eq.Mrid] = eq
	}

	// 获取Redis DB0实例
	redisMgr := datasource.GetRedisManager()
	if redisMgr == nil {
		log.Warn("Redis管理器未初始化")
		return nil
	}

	redisClient, err := redisMgr.GetClient("DB0")
	if err != nil {
		log.Warnf("获取Redis DB0实例失败: %v", err)
		return nil
	}

	// 处理每条遥信信息（对应Java: handleYxInfoWithLocalLock加锁处理）
	for _, info := range yxInfos {
		// 使用分条锁保护每个yxKey的处理（对应Java的StripedLock）
		func() {
			yxKey := RedisKeyPrefix + *info.Mrid
			lockKey := "lock:" + yxKey

			// 获取锁对象（对应Java: StripedLock.getLock(lockKey)）
			lock := utils.GetGlobalStripedLock().GetLock(lockKey)

			// 尝试加锁（阻塞等待）（对应Java: lock.lock()）
			lock.Lock()
			defer lock.Unlock()

			// 执行业务代码（对应Java: handleYxInfo）
			if err := handleYxInfo(info, equipmentMap, timeStamp, equipmentType2Rule, redisClient.Client, srv, ginCtx); err != nil {
				log.Errorf("处理yx变位消息异常: %v", err)
			}
		}()
	}

	// 标记消息处理成功
	successFlag := true
	messageHistory.HandleSuccessFlag = successFlag
	messageHistory.Message = message
	messageHistoryService.SaveOrUpdate(ginCtx, messageHistory)

	return nil
}

// handleYxInfo 处理单条遥信信息
func handleYxInfo(info *api.YxInfo, equipmentMap map[string]*tbaseequipment.TBaseEquipment, timeStamp int64,
	equipmentType2Rule map[int]*t_intelligent_alarm_rule.TIntelligentAlarmRule, redisClient *redis.Client, srv srv_interface.Service, ginCtx *gin.Context) error {

	if info.Mrid == nil || info.EquipmentMrid == nil {
		log.Warn("遥信信息Mrid或EquipmentMrid为空")
		return nil
	}

	yxKey := RedisKeyPrefix + *info.Mrid

	// 获取设备信息
	equipment, exists := equipmentMap[*info.EquipmentMrid]
	if !exists || equipment == nil {
		log.Infof("获取yxKey:%s -> equipment 为空：%s", yxKey, *info.EquipmentMrid)
		return nil
	}

	// 获取规则
	var equipmentType int
	if equipment.EquipmentType != nil {
		equipmentType = int(*equipment.EquipmentType)
	}
	alarmRule, exists := equipmentType2Rule[equipmentType]
	if !exists || alarmRule == nil {
		log.Infof("获取yxKey:%s -> alarmRule 为空：%s", yxKey, equipment.Mrid)
		return nil
	}

	ctx := context.Background()

	// 获取LastTimestamp
	var lastTimestamp int64
	if info.LastTime != nil {
		lastTimestamp = *info.LastTime
	} else {
		lastTimestampStr, err := utils.HGet(ctx, redisClient, yxKey, LastTimestamp)
		if err != nil {
			log.Errorf("获取LastTimestamp失败: %v", err)
			return err
		}
		if lastTimestampStr != "" {
			lastTimestamp, _ = strconv.ParseInt(lastTimestampStr, 10, 64)
		}
	}

	if lastTimestamp == 0 {
		// 设置LastTimestamp并返回
		utils.HSet(ctx, redisClient, yxKey, LastTimestamp, strconv.FormatInt(timeStamp, 10))
		log.Infof("设置yxKey:%s -> LastTimestamp：%d", yxKey, timeStamp)
		return nil
	}

	// 判断是否网络抖动：根据两条消息间隔来判断是否是非抖动
	actionTimeLimitMs := int64(alarmRule.ActionTimeLimit) * 1000
	if (timeStamp - lastTimestamp) <= actionTimeLimitMs {
		log.Infof("发生了网络抖动：%s，退出", yxKey)
		return nil
	}

	// 记录的第一次频繁抖动时间
	firstJitterTimeStr, err := utils.HGet(ctx, redisClient, yxKey, FirstJitterTime)
	if err != nil {
		log.Errorf("获取FirstJitterTime失败: %v", err)
		return err
	}

	var firstJitterTime int64
	if firstJitterTimeStr != "" {
		firstJitterTime, _ = strconv.ParseInt(firstJitterTimeStr, 10, 64)
	}

	// 记录第一次抖动
	if firstJitterTime == 0 {
		utils.HSet(ctx, redisClient, yxKey, FirstJitterTime, strconv.FormatInt(timeStamp, 10))
		utils.HSet(ctx, redisClient, yxKey, ActionCount, "0")
		log.Infof("记录第一次抖动：%s -> %d", yxKey, timeStamp)
		return nil
	}

	// 获取并累加动作次数
	actionCountStr, err := utils.HGet(ctx, redisClient, yxKey, ActionCount)
	if err != nil {
		log.Errorf("获取ActionCount失败: %v", err)
		return err
	}

	var actionCount int64 = 0
	if actionCountStr != "" {
		actionCount, _ = strconv.ParseInt(actionCountStr, 10, 64)
	}
	actionCount++
	utils.HSet(ctx, redisClient, yxKey, ActionCount, strconv.FormatInt(actionCount, 10))
	log.Infof("记录count：%s -> %d", yxKey, actionCount)

	// 非第一次抖动,需要判断是否超出限制的间隔时间
	var limitIntervalTimeSeconds int
	if alarmRule.IntervalUnit == string(Interval_unit_enum.HOUR) {
		limitIntervalTimeSeconds = int(alarmRule.MergeIntervalTimes) * 60 * 60
	} else if alarmRule.IntervalUnit == string(Interval_unit_enum.MINUTES) {
		limitIntervalTimeSeconds = int(alarmRule.MergeIntervalTimes) * 60
	} else {
		limitIntervalTimeSeconds = int(alarmRule.MergeIntervalTimes)
	}

	// 超出限制的间隔时间
	if geLimitIntervalTimes(firstJitterTime, timeStamp, limitIntervalTimeSeconds) {
		utils.HSet(ctx, redisClient, yxKey, FirstJitterTime, strconv.FormatInt(timeStamp, 10))
		utils.HSet(ctx, redisClient, yxKey, ActionCount, "0")
		utils.HSet(ctx, redisClient, yxKey, FrequentAlarmId, "")
		utils.HSet(ctx, redisClient, yxKey, LastTimestamp, strconv.FormatInt(timeStamp, 10))
		log.Infof("超出限制的间隔时间：%s，清空", yxKey)
		return nil
	}

	// 没有达到告警的动作次数，返回
	if actionCount < int64(alarmRule.ActionCount) {
		log.Infof("没有达到告警的动作次数：%s，返回", yxKey)
		return nil
	}

	// 超过限制时间的，判断是否落库
	frequentAlarmIdStr, err := utils.HGet(ctx, redisClient, yxKey, FrequentAlarmId)
	if err != nil {
		log.Errorf("获取FrequentAlarmId失败: %v", err)
		return err
	}

	var frequentAlarmId int64 = 0
	if frequentAlarmIdStr != "" {
		frequentAlarmId, _ = strconv.ParseInt(frequentAlarmIdStr, 10, 64)
	}

	log.Infof("frequentAlarmId：%s -> %d", yxKey, frequentAlarmId)

	frequentAlarmService := srv.FrequentAlarmService()
	var frequentAlarmEntity *t_frequent_alarm.TFrequentAlarm

	if frequentAlarmId != 0 {
		frequentAlarmEntity, err = frequentAlarmService.GetById(ginCtx, frequentAlarmId)
		if err != nil {
			log.Errorf("查询频繁告警失败: %v", err)
			frequentAlarmEntity = nil
		}
	}

	if frequentAlarmId == 0 || frequentAlarmEntity == nil {
		// 创建新的频繁告警记录
		frequentAlarmEntity = &t_frequent_alarm.TFrequentAlarm{
			Id:                   utils.GenerateSnowflakeID(), // 对应Java: IDGenerator.nextId()
			SubstationId:         equipment.StationMrid,
			LineId:               getStrValue(equipment.FeederMrid),
			EquipmentId:          equipment.Mrid,
			EquipmentName:        equipment.Name,
			RegionMrid:           getStrValue(equipment.RegionMrid),
			SubregionMrid:        getStrValue(equipment.SubregionMrid),
			ScadaYxId:            *info.Mrid,
			CurrentStatus:        getIntValue(info.Value),
			ActionCount:          actionCount,
			JitterTimeLimit:      int(alarmRule.ActionTimeLimit),
			JitterCountLimit:     int(alarmRule.ActionCount),
			JitterStartTime:      timestampToString(firstJitterTime),
			JitterLastUpdateTime: timestampToString(timeStamp),
			AlarmStatus:          alarm_status.IN_ALARMING,
		}

		// 获取遥信名称
		yxName, _ := utils.HGet(ctx, redisClient, "t_scada_yx:"+*info.Mrid, "name")
		frequentAlarmEntity.YxName = yxName

		if _, err := frequentAlarmService.SaveOrUpdate(ginCtx, frequentAlarmEntity); err != nil {
			log.Errorf("保存频繁告警失败: %v", err)
			return err
		}

		// 保存frequentAlarmId到Redis
		if frequentAlarmEntity.Id != 0 {
			utils.HSet(ctx, redisClient, yxKey, FrequentAlarmId, strconv.FormatInt(frequentAlarmEntity.Id, 10))
		}

		log.Infof("保存频繁告警：%s -> %d", yxKey, frequentAlarmEntity.Id)
	} else {
		// 更新已有的频繁告警记录
		frequentAlarmEntity.JitterLastUpdateTime = timestampToString(timeStamp)
		frequentAlarmEntity.CurrentStatus = getIntValue(info.Value)
		frequentAlarmEntity.ActionCount = actionCount

		if _, err := frequentAlarmService.UpdateById(ginCtx, frequentAlarmEntity); err != nil {
			log.Errorf("更新频繁告警失败: %v", err)
			return err
		}

		log.Infof("更新频繁告警：%s -> %d", yxKey, frequentAlarmEntity.Id)
	}

	return nil
}

// geLimitIntervalTimes 判断是否超出限制的间隔时间
// lTime: 时间轴的第一个时间（毫秒）
// rTime: 时间轴的第二个时间（毫秒）
// limitIntervalTimes: 以秒为单位
func geLimitIntervalTimes(lTime int64, rTime int64, limitIntervalTimes int) bool {
	diff := rTime - lTime
	return diff >= int64(limitIntervalTimes)*1000
}

// timestampToTime 将毫秒时间戳转换为时间字符串
func timestampToTime(timestamp int64) string {
	t := time.UnixMilli(timestamp)
	return t.Format("2006-01-02 15:04:05")
}

// timestampToString 将毫秒时间戳转换为时间字符串
func timestampToString(timestamp int64) string {
	return timestampToTime(timestamp)
}

// getIntValue 安全获取int指针的值
func getIntValue(value *int) int {
	if value == nil {
		return 0
	}
	return *value
}

// getStrValue 安全获取string指针的值
func getStrValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

// Consume 注册频繁告警消费者
func Consume(ctx context.Context, c *rocketmqclient.Client, srv srv_interface.Service) error {
	log.Infof("监听主题: %s, 消费者组: %s, TAG: %s", Topic, ConsumerGroup, TagExpression)

	// 使用自定义handler
	h := handler(srv)

	// 使用 rocketmqx.WithConsumerGroupName 指定消费者组
	// 使用 rocketmqx.WithTagExpression 指定标签表达式
	err := c.Consumer(ctx, Topic, h,
		rocketmqx.WithConsumerGroupName(ConsumerGroup),
		rocketmqx.WithTagExpression(TagExpression),
	)
	if err != nil {
		return err
	}

	return nil
}
