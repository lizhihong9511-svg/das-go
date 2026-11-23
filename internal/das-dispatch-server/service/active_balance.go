package service

import (
	"context"
	"errors"
	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/enums"
	"log"
	"math"
)

// ActiveBalanceServiceImpl 主动平衡服务实现
type ActiveBalanceServiceImpl struct {
	// 可以注入其他依赖
}

// ActiveBalanceService 主动平衡服务接口
type ActiveBalanceService interface {
	// AdjustPower 智能调度算法调节功率
	AdjustPower(ctx context.Context, balanceDto *api.BalanceDto) error
}

// NewActiveBalanceService 创建主动平衡服务实例
func NewActiveBalanceService() ActiveBalanceService {
	return &ActiveBalanceServiceImpl{}
}

// AdjustPower 智能调度算法调节功率
// 方法作用：根据平衡计算结果，智能分配各设备的调节功率
// 必要性：实现多设备间的功率协调控制
func (s *ActiveBalanceServiceImpl) AdjustPower(ctx context.Context, balanceDto *api.BalanceDto) error {
	if balanceDto == nil || len(balanceDto.ControlEquipments) == 0 {
		return nil
	}

	// 分配方式为按可调能力轮控 (ADJUST_MEAN)
	if balanceDto.AllotType == enums.AllotAdjustMean {
		switch balanceDto.IdentifyType {
		case enums.IdentifyVoltageQualified:
			s.voltageToPower(balanceDto)
		case enums.IdentifyTransformerNotOver, enums.IdentifyLineNotOverload:
			s.currentToPower(balanceDto)
		case enums.IdentifyGreenPowerSupply:
			// 绿色供电，暂不处理
		case enums.IdentifyExchangePower:
			s.exchangePower(balanceDto.ControlEquipments)
		case enums.IdentifyEnergyConsumption:
			// 能耗，暂不处理
		}
		// 分配方式为按可调能力均分 (ADJUST_ALLOT)
	} else if balanceDto.AllotType == enums.AllotAdjustAllot {
		switch balanceDto.IdentifyType {
		case enums.IdentifyVoltageQualified:
			s.voltageToPowerBySumU(balanceDto.SumU, balanceDto.ControlEquipments)
		case enums.IdentifyTransformerNotOver, enums.IdentifyLineNotOverload:
			s.currentToPowerBySumI(&balanceDto.SumI, balanceDto.ControlEquipments)
		case enums.IdentifyGreenPowerSupply:
			// 绿色供电，暂不处理
		case enums.IdentifyExchangePower:
			s.exchangePower(balanceDto.ControlEquipments)
		}
	}

	// 兜底：折算过程若产生非法数值（NaN/Inf），置 0，避免污染后续分配与下发
	sanitizeRegulateValues(balanceDto.ControlEquipments)

	return nil
}

// 主动平衡折算的数值保护阈值
const (
	// balanceMinVoltage 折算用电压下限(V)：低于该值视为量测无效，避免除零
	balanceMinVoltage = 1e-3
	// balanceMinSensitivity 灵敏度下限：避免除零
	balanceMinSensitivity = 1e-6
	// balanceMinPower 参与折算的最小功率：避免极小分母放大误差
	balanceMinPower = 1e-6
)

// isFiniteNumber 判断是否为有限数值（非 NaN、非 Inf）
func isFiniteNumber(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

// clampRatio 将比值限制在 [-1,1]：用于功率因数，避免开方入参为负导致 NaN
func clampRatio(v float64) float64 {
	if !isFiniteNumber(v) {
		return 0
	}
	if v > 1 {
		return 1
	}
	if v < -1 {
		return -1
	}
	return v
}

// regulateDeltaByLimit 按 ΔP = 目标有功 - 当前有功 计算配变需要调节的有功(kW)，带符号。
// 目标有功取"当前有功方向上的允许限值"：正向过载为 +|MaxP|，反向倒送为 -|MaxP|。
// 返回值即 NeedRegulateP 口径（ΔP_配变）：正=配变有功需增大（少倒送/多取电），
// 负=需减小（少取电/多倒送）。
func regulateDeltaByLimit(currentP, maxP float64) float64 {
	if !isFiniteNumber(currentP) || !isFiniteNumber(maxP) {
		return 0
	}
	limit := math.Abs(maxP)
	if currentP < 0 {
		limit = -limit
	}
	v := limit - currentP
	if !isFiniteNumber(v) {
		return 0
	}
	return v
}

// regulatePowerByMaxP 折算无法完成时的退化策略：按"允许限值与当前有功之差"给出需要调节的配变有功。
// 方向由当前有功符号决定，反向倒送时取负限值，保证 ΔP 与倒送方向一致。
func regulatePowerByMaxP(dto *api.ControlEquipment) float64 {
	if dto == nil {
		return 0
	}
	return regulateDeltaByLimit(dto.CurrentP, dto.MaxP)
}

// applyFallbackRegulateP 折算无法完成时回退到"允许最大有功 - 当前有功"。
// MaxP 缺失（台账无额定容量）时保留已有初值，避免把调用方给出的线性估算值覆盖成 0。
func applyFallbackRegulateP(dto *api.ControlEquipment) {
	if dto == nil {
		return
	}
	v := regulatePowerByMaxP(dto)
	// v 在反向倒送/电压偏低时可能为负，用非零判断保持"MaxP 缺失且无调节量时不覆盖"的原语义
	if dto.MaxP > 0 || v != 0 {
		dto.NeedRegulateP = v
	}
}

// sanitizeRegulateValues 清理折算结果中的非法数值
func sanitizeRegulateValues(controlEquipments []*api.ControlEquipment) {
	for _, dto := range controlEquipments {
		if dto == nil {
			continue
		}
		if !isFiniteNumber(dto.NeedRegulateP) {
			dto.NeedRegulateP = 0
		}
		if !isFiniteNumber(dto.NeedRegulateQ) {
			dto.NeedRegulateQ = 0
		}
	}
}

// currentToPower 按可调能力分配方式下，线路重过载处理流程
func (s *ActiveBalanceServiceImpl) currentToPower(balanceDto *api.BalanceDto) {
	log.Println("按可调能力分配时，处理线路重过载")
	log.Printf("currentToPower ==================== %+v", balanceDto)

	sumI := balanceDto.SumI

	// 限值电流仍有裕度（sumI>0，即未越限）时不做有功调节。
	// 定时任务由上游越限判定拦截，但模拟试算传入的 testCurrent 可能低于限值电流，
	// 此时按比例折算会得出"需增大有功"的假调节，必须直接归零。
	if isFiniteNumber(sumI) && sumI >= 0 {
		for _, dto := range balanceDto.ControlEquipments {
			if dto != nil {
				dto.NeedRegulateP = 0
			}
		}
		log.Printf("电流未越限(sumI=%.2fA≥0)，不做有功调节: %+v", sumI, balanceDto)
		return
	}

	for _, dto := range balanceDto.ControlEquipments {
		if dto == nil {
			continue
		}

		// 电压量测缺失时无法反解电流-功率关系，退化为按允许最大有功削减
		if !isFiniteNumber(sumI) || dto.CurrentU <= balanceMinVoltage {
			applyFallbackRegulateP(dto)
			continue
		}

		// 求视在功率S1
		apparent1 := math.Sqrt(dto.CurrentP*dto.CurrentP + dto.CurrentQ*dto.CurrentQ)
		if apparent1 <= balanceMinPower {
			// 有功无功全为0，功率因数无定义
			applyFallbackRegulateP(dto)
			continue
		}

		// 求功率因数f1
		factor1 := clampRatio(dto.CurrentP / apparent1)

		// 求视在功率S2
		apparent2 := math.Sqrt(dto.MaxP*dto.MaxP + dto.CurrentQ*dto.CurrentQ)

		// 计算功率因数f2（S2为0时f2无定义，置0并由下方分母保护拦截）
		var factor2 float64
		if apparent2 > balanceMinPower {
			factor2 = clampRatio(dto.MaxP / apparent2)
		}

		// 临时变量
		tempValue := math.Sqrt(1 - factor1*factor1)
		sinFactor2 := math.Sqrt(1 - factor2*factor2)
		if tempValue <= balanceMinPower || sinFactor2 <= balanceMinPower {
			// 无功为0或功率因数已达1，公式退化
			applyFallbackRegulateP(dto)
			continue
		}

		// 最大调节的电流
		maxAdjustI := (dto.CurrentQ / dto.CurrentU) * ((1 / tempValue) - (1 / sinFactor2))
		if !isFiniteNumber(maxAdjustI) {
			applyFallbackRegulateP(dto)
			continue
		}

		// 该控制元素无法完全消纳，尽最大能力消纳，并更新剩余需要消纳电流
		if math.Abs(maxAdjustI) < math.Abs(sumI) {
			sumI -= maxAdjustI
			applyFallbackRegulateP(dto)
			continue
		}

		// 可以完全消纳：按实测电流同比例反解目标有功。
		// 目标电流 iLimit = 当前电流 + sumI（sumI 为"限值-实际"，过载时为负），
		// 视在功率与电流成正比：S2 = S1 × iLimit / I；无功不变，再由 S2 反解目标有功幅值。
		// 必须保留 sumI 的符号，否则"需削减"会被算成"需增大"。
		if dto.CurrentI <= balanceMinPower {
			applyFallbackRegulateP(dto)
			continue
		}
		iLimit := dto.CurrentI + sumI
		if !isFiniteNumber(iLimit) || iLimit <= 0 {
			applyFallbackRegulateP(dto)
			continue
		}
		targetS := apparent1 * iLimit / dto.CurrentI
		// 目标视在功率不超过无功幅值：仅靠调有功降不到目标，退化为按允许限值削减
		if targetS <= math.Abs(dto.CurrentQ) {
			applyFallbackRegulateP(dto)
			continue
		}

		// 方向由配变有功符号决定（与模拟调控一致）：
		// 正向过载(P>0)需削减有功，ΔP<0；反向倒送(P<0)需增大有功（少倒送），ΔP>0
		needP := math.Sqrt(targetS*targetS-dto.CurrentQ*dto.CurrentQ) - math.Abs(dto.CurrentP)
		if dto.CurrentP < 0 {
			needP = -needP
		}
		dto.NeedRegulateP = needP
		break
	}

	log.Printf("currentToPower ==================== %+v", balanceDto)

	// 调节无功功率
	if sumI > 0 {
		// TODO: 无功功率调节逻辑
	}
}

// voltageToPower 按可调能力分配方式下，电压不合格的处理流程
func (s *ActiveBalanceServiceImpl) voltageToPower(balanceDto *api.BalanceDto) {
	log.Println("按可调能力分配时，处理电压不平衡")

	surplusV := balanceDto.SumU

	log.Printf("voltageToPower ==================== %+v", balanceDto)

	// 按照控制元素最大的可调节范围进行调节
	for _, controlEquipment := range balanceDto.ControlEquipments {
		if controlEquipment == nil {
			continue
		}

		log.Printf("controlEquipment ==================== %+v", controlEquipment)

		// 缺少灵敏度或量测非法时无法把电压偏差折算成功率，退化为按允许最大有功削减
		if controlEquipment.Sensitivity <= balanceMinSensitivity ||
			!isFiniteNumber(controlEquipment.U) ||
			!isFiniteNumber(controlEquipment.MaxP) ||
			!isFiniteNumber(controlEquipment.CurrentP) {
			applyFallbackRegulateP(controlEquipment)
			continue
		}

		maxP := math.Min(controlEquipment.U/controlEquipment.Sensitivity, controlEquipment.MaxP-controlEquipment.CurrentP)
		if !isFiniteNumber(maxP) {
			applyFallbackRegulateP(controlEquipment)
			continue
		}

		maxV := maxP * controlEquipment.Sensitivity

		// 设置当前控制元素需要调节的功率（ΔP_配变 口径）：
		// 电压偏高(U>0)需降低台区注入，配变有功相应增大，取正；电压偏低则相反
		var needRegulateP float64
		if controlEquipment.U > 0 {
			if maxP > 0 {
				needRegulateP = maxP
			} else {
				needRegulateP = -maxP
			}
		} else {
			if maxP > 0 {
				needRegulateP = -maxP
			} else {
				needRegulateP = maxP
			}
		}
		controlEquipment.NeedRegulateP = needRegulateP

		// 更新灵敏度系数：分母过小或更新后非正都会破坏后续折算，此时保留原灵敏度
		if math.Abs(controlEquipment.NeedRegulateP) > balanceMinPower {
			updated := 0.4*controlEquipment.Sensitivity + 0.6*(controlEquipment.U/controlEquipment.NeedRegulateP)
			if isFiniteNumber(updated) && updated > balanceMinSensitivity {
				controlEquipment.Sensitivity = updated
			}
		}

		if math.Abs(surplusV) > math.Abs(maxV) {
			surplusV = surplusV - maxV
		} else {
			surplusV = 0
		}

		if surplusV == 0 {
			break
		}
	}

	log.Printf("voltageToPower ==================== %+v", balanceDto)
}

// exchangePower 按可调能力均分方式下，功率交换调整处理流程
func (s *ActiveBalanceServiceImpl) exchangePower(controlEquipments []*api.ControlEquipment) {
	log.Println("按可调能力均分时，处理功率不平衡")
	log.Printf("exchangePower ==================== %+v", controlEquipments)

	for _, dto := range controlEquipments {
		if dto == nil {
			continue
		}

		// 与电流类口径统一：ΔP = 目标有功 - 当前有功，方向由当前有功符号决定
		dto.NeedRegulateP = regulateDeltaByLimit(dto.CurrentP, dto.MaxP)

		if dto.CurrentQ > dto.MaxQ {
			dto.NeedRegulateQ = dto.CurrentQ - dto.MaxQ
		}
	}
}

// currentToPowerBySumI 按可调能力均分方式下，线路重过载处理流程
func (s *ActiveBalanceServiceImpl) currentToPowerBySumI(sumI *float64, controlEquipments []*api.ControlEquipment) {
	if sumI == nil {
		panic(errors.New("总电流调节值不能为空"))
	}
	if len(controlEquipments) == 0 {
		return
	}

	averageValue := *sumI / float64(len(controlEquipments))

	log.Println("按可调能力均分时，处理线路重过载")

	for _, dto := range controlEquipments {
		if dto == nil {
			continue
		}

		dto.I = averageValue

		// 电压量测缺失时无法反解，退化为按允许最大有功削减
		if !isFiniteNumber(averageValue) || dto.CurrentU <= balanceMinVoltage {
			applyFallbackRegulateP(dto)
			continue
		}

		// 求视在功率S1
		apparent := math.Sqrt(dto.CurrentP*dto.CurrentP + dto.CurrentQ*dto.CurrentQ)
		if apparent <= balanceMinPower {
			applyFallbackRegulateP(dto)
			continue
		}

		// 求功率因数f1
		factor1 := clampRatio(dto.CurrentP / apparent)

		// 临时变量
		tempValue := math.Sqrt(1 - factor1*factor1)
		if tempValue <= balanceMinPower {
			applyFallbackRegulateP(dto)
			continue
		}

		// 计算功率因数f2：分母可能为0（无功为0或电流调节量为0），需保护
		innerDenom := math.Abs(dto.CurrentQ) + dto.I*dto.CurrentU*tempValue
		if math.Abs(innerDenom) <= balanceMinPower {
			applyFallbackRegulateP(dto)
			continue
		}

		inner := (dto.CurrentQ * tempValue) / innerDenom
		if math.Abs(inner) >= 1 {
			applyFallbackRegulateP(dto)
			continue
		}

		factor2 := math.Sqrt(1 - inner*inner)
		if dto.CurrentP < 0 {
			factor2 = -factor2
		}

		sinFactor2 := math.Sqrt(1 - factor2*factor2)
		if sinFactor2 <= balanceMinPower {
			applyFallbackRegulateP(dto)
			continue
		}

		// 根据f2求需要调节的有功功率
		needP := ((factor2 * math.Abs(dto.CurrentQ)) / sinFactor2) - dto.CurrentP
		dto.NeedRegulateP = needP
	}
}

// voltageToPowerBySumU 按可调能力均分方式下，电压不合格处理流程
func (s *ActiveBalanceServiceImpl) voltageToPowerBySumU(sumU float64, controlEquipments []*api.ControlEquipment) {
	if len(controlEquipments) == 0 {
		panic(errors.New("控制设备列表不能为空"))
	}

	averageValue := sumU / float64(len(controlEquipments))

	log.Println("按可调能力均分时，处理电压不合格")

	for _, controlEquipment := range controlEquipments {
		if controlEquipment == nil {
			continue
		}

		controlEquipment.U = averageValue

		// 缺少灵敏度或量测非法时无法折算，退化为按允许最大有功削减
		if controlEquipment.Sensitivity <= balanceMinSensitivity ||
			!isFiniteNumber(controlEquipment.MaxP) ||
			!isFiniteNumber(controlEquipment.CurrentP) {
			applyFallbackRegulateP(controlEquipment)
			continue
		}

		// 计算需要调节的功率
		needRegulateP := math.Min(controlEquipment.U/controlEquipment.Sensitivity, controlEquipment.MaxP-controlEquipment.CurrentP)
		if !isFiniteNumber(needRegulateP) {
			applyFallbackRegulateP(controlEquipment)
			continue
		}
		controlEquipment.NeedRegulateP = needRegulateP

		// 如果有功功率调节之后还不能达到正常范围，就调节无功功率
		adjustV := controlEquipment.Sensitivity * controlEquipment.NeedRegulateP
		if math.Abs(adjustV) < math.Abs(controlEquipment.U) {
			controlEquipment.NeedRegulateQ = math.Min((controlEquipment.U-adjustV)/controlEquipment.Sensitivity, controlEquipment.MaxQ-controlEquipment.CurrentQ)
		}

		// 更新灵敏度系数：分母过小或更新后非正都会破坏后续折算，此时保留原灵敏度
		if math.Abs(controlEquipment.NeedRegulateP) > balanceMinPower {
			updated := 0.4*controlEquipment.Sensitivity + 0.6*(controlEquipment.U/controlEquipment.NeedRegulateP)
			if isFiniteNumber(updated) && updated > balanceMinSensitivity {
				controlEquipment.Sensitivity = updated
			}
		}
	}
}

// CalculateRegulateValue 计算调节值
// 根据实际值和目标值的偏差计算需要的调节量
func (s *ActiveBalanceServiceImpl) CalculateRegulateValue(realValue, limitValue float32, condition string) float32 {
	var needRegulate float32 = 0

	switch condition {
	case ">":
		if realValue > limitValue {
			needRegulate = limitValue - realValue
		}
	case ">=":
		if realValue >= limitValue {
			needRegulate = limitValue - realValue
		}
	case "<":
		if realValue < limitValue {
			needRegulate = limitValue - realValue
		}
	case "<=":
		if realValue <= limitValue {
			needRegulate = limitValue - realValue
		}
	}

	return needRegulate
}

// CheckBalanceStatus 检查平衡状态
// 判断当前系统是否处于平衡状态
func (s *ActiveBalanceServiceImpl) CheckBalanceStatus(inputs []api.BalanceInputVo) bool {
	for _, input := range inputs {
		if input.ControlValue != 0 {
			return false // 存在非零调节值，说明不平衡
		}
	}
	return true
}
