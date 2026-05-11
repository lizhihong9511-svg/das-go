package utils

import (
	"context"
	"git.utapp.cn/das-go/internal/das-config-server/api/alarm_mq"
	"git.utapp.cn/das-go/internal/das-config-server/api/alarm_rpc"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/enums/alarm_info_code"
	"git.utapp.cn/das-go/internal/das-config-server/store/rocketmqclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/queue/rocketmqx"
	"github.com/apache/rocketmq-client-go/v2/primitive"
	"time"
)

// SendMQUtil 发送MQ消息工具类
type SendMQUtil struct {
	mqClient *rocketmqclient.Client
}

func NewSendMQUtil() *SendMQUtil {
	mqClient, err := rocketmqclient.GetClientIns(nil)
	if err != nil {
		log.Errorf("获取RocketMQ客户端失败: %v", err)
		return nil
	}
	return &SendMQUtil{mqClient: mqClient}
}

// SendToMQ 通用发送消息到MQ的方法(异步发送)
func (s *SendMQUtil) SendToMQ(message interface{}, topic string, info interface{}) {
	if s.mqClient == nil {
		log.Error("RocketMQ客户端未初始化")
		return
	}
	ctx := context.Background()
	msg := &rocketmqx.Message{
		Topic:    topic,
		BodyList: []interface{}{message},
	}
	err := s.mqClient.PublishAsync(ctx, msg, func(ctx context.Context, result *primitive.SendResult, e error) {
		if e != nil {
			log.Errorf("发送消息到MQ失败,主题为:%s,alarmData=%v, error=%v", topic, info, e)
		} else {
			log.Infof("发送消息到MQ成功,主题为:%s,alarmData=%v, sendResult=%v", topic, info, result)
		}
	})
	if err != nil {
		log.Errorf("提交异步发送消息失败,主题为:%s,alarmData=%v, error=%v", topic, info, err)
	}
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
