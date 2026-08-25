package utils

import (
	"context"
	"git.utapp.cn/das-go/internal/pkg/message"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

// NatsPublishJSON 序列化结构体为JSON发送MQTT消息
func NatsPublishJSON(client *message.NATSClient, topic string, data interface{}) bool {
	if client == nil || !client.IsConnected() {
		log.Error("MQTT客户端未初始化或未连接，发送消息失败")
		return false
	}
	err := client.PublishJSON(context.Background(), topic, data)
	if err != nil {
		log.Errorf("NATS发送JSON消息失败, topic:%s, err:%v", topic, err)
		return false
	}
	return true
}
