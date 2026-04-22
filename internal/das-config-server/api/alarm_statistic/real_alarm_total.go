package alarm_statistic

// RealAlarmTotal 用户侧实时告警统计数据类
type RealAlarmTotal struct {
	// 设备日异常总次数（alarmCategory = 2）
	DayAbnormalTotal int `json:"dayAbnormalTotal"`
	// 设备日故障总次数（alarmCategory = 1）
	DayFaultTotal int `json:"dayFaultTotal"`
	// 设备周异常次数
	WeekAbnormalTotal int `json:"weekAbnormalTotal"`
	// 设备周故障次数
	WeekFaultTotal int `json:"weekFaultTotal"`
	// 设备月异常次数
	MonthAbnormalTotal int `json:"monthAbnormalTotal"`
	// 设备月故障次数
	MonthFaultTotal int `json:"monthFaultTotal"`
	// 设备年异常次数
	YearAbnormalTotal int `json:"yearAbnormalTotal"`
	// 设备年故障次数
	YearFaultTotal int `json:"yearFaultTotal"`
	// 设备周正常运行率
	WeekNormalRate float64 `json:"weekNormalRate"`
	// 设备月正常运行率
	MonthNormalRate float64 `json:"monthNormalRate"`
	// 设备年正常运行率
	YearNormalRate float64 `json:"yearNormalRate"`
}
