package natsconsumer

import (
	"fmt"

	"git.utapp.cn/das-go/internal/pkg/message"
)

const (
	FaultYxChangeTopic = "ZNYFK_DTCHG_FAULT"
	ConsumerGroupFA    = "das-fault-consumer-fa"
	ConsumerGroupSave  = "das-fault-consumer-save"
)

func RegisterConsumers(registry *message.NATSConsumerRegistry) error {
	if err := registry.Register(message.ConsumerConfig{
		Subject:      FaultYxChangeTopic,
		QueueGroup:   ConsumerGroupFA,
		Handler:      handleYxChangeFault,
		UseJetStream: false,
		ManualAck:    false,
	}); err != nil {
		return fmt.Errorf("注册遥信变位消费者失败: %w", err)
	}

	if err := registry.Register(message.ConsumerConfig{
		Subject:      FaultYxChangeTopic,
		QueueGroup:   ConsumerGroupSave,
		Handler:      saveYxChangeSignal,
		UseJetStream: false,
		ManualAck:    false,
	}); err != nil {
		return fmt.Errorf("注册遥信变位消费者失败: %w", err)
	}

	return nil
}
