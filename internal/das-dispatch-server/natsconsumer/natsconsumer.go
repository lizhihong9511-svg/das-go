package natsconsumer

import (
	"encoding/json"
	"fmt"

	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store/mqttclient"
	"git.utapp.cn/das-go/internal/pkg/message"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/nats-io/nats.go"
)

const (
	YxChgSubject       = "ZNYFK_DTCHG.YXCHG"
	ConsumerGroupYxChg = "das-dispatch-consumer-yxchg"
)

// OperationWrapper 操作MQ包装类（与 Java OperationMQTTReqDTO 结构对齐）
type OperationWrapper struct {
	Code      string               `json:"code"`      // 类型代码
	Timestamp int64                `json:"timestamp"` // 时间戳(毫秒)
	Data      OperationWrapperData `json:"data"`      // 操作数据
}

// OperationWrapperData 操作数据体
type OperationWrapperData struct {
	DeviceId string `json:"deviceId"` // 设备ID
	OtherId  string `json:"otherId"`  // 牌ID, 遥测遥信点位ID, 跳接线ID
}

func RegisterConsumers(registry *message.NATSConsumerRegistry) error {
	if err := registry.Register(message.ConsumerConfig{
		Subject:      YxChgSubject,
		QueueGroup:   ConsumerGroupYxChg,
		Handler:      handleYxChange,
		UseJetStream: false,
		ManualAck:    false,
	}); err != nil {
		return fmt.Errorf("注册遥信变位消费者失败: %w", err)
	}

	return nil
}

func handleYxChange(msg *nats.Msg) {
	log.Infof("收到遥信变位信息 - Subject: %s, 内容: %s", msg.Subject, string(msg.Data))

	if mqttclient.Cli == nil {
		log.Warn("MQTT客户端未初始化，无法推送遥信变位消息")
		return
	}

	var yxChangeMessage api.YxChangeMessage
	if err := json.Unmarshal(msg.Data, &yxChangeMessage); err != nil {
		log.Errorf("json.Unmarshal error: %v", err)
		return
	}

	for _, item := range yxChangeMessage.Data {
		if item.Mrid == "" {
			continue
		}
		mqttMsg := OperationWrapper{
			Code:      "MANUAL_SET_YX",
			Timestamp: yxChangeMessage.Time,
			Data: OperationWrapperData{
				DeviceId: item.EquipmentMrid,
				OtherId:  item.Mrid,
			},
		}
		ms, _ := json.Marshal(mqttMsg)
		if err := mqttclient.Cli.Publish("/UIOT/T30/OPERATION", 0, false, ms); err != nil {
			log.Errorf("MQTT发布遥信变位消息失败: %v", err)
		}
	}
}
