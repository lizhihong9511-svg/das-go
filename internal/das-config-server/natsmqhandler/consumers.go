package natsmqhandler

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"git.utapp.cn/das-go/internal/das-config-server/mqhandler/alarmmessageconsumer"
	"git.utapp.cn/das-go/internal/das-config-server/mqhandler/basicalarmconsumer"
	"git.utapp.cn/das-go/internal/das-config-server/mqhandler/frequentalarmconsumer"
	"git.utapp.cn/das-go/internal/das-config-server/mqhandler/historyoperateconsumer"
	"git.utapp.cn/das-go/internal/das-config-server/mqhandler/uiot_yx_consumer"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/message"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/nats-io/nats.go"
)

const (
	AlarmMessageSubject   = "ZNYFK_ALARMMESSAGE_REV"
	BasicAlarmSubject     = "BASIC_ALARM"
	FrequentAlarmSubject  = "ZNYFK_DTCHG.YXCHG"
	HistoryOperateSubject = "ZNYFK_HISTORY.OPERATE"
	ZNYFK_YXCHG           = "ZNYFK_DTCHG.YXCHG"

	defaultQueueGroupPrefix = "das-config-consumer"
)

type consumerReply struct {
	Subject string `json:"subject"`
	Success bool   `json:"success"`
	Error   string `json:"error,omitempty"`
}

// RegisterConsumers registers NATS counterparts for the RocketMQ business consumers.
func RegisterConsumers(srv srv_interface.Service) func(*message.NATSConsumerRegistry) error {
	return func(registry *message.NATSConsumerRegistry) error {
		queueGroupPrefix := registry.DefaultQueueGroup()
		consumers := []struct {
			subject    string
			handler    nats.MsgHandler
			queueGroup string
		}{
			{AlarmMessageSubject, alarmMessageHandler(srv), consumerQueueGroup(queueGroupPrefix, "alarm-message")},
			{BasicAlarmSubject, basicAlarmHandler(srv), consumerQueueGroup(queueGroupPrefix, "basic-alarm")},
			{FrequentAlarmSubject, frequentAlarmHandler(srv), consumerQueueGroup(queueGroupPrefix, "frequent-alarm")},
			{HistoryOperateSubject, historyOperateHandler(srv), consumerQueueGroup(queueGroupPrefix, "history-operate")},
			{ZNYFK_YXCHG, ZNYFKYXCHGHandler(srv), consumerQueueGroup(queueGroupPrefix, "yx-change")},
		}

		for _, consumer := range consumers {
			if err := registry.Register(message.ConsumerConfig{
				Subject:      consumer.subject,
				Handler:      consumer.handler,
				QueueGroup:   consumer.queueGroup,
				UseJetStream: false,
				ManualAck:    false,
			}); err != nil {
				return fmt.Errorf("register NATS consumer [subject=%s]: %w", consumer.subject, err)
			}
		}
		return nil
	}
}

func consumerQueueGroup(prefix, consumerName string) string {
	prefix = strings.Trim(strings.TrimSpace(prefix), "-._")
	if prefix == "" {
		prefix = defaultQueueGroupPrefix
	}
	consumerName = strings.Trim(strings.TrimSpace(consumerName), "-._")
	return prefix + "-" + consumerName
}

func alarmMessageHandler(srv srv_interface.Service) nats.MsgHandler {
	handle := alarmmessageconsumer.NewBodyHandler(srv)
	return func(msg *nats.Msg) {
		handleNATSMessage(msg, "alarm message", func() error {
			return handle(context.Background(), msg.Data)
		})
	}
}

func basicAlarmHandler(srv srv_interface.Service) nats.MsgHandler {
	return func(msg *nats.Msg) {
		handleNATSMessage(msg, "basic alarm", func() error {
			return basicalarmconsumer.HandleMessage(context.Background(), srv, msg.Data)
		})
	}
}

func frequentAlarmHandler(srv srv_interface.Service) nats.MsgHandler {
	return func(msg *nats.Msg) {
		handleNATSMessage(msg, "frequent alarm", func() error {
			return frequentalarmconsumer.HandleMessage(context.Background(), srv, msg.Data)
		})
	}
}

func historyOperateHandler(srv srv_interface.Service) nats.MsgHandler {
	return func(msg *nats.Msg) {
		handleNATSMessage(msg, "history operate", func() error {
			return historyoperateconsumer.HandleMessage(context.Background(), srv, msg.Data)
		})
	}
}
func ZNYFKYXCHGHandler(srv srv_interface.Service) nats.MsgHandler {
	return func(msg *nats.Msg) {
		handleNATSMessage(msg, "ZNYFK_YXCHG", func() error {
			return uiot_yx_consumer.HandleMessage(context.Background(), srv, msg.Data)
		})
	}
}

func handleNATSMessage(msg *nats.Msg, consumerName string, handle func() error) {
	err := handle()
	if err != nil {
		log.Errorf("handle NATS %s failed [subject=%s]: %v", consumerName, msg.Subject, err)
	}

	if msg.Reply == "" {
		return
	}

	reply := consumerReply{
		Subject: msg.Subject,
		Success: err == nil,
	}
	if err != nil {
		reply.Error = err.Error()
	}

	data, marshalErr := json.Marshal(reply)
	if marshalErr != nil {
		log.Errorf("marshal NATS consumer reply failed [subject=%s]: %v", msg.Subject, marshalErr)
		return
	}
	if respondErr := msg.Respond(data); respondErr != nil {
		log.Errorf("respond NATS consumer result failed [subject=%s]: %v", msg.Subject, respondErr)
	}
}
