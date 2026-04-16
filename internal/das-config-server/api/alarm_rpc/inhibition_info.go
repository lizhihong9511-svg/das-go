package alarm_rpc

// InhibitionInfo 抑制告警消息实体
type InhibitionInfo struct {
	// 点唯一索引
	Mrid *string `json:"mrid"`
	// 点类型
	MridType *int `json:"mridType"`
	// 抑制告警时间
	ForbitTime *int `json:"forbitTime"`
	// 厂站索引
	StationMrid *string `json:"stationMrid"`
}
