package optimizer

// VariableIndex 变量索引映射器
// 将所有优化变量展平为一维向量，提供索引映射
type VariableIndex struct {
	T int // 时刻数
}

// NumVars 返回总变量数
func (vi *VariableIndex) NumVars() int {
	return 9*(vi.T+1) + (vi.T + 2) // Pch,Pdis,Pbuy,Pkk,Ppv,Pzq,Psell,IsCharging,IsSelling + SOC
}

// Pch 充电功率索引
func (vi *VariableIndex) Pch(i int) int { return i }

// Pdis 放电功率索引
func (vi *VariableIndex) Pdis(i int) int { return (vi.T + 1) + i }

// Pbuy 购电功率索引
func (vi *VariableIndex) Pbuy(i int) int { return 2*(vi.T+1) + i }

// Pkk 可控负荷索引
func (vi *VariableIndex) Pkk(i int) int { return 3*(vi.T+1) + i }

// Ppv 光伏索引
func (vi *VariableIndex) Ppv(i int) int { return 4*(vi.T+1) + i }

// Pzq 沼气索引
func (vi *VariableIndex) Pzq(i int) int { return 5*(vi.T+1) + i }

// Psell 售电索引
func (vi *VariableIndex) Psell(i int) int { return 6*(vi.T+1) + i }

// IsCharging 充电标志索引
func (vi *VariableIndex) IsCharging(i int) int { return 7*(vi.T+1) + i }

// IsSelling 售电标志索引
func (vi *VariableIndex) IsSelling(i int) int { return 8*(vi.T+1) + i }

// SOC SOC索引
func (vi *VariableIndex) SOC(i int) int { return 9*(vi.T+1) + i }

// BuildBounds 构建变量边界
func (vi *VariableIndex) BuildBounds(params *SystemParameters) ([]float64, []float64) {
	n := vi.NumVars()
	lb := make([]float64, n)
	ub := make([]float64, n)

	// 默认边界
	for j := 0; j < n; j++ {
		lb[j] = 0
		ub[j] = 1e9
	}

	for i := 0; i <= vi.T; i++ {
		// Pch: [0, PChMax]
		lb[vi.Pch(i)] = 0
		ub[vi.Pch(i)] = params.PChMax
		// Pdis: [0, PDisMax]
		lb[vi.Pdis(i)] = 0
		ub[vi.Pdis(i)] = params.PDisMax
		// Pbuy: [0, 3600]
		lb[vi.Pbuy(i)] = 0
		ub[vi.Pbuy(i)] = 3600.0
		// Pkk: [PkkMin, PkkMax]（与Java版本对齐）
		lb[vi.Pkk(i)] = params.PkkMin
		ub[vi.Pkk(i)] = params.PkkMax
		// Ppv: [0, PvMax]
		lb[vi.Ppv(i)] = 0
		ub[vi.Ppv(i)] = params.PvMax
		// Pzq: [0, PzqMax]（避免下界与ConstraintDisableZq约束冲突）
		lb[vi.Pzq(i)] = 0
		ub[vi.Pzq(i)] = params.PzqMax
		// Psell: [0, 3600]
		lb[vi.Psell(i)] = 0
		ub[vi.Psell(i)] = 3600.0
		// IsCharging: [0, 1] (连续变量近似)
		lb[vi.IsCharging(i)] = 0
		ub[vi.IsCharging(i)] = 1.0
		// IsSelling: [0, 1] (连续变量近似)
		lb[vi.IsSelling(i)] = 0
		ub[vi.IsSelling(i)] = 1.0
	}

	// SOC: [SocMin, SocMax]
	for i := 0; i <= vi.T+1; i++ {
		lb[vi.SOC(i)] = params.SocMin
		ub[vi.SOC(i)] = params.SocMax
	}

	return lb, ub
}

// ExtractVariableBundle 从解向量中提取 VariableBundle
func (vi *VariableIndex) ExtractVariableBundle(solution []float64) *VariableBundle {
	vb := NewVariableBundle(vi.T)
	for i := 0; i <= vi.T; i++ {
		vb.Pch[i] = solution[vi.Pch(i)]
		vb.Pdis[i] = solution[vi.Pdis(i)]
		vb.Pbuy[i] = solution[vi.Pbuy(i)]
		vb.Pkk[i] = solution[vi.Pkk(i)]
		vb.Ppv[i] = solution[vi.Ppv(i)]
		vb.Pzq[i] = solution[vi.Pzq(i)]
		vb.Psell[i] = solution[vi.Psell(i)]
		vb.IsCharging[i] = solution[vi.IsCharging(i)]
		vb.IsSelling[i] = solution[vi.IsSelling(i)]
	}
	for i := 0; i <= vi.T+1; i++ {
		vb.SOC[i] = solution[vi.SOC(i)]
	}
	return vb
}
