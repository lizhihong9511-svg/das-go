package optimizer

// MomentResult 单个时刻的优化结果
type MomentResult struct {
	Moment string  // 时刻字符串，如 "06:00"
	Pv     float64 // 光伏功率
	Zq     float64 // 沼气功率
	Pch    float64 // 充电功率
	Pdis   float64 // 放电功率
	Pbuy   float64 // 购电功率
	Pkk    float64 // 可控负荷功率
	Load   float64 // 不可控负荷功率
	Soc    float64 // SOC
	Psell  float64 // 售电功率
}
