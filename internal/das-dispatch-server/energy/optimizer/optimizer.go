package optimizer

import (
	"fmt"
	"strconv"
	"strings"

	dasConfigApi "git.utapp.cn/das-go/internal/das-config-server/api"
	energyApi "git.utapp.cn/das-go/internal/das-dispatch-server/energy/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/energy/enums"
)

// UnifiedOptimizer 统一能源优化器
type UnifiedOptimizer struct {
	loadStrategiesFunc func(string) []*TimePeriodStrategy
}

// NewUnifiedOptimizer 创建优化器
func NewUnifiedOptimizer() *UnifiedOptimizer {
	return &UnifiedOptimizer{}
}

// SetStrategyLoader 设置策略加载函数
func (uo *UnifiedOptimizer) SetStrategyLoader(loader func(string) []*TimePeriodStrategy) {
	uo.loadStrategiesFunc = loader
}

// SimulateAndOptimize 模拟优化
func (uo *UnifiedOptimizer) SimulateAndOptimize(dto *energyApi.SimulationReqDTO) *energyApi.SimulationRspDTO {
	// 1. 生成模拟数据
	simulationData := uo.generateSimulationData(dto)

	// 2. 提取数据
	loadData := uo.extractPowerValues(dto.LoadList)
	pvData := uo.extractPowerValues(dto.PvList)
	initialSOC := simulationData["initialSOC"].(float64)
	systemParams := simulationData["systemParams"].(map[string]float64)

	// 3. 执行优化
	fullResult := uo.Optimize(dto.AreaId, loadData, pvData, initialSOC, systemParams)

	// 4. 封装结果
	return uo.buildSimulationRspDTO(fullResult)
}

// Optimize 主优化方法
func (uo *UnifiedOptimizer) Optimize(
	areaId string,
	loadData, pvData []float64,
	initialSOC float64,
	systemParams map[string]float64,
) []*PeriodOptimizationResult {
	// 1. 加载策略配置
	strategies := uo.loadStrategies(areaId)
	if len(strategies) == 0 {
		return nil
	}

	// 2. 初始化全时段结果容器
	var fullResult []*PeriodOptimizationResult
	previousFinalSOC := initialSOC

	// 3. 准备系统参数
	params := uo.prepareSystemParameters(systemParams)

	// 4. 按时间段执行优化
	for _, strategy := range strategies {
		timeSlot := uo.calculateTimeSlot(strategy)
		periodLoadData := uo.extractPeriodData(loadData, timeSlot)
		periodPvData := uo.extractPeriodData(pvData, timeSlot)

		params.SocIni = previousFinalSOC
		params.DeltaT = 1.0 / 4
		params.Count = timeSlot.TotalMoments

		periodResult := uo.optimizePeriod(strategy, periodLoadData, periodPvData, params)
		if periodResult != nil {
			fullResult = append(fullResult, periodResult)
			previousFinalSOC = periodResult.FinalSOC
		}
	}

	return fullResult
}

// optimizePeriod 优化单个时间段
func (uo *UnifiedOptimizer) optimizePeriod(
	strategy *TimePeriodStrategy,
	loadData, pvData []float64,
	params *SystemParameters,
) *PeriodOptimizationResult {
	T := params.Count
	vi := &VariableIndex{T: T}

	// 构建约束
	cb := NewConstraintBuilder(vi)
	cb.BuildConstraints(strategy, params, loadData, pvData)

	// 构建目标函数
	ob := NewObjectiveBuilder(vi)
	c := ob.BuildObjectives(strategy, params)

	// 构建变量边界
	lb, ub := vi.BuildBounds(params)

	// 求解 LP
	model := &LPModel{
		C:   c,
		Aeq: cb.Aeq,
		Beq: cb.Beq,
		Aub: cb.Aub,
		Bub: cb.Bub,
		LB:  lb,
		UB:  ub,
	}

	solution := SolveLP(model)
	if !solution.Success {
		fmt.Printf("LP 求解失败: 策略=%s, T=%d, SocIni=%.2f, SocMin=%.2f, SocMax=%.2f\n",
			strategy.Name, T, params.SocIni, params.SocMin, params.SocMax)
		fmt.Printf("  PzqMax=%.2f, PkkMin=%.2f, PkkMax=%.2f\n", params.PzqMax, params.PkkMin, params.PkkMax)
		// 计算负荷范围
		minLoad, maxLoad := loadData[0], loadData[0]
		for _, l := range loadData {
			if l < minLoad {
				minLoad = l
			}
			if l > maxLoad {
				maxLoad = l
			}
		}
		fmt.Printf("  实际负荷范围: [%.2f, %.2f]\n", minLoad, maxLoad)
		fmt.Printf("  约束数量: Aeq=%d, Aub=%d\n", len(model.Aeq), len(model.Aub))
		return nil
	}

	// 提取结果
	return uo.extractPeriodResult(strategy, vi, solution, loadData, pvData, params)
}

// extractPeriodResult 提取单时段结果
func (uo *UnifiedOptimizer) extractPeriodResult(
	strategy *TimePeriodStrategy,
	vi *VariableIndex,
	solution *LPSolution,
	loadData, pvData []float64,
	params *SystemParameters,
) *PeriodOptimizationResult {
	T := params.Count
	deltaT := params.DeltaT

	momentResults := make([]*MomentResult, T+1)
	totalPV, totalZQ, totalCharge, totalDischarge := 0.0, 0.0, 0.0, 0.0
	totalBuy, totalPkk, totalLoad, totalSell := 0.0, 0.0, 0.0, 0.0

	for i := 0; i <= T; i++ {
		moment := &MomentResult{}

		// 计算当前时间
		totalMinutes := strategy.StartMinute + i*15
		currentHour := strategy.StartHour + (totalMinutes / 60)
		currentMinute := totalMinutes % 60
		moment.Moment = fmt.Sprintf("%02d:%02d", currentHour, currentMinute)

		moment.Pv = pvData[i]
		moment.Zq = solution.X[vi.Pzq(i)]
		moment.Pch = solution.X[vi.Pch(i)]
		moment.Pdis = solution.X[vi.Pdis(i)]
		moment.Pbuy = solution.X[vi.Pbuy(i)]
		moment.Pkk = solution.X[vi.Pkk(i)]
		moment.Soc = solution.X[vi.SOC(i)]
		moment.Psell = solution.X[vi.Psell(i)]
		moment.Load = loadData[i]

		momentResults[i] = moment

		if i < T {
			totalPV += pvData[i] * deltaT
			totalZQ += moment.Zq * deltaT
			totalCharge += moment.Pch * deltaT
			totalDischarge += moment.Pdis * deltaT
			totalBuy += moment.Pbuy * deltaT
			totalPkk += moment.Pkk * deltaT
			totalLoad += loadData[i] * deltaT
			totalSell += moment.Psell * deltaT
		}
	}

	renewableRatio := 0.0
	if totalLoad+totalPkk > 0 {
		renewableRatio = (totalPV + totalZQ) / (totalLoad + totalPkk) * 100
	}
	finalSOC := solution.X[vi.SOC(T+1)]

	return &PeriodOptimizationResult{
		PeriodName:     strategy.Name,
		MomentResults:  momentResults,
		FinalSOC:       finalSOC,
		TotalPV:        totalPV,
		TotalZQ:        totalZQ,
		TotalCharge:    totalCharge,
		TotalDischarge: totalDischarge,
		TotalBuy:       totalBuy,
		TotalPkk:       totalPkk,
		RenewableRatio: renewableRatio,
		TotalSell:      totalSell,
		TotalLoad:      totalLoad,
		Price:          strategy.Price,
	}
}

// buildSimulationRspDTO 构建模拟响应
func (uo *UnifiedOptimizer) buildSimulationRspDTO(
	fullResult []*PeriodOptimizationResult,
) *energyApi.SimulationRspDTO {
	rsp := &energyApi.SimulationRspDTO{}
	const PRICE = 0.32

	totalPV, totalZQ, totalCharge, totalDischarge := 0.0, 0.0, 0.0, 0.0
	totalBuy, totalPkk, totalSell, totalLoad := 0.0, 0.0, 0.0, 0.0
	totalPVMoney, totalZQMoney, totalBuyMoney, totalPkkMoney := 0.0, 0.0, 0.0, 0.0
	totalChargeMoney, totalDischargeMoney, totalSellMoney, totalLoadMoney := 0.0, 0.0, 0.0, 0.0

	var storageList, biogasList, controlList, electricList []*energyApi.PowerValueDTO
	var storagePriceList, biogasPriceList, controlPriceList, electricPriceList []*energyApi.PowerValueDTO
	var pvPriceList, loadPriceList, meanPriceList, sumPriceList []*energyApi.PowerValueDTO

	for _, period := range fullResult {
		totalPV += period.TotalPV
		totalPVMoney += period.TotalPV * period.Price
		totalZQ += period.TotalZQ
		totalZQMoney += period.TotalZQ * period.Price
		totalCharge += period.TotalCharge
		totalChargeMoney += period.TotalCharge * period.Price
		totalDischarge += period.TotalDischarge
		totalDischargeMoney += period.TotalDischarge * period.Price
		totalBuy += period.TotalBuy
		totalBuyMoney += period.TotalBuy * period.Price
		totalPkk += period.TotalPkk
		totalPkkMoney += period.TotalPkk * period.Price
		totalSell += period.TotalSell
		totalSellMoney += period.TotalSell * PRICE
		totalLoad += period.TotalLoad
		totalLoadMoney += period.TotalLoad * period.Price

		for _, moment := range period.MomentResults {
			storageList = append(storageList, &energyApi.PowerValueDTO{
				Time:  moment.Moment,
				Value: moment.Pdis - moment.Pch,
			})
			biogasList = append(biogasList, &energyApi.PowerValueDTO{
				Time:  moment.Moment,
				Value: moment.Zq,
			})
			controlList = append(controlList, &energyApi.PowerValueDTO{
				Time:  moment.Moment,
				Value: moment.Pkk,
			})
			electricList = append(electricList, &energyApi.PowerValueDTO{
				Time:  moment.Moment,
				Value: moment.Pbuy - moment.Psell,
			})
			storagePriceList = append(storagePriceList, &energyApi.PowerValueDTO{
				Time:  moment.Moment,
				Value: moment.Pch * period.Price * 0.25,
			})
			biogasPriceList = append(biogasPriceList, &energyApi.PowerValueDTO{
				Time:  moment.Moment,
				Value: moment.Zq * PRICE * 0.25,
			})
			controlPriceList = append(controlPriceList, &energyApi.PowerValueDTO{
				Time:  moment.Moment,
				Value: moment.Pkk * period.Price * 0.25,
			})
			electricPriceList = append(electricPriceList, &energyApi.PowerValueDTO{
				Time:  moment.Moment,
				Value: moment.Pbuy * period.Price * 0.25,
			})
			pvPriceList = append(pvPriceList, &energyApi.PowerValueDTO{
				Time:  moment.Moment,
				Value: moment.Pv * period.Price * 0.25,
			})
			loadPriceList = append(loadPriceList, &energyApi.PowerValueDTO{
				Time:  moment.Moment,
				Value: moment.Load * period.Price * 0.25,
			})
			denominator := moment.Load + moment.Pkk
			if denominator > 0 {
				meanPriceList = append(meanPriceList, &energyApi.PowerValueDTO{
					Time:  moment.Moment,
					Value: (moment.Pbuy*period.Price - moment.Psell*PRICE) / denominator,
				})
			}
			sumPriceList = append(sumPriceList, &energyApi.PowerValueDTO{
				Time:  moment.Moment,
				Value: (moment.Pbuy*period.Price - moment.Psell*PRICE) * 0.25,
			})
		}
	}

	totalSellIncome := totalSell * PRICE
	totalConsumption := totalLoad + totalPkk
	meanPrice := 0.0
	if totalConsumption > 0 {
		meanPrice = (totalBuyMoney - totalSellIncome) / totalConsumption
	}

	rsp.PowerGeneration = totalPV + totalZQ
	rsp.PowerGenerationValue = totalPVMoney + totalZQMoney
	rsp.PowerSale = totalSell
	rsp.PowerSaleValue = totalSellMoney
	rsp.PowerPurchase = totalBuy
	rsp.PowerPurchaseValue = totalBuyMoney
	rsp.PowerConsumption = totalConsumption
	rsp.PowerConsumptionValue = totalBuyMoney - totalSellIncome
	rsp.MeanValue = meanPrice
	rsp.PvGenerationDay = totalPV
	rsp.PvCarbonDay = totalPV * 0.997
	rsp.BiogasGenerationDay = totalZQ
	rsp.BiogasCarbonDay = totalZQ * 6.6
	rsp.PvGenerationSum = totalPV
	rsp.PvCarbonDaySum = totalPV * 0.997
	rsp.BiogasGenerationSum = totalZQ
	rsp.BiogasCarbonDaySum = totalZQ * 6.6
	rsp.StorageList = storageList
	rsp.BiogasList = biogasList
	rsp.ControlList = controlList
	rsp.ElectricList = electricList
	rsp.StoragePriceList = storagePriceList
	rsp.BiogasPriceList = biogasPriceList
	rsp.ControlPriceList = controlPriceList
	rsp.ElectricPriceList = electricPriceList
	rsp.PvPriceList = pvPriceList
	rsp.LoadPriceList = loadPriceList
	rsp.MeanPriceList = meanPriceList
	rsp.SumPriceList = sumPriceList

	return rsp
}

// loadStrategies 加载策略配置
func (uo *UnifiedOptimizer) loadStrategies(areaId string) []*TimePeriodStrategy {
	// 优先使用外部加载函数
	if uo.loadStrategiesFunc != nil {
		strategies := uo.loadStrategiesFunc(areaId)
		if len(strategies) > 0 {
			return strategies
		}
	}
	// 默认策略（测试用）
	return []*TimePeriodStrategy{
		{
			Name:              "默认策略",
			StartHour:         0,
			StartMinute:       0,
			EndHour:           23,
			EndMinute:         45,
			EnabledObjectives: map[enums.ObjectiveItem]struct{}{enums.MinBuy: {}},
			EnabledConstraints: map[enums.ConstraintItem]struct{}{
				enums.ConstraintPowerBalance:         {},
				enums.ConstraintChargeDischargeMutex: {},
				enums.ConstraintSocLimit:             {},
				enums.ConstraintSocSmooth:            {},
			},
			ObjectiveWeights: map[enums.ObjectiveItem]float64{enums.MinBuy: 1600.0},
			Price:            0.32,
		},
	}
}

// isMinObjective 判断是否为 MIN_* 类型目标，与 Java 的 objectiveItem.name().contains("MIN") 对齐
func isMinObjective(item enums.ObjectiveItem) bool {
	return item == enums.MinPkk || item == enums.MinZq || item == enums.MinDischarge ||
		item == enums.MinBuy || item == enums.MinSell
}

// ConvertToTimePeriodStrategy 将 EconomicStrategyVo 转换为 TimePeriodStrategy
func ConvertToTimePeriodStrategy(strategyVo *dasConfigApi.EconomicStrategyVo) *TimePeriodStrategy {
	strategy := &TimePeriodStrategy{
		Name:               strategyVo.RegulationTarget,
		StartHour:          parseTimeToHour(strategyVo.StartTime),
		StartMinute:        parseTimeToMinute(strategyVo.StartTime),
		EndHour:            parseTimeToHour(strategyVo.EndTime),
		EndMinute:          parseTimeToMinute(strategyVo.EndTime),
		Price:              strategyVo.ElectricityPrice,
		EnabledObjectives:  make(map[enums.ObjectiveItem]struct{}),
		EnabledConstraints: make(map[enums.ConstraintItem]struct{}),
		ObjectiveWeights:   make(map[enums.ObjectiveItem]float64),
	}

	if strategy.Price == 0 {
		strategy.Price = 0.32
	}

	const PRIORITY = 4
	const WEIGHT = 100.0

	// 解析策略信息中的目标
	for _, info := range strategyVo.EconomicStrategyInfos {
		objectiveItem := enums.GetObjectiveItem(info.RegulationResource, info.TargetStatus)
		if objectiveItem != nil {
			strategy.EnabledObjectives[*objectiveItem] = struct{}{}
			var weight float64
			if isMinObjective(*objectiveItem) || (objectiveItem.Resource == "STORAGE" && objectiveItem.Target == "CHARGE") {
				// MIN_* 目标和 MAX_SOC 使用 (3 + priority) * WEIGHT，与 Java 对齐
				weight = float64(3+info.Priority) * WEIGHT
			} else {
				weight = float64(PRIORITY-info.Priority) * WEIGHT
			}
			strategy.ObjectiveWeights[*objectiveItem] = weight
		}
	}

	// 默认启用约束
	strategy.EnabledConstraints[enums.ConstraintPowerBalance] = struct{}{}
	strategy.EnabledConstraints[enums.ConstraintChargeDischargeMutex] = struct{}{}
	strategy.EnabledConstraints[enums.ConstraintSocLimit] = struct{}{}
	strategy.EnabledConstraints[enums.ConstraintSocSmooth] = struct{}{}
	strategy.EnabledConstraints[enums.ConstraintChargeSmooth] = struct{}{}

	// 根据策略类型添加特定约束和目标
	target := strategyVo.RegulationTarget
	if target == "STORAGE_TARGET" || target == "储能目标" {
		strategy.EnabledConstraints[enums.ConstraintDisableZq] = struct{}{}
		strategy.EnabledConstraints[enums.ConstraintChargeFix] = struct{}{}
		strategy.EnabledObjectives[enums.MaxSoc] = struct{}{}
	} else if target == "SWITCH_TARGET" || target == "交换功率目标" || target == "切换目标" {
		strategy.EnabledConstraints[enums.ConstraintLoadDown] = struct{}{}
		if _, hasMinZq := strategy.EnabledObjectives[enums.MinZq]; hasMinZq {
			strategy.EnabledConstraints[enums.ConstraintZqAdjustable] = struct{}{}
		} else if _, hasMaxZq := strategy.EnabledObjectives[enums.MaxZq]; hasMaxZq {
			strategy.EnabledConstraints[enums.ConstraintZqAdjustable] = struct{}{}
		} else {
			strategy.EnabledConstraints[enums.ConstraintDisableZq] = struct{}{}
		}
		if _, hasMaxSoc := strategy.EnabledObjectives[enums.MaxSoc]; !hasMaxSoc {
			if _, hasMinDischarge := strategy.EnabledObjectives[enums.MinDischarge]; !hasMinDischarge {
				strategy.EnabledConstraints[enums.ConstraintDisableDischarge] = struct{}{}
			}
		}
		strategy.EnabledObjectives[enums.MinBuy] = struct{}{}
		strategy.ObjectiveWeights[enums.MinBuy] = 700.0 // 与 MIN_* priority=4 权重一致，避免 fallback 到 1600
		strategy.EnabledObjectives[enums.MinSell] = struct{}{}
		strategy.ObjectiveWeights[enums.MinSell] = 700.0
	}

	return strategy
}

func parseTimeToHour(timeString string) int {
	if timeString == "" {
		return 0
	}
	parts := strings.Split(timeString, ":")
	if len(parts) > 0 {
		hour, _ := strconv.Atoi(parts[0])
		return hour
	}
	return 0
}

func parseTimeToMinute(timeString string) int {
	if timeString == "" {
		return 0
	}
	parts := strings.Split(timeString, ":")
	if len(parts) > 1 {
		minute, _ := strconv.Atoi(parts[1])
		return minute
	}
	return 0
}

// calculateTimeSlot 计算时段
func (uo *UnifiedOptimizer) calculateTimeSlot(strategy *TimePeriodStrategy) *TimeSlot {
	startTotalMinutes := strategy.StartHour*60 + strategy.StartMinute
	endTotalMinutes := strategy.EndHour*60 + strategy.EndMinute
	if endTotalMinutes < startTotalMinutes {
		endTotalMinutes += 24 * 60 // 跨天
	}
	totalMoments := (endTotalMinutes - startTotalMinutes) / 15
	return &TimeSlot{
		StartHour:    strategy.StartHour,
		StartMinute:  strategy.StartMinute,
		EndHour:      strategy.EndHour,
		EndMinute:    strategy.EndMinute,
		TotalMoments: totalMoments,
	}
}

// extractPeriodData 提取时段数据
func (uo *UnifiedOptimizer) extractPeriodData(fullData []float64, timeSlot *TimeSlot) []float64 {
	startIndex := timeSlot.StartHour*4 + timeSlot.StartMinute/15
	length := timeSlot.TotalMoments + 1
	if startIndex+length > len(fullData) {
		length = len(fullData) - startIndex
	}
	result := make([]float64, length)
	copy(result, fullData[startIndex:startIndex+length])
	return result
}

//// extractPeriodData 提取时段数据，数据不足时用最后一个值填充
//func (uo *UnifiedOptimizer) extractPeriodData(fullData []float64, timeSlot *TimeSlot) []float64 {
//	startIndex := timeSlot.StartHour*4 + timeSlot.StartMinute/15
//	length := timeSlot.TotalMoments + 1
//	result := make([]float64, length)
//
//	available := 0
//	if startIndex < len(fullData) {
//		available = len(fullData) - startIndex
//		if available > length {
//			available = length
//		}
//		copy(result, fullData[startIndex:startIndex+available])
//	}
//
//	// 数据不足时，用最后一个已知值（或0）填充剩余部分
//	fillValue := 0.0
//	if available > 0 {
//		fillValue = result[available-1]
//	}
//	for i := available; i < length; i++ {
//		result[i] = fillValue
//	}
//
//	return result
//}

// prepareSystemParameters 准备系统参数
func (uo *UnifiedOptimizer) prepareSystemParameters(systemParams map[string]float64) *SystemParameters {
	params := &SystemParameters{}
	params.SocMax = getFloat64(systemParams, "socMax", 190.0)
	params.SocMin = getFloat64(systemParams, "socMin", 10.0)
	params.PChMax = getFloat64(systemParams, "pChMax", 200.0)
	params.PDisMax = getFloat64(systemParams, "pDisMax", 200.0)
	params.PkkMax = getFloat64(systemParams, "pkkMax", 130.0)
	params.PkkMin = getFloat64(systemParams, "pkkMin", 50.0)
	params.PzqMax = getFloat64(systemParams, "pzqMax", 150.0)
	params.PvMax = getFloat64(systemParams, "pvMax", 200.0)
	params.EtaCh = getFloat64(systemParams, "etaCh", 0.85)
	params.EtaDis = getFloat64(systemParams, "etaDis", 0.85)
	return params
}

// generateSimulationData 生成模拟数据
func (uo *UnifiedOptimizer) generateSimulationData(dto *energyApi.SimulationReqDTO) map[string]interface{} {
	data := make(map[string]interface{})
	data["loadData"] = uo.extractPowerValues(dto.LoadList)
	data["pvData"] = uo.extractPowerValues(dto.PvList)

	systemParams := make(map[string]float64)
	systemParams["socMax"] = dto.StorageRate
	systemParams["socMin"] = dto.StorageRate * 0.1
	systemParams["pChMax"] = dto.StorageRate
	systemParams["pDisMax"] = dto.StorageRate
	systemParams["pkkMax"] = dto.LoadUpLimit
	systemParams["pkkMin"] = dto.LoadDownLimit
	systemParams["pzqMax"] = dto.BiogasRate * 0.8
	if dto.PvRate != nil {
		systemParams["pvMax"] = *dto.PvRate
	} else {
		systemParams["pvMax"] = 200.0
	}
	data["systemParams"] = systemParams

	// 初始SOC固定为20.0，与Java版本对齐
	initialSOC := 20.0
	if initialSOC < systemParams["socMin"]+1.0 {
		initialSOC = systemParams["socMin"] + 1.0
	} else if initialSOC > systemParams["socMax"]-1.0 {
		initialSOC = systemParams["socMax"] - 1.0
	}
	data["initialSOC"] = initialSOC

	return data
}

// extractPowerValues 从 PowerValueDTO 列表提取值
func (uo *UnifiedOptimizer) extractPowerValues(list []*energyApi.PowerValueDTO) []float64 {
	result := make([]float64, len(list))
	for i, item := range list {
		result[i] = item.Value
	}
	return result
}

// getFloat64 安全获取 float64
func getFloat64(m map[string]float64, key string, defaultVal float64) float64 {
	if v, ok := m[key]; ok {
		return v
	}
	return defaultVal
}
