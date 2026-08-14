package api

import "time"

// ControlResultVo 控制结果VO
// 对应Java端的ControlResultVo，用于MQTT推送调节值到前端
type ControlResultVo struct {
	Counts      float32 `json:"counts"`      // 调节值
	TargetValue float32 `json:"targetValue"` // 目标值
	CourtsValue float32 `json:"courtsValue"` // 台区值
	LineValue   float32 `json:"lineValue"`   // 线路值
}

// MqttMessageVo MQTT消息包装体
// 对应Java端推送的消息格式
type MqttMessageVo struct {
	AnnounceTime string           `json:"announceTime"`
	Entity       *ControlResultVo `json:"entity"`
	Source       string           `json:"source"`
	Title        string           `json:"title"`
	Type         string           `json:"type"`
}

// NewMqttMessageVo 创建标准MQTT消息
func NewMqttMessageVo(entity *ControlResultVo) *MqttMessageVo {
	return &MqttMessageVo{
		AnnounceTime: time.Now().Format("2006-01-02 15:04:05"),
		Entity:       entity,
		Source:       "YTPW",
		Title:        "",
		Type:         "RealEquipment",
	}
}
