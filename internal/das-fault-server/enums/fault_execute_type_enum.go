package enums

/**
 * @author wangshuo1
 * @time 2026/10/16
 * @desc 故障执行类型枚举
 * @version 1.0
 */

// FaultExecuteTypeEnum 故障执行类型
const (
	FaultExecuteTypeSingleStep int32 = 1 // 单步
	FaultExecuteTypeSequential int32 = 2 // 顺序
	FaultExecuteTypeConcurrent int32 = 3 // 并发
)
