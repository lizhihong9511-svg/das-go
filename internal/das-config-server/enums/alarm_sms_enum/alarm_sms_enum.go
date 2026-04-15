package alarm_sms_enum

// AlarmSmsEnum 告警短信枚举
type AlarmSmsEnum struct {
	Key         string
	Label       string
	Description string
}

// 预定义的告警短信枚举值
var (
	Accident     = AlarmSmsEnum{Key: "30001", Label: "1", Description: "事故"}
	Abnormal     = AlarmSmsEnum{Key: "30002", Label: "2", Description: "异常"}
	Violation    = AlarmSmsEnum{Key: "30003", Label: "3", Description: "越限"}
	Displacement = AlarmSmsEnum{Key: "30004", Label: "4", Description: "变位"}
	Trip_fault   = AlarmSmsEnum{Key: "10001", Label: "TRIP_FAULT", Description: "事故告警-跳闸"}
	Ground_fault = AlarmSmsEnum{Key: "10001", Label: "GROUND_FAULT", Description: "事故告警-接地"}
	Device_shake = AlarmSmsEnum{Key: "10003", Label: "DEVICE_SHAKE", Description: "频繁告警"}
	Close_loop   = AlarmSmsEnum{Key: "10002", Label: "CLOSE_LOOP", Description: "合环告警"}
	System_fault = AlarmSmsEnum{Key: "20001", Label: "SYSTEM_FAULT", Description: "系统故障告警"}
)

// GetKeyByLabel 根据 label 获取 key
func GetKeyByLabel(label string) string {
	switch label {
	case "1":
		return Accident.Key
	case "2":
		return Abnormal.Key
	case "3":
		return Violation.Key
	case "4":
		return Displacement.Key
	case "TRIP_FAULT":
		return Trip_fault.Key
	case "GROUND_FAULT":
		return Ground_fault.Key
	case "DEVICE_SHAKE":
		return Device_shake.Key
	case "CLOSE_LOOP":
		return Close_loop.Key
	case "SYSTEM_FAULT":
		return System_fault.Key
	default:
		return ""
	}
}
