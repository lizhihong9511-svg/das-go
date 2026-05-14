package api

import "time"

// SimulationLogPageResult 仿真日志分页结果
type SimulationLogPageResult struct {
	// Records 数据列表
	Records []*SimulationLog `json:"records"`
	// Page 当前页码
	Page int `json:"page"`
	// Size 每页大小
	Size int `json:"size"`
	// Total 总记录数
	Total int64 `json:"total"`
}

// StatisticsLogVO 仿真日志统计VO
type StatisticsLogVO struct {
	// TotalCount 总记录数
	TotalCount int64 `json:"totalCount"`

	// SuccessCount 成功记录数
	SuccessCount int64 `json:"successCount"`

	// FailCount 失败记录数
	FailCount int64 `json:"failCount"`

	// SuccessRate 成功率
	SuccessRate float64 `json:"successRate"`

	// SimulateTime 仿真时间
	SimulateTime time.Time `json:"simulateTime"`

	// NormalBreaker 正常开关数
	NormalBreaker int `json:"normalBreaker"`

	// AbnormalBreaker 异常开关数
	AbnormalBreaker int `json:"abnormalBreaker"`

	// NormalRadioArea 正常台区数（变压器）
	NormalRadioArea int `json:"normalRadioArea"`

	// AbnormalRadioArea 异常台区数（变压器）
	AbnormalRadioArea int `json:"abnormalRadioArea"`
}
