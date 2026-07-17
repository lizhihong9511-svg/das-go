package basicalarmconsumer

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"

	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_basic_alarm"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store/rocketmqclient"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/queue/rocketmqx"
	"github.com/apache/rocketmq-client-go/v2/consumer"
	"github.com/apache/rocketmq-client-go/v2/primitive"
)

var handler func(srv srv_interface.Service) func(ctx context.Context, msgs ...*primitive.MessageExt) (consumer.ConsumeResult, error)
var idGenerator *utils.Snowflake53Generator

//最小化部署  不用了，功能废弃

func init() {
	// 初始化雪花ID生成器，workerID设为1
	idGenerator = utils.NewSnowflake53Generator(1)

	handler = func(srv srv_interface.Service) func(ctx context.Context, msgs ...*primitive.MessageExt) (consumer.ConsumeResult, error) {
		return func(ctx context.Context, msgs ...*primitive.MessageExt) (consumer.ConsumeResult, error) {
			for i := range msgs {
				if err := handleMessage(ctx, srv, msgs[i]); err != nil {
					log.Errorf("消费基础告警消息失败，跳过: %v, MsgId: %s", err, msgs[i].MsgId)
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

// HandleMessage processes a basic alarm payload from any message transport.
func HandleMessage(ctx context.Context, srv srv_interface.Service, body []byte) error {
	message := string(body)
	log.Infof("====>消费操作告警请求的消息: %s", message)

	// 解析JSON为map获取code
	var mapData map[string]interface{}
	if err := json.Unmarshal([]byte(message), &mapData); err != nil {
		log.Errorf("解析消息为map失败: %v, 消息: %s", err, message)
		return err
	}

	// 获取code字段
	codeInterface, ok := mapData["code"]
	if !ok {
		log.Errorf("告警的MQ消息中缺少code字段! MQ消息: %s", message)
		return nil
	}

	code, ok := codeInterface.(string)
	if !ok {
		log.Errorf("告警的MQ消息中code字段类型错误! MQ消息: %s", message)
		return nil
	}

	// 只处理OPERATION类型的消息
	if code == "OPERATION" {
		return handleBasicMessage(ctx, srv, message)
	}

	log.Errorf("告警的MQ消息中功能码(code:%s)不支持! MQ消息: %s", code, message)
	return nil
}

// handleBasicMessage 处理基础告警消息
func handleBasicMessage(ctx context.Context, srv srv_interface.Service, message string) error {
	// 解析消息
	var basicAlarmMqReqInfo api.BasicAlarmMqReqInfo
	if err := json.Unmarshal([]byte(message), &basicAlarmMqReqInfo); err != nil {
		log.Errorf("解析消息失败! 消息=%s, 错误: %v", message, err)
		return err
	}

	// 检查data字段是否为空
	if basicAlarmMqReqInfo.Data == nil {
		log.Errorf("告警的MQ消息中data字段为空! MQ消息: %s", message)
		return nil
	}

	// 检查equipmentMrid是否为空
	if basicAlarmMqReqInfo.Data.EquipmentMrid == nil || *basicAlarmMqReqInfo.Data.EquipmentMrid == "" {
		log.Warnf("告警的MQ消息中equipmentMrid为空，跳过处理! MQ消息: %s", message)
		return nil
	}

	// 获取BasicAlarmService
	basicAlarmService := srv.BasicAlarmService()

	// 构建基础告警对象
	// 使用雪花算法生成ID（与Java的IdUtil.getSnowflake().nextIdStr()对应）
	snowflakeID, err := idGenerator.NextID()
	if err != nil {
		log.Errorf("生成雪花ID失败: %v", err)
		return err
	}

	basicAlarm := &t_basic_alarm.TBasicAlarm{
		Id: fmt.Sprintf("%d", snowflakeID), // 将int64转换为字符串
	}

	// 从MQ消息中复制数据
	if basicAlarmMqReqInfo.Data.AlarmLevel != nil {
		basicAlarm.AlarmLevel = *basicAlarmMqReqInfo.Data.AlarmLevel
	}
	if basicAlarmMqReqInfo.Data.AlarmState != nil {
		basicAlarm.AlarmState = *basicAlarmMqReqInfo.Data.AlarmState
	}
	if basicAlarmMqReqInfo.Data.AlarmType != nil {
		basicAlarm.AlarmType = *basicAlarmMqReqInfo.Data.AlarmType
	}
	if basicAlarmMqReqInfo.Data.AlarmValue != nil {
		basicAlarm.AlarmValue = *basicAlarmMqReqInfo.Data.AlarmValue
	}
	if basicAlarmMqReqInfo.Data.EquipmentMrid != nil {
		basicAlarm.EquipmentMrid = *basicAlarmMqReqInfo.Data.EquipmentMrid
	}
	if basicAlarmMqReqInfo.Data.EquipmentName != nil {
		basicAlarm.EquipmentName = *basicAlarmMqReqInfo.Data.EquipmentName
	}
	if basicAlarmMqReqInfo.Data.StationMrid != nil {
		basicAlarm.StationMrid = *basicAlarmMqReqInfo.Data.StationMrid
	}
	if basicAlarmMqReqInfo.Data.FeederMrid != nil {
		basicAlarm.FeederMrid = *basicAlarmMqReqInfo.Data.FeederMrid
	}
	if basicAlarmMqReqInfo.Data.GraphId != nil {
		basicAlarm.GraphId = *basicAlarmMqReqInfo.Data.GraphId
	}
	if basicAlarmMqReqInfo.Data.OperationType != nil {
		basicAlarm.OperationType = *basicAlarmMqReqInfo.Data.OperationType
	}
	if basicAlarmMqReqInfo.Data.OperatorName != nil {
		basicAlarm.OperatorName = *basicAlarmMqReqInfo.Data.OperatorName
	}
	if basicAlarmMqReqInfo.Data.PublishFlag != nil {
		basicAlarm.PublishFlag = *basicAlarmMqReqInfo.Data.PublishFlag
	}
	if basicAlarmMqReqInfo.Data.RadioAreaMrid != nil {
		basicAlarm.RadioAreaMrid = *basicAlarmMqReqInfo.Data.RadioAreaMrid
	}
	if basicAlarmMqReqInfo.Data.SubregionMrid != nil {
		basicAlarm.SubregionMrid = *basicAlarmMqReqInfo.Data.SubregionMrid
	}
	if basicAlarmMqReqInfo.Data.Time != nil {
		basicAlarm.AlarmTime = *basicAlarmMqReqInfo.Data.Time
	}
	if basicAlarmMqReqInfo.Data.Desc != nil {
		basicAlarm.AlarmDesc = *basicAlarmMqReqInfo.Data.Desc
	}

	// 设置来源
	if basicAlarmMqReqInfo.Source != nil {
		basicAlarm.Source = *basicAlarmMqReqInfo.Source
	}

	// 设置告警描述（如果为空则设置为空字符串）
	if basicAlarm.AlarmDesc == "" {
		basicAlarm.AlarmDesc = ""
	}

	// 查询是否有未复归的告警操作（alarmState=1表示未复归）
	condition := map[string]interface{}{
		"equipment_mrid": basicAlarm.EquipmentMrid,
		"alarm_state":    1, // 未复归状态
		"operation_type": basicAlarm.OperationType,
	}

	// 需要创建一个gin.Context来调用GetOne方法
	// 因为消费者是异步任务，没有HTTP请求上下文
	ginCtx := &gin.Context{}
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "", nil)
	ginCtx.Request = req

	basicAlarmAlready, err := basicAlarmService.GetOne(ginCtx, condition)
	if err != nil {
		log.Errorf("查询未复归告警失败: %v", err)
		return err
	}

	if basicAlarmAlready != nil {
		// 如果有未复归告警，将其复归（设置alarmState=0）
		basicAlarmAlready.AlarmState = 0
		basicAlarmAlready.AlarmEndTime = basicAlarm.AlarmTime // 设置告警复归时间

		if _, err := basicAlarmService.Update(ginCtx, basicAlarmAlready); err != nil {
			log.Errorf("更新告警复归状态失败: %v", err)
			return err
		}
		log.Infof("告警已复归，设备MRID: %s", basicAlarm.EquipmentMrid)
	} else {
		// 如果没有未复归告警，设置alarmState=1并保存新告警
		basicAlarm.AlarmState = 1

		if _, err := basicAlarmService.Save(ginCtx, basicAlarm); err != nil {
			log.Errorf("保存新告警失败: %v", err)
			return err
		}
		log.Infof("新告警已保存，设备MRID: %s", basicAlarm.EquipmentMrid)
	}

	return nil
}

// Consume 注册基础告警消费者
func Consume(ctx context.Context, c *rocketmqclient.Client, srv srv_interface.Service) error {
	log.Infof("监听主题: %s, 消费者组: %s", common.MQTOPIC_ZNYFK_BASIC_ALARM, common.MQ_CONSUMERGROUP_ZNYFK_BASIC_ALARM)

	// 使用自定义handler
	h := handler(srv)

	// 使用 rocketmqx.WithConsumerGroupName 指定消费者组
	// 使用 rocketmqx.WithTagExpression 指定标签表达式（* 表示消费所有标签）
	err := c.Consumer(ctx, common.MQTOPIC_ZNYFK_BASIC_ALARM, h,
		rocketmqx.WithConsumerGroupName(common.MQ_CONSUMERGROUP_ZNYFK_BASIC_ALARM),
		rocketmqx.WithTagExpression("*"),
	)
	if err != nil {
		return err
	}

	return nil
}
