package api

// EconomicStrategyInfoDTO 经济策略信息DTO
type EconomicStrategyInfoDTO struct {
	// RegulationResource 调控资源类型
	RegulationResource string `json:"regulationResource"`
	// TargetStatus 目标状态
	TargetStatus string `json:"targetStatus"`
	// Priority 优先级
	Priority int `json:"priority"`
}
