package alarm_type_enum

// AlarmTypeEnum 告警类型枚举
type AlarmTypeEnum struct {
	Code string
	Desc string
}

// 预定义的告警类型枚举值
var (
	FREQUENT_ALARM                    = AlarmTypeEnum{Code: "FREQUENT_ALARM", Desc: "跳闸故障"}
	GROUNDING_FAULT                   = AlarmTypeEnum{Code: "GROUNDING_FAULT", Desc: "接地故障"}
	LINE_DISTRIBUTION_HEAVY_LOAD      = AlarmTypeEnum{Code: "LINE_DISTRIBUTION_HEAVY_LOAD", Desc: "线路配重载"}
	YX_JITTER                         = AlarmTypeEnum{Code: "YX_JITTER", Desc: "遥信抖动"}
	ABNORMAL_PROTECTION_ACTION_SIGNAL = AlarmTypeEnum{Code: "ABNORMAL_PROTECTION_ACTION_SIGNAL", Desc: "保护动作信号异常"}
)

// GetAllAlarmTypes 获取所有告警类型
func GetAllAlarmTypes() []AlarmTypeEnum {
	return []AlarmTypeEnum{
		FREQUENT_ALARM,
		GROUNDING_FAULT,
		LINE_DISTRIBUTION_HEAVY_LOAD,
		YX_JITTER,
		ABNORMAL_PROTECTION_ACTION_SIGNAL,
	}
}

// GetByCode 根据代码获取告警类型
func GetByCode(code string) (*AlarmTypeEnum, bool) {
	for _, alarmType := range GetAllAlarmTypes() {
		if alarmType.Code == code {
			return &alarmType, true
		}
	}
	return nil, false
}

// GetDescByCode 根据代码获取描述
func GetDescByCode(code string) string {
	if alarmType, ok := GetByCode(code); ok {
		return alarmType.Desc
	}
	return ""
}

// IsValid 验证告警类型代码是否有效
func IsValid(code string) bool {
	_, ok := GetByCode(code)
	return ok
}
