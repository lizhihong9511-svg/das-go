package enums

/**
 * @author wangshuo1
 * @time 2026/5/21 13:52
 * @desc 操作区域枚举
 * @version 1.0
 */

// OperateAreaEnum 操作区域枚举
type OperateAreaEnum string

// 枚举定义
const (
	OperateAreaFaultArea              OperateAreaEnum = "FAULT_AREA"               // 识别故障区域
	OperateAreaFaultIsolation         OperateAreaEnum = "FAULT_ISOLATION"          // 故障区间隔离
	OperateAreaFaultUpIsolation       OperateAreaEnum = "FAULT_UP_ISOLATION"       // 故障上游隔离
	OperateAreaFaultDownIsolation     OperateAreaEnum = "FAULT_DOWN_ISOLATION"     // 故障下游隔离
	OperateAreaFaultUpstream          OperateAreaEnum = "FAULT_UPSTREAM"           // 故障上游恢复
	OperateAreaFaultDownstream        OperateAreaEnum = "FAULT_DOWNSTREAM"         // 故障下游恢复
	OperateAreaPowerLossInterval      OperateAreaEnum = "POWER_LOSS_INTERVAL"      // 故障前状态恢复
	OperateAreaIndependentPowerSupply OperateAreaEnum = "INDEPENDENT_POWER_SUPPLY" // 独立供电
)

// String 获取中文描述
func (o OperateAreaEnum) String() string {
	switch o {
	case OperateAreaFaultArea:
		return "识别故障区域"
	case OperateAreaFaultIsolation:
		return "故障区间隔离"
	case OperateAreaFaultUpIsolation:
		return "故障上游隔离"
	case OperateAreaFaultDownIsolation:
		return "故障下游隔离"
	case OperateAreaFaultUpstream:
		return "故障上游恢复"
	case OperateAreaFaultDownstream:
		return "故障下游恢复"
	case OperateAreaPowerLossInterval:
		return "故障前状态恢复"
	case OperateAreaIndependentPowerSupply:
		return "独立供电"
	default:
		return "未知区域"
	}
}
