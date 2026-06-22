package optimizer

// SystemParameters 系统参数
type SystemParameters struct {
	SocMin   float64 // SOC下限
	SocMax   float64 // SOC上限
	PChMax   float64 // 最大充电功率
	PDisMax  float64 // 最大放电功率
	PkkMax   float64 // 可控负荷上限
	PkkMin   float64 // 可控负荷下限
	PzqMax   float64 // 沼气最大功率
	PvMax    float64 // 光伏最大功率
	SocIni   float64 // 初始SOC
	DeltaT   float64 // 时间间隔
	Count    int     // 时刻数量
	EtaCh    float64 // 充电效率
	EtaDis   float64 // 放电效率
}
