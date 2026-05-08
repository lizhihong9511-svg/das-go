package alarm_mq

// AlarmMessageInhibitionInfo 告警抑制推送消息
// 对应Java: AlarmMessageInhibitionInfo
type AlarmMessageInhibitionInfo struct {
	AlarmMessageCode
	// 告警抑制消息内容队列
	Data []*InhibitionData `json:"data"`
}

// InhibitionData 告警抑制数据
// 对应Java: AlarmMessageInhibitionInfo.InhibitionData
type InhibitionData struct {
	// 告警抑制点唯一索引号
	Mrid string `json:"mrid"`
	// 厂站ID
	StationMrid string `json:"stationMrid"`
	// 告警抑制点类型
	MridType int `json:"mridType"`
}
