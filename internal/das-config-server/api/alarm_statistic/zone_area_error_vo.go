package alarm_statistic

// ZoneAreaErrorVO 台区异常数据VO
type ZoneAreaErrorVO struct {
	// ID
	ID string `json:"id"`
	// 描述
	Desc string `json:"desc"`
	// 发生次数
	OccurrenceTimes string `json:"occurrenceTimes"`
	// 持续时间
	ContinuousTime string `json:"continuousTime"`
	// 台区id
	RadioAreaMrid string `json:"radioAreaMrid"`
}
