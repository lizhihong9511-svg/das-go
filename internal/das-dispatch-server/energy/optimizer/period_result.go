package optimizer

// PeriodOptimizationResult 单个时间段的优化结果（汇总+详细）
type PeriodOptimizationResult struct {
	PeriodName     string         // 时段名称
	MomentResults  []*MomentResult // 每个时刻的详细结果
	FinalSOC       float64        // 最终SOC
	TotalPV        float64        // 光伏总量
	TotalZQ        float64        // 沼气总量
	TotalCharge    float64        // 充电总量
	TotalDischarge float64        // 放电总量
	TotalBuy       float64        // 购电总量
	TotalPkk       float64        // 可控负荷总量
	RenewableRatio float64        // 可再生能源占比
	TotalSell      float64        // 售电总量
	TotalLoad      float64        // 负荷总量
	Price          float64        // 电价
}
