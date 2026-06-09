package enums

/**
 * @author wangshuo1
 * @time 2026/6/5 10:38
 * @desc 信号类型枚举
 * @version 1.0
 */

type SignalTypeEnum string

const (
	SignalBreakerOpen     SignalTypeEnum = "BREAKER_OPEN"
	SignalBreakerClose    SignalTypeEnum = "BREAKER_CLOSE"
	SignalProtectAction   SignalTypeEnum = "PROTECT_ACTION"
	SignalOverflowAction  SignalTypeEnum = "OVERFLOW_ACTION"
	SignalAccidentSummary SignalTypeEnum = "ACCIDENT_SUMMARY"
)

// Desc 等价 Java @Getter getDesc()
func (e SignalTypeEnum) Desc() string {
	switch e {
	case SignalBreakerOpen:
		return "开关分闸"
	case SignalBreakerClose:
		return "开关合闸"
	case SignalProtectAction:
		return "保护动作"
	case SignalOverflowAction:
		return "过流动作"
	case SignalAccidentSummary:
		return "事故总"
	default:
		return "未知信号类型"
	}
}
