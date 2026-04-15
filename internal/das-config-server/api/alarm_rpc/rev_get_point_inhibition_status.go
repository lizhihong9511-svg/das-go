package alarm_rpc

// RevGetPointInhibitionStatus
type RevGetPointInhibitionStatus struct {
	// 消息code
	Code *string `json:"code"`
	// 时间
	Time *int64 `json:"time"`
	// 结果
	Result *int `json:"result"`
	// 原因
	Reason *string `json:"reason"`
	// 数据
	Data []*InhibitionInfo `json:"data"`
}
