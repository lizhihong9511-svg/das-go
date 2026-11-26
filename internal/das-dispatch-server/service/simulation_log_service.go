package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"git.utapp.cn/das-go/internal/pkg/httpclient/dasclient"
	"github.com/spf13/viper"
	"io"
	"log"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/enums"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store"
	"git.utapp.cn/das-go/internal/das-dispatch-server/utils"
	graphapi "git.utapp.cn/das-go/internal/das-graph-server/api"
)

const (
	// transformerCIMType 变压器 CIM 类型
	transformerCIMType = "PowerTransformer"

	// lineCIMType 线路 CIM 类型
	lineCIMType = "ACLineSegment"

	// breakerCIMType 开关 CIM 类型
	breakerCIMType = "Breaker"

	// powerFlowResTypeBreaker 潮流结果中的开关类型
	powerFlowResTypeBreaker = "Breaker"

	// powerFlowResTypeTransformer 潮流结果中的变压器类型
	powerFlowResTypeTransformer = "Transformer"

	// busVnKvHV 高压母线额定电压(kV)
	busVnKvHV = 10.2

	// busVnKvLV 低压母线额定电压(kV)
	busVnKvLV = 0.38

	// lvBusSuffix 配变虚拟低压母线后缀
	lvBusSuffix = "_LV"

	// attrRatedMVA 变压器额定容量属性名
	attrRatedMVA = "ratedMVA"

	// attrVShortCircuit 变压器短路电压百分比属性名
	attrVShortCircuit = "vShortCircuit"

	// attrRShortCircuit 变压器短路电阻百分比属性名
	attrRShortCircuit = "rShortCircuit"

	// attrCoreLoss 变压器铁耗属性名
	attrCoreLoss = "coreLoss"

	// attrNoLoadCurrent 变压器空载电流百分比属性名
	attrNoLoadCurrent = "noLoadCurrent"

	// trafoSnMvaDefault 变压器额定容量默认值(MVA)
	trafoSnMvaDefault = 0.5

	// trafoVnHvKv 变压器高压侧额定电压(kV)
	trafoVnHvKv = 10.0

	// trafoVnLvKv 变压器低压侧额定电压(kV)
	trafoVnLvKv = 0.38

	// trafoVkPercentDefault 变压器短路电压百分比默认值
	trafoVkPercentDefault = 4.5

	// trafoVkrPercentDefault 变压器短路电阻百分比默认值
	trafoVkrPercentDefault = 1.0

	// trafoPfeKwDefault 变压器铁耗默认值(kW)
	trafoPfeKwDefault = 1.2

	// trafoI0PercentDefault 变压器空载电流百分比默认值
	trafoI0PercentDefault = 0.2

	// attrKind 线路型号（馈线型号）属性名
	attrKind = "kind"

	// attrLength 线路长度属性名（小写）
	attrLength = "length"

	// attrLengthUpper 线路长度属性名（大写）
	attrLengthUpper = "Length"

	// attrCNfPerKm 线路单位长度对地电容属性名
	attrCNfPerKm = "C_nf_per_km"

	// attrCNfPerKmLower 线路单位长度对地电容属性名（小写）
	attrCNfPerKmLower = "c_nf_per_km"

	// attrRatedCurrent 线路额定电流属性名
	attrRatedCurrent = "ratedCurrent"

	// attrRatedCurrentUpper 线路额定电流属性名（大写）
	attrRatedCurrentUpper = "RatedCurrent"

	// lineLengthDefaultKm 线路长度默认值(km)
	lineLengthDefaultKm = 0.001

	// lineROhmPerKmDefault 线路单位长度电阻默认值(Ω/km)
	lineROhmPerKmDefault = 0.154

	// lineXOhmPerKmDefault 线路单位长度电抗默认值(Ω/km)
	lineXOhmPerKmDefault = 0.33

	// lineCNfPerKmDefault 线路单位长度对地电容默认值(nF/km)
	lineCNfPerKmDefault = 272.0

	// lineMaxIKaDefault 线路允许最大载流量默认值(kA)
	lineMaxIKaDefault = 0.362

	// virtualLineLengthKm 虚拟线路长度(km)
	virtualLineLengthKm = 0.001

	// virtualLineROhmPerKm 虚拟线路单位长度电阻(Ω/km)
	virtualLineROhmPerKm = 0.0001

	// virtualLineXOhmPerKm 虚拟线路单位长度电抗(Ω/km)
	virtualLineXOhmPerKm = 0.0001

	// virtualLineCNfPerKm 虚拟线路单位长度对地电容(nF/km)
	virtualLineCNfPerKm = 0.0001

	// virtualLineMaxIKa 虚拟线路允许最大载流量(kA)
	virtualLineMaxIKa = 9999.0

	// calcTimeout 潮流计算服务调用超时时间
	calcTimeout = 60 * time.Second

	defaultCalcUrlNew = "http://loacalhost:5000/api/v1/feeder/calcNew"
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
	CalcPowerFlow(ctx context.Context, a *api.CalcReqDTO) ([]*api.PowerFlowRes, error)
	CalcHostCapacity(ctx context.Context, a *api.CalcReqHostDTO) (*api.CalcReqHostVO, error)
}

// simulationLogService 仿真日志服务实现
type simulationLogService struct {
	repo                store.SimulationLogRepository
	iYfkAdapterService  IYfkAdapterService
	calculationService  CalculationService
	feederImpedanceRepo store.FeederImpedanceRepository
	calcUrlNew          string
}

// newSimulationLogService 创建仿真日志服务
func newSimulationLogService(repo store.SimulationLogRepository, iYfkAdapterService IYfkAdapterService,
	calculationService CalculationService, feederImpedanceRepo store.FeederImpedanceRepository) SimulationLogService {
	calcUrlNew := getConfigString("calc-url-new", defaultCalcUrlNew)
	return &simulationLogService{
		repo:                repo,
		iYfkAdapterService:  iYfkAdapterService,
		calculationService:  calculationService,
		feederImpedanceRepo: feederImpedanceRepo,
		calcUrlNew:          calcUrlNew,
	}
}

func getConfigString(key string, defaultValue string) string {
	value := viper.GetString(key)
	if value == "" {
		log.Printf("黑启动配置项 %s 未配置或配置值无效(%s), 使用默认值 %s", key, value, defaultValue)
		return defaultValue
	}
	return value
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
func (s *simulationLogService) CalcPowerFlow(ctx context.Context, calcReqDTO *api.CalcReqDTO) ([]*api.PowerFlowRes, error) {
	log.Printf("CalcPowerFlow dto: %v", calcReqDTO)
	if calcReqDTO == nil {
		return nil, fmt.Errorf("dto不能为空")
	}
	if calcReqDTO.GraphId == "" {
		return nil, fmt.Errorf("graphId不能为空")
	}
	topoTreeResponseDTO, err := dasclient.NewDasGraphHttpClient().TopoAnalysisService().QueryOutputSwitchTopoTree(ctx, calcReqDTO.GraphId)
	if err != nil {
		log.Printf("QueryOutputSwitchTopoTree err: %v", err)
		return nil, err
	}
	if topoTreeResponseDTO == nil {
		log.Printf("QueryOutputSwitchTopoTree topoTreeResponseDTO is nil")
		return nil, fmt.Errorf("topoTreeResponseDTO is nil")
	}
	switchMap := make(map[string]string)
	transformerMap := make(map[string]string)
	powerNetworkDTO := s.convertTopoTreeToPowerFlowParams(ctx, topoTreeResponseDTO, calcReqDTO, switchMap, transformerMap)
	powerFlowResultVO, err := calc(ctx, powerNetworkDTO, s.calcUrlNew)
	if err != nil {
		log.Printf("calc err: %v", err)
		return nil, err
	}
	if powerFlowResultVO == nil {
		log.Printf("powerFlowResultVO is nil")
		return nil, fmt.Errorf("powerFlowResultVO is nil")
	}
	return buildPowerFlowResList(powerFlowResultVO, switchMap, transformerMap), nil
}

// buildPowerFlowResList 将潮流计算结果按设备聚合为潮流结果列表
// switchMap：开关ID -> 开关名称；transformerMap：变压器ID -> 变压器名称
func buildPowerFlowResList(powerFlowResultVO *api.PowerFlowResultVO, switchMap map[string]string,
	transformerMap map[string]string) []*api.PowerFlowRes {
	powerFlowResList := make([]*api.PowerFlowRes, 0)
	if powerFlowResultVO == nil {
		return powerFlowResList
	}
	bus := powerFlowResultVO.Bus
	if bus != nil && len(bus) > 0 {
		for _, b := range bus {
			if b == nil || switchMap[b.Name] == "" {
				continue
			}
			var powerFlowRes api.PowerFlowRes
			powerFlowRes.Mrid = b.Name
			powerFlowRes.Type = "Breaker"
			powerFlowRes.Name = switchMap[b.Name]
			if b.PMw != nil {
				pmw := *b.PMw * 1000 * -1
				powerFlowRes.Power = &pmw
			}
			if b.QMvar != nil {
				qmvar := *b.QMvar * 1000 * -1
				powerFlowRes.ReactivePower = &qmvar
			}
			if b.VmPu != nil {
				vmpu := *b.VmPu * 10.2
				powerFlowRes.Voltage = &vmpu
			}
			if b.ITotalKa != nil {
				itotalka := *b.ITotalKa * 1000
				powerFlowRes.Current = &itotalka
			}
			powerFlowResList = append(powerFlowResList, &powerFlowRes)
		}
	}
	trafo := powerFlowResultVO.Trafo
	if trafo != nil && len(trafo) > 0 {
		for _, t := range trafo {
			if t == nil || transformerMap[t.Name] == "" {
				continue
			}
			var powerFlowRes api.PowerFlowRes
			powerFlowRes.Mrid = t.Name
			powerFlowRes.Type = "Transformer"
			powerFlowRes.Name = transformerMap[t.Name]
			if t.PLvMw != nil {
				plvmw := *t.PLvMw * 1000 * -1
				powerFlowRes.Power = &plvmw
			}
			if t.QLvMvar != nil {
				qlvmvar := *t.QLvMvar * 1000 * -1
				powerFlowRes.ReactivePower = &qlvmvar
			}
			if t.VmLvPu != nil {
				vmlvpu := *t.VmLvPu * 0.38 * 1000
				powerFlowRes.Voltage = &vmlvpu
			}
			if t.ILvKa != nil {
				ilvka := *t.ILvKa * 1000
				powerFlowRes.Current = &ilvka
			}
			powerFlowResList = append(powerFlowResList, &powerFlowRes)
		}
	}
	return powerFlowResList
}

// convertTopoTreeToPowerFlowParams 将拓扑树转换为潮流计算网络参数
// Go 的切片传值不会回传 append 结果，故收集函数统一返回新的切片
func (s *simulationLogService) convertTopoTreeToPowerFlowParams(ctx context.Context, topoTreeResponseDTO *graphapi.TopoTreeResponseDTO,
	calcReqDTO *api.CalcReqDTO, switchMap map[string]string, transformerMap map[string]string) *api.PowerNetworkDTO {
	busInputDTOList := make([]*api.BusInputDTO, 0)
	lineInputDTOList := make([]*api.LineInputDTO, 0)
	loadInputDTOList := make([]*api.LoadInputDTO, 0)
	extGridInputDTOList := make([]*api.ExtGridInputDTO, 0)
	sgenInputDTOList := make([]*api.SgenInputDTO, 0)
	trafoInputDTOList := make([]*api.TrafoInputDTO, 0)
	if topoTreeResponseDTO != nil {
		trees := topoTreeResponseDTO.Trees
		// 添加第一个节点作为extGrid节点
		if len(trees) > 0 {
			extGridInputDTOList = addExtGridNode(trees[0], extGridInputDTOList)
		}
		for _, tree := range trees {
			// 将所有非ACLineSegment和PowerTransformer的节点添加到bus列表
			busInputDTOList = collectBusNodes(tree, busInputDTOList, switchMap)
			// 添加变压器节点到trafo列表
			trafoInputDTOList = collectTransformerNodes(tree, trafoInputDTOList, transformerMap)
			// 为没有ACLineSegment连接的节点添加虚拟0阻抗线路
			//            addVirtualZeroImpedanceLines(tree, lineInputDTOList, busInputDTOList);
			// 处理所有ACLineSegment类型的节点
			lineInputDTOList = s.collectLineNodes(ctx, tree, lineInputDTOList, calcReqDTO)
			// 补充缺失的节点间虚拟线路
			lineInputDTOList = addMissingNodeToNodeConnections(tree, lineInputDTOList, busInputDTOList)
		}
		if calcReqDTO.TransformerList != nil && len(calcReqDTO.TransformerList) > 0 {
			//添加负荷节点
			loadInputDTOList = addLoadNodes(calcReqDTO.TransformerList, loadInputDTOList)
		}
		// 合并线连线路的情况
		lineInputDTOList = mergeLineToLineConnections(lineInputDTOList)
	}
	return &api.PowerNetworkDTO{
		BusList:     busInputDTOList,
		LineList:    lineInputDTOList,
		LoadList:    loadInputDTOList,
		ExtGridList: extGridInputDTOList,
		TrafoList:   trafoInputDTOList,
		SgenList:    sgenInputDTOList,
	}
}

// mergeLineToLineConnections 合并线连线路的情况
// 线路名称等于下一条线路的首端母线名（或反向）时，两条线路合并为一条
func mergeLineToLineConnections(lineInputDTOList []*api.LineInputDTO) []*api.LineInputDTO {
	if len(lineInputDTOList) <= 1 {
		return lineInputDTOList
	}
	mergedLines := make([]*api.LineInputDTO, 0, len(lineInputDTOList))
	remainingLines := make([]*api.LineInputDTO, len(lineInputDTOList))
	copy(remainingLines, lineInputDTOList)

	for i := 0; i < len(remainingLines); i++ {
		currentLine := remainingLines[i]
		if currentLine == nil {
			continue
		}
		// 寻找可以合并的线路
		merged := false
		for j := i + 1; j < len(remainingLines); j++ {
			nextLine := remainingLines[j]
			if nextLine == nil {
				continue
			}
			var mergedLine *api.LineInputDTO
			switch {
			// 当前线路的name等于下一线路的fromBusName
			case currentLine.Name != "" && nextLine.FromBusName != "" && currentLine.Name == nextLine.FromBusName:
				mergedLine = buildMergedLine(currentLine.Name+"_merged_with_"+nextLine.Name,
					currentLine.FromBusName, nextLine.ToBusName, currentLine, nextLine)
			// 反向情况：下一线路的name等于当前线路的fromBusName
			case nextLine.Name != "" && currentLine.FromBusName != "" && nextLine.Name == currentLine.FromBusName:
				mergedLine = buildMergedLine(nextLine.Name+"_merged_with_"+currentLine.Name,
					nextLine.FromBusName, currentLine.ToBusName, nextLine, currentLine)
			default:
				continue
			}
			mergedLines = append(mergedLines, mergedLine)
			merged = true
			// 移除已合并的线路
			remainingLines = append(remainingLines[:j], remainingLines[j+1:]...)
			break
		}
		if !merged {
			mergedLines = append(mergedLines, currentLine)
		}
	}
	return mergedLines
}

// buildMergedLine 构建合并后的线路参数
// 长度与阻抗累加，对地电容取较小值，最大载流量取较小值
func buildMergedLine(name, fromBusName, toBusName string, first, second *api.LineInputDTO) *api.LineInputDTO {
	lengthKm := float64OrZero(first.LengthKm) + float64OrZero(second.LengthKm)
	rOhmPerKm := float64OrZero(first.ROhmPerKm) + float64OrZero(second.ROhmPerKm)
	xOhmPerKm := float64OrZero(first.XOhmPerKm) + float64OrZero(second.XOhmPerKm)
	cNfPerKm := math.Min(float64OrZero(first.CNfPerKm), float64OrZero(second.CNfPerKm))
	maxIKa := math.Min(maxIKaOrMax(first.MaxIKa), maxIKaOrMax(second.MaxIKa))
	return &api.LineInputDTO{
		Name:        name,
		FromBusName: fromBusName,
		ToBusName:   toBusName,
		LengthKm:    &lengthKm,
		ROhmPerKm:   &rOhmPerKm,
		XOhmPerKm:   &xOhmPerKm,
		CNfPerKm:    &cNfPerKm,
		MaxIKa:      &maxIKa,
	}
}

// float64OrZero 取指针值，nil 视为 0
func float64OrZero(v *float64) float64 {
	if v == nil {
		return 0
	}
	return *v
}

// maxIKaOrMax 取最大载流量，nil 视为极大值
func maxIKaOrMax(v *float64) float64 {
	if v == nil {
		return math.MaxFloat64
	}
	return *v
}

// addLoadNodes 根据配变清单添加负荷节点，负荷挂在配变的低压侧虚拟母线上
func addLoadNodes(transformerList []*api.TransformerItemDTO, loadInputDTOList []*api.LoadInputDTO) []*api.LoadInputDTO {
	for _, transformerItemDTO := range transformerList {
		if transformerItemDTO == nil {
			continue
		}
		loadInputDTOList = append(loadInputDTOList, &api.LoadInputDTO{
			Name:    transformerItemDTO.ID,
			BusName: transformerItemDTO.ID + lvBusSuffix,
			PMw:     transformerItemDTO.P,
			QMvar:   transformerItemDTO.Q,
		})
	}
	return loadInputDTOList
}

// addMissingNodeToNodeConnections 为相邻节点之间添加缺失的虚拟线路
func addMissingNodeToNodeConnections(node *graphapi.TreeNodeDTO, lineInputDTOList []*api.LineInputDTO,
	busInputDTOList []*api.BusInputDTO) []*api.LineInputDTO {
	if node == nil {
		return lineInputDTOList
	}
	attrs := node.Attributes
	nodeType := attrs["type"]
	nodeBusName := node.ID
	// 检查当前节点是否在bus列表中
	currentNodeInBus := isBusInList(nodeBusName, busInputDTOList)

	for _, child := range node.Children {
		if child == nil {
			continue
		}
		childType := child.Attributes["type"]
		childBusName := child.ID
		// 检查子节点是否在bus列表中
		childNodeInBus := isBusInList(childBusName, busInputDTOList)

		// 如果当前节点和子节点都不是线路类型，并且都在母线列表中
		if nodeType != lineCIMType && childType != lineCIMType && currentNodeInBus && childNodeInBus {
			// 检查是否已经存在连接这两个节点的线路
			if !lineConnectionExists(lineInputDTOList, nodeBusName, childBusName) {
				// 添加虚拟线路连接当前节点和子节点，设置近似0阻抗参数
				lengthKm := virtualLineLengthKm
				rOhmPerKm := virtualLineROhmPerKm
				xOhmPerKm := virtualLineXOhmPerKm
				cNfPerKm := virtualLineCNfPerKm
				maxIKa := virtualLineMaxIKa
				lineInputDTOList = append(lineInputDTOList, &api.LineInputDTO{
					Name:        "Virtual_Node_to_Node_Connection_" + node.ID + "_to_" + child.ID,
					FromBusName: nodeBusName,
					ToBusName:   childBusName,
					LengthKm:    &lengthKm,
					ROhmPerKm:   &rOhmPerKm,
					XOhmPerKm:   &xOhmPerKm,
					CNfPerKm:    &cNfPerKm,
					MaxIKa:      &maxIKa,
				})
			}
		}

		// 递归处理子节点
		lineInputDTOList = addMissingNodeToNodeConnections(child, lineInputDTOList, busInputDTOList)
	}
	return lineInputDTOList
}

// isBusInList 检查母线是否在列表中
func isBusInList(busName string, busInputDTOList []*api.BusInputDTO) bool {
	if busName == "" {
		return false
	}
	for _, bus := range busInputDTOList {
		if bus != nil && bus.Name == busName {
			return true
		}
	}
	return false
}

// lineConnectionExists 判断线路列表中是否已存在连接两个母线的线路（不区分方向）
func lineConnectionExists(lineInputDTOList []*api.LineInputDTO, fromBusName, toBusName string) bool {
	for _, line := range lineInputDTOList {
		if line == nil || line.FromBusName == "" || line.ToBusName == "" {
			continue
		}
		if (line.FromBusName == fromBusName && line.ToBusName == toBusName) ||
			(line.FromBusName == toBusName && line.ToBusName == fromBusName) {
			return true
		}
	}
	return false
}

// collectLineNodes 收集所有线路（ACLineSegment）类型的节点
func (s *simulationLogService) collectLineNodes(ctx context.Context, node *graphapi.TreeNodeDTO,
	list []*api.LineInputDTO, dto *api.CalcReqDTO) []*api.LineInputDTO {
	if node == nil {
		return list
	}
	attrs := node.Attributes
	if attrs["type"] == lineCIMType {
		// 线路首端母线为父节点
		fromBusName := node.ParentID
		// 线路末端母线为第一个子节点，无子节点则跳过该线路
		if len(node.Children) == 0 {
			return list
		}
		toBusName := node.Children[0].ID

		// 线路长度：原始单位为米，换算成公里
		lengthKm := lineLengthDefaultKm
		if v, ok := parseAttrFloatByKeys(attrs, attrLength, attrLengthUpper); ok {
			lengthKm = v / 1000.0
		}

		// 根据线路型号（kind）获取阻抗参数
		rOhmPerKm := lineROhmPerKmDefault
		xOhmPerKm := lineXOhmPerKmDefault
		kind := attrs[attrKind]
		if feederImpedance := s.getFeederImpedance(ctx, kind); feederImpedance != nil {
			rOhmPerKm = feederImpedance.Resistance
			xOhmPerKm = feederImpedance.Reactance
		}

		// 对地电容
		cNfPerKm := lineCNfPerKmDefault
		if v, ok := parseAttrFloatByKeys(attrs, attrCNfPerKm, attrCNfPerKmLower); ok {
			cNfPerKm = v
		}

		// 允许最大载流量：优先取线路额定电流（原始单位安培，换算成千安），
		// 否则取请求参数中的馈线额定电流，都没有则取默认值
		maxIKa := lineMaxIKaDefault
		if v, ok := parseAttrFloatByKeys(attrs, attrRatedCurrent, attrRatedCurrentUpper); ok {
			maxIKa = v / 1000.0
		} else if dto != nil && dto.FeederMaxRatedCurrent != nil {
			maxIKa = *dto.FeederMaxRatedCurrent
		}

		list = append(list, &api.LineInputDTO{
			Name:        node.ID,
			FromBusName: fromBusName,
			ToBusName:   toBusName,
			LengthKm:    &lengthKm,
			ROhmPerKm:   &rOhmPerKm,
			XOhmPerKm:   &xOhmPerKm,
			CNfPerKm:    &cNfPerKm,
			MaxIKa:      &maxIKa,
		})
	}
	for _, child := range node.Children {
		list = s.collectLineNodes(ctx, child, list, dto)
	}
	return list
}

// getFeederImpedance 按馈线型号查询线路阻抗参数，查不到时返回 nil
func (s *simulationLogService) getFeederImpedance(ctx context.Context, feederType string) *api.FeederImpedance {
	if feederType == "" || feederType == "null" {
		return nil
	}
	if s.feederImpedanceRepo == nil {
		return nil
	}
	// 取型号中空格分隔的第一个元素
	parts := strings.Fields(feederType)
	if len(parts) == 0 {
		return nil
	}
	// 将 * 替换为 ×
	feederType = strings.ReplaceAll(parts[0], "*", "×")
	impedance, err := s.feederImpedanceRepo.FindByFeederType(ctx, feederType)
	if err != nil {
		log.Printf("查询馈线型号%s的阻抗信息失败: %v", feederType, err)
		return nil
	}
	if impedance == nil {
		log.Printf("未找到馈线型号%s的阻抗信息", feederType)
	}
	return impedance
}

// collectTransformerNodes 收集所有 PowerTransformer 类型的节点
func collectTransformerNodes(node *graphapi.TreeNodeDTO, list []*api.TrafoInputDTO, transformerMap map[string]string) []*api.TrafoInputDTO {
	if node == nil {
		return list
	}
	attrs := node.Attributes
	if attrs["type"] == transformerCIMType {
		name, ok := attrs["name"]
		if !ok {
			name = node.ID
		}
		transformerMap[node.ID] = name

		// 额定容量：假设原单位是kVA，转换为MVA；缺失或非正数取默认值
		snMva := trafoSnMvaDefault
		if v, ok := parseAttrFloat(attrs, attrRatedMVA); ok && v > 0 {
			snMva = v / 1000.0
		}
		// 高压侧额定电压
		vnHvKv := trafoVnHvKv
		// 低压侧额定电压
		vnLvKv := trafoVnLvKv
		// 短路电压百分比
		vkPercent := trafoVkPercentDefault
		if v, ok := parseAttrFloat(attrs, attrVShortCircuit); ok {
			vkPercent = v
		}
		// 短路电阻百分比
		vkrPercent := trafoVkrPercentDefault
		if v, ok := parseAttrFloat(attrs, attrRShortCircuit); ok {
			vkrPercent = v
		}
		// 铁耗
		pfeKw := trafoPfeKwDefault
		if v, ok := parseAttrFloat(attrs, attrCoreLoss); ok {
			pfeKw = v
		}
		// 空载电流百分比
		i0Percent := trafoI0PercentDefault
		if v, ok := parseAttrFloat(attrs, attrNoLoadCurrent); ok {
			i0Percent = v
		}

		list = append(list, &api.TrafoInputDTO{
			Name:       node.ID,
			HvBusName:  node.ParentID,
			LvBusName:  node.ID + lvBusSuffix,
			SnMva:      &snMva,
			VnHvKv:     &vnHvKv,
			VnLvKv:     &vnLvKv,
			VkPercent:  &vkPercent,
			VkrPercent: &vkrPercent,
			PfeKw:      &pfeKw,
			I0Percent:  &i0Percent,
		})
	}
	for _, child := range node.Children {
		list = collectTransformerNodes(child, list, transformerMap)
	}
	return list
}

// parseAttrFloat 解析拓扑树属性中的浮点数，属性缺失或格式非法时返回 false
func parseAttrFloat(attrs map[string]string, key string) (float64, bool) {
	raw, ok := attrs[key]
	if !ok {
		return 0, false
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil {
		return 0, false
	}
	return v, true
}

// parseAttrFloatByKeys 依次尝试多个属性名，解析第一个存在且合法的浮点数值
func parseAttrFloatByKeys(attrs map[string]string, keys ...string) (float64, bool) {
	for _, key := range keys {
		if v, ok := parseAttrFloat(attrs, key); ok {
			return v, true
		}
	}
	return 0, false
}

// collectBusNodes 收集所有非线路和非变压器类型的节点作为bus节点
func collectBusNodes(node *graphapi.TreeNodeDTO, list []*api.BusInputDTO, switchMap map[string]string) []*api.BusInputDTO {
	if node == nil {
		return list
	}
	attrs := node.Attributes
	typ := attrs["type"]
	// 排除线路与变压器类型的节点
	if typ != lineCIMType && typ != transformerCIMType {
		vnKv := busVnKvHV
		list = append(list, &api.BusInputDTO{
			Name: node.ID,
			VnKv: &vnKv,
		})
		if typ == breakerCIMType {
			name, ok := attrs["name"]
			if !ok {
				name = node.ID
			}
			switchMap[node.ID] = name
		}
	} else if typ == transformerCIMType {
		// 虚拟一个低压母线
		vnKv := busVnKvLV
		list = append(list, &api.BusInputDTO{
			Name: node.ID + lvBusSuffix,
			VnKv: &vnKv,
		})
	}
	for _, child := range node.Children {
		list = collectBusNodes(child, list, switchMap)
	}
	return list
}

// addExtGridNode 添加第一个节点作为extGrid（平衡节点）
func addExtGridNode(dto *graphapi.TreeNodeDTO, list []*api.ExtGridInputDTO) []*api.ExtGridInputDTO {
	if dto == nil {
		return list
	}
	temp := 1.02 //设置平衡节点电压标幺值
	list = append(list, &api.ExtGridInputDTO{
		Name:    "平衡节点", // 设置外部电网名称
		BusName: dto.ID, // 设置所连接的母线节点名称
		VmPu:    &temp,
	})
	return list
}

// calc 调用实际潮流计算服务，传入 pandapower 网络参数，返回潮流计算结果
// 对应 Java 的 calc(PowerNetworkDTO powerNetworkDTO, String url)
func calc(ctx context.Context, dto *api.PowerNetworkDTO, url string) (*api.PowerFlowResultVO, error) {
	if dto == nil {
		return nil, fmt.Errorf("潮流计算网络参数不能为空")
	}
	if url == "" {
		return nil, fmt.Errorf("潮流计算服务地址未配置")
	}
	jsonData, err := json.Marshal(dto)
	if err != nil {
		return nil, fmt.Errorf("序列化潮流计算请求失败: %v", err)
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("创建HTTP请求失败: %v", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: calcTimeout}
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("调用潮流计算服务失败: %v", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应体失败: %v", err)
	}
	// 请求失败时返回状态码与原始响应，便于定位参数问题
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("计算失败，请检查设置的参数, 错误码: %d, 响应: %s", resp.StatusCode, string(body))
	}
	if len(strings.TrimSpace(string(body))) == 0 {
		return nil, fmt.Errorf("Python API 返回空响应")
	}
	// 潮流计算服务可能返回 NaN/Infinity，Go 标准库不支持解析，先替换为 null
	bodyStr := strings.ReplaceAll(string(body), "-Infinity", "null")
	bodyStr = strings.ReplaceAll(bodyStr, "Infinity", "null")
	bodyStr = strings.ReplaceAll(bodyStr, "NaN", "null")

	var result api.CalcApiResult
	if err := json.Unmarshal([]byte(bodyStr), &result); err != nil {
		return nil, fmt.Errorf("无法解析Python API响应: %v, 原始响应: %s", err, string(body))
	}
	if result.Data != nil {
		return result.Data, nil
	}
	// 兼容服务直接返回潮流结果（未包装 data 字段）的场景
	var direct api.PowerFlowResultVO
	if err := json.Unmarshal([]byte(bodyStr), &direct); err == nil {
		if len(direct.Bus) > 0 || len(direct.Line) > 0 || len(direct.Trafo) > 0 {
			return &direct, nil
		}
	}
	return nil, fmt.Errorf("无法解析Python API响应: 缺少结果数据, 原始响应: %s", string(body))
}

// calcHost 调用宿主容量计算服务，传入网络参数与优化约束，返回宿主容量计算结果
// 对应 Java 的 calcHostCapacity(CalcHostDTO calcHostDTO, String url)
func calcHost(ctx context.Context, dto *api.CalcHostDTO, url string) (*api.CalcReqHostVO, error) {
	if dto == nil {
		return nil, fmt.Errorf("宿主容量计算网络参数不能为空")
	}
	if url == "" {
		return nil, fmt.Errorf("宿主容量计算服务地址未配置")
	}
	jsonData, err := json.Marshal(dto)
	if err != nil {
		return nil, fmt.Errorf("序列化宿主容量计算请求失败: %v", err)
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("创建HTTP请求失败: %v", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	client := &http.Client{Timeout: calcTimeout}
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("调用宿主容量计算服务失败: %v", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应体失败: %v", err)
	}
	// 请求失败时返回状态码与原始响应，便于定位参数问题
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("计算失败，请检查设置的参数, 错误码: %d, 响应: %s", resp.StatusCode, string(body))
	}
	if len(strings.TrimSpace(string(body))) == 0 {
		return nil, fmt.Errorf("Python API 返回空响应")
	}
	// 宿主容量计算服务可能返回 NaN/Infinity，Go 标准库不支持解析，先替换为 null
	bodyStr := strings.ReplaceAll(string(body), "-Infinity", "null")
	bodyStr = strings.ReplaceAll(bodyStr, "Infinity", "null")
	bodyStr = strings.ReplaceAll(bodyStr, "NaN", "null")

	// 优先按 {code, message, data} 包装格式解析
	var wrapper api.CalcHostApiResult
	if err := json.Unmarshal([]byte(bodyStr), &wrapper); err == nil && wrapper.Data != nil {
		return wrapper.Data, nil
	}
	// 兼容服务直接返回容量结果（未包装 data 字段）的场景
	var direct api.CalcReqHostVO
	if err := json.Unmarshal([]byte(bodyStr), &direct); err != nil {
		return nil, fmt.Errorf("无法解析Python API响应: %v, 原始响应: %s", err, string(body))
	}
	if direct.ExtGridIKaAtMax != nil || direct.ExtGridLoadingPctAtMax != nil || direct.TotalMaxPMw != nil ||
		len(direct.MaxPvPerNode) > 0 || len(direct.PowerFlow) > 0 {
		return &direct, nil
	}
	return nil, fmt.Errorf("无法解析Python API响应: 缺少结果数据, 原始响应: %s", string(body))
}

// CalcHostCapacity 宿主容量计算
// 流程：拓扑树 -> 潮流网络参数 -> 宿主容量计算服务 -> 容量结果
func (s *simulationLogService) CalcHostCapacity(ctx context.Context, a *api.CalcReqHostDTO) (*api.CalcReqHostVO, error) {
	if a == nil {
		return nil, fmt.Errorf("dto不能为空")
	}
	if a.GraphId == "" {
		return nil, fmt.Errorf("graphId不能为空")
	}
	topoTreeResponseDTO, err := dasclient.NewDasGraphHttpClient().TopoAnalysisService().QueryOutputSwitchTopoTree(ctx, a.GraphId)
	if err != nil {
		log.Printf("QueryOutputSwitchTopoTree err: %v", err)
		return nil, err
	}
	if topoTreeResponseDTO == nil {
		log.Printf("QueryOutputSwitchTopoTree topoTreeResponseDTO is nil")
		return nil, fmt.Errorf("topoTreeResponseDTO is nil")
	}
	switchMap := make(map[string]string)
	transformerMap := make(map[string]string)
	powerNetworkDTO := s.convertTopoTreeToPowerFlowParams(ctx, topoTreeResponseDTO, &a.CalcReqDTO, switchMap, transformerMap)

	// 组装宿主容量计算请求参数：网络参数 + 优化约束
	calcHostDTO := &api.CalcHostDTO{
		PowerNetworkDTO:        *powerNetworkDTO,
		ExtGridMaxIKa:          a.ExtGridMaxIKa,
		LoadingLimitPct:        a.LoadingLimitPct,
		ExtGridLoadingLimitPct: a.ExtGridLoadingLimitPct,
		VmPuMin:                a.VmPuMin,
		VmPuMax:                a.VmPuMax,
		StepMw:                 a.StepMw,
		MaxPMwPerNode:          a.MaxPMwPerNode,
		MaxIter:                a.MaxIter,
		PvNodes:                a.PvNodes,
	}
	hostResult, err := calcHost(ctx, calcHostDTO, calcUrl)
	if err != nil {
		log.Printf("calcHost err: %v", err)
		return nil, err
	}
	if hostResult == nil {
		log.Printf("hostResult is nil")
		return nil, fmt.Errorf("hostResult is nil")
	}
	return hostResult, nil
}
