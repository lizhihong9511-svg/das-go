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
			// 关键消费：YXCHG 上游 producer 是 core NATS Publish，不是 JetStream。
			// 若用 JetStream Subscribe 同一 subject，消息不会进任何 stream，
			// JS consumer 永远收不到（典型症状：桌面工具 core NATS 能收到，config-server JS 收不到）。
			// 修复：与 dispatch-server / fault-server 保持一致，使用 core NATS 订阅。
			//   - 业务跑独立 goroutine，handler 立即返回，避免阻塞 NATS 读循环；
			//   - 业务失败不靠 NATS 重投（core NATS 没这个机制），由 handler 内部做去重 + 告警 + 落库。
			{ZNYFK_YXCHG, ZNYFKYXCHGHandler(srv), consumerQueueGroup(queueGroupPrefix, "yx-change"), false, false, ""},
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

// ZNYFKYXCHGHandler 注册为 core NATS 订阅（YxChgTopic = "ZNYFK_DTCHG.YXCHG"）。
//
// 重要前提：上游 producer 是 **core NATS Publish**，不走 JetStream stream。
// 因此 consumer 也必须是 core NATS Subscribe（UseJetStream=false）才能收到消息。
// 之前误用 JetStream Subscribe 同一 subject，消息被 NATS 静默丢弃，导致桌面工具能收、
// config-server 收不到（"3 个 handler 都没跑"）。已修正为 core NATS，与 dispatch-server / fault-server
// 的订阅方式保持一致。
//
// 改造要点：
//   - 同步路径只做轻量合法性校验，确保 NATS handler 能在毫秒级返回（core NATS handler
//     同步阻塞会拖累整个 NATS 读循环，进而阻塞整个进程的 NATS 收发）；
//   - 真正的业务（可能 10+ 分钟）放到 goroutine 中跑，避免阻塞 handler；
//   - msg.Data 是 []byte，goroutine 闭包捕获需 append 复制（防止 NATS 内部 buffer pool 覆盖）；
//   - goroutine 内 panic recover 兜底，避免某条消息 panic 拖累进程；
//   - core NATS 模式下 msg.Ack() 是 no-op，业务失败不靠 NATS 重投，由 handler 自身去重 + 告警。
func ZNYFKYXCHGHandler(srv srv_interface.Service) nats.MsgHandler {
	return func(msg *nats.Msg) {
		// 同步只做"消息合法性"的微秒级校验，立刻返回，让 handler 调用在毫秒级结束。
		if err := quickValidateYXCHG(msg.Data); err != nil {
			log.Errorf("YXCHG 消息格式校验失败,丢弃该消息 (malformed message): %v, subject=%s", err, msg.Subject)
			// core NATS 模式没有 Ack 概念；malformed 消息直接丢弃即可。
			return
		}

		// 同步解析一次拿到关键字段（这一步不进 DB），让开发排障时仍能从 NATS 看到处理意图。
		dataCopy := append([]byte(nil), msg.Data...)

		// 后台 goroutine 跑真实业务，独立于 NATS MsgHandler。
		go runYXCHGBusiness(srv, msg.Subject, dataCopy, msg)
	}
}

// runYXCHGBusiness 在独立 goroutine 内跑 YXCHG 主业务。
//
// 模式：core NATS 订阅（UseJetStream=false）。msg.Ack() 在 core NATS 模式下是 no-op，
// 这里调用 msg.Ack() 仅作"未来切回 JetStream 时兼容"占位；当前不依赖 NATS 确认语义。
//
// 业务失败处理：
//   - core NATS 没有重投机制，业务侧需自己保证"至少一次"语义（去重表 + 失败告警）；
//   - 频繁告警 / UIOT 推送 / UIOT 主表三者中任一失败，仅记日志，不影响 goroutine 继续跑。
//   - 不能在业务成功路径上同步等所有 handler 跑完才返回（会重新引入 handler 同步阻塞问题）。
func runYXCHGBusiness(srv srv_interface.Service, subject string, data []byte, msg *nats.Msg) {
	defer func() {
		// 兜底：业务跑 panic 也要打 log，避免某条消息 panic 后无人知晓。
		if r := recover(); r != nil {
			log.Errorf("YXCHG 主业务 panic [subject=%s]: %v, stack=%s", subject, r, debug.Stack())
		}
	}()

	// 独立 context：与 NATS handler 的同步路径完全解耦；30 分钟硬上限兜底。
	bizCtx, bizCancel := context.WithTimeout(context.Background(), 30*time.Minute)
	defer bizCancel()
	log.Infof("收到遥信变位消息，主题：ZNYFK_DTCHG.YXCHG")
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
		log.Errorf("YXCHG 业务部分失败 [subject=%s]: %v", subject, joinErr)
		// core NATS 模式下消息已"消费"过；不重投。由 handler 自身保证"至少一次"语义。
		return
	}
	// core NATS 模式下 msg.Ack() 是 no-op；保留调用是"未来切回 JetStream 时兼容"。
	_ = msg.Ack()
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
