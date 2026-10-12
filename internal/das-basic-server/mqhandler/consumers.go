package mqhandler

import (
	"git.utapp.cn/das-go/internal/das-basic-server/store/database"
	"git.utapp.cn/das-go/internal/pkg/message"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/nats-io/nats.go"
)

// RegisterNATSConsumers 注册 das-basic-server 的所有 NATS 消费者
func RegisterNATSConsumers(registry *message.NATSConsumerRegistry) error {
	log.Info("开始注册 das-basic-server NATS 消费者...")

	// 获取 repository
	store, err := database.GetRDSFactory()
	if err != nil {
		return err
	}

	// 注册遥信封锁解锁响应消费者
	yxLockHandler := NewYxYcLockHandler(store.HistoryOperateRepository())
	if err := registry.Register(message.ConsumerConfig{
		Subject:    YxYcLockTopic,
		QueueGroup: YxYcLockConsumerGroup,
		Handler:    func(msg *nats.Msg) { yxLockHandler.Handle(msg) },
	}); err != nil {
		return err
	}

	// 注册人工置数置位响应消费者
	yxYcSetValueHandler := NewYxYcSetValueHandler(store.HistoryOperateRepository())
	if err := registry.Register(message.ConsumerConfig{
		Subject:    YxYcSetValueTopic,
		QueueGroup: YxYcSetValueConsumerGroup,
		Handler:    func(msg *nats.Msg) { yxYcSetValueHandler.Handle(msg) },
	}); err != nil {
		return err
	}

	// 注册挂牌/摘牌响应消费者
	hangtagHandler := NewHangtagHandler(store.HistoryOperateRepository())
	if err := registry.Register(message.ConsumerConfig{
		Subject:    HangtagTopic,
		QueueGroup: HangtagConsumerGroup,
		Handler:    func(msg *nats.Msg) { hangtagHandler.Handle(msg) },
	}); err != nil {
		return err
	}

	log.Info("das-basic-server NATS 消费者注册完成")
	return nil
}
