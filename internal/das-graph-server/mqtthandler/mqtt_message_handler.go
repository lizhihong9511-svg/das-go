package mqtthandler

import (
	"context"
	"fmt"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	mt "github.com/eclipse/paho.mqtt.golang"
	"sync"
)

type MqttConnectHandler struct {
}

var ConnectHandler mt.OnConnectHandler = func(client mt.Client) {
	log.Info("MQTT Connected.")
	err := RegistrySubscribers(context.Background(), client)
	if err != nil {
		log.Errorf("MQTT 订阅主题失败: %+v", err)
	}
}

type MqttMessageHandler struct {
	//srrv1 *srvv1.Service
}

func NewMqttMessageHandler() *MqttMessageHandler {
	return &MqttMessageHandler{
		//srrv1: srvv1.NewService(),
	}
}

var (
	once   sync.Once
	client *MqttMessageHandler
)

var DefaultMessageHandler mt.MessageHandler = func(client mt.Client, msg mt.Message) {
	log.Infof("默认消息处理器收到mqtt消息: %s from topic: %s\n", msg.Payload(), msg.Topic())
}

func GetMessageHandler() *MqttMessageHandler {
	once.Do(func() {
		fmt.Printf("实例化MQTT消息处理器：\n")
		client = NewMqttMessageHandler()
	})
	return client
}
