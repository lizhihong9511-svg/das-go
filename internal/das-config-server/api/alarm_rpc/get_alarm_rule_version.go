package alarm_rpc

// GetAlarmRuleVersion 获取告警规则版本
type GetAlarmRuleVersion struct {
	// 消息ID
	Code *string `json:"code"`
	// 结果
	Result *int `json:"result"`
	// 原因
	Reason *string `json:"reason"`
	// 版本
	Version *int `json:"version"`
}
