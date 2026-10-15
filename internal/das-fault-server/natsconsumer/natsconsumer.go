package natsconsumer

import (
	"fmt"

	"git.utapp.cn/das-go/internal/das-fault-server/constant"
	"git.utapp.cn/das-go/internal/pkg/message"
)

func RegisterConsumers(registry *message.NATSConsumerRegistry) error {
	if err := registry.Register(message.ConsumerConfig{
		Subject:      constant.FaultYxChangeTopic,
		QueueGroup:   constant.YXConsumerGroup,
		Handler:      handleYxChangeFault,
		UseJetStream: false,
		ManualAck:    false,
	}); err != nil {
		return fmt.Errorf("注册遥信变位消费者失败: %w", err)
	}

	if err := registry.Register(message.ConsumerConfig{
		Subject:      constant.FaultYxChangeTopic,
		QueueGroup:   constant.YXConsumerGroupSave,
		Handler:      saveYxChangeSignal,
		UseJetStream: false,
		ManualAck:    false,
	}); err != nil {
		return fmt.Errorf("注册遥信变位消费者失败: %w", err)
	}

	return nil
}
