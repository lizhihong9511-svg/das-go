package enums

/**
 * @author lizhihong
 * @description 故障阶段设置
 * @date 2023-12-01
 */

// FaultStageEnum 故障阶段设置
type FaultStageEnum string

// 枚举常量定义
const (
	FaultStageClose                 FaultStageEnum = "FAULT_CLOSE"                           // 不启动FA
	FaultStageOpen                  FaultStageEnum = "FAULT_OPEN"                            // 启动FA
	FaultStagePosition              FaultStageEnum = "FAULT_POSITION"                        // 自动定位
	FaultStageIsolate               FaultStageEnum = "FAULT_ISOLATE"                         // 自动隔离
	FaultStageIsolateUpRecovery     FaultStageEnum = "FAULT_ISOLATE_UPRECOVERY"              // 故障上游隔离恢复
	FaultStageIsolateDownRecovery   FaultStageEnum = "FAULT_ISOLATE_DOWNRECOVERY"            // 故障下游隔离恢复
	FaultStageIsolateUpDownRecovery FaultStageEnum = "FAULT_ISOLATE_UPRECOVERY_DOWNRECOVERY" // 故障上下游隔离恢复
)

// String 获取中文描述
func (e FaultStageEnum) String() string {
	switch e {
	case FaultStageClose:
		return "不启动FA"
	case FaultStageOpen:
		return "启动FA"
	case FaultStagePosition:
		return "自动定位"
	case FaultStageIsolate:
		return "自动隔离"
	case FaultStageIsolateUpRecovery:
		return "故障上游隔离恢复"
	case FaultStageIsolateDownRecovery:
		return "故障下游隔离恢复"
	case FaultStageIsolateUpDownRecovery:
		return "故障上下游隔离恢复"
	default:
		return "未知故障阶段"
	}
}
