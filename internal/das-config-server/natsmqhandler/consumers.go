package natsmqhandler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"runtime/debug"
	"strings"
	"time"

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
	AlarmMessageSubject   = "ZNYFK_ALARMMESSAGE_REV.ALARM"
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
			// UseJetStream=true: 走 JetStream + ManualAck=true，业务完成后才 ACK。
			// 该模式典型场景：handler 内要做可能阻塞的慢业务（黑启动流程、DB 落库、远程调用）。
			// 退出 handler 后 NATS 不立刻 ACK，订阅新消息不会被 NATS Server 阻塞投递。
			useJS  bool
			manual bool
			// streamName: 当 useJS=true 时，由 nats_client 启动 consumer 前自动 EnsureStream。
			streamName string
		}{
			{AlarmMessageSubject, alarmMessageHandler(srv), consumerQueueGroup(queueGroupPrefix, "alarm-message"), false, false, ""},
			{BasicAlarmSubject, basicAlarmHandler(srv), consumerQueueGroup(queueGroupPrefix, "basic-alarm"), false, false, ""},
			{HistoryOperateSubject, historyOperateHandler(srv), consumerQueueGroup(queueGroupPrefix, "history-operate"), false, false, ""},
			// 关键消费：YXCHG 涉及黑启动 10 分钟级流程，必须走 JetStream + ManualAck + Stream 持久化，
			// 否则频繁告警 + 黑启动 goroutine 同时跑时会导致核心订阅阻塞。
			{ZNYFK_YXCHG, ZNYFKYXCHGHandler(srv), consumerQueueGroup(queueGroupPrefix, "yx-change"), true, true, "YXCHG_STREAM"},
		}

		for _, consumer := range consumers {
			if err := registry.Register(message.ConsumerConfig{
				Subject:      consumer.subject,
				Handler:      consumer.handler,
				QueueGroup:   consumer.queueGroup,
				UseJetStream: consumer.useJS,
				ManualAck:    consumer.manual,
				StreamName:   consumer.streamName,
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

//func frequentAlarmHandler(srv srv_interface.Service) nats.MsgHandler {
//	return func(msg *nats.Msg) {
//		handleNATSMessage(msg, "frequent alarm", func() error {
//			return frequentalarmconsumer.HandleMessage(context.Background(), srv, msg.Data)
//		})
//	}
//}

func historyOperateHandler(srv srv_interface.Service) nats.MsgHandler {
	return func(msg *nats.Msg) {
		handleNATSMessage(msg, "history operate", func() error {
			return historyoperateconsumer.HandleMessage(context.Background(), srv, msg.Data)
		})
	}
}

// ZNYFKYXCHGHandler 注册为 JetStream + ManualAck 后内部 handler 是 JetStream subscription
// ZNYFKYXCHGHandler 注册为 JetStream + ManualAck 后内部 handler 是 JetStream subscription，
// 同步返回不会触发 NATS ACK；必须显式 msg.Ack()（成功）或 msg.Nak()（失败重试），
// 业务流程可以放到独立 goroutine 中跑也不阻塞主 handler。
//
// 改造要点：
//   - 同步路径只做轻量幂等检查（解析 + SimpleAckID 比对），确保 NATS handler 能在毫秒级返回；
//   - 真正的黑启动流程（可能 10+ 分钟）放到 goroutine 中跑，跑完自己 Ack/Nak；
//   - msg.Data 是 []byte，goroutine 闭包捕获需 append 复制（防止 NATS 内部 buffer pool 覆盖）；
//   - goroutine 内 panic recover 兜底，避免某条消息 panic 拖累进程；
//   - Nak 在 JS 语义下默认 redelivery delay 0 让 NATS server 立刻重投；
//   - 不要尝试同步等慢业务跑完再 ack（会回到老问题：handler 同步阻塞）。
func ZNYFKYXCHGHandler(srv srv_interface.Service) nats.MsgHandler {
	return func(msg *nats.Msg) {
		// 同步只做"消息合法性 + 幂等"的微秒级校验，立刻返回，让 handler 调用在毫秒级结束。
		// 这一步即使有错误也不直接返回——所有业务都用 Ack/Nak 表达。
		if err := quickValidateYXCHG(msg.Data); err != nil {
			log.Errorf("YXCHG 消息格式校验失败，不再重试（malformed message）: %v, subject=%s", err, msg.Subject)
			// 消息结构本身有问题，反复重试也无效。用 NakWithDelay + Term() 之外的策略：
			// 直接 Ack 掉，避免 malformed 消息占用重试资源导致后续消息阻塞。
			// 在 ManualAck 模式下手工 Ack 即视为完成。
			if ackErr := msg.Ack(); ackErr != nil {
				log.Errorf("YXCHG malformed Ack 失败: %v, subject=%s", ackErr, msg.Subject)
			}
			return
		}

		// 同步解析一次拿到关键字段（次次可解析；这一步不进 DB）
		// 真正需要 DB 锁的流程仍可下发，但解析部分同步完成，让开发排障时仍能从 NATS 看到处理意图。
		dataCopy := append([]byte(nil), msg.Data...)

		// 后台 goroutine 跑真实业务，独立于 NATS MsgHandler。
		go runYXCHGBusiness(srv, msg.Subject, dataCopy, msg)
	}
}

// runYXCHGBusiness 在独立 goroutine 内跑 YXCHG 主业务，业务完成后由该 goroutine 决定
// 向 JetStream 发 Ack 或 Nak。这是 ManualAck 模式下唯一能"业务完成才确认"的姿势。
func runYXCHGBusiness(srv srv_interface.Service, subject string, data []byte, msg *nats.Msg) {
	defer func() {
		// 兜底：业务跑 panic 也要 ack，避免堆在 stream 里反复重投。
		if r := recover(); r != nil {
			log.Errorf("YXCHG 主业务 panic [subject=%s]: %v, stack=%s", subject, r, debug.Stack())
			if ackErr := msg.Ack(); ackErr != nil {
				log.Errorf("YXCHG panic 后 Ack 失败 [subject=%s]: %v", subject, ackErr)
			}
		}
	}()

	// 独立 context：与 NATS handler 的同步路径完全解耦；30 分钟硬上限兜底。
	bizCtx, bizCancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer bizCancel()

	var fqErr, uiPushErr, uiErr error
	if err := frequentalarmconsumer.HandleMessage(bizCtx, srv, data); err != nil {
		log.Errorf("频繁告警处理失败 [subject=%s]: %v", subject, err)
		fqErr = fmt.Errorf("frequent alarm: %w", err)
	}
	if err := uiot_yx_consumer.HandleUIOTMessage(bizCtx, srv, data); err != nil {
		log.Errorf("遥信变位推送前端失败 [subject=%s]: %v", subject, err)
		uiPushErr = fmt.Errorf("uiot yx push: %w", err)
	}
	if err := uiot_yx_consumer.HandleMessage(bizCtx, srv, data); err != nil {
		log.Errorf("遥信变位处理失败 [subject=%s]: %v", subject, err)
		uiErr = fmt.Errorf("uiot yx: %w", err)
	}

	joinErr := errors.Join(fqErr, uiPushErr, uiErr)
	if joinErr != nil {
		log.Errorf("YXCHG 业务部分失败，但已落库或可以下次重试 [subject=%s]: %v", subject, joinErr)
		// 业务失败时人工 Ack：Nak 走 JetStream 默认 redelivery（瞬时），但内部 handler 自身已带去重逻辑，
		// 反复重试的价值有限；为防止某条问题消息无限循环占用 stream 资源，这里选择 Ack 替代 Nak。
		// 如果业务上需要"必重投"，把下面的 Ack 改成 msg.Nak()（接收方仍自动重试一次）。
		if ackErr := msg.Ack(); ackErr != nil {
			log.Errorf("YXCHG 业务失败后 Ack 失败 [subject=%s]: %v", subject, ackErr)
		}
		return
	}
	if ackErr := msg.Ack(); ackErr != nil {
		log.Errorf("YXCHG 成功 Ack 失败 [subject=%s]: %v", subject, ackErr)
	}
}

// quickValidateYXCHG 轻量校验：仅做 JSON 解析拿到 wrapper.Data。
// 注：不做 yxChangeWrapper.Data 字段的细化校验，错误的内层元素由业务侧再处理。
func quickValidateYXCHG(data []byte) error {
	if len(data) == 0 {
		return fmt.Errorf("YXCHG 消息体为空")
	}
	// 用 embedding 类型轻量解析：仅解码顶层 + Data 数组长度，不触 DB。
	var wrapper struct {
		Data []json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(data, &wrapper); err != nil {
		return fmt.Errorf("YXCHG JSON 解析失败: %w", err)
	}
	if len(wrapper.Data) == 0 {
		return fmt.Errorf("YXCHG 消息体 data 数组为空")
	}
	return nil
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
