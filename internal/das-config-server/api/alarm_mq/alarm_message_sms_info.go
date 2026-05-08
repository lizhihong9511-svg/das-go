package alarm_mq

// AlarmMessageSmsInfo 短信告警消息
// 对应Java: AlarmMessageSmsInfo
type AlarmMessageSmsInfo struct {
	AlarmMessageCode
	// 短信告警内容
	Data *SmsData `json:"data"`
}

// NewAlarmMessageSmsInfo 创建短信告警消息实例
func NewAlarmMessageSmsInfo() *AlarmMessageSmsInfo {
	return &AlarmMessageSmsInfo{
		AlarmMessageCode: AlarmMessageCode{
			Code: "AlarmSmsMessage",
		},
	}
}

// SmsData 告警消息实体
// 对应Java: AlarmMessageSmsInfo.SmsData
type SmsData struct {
	// 点类型
	MridType int `json:"mridType"`
	// 告警消息唯一点值
	Mrid string `json:"mrid"`
	// 告警级别
	AlarmLevel int `json:"alarmLevel"`
	// 告警短信内容
	SmsContext string `json:"smsContext"`
	// 厂站唯一ID
	StationMrid string `json:"stationMrid"`
}
