package alarm_status

// AlarmStatus 告警状态枚举
type AlarmStatus string

const (
	IN_ALARMING AlarmStatus = "IN_ALARMING" // 告警中
	HAS_RESTORE AlarmStatus = "HAS_RESTORE" // 已恢复
	WAS_OVER    AlarmStatus = "WAS_OVER"    // 已结束
)
