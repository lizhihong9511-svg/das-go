package process_level_enum

// ProcessLevelEnum 进程级别枚举
type ProcessLevelEnum struct {
	Description string
}

// 预定义的进程级别枚举值
var (
	CRITICAL = ProcessLevelEnum{Description: "关键进程"}
	NORMAL   = ProcessLevelEnum{Description: "普通进程"}
)
