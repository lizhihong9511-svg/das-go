package alarm_statistic

// AlarmStatisticVO 告警统计VO
// @Description 告警统计数据
// 注意：gorm 列名必须与统计 SQL 的别名保持一致（全小写下划线），
// 否则 GORM Scan 匹配不到字段时会静默保留 0 值而不报错。
type AlarmStatisticVO struct {
	// 全部
	// Required: true
	AllType int64 `json:"allType" example:"100" gorm:"column:all_type"`
	// 事故
	// Required: true
	Accident int64 `json:"accident" example:"10" gorm:"column:accident"`
	// 异常
	// Required: true
	Abnormal int64 `json:"abnormal" example:"20" gorm:"column:abnormal"`
	// 越限
	// Required: true
	OverLimit int64 `json:"overLimit" example:"30" gorm:"column:over_limit"`
	// 变位
	// Required: true
	Displacement int64 `json:"displacement" example:"25" gorm:"column:displacement"`
	// 告知
	// Required: true
	Inform int64 `json:"inform" example:"15" gorm:"column:inform"`
}
