package optimizer

import (
	"fmt"

	energyApi "git.utapp.cn/das-go/internal/das-dispatch-server/energy/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/energy/enums"
)

// UnifiedOptimizer 统一能源优化器
type UnifiedOptimizer struct{}

// NewUnifiedOptimizer 创建优化器
func NewUnifiedOptimizer() *UnifiedOptimizer {
	return &UnifiedOptimizer{}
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
		fmt.Println("LP 求解失败")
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

// loadStrategies 加载策略配置（简化实现）
func (uo *UnifiedOptimizer) loadStrategies(areaId string) []*TimePeriodStrategy {
	// TODO: 实际应从 yfkAdapter.GetEconomicStrategies 获取
	// 临时返回默认策略用于测试
	return []*TimePeriodStrategy{
		{
			Name:              "默认策略",
			StartHour:         0,
			StartMinute:       0,
			EndHour:           23,
			EndMinute:         45,
			EnabledObjectives: map[enums.ObjectiveItem]struct{}{enums.MinBuy: {}},
			EnabledConstraints: map[enums.ConstraintItem]struct{}{
				enums.ConstraintPowerBalance:       {},
				enums.ConstraintChargeDischargeMutex: {},
				enums.ConstraintSocLimit:           {},
				enums.ConstraintSocSmooth:          {},
			},
			ObjectiveWeights: map[enums.ObjectiveItem]float64{enums.MinBuy: 1600.0},
			Price:            0.32,
		},
	}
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
	params.EtaCh = getFloat64(systemParams, "etaCh", 0.95)
	params.EtaDis = getFloat64(systemParams, "etaDis", 0.95)
	return params
}

// generateSimulationData 生成模拟数据
func (uo *UnifiedOptimizer) generateSimulationData(dto *energyApi.SimulationReqDTO) map[string]interface{} {
	data := make(map[string]interface{})
	data["loadData"] = uo.extractPowerValues(dto.LoadList)
	data["pvData"] = uo.extractPowerValues(dto.PvList)
	data["initialSOC"] = 20.0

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
