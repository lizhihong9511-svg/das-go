// @File mqtt_message_handler.go
// @Description forecast-server 的 MQTT 默认消息处理器
// @Author  wuhanqin

package mqtthandler

import (
	"context"
	"sync"

	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	mt "github.com/eclipse/paho.mqtt.golang"
)

// ConnectHandler 默认连接成功处理器：日志 + 触发订阅注册占位。
// 注意：当前模块未启用具体订阅，RegistrySubscribers 为占位实现。
var ConnectHandler mt.OnConnectHandler = func(client mt.Client) {
	log.Info("MQTT Connected.")
	if err := RegistrySubscribers(context.Background(), client); err != nil {
		log.Errorf("MQTT 订阅主题失败: %+v", err)
	}
}

// MqttMessageHandler 占位消息处理器结构，后续业务侧可基于此扩展。
type MqttMessageHandler struct {
}

func NewMqttMessageHandler() *MqttMessageHandler {
	return &MqttMessageHandler{}
}

var (
	once   sync.Once
	client *MqttMessageHandler
)

// GetMqttMessageHandler 返回消息处理器单例
func GetMqttMessageHandler() *MqttMessageHandler {
	once.Do(func() {
		client = NewMqttMessageHandler()
	})
	return client
}

// DefaultMessageHandler 默认消息处理回调：仅打印日志，避免业务侧调试时无反馈。
var DefaultMessageHandler mt.MessageHandler = func(client mt.Client, msg mt.Message) {
	log.Infof("默认消息处理器收到mqtt消息: %s from topic: %s\n", msg.Payload(), msg.Topic())
}

// RegistrySubscribers 订阅注册占位实现。
// 当前 forecast-server 不挂任何具体订阅主题；后续接入业务时在此实现 Subscribe。
func RegistrySubscribers(ctx context.Context, client mt.Client) error {
	_ = ctx
	_ = client
	return nil
}