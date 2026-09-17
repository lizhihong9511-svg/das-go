// Package service MqttPublisher interface
//
// S1-2 整改：消除 service 层对 mqttclient 全局函数的依赖
// 改用接口注入，符合依赖倒置原则（service 依赖 interface，不依赖具体实现）
package service

// MqttPublisher MQTT 消息发布接口
//
// 实现方：internal/das-graph-server/store/mqttclient（生产环境）
//       可替换为 mock（单测）
type MqttPublisher interface {
	// SendMessage 发布消息到指定 topic
	// payload: 通常是 dto / vo 结构体，会被 JSON 序列化
	SendMessage(topic string, payload interface{})
}