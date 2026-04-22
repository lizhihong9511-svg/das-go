package alarm_statistic

// AlarmStatisticVO 告警统计VO
// @Description 告警统计数据
type AlarmStatisticVO struct {
	// 全部
	// Required: true
	AllType int64 `json:"allType" example:"100"`
	// 事故
	// Required: true
	Accident int64 `json:"accident" example:"10"`
	// 异常
	// Required: true
	Abnormal int64 `json:"abnormal" example:"20"`
	// 越限
	// Required: true
	OverLimit int64 `json:"overLimit" example:"30"`
	// 变位
	// Required: true
	Displacement int64 `json:"displacement" example:"25"`
	// 告知
	// Required: true
	Inform int64 `json:"inform" example:"15"`
}
