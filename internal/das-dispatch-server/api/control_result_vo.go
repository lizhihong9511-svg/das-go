package api

// ControlResultVo 控制结果VO
// 对应Java端的ControlResultVo，用于MQTT推送调节值到前端
type ControlResultVo struct {
	Counts      float32 `json:"counts"`      // 调节值
	TargetValue float32 `json:"targetValue"` // 目标值
	CourtsValue float32 `json:"courtsValue"` // 台区值
	LineValue   float32 `json:"lineValue"`   // 线路值
}
