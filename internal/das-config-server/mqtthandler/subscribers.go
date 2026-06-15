// @File subscribers.go
// @Description MQTT主题订阅管理
// @Author  wuhanqin
// @Create  2024/8/8 11:38

package mqtthandler

import (
	"context"
	conf "git.utapp.cn/das-go/internal/das-config-server/go-control/config"
	goControlMqtt "git.utapp.cn/das-go/internal/das-config-server/go-control/mqtt"
	goControlRedis "git.utapp.cn/das-go/internal/das-config-server/go-control/redis"
	goControlService "git.utapp.cn/das-go/internal/das-config-server/go-control/service"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/pkg/datasource"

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

	// 订阅遥控响应主题（go-control模块）- 统一处理所有数采响应（遥控、总召、参数）
	if err := subscribeYkResponse(mtClient); err != nil {
		return err
	}

	return nil
}

// subscribeYkResponse 订阅数采遥控响应消息
func subscribeYkResponse(mtClient mqtt.Client) error {
	// 获取Redis工具实例
	redisCli, err := datasource.GetRedisManager().GetClient("DB0")
	if err != nil {
		log.Errorf("获取Redis客户端失败: %v", err)
		return err
	}

	// 创建go-control的Redis客户端包装器（使用底层原生Redis Client）
	redisUtil := goControlRedis.NewClient(redisCli.Client)

	// 创建MQTT客户端包装器
	mqttClient := goControlMqtt.NewClientWithExisting(mtClient)

	// 创建数采服务实例
	acqService := goControlService.NewAcqService(redisUtil, mqttClient)

	// 订阅数采响应主题
	handler := func(client mqtt.Client, message mqtt.Message) {
		acqService.HandleAcqResponse(message)
	}

	token := mtClient.Subscribe(conf.MqttTopicZNYFKAcqYkRsp, 1, handler)
	if token.Wait() && token.Error() != nil {
		log.Errorf("订阅数采响应主题 %s 失败: %v", conf.MqttTopicZNYFKAcqYkRsp, token.Error())
		return token.Error()
	}

	log.Infof("成功订阅数采响应主题: %s, QoS: 1", conf.MqttTopicZNYFKAcqYkRsp)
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
