package natsconsumer

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/pkg/message"
)

const (
	TopicA            = "TopicA"
	TopicB            = "TopicB"
	Topic_ZNYFK_YXCHG = common.BLACK_START_MESSAGE_YXCHG //遥信变位主题
)
const (
	ConsumerGroup             = "das-config-consumer"
	BLACK_START_CONSUMERGROUP = common.BLACK_START_CONSUMERGROUP //黑启动消费组
	UIOT_YXCHG_CONSUMERGROUP  = "UIOT_YXCHG_CONSUMERGROUP"       //遥信变位发送给前端消费组
)

func RegisterConsumers(registry *message.NATSConsumerRegistry) error {
	if err := registry.Register(message.ConsumerConfig{
		Subject:      TopicA,
		QueueGroup:   ConsumerGroup,
		Handler:      handleBasicAlarm,
		UseJetStream: false,
		ManualAck:    false,
	}); err != nil {
		return fmt.Errorf("注册基础告警消费者失败: %w", err)
	}

	if err := registry.Register(message.ConsumerConfig{
		Subject:      TopicB,
		QueueGroup:   ConsumerGroup,
		Handler:      handleFrequentAlarm,
		UseJetStream: false,
		ManualAck:    false,
	}); err != nil {
		return fmt.Errorf("注册频繁告警消费者失败: %w", err)
	}
	if err := registry.Register(message.ConsumerConfig{
		Subject:      Topic_ZNYFK_YXCHG,
		QueueGroup:   BLACK_START_CONSUMERGROUP,
		Handler:      handleBlackStartOffGrid,
		UseJetStream: false,
		ManualAck:    false,
	}); err != nil {
		return fmt.Errorf("注册黑启动遥信变位消费者失败: %w", err)
	}
	if err := registry.Register(message.ConsumerConfig{
		Subject:      Topic_ZNYFK_YXCHG,
		QueueGroup:   UIOT_YXCHG_CONSUMERGROUP,
		Handler:      handleUIOTYXCHG,
		UseJetStream: false,
		ManualAck:    false,
	}); err != nil {
		return fmt.Errorf("注册发送遥信变位消费者失败: %w", err)
	}
	return nil
}
