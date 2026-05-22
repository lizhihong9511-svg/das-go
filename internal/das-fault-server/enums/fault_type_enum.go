package enums

/**
 * @author wangshuo1
 * @time 2026/5/21 15:09
 * @desc
 * @version 1.0
 */

// FaultTypeEnum 故障类型枚举
type FaultTypeEnum string

// 枚举常量定义
const (
	FaultTypeOpenCircuit  FaultTypeEnum = "OPEN_CIRCUIT_FAULT"  // 断路故障
	FaultTypeShortCircuit FaultTypeEnum = "SHORT_CIRCUIT_FAULT" // 短路故障
	FaultTypeOverload     FaultTypeEnum = "OVERLOAD_FAULT"      // 过载故障
	FaultTypeGround       FaultTypeEnum = "GROUND_FAULT"        // 接地故障
	FaultTypeLeakage      FaultTypeEnum = "LEAKAGE_FAULT"       // 漏电故障
	FaultTypeOverflow     FaultTypeEnum = "OVERFLOW_FAULT"      // 过流故障
	FaultTypeTrip         FaultTypeEnum = "TRIP_FAULT"          // 跳闸故障
	FaultTypeTransient    FaultTypeEnum = "TRANSIENT_FAULT"     // 瞬时故障
	FaultTypeSimulate     FaultTypeEnum = "SIMULATE_FAULT"      // 模拟故障
	FaultTypeUnknown      FaultTypeEnum = "UNKNOWN_FAULT"       // 未知故障
	FaultTypeSuspected    FaultTypeEnum = "SUSPECTED_FAULT"     // 疑似故障
)

// String 获取中文描述
func (e FaultTypeEnum) String() string {
	switch e {
	case FaultTypeOpenCircuit:
		return "断路故障"
	case FaultTypeShortCircuit:
		return "短路故障"
	case FaultTypeOverload:
		return "过载故障"
	case FaultTypeGround:
		return "接地故障"
	case FaultTypeLeakage:
		return "漏电故障"
	case FaultTypeOverflow:
		return "过流故障"
	case FaultTypeTrip:
		return "跳闸故障"
	case FaultTypeTransient:
		return "瞬时故障"
	case FaultTypeSimulate:
		return "模拟故障"
	case FaultTypeUnknown:
		return "未知故障"
	case FaultTypeSuspected:
		return "疑似故障"
	default:
		return "未知故障类型"
	}
}
