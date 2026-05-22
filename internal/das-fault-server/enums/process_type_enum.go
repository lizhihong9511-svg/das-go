package enums

/**
 * @author wangshuo1
 * @time 2026/5/21 13:54
 * @desc
 * @version 1.0
 */

// ProcessTypeEnum 进度类型枚举
type ProcessTypeEnum string

const (
	ProcessTypeFaultOverview          ProcessTypeEnum = "FAULT_OVERVIEW"           // 故障概述
	ProcessTypeFaultIsolation         ProcessTypeEnum = "FAULT_ISOLATION"          // 故障隔离
	ProcessTypeLoadShift              ProcessTypeEnum = "LOAD_SHIFT"               // 负荷转供
	ProcessTypeFaultRecovery          ProcessTypeEnum = "FAULT_RECOVERY"           // 故障恢复
	ProcessTypeIndependentPowerSupply ProcessTypeEnum = "INDEPENDENT_POWER_SUPPLY" // 独立供电
	ProcessTypeFinish                 ProcessTypeEnum = "FINISH"                   // 处理结束
)

// Desc 获取中文描述
func (p ProcessTypeEnum) Desc() string {
	switch p {
	case ProcessTypeFaultOverview:
		return "故障概述"
	case ProcessTypeFaultIsolation:
		return "故障隔离"
	case ProcessTypeLoadShift:
		return "负荷转供"
	case ProcessTypeFaultRecovery:
		return "故障恢复"
	case ProcessTypeIndependentPowerSupply:
		return "独立供电"
	case ProcessTypeFinish:
		return "处理结束"
	default:
		return "未知进度"
	}
}

// String 实现 Stringer 接口，返回枚举值字符串
func (p ProcessTypeEnum) String() string {
	return string(p)
}
