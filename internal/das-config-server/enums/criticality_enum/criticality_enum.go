package criticality_enum

// CriticalityEnum 主站设备异常、服务告警级别枚举
type CriticalityEnum struct {
	Value int
}

// 预定义的告警级别枚举值
var (
	general   = CriticalityEnum{Value: 3} // 普通
	emergency = CriticalityEnum{Value: 2} // 紧急
	high      = CriticalityEnum{Value: 1} // 关键
)
