package alarm_rpc

// AlarmRpcOperaotorInfo RPC告警操作接口
type AlarmRpcOperaotorInfo struct {
	// 操作消息ID
	Code *string `json:"code"`
	// 操作人
	Operator *string `json:"operator"`
	// 操作时间,如果是告警确认则为确认告警时间
	Time *int64 `json:"time"`
	// 操作告警列表
	Data []*OperatorDataItem `json:"data"`
}

// OperatorDataItem 告警操作内容
type OperatorDataItem struct {
	// 厂站ID
	StationMrid *string `json:"stationMrid"`
	// 点唯一ID
	Mrid *string `json:"mrid"`
	// 点类型
	MridType *int `json:"mridType"`
	// 告警产生时间
	Time *int64 `json:"time"`
	// 告警级别
	AlarmLevel *int `json:"alarmLevel"`
}
