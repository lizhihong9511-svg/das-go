package optimizer

import (
	"git.utapp.cn/das-go/internal/das-dispatch-server/energy/enums"
)

// ObjectiveBuilder 目标函数构建器
type ObjectiveBuilder struct {
	vi     *VariableIndex
	coeffs []float64
}

// NewObjectiveBuilder 创建目标函数构建器
func NewObjectiveBuilder(vi *VariableIndex) *ObjectiveBuilder {
	return &ObjectiveBuilder{
		vi:     vi,
		coeffs: make([]float64, vi.NumVars()),
	}
}

// BuildObjectives 构建目标函数
// 返回最小化问题的目标函数系数
func (ob *ObjectiveBuilder) BuildObjectives(
	strategy *TimePeriodStrategy,
	params *SystemParameters,
) []float64 {
	T := ob.vi.T
	deltaT := params.DeltaT
	commonCoef := 0.1

	// 1. 最高优先级：最大化可再生能源（光伏+沼气）
	if _, ok := strategy.EnabledObjectives[enums.MaxPv]; ok {
		weight := strategy.ObjectiveWeights[enums.MaxPv]
		if weight == 0 {
			weight = 400.0
		}
		for i := 0; i <= T; i++ {
			ob.coeffs[ob.vi.Ppv(i)] += -commonCoef * deltaT * weight // 负号=最大化
		}
	}
	if _, ok := strategy.EnabledObjectives[enums.MaxZq]; ok {
		weight := strategy.ObjectiveWeights[enums.MaxZq]
		if weight == 0 {
			weight = 400.0
		}
		for i := 0; i <= T; i++ {
			ob.coeffs[ob.vi.Pzq(i)] += -commonCoef * deltaT * weight
		}
	}

	// 最小化沼气
	if _, ok := strategy.EnabledObjectives[enums.MinZq]; ok {
		weight := strategy.ObjectiveWeights[enums.MinZq]
		if weight == 0 {
			weight = 400.0
		}
		for i := 0; i <= T; i++ {
			ob.coeffs[ob.vi.Pzq(i)] += commonCoef * deltaT * weight
		}
	}

	// 2. 第二优先级：最小化可控负荷
	if _, ok := strategy.EnabledObjectives[enums.MinPkk]; ok {
		weight := strategy.ObjectiveWeights[enums.MinPkk]
		if weight == 0 {
			weight = 300.0
		}
		for i := 0; i <= T; i++ {
			ob.coeffs[ob.vi.Pkk(i)] += commonCoef * deltaT * weight
		}
	}

	// 最大化可控负荷
	if _, ok := strategy.EnabledObjectives[enums.MaxPkk]; ok {
		weight := strategy.ObjectiveWeights[enums.MaxPkk]
		if weight == 0 {
			weight = 300.0
		}
		for i := 0; i <= T; i++ {
			ob.coeffs[ob.vi.Pkk(i)] += -commonCoef * deltaT * weight
		}
	}

	// 3. 第三优先级：最小化购电
	if _, ok := strategy.EnabledObjectives[enums.MinBuy]; ok {
		weight := strategy.ObjectiveWeights[enums.MinBuy]
		if weight == 0 {
			weight = 1600.0
		}
		for i := 0; i <= T; i++ {
			ob.coeffs[ob.vi.Pbuy(i)] += commonCoef * deltaT * weight
		}
	}

	// 最小化售电
	if _, ok := strategy.EnabledObjectives[enums.MinSell]; ok {
		weight := strategy.ObjectiveWeights[enums.MinSell]
		if weight == 0 {
			weight = 2000.0
		}
		for i := 0; i <= T; i++ {
			ob.coeffs[ob.vi.Psell(i)] += commonCoef * deltaT * weight
		}
	}

	// 4. 第四优先级：最小化放电
	if _, ok := strategy.EnabledObjectives[enums.MinDischarge]; ok {
		weight := strategy.ObjectiveWeights[enums.MinDischarge]
		if weight == 0 {
			weight = 100.0
		}
		for i := 0; i <= T; i++ {
			ob.coeffs[ob.vi.Pdis(i)] += commonCoef * deltaT * weight
		}
	}

	// 5. 最大化SOC
	if _, ok := strategy.EnabledObjectives[enums.MaxSoc]; ok {
		weight := strategy.ObjectiveWeights[enums.MaxSoc]
		if weight == 0 {
			weight = 1600.0
		}
		for i := 0; i <= T+1; i++ {
			ob.coeffs[ob.vi.SOC(i)] += -commonCoef * 0.1 * weight
		}
	}

	return ob.coeffs
}
