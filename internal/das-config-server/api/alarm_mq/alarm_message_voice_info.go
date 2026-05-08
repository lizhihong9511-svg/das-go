package alarm_mq

// AlarmMessageVoiceInfo 语音告警消息
// 对应Java: AlarmMessageVoiceInfo
type AlarmMessageVoiceInfo struct {
	AlarmMessageCode
	// 语音告警实体
	Data *VoiceData `json:"data"`
}

// NewAlarmMessageVoiceInfo 创建语音告警消息实例
func NewAlarmMessageVoiceInfo() *AlarmMessageVoiceInfo {
	return &AlarmMessageVoiceInfo{
		AlarmMessageCode: AlarmMessageCode{
			Code: "AlarmVoiceEvent",
		},
	}
}

// VoiceData 语音告警内容
// 对应Java: AlarmMessageVoiceInfo.VoiceData
type VoiceData struct {
	// 点类型
	MridType int `json:"mridType"`
	// 告警唯一点标识
	Mrid string `json:"mrid"`
	// 厂站唯一ID
	StationMrid string `json:"stationMrid"`
	// 告警级别
	AlarmLevel int `json:"alarmLevel"`
	// 1为文字转语音,2为文件播报
	Type int `json:"type"`
	// 语音播报内容
	Context string `json:"context"`
}
