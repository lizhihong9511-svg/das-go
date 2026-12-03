package mqtthandler

import (
	"context"

	"git.utapp.cn/das-go/internal/das-config-server/api/history"
	"git.utapp.cn/das-go/internal/das-config-server/api/mqtt"
	"git.utapp.cn/das-go/internal/das-config-server/biztext/enums"
	"git.utapp.cn/das-go/internal/das-config-server/enums"
	thistoryoperate "git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_history_operate"
	"git.utapp.cn/das-go/internal/pkg/businesslang"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

type HistoryMQTTSender struct {
	// 可以在这里添加配置项
}

// NewHistoryMQTTSender 创建 History MQTT 发送器
func NewHistoryMQTTSender() *HistoryMQTTSender {
	return &HistoryMQTTSender{}
}

// SendHistoryOperate 发送操作记录消息（对应 Java 的 sendHistoryOperate）
func (s *HistoryMQTTSender) SendHistoryOperate(ctx context.Context, operateList []*thistoryoperate.THistoryOperate) error {
	topic := "/UIOT/HB/T40/RECORD"

	for _, operate := range operateList {
		universalMsg := mqtt.Create(
			enums.MsgTypeRecord,
			"", // title = null
			operate,
		)

		err := Publish(ctx, topic, 1, universalMsg)
		if err != nil {
			log.Errorf("发送操作记录失败：topic=%s, error=%v", topic, err)
			continue
		}

		log.Infof("sendMsg: mqtt.topic=%s, mqtt.data=%+v", topic, operate)
		log.Infof("sendMsg: mqtt 消息发送成功")
	}

	return nil
}

// SendSoeAlarm 发送 SOE 告警消息（对应 Java 的 sendSoeAlarm）
func (s *HistoryMQTTSender) SendSoeAlarm(ctx context.Context, operateList []*thistoryoperate.THistoryOperate) error {
	topic := "/UIOT/HB/DEVICE/SOE"
	lang := businesslang.Current()

	for _, operate := range operateList {
		log.Infof("发送 SOE：mqtt.topic=%s, mqtt.data=%+v", topic, operate)

		if operate == nil {
			continue
		}
		payload := *operate
		label, found, err := enumtext.SOEOperationTypes.Label(history.OperateType(payload.Type), lang)
		if err != nil {
			return err
		}
		if found {
			payload.TypeText = label
		}
		// 创建 SOE 消息
		universalMsg := mqtt.Create(
			enums.MsgTypeSOE,
			"", // title = null
			&payload,
		)

		// 使用通用生产者发送
		err = Publish(ctx, topic, 1, universalMsg)
		if err != nil {
			log.Errorf("发送 SOE 告警失败：topic=%s, error=%v", topic, err)
			continue
		}

		log.Infof("SOE 消息：发送成功")
	}

	return nil
}
