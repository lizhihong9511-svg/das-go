package api

// RingAlarmMQTTMessage 合环告警MQTT消息结构
// 对应Java: RingAlarmInfo
type RingAlarmMQTTMessage struct {
	// 告警时间
	DateTime string `json:"dateTime" example:"2024-01-01 12:00:00"`
	// 图形ID列表
	GraphIds string `json:"graphIds" example:"graph001"`
	// 合环开关信息
	ClosedSwitchDTO ClosedSwitchDTO `json:"closedSwitchDTO"`
	// 项目列表（至少包含两个站点信息）
	ItemDTOList []RingAlarmStation `json:"itemDTOList"`
}

// ClosedSwitchDTO 合环开关信息
type ClosedSwitchDTO struct {
	// 开关ID
	ID string `json:"id" example:"switch001"`
	// 开关名称
	Name string `json:"name" example:"合环开关"`
}

// RingAlarmStation 合环告警站点信息
// 对应Java: RingAlarmStation
type RingAlarmStation struct {
	// 厂站节点信息
	SubstationNodeDTO SubstationNodeDTO `json:"substationNodeDTO"`
	// 馈线信息
	FeederDTO FeederDTO `json:"feederDTO"`
}

// SubstationNodeDTO 厂站节点信息
type SubstationNodeDTO struct {
	// 厂站ID
	ID string `json:"id" example:"station001"`
	// 厂站名称
	Name string `json:"name" example:"变电站一"`
}

// FeederDTO 馈线信息
type FeederDTO struct {
	// 馈线ID
	ID string `json:"id" example:"feeder001"`
	// 馈线名称
	Name string `json:"name" example:"馈线一"`
}
