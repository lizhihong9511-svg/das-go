package alarm_mq

// AlarmMessageCode 告警相关的信息头
// 对应Java: AlarmMessageCode
type AlarmMessageCode struct {
	// 消息code
	Code string `json:"code"`
	// 消息生成时间(毫秒时间戳)
	Time int64 `json:"time"`
}
