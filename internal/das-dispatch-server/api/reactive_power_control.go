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

// VoltageInfoVo 电压合格信息VO
type VoltageInfoVo struct {
	// RatedVoltage 额定电压值
	RatedVoltage float32 `json:"ratedVoltage"`

	// NowVoltage 当前电压值
	NowVoltage float32 `json:"nowVoltage"`

	// OverVoltage 过电压目标值
	OverVoltage float32 `json:"overVoltage"`

	// LowVoltage 低电压目标值
	LowVoltage float32 `json:"lowVoltage"`

	// NowLoad 电压合格率（当前负载率）
	NowLoad float32 `json:"nowLoad"`

	// TestVoltage 测试电压值
	TestVoltage float32 `json:"testVoltage"`

	// AreaId 区域id
	AreaId string `json:"areaId"`

	// MessageId 消息id
	MessageId string `json:"messageId"`
}

// LoadInfoVo 配变负载信息VO
type LoadInfoVo struct {
	// AreaId 区域id
	AreaId string `json:"areaId"`

	// MessageId 消息id
	MessageId string `json:"messageId"`

	// RatedCurrent 额定电流值
	RatedCurrent float32 `json:"ratedCurrent"`

	// NowCurrent 当前电流值
	NowCurrent float32 `json:"nowCurrent"`

	// TargetLoad 目标负载率
	TargetLoad float32 `json:"targetLoad"`

	// TargetCurrent 目标电流值
	TargetCurrent float32 `json:"targetCurrent"`

	// NowLoad 当前负载率
	NowLoad float32 `json:"nowLoad"`

	// TestCurrent 测试电流值
	TestCurrent float32 `json:"testCurrent"`
}
