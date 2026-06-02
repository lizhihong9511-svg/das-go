package faultdeviceyxchangeconsumer

import (
	"context"
	"encoding/json"

	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/das-go/internal/das-fault-server/store/rocketmqclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/queue/rocketmqx"
	"github.com/apache/rocketmq-client-go/v2/consumer"
	"github.com/apache/rocketmq-client-go/v2/primitive"
)

/**
 * @author wangshuo1
 * @time 2026/6/2 13:51
 * @desc
 * @version 1.0
 */

//对应：OnOffrRocketMQListener

const (
	// 消费者组名称
	ConsumerGroup = "FaChangeYXConsumerGroup"
	// 主题名称
	FaultYxChangeTopic = "ZNYFK_DTCHG"
)

var handler = func(ctx context.Context, msgs ...*primitive.MessageExt) (consumer.ConsumeResult, error) {
	for _, msg := range msgs {
		log.Infof("========== 收到消息 ==========\n")
		log.Infof("Topic: %s\n", msg.Topic)
		log.Infof("消息ID: %s\n", msg.MsgId)
		log.Infof("消息内容: %s\n", string(msg.Body))
		log.Infof("重试次数: %d\n", msg.ReconsumeTimes)

		var yxChangeSignal api.YxChangeSignal
		// 反序列化：msg.Body是JSON数组
		err := json.Unmarshal(msg.Body, &yxChangeSignal)
		if err != nil {
			log.Errorf("JSON 解析失败: %v, 原始消息: %s", err, string(msg.Body))
			// 解析失败返回失败，让 RocketMQ 重试（可选）
			return consumer.ConsumeRetryLater, err
		}

		processSignal(yxChangeSignal)

	}

	return consumer.ConsumeSuccess, nil
}

func processSignal(yxChangeSignal api.YxChangeSignal) {
	if yxChangeSignal.Code != "YXCHG" {
		return
	}

	yxItemData := yxChangeSignal.Data
	for _, item := range yxItemData {
		if item.Type != 5 || item.Quality == 0 {
			continue
		}

		var result string
		if len(item.EquipmentMrid) >= 3 {
			result = item.EquipmentMrid[:3]
		} else {
			result = item.EquipmentMrid
		}
		if result == "PD_" {
			log.Infof("----收到遥信变位信息RocketMQ，完整的信息为：%+v", item)
		}

	}

}

func Consume(ctx context.Context, c *rocketmqclient.Client) error {

	topic := FaultYxChangeTopic

	log.Infof("监听主题: %s", topic)
	err := c.Consumer(ctx, topic, handler,
		rocketmqx.WithConsumerGroupName(ConsumerGroup),
		rocketmqx.WithTagExpression("*"),
	)
	if err != nil {
		return err
	}

	c.StartConsumers()

	log.Infof("消费者启动成功，正在监听消息...")
	return nil
}
