// @File subscribers.go
// @Description MQTT主题订阅管理
// @Author  wuhanqin
// @Create  2024/8/8 11:38

package mqtthandler

import (
	"context"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"

	"git.utapp.cn/das-go/internal/das-config-server/service"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// RegistrySubscribers 添加要订阅的主题
func RegistrySubscribers(ctx context.Context, mtClient mqtt.Client) error {
	// 获取RingAlarmService实例
	ringAlarmService := service.NewService().RingAlarmService()

	// 定义要订阅的主题和QoS级别
	topics := map[string]byte{
		"ZNYFK_ACQ_YX":                  1, // QoS 1: 至少一次
		"/UIOT/HB/T30/CLOSE_RING_ALARM": 1, // QoS 1: 至少一次，合环告警主题
	}

	for topic, qos := range topics {
		token := mtClient.Subscribe(topic, qos, func(client mqtt.Client, msg mqtt.Message) {
			handleMqttMessage(msg.Topic(), msg.Payload(), ringAlarmService)
		})

		// 等待订阅完成
		if token.Wait() && token.Error() != nil {
			log.Errorf("订阅主题 %s 失败: %v", topic, token.Error())
			return token.Error()
		}
		log.Infof("成功订阅主题: %s, QoS: %d", topic, qos)
	}

	return nil
}

// handleMqttMessage 处理MQTT消息
// 对应Java方法: @ServiceActivator(inputChannel = "mqttInputChannel") public void handleMessage(Message<?> message)
func handleMqttMessage(topic string, payload []byte, ringAlarmService srv_interface.RingAlarmService) {
	defer func() {
		if r := recover(); r != nil {
			log.Errorf("处理MQTT消息发生异常: topic=%s, panic=%v", topic, r)
		}
	}()

	log.Infof("收到MQTT消息 - Topic: %s, Payload: %s", topic, string(payload))

	// 根据不同的topic进行处理
	switch topic {
	case "ZNYFK_ACQ_YX":
		// 处理遥信数据
		log.Info("收到遥信数据，Topic: ZNYFK_ACQ_YX")
		// TODO: 添加遥信数据处理逻辑

	case "/UIOT/HB/T30/CLOSE_RING_ALARM":
		// 处理合环告警
		log.Info("收到合环告警消息")
		if err := ringAlarmService.HandleMQTTMessage(string(payload)); err != nil {
			log.Errorf("处理合环告警消息失败: %v, payload: %s", err, string(payload))
		}

	default:
		log.Warnf("未处理的MQTT主题: %s", topic)
	}
}
