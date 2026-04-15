package api

// RingAlarmInfo 解析合环告警所需实体类
type RingAlarmInfo struct {
	// 闭合开关信息
	ClosedSwitchDTO *ClosedSwitchDTO `json:"closedSwitchDTO"`
	// 日期时间
	DateTime *string `json:"dateTime"`
	// 图形ID列表
	GraphIds *string `json:"graphIds"`
	// 项DTO列表
	ItemDTOList []*RingAlarmStation `json:"itemDTOList"`
}
