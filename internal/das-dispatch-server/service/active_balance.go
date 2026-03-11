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
			s.currentToPowerBySumI(balanceDto.SumI, balanceDto.ControlEquipments)
		case enums.IdentifyGreenPowerSupply:
			// 绿色供电，暂不处理
		case enums.IdentifyExchangePower:
			s.exchangePower(balanceDto.ControlEquipments)
		}
	}

	return nil
}

// currentToPower 按可调能力分配方式下，线路重过载处理流程
func (s *ActiveBalanceServiceImpl) currentToPower(balanceDto *api.BalanceDto) {
	log.Println("按可调能力分配时，处理线路重过载")
	log.Printf("currentToPower ==================== %+v", balanceDto)

	sumI := float64(0)
	if balanceDto.SumI != nil {
		sumI = *balanceDto.SumI
	}

	for _, dto := range balanceDto.ControlEquipments {
		if dto.CurrentP == nil || dto.CurrentQ == nil || dto.MaxP == nil || dto.CurrentU == nil {
			continue
		}

		flag := *dto.CurrentP > 0

		// 求视在功率S1
		apparent1 := math.Sqrt(*dto.CurrentP**dto.CurrentP + *dto.CurrentQ**dto.CurrentQ)

		// 求功率因数f1
		factor1 := *dto.CurrentP / apparent1

		// 求视在功率S2
		apparent2 := math.Sqrt(*dto.MaxP**dto.MaxP + *dto.CurrentQ**dto.CurrentQ)

		// 计算功率因数f2
		factor2 := *dto.MaxP / apparent2

		// 临时变量
		tempValue := math.Sqrt(1 - math.Pow(factor1, 2))

		// 最大调节的电流
		maxAdjustI := (*dto.CurrentQ / *dto.CurrentU) * ((1 / tempValue) - (1 / math.Sqrt(1-math.Pow(factor2, 2))))

		// 如果当前控制元素可以完全消纳掉需要调节的电流
		if math.Abs(maxAdjustI) >= math.Abs(sumI) {
			// 计算功率因数f3
			factor3 := math.Sqrt(1 - math.Pow((*dto.CurrentQ*tempValue)/(math.Abs(*dto.CurrentQ)+math.Abs(sumI**dto.CurrentU*tempValue)), 2))

			// 根据f2求需要调节的有功功率
			needP := ((factor3 * *dto.CurrentQ) / math.Sqrt(1-math.Pow(factor3, 2))) - math.Abs(*dto.CurrentP)

			if flag {
				if needP > 0 {
					dto.NeedRegulateP = &needP
				} else {
					needP = -needP
					dto.NeedRegulateP = &needP
				}
			} else {
				if needP < 0 {
					dto.NeedRegulateP = &needP
				} else {
					needP = -needP
					dto.NeedRegulateP = &needP
				}
			}
			break
			// 否则尽最大能力消纳，并更新剩余需要消纳电流
		} else {
			sumI -= maxAdjustI
			needP := *dto.MaxP - *dto.CurrentP
			dto.NeedRegulateP = &needP
		}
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

	surplusV := float64(0)
	if balanceDto.SumU != nil {
		surplusV = *balanceDto.SumU
	}

	log.Printf("voltageToPower ==================== %+v", balanceDto)

	// 按照控制元素最大的可调节范围进行调节
	for _, controlEquipment := range balanceDto.ControlEquipments {
		if controlEquipment == nil {
			continue
		}

		log.Printf("controlEquipment ==================== %+v", controlEquipment)

		if controlEquipment.Sensitivity == nil {
			continue
		}

		if controlEquipment.U == nil {
			avgV := surplusV / float64(len(balanceDto.ControlEquipments))
			controlEquipment.U = &avgV
		}

		var maxP float64
		if controlEquipment.MaxP != nil && controlEquipment.CurrentP != nil {
			maxP = math.Min(*controlEquipment.U/ *controlEquipment.Sensitivity, *controlEquipment.MaxP-*controlEquipment.CurrentP)
		}

		maxV := maxP * *controlEquipment.Sensitivity

		// 设置当前控制元素需要调节的功率
		var needRegulateP float64
		if *controlEquipment.U > 0 {
			if maxP > 0 {
				needRegulateP = -maxP
			} else {
				needRegulateP = maxP
			}
		} else {
			if maxP > 0 {
				needRegulateP = maxP
			} else {
				needRegulateP = -maxP
			}
		}
		controlEquipment.NeedRegulateP = &needRegulateP

		// 更新灵敏度系数
		if controlEquipment.NeedRegulateP != nil && *controlEquipment.NeedRegulateP != 0 {
			newSensitivity := 0.4**controlEquipment.Sensitivity + 0.6*(*controlEquipment.U / *controlEquipment.NeedRegulateP)
			controlEquipment.Sensitivity = &newSensitivity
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
		if dto == nil || dto.CurrentP == nil || dto.MaxP == nil || dto.CurrentQ == nil || dto.MaxQ == nil {
			continue
		}

		var needRegulateP float64
		if *dto.CurrentP > *dto.MaxP {
			needRegulateP = *dto.CurrentP - *dto.MaxP
		} else {
			needRegulateP = *dto.MaxP - *dto.CurrentP
		}
		dto.NeedRegulateP = &needRegulateP

		if *dto.CurrentQ > *dto.MaxQ {
			needRegulateQ := *dto.CurrentQ - *dto.MaxQ
			dto.NeedRegulateQ = &needRegulateQ
		}
	}
}

// currentToPowerBySumI 按可调能力均分方式下，线路重过载处理流程
func (s *ActiveBalanceServiceImpl) currentToPowerBySumI(sumI *float64, controlEquipments []*api.ControlEquipment) {
	if sumI == nil {
		panic(errors.New("总电流调节值不能为空"))
	}

	averageValue := *sumI / float64(len(controlEquipments))

	log.Println("按可调能力均分时，处理线路重过载")

	for _, dto := range controlEquipments {
		if dto == nil || dto.CurrentP == nil || dto.CurrentQ == nil || dto.CurrentU == nil {
			continue
		}

		dto.I = &averageValue

		// 求视在功率S1
		apparent := math.Sqrt(*dto.CurrentP**dto.CurrentP + *dto.CurrentQ**dto.CurrentQ)

		// 求功率因数f1
		factor1 := *dto.CurrentP / apparent

		// 临时变量
		tempValue := math.Sqrt(1 - math.Pow(factor1, 2))

		// 计算功率因数f2
		factor2 := math.Sqrt(1 - math.Pow((*dto.CurrentQ*tempValue)/(math.Abs(*dto.CurrentQ)+*dto.I**dto.CurrentU*tempValue), 2))
		if *dto.CurrentP < 0 {
			factor2 = -factor2
		}

		// 根据f2求需要调节的有功功率
		needP := ((factor2 * math.Abs(*dto.CurrentQ)) / math.Sqrt(1-math.Pow(factor2, 2))) - *dto.CurrentP
		dto.NeedRegulateP = &needP
	}
}

// voltageToPowerBySumU 按可调能力均分方式下，电压不合格处理流程
func (s *ActiveBalanceServiceImpl) voltageToPowerBySumU(sumU *float64, controlEquipments []*api.ControlEquipment) {
	if sumU == nil {
		panic(errors.New("总电压调节值不能为空"))
	}

	averageValue := *sumU / float64(len(controlEquipments))

	log.Println("按可调能力均分时，处理电压不合格")

	for _, controlEquipment := range controlEquipments {
		if controlEquipment == nil || controlEquipment.Sensitivity == nil || controlEquipment.MaxP == nil || controlEquipment.CurrentP == nil || controlEquipment.MaxQ == nil || controlEquipment.CurrentQ == nil {
			continue
		}

		controlEquipment.U = &averageValue

		// 计算需要调节的功率
		needRegulateP := math.Min(*controlEquipment.U/ *controlEquipment.Sensitivity, *controlEquipment.MaxP-*controlEquipment.CurrentP)
		controlEquipment.NeedRegulateP = &needRegulateP

		// 如果有功功率调节之后还不能达到正常范围，就调节无功功率
		adjustV := *controlEquipment.Sensitivity * *controlEquipment.NeedRegulateP
		if math.Abs(adjustV) < math.Abs(*controlEquipment.U) {
			needRegulateQ := math.Min((*controlEquipment.U-adjustV)/ *controlEquipment.Sensitivity, *controlEquipment.MaxQ-*controlEquipment.CurrentQ)
			controlEquipment.NeedRegulateQ = &needRegulateQ
		}

		// 更新灵敏度系数
		if *controlEquipment.NeedRegulateP != 0 {
			newSensitivity := 0.4**controlEquipment.Sensitivity + 0.6*(*controlEquipment.U / *controlEquipment.NeedRegulateP)
			controlEquipment.Sensitivity = &newSensitivity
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
