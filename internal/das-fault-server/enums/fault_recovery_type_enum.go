package enums

/**
 * @author wangshuo1
 * @time 2026/5/21 15:10
 * @desc
 * @version 1.0
 */

// FaultRecoveryTypeEnum 故障来源类型枚举
type FaultRecoveryTypeEnum string

// 枚举常量定义
const (
	FaultRecoveryTypeReal         FaultRecoveryTypeEnum = "REAL_FAULT"         // 真实故障
	FaultRecoveryTypeTransmission FaultRecoveryTypeEnum = "TRANSMISSION_FAULT" // 传动故障
)

// String 获取中文描述
func (e FaultRecoveryTypeEnum) String() string {
	switch e {
	case FaultRecoveryTypeReal:
		return "真实故障"
	case FaultRecoveryTypeTransmission:
		return "传动故障"
	default:
		return "未知故障来源"
	}
}
