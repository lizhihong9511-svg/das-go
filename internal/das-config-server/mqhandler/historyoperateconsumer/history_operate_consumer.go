// @File history_operate_consumer.go
// @Description 历史操作记录MQ消费者
// @Author  AI Assistant (converted from Java)
// @Create  2026/05/06
// @Note    对应Java: HistoryOperateComsumer.java

// 最小化部署第一版不需要，还没加上运行操作的业务，后续如果加上运行操作，再次基础上修改就行，或者运行操作的服务自己存。
package historyoperateconsumer

import (
	"context"
	"encoding/json"
	"net/http"

	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/enums/operate_type_enum"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_history_operate"
	"git.utapp.cn/das-go/internal/das-config-server/mqtthandler"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store/rocketmqclient"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/queue/rocketmqx"
	"github.com/apache/rocketmq-client-go/v2/consumer"
	"github.com/apache/rocketmq-client-go/v2/primitive"
	"github.com/gin-gonic/gin"
)

const (
	// ConsumerGroup 消费者组名称
	ConsumerGroup = common.MQ_CONSUMERGROUP_ZNYFK_HISTORY_OPERATE
	// Topic 消息主题
	Topic = common.MQTOPIC_ZNYFK_HISTORY
	// TagExpression TAG表达式
	TagExpression = common.MQTAG_OPERATE
	// CodeAddHistoryOperate 添加历史操作的功能码
	CodeAddHistoryOperate = "ADD_HISTORY_OPERATE"
	// KeyCode 消息中的code字段名
	KeyCode = "code"
)

var handler func(srv srv_interface.Service) func(ctx context.Context, msgs ...*primitive.MessageExt) (consumer.ConsumeResult, error)

func init() {
	handler = func(srv srv_interface.Service) func(ctx context.Context, msgs ...*primitive.MessageExt) (consumer.ConsumeResult, error) {
		return func(ctx context.Context, msgs ...*primitive.MessageExt) (consumer.ConsumeResult, error) {
			for _, msg := range msgs {
				if err := handleMessage(ctx, srv, msg); err != nil {
					log.Errorf("消费历史操作消息失败，跳过: %v, MsgId: %s", err, msg.MsgId)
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

// HandleMessage processes a history operate payload from any message transport.
func HandleMessage(ctx context.Context, srv srv_interface.Service, body []byte) error {
	message := string(body)

	log.Debugf("历史操作请求的MQ消息: %s", message)

	// 解析JSON为Map获取code字段
	var mapData map[string]interface{}
	if err := json.Unmarshal([]byte(message), &mapData); err != nil {
		log.Errorf("解析MQ消息失败: %v, 消息: %s", err, message)
		return err
	}

	// 获取code字段
	code, ok := mapData[KeyCode].(string)
	if !ok || code == "" {
		log.Errorf("历史操作的MQ消息中code参数为空! MQ消息: %s", message)
		return nil
	}

	// 根据code处理不同的业务逻辑
	if code == CodeAddHistoryOperate {
		return addHistoryOperate(ctx, srv, message)
	} else {
		log.Errorf("历史操作的MQ消息中功能码(code:%s)不支持! MQ消息: %s", code, message)
		return nil
	}
}

// addHistoryOperate 添加历史操作记录
// 对应Java: addHistoryOperate(String message)
func addHistoryOperate(ctx context.Context, srv srv_interface.Service, message string) error {
	// 解析消息
	var historyOperateMqReqInfo *api.HistoryOperateMqReqInfo
	if err := json.Unmarshal([]byte(message), &historyOperateMqReqInfo); err != nil {
		log.Errorf("解析消息失败! 消息=%s, 错误=%v", message, err)
		return nil
	}

	// 检查解析结果
	if len(historyOperateMqReqInfo.Data) == 0 {
		log.Errorf("发送的请求消息没有data数据, %s", message)
		return nil
	}

	// 获取Service
	historyOperateService := srv.HistoryOperateService()
	if historyOperateService == nil {
		log.Errorf("HistoryOperateService未初始化")
		return nil
	}

	// 处理每条操作记录
	var operateList []*t_history_operate.THistoryOperate

	// 获取ID生成器
	idGenerator := utils.NewSnowflake52Generator(0)

	for _, tHistoryOperate := range historyOperateMqReqInfo.Data {
		// 操作人存法收敛：系统身份一律落标识（@@DISPATCH@@），真实用户名原样保留。
		// 上游可能发中文名或标识，这里统一；存量数据仍是中文名，读取侧双兼容即可共存。
		tHistoryOperate.Operator = common.CanonicalSystemOperator(tHistoryOperate.Operator)

		// 生成ID
		id, err := idGenerator.NextID()
		if err != nil {
			log.Errorf("生成ID失败: %v", err)
			continue
		}
		tHistoryOperate.Id = id

		// 处理操作类型
		if tHistoryOperate.Type != 0 {
			// 获取操作类型枚举
			operateTypeEnum := operate_type_enum.FromValue(tHistoryOperate.Type)
			if operateTypeEnum != nil {
				tHistoryOperate.TypeText = operateTypeEnum.Name
			}

			// 增加业务：推送人工置数置位SOE
			// 对应Java: OperateTypeEnum.Set.getValue()
			if tHistoryOperate.Type == operate_type_enum.Set.Value {
				operateList = append(operateList, tHistoryOperate)
			}
		} else {
			log.Errorf("操作记录类型未知！消息: %s", message)
		}
	}

	// 批量保存历史操作记录
	// 创建有效的 gin.Context 用于 Service 层调用
	ginCtx := &gin.Context{}
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, "", nil)
	ginCtx.Request = req
	success, err := historyOperateService.SaveBatch(ginCtx, historyOperateMqReqInfo.Data)
	if err != nil || !success {
		log.Errorf("保存历史操作记录失败！记录: %v, 错误: %v", historyOperateMqReqInfo.Data, err)
		return err
	}

	log.Infof("保存历史操作记录成功！历史操作记录: %v", historyOperateMqReqInfo.Data)

	// 发送MQTT消息
	mqttSender := mqtthandler.NewHistoryMQTTSender()

	// 发送历史操作记录
	if err := mqttSender.SendHistoryOperate(ctx, historyOperateMqReqInfo.Data); err != nil {
		log.Errorf("发送历史操作MQTT消息失败: %v", err)
	}

	// 发送SOE告警（仅针对人工置数类型）
	if len(operateList) > 0 {
		if err := mqttSender.SendSoeAlarm(ctx, operateList); err != nil {
			log.Errorf("发送SOE告警MQTT消息失败: %v", err)
		}
	}

	return nil
}

// Consume 注册历史操作记录消费者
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
