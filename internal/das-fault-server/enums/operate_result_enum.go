package enums

/**
 * @author wangshuo1
 * @time 2026/5/21 11:36
 * @desc 操作结果枚举
 * @version 1.0
 */

type OperateResultEnum string

// 枚举常量定义
const (
	OperateResultUnExecute   OperateResultEnum = "UN_EXECUTE"   // 未执行
	OperateResultExecuting   OperateResultEnum = "EXECUTING"    // 执行中
	OperateResultExecuted    OperateResultEnum = "EXECUTED"     // 已执行
	OperateResultExecuteFail OperateResultEnum = "EXECUTE_FAIL" // 执行失败
)

// String 实现 Stringer 接口，打印时显示 desc
func (o OperateResultEnum) String() string {
	switch o {
	case OperateResultUnExecute:
		return "未执行"
	case OperateResultExecuting:
		return "执行中"
	case OperateResultExecuted:
		return "已执行"
	case OperateResultExecuteFail:
		return "执行失败"
	default:
		return "未知状态"
	}
}

// MarshalJSON 实现 JSON 序列化
func (o OperateResultEnum) MarshalJSON() ([]byte, error) {
	return []byte(`"` + string(o) + `"`), nil
}
