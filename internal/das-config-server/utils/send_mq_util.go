package utils

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/api/alarm_mq"
	"git.utapp.cn/das-go/internal/das-config-server/api/alarm_rpc"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/enums/alarm_info_code"
	"git.utapp.cn/das-go/internal/das-config-server/store/rocketmqclient"
	"git.utapp.cn/das-go/internal/pkg/message"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/queue/rocketmqx"
	"github.com/apache/rocketmq-client-go/v2/primitive"
)

// jetStreamSubjects 列举已经在 JetStream 上注册、并要求走 PublishJetStream 的 subject 名。
// 这些 subject 必须用 JetStream Publish 才能落到 stream，否则订阅拿不到。
//
// 注意：consumer 端位于 internal/das-config-server/natsmqhandler/consumers.go ZNYFKYXCHGHandler。
var jetStreamSubjects = map[string]struct{}{
	"ZNYFK_DTCHG.YXCHG": {},
}

// isJetStreamSubject 判定 subject 是否走 JetStream。
func isJetStreamSubject(subject string) bool {
	_, ok := jetStreamSubjects[subject]
	return ok
}

// payloadBytes 把 payload 序列化到 []byte 用于 JetStream Publish。
func payloadBytes(_ context.Context, payload interface{}) []byte {
	switch v := payload.(type) {
	case nil:
		return nil
	case string:
		return []byte(v)
	case []byte:
		return v
	default:
		b, err := json.Marshal(v)
		if err != nil {
			log.Errorf("序列化 payload 失败: %v", err)
			return nil
		}
		return b
	}
}

// SendMQUtil 发送MQ消息工具类
type SendMQUtil struct {
	mqClient *rocketmqclient.Client
}

func NewSendMQUtil() *SendMQUtil {
	util := &SendMQUtil{}

	// NATS is initialized before its consumers are registered. Do not probe
	// RocketMQ when the active message transport is already available.
	if natsClient, err := message.GetNATSClient(); err == nil && natsClient.IsConnected() {
		return util
	}

	mqClient, err := rocketmqclient.GetClientIns(nil)
	if err != nil {
		log.Debugf("消息发布客户端尚未初始化: %v", err)
		return util
	}
	util.mqClient = mqClient
	return util
}

// SendToMQ 通用发送消息到MQ的方法(异步发送)
func (s *SendMQUtil) SendToMQ(payload interface{}, topic string, info interface{}) {
	if s == nil {
		log.Error("消息发送工具未初始化")
		return
	}
	if payload == nil || strings.TrimSpace(topic) == "" {
		log.Errorf("发送消息失败,主题或消息为空,topic=%s,info=%v", topic, info)
		return
	}

	ctx := context.Background()
	if natsClient, err := message.GetNATSClient(); err == nil && natsClient.IsConnected() {
		subject := natsSubject(topic)
		// 关键：如果 subject 已经在 JetStream stream 上注册，必须用 PublishJetStream，
		// 否则消息走 core NATS 不会落到 stream 里，订阅 JS persistence 拿不到，导致业务丢失。
		// 这里采用 heuristic：subject 在已知的 JS 名单中（YXCHG_STREAM）就走 JS。
		if isJetStreamSubject(subject) {
			if _, err := natsClient.PublishJetStream(ctx, subject, payloadBytes(ctx, payload)); err != nil {
				log.Errorf("发送消息到 NATS JetStream 失败,subject=%s,info=%v,error=%v", subject, info, err)
				return
			}
			log.Debugf("发送消息到 NATS JetStream 成功,subject=%s,info=%v", subject, info)
			return
		}
		if err := natsClient.PublishData(ctx, subject, payload); err != nil {
			log.Errorf("发送消息到NATS失败,subject=%s,info=%v,error=%v", subject, info, err)
			return
		}
		log.Debugf("发送消息到NATS成功,subject=%s,info=%v", subject, info)
		return
	}

	mqClient := s.mqClient
	if mqClient == nil {
		var err error
		mqClient, err = rocketmqclient.GetClientIns(nil)
		if err != nil {
			log.Errorf("没有可用的NATS或RocketMQ发布客户端,topic=%s,info=%v,error=%v", topic, info, err)
			return
		}
	}

	msg := &rocketmqx.Message{
		Topic:    topic,
		BodyList: []interface{}{payload},
	}
	err := mqClient.PublishAsync(ctx, msg, func(ctx context.Context, result *primitive.SendResult, e error) {
		if e != nil {
			log.Errorf("发送消息到MQ失败,主题为:%s,alarmData=%v, error=%v", topic, info, e)
		} else {
			log.Debugf("发送消息到MQ成功,主题为:%s,alarmData=%v, sendResult=%v", topic, info, result)
		}
	})
	if err != nil {
		log.Errorf("提交异步发送消息失败,主题为:%s,alarmData=%v, error=%v", topic, info, err)
	}
}

func natsSubject(topic string) string {
	return strings.ReplaceAll(strings.TrimSpace(topic), ":", ".")
}

func (s *SendMQUtil) SendInhibitionOperator(rcvAlarmInhibitionInfo *alarm_rpc.RcvAlarmInhibitionInfo, code string) {
	if rcvAlarmInhibitionInfo == nil || len(rcvAlarmInhibitionInfo.Data) == 0 || code == "" {
		log.Error("auto delete inhibition msg is empty!!!")
		return
	}
	alarmMessageInhibitionInfo := &alarm_mq.AlarmMessageInhibitionInfo{}
	alarmMessageInhibitionInfo.AlarmMessageCode.Code = code
	listInfo := make([]*alarm_mq.InhibitionData, 0, len(rcvAlarmInhibitionInfo.Data))
	for _, data := range rcvAlarmInhibitionInfo.Data {
		if data == nil {
			continue
		}
		inhibitionData := &alarm_mq.InhibitionData{}
		if data.Mrid != nil {
			inhibitionData.Mrid = *data.Mrid
		}
		if data.MridType != nil {
			inhibitionData.MridType = *data.MridType
		}
		if data.StationMrid != nil {
			inhibitionData.StationMrid = *data.StationMrid
		}
		listInfo = append(listInfo, inhibitionData)
	}
	alarmMessageInhibitionInfo.Data = listInfo
	alarmMessageInhibitionInfo.AlarmMessageCode.Time = time.Now().UnixMilli()
	s.SendToMQ(alarmMessageInhibitionInfo, common.ALARM_MESSAGE_FORBIT, alarmMessageInhibitionInfo)
}

func (s *SendMQUtil) SendJoinCtrl(alarmData *alarm_mq.AlarmData) {
	if alarmData == nil {
		log.Error("sendJoinCtrl param is null")
		return
	}
	alarmMessageJoinCtrlInfo := &alarm_mq.AlarmMessageJoinCtrlInfo{}
	joinData := &alarm_mq.JoinData{
		Mrid:          alarmData.Mrid,
		EquipmentMrid: alarmData.EquipmentMrid,
		AlarmState:    alarmData.AlarmState,
		AlarmValue:    alarmData.AlarmValue,
		StationMrid:   alarmData.StationMrid,
		MridType:      alarmData.MridType,
		DetailType:    alarmData.DetailType,
		DetailContent: alarmData.DetailContent,
		Time:          alarmData.Time,
	}
	alarmMessageJoinCtrlInfo.AlarmMessageCode.Code = alarm_info_code.ALARM_JOIN_CTRL.Code
	alarmMessageJoinCtrlInfo.AlarmMessageCode.Time = time.Now().UnixMilli()
	alarmMessageJoinCtrlInfo.Data = joinData
	s.SendToMQ(alarmMessageJoinCtrlInfo, common.ALARM_MESSAGE_JOIN_CTRL, alarmMessageJoinCtrlInfo)
}

func (s *SendMQUtil) SendVoice(alarmData *alarm_mq.AlarmData) {
	if alarmData == nil {
		log.Error("sendVoice param is null")
		return
	}
	alarmMessageVoiceInfo := &alarm_mq.AlarmMessageVoiceInfo{}
	voiceData := &alarm_mq.VoiceData{
		Mrid:        alarmData.Mrid,
		Context:     alarmData.Desc,
		StationMrid: alarmData.StationMrid,
		MridType:    alarmData.MridType,
		AlarmLevel:  alarmData.AlarmLevel,
		Type:        1,
	}
	alarmMessageVoiceInfo.AlarmMessageCode.Code = alarm_info_code.ALARM_VOICE.Code
	alarmMessageVoiceInfo.AlarmMessageCode.Time = time.Now().UnixMilli()
	alarmMessageVoiceInfo.Data = voiceData
	s.SendToMQ(alarmMessageVoiceInfo, common.ALARM_MESSAGE_VOICE, alarmMessageVoiceInfo)
}

func (s *SendMQUtil) SendSms(alarmData *alarm_mq.AlarmData) {
	if alarmData == nil {
		log.Error("sendSms param is null")
		return
	}
	alarmMessageSmsInfo := &alarm_mq.AlarmMessageSmsInfo{}
	smsData := &alarm_mq.SmsData{
		Mrid:        alarmData.Mrid,
		AlarmLevel:  alarmData.AlarmLevel,
		SmsContext:  alarmData.Desc,
		StationMrid: alarmData.StationMrid,
		MridType:    alarmData.MridType,
	}
	alarmMessageSmsInfo.AlarmMessageCode.Code = alarm_info_code.ALARM_SMS.Code
	alarmMessageSmsInfo.AlarmMessageCode.Time = time.Now().UnixMilli()
	alarmMessageSmsInfo.Data = smsData
	s.SendToMQ(alarmMessageSmsInfo, common.ALARM_MESSAGE_SMS, alarmMessageSmsInfo)
}

func (s *SendMQUtil) SendAlarmBroadcast(alarmData *alarm_mq.AlarmData) {
	if alarmData == nil {
		log.Error("sendAlarmBroadcast param is null")
		return
	}
	alarmMessagePushInfo := &alarm_mq.AlarmMessagePushInfo{}
	alarmMessagePushInfo.Data = alarmData
	alarmMessagePushInfo.AlarmMessageCode.Code = alarm_info_code.ALARM_PUSH.Code
	alarmMessagePushInfo.AlarmMessageCode.Time = time.Now().UnixMilli()
	s.SendToMQ(alarmMessagePushInfo, common.ALARM_MESSAGE, alarmMessagePushInfo)
}

func (s *SendMQUtil) SendAlarmRecv(alarmData *alarm_mq.AlarmData) {
	if alarmData == nil {
		log.Error("sendAlarmRecv param is null")
		return
	}
	alarmMessagePushInfo := &alarm_mq.AlarmMessagePushInfo{}
	alarmMessagePushInfo.Data = alarmData
	alarmMessagePushInfo.AlarmMessageCode.Code = alarm_info_code.ALARM_PUSH.Code
	alarmMessagePushInfo.AlarmMessageCode.Time = time.Now().UnixMilli()
	s.SendToMQ(alarmMessagePushInfo, common.ALARM_MESSAGE_REV, alarmMessagePushInfo)
}

func (s *SendMQUtil) SendOperatorAlarm(operatorInfo *alarm_mq.AlarmMessageOperatorInfo) {
	if operatorInfo == nil {
		log.Error("sendOperatorAlarm param is null")
		return
	}
	s.SendToMQ(operatorInfo, common.ALARM_MESSAGE_OPERATOR, operatorInfo)
}

func (s *SendMQUtil) SendDeleteAlarm(operatorInfo *alarm_mq.AlarmMessageOperatorInfo) {
	if operatorInfo == nil {
		log.Error("sendDeleteAlarm param is null")
		return
	}
	s.SendToMQ(operatorInfo, common.ALARM_MESSAGE_DELETE, operatorInfo)
}
