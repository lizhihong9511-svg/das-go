package alarm_rpc

// GetPointInhibitionStatus 告警抑制状态查询
type GetPointInhibitionStatus struct {
	// 消息code
	Code *string `json:"code"`
	// 消息发送时间
	Time *int64 `json:"time"`
	// 结果
	Result *int `json:"result"`
	// 原因
	Reason *string `json:"reason"`
	// 数据
	Data []*InhibitionData `json:"data"`
}

// InhibitionData 抑制消息结构体
type InhibitionData struct {
	// 厂站ID
	StationMrid *string `json:"stationMrid"`
	// 点唯一ID
	Mrid *string `json:"mrid"`
	// 点类型
	MridType *int `json:"mridType"`
}
