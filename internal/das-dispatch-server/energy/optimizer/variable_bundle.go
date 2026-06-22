package optimizer

// VariableBundle 变量容器类：封装一个时间段内的所有优化变量
type VariableBundle struct {
	// 各变量数组（长度为 T+1，对应时刻 0~T）
	Pch         []float64 // 充电功率
	Pdis        []float64 // 放电功率
	Pbuy        []float64 // 购电功率
	Pkk         []float64 // 可控负荷功率
	Ppv         []float64 // 光伏发电功率
	Pzq         []float64 // 沼气发电功率
	SOC         []float64 // 荷电状态（长度为 T+2，包含初始和最终状态）
	IsCharging  []float64 // 充放电标志（0/1）
	IsSelling   []float64 // 售电购电标志（0/1）
	Psell       []float64 // 售电功率（时刻0~T）

	// 通用参数
	EtaCh    float64 // 充电效率
	EtaDis   float64 // 放电效率
	DeltaT   float64 // 时间间隔（15分钟=0.25小时）
	SocMin   float64 // SOC下限
	SocMax   float64 // SOC上限
	PbuyMax  float64 // 最大购电功率
	PbuyMin  float64 // 最小购电功率
	PsellMax float64 // 最大售电功率
	PsellMin float64 // 最小售电功率
	PzqMin   float64 // 沼气最小功率
	PzqMax   float64 // 沼气最大功率
	PvMax    float64 // 光伏最大功率
}

// NewVariableBundle 创建变量容器
// T: 时间段内的时刻数（如 0~6 点共 23 个时刻，T=23）
func NewVariableBundle(T int) *VariableBundle {
	return &VariableBundle{
		Pch:        make([]float64, T+1),       // 时刻 0~T
		Pdis:       make([]float64, T+1),
		Pbuy:       make([]float64, T+1),
		Pkk:        make([]float64, T+1),
		Ppv:        make([]float64, T+1),
		Pzq:        make([]float64, T+1),
		SOC:        make([]float64, T+2),       // 时刻 0~T+1（含初始和最终状态）
		IsCharging: make([]float64, T+1),       // 时刻 0~T
		IsSelling:  make([]float64, T+1),
		Psell:      make([]float64, T+1),
		EtaCh:      0.85,
		EtaDis:     0.85,
		PbuyMax:    3600.0,
		PbuyMin:    0.0,
		PsellMax:   3600.0,
		PsellMin:   0.0,
		PzqMin:     45.0,
		PzqMax:     150.0,
		PvMax:      200.0,
	}
}
