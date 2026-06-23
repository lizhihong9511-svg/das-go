package optimizer

import (
	"math"

	"git.utapp.cn/das-go/internal/das-dispatch-server/energy/enums"
)

// ConstraintBuilder 约束构建器
type ConstraintBuilder struct {
	vi   *VariableIndex
	Aeq  [][]float64
	Beq  []float64
	Aub  [][]float64
	Bub  []float64
}

// NewConstraintBuilder 创建约束构建器
func NewConstraintBuilder(vi *VariableIndex) *ConstraintBuilder {
	return &ConstraintBuilder{vi: vi}
}

// addEq 添加等式约束
func (cb *ConstraintBuilder) addEq(coeffs map[int]float64, rhs float64) {
	row := make([]float64, cb.vi.NumVars())
	for j, v := range coeffs {
		row[j] = v
	}
	cb.Aeq = append(cb.Aeq, row)
	cb.Beq = append(cb.Beq, rhs)
}

// addUb 添加不等式约束 (<=)
func (cb *ConstraintBuilder) addUb(coeffs map[int]float64, rhs float64) {
	row := make([]float64, cb.vi.NumVars())
	for j, v := range coeffs {
		row[j] = v
	}
	cb.Aub = append(cb.Aub, row)
	cb.Bub = append(cb.Bub, rhs)
}

// BuildConstraints 构建所有约束
func (cb *ConstraintBuilder) BuildConstraints(
	strategy *TimePeriodStrategy,
	params *SystemParameters,
	loadData, pvData []float64,
) {
	T := cb.vi.T
	deltaT := params.DeltaT

	// 1. 功率平衡约束
	cb.addPowerBalance(loadData)

	// 2. SOC 初始约束
	cb.addEq(map[int]float64{cb.vi.SOC(0): 1.0}, params.SocIni)

	// 3. SOC 递推约束
	for i := 0; i <= T; i++ {
		cb.addEq(map[int]float64{
			cb.vi.SOC(i + 1): 1.0,
			cb.vi.SOC(i):     -1.0,
			cb.vi.Pch(i):     -params.EtaCh * deltaT,
			cb.vi.Pdis(i):    deltaT / params.EtaDis,
		}, 0)
	}

	// 4. 充放电互斥约束（大M法，连续变量近似）
	PCH_MAX := params.PChMax
	PDIS_MAX := params.PDisMax
	for i := 0; i <= T; i++ {
		// Pch <= PCH_MAX * isCharging
		cb.addUb(map[int]float64{
			cb.vi.Pch(i):        1.0,
			cb.vi.IsCharging(i): -PCH_MAX,
		}, 0)
		// Pdis <= PDIS_MAX * (1 - isCharging)  =>  Pdis + PDIS_MAX * isCharging <= PDIS_MAX
		cb.addUb(map[int]float64{
			cb.vi.Pdis(i):       1.0,
			cb.vi.IsCharging(i): PDIS_MAX,
		}, PDIS_MAX)
	}

	// 5. 禁止沼气发电
	if _, ok := strategy.EnabledConstraints[enums.ConstraintDisableZq]; ok {
		for i := 0; i <= T; i++ {
			cb.addEq(map[int]float64{cb.vi.Pzq(i): 1.0}, 0)
		}
	}

	// 5.5. Pkk下界约束（必须添加，适应动态负荷）
	for i := 0; i <= T; i++ {
		// Pkk >= min(PkkMin, loadData[i]) 避免约束过紧
		effectiveMin := params.PkkMin
		if loadData[i] < effectiveMin {
			effectiveMin = loadData[i] // 允许Pkk低至负荷值
		}
		cb.addUb(map[int]float64{cb.vi.Pkk(i): -1.0}, -effectiveMin)
	}

	// 6. 充电恒定约束
	if _, ok := strategy.EnabledConstraints[enums.ConstraintChargeFix]; ok {
		for i := 1; i <= T; i++ {
			cb.addUb(map[int]float64{
				cb.vi.Pch(i):     1.0,
				cb.vi.Pch(i - 1): -1.0,
			}, 0)
			cb.addUb(map[int]float64{
				cb.vi.Pch(i - 1): 1.0,
				cb.vi.Pch(i):     -1.0,
			}, 0)
		}
	}

	// 7. 沼气调节约束
	if _, ok := strategy.EnabledConstraints[enums.ConstraintZqAdjustable]; ok {
		for i := 0; i <= T; i++ {
			cb.addUb(map[int]float64{cb.vi.Pzq(i): 1.0}, params.PzqMax)
		}
	}

	// 8. 降负荷约束（已在5.5中统一处理）
	// if _, ok := strategy.EnabledConstraints[enums.ConstraintLoadDown]; ok {
	// 	// 逻辑已合并到5.5节
	// }

	// 9. 充电平滑约束
	if _, ok := strategy.EnabledConstraints[enums.ConstraintChargeSmooth]; ok {
		maxChargeChange := 10.0
		for i := 1; i <= T; i++ {
			cb.addUb(map[int]float64{
				cb.vi.Pch(i):     1.0,
				cb.vi.Pch(i - 1): -1.0,
			}, maxChargeChange)
			cb.addUb(map[int]float64{
				cb.vi.Pch(i - 1): 1.0,
				cb.vi.Pch(i):     -1.0,
			}, maxChargeChange)
		}
	}

	// 10. SOC 平滑约束
	if _, ok := strategy.EnabledConstraints[enums.ConstraintSocSmooth]; ok {
		maxSOCChange := 30.0
		for i := 1; i <= T; i++ {
			cb.addUb(map[int]float64{
				cb.vi.SOC(i):     1.0,
				cb.vi.SOC(i - 1): -1.0,
			}, maxSOCChange)
			cb.addUb(map[int]float64{
				cb.vi.SOC(i - 1): 1.0,
				cb.vi.SOC(i):     -1.0,
			}, maxSOCChange)
		}
	}

	// 11. 禁止储能放电
	if _, ok := strategy.EnabledConstraints[enums.ConstraintDisableDischarge]; ok {
		for i := 0; i <= T; i++ {
			cb.addEq(map[int]float64{cb.vi.Pdis(i): 1.0}, 0)
		}
	}

	// 12. 购售电互斥约束（连续变量近似）
	if _, ok := strategy.EnabledConstraints[enums.ConstraintBuySellMutex]; ok {
		M := math.Max(3600.0, 3600.0) + 1.0
		for i := 0; i <= T; i++ {
			// 使用连续标志变量 isSelling[i] ∈ [0,1] 近似
			// isSelling ≈ 0 时：允许购电，禁止售电
			// isSelling ≈ 1 时：允许售电，禁止购电
			// Psell <= M * isSelling
			cb.addUb(map[int]float64{
				cb.vi.Psell(i):    1.0,
				cb.vi.IsSelling(i): -M,
			}, 0)
			// Pbuy <= M * (1 - isSelling)  =>  Pbuy + M * isSelling <= M
			cb.addUb(map[int]float64{
				cb.vi.Pbuy(i):     1.0,
				cb.vi.IsSelling(i): M,
			}, M)
		}
	}

	// 13. 光伏固定功率
	for i := 0; i <= T; i++ {
		cb.addEq(map[int]float64{cb.vi.Ppv(i): 1.0}, pvData[i])
	}
}

// addPowerBalance 添加功率平衡约束
func (cb *ConstraintBuilder) addPowerBalance(loadData []float64) {
	T := cb.vi.T
	for i := 0; i <= T; i++ {
		cb.addEq(map[int]float64{
			cb.vi.Ppv(i):  1.0,
			cb.vi.Pzq(i):  1.0,
			cb.vi.Pdis(i): 1.0,
			cb.vi.Pbuy(i): 1.0,
			cb.vi.Pch(i):  -1.0,
			cb.vi.Pkk(i):  -1.0,
			cb.vi.Psell(i): -1.0,
		}, loadData[i])
	}
}
