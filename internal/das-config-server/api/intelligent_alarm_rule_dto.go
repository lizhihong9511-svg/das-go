package api

import matev1 "git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/meta/v1"

// IntelligentAlarmRuleQuery 智能告警规则查询DTO
type IntelligentAlarmRuleQuery struct {
	// 分页参数
	matev1.PageNoAndPageSizeQuery
}

// EnableRuleDTO 启用/禁用规则DTO
type EnableRuleDTO struct {
	// 规则ID
	ID string `json:"id" example:"1234567890"`
	// 是否启用
	EnableFlag bool `json:"enableFlag" example:"true"`
}
