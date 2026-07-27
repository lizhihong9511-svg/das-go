package service

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"time"

	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/enums"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store"
	"git.utapp.cn/das-go/internal/das-dispatch-server/utils"
)

// SimulationLogService 仿真日志服务接口
type SimulationLogService interface {
	// SaveSimulationLog 保存仿真日志
	SaveSimulationLog(ctx context.Context, graphId string, feederId string, mockId string) (bool, error)

	// SaveSimulationLogPlus 保存仿真日志Plus
	SaveSimulationLogPlus(ctx context.Context, mockLineBalanceVO *api.MockPowerVO) (bool, error)

	// GetSimulationLogList 查询仿真日志列表
	GetSimulationLogList(ctx context.Context, feederId string, simulateTime string, mockType enums.MockTypeEnum) ([]*api.SimulationLog, error)

	// QuerySimulationLogPage 分页查询仿真日志
	QuerySimulationLogPage(ctx context.Context, pageIndex int, pageSize int, feederId string, mockId string, simulateTime string, equipmentName string, mockType enums.MockTypeEnum) (*api.SimulationLogPageResult, error)

	// QuerySimulationAssessPage 分页查询仿真评估
	QuerySimulationAssessPage(ctx context.Context, pageIndex int, pageSize int, feederId string, mockId string, simulateTime string, equipmentName string, mockType enums.MockTypeEnum) (*api.SimulationLogPageResult, error)

	// QueryStatisticsLog 查询统计日志
	QueryStatisticsLog(ctx context.Context, feederId string, mockId string, simulateTime string, mockType enums.MockTypeEnum) (*api.StatisticsLogVO, error)
}

// simulationLogService 仿真日志服务实现
type simulationLogService struct {
	repo               store.SimulationLogRepository
	iYfkAdapterService IYfkAdapterService
	calculationService CalculationService
}

// newSimulationLogService 创建仿真日志服务
func newSimulationLogService(repo store.SimulationLogRepository, iYfkAdapterService IYfkAdapterService, calculationService CalculationService) SimulationLogService {
	return &simulationLogService{
		repo:               repo,
		iYfkAdapterService: iYfkAdapterService,
		calculationService: calculationService,
	}
}

// SaveSimulationLog 保存仿真日志
// 方法作用：查询设备实时数据，调用潮流计算，构建并保存仿真日志
func (s *simulationLogService) SaveSimulationLog(ctx context.Context, graphId string, feederId string, mockId string) (bool, error) {
	// 1. 查询基础数据
	types := []string{"10001", "10007"}
	equipmentList, err := s.iYfkAdapterService.GetListByTypes(ctx, "", feederId, "", types)
	if err != nil {
		log.Printf("查询设备列表失败: %v", err)
		return false, err
	}
	if len(equipmentList) == 0 {
		return false, fmt.Errorf("未查询到设备")
	}

	equipmentNameMap := make(map[string]*api.Equipment)
	ycList := make([]string, 0)
	ids := make([]string, 0)
	for _, vo := range equipmentList {
		equipmentNameMap[vo.Mrid] = vo
		ids = append(ids, vo.Mrid)
		if vo.EquipmentType == 10001 {
			ycList = append(ycList, "t_dt_yc:"+vo.Mrid+":TotW")
			ycList = append(ycList, "t_dt_yc:"+vo.Mrid+":TotVar")
			ycList = append(ycList, "t_dt_yc:"+vo.Mrid+":LinV_phsAB")
			ycList = append(ycList, "t_dt_yc:"+vo.Mrid+":A_phsA")
		} else {
			ycList = append(ycList, "t_dt_yc:"+vo.Mrid+":P1")
			ycList = append(ycList, "t_dt_yc:"+vo.Mrid+":Q1")
			ycList = append(ycList, "t_dt_yc:"+vo.Mrid+":Ua/Uab1")
			ycList = append(ycList, "t_dt_yc:"+vo.Mrid+":Ia1")
		}
	}

	// 2. 查询实时数据
	ycMap := s.queryRealTimeData(ctx, ycList)

	// 3. 组装仿真参数
	calcReqDTO := &api.CalcReqDTO{
		GraphId: graphId,
	}
	transformerItemList := make([]*api.TransformerItemDTO, 0)
	for _, vo := range equipmentList {
		if vo.EquipmentType == 10001 {
			transformerItemDTO := &api.TransformerItemDTO{
				ID: vo.Mrid,
			}
			mapTotW := ycMap["t_dt_yc:"+vo.Mrid+":TotW"]
			totW := mapTotW != nil && mapTotW["quality"] == "1" && mapTotW["value"] != "0"
			if totW {
				p, _ := strconv.ParseFloat(mapTotW["value"], 64)
				p = p / mRate
				transformerItemDTO.P = &p
			}
			mapTotVar := ycMap["t_dt_yc:"+vo.Mrid+":TotVar"]
			totVar := mapTotVar != nil && mapTotVar["quality"] == "1" && mapTotVar["value"] != "0"
			if totVar {
				q, _ := strconv.ParseFloat(mapTotVar["value"], 64)
				q = q / mRate
				transformerItemDTO.Q = &q
			}
			if totW || totVar {
				transformerItemList = append(transformerItemList, transformerItemDTO)
			}
		}
	}
	calcReqDTO.TransformerList = transformerItemList
	log.Printf("组装仿真参数: %+v", transformerItemList)

	// 4. 获取仿真结果
	calcItemRespDTO := s.calculationService.CalcPowerFlow(ctx, calcReqDTO)
	if calcItemRespDTO == nil || len(calcItemRespDTO.Data) == 0 {
		return false, fmt.Errorf("潮流计算结果为空")
	}

	// 5. 查询设备额定电压电流
	rateData, err := s.iYfkAdapterService.QueryEquipmentRatedCurrent(ctx, "", ids)
	ratedCurrentMap := make(map[string]*api.EquipmentRatedCurrent)
	if err == nil && len(rateData) > 0 {
		for _, current := range rateData {
			if current.EquipmentMrid != "" {
				ratedCurrentMap[current.EquipmentMrid] = current
			}
		}
	}

	// 6. 保存仿真结果
	now := time.Now()
	logList := make([]*api.SimulationLog, 0)
	for _, itemDTO := range calcItemRespDTO.Data {
		current := ratedCurrentMap[itemDTO.ID]
		simulationLog := s.buildSimulationLog(itemDTO, current, equipmentNameMap, ycMap, mockId, now, feederId)
		if simulationLog != nil {
			logList = append(logList, simulationLog)
		}
	}

	if len(logList) > 0 {
		if err := s.repo.SaveBatch(ctx, logList); err != nil {
			return false, err
		}
	}
	return true, nil
}

// queryRealTimeData 查询实时数据（从Redis批量获取）
func (s *simulationLogService) queryRealTimeData(ctx context.Context, ycList []string) map[string]map[string]string {
	result := make(map[string]map[string]string)
	if globalRedisClient == nil || globalRedisClient.Client == nil {
		log.Println("Redis客户端未初始化，无法查询实时数据")
		return result
	}
	for _, key := range ycList {
		data, err := globalRedisClient.Client.HGetAll(ctx, key).Result()
		if err != nil {
			continue
		}
		if len(data) > 0 {
			result[key] = data
		}
	}
	return result
}

// buildSimulationLog 构建单个仿真日志
func (s *simulationLogService) buildSimulationLog(itemDTO *api.CalcItemDTO, current *api.EquipmentRatedCurrent, equipmentNameMap map[string]*api.Equipment, ycMap map[string]map[string]string, mockId string, now time.Time, feederId string) *api.SimulationLog {
	equipment := equipmentNameMap[itemDTO.ID]
	if equipment == nil {
		return nil
	}

	simulationLog := &api.SimulationLog{
		ID:            utils.GenerateUUID(),
		EquipmentId:   itemDTO.ID,
		EquipmentProp: itemDTO.Name,
		MockId:        mockId,
		Type:          enums.MockTypeStage,
		EquipmentName: equipment.Name,
		RadioArea:     equipment.RadioAreaMrid,
		Feeder:        feederId,
		SimulateTime:  now,
	}

	if itemDTO.Type == enums.BREAKER.Label {
		s.buildBreakerSimulationLog(simulationLog, itemDTO, current, ycMap)
	} else if itemDTO.Type == enums.TRANSFORMER.Label {
		s.buildTransformerSimulationLog(simulationLog, itemDTO, current, ycMap)
	} else {
		simulationLog.SimulateValue = strconv.FormatFloat(itemDTO.Value, 'f', -1, 64)
	}

	return simulationLog
}

// buildBreakerSimulationLog 构建开关仿真日志
func (s *simulationLogService) buildBreakerSimulationLog(log *api.SimulationLog, itemDTO *api.CalcItemDTO, current *api.EquipmentRatedCurrent, ycMap map[string]map[string]string) {
	ratedVol := ratedVolB
	if current != nil && current.RatedVoltage != nil {
		ratedVol, _ = strconv.ParseFloat(*current.RatedVoltage, 64)
	}
	ratedCur := ratedCurB
	if current != nil && current.RatedCurrent != nil {
		ratedCur, _ = strconv.ParseFloat(*current.RatedCurrent, 64)
	}

	log.EquipmentType = enums.BREAKER.Name

	switch itemDTO.Name {
	case "vm_from_pu", "vm_to_pu":
		log.SimulateValue = strconv.FormatFloat(itemDTO.Value*hvRate, 'f', -1, 64)
		log.EquipmentProp = "Ua/Uab1"
		log.SimulateStatus = getBreakerVol(itemDTO.Value*hvRate, ratedVol*(1+limitVol), ratedVol*(1-limitVol))
		log.Target = enums.IdentifyVoltageQualified.Key
		m := ycMap["t_dt_yc:"+itemDTO.ID+":Ua/Uab1"]
		if m != nil && m["quality"] == "1" {
			log.RealValue = m["value"]
			val, _ := strconv.ParseFloat(m["value"], 64)
			log.RealStatus = getBreakerVol(val, ratedVol*(1+limitVol), ratedVol*(1-limitVol))
		}
	case "i_ka":
		log.SimulateValue = strconv.FormatFloat(itemDTO.Value*mRate, 'f', -1, 64)
		log.EquipmentProp = "Ia1"
		log.SimulateStatus = getBreakerCurrent(itemDTO.Value*mRate, ratedCur, limitCur)
		log.Target = enums.IdentifyLineNotOverload.Key
		m := ycMap["t_dt_yc:"+itemDTO.ID+":Ia1"]
		if m != nil && m["quality"] == "1" {
			log.RealValue = m["value"]
			val, _ := strconv.ParseFloat(m["value"], 64)
			log.RealStatus = getBreakerCurrent(val, ratedCur, limitCur)
		}
	case "p_from_mw", "p_to_mw":
		log.SimulateValue = strconv.FormatFloat(itemDTO.Value*mRate, 'f', -1, 64)
		log.EquipmentProp = "P1"
	case "q_from_mvar", "q_to_mvar":
		log.SimulateValue = strconv.FormatFloat(itemDTO.Value*mRate, 'f', -1, 64)
		log.EquipmentProp = "Q1"
	default:
		log.SimulateValue = strconv.FormatFloat(itemDTO.Value, 'f', -1, 64)
		log.EquipmentProp = itemDTO.Name
	}
}

// buildTransformerSimulationLog 构建变压器仿真日志
func (s *simulationLogService) buildTransformerSimulationLog(log *api.SimulationLog, itemDTO *api.CalcItemDTO, current *api.EquipmentRatedCurrent, ycMap map[string]map[string]string) {
	ratedVol := ratedVolT
	if current != nil && current.RatedVoltage != nil {
		ratedVol, _ = strconv.ParseFloat(*current.RatedVoltage, 64)
	}
	ratedCur := ratedCurT
	if current != nil && current.RatedCurrent != nil {
		ratedCur, _ = strconv.ParseFloat(*current.RatedCurrent, 64)
	}

	log.EquipmentType = enums.TRANSFORMER.Name

	switch itemDTO.Name {
	case "vm_lv_pu":
		log.SimulateValue = strconv.FormatFloat(itemDTO.Value*lvRate*mRate, 'f', -1, 64)
		log.EquipmentProp = "LinV_phsAB"
		log.SimulateStatus = getBreakerVol(itemDTO.Value*lvRate*mRate, ratedVol*(1+limitVol), ratedVol*(1-limitVol))
		log.Target = enums.IdentifyVoltageQualified.Key
		m := ycMap["t_dt_yc:"+itemDTO.ID+":LinV_phsAB"]
		if m != nil && m["quality"] == "1" {
			log.RealValue = m["value"]
			val, _ := strconv.ParseFloat(m["value"], 64)
			log.RealStatus = getBreakerVol(val, ratedVol*(1+limitVol), ratedVol*(1-limitVol))
		}
	case "i_lv_ka":
		log.SimulateValue = strconv.FormatFloat(itemDTO.Value*mRate, 'f', -1, 64)
		log.EquipmentProp = "A_phsA"
		log.SimulateStatus = getBreakerCurrent(itemDTO.Value*mRate, ratedCur, limitCur)
		log.Target = enums.IdentifyLineNotOverload.Key
		m := ycMap["t_dt_yc:"+itemDTO.ID+":A_phsA"]
		if m != nil && m["quality"] == "1" {
			log.RealValue = m["value"]
			val, _ := strconv.ParseFloat(m["value"], 64)
			log.RealStatus = getBreakerCurrent(val, ratedCur, limitCur)
		}
	case "p_lv_mw", "p_hv_mw":
		log.EquipmentProp = "TotW"
		log.SimulateValue = strconv.FormatFloat(itemDTO.Value*mRate, 'f', -1, 64)
	case "q_lv_mvar", "q_hv_mvar":
		log.EquipmentProp = "TotVar"
		log.SimulateValue = strconv.FormatFloat(itemDTO.Value*mRate, 'f', -1, 64)
	default:
		log.SimulateValue = strconv.FormatFloat(itemDTO.Value, 'f', -1, 64)
		log.EquipmentProp = itemDTO.Name
	}
}

// SaveSimulationLogPlus 保存仿真日志Plus
// 方法作用：基于已有STAGE记录和MockPowerVO，生成RESULT类型仿真日志
func (s *simulationLogService) SaveSimulationLogPlus(ctx context.Context, mockLineBalanceVO *api.MockPowerVO) (bool, error) {
	if mockLineBalanceVO == nil {
		return false, fmt.Errorf("mockLineBalanceVO为空")
	}

	// 1. 查询已有STAGE类型的仿真日志
	logs, err := s.repo.GetByFeederIdAndMockId(ctx, "", mockLineBalanceVO.MockId)
	if err != nil {
		log.Printf("查询仿真日志失败: %v", err)
		return false, err
	}
	var stageLogs []*api.SimulationLog
	for _, logItem := range logs {
		if logItem.Type == enums.MockTypeStage {
			stageLogs = append(stageLogs, logItem)
		}
	}
	if len(stageLogs) == 0 {
		return false, fmt.Errorf("未找到mockId=%s的STAGE类型仿真日志", mockLineBalanceVO.MockId)
	}

	// 2. 构建simulationLogMap
	simulationLogMap := make(map[string]*api.SimulationLog)
	for _, logItem := range stageLogs {
		key := logItem.EquipmentId + ":" + logItem.EquipmentProp
		simulationLogMap[key] = logItem
	}

	// 3. 查询设备列表
	types := []string{"10001", "10007"}
	equipmentList, err := s.iYfkAdapterService.GetListByTypes(ctx, "", mockLineBalanceVO.LineId, "", types)
	if err != nil {
		log.Printf("查询设备列表失败: %v", err)
		return false, err
	}
	if len(equipmentList) == 0 {
		return false, fmt.Errorf("未查询到设备")
	}

	// 4. 组装仿真参数
	calcReqDTO := &api.CalcReqDTO{
		GraphId: mockLineBalanceVO.GraphId,
	}
	transformerItemList := make([]*api.TransformerItemDTO, 0)
	ids := make([]string, 0)
	equipmentNameMap := make(map[string]*api.Equipment)

	for _, vo := range equipmentList {
		ids = append(ids, vo.Mrid)
		equipmentNameMap[vo.Mrid] = vo
		if vo.EquipmentType == 10001 {
			transformerItemDTO := &api.TransformerItemDTO{
				ID: vo.Mrid,
			}
			// 从STAGE记录获取TotW
			mapTotW := simulationLogMap[vo.Mrid+":TotW"]
			totW := 0.0
			if mapTotW != nil && mapTotW.SimulateValue != "" {
				totW, _ = strconv.ParseFloat(mapTotW.SimulateValue, 64)
			}
			if totW != 0 {
				p := totW / mRate
				transformerItemDTO.P = &p
			}
			// 从STAGE记录获取TotVar
			mapTotVar := simulationLogMap[vo.Mrid+":TotVar"]
			totVar := 0.0
			if mapTotVar != nil && mapTotVar.SimulateValue != "" {
				totVar, _ = strconv.ParseFloat(mapTotVar.SimulateValue, 64)
			}
			if totVar != 0 {
				q := totVar / mRate
				transformerItemDTO.Q = &q
			}
			// 查找匹配的MockLinePowerVO
			var powerVO *api.MockLinePowerVO
			for _, pvo := range mockLineBalanceVO.MockLinePowerList {
				if pvo != nil && pvo.RadioAreaMrid == vo.RadioAreaMrid {
					powerVO = pvo
					break
				}
			}
			if powerVO != nil {
				// 应用模拟功率
				newP := (totW - float64(powerVO.MockPower)) / mRate
				transformerItemDTO.P = &newP
				if transformerItemDTO.Q == nil {
					q := 0.1 * newP
					transformerItemDTO.Q = &q
				}
				transformerItemList = append(transformerItemList, transformerItemDTO)
			} else {
				if transformerItemDTO.P != nil && transformerItemDTO.Q != nil {
					transformerItemList = append(transformerItemList, transformerItemDTO)
				}
			}
		}
	}
	calcReqDTO.TransformerList = transformerItemList
	log.Printf("组装仿真参数-结果: %+v", transformerItemList)

	// 5. 查询设备额定电压电流
	rateData, err := s.iYfkAdapterService.QueryEquipmentRatedCurrent(ctx, "", ids)
	ratedCurrentMap := make(map[string]*api.EquipmentRatedCurrent)
	if err == nil && len(rateData) > 0 {
		for _, current := range rateData {
			if current.EquipmentMrid != "" {
				ratedCurrentMap[current.EquipmentMrid] = current
			}
		}
	}

	// 6. 获取仿真结果
	calcItemRespDTO := s.calculationService.CalcPowerFlow(ctx, calcReqDTO)
	if calcItemRespDTO == nil || len(calcItemRespDTO.Data) == 0 {
		return false, fmt.Errorf("潮流计算结果为空")
	}
	log.Printf("仿真结果-结果: %+v", calcItemRespDTO)

	// 7. 保存仿真结果
	now := time.Now()
	logList := make([]*api.SimulationLog, 0)
	for _, itemDTO := range calcItemRespDTO.Data {
		current := ratedCurrentMap[itemDTO.ID]
		simulationLog := s.buildSimulationLogPlus(itemDTO, current, equipmentNameMap, simulationLogMap, mockLineBalanceVO.MockId, now, mockLineBalanceVO.LineId)
		if simulationLog != nil {
			logList = append(logList, simulationLog)
		}
	}

	if len(logList) > 0 {
		if err := s.repo.SaveBatch(ctx, logList); err != nil {
			return false, err
		}
	}
	return true, nil
}

// buildSimulationLogPlus 构建RESULT类型仿真日志
func (s *simulationLogService) buildSimulationLogPlus(itemDTO *api.CalcItemDTO, current *api.EquipmentRatedCurrent, equipmentNameMap map[string]*api.Equipment, simulationLogMap map[string]*api.SimulationLog, mockId string, now time.Time, lineId string) *api.SimulationLog {
	equipment := equipmentNameMap[itemDTO.ID]
	if equipment == nil {
		return nil
	}

	simulationLog := &api.SimulationLog{
		ID:            utils.GenerateUUID(),
		EquipmentId:   itemDTO.ID,
		EquipmentProp: itemDTO.Name,
		MockId:        mockId,
		Type:          enums.MockTypeResult,
		EquipmentName: equipment.Name,
		RadioArea:     equipment.RadioAreaMrid,
		Feeder:        lineId,
		SimulateTime:  now,
	}

	if itemDTO.Type == enums.BREAKER.Label {
		s.buildBreakerSimulationLogPlus(simulationLog, itemDTO, current, simulationLogMap)
	} else if itemDTO.Type == enums.TRANSFORMER.Label {
		s.buildTransformerSimulationLogPlus(simulationLog, itemDTO, current, simulationLogMap)
	} else {
		simulationLog.SimulateValue = strconv.FormatFloat(itemDTO.Value, 'f', -1, 64)
	}

	return simulationLog
}

// buildBreakerSimulationLogPlus 构建开关RESULT仿真日志
func (s *simulationLogService) buildBreakerSimulationLogPlus(log *api.SimulationLog, itemDTO *api.CalcItemDTO, current *api.EquipmentRatedCurrent, simulationLogMap map[string]*api.SimulationLog) {
	ratedVol := ratedVolB
	if current != nil && current.RatedVoltage != nil {
		ratedVol, _ = strconv.ParseFloat(*current.RatedVoltage, 64)
	}
	ratedCur := ratedCurB
	if current != nil && current.RatedCurrent != nil {
		ratedCur, _ = strconv.ParseFloat(*current.RatedCurrent, 64)
	}

	log.EquipmentType = enums.BREAKER.Name

	switch itemDTO.Name {
	case "vm_to_pu":
		log.SimulateValue = strconv.FormatFloat(itemDTO.Value*hvRate, 'f', -1, 64)
		log.EquipmentProp = "LinV_phsAB"
		log.SimulateStatus = getBreakerVol(itemDTO.Value*hvRate, ratedVol*(1+limitVol), ratedVol*(1-limitVol))
		log.Target = enums.IdentifyVoltageQualified.Key
		var deductionData *api.SimulationLog
		if GetSimulationIsDB() {
			deductionData = simulationLogMap[itemDTO.ID+":LinV_phsAB"]
		} else {
			deductionData = simulationLogMap[itemDTO.ID+":Ua/Uab1"]
		}
		if deductionData != nil && deductionData.SimulateValue != "" {
			log.RealValue = deductionData.SimulateValue
			val, _ := strconv.ParseFloat(deductionData.SimulateValue, 64)
			log.RealStatus = getBreakerVol(val, ratedVol*(1+limitVol), ratedVol*(1-limitVol))
		}
	case "i_ka":
		log.SimulateValue = strconv.FormatFloat(itemDTO.Value*mRate, 'f', -1, 64)
		log.EquipmentProp = "A_phsA"
		log.SimulateStatus = getBreakerCurrent(itemDTO.Value*mRate, ratedCur, limitCur)
		log.Target = enums.IdentifyLineNotOverload.Key
		var deductionData *api.SimulationLog
		if GetSimulationIsDB() {
			deductionData = simulationLogMap[itemDTO.ID+":A_phsA"]
		} else {
			deductionData = simulationLogMap[itemDTO.ID+":Ia1"]
		}
		if deductionData != nil && deductionData.SimulateValue != "" {
			log.RealValue = deductionData.SimulateValue
			val, _ := strconv.ParseFloat(deductionData.SimulateValue, 64)
			log.RealStatus = getBreakerCurrent(val, ratedCur, limitCur)
		}
	case "p_to_mw":
		log.SimulateValue = strconv.FormatFloat(itemDTO.Value*mRate, 'f', -1, 64)
		log.EquipmentProp = "TotW"
	case "q_to_mvar":
		log.SimulateValue = strconv.FormatFloat(itemDTO.Value*mRate, 'f', -1, 64)
		log.EquipmentProp = "TotVar"
	default:
		log.SimulateValue = strconv.FormatFloat(itemDTO.Value, 'f', -1, 64)
		log.EquipmentProp = itemDTO.Name
	}
}

// buildTransformerSimulationLogPlus 构建变压器RESULT仿真日志
func (s *simulationLogService) buildTransformerSimulationLogPlus(log *api.SimulationLog, itemDTO *api.CalcItemDTO, current *api.EquipmentRatedCurrent, simulationLogMap map[string]*api.SimulationLog) {
	ratedVol := ratedVolT
	if current != nil && current.RatedVoltage != nil {
		ratedVol, _ = strconv.ParseFloat(*current.RatedVoltage, 64)
	}
	ratedCur := ratedCurT
	if current != nil && current.RatedCurrent != nil {
		ratedCur, _ = strconv.ParseFloat(*current.RatedCurrent, 64)
	}

	log.EquipmentType = enums.TRANSFORMER.Name

	switch itemDTO.Name {
	case "vm_lv_pu":
		log.SimulateValue = strconv.FormatFloat(itemDTO.Value*lvRate*mRate, 'f', -1, 64)
		log.EquipmentProp = "LinV_phsAB"
		log.SimulateStatus = getBreakerVol(itemDTO.Value*lvRate*mRate, ratedVol*(1+limitVol), ratedVol*(1-limitVol))
		log.Target = enums.IdentifyVoltageQualified.Key
		deductionData := simulationLogMap[itemDTO.ID+":LinV_phsAB"]
		if deductionData != nil && deductionData.SimulateValue != "" {
			log.RealValue = deductionData.SimulateValue
			val, _ := strconv.ParseFloat(deductionData.SimulateValue, 64)
			log.RealStatus = getBreakerVol(val, ratedVol*(1+limitVol), ratedVol*(1-limitVol))
		}
	case "i_lv_ka":
		log.SimulateValue = strconv.FormatFloat(itemDTO.Value*mRate, 'f', -1, 64)
		log.EquipmentProp = "A_phsA"
		log.SimulateStatus = getBreakerCurrent(itemDTO.Value*mRate, ratedCur, limitCur)
		log.Target = enums.IdentifyLineNotOverload.Key
		deductionData := simulationLogMap[itemDTO.ID+":A_phsA"]
		if deductionData != nil && deductionData.SimulateValue != "" {
			log.RealValue = deductionData.SimulateValue
			val, _ := strconv.ParseFloat(deductionData.SimulateValue, 64)
			log.RealStatus = getBreakerCurrent(val, ratedCur, limitCur)
		}
	case "p_hv_mw":
		log.EquipmentProp = "TotW"
		log.SimulateValue = strconv.FormatFloat(itemDTO.Value*mRate, 'f', -1, 64)
	case "q_hv_mvar":
		log.EquipmentProp = "TotVar"
		log.SimulateValue = strconv.FormatFloat(itemDTO.Value*mRate, 'f', -1, 64)
	default:
		log.SimulateValue = strconv.FormatFloat(itemDTO.Value, 'f', -1, 64)
		log.EquipmentProp = itemDTO.Name
	}
}

// GetSimulationLogList 查询仿真日志列表
func (s *simulationLogService) GetSimulationLogList(ctx context.Context, feederId string, simulateTime string, mockType enums.MockTypeEnum) ([]*api.SimulationLog, error) {
	if feederId == "" {
		return nil, fmt.Errorf("馈线id不能为空")
	}
	if simulateTime == "" {
		lastLog, err := s.repo.GetLastLog(ctx, feederId)
		if err != nil {
			return nil, err
		}
		if lastLog == nil {
			return make([]*api.SimulationLog, 0), nil
		}
		simulateTime = lastLog.SimulateTime.Format("2006-01-02 15:04:05")
	}
	return s.repo.GetSimulationLogList(ctx, feederId, simulateTime, mockType)
}

// QuerySimulationLogPage 分页查询仿真日志
func (s *simulationLogService) QuerySimulationLogPage(ctx context.Context, pageIndex int, pageSize int, feederId string, mockId string, simulateTime string, equipmentName string, mockType enums.MockTypeEnum) (*api.SimulationLogPageResult, error) {
	if feederId == "" {
		return nil, fmt.Errorf("馈线id不能为空")
	}
	if mockId == "" {
		if simulateTime == "" {
			lastLog, err := s.repo.GetLastLog(ctx, feederId)
			if err != nil {
				return nil, err
			}
			if lastLog == nil {
				return &api.SimulationLogPageResult{
					Records: make([]*api.SimulationLog, 0),
					Page:    pageIndex,
					Size:    pageSize,
					Total:   0,
				}, nil
			}
			simulateTime = lastLog.SimulateTime.Format("2006-01-02 15:04:05")
		}
	}
	logs, total, err := s.repo.QuerySimulationLogPage(ctx, pageIndex, pageSize, feederId, mockId, simulateTime, equipmentName, mockType)
	if err != nil {
		return nil, err
	}
	return &api.SimulationLogPageResult{
		Records: logs,
		Page:    pageIndex,
		Size:    pageSize,
		Total:   total,
	}, nil
}

// QuerySimulationAssessPage 分页查询仿真评估
func (s *simulationLogService) QuerySimulationAssessPage(ctx context.Context, pageIndex int, pageSize int, feederId string, mockId string, simulateTime string, equipmentName string, mockType enums.MockTypeEnum) (*api.SimulationLogPageResult, error) {
	if feederId == "" {
		return nil, fmt.Errorf("馈线id不能为空")
	}
	if mockId == "" {
		if simulateTime == "" {
			lastLog, err := s.repo.GetLastLog(ctx, feederId)
			if err != nil {
				return nil, err
			}
			if lastLog == nil {
				return &api.SimulationLogPageResult{
					Records: make([]*api.SimulationLog, 0),
					Page:    pageIndex,
					Size:    pageSize,
					Total:   0,
				}, nil
			}
			simulateTime = lastLog.SimulateTime.Format("2006-01-02 15:04:05")
		}
	}
	logs, total, err := s.repo.QuerySimulationAssessPage(ctx, pageIndex, pageSize, feederId, mockId, simulateTime, equipmentName, mockType)
	if err != nil {
		return nil, err
	}
	return &api.SimulationLogPageResult{
		Records: logs,
		Page:    pageIndex,
		Size:    pageSize,
		Total:   total,
	}, nil
}

// QueryStatisticsLog 查询统计日志
func (s *simulationLogService) QueryStatisticsLog(ctx context.Context, feederId string, mockId string, simulateTime string, mockType enums.MockTypeEnum) (*api.StatisticsLogVO, error) {
	if feederId == "" {
		return nil, fmt.Errorf("馈线id不能为空")
	}
	if mockId == "" {
		if simulateTime == "" {
			lastLog, err := s.repo.GetLastLog(ctx, feederId)
			if err != nil {
				return nil, err
			}
			if lastLog == nil {
				return &api.StatisticsLogVO{}, nil
			}
			simulateTime = lastLog.SimulateTime.Format("2006-01-02 15:04:05")
		}
	}

	logList, err := s.repo.QueryStatisticsLog(ctx, feederId, mockId, simulateTime, mockType)
	if err != nil {
		return nil, err
	}
	if len(logList) == 0 {
		return &api.StatisticsLogVO{}, nil
	}

	// 按 equipmentId 分组
	listMap := make(map[string][]*api.SimulationLog)
	for _, log := range logList {
		listMap[log.EquipmentId] = append(listMap[log.EquipmentId], log)
	}

	normalRadioArea := 0
	radioArea := 0
	normalBreaker := 0
	breaker := 0
	for _, logs := range listMap {
		if len(logs) == 0 {
			continue
		}
		temp := logs[0]
		flag := true
		for _, log := range logs {
			if log.SimulateStatus != string(enums.StatusNormal) {
				flag = false
				break
			}
		}
		if temp.EquipmentType == enums.TRANSFORMER.Name {
			if flag {
				normalRadioArea++
			}
			radioArea++
		} else {
			if flag {
				normalBreaker++
			}
			breaker++
		}
	}

	vo := &api.StatisticsLogVO{
		NormalRadioArea:   normalRadioArea,
		AbnormalRadioArea: radioArea - normalRadioArea,
		NormalBreaker:     normalBreaker,
		AbnormalBreaker:   breaker - normalBreaker,
	}
	return vo, nil
}
