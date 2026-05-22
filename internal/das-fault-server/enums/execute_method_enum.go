package enums

/**
 * @author wangshuo1
 * @time 2026/5/21 15:09
 * @desc
 * @version 1.0
 */

// ExecuteMethodEnum 执行方式枚举
type ExecuteMethodEnum string

// 枚举常量定义
const (
	ExecuteMethodAutomatic ExecuteMethodEnum = "AUTOMATIC" // 自动模式
	ExecuteMethodManual    ExecuteMethodEnum = "MANUAL"    // 交互模式
)

// String 获取中文描述
func (e ExecuteMethodEnum) String() string {
	switch e {
	case ExecuteMethodAutomatic:
		return "自动模式"
	case ExecuteMethodManual:
		return "交互模式"
	default:
		return "未知执行方式"
	}
}
