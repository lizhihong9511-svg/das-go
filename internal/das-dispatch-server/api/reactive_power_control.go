package api

// CourtsInfoVo 台区统计信息
type CourtsInfoVo struct {
	// 台区总数
	Counts int `json:"counts"`

	// 最大台区电压
	MaxValue float32 `json:"maxValue"`

	// 最小台区电压
	MinValue float32 `json:"minValue"`

	// 电压越上限台区
	Up int `json:"up"`

	// 电压越下限台区
	Down int `json:"down"`

	// 电压合格率
	Rate float32 `json:"rate"`

	// 电压监视
	Monitor []*MonitorInfo `json:"monitor"`
}

// MonitorInfo 电压监视信息
type MonitorInfo struct {
	// 电压
	Vol float32 `json:"vol"`

	// 功率因数
	Cos float32 `json:"cos"`

	// 台区id
	ID string `json:"id"`

	// 台区名称
	Name string `json:"name"`
}