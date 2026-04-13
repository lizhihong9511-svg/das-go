package AlarmTypeEnum

// AlarmTypeEnum 告警类型枚举
type AlarmTypeEnum struct {
	Desc string
}

// 预定义的告警类型枚举值
var (
	FREQUENT_ALARM                    = AlarmTypeEnum{Desc: "跳闸故障"}
	GROUNDING_FAULT                   = AlarmTypeEnum{Desc: "接地故障"}
	LINE_DISTRIBUTION_HEAVY_LOAD      = AlarmTypeEnum{Desc: "线路配变重载"}
	YX_JITTER                         = AlarmTypeEnum{Desc: "遥信抖动"}
	ABNORMAL_PROTECTION_ACTION_SIGNAL = AlarmTypeEnum{Desc: "保护动作信号异常"}
)
