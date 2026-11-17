package utils

import (
	"encoding/json"
	"fmt"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/store/mqttclient"

	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

const (
	// mqttReconnectWaitTimeout 断线后等待连接恢复的最长时间
	mqttReconnectWaitTimeout = 10 * time.Second
	// mqttReconnectPollInterval 轮询连接状态的间隔
	mqttReconnectPollInterval = 200 * time.Millisecond
	// mqttReconnectTriggerInterval 主动触发重连的最小间隔
	mqttReconnectTriggerInterval = 3 * time.Second
	// mqttPublishWaitTimeout 单次 Publish 等待回执的最长时间
	mqttPublishWaitTimeout = 5 * time.Second
)

// MqttPublishString 发送字符串类型 MQTT 消息
// client: mqttclient 初始化后的 MQTT 单例客户端
// topic: 消息主题
// qos: 服务质量 0/1/2
// retained: 是否保留消息
// payload: 字符串消息内容
func MqttPublishString(client *mqttclient.Client, topic string, qos byte, retained bool, payload string) bool {
	return publishMqtt(client, topic, qos, retained, []byte(payload))
}

// MqttPublishBytes 发送字节数组 MQTT 消息
func MqttPublishBytes(client *mqttclient.Client, topic string, qos byte, retained bool, payload []byte) bool {
	return publishMqtt(client, topic, qos, retained, payload)
}

// MqttPublishJSON 序列化结构体为JSON发送MQTT消息
func MqttPublishJSON(client *mqttclient.Client, topic string, qos byte, retained bool, data interface{}) bool {
	jsonBytes, err := json.Marshal(data)
	if err != nil {
		log.Errorf("MQTT消息JSON序列化失败, topic:%s, err:%v", topic, err)
		return false
	}
	return publishMqtt(client, topic, qos, retained, jsonBytes)
}

// publishMqtt 发送 MQTT 消息，发送失败时等待连接恢复后自动补发一次。
//
// 【为什么不能直接用 paho 的能力】基于 paho.mqtt.golang v1.5.0 的实际行为：
//  1. IsConnected() 在 reconnecting（重连中）状态同样返回 true，
//     所以入口的连接检查在"重连中"根本不会短路；
//  2. Publish 在 reconnecting + qos=0 时会直接 token.flowComplete() 返回成功，
//     但消息并没有真正发送（见 client.go:755-758，在 persistOutbound 之前就 return 了），
//     即"假成功 + 静默丢消息"，而黑启动进度通知全部是 qos=0；
//  3. paho 默认开启 AutoReconnect，断线后会自动重连（MaxReconnectInterval=30s），
//     但重连期间发出的消息不会补发。
//
// 因此这里自己实现"重连补发一次"：
//   - 发送前要求连接是真正可用状态（IsConnectionOpen），避免踩 paho 的假成功分支；
//   - 发送失败（未连接/超时/出错）→ 等待连接恢复 → 补发一次；
//   - 补发是"至多一次"，不排除下游收到重复消息，
//     因此只适用于进度/状态类通知，控制指令请走 go-control 的同步回执通道。
func publishMqtt(client *mqttclient.Client, topic string, qos byte, retained bool, payload []byte) bool {
	if client == nil {
		log.Error("MQTT客户端未初始化，发送消息失败")
		return false
	}

	if err := publishMqttOnce(client, topic, qos, retained, payload); err != nil {
		log.Errorf("MQTT发送失败, 等待连接恢复后补发一次, topic:%s, err:%v", topic, err)

		if !waitMqttConnected(client, mqttReconnectWaitTimeout) {
			log.Errorf("MQTT连接未恢复, 消息补发失败, topic:%s", topic)
			return false
		}

		if err = publishMqttOnce(client, topic, qos, retained, payload); err != nil {
			log.Errorf("MQTT连接恢复后补发仍失败, topic:%s, err:%v", topic, err)
			return false
		}
		log.Infof("MQTT连接恢复后补发成功, topic:%s", topic)
		return true
	}

	log.Debugf("MQTT消息发送成功, topic:%s, qos:%d", topic, qos)
	return true
}

// publishMqttOnce 执行一次 Publish 并等待回执
func publishMqttOnce(client *mqttclient.Client, topic string, qos byte, retained bool, payload []byte) error {
	// 连接未真正建立时不允许发送：
	// paho 在 reconnecting 状态会返回"成功"但消息实际不发送（假成功）。
	if !client.IsConnectionOpen() {
		return fmt.Errorf("MQTT连接未建立")
	}

	token := client.Publish(topic, qos, retained, payload)
	// 用超时等待回执，避免 token.Wait() 在异常场景下永久阻塞调用方
	if !token.WaitTimeout(mqttPublishWaitTimeout) {
		return fmt.Errorf("MQTT发送等待回执超时(%v)", mqttPublishWaitTimeout)
	}
	return token.Error()
}

// waitMqttConnected 等待 MQTT 连接真正恢复（IsConnectionOpen 为 true）。
//
// paho 断线后会自动重连（AutoReconnect 默认开启），这里负责轮询等待；
// 若处于完全断开状态（既不 connected 也不 reconnecting），
// paho 不会自动重连，需要主动调用一次 Connect() 触发。
func waitMqttConnected(client *mqttclient.Client, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	var lastTrigger time.Time
	for {
		if client.IsConnectionOpen() {
			return true
		}
		if time.Now().After(deadline) {
			return false
		}
		// 完全断开（IsConnected 为 false 表示不在 reconnecting 状态）时主动触发重连，
		// 并按最小间隔节流，避免反复调用 Connect()
		if !client.IsConnected() && time.Since(lastTrigger) > mqttReconnectTriggerInterval {
			lastTrigger = time.Now()
			log.Warnf("MQTT连接已断开, 主动触发重连")
			token := client.Connect()
			if !token.WaitTimeout(mqttPublishWaitTimeout) {
				log.Errorf("MQTT主动重连等待超时")
			} else if err := token.Error(); err != nil {
				log.Errorf("MQTT主动重连失败: %v", err)
			}
		}
		time.Sleep(mqttReconnectPollInterval)
	}
}
