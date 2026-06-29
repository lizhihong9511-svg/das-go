package utils

import (
	"encoding/json"
	"git.utapp.cn/das-go/internal/das-config-server/store/mqttclient"

	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

// MqttPublishString 发送字符串类型 MQTT 消息
// client: mqttclient 初始化后的 MQTT 单例客户端
// topic: 消息主题
// qos: 服务质量 0/1/2
// retained: 是否保留消息
// payload: 字符串消息内容
func MqttPublishString(client *mqttclient.Client, topic string, qos byte, retained bool, payload string) bool {
	if client == nil || !client.IsConnected() {
		log.Error("MQTT客户端未初始化或未连接，发送消息失败")
		return false
	}

	token := client.Publish(topic, qos, retained, []byte(payload))
	token.Wait()
	if err := token.Error(); err != nil {
		log.Errorf("MQTT发送字符串消息失败, topic:%s, err:%v", topic, err)
		return false
	}
	log.Debugf("MQTT消息发送成功, topic:%s, qos:%d", topic, qos)
	return true
}

// MqttPublishBytes 发送字节数组 MQTT 消息
func MqttPublishBytes(client *mqttclient.Client, topic string, qos byte, retained bool, payload []byte) bool {
	if client == nil || !client.IsConnected() {
		log.Error("MQTT客户端未初始化或未连接，发送消息失败")
		return false
	}

	token := client.Publish(topic, qos, retained, payload)
	token.Wait()
	if err := token.Error(); err != nil {
		log.Errorf("MQTT发送字节消息失败, topic:%s, err:%v", topic, err)
		return false
	}
	log.Debugf("MQTT字节消息发送成功, topic:%s, qos:%d", topic, qos)
	return true
}

// MqttPublishJSON 序列化结构体为JSON发送MQTT消息
func MqttPublishJSON(client *mqttclient.Client, topic string, qos byte, retained bool, data interface{}) bool {
	if client == nil || !client.IsConnected() {
		log.Error("MQTT客户端未初始化或未连接，发送消息失败")
		return false
	}

	jsonBytes, err := json.Marshal(data)
	if err != nil {
		log.Errorf("MQTT消息JSON序列化失败, topic:%s, err:%v", topic, err)
		return false
	}

	token := client.Publish(topic, qos, retained, jsonBytes)
	token.Wait()
	if err := token.Error(); err != nil {
		log.Errorf("MQTT发送JSON消息失败, topic:%s, err:%v", topic, err)
		return false
	}
	log.Debugf("MQTT JSON消息发送成功, topic:%s, qos:%d", topic, qos)
	return true
}
