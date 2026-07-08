package natsconsumer

import (
	"fmt"
	"git.utapp.cn/das-go/internal/pkg/message"
)

const (
	TopicA = "TopicA"
	TopicB = "TopicB"
)
const ConsumerGroup = "das-config-consumer"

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
	return nil
}
