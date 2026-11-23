package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"sort"
	"strconv"
	"sync"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/api/feeder"
	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/enums"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store/mqttclient"
	"git.utapp.cn/das-go/internal/das-dispatch-server/utils"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
)

// LineBalanceService 馈线主动平衡服务接口
type LineBalanceService interface {
	// MockLineBalance 模拟馈线主动平衡调试
	MockLineBalance(ctx context.Context, vo *api.MockLineBalanceVO) (string, error)

	// MockLineBalancePlus 模拟馈线主动平衡调试Plus
	MockLineBalancePlus(ctx context.Context, vo *api.MockPowerVO) (bool, error)

	// GetLineLastParam 查询馈线最新的主动平衡参数
	GetLineLastParam(ctx context.Context, feederId string) (*api.LineBalanceParamVo, error)

	// GetHistoryLineParam 根据管理ID查询馈线历史主动平衡参数
	GetHistoryLineParam(ctx context.Context, manageId string) (*api.LineBalanceParamVo, error)

	// SendLbYkCmd 馈线平衡调控命令下发
	SendLbYkCmd(ctx context.Context, param *api.LbYkCmdParamVO) (bool, error)

	// ClearMockData 清除模拟数据
	ClearMockData(ctx context.Context, vo *api.ClearMockDataVO) (bool, error)
}

// lineBalanceService 实现类
type lineBalanceService struct {
	balanceManagerRepo        store.BalanceManagerRepository
	balanceConfigRepo         store.BalanceConfigRepository
	balanceInputRepo          store.BalanceInputRepository
	balanceOutputRepo         store.BalanceOutputRepository
	balanceControlLogRepo     store.BalanceControlLogRepository
	switchEquipmentStatusRepo store.SwitchEquipmentStatusRepository
	deductionDataRepo         store.DeductionDataRepository
	simulationLogRepo         store.SimulationLogRepository
	lineBalanceTask           LineBalanceTask
	iYfkAdapterService        IYfkAdapterService
	calculationService        CalculationService
	baseFeederService         httpclient.BaseFeederService
	redisClient               *redis.Redis
	tokenId                   string
}

// threadLocalMockTag 模拟模式标记（ThreadLocal模拟）
var threadLocalMockTag = &sync.Map{}

// localCache 本地缓存（模拟模式使用）
var localCache = &sync.Map{}

// threadLocalMockKeys 记录每个模拟 goroutine 设置的 localCache key（ThreadLocal模拟）
var threadLocalMockKeys = &sync.Map{}

// recordMockKey 记录模拟 key 到当前 goroutine 的 key 集合（对应Java的THREAD_LOCAL_MOCK_KEY）
func recordMockKey(key string) {
	if mockId, ok := threadLocalMockTag.Load("mockId"); ok {
		if val, ok := threadLocalMockKeys.Load(mockId); ok {
			val.(map[string]bool)[key] = true
		}
	}
}

// isMockMode 是否为模拟模式
func (s *lineBalanceService) isMockMode() bool {
	if isMock, ok := threadLocalMockTag.Load("mock"); ok && isMock.(bool) {
		return true
	}
	return false
}

// newLineBalanceService 创建馈线主动平衡服务
func newLineBalanceService(
	balanceManagerRepo store.BalanceManagerRepository,
	balanceConfigRepo store.BalanceConfigRepository,
	balanceInputRepo store.BalanceInputRepository,
	lineBalanceTask LineBalanceTask,
	iYfkAdapterService IYfkAdapterService,
	redisClient *redis.Redis,
	balanceOutputRepo store.BalanceOutputRepository,
	balanceControlLogRepo store.BalanceControlLogRepository,
	switchEquipmentStatusRepo store.SwitchEquipmentStatusRepository,
	deductionDataRepo store.DeductionDataRepository,
	simulationLogRepo store.SimulationLogRepository,
	calculationService CalculationService,
	baseFeederService httpclient.BaseFeederService,
) LineBalanceService {
	return &lineBalanceService{
		balanceManagerRepo:        balanceManagerRepo,
		balanceConfigRepo:         balanceConfigRepo,
		balanceInputRepo:          balanceInputRepo,
		balanceOutputRepo:         balanceOutputRepo,
		balanceControlLogRepo:     balanceControlLogRepo,
		switchEquipmentStatusRepo: switchEquipmentStatusRepo,
		deductionDataRepo:         deductionDataRepo,
		simulationLogRepo:         simulationLogRepo,
		lineBalanceTask:           lineBalanceTask,
		iYfkAdapterService:        iYfkAdapterService,
		calculationService:        calculationService,
		baseFeederService:         baseFeederService,
		redisClient:               redisClient,
		tokenId:                   "",
	}
}

// MockLineBalance 模拟馈线主动平衡调试
// 方法作用：根据前端传入的开关设备状态，模拟执行主动平衡计算
// 必要性：用于调试和验证平衡算法，不实际下发控制命令
func (s *lineBalanceService) MockLineBalance(ctx context.Context, vo *api.MockLineBalanceVO) (string, error) {
	// 参数校验
	if vo.LineId == "" {
		return "", fmt.Errorf("线路ID不能为空")
	}

	equipmentStatusList := vo.EquipmentStatusVOs

	// 1. 查询平衡配置
	balanceConfigs, err := s.balanceConfigRepo.ListByAreaIdAndType(ctx, vo.LineId, enums.AreaTypeLine, enums.StatusRun)
	if err != nil {
		return "", fmt.Errorf("查询平衡配置失败: %v", err)
	}

	// 2. 确定标识类型（默认为电压合格）
	identifyType := vo.IdentifyType
	if identifyType.Key == "" {
		identifyType = enums.IdentifyVoltageQualified
	}

	// 3. 查找对应的配置
	var balanceConfig *api.BalanceConfig
	for _, config := range balanceConfigs {
		if config.Identifier.Key == identifyType.Key {
			balanceConfig = config
			break
		}
	}

	// 从所有配置中提取 allot 值（只有一个配置会有）
	var allot enums.AllotTypeEnum
	for _, config := range balanceConfigs {
		if config.Allot.Key != "" {
			allot = config.Allot
			break
		}
	}
	if balanceConfig != nil && balanceConfig.Allot.Key == "" {
		balanceConfig.Allot = allot
	}

	if balanceConfig == nil {
		return fmt.Sprintf("没有开启的【%s】配置", identifyType.Value), nil
	}

	vo.BalanceConfig = balanceConfig

	// 4. 处理开关设备状态
	var sumMockValue float32
	var toBalanceSwitch []*api.SwitchEquipmentStatusVO
	toCalNum := 0

	// 非交换功率类型，处理每个开关
	if identifyType != enums.IdentifyExchangePower {
		for _, switchVo := range equipmentStatusList {
			// 判断是否满足条件
			expression := fmt.Sprintf("%f %s %f", switchVo.CurrentValue,
				balanceConfig.LimitCondition.Symbol(), balanceConfig.LimitValue)
			if utils.ExpressionBoolEval(expression) {
				continue
			}

			toCalNum++
			toBalanceSwitch = append(toBalanceSwitch, switchVo)

			// 处理电流和电压
			if switchVo.CurrentI == 0 {
				switchVo.CurrentI = float64(s.queryCurrentI(switchVo.FirstMrid))
			} else {
				s.setCurrentI2Local(switchVo.FirstMrid, float32(switchVo.CurrentI))
			}

			if switchVo.CurrentU == 0 {
				switchVo.CurrentU = float64(s.queryCurrentU(switchVo.FirstMrid))
			} else {
				s.setCurrentU2Local(switchVo.FirstMrid, float32(switchVo.CurrentU))
			}

			// 设置默认值
			if switchVo.RatedVoltage == 0 {
				switchVo.RatedVoltage = 10.0
			}
			if switchVo.RatedI == 0 {
				switchVo.RatedI = 200.0
			}

			switchVo.IdentifyType = identifyType
			sumMockValue += float32(switchVo.CurrentValue)
		}

		if toCalNum > 0 {
			vo.MockValue = sumMockValue / float32(toCalNum)
		}

		if len(toBalanceSwitch) == 0 {
			return "没有不合格的开关，不用调", nil
		}
	}

	// 交换功率类型特殊处理
	if identifyType == enums.IdentifyExchangePower {
		expression := fmt.Sprintf("%f %s %f", math.Abs(float64(vo.MockValue)),
			balanceConfig.LimitCondition.Symbol(), balanceConfig.LimitValue)
		if utils.ExpressionBoolEval(expression) {
			return "没有合格的交流功率，不用调", nil
		}
	}

	// 5. 异步执行平衡计算
	go func() {
		// 设置模拟模式标记
		threadLocalMockTag.Store("mock", true)
		threadLocalMockTag.Store("currentLine", vo.LineId)

		now := time.Now()
		balanceDto := &api.BalanceDto{
			Now: &now,
		}

		var balanceManageVO *api.BalanceManageVO
		if task, ok := s.lineBalanceTask.(*SensitivityLineBalanceTask); ok {
			switch vo.IdentifyType {
			case enums.IdentifyVoltageQualified:
				balanceManageVO = task.MockBalance(ctx, vo, balanceDto, enums.DataTypeMock,
					func(ctx context.Context, req api.LineBalanceManageReq, response *api.CalculateResponse) {
						task.calcLineVoltageToBalanceP(ctx, req, response)
					})
			case enums.IdentifyLineNotOverload:
				balanceManageVO = task.MockBalance(ctx, vo, balanceDto, enums.DataTypeMock,
					func(ctx context.Context, req api.LineBalanceManageReq, response *api.CalculateResponse) {
						task.calcLineOverLoadedP(ctx, req, response)
					})
			case enums.IdentifyExchangePower:
				balanceManageVO = task.MockBalance(ctx, vo, balanceDto, enums.DataTypeMock,
					func(ctx context.Context, req api.LineBalanceManageReq, response *api.CalculateResponse) {
						task.calcLineExchangePowerP(ctx, req, response)
					})
			}
			task.ClearMock()
		}

		if balanceManageVO == nil {
			log.Println("执行出异常了：balanceManageVO 为空")
			threadLocalMockTag.Delete("mock")
			threadLocalMockTag.Delete("currentLine")
			return
		}

		// 发送MQTT消息
		s.sendMqttMessage(vo.LineId, balanceManageVO)
		log.Println("发送MQTT消息成功")

		// 清除模拟标记
		threadLocalMockTag.Delete("mock")
		threadLocalMockTag.Delete("currentLine")
	}()

	return "执行中了，请等待MQ的返回", nil
}

// MockLineBalancePlus 模拟馈线主动平衡调试Plus
// 方法作用：根据前端传入的模拟功率注入参数，执行主动平衡计算
// 必要性：用于调试和验证功率注入后的平衡算法效果
func (s *lineBalanceService) MockLineBalancePlus(ctx context.Context, vo *api.MockPowerVO) (bool, error) {
	if vo.LineId == "" {
		return false, fmt.Errorf("线路ID不能为空")
	}

	if GetSimulationIsDB() {
		return s.getDataByDB(ctx, vo)
	}
	return s.getDataByRedis(ctx, vo)
}

func (s *lineBalanceService) getDataByRedis(ctx context.Context, vo *api.MockPowerVO) (bool, error) {
	log.Println("开始模拟-redis")
	context := s.queryBaseEquipmentData(ctx, vo.LineId, true)

	// 从 Redis 批量获取遥测数据
	ycMap := make(map[string]map[string]string)
	if s.redisClient != nil && s.redisClient.Client != nil && len(context.ycList) > 0 {
		for _, key := range context.ycList {
			data, err := s.redisClient.Client.HGetAll(ctx, key).Result()
			if err == nil && len(data) > 0 {
				ycMap[key] = data
			}
		}
	}

	return s.executeSimulationFlow(ctx, vo, context, ycMap, nil)
}

func (s *lineBalanceService) getDataByDB(ctx context.Context, vo *api.MockPowerVO) (bool, error) {
	log.Println("开始模拟-db")
	context := s.queryBaseEquipmentData(ctx, vo.LineId, false)
	mapMrid := s.queryRealTimeDataFromDB(ctx, context.ycListSimple)
	return s.executeSimulationFlow(ctx, vo, context, nil, mapMrid)
}

// equipmentDataContext 设备数据上下文
type equipmentDataContext struct {
	// EquipmentNameMap 设备名称映射（key: mrid）
	equipmentNameMap map[string]*api.Equipment
	// YcList 遥测key列表
	ycList []string
	// YcListSimple 简化版遥测key列表（设备mrid列表）
	ycListSimple []string
	// EquipmentList 设备列表
	equipmentList []*api.Equipment
}

// queryBaseEquipmentData 查询基础设备数据
func (s *lineBalanceService) queryBaseEquipmentData(ctx context.Context, lineId string, fromRedis bool) *equipmentDataContext {
	context := &equipmentDataContext{
		equipmentNameMap: make(map[string]*api.Equipment),
		ycList:           make([]string, 0),
		ycListSimple:     make([]string, 0),
		equipmentList:    make([]*api.Equipment, 0),
	}

	types := []string{"10001", "10007"}
	equipmentList, err := s.iYfkAdapterService.GetListByTypes(ctx, s.tokenId, lineId, "", types)
	if err != nil {
		log.Printf("查询基础设备数据失败: %v", err)
		return context
	}

	if len(equipmentList) == 0 {
		return context
	}

	context.equipmentList = equipmentList
	for _, vo := range equipmentList {
		context.equipmentNameMap[vo.Mrid] = vo
		if fromRedis {
			if vo.EquipmentType == 10001 {
				context.ycList = append(context.ycList, "t_dt_yc:"+vo.Mrid+":TotW")
				context.ycList = append(context.ycList, "t_dt_yc:"+vo.Mrid+":TotVar")
				context.ycList = append(context.ycList, "t_dt_yc:"+vo.Mrid+":LinV_phsAB")
				context.ycList = append(context.ycList, "t_dt_yc:"+vo.Mrid+":A_phsA")
			} else {
				context.ycList = append(context.ycList, "t_dt_yc:"+vo.Mrid+":P1")
				context.ycList = append(context.ycList, "t_dt_yc:"+vo.Mrid+":Q1")
				context.ycList = append(context.ycList, "t_dt_yc:"+vo.Mrid+":Ua/Uab1")
				context.ycList = append(context.ycList, "t_dt_yc:"+vo.Mrid+":Ia1")
			}
		} else {
			context.ycListSimple = append(context.ycListSimple, vo.Mrid)
		}
	}
	return context
}

// queryRealTimeDataFromDB 从数据库查询实时数据
func (s *lineBalanceService) queryRealTimeDataFromDB(ctx context.Context, ycList []string) map[string]*api.DeductionData {
	result := make(map[string]*api.DeductionData)
	if len(ycList) == 0 {
		return result
	}

	list, err := s.deductionDataRepo.SelectLatestDataByEquipmentIds(ctx, ycList)
	if err != nil {
		log.Printf("从数据库查询实时数据失败: %v", err)
		return result
	}

	for _, data := range list {
		if data.Mrid != "" {
			result[data.Mrid] = data
		}
	}
	return result
}

func (s *lineBalanceService) executeSimulationFlow(ctx context.Context, vo *api.MockPowerVO, context *equipmentDataContext, ycMap map[string]map[string]string, mapMrid map[string]*api.DeductionData) (bool, error) {
	powerMap := make(map[string]*api.MockLinePowerVO)
	for _, item := range vo.MockLinePowerList {
		powerMap[item.RadioAreaMrid] = item
	}

	ids := make([]string, 0)
	calcReqDTO := s.buildCalcReqDTO(vo, context, ycMap, mapMrid, powerMap, &ids)
	// 调用潮流计算服务
	calcItemRespDTO := s.calculationService.CalcPowerFlow(ctx, calcReqDTO)
	if calcItemRespDTO == nil {
		calcItemRespDTO = &api.CalcItemRespDTO{Data: make([]*api.CalcItemDTO, 0)}
	}
	reqJson, _ := json.Marshal(calcReqDTO)
	log.Printf("仿真请求: %s", string(reqJson))

	ratedCurrentMap := s.queryRatedCurrents(ctx, ids)

	equipmentStatusVOs := s.filterSwitchEquipmentStatus(ctx, vo, calcItemRespDTO, ratedCurrentMap)
	vo.EquipmentStatusVOs = equipmentStatusVOs

	balanceConfig, err := s.findBalanceConfig(ctx, vo)
	if err != nil {
		return false, err
	}
	vo.BalanceConfig = balanceConfig

	err = s.checkAndFilterSwitches(vo, equipmentStatusVOs, balanceConfig)
	if err != nil {
		return false, err
	}

	s.executeAsyncSimulation(ctx, vo, context, ycMap, mapMrid, calcItemRespDTO, ratedCurrentMap)

	return true, nil
}

// buildCalcReqDTO 构建潮流计算请求DTO
func (s *lineBalanceService) buildCalcReqDTO(vo *api.MockPowerVO, context *equipmentDataContext, ycMap map[string]map[string]string, mapMrid map[string]*api.DeductionData, powerMap map[string]*api.MockLinePowerVO, ids *[]string) *api.CalcReqDTO {
	calcReqDTO := &api.CalcReqDTO{
		GraphId:         vo.GraphId,
		TransformerList: make([]*api.TransformerItemDTO, 0),
	}

	filteredList := make([]*api.Equipment, 0)
	for _, equipment := range context.equipmentList {
		if equipment.EquipmentType == 10001 {
			filteredList = append(filteredList, equipment)
		}
	}

	radioAreaMridMap := make(map[string][]*api.Equipment)
	for _, equipment := range filteredList {
		key := equipment.RadioAreaMrid
		if key == "" {
			key = "NULL"
		}
		radioAreaMridMap[key] = append(radioAreaMridMap[key], equipment)
	}

	for _, equipmentList := range radioAreaMridMap {
		for _, vo := range equipmentList {
			*ids = append(*ids, vo.Mrid)
			if vo.EquipmentType == 10001 {
				transformerItemDTO := s.buildTransformerItem(vo, equipmentList, ycMap, mapMrid, powerMap)
				if transformerItemDTO != nil {
					calcReqDTO.TransformerList = append(calcReqDTO.TransformerList, transformerItemDTO)
				}
			}
		}
	}

	return calcReqDTO
}

// buildTransformerItem 构建变压器项DTO
func (s *lineBalanceService) buildTransformerItem(vo *api.Equipment, equipmentList []*api.Equipment, ycMap map[string]map[string]string, mapMrid map[string]*api.DeductionData, powerMap map[string]*api.MockLinePowerVO) *api.TransformerItemDTO {
	transformerItemDTO := &api.TransformerItemDTO{
		ID: vo.Mrid,
	}

	if ycMap != nil {
		mapTotW := ycMap["t_dt_yc:"+vo.Mrid+":TotW"]
		totW := false
		if mapTotW != nil {
			valStr := mapTotW["value"]
			qualityStr := mapTotW["quality"]
			if isPositiveNumber(valStr) && qualityStr == "1" {
				totW = true
			}
		}
		if totW {
			val, _ := strconv.ParseFloat(mapTotW["value"], 64)
			p := val / mRate
			transformerItemDTO.P = &p
		}

		mapTotVar := ycMap["t_dt_yc:"+vo.Mrid+":TotVar"]
		totVar := false
		if mapTotVar != nil {
			qualityStr := mapTotVar["quality"]
			valStr := mapTotVar["value"]
			if qualityStr == "1" && valStr != "0" {
				totVar = true
			}
		}
		if totVar {
			val, _ := strconv.ParseFloat(mapTotVar["value"], 64)
			q := val / mRate
			transformerItemDTO.Q = &q
		}
	} else if mapMrid != nil {
		data := mapMrid[vo.Mrid+":TotW"]
		var totW *float64
		if data != nil && data.Value != nil {
			v := *data.Value
			totW = &v
		} else if data != nil && data.CalcValue != nil {
			v := *data.CalcValue
			totW = &v
		}
		if totW != nil && *totW != 0 {
			p := *totW / mRate
			transformerItemDTO.P = &p
		}

		data0 := mapMrid[vo.Mrid+":TotVar"]
		var totVar *float64
		if data0 != nil && data0.Value != nil {
			v := *data0.Value
			totVar = &v
		} else if data0 != nil && data0.CalcValue != nil {
			v := *data0.CalcValue
			totVar = &v
		}
		if totVar != nil && *totVar != 0 {
			q := *totVar / mRate
			transformerItemDTO.Q = &q
		}
	}

	powerVO := powerMap[vo.RadioAreaMrid]
	if powerVO != nil {
		sign := 1.0
		if powerVO.Type.JavaName == "PHOTOVOLTAIC" {
			sign = -1.0
		}
		p := sign * float64(powerVO.MockPower) / mRate / float64(len(equipmentList))
		transformerItemDTO.P = &p
		if transformerItemDTO.Q == nil {
			q := 0.1 * p
			transformerItemDTO.Q = &q
		}
	} else if transformerItemDTO.P == nil || transformerItemDTO.Q == nil {
		return nil
	}

	return transformerItemDTO
}

// isPositiveNumber 判断字符串是否为正数
func isPositiveNumber(s string) bool {
	if s == "" {
		return false
	}
	val, err := strconv.ParseFloat(s, 64)
	return err == nil && val > 0
}

// queryRatedCurrents 查询设备额定电流
func (s *lineBalanceService) queryRatedCurrents(ctx context.Context, ids []string) map[string]*api.EquipmentRatedCurrent {
	ratedCurrentMap := make(map[string]*api.EquipmentRatedCurrent)
	if len(ids) == 0 {
		return ratedCurrentMap
	}

	list, err := s.iYfkAdapterService.QueryEquipmentRatedCurrent(ctx, s.tokenId, ids)
	if err != nil {
		log.Printf("查询设备额定电流失败: %v", err)
		return ratedCurrentMap
	}

	for _, current := range list {
		if current.EquipmentMrid != "" {
			ratedCurrentMap[current.EquipmentMrid] = current
		}
	}
	return ratedCurrentMap
}

// filterSwitchEquipmentStatus 筛选开关设备状态
func (s *lineBalanceService) filterSwitchEquipmentStatus(ctx context.Context, mockLineBalanceVO *api.MockPowerVO, calcItemRespDTO *api.CalcItemRespDTO, ratedCurrentMap map[string]*api.EquipmentRatedCurrent) []*api.SwitchEquipmentStatusVO {

	listSwitch, err := s.iYfkAdapterService.ListSwitch(ctx, mockLineBalanceVO.LineId)
	if err != nil {
		log.Printf("查询开关设备失败: %v", err)
		return []*api.SwitchEquipmentStatusVO{}
	}

	equipmentStatusVOs := make([]*api.SwitchEquipmentStatusVO, 0)
	for _, vo := range listSwitch {
		statusVO := s.buildSwitchEquipmentStatusVO(vo, calcItemRespDTO, ratedCurrentMap, mockLineBalanceVO.IdentifyType)
		if statusVO != nil {
			equipmentStatusVOs = append(equipmentStatusVOs, statusVO)
		}
	}
	return equipmentStatusVOs
}

// buildSwitchEquipmentStatusVO 构建开关设备状态VO
func (s *lineBalanceService) buildSwitchEquipmentStatusVO(vo *api.SwitchEquipmentVO, calcItemRespDTO *api.CalcItemRespDTO, ratedCurrentMap map[string]*api.EquipmentRatedCurrent, identifyType enums.IdentifyTypeEnum) *api.SwitchEquipmentStatusVO {
	switchEquipmentStatusVO := &api.SwitchEquipmentStatusVO{
		FirstMrid:          vo.FirstMrid,
		SecondMrid:         vo.SecondMrid,
		FirstEquipmentName: vo.Name,
	}

	found := false
	for _, itemDTO := range calcItemRespDTO.Data {
		if itemDTO.ID == vo.FirstMrid {
			switch itemDTO.Name {
			case "i_ka":
				switchEquipmentStatusVO.CurrentI = itemDTO.Value * mRate
				found = true
			case "vm_to_pu":
				switchEquipmentStatusVO.CurrentU = itemDTO.Value * hvRate
				found = true
			case "p_to_mw":
				switchEquipmentStatusVO.CurrentP1 = itemDTO.Value * mRate
				s.setCurrentP1ToLocal(vo.FirstMrid, float32(switchEquipmentStatusVO.CurrentP1))
				found = true
			}
			if found {
				break
			}
		}
	}

	if !found {
		return nil
	}

	voltage := ratedCurrentMap[vo.FirstMrid]
	if voltage != nil && voltage.RatedVoltage != nil {
		val, _ := strconv.ParseFloat(*voltage.RatedVoltage, 64)
		switchEquipmentStatusVO.RatedVoltage = val
	} else {
		switchEquipmentStatusVO.RatedVoltage = ratedVolB
	}

	if voltage != nil && voltage.RatedCurrent != nil {
		val, _ := strconv.ParseFloat(*voltage.RatedCurrent, 64)
		switchEquipmentStatusVO.RatedI = val
	} else {
		switchEquipmentStatusVO.RatedI = ratedCurB
	}

	switchEquipmentStatusVO.CurrentValue = switchEquipmentStatusVO.CurrentI / switchEquipmentStatusVO.RatedI * 100
	switchEquipmentStatusVO.IdentifyType = identifyType

	return switchEquipmentStatusVO
}

// setCurrentP1ToLocal 设置功率到本地缓存（模拟模式）
func (s *lineBalanceService) setCurrentP1ToLocal(mrid string, currentP1 float32) {
	key := "t_dt_yc:" + mrid + ":P1"
	localCache.Store(key, currentP1)
	recordMockKey(key)
}

// findBalanceConfig 查找平衡配置
func (s *lineBalanceService) findBalanceConfig(ctx context.Context, vo *api.MockPowerVO) (*api.BalanceConfig, error) {
	balanceConfigs, err := s.balanceConfigRepo.ListByAreaIdAndType(ctx, vo.LineId, enums.AreaTypeLine, enums.StatusRun)
	if err != nil {
		return nil, err
	}

	identifyType := vo.IdentifyType
	if identifyType.Key == "" {
		identifyType = enums.IdentifyVoltageQualified
	}

	for _, config := range balanceConfigs {
		if config.Identifier.Key == identifyType.Key {
			return config, nil
		}
	}

	return nil, fmt.Errorf("没有开启的【%s】配置", identifyType.Desc)
}

// checkAndFilterSwitches 检查并筛选需要调节的开关
func (s *lineBalanceService) checkAndFilterSwitches(vo *api.MockPowerVO, equipmentStatusVOs []*api.SwitchEquipmentStatusVO, balanceConfig *api.BalanceConfig) error {
	if vo.IdentifyType.Key == enums.IdentifyExchangePower.Key {
		expression := fmt.Sprintf("%f %s %f", math.Abs(float64(vo.MockValue)),
			balanceConfig.LimitCondition.Symbol(), balanceConfig.LimitValue)
		if utils.ExpressionBoolEval(expression) {
			return fmt.Errorf("没有合格的交流功率，不用调")
		}
		return nil
	}

	var sumMockValue float32
	toBalanceSwitch := make([]*api.SwitchEquipmentStatusVO, 0)

	for _, switchVo := range equipmentStatusVOs {
		expression := fmt.Sprintf("%f %s %f", switchVo.CurrentValue,
			balanceConfig.LimitCondition.Symbol(), balanceConfig.LimitValue)
		if utils.ExpressionBoolEval(expression) {
			continue
		}

		toBalanceSwitch = append(toBalanceSwitch, switchVo)
		s.processSwitchCurrentAndVoltage(switchVo)
		switchVo.IdentifyType = vo.IdentifyType
		sumMockValue += float32(switchVo.CurrentValue)
	}

	if len(toBalanceSwitch) == 0 {
		return fmt.Errorf("没有合格的开关，不用调")
	}

	vo.MockValue = sumMockValue / float32(len(toBalanceSwitch))
	return nil
}

// processSwitchCurrentAndVoltage 处理开关电流电压
func (s *lineBalanceService) processSwitchCurrentAndVoltage(vo *api.SwitchEquipmentStatusVO) {
	if vo.CurrentI == 0 {
		vo.CurrentI = float64(s.queryCurrentI(vo.FirstMrid))
	} else {
		s.setCurrentI2Local(vo.FirstMrid, float32(vo.CurrentI))
	}

	if vo.CurrentU == 0 {
		vo.CurrentU = float64(s.queryCurrentU(vo.FirstMrid))
	} else {
		s.setCurrentU2Local(vo.FirstMrid, float32(vo.CurrentU))
	}

	if vo.RatedVoltage == 0 {
		vo.RatedVoltage = 10.0
	}
	if vo.RatedI == 0 {
		vo.RatedI = 200.0
	}
}

// executeAsyncSimulation 异步执行仿真和保存结果
func (s *lineBalanceService) executeAsyncSimulation(ctx context.Context, vo *api.MockPowerVO, context *equipmentDataContext, ycMap map[string]map[string]string, mapMrid map[string]*api.DeductionData, calcItemRespDTO *api.CalcItemRespDTO, ratedCurrentMap map[string]*api.EquipmentRatedCurrent) {
	go func() {
		mockId := utils.GenerateUUID()
		mockKeys := make(map[string]bool)
		threadLocalMockKeys.Store(mockId, mockKeys)
		threadLocalMockTag.Store("mock", true)
		threadLocalMockTag.Store("mockId", mockId)
		defer func() {
			// 清理本次模拟设置的 localCache key
			for key := range mockKeys {
				localCache.Delete(key)
			}
			threadLocalMockKeys.Delete(mockId)
			threadLocalMockTag.Delete("mock")
			threadLocalMockTag.Delete("mockId")
		}()

		now := time.Now()

		// 执行平衡计算
		balanceDto := &api.BalanceDto{
			Now:          &now,
			AreaType:     enums.AreaTypeLine,
			AllotType:    vo.BalanceConfig.Allot,
			IdentifyType: vo.IdentifyType,
		}
		balanceManageVO := s.executeBalanceCalculation(ctx, vo, balanceDto)
		if balanceManageVO == nil {
			return
		}

		// 使用 balanceManager 的 ID 作为 mockId（与 Java 对齐）
		if balanceManageVO.BalanceManager != nil && balanceManageVO.BalanceManager.ID != "" {
			mockId = balanceManageVO.BalanceManager.ID
		}

		// 发送MQTT消息
		s.sendMqttMessage(vo.LineId, balanceManageVO)

		// 构建仿真日志
		logList := s.buildSimulationLogs(context.equipmentNameMap, calcItemRespDTO, ratedCurrentMap, ycMap, mapMrid, mockId, now, vo.LineId)
		log.Printf("仿真日志数量: %d", len(logList))

		// 保存仿真日志到数据库
		if err := s.simulationLogRepo.SaveBatch(ctx, logList); err != nil {
			log.Printf("保存仿真日志失败: %v", err)
		}

		log.Println("异步模拟执行完成")
	}()
}

// executeBalanceCalculation 执行平衡计算
func (s *lineBalanceService) executeBalanceCalculation(ctx context.Context, vo *api.MockPowerVO, balanceDto *api.BalanceDto) *api.BalanceManageVO {
	// 根据 identifyType 执行不同的平衡计算
	switch vo.IdentifyType.Key {
	case enums.IdentifyVoltageQualified.Key:
		return s.lineBalanceTask.MockBalance(ctx, &vo.MockLineBalanceVO, balanceDto, enums.DataTypeMock,
			func(ctx context.Context, req api.LineBalanceManageReq, response *api.CalculateResponse) {
				task := s.lineBalanceTask.(*SensitivityLineBalanceTask)
				task.calcLineVoltageToBalanceP(ctx, req, response)
			})
	case enums.IdentifyLineNotOverload.Key:
		return s.lineBalanceTask.MockBalance(ctx, &vo.MockLineBalanceVO, balanceDto, enums.DataTypeMock,
			func(ctx context.Context, req api.LineBalanceManageReq, response *api.CalculateResponse) {
				task := s.lineBalanceTask.(*SensitivityLineBalanceTask)
				task.calcLineOverLoadedP(ctx, req, response)
			})
	case enums.IdentifyExchangePower.Key:
		return s.lineBalanceTask.MockBalance(ctx, &vo.MockLineBalanceVO, balanceDto, enums.DataTypeMock,
			func(ctx context.Context, req api.LineBalanceManageReq, response *api.CalculateResponse) {
				task := s.lineBalanceTask.(*SensitivityLineBalanceTask)
				task.calcLineExchangePowerP(ctx, req, response)
			})
	}
	return nil
}

// sendMqttMessage 发送MQTT消息
func (s *lineBalanceService) sendMqttMessage(lineId string, balanceManageVO *api.BalanceManageVO) {
	if balanceManageVO == nil {
		log.Println("balanceManageVO为空，跳过MQTT发送")
		return
	}

	hasControlVO := api.HasControlVO{
		AreaTypeEnum:    enums.AreaTypeLine,
		FeederId:        lineId,
		BreakUp:         balanceManageVO.BreakUp,
		ControlManageId: balanceManageVO.ControlManageId,
	}

	if balanceManageVO.BreakUp {
		hasControlVO.ControlValue = 0.0
		hasControlVO.BalanceControlLogs = make([]*api.BalanceControlLog, 0)
		hasControlVO.Reason = balanceManageVO.Reason
	} else {
		if balanceManageVO.BalanceInput != nil {
			hasControlVO.ControlValue = balanceManageVO.BalanceInput.ControlValue
			hasControlVO.SendControlTime = balanceManageVO.BalanceInput.ControlTime
		}
		hasControlVO.BalanceControlLogs = balanceManageVO.BalanceControlLogs
	}

	topic := "/UIOT/dispatch/lb/ins-send"
	data, _ := json.Marshal(hasControlVO)
	if mqttclient.Cli == nil || mqttclient.Cli.Client == nil || !mqttclient.Cli.IsConnected() {
		log.Printf("MQTT客户端未连接，跳过发送: topic=%s, data=%s", topic, string(data))
		return
	}
	token := mqttclient.Cli.Publish(topic, 1, false, data)
	log.Printf("sendMsg: mqttGateWay.sendToMqtt：mqtt.topic=%s, mqtt.data=%s", topic, string(data))
	if token.Wait() && token.Error() != nil {
		log.Printf("MQTT推送失败: %v", token.Error())
	}
}

// buildSimulationLogs 构建仿真日志列表
func (s *lineBalanceService) buildSimulationLogs(equipmentNameMap map[string]*api.Equipment, calcItemRespDTO *api.CalcItemRespDTO, ratedCurrentMap map[string]*api.EquipmentRatedCurrent, ycMap map[string]map[string]string, mapMrid map[string]*api.DeductionData, mockId string, now time.Time, lineId string) []*api.SimulationLog {
	logList := make([]*api.SimulationLog, 0)
	for _, itemDTO := range calcItemRespDTO.Data {
		if equipmentNameMap[itemDTO.ID] == nil {
			continue
		}

		simulationLog := s.buildSingleSimulationLog(itemDTO, ratedCurrentMap[itemDTO.ID], equipmentNameMap, ycMap, mapMrid, mockId, now, lineId)
		if simulationLog != nil {
			logList = append(logList, simulationLog)
		}
	}
	return logList
}

// buildSingleSimulationLog 构建单个仿真日志
func (s *lineBalanceService) buildSingleSimulationLog(itemDTO *api.CalcItemDTO, current *api.EquipmentRatedCurrent, equipmentNameMap map[string]*api.Equipment, ycMap map[string]map[string]string, mapMrid map[string]*api.DeductionData, mockId string, now time.Time, lineId string) *api.SimulationLog {
	simulationLog := &api.SimulationLog{
		ID:            utils.GenerateUUID(),
		EquipmentId:   itemDTO.ID,
		EquipmentProp: itemDTO.Name,
		MockId:        mockId,
		Type:          "STAGE",
		EquipmentName: equipmentNameMap[itemDTO.ID].Name,
		RadioArea:     equipmentNameMap[itemDTO.ID].RadioAreaMrid,
		Feeder:        lineId,
		SimulateTime:  now,
	}

	if itemDTO.Type == enums.BREAKER.Label {
		s.buildBreakerSimulationLog(simulationLog, itemDTO, current, ycMap, mapMrid)
	} else if itemDTO.Type == enums.TRANSFORMER.Label {
		s.buildTransformerSimulationLog(simulationLog, itemDTO, current, ycMap, mapMrid)
	} else {
		simulationLog.SimulateValue = strconv.FormatFloat(itemDTO.Value, 'f', -1, 64)
	}

	return simulationLog
}

// buildBreakerSimulationLog 构建开关仿真日志
func (s *lineBalanceService) buildBreakerSimulationLog(log *api.SimulationLog, itemDTO *api.CalcItemDTO, current *api.EquipmentRatedCurrent, ycMap map[string]map[string]string, mapMrid map[string]*api.DeductionData) {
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
		log.EquipmentProp = "Ua/Uab1"
		log.SimulateStatus = s.getBreakerVol(itemDTO.Value*hvRate, ratedVol*(1+limitVol), ratedVol*(1-limitVol))
		log.Target = enums.IdentifyVoltageQualified.Key
		if ycMap != nil {
			m := ycMap["t_dt_yc:"+itemDTO.ID+":Ua/Uab1"]
			if m != nil && m["quality"] == "1" {
				log.RealValue = m["value"]
				val, _ := strconv.ParseFloat(m["value"], 64)
				log.RealStatus = s.getBreakerVol(val, ratedVol*(1+limitVol), ratedVol*(1-limitVol))
			}
		} else if mapMrid != nil {
			data := mapMrid[itemDTO.ID+":LinV_phsAB"]
			if data != nil {
				var val float64
				if data.Value != nil {
					val = *data.Value
				} else if data.CalcValue != nil {
					val = *data.CalcValue
				}
				log.RealValue = strconv.FormatFloat(val, 'f', -1, 64)
				log.RealStatus = s.getBreakerVol(val, ratedVol*(1+limitVol), ratedVol*(1-limitVol))
			}
		}
	case "i_ka":
		log.SimulateValue = strconv.FormatFloat(itemDTO.Value*mRate, 'f', -1, 64)
		log.EquipmentProp = "Ia1"
		log.SimulateStatus = s.getBreakerCurrent(itemDTO.Value*mRate, ratedCur, limitCur)
		log.Target = enums.IdentifyLineNotOverload.Key
		if ycMap != nil {
			m := ycMap["t_dt_yc:"+itemDTO.ID+":Ia1"]
			if m != nil && m["quality"] == "1" {
				log.RealValue = m["value"]
				val, _ := strconv.ParseFloat(m["value"], 64)
				log.RealStatus = s.getBreakerCurrent(val, ratedCur, limitCur)
			}
		} else if mapMrid != nil {
			data := mapMrid[itemDTO.ID+":A_phsA"]
			if data != nil {
				var val float64
				if data.Value != nil {
					val = *data.Value
				} else if data.CalcValue != nil {
					val = *data.CalcValue
				}
				log.RealValue = strconv.FormatFloat(val, 'f', -1, 64)
				log.RealStatus = s.getBreakerCurrent(val, ratedCur, limitCur)
			}
		}
	case "p_to_mw":
		log.SimulateValue = strconv.FormatFloat(itemDTO.Value*mRate, 'f', -1, 64)
		log.EquipmentProp = "P1"
	case "q_to_mvar":
		log.SimulateValue = strconv.FormatFloat(itemDTO.Value*mRate, 'f', -1, 64)
		log.EquipmentProp = "Q1"
	default:
		log.SimulateValue = strconv.FormatFloat(itemDTO.Value, 'f', -1, 64)
	}
}

// buildTransformerSimulationLog 构建变压器仿真日志
func (s *lineBalanceService) buildTransformerSimulationLog(log *api.SimulationLog, itemDTO *api.CalcItemDTO, current *api.EquipmentRatedCurrent, ycMap map[string]map[string]string, mapMrid map[string]*api.DeductionData) {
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
		log.SimulateStatus = s.getBreakerVol(itemDTO.Value*lvRate*mRate, ratedVol*(1+limitVol), ratedVol*(1-limitVol))
		log.Target = enums.IdentifyVoltageQualified.Key
		if ycMap != nil {
			m := ycMap["t_dt_yc:"+itemDTO.ID+":LinV_phsAB"]
			if m != nil && m["quality"] == "1" {
				log.RealValue = m["value"]
				val, _ := strconv.ParseFloat(m["value"], 64)
				log.RealStatus = s.getBreakerVol(val, ratedVol*(1+limitVol), ratedVol*(1-limitVol))
			}
		} else if mapMrid != nil {
			data := mapMrid[itemDTO.ID+":LinV_phsAB"]
			if data != nil {
				var val float64
				if data.Value != nil {
					val = *data.Value
				} else if data.CalcValue != nil {
					val = *data.CalcValue
				}
				log.RealValue = strconv.FormatFloat(val, 'f', -1, 64)
				log.RealStatus = s.getBreakerVol(val, ratedVol*(1+limitVol), ratedVol*(1-limitVol))
			}
		}
	case "i_lv_ka":
		log.SimulateValue = strconv.FormatFloat(itemDTO.Value*mRate, 'f', -1, 64)
		log.EquipmentProp = "A_phsA"
		log.SimulateStatus = s.getBreakerCurrent(itemDTO.Value*mRate, ratedCur, limitCur)
		log.Target = enums.IdentifyLineNotOverload.Key
		if ycMap != nil {
			m := ycMap["t_dt_yc:"+itemDTO.ID+":A_phsA"]
			if m != nil && m["quality"] == "1" {
				log.RealValue = m["value"]
				val, _ := strconv.ParseFloat(m["value"], 64)
				log.RealStatus = s.getBreakerCurrent(val, ratedCur, limitCur)
			}
		} else if mapMrid != nil {
			data := mapMrid[itemDTO.ID+":A_phsA"]
			if data != nil {
				var val float64
				if data.Value != nil {
					val = *data.Value
				} else if data.CalcValue != nil {
					val = *data.CalcValue
				}
				log.RealValue = strconv.FormatFloat(val, 'f', -1, 64)
				log.RealStatus = s.getBreakerCurrent(val, ratedCur, limitCur)
			}
		}
	case "p_hv_mw", "p_lv_mw":
		log.EquipmentProp = "TotW"
		log.SimulateValue = strconv.FormatFloat(itemDTO.Value*mRate, 'f', -1, 64)
	case "q_hv_mvar", "q_lv_mvar":
		log.EquipmentProp = "TotVar"
		log.SimulateValue = strconv.FormatFloat(itemDTO.Value*mRate, 'f', -1, 64)
	default:
		log.SimulateValue = strconv.FormatFloat(itemDTO.Value, 'f', -1, 64)
	}
}

// getBreakerVol 获取开关电压状态（委托包级函数）
func (s *lineBalanceService) getBreakerVol(value, upperLimit, lowerLimit float64) string {
	return getBreakerVol(value, upperLimit, lowerLimit)
}

// getBreakerCurrent 获取开关电流状态（委托包级函数）
func (s *lineBalanceService) getBreakerCurrent(value, ratedCur, limitCur float64) string {
	return getBreakerCurrent(value, ratedCur, limitCur)
}

// setCurrentI2Local 设置电流到本地缓存（模拟模式）
func (s *lineBalanceService) setCurrentI2Local(mrid string, currentI float32) {
	key := "t_dt_yc:" + mrid + ":Ia1"
	localCache.Store(key, currentI)
	recordMockKey(key)
}

// setCurrentU2Local 设置电压到本地缓存（模拟模式）
func (s *lineBalanceService) setCurrentU2Local(mrid string, currentU float32) {
	key := "t_dt_yc:" + mrid + ":Ua/Uab1"
	localCache.Store(key, currentU)
	recordMockKey(key)
}

// GetLineLastParam 查询馈线最新的主动平衡参数
func (s *lineBalanceService) GetLineLastParam(ctx context.Context, feederId string) (*api.LineBalanceParamVo, error) {
	paramVo := &api.LineBalanceParamVo{}

	if feederId == "" {
		return nil, fmt.Errorf("缺少请求参数feederId")
	}

	balanceManager, err := s.balanceManagerRepo.QueryLastManager(ctx, feederId)
	if err != nil {
		return nil, err
	}

	if balanceManager != nil && balanceManager.ManagerProcessStatus != enums.ManagerStatusCompleted {
		paramVo.BalanceDispatchType = balanceManager.BalanceDispatchType
		paramVo.ManageId = balanceManager.ID
	}

	queryLast := balanceManager == nil ||
		balanceManager.BalanceStatus == enums.BalanceStatusHasBalance ||
		balanceManager.ManagerProcessStatus == enums.ManagerStatusCompleted

	if balanceManager != nil && !queryLast {
		calTime := balanceManager.UpdateTime
		if calTime.IsZero() {
			calTime = balanceManager.CreateTime
		}

		if !calTime.IsZero() {
			timeInterval := int(time.Since(calTime).Minutes())

			needToClearManager := timeInterval >= 2 &&
				balanceManager.BalanceStatus == enums.BalanceStatusNoBalance &&
				balanceManager.ManagerProcessStatus == enums.ManagerStatusDataInit &&
				balanceManager.DataType != "MOCK"

			if needToClearManager {
				err := s.balanceManagerRepo.ClearBalanceManager(ctx, balanceManager.ID)
				if err != nil {
					return nil, err
				}
				queryLast = true
			} else if timeInterval >= 5 {
				queryLast = true
			}
		} else {
			queryLast = true
		}
	}

	if queryLast {
		return s.queryLastParam(ctx, feederId, paramVo)
	}

	return s.getHistoryLineParam(ctx, paramVo, balanceManager)
}

// GetHistoryLineParam 根据管理ID查询馈线历史主动平衡参数
// 方法作用：通过manageId查询历史的输入输出参数
// 必要性：用于获取已完成的平衡管理记录的输入输出数据
func (s *lineBalanceService) GetHistoryLineParam(ctx context.Context, manageId string) (*api.LineBalanceParamVo, error) {
	if manageId == "" {
		return nil, fmt.Errorf("管理ID不能为空")
	}

	// 查询BalanceManager记录
	balanceManager, err := s.balanceManagerRepo.GetByID(ctx, manageId)
	if err != nil {
		return nil, fmt.Errorf("查询管理记录失败: %w", err)
	}

	if balanceManager == nil {
		return nil, fmt.Errorf("未找到管理记录: %s", manageId)
	}

	paramVo := &api.LineBalanceParamVo{
		ManageId:            balanceManager.ID,
		BalanceDispatchType: balanceManager.BalanceDispatchType,
	}

	return s.getHistoryLineParam(ctx, paramVo, balanceManager)
}

func (s *lineBalanceService) queryLastParam(ctx context.Context, feederId string, paramVo *api.LineBalanceParamVo) (*api.LineBalanceParamVo, error) {
	paramVo.BalanceDispatchType = nil

	configs, err := s.balanceConfigRepo.ListByAreaIdAndType(ctx, feederId, enums.AreaTypeLine, enums.StatusRun)
	if err != nil {
		return nil, err
	}
	if len(configs) == 0 {
		return paramVo, nil
	}

	paramVo.AreaName = configs[0].AreaName

	identifies := make([]enums.IdentifyTypeEnum, 0)
	for _, config := range configs {
		if config.Identifier.Key != "" {
			identifies = append(identifies, config.Identifier)
		}
	}
	if len(identifies) == 0 {
		return paramVo, nil
	}

	lineBalanceParamVo, err := s.lineBalanceTask.TaskCalcLine(ctx, feederId, false)
	if err != nil {
		return nil, err
	}
	if lineBalanceParamVo == nil {
		return paramVo, nil
	}

	if lineBalanceParamVo.ManageId == "" {
		return s.handleBalanceLineParam(ctx, feederId, configs, lineBalanceParamVo, paramVo)
	}

	return lineBalanceParamVo, nil
}

func (s *lineBalanceService) handleBalanceLineParam(ctx context.Context, feederId string, configs []*api.BalanceConfig, lineBalanceParamVo *api.LineBalanceParamVo, paramVo *api.LineBalanceParamVo) (*api.LineBalanceParamVo, error) {
	now := time.Now()
	inputList := lineBalanceParamVo.Inputs

	if inputList == nil {
		inputList = s.regetInput(ctx, configs, now, feederId)
	}

	keyMap := make(map[string]*api.BalanceConfig)
	for i := range configs {
		keyMap[configs[i].Identifier.Key] = configs[i]
	}

	var counts float32 = 0
	for i := range inputList {
		config, exists := keyMap[inputList[i].Identifier.Key]
		if exists {
			inputList[i].PriorityLevel = config.PriorityLevel
			inputList[i].LimitCondition = config.LimitCondition
			inputList[i].LimitValue = config.LimitValue
			inputList[i].LimitUnit = config.LimitUnit
		}
		counts += inputList[i].ControlValue
	}

	sort.Slice(inputList, func(i, j int) bool {
		return inputList[i].PriorityLevel.Code < inputList[j].PriorityLevel.Code
	})

	paramVo.Inputs = inputList
	paramVo.Counts = counts

	zoneInfos, err := s.iYfkAdapterService.GetControlZoneByLine(ctx, s.tokenId, feederId)
	if err != nil {
		return paramVo, nil
	}

	outputs := make([]*api.BalanceOutput, 0)
	for _, zoneInfo := range zoneInfos {
		output := &api.BalanceOutput{
			AreaID:          feederId,
			ControlAreaID:   zoneInfo.Mrid,
			ControlAreaName: zoneInfo.Name,
			TargetValue:     0,
			RealValue:       0,
		}

		// 获取可调能力数据
		rangeData, err := s.iYfkAdapterService.GetRangeData(ctx, s.tokenId, feederId, zoneInfo.Mrid)
		if err == nil && rangeData != nil {
			var rangeVO *api.RangeVO
			if s.onlyStorageEnable() {
				rangeVO = api.RangeVOFromStorage(rangeData)
			} else {
				rangeVO = api.RangeVOFromAll(rangeData)
			}
			output.UpValue = float32(rangeVO.UpValue)
			output.DownValue = float32(rangeVO.DownValue)
		}

		outputs = append(outputs, output)
	}
	paramVo.Outputs = outputs

	return paramVo, nil
}

func (s *lineBalanceService) regetInput(ctx context.Context, configs []*api.BalanceConfig, now time.Time, feederId string) []*api.BalanceInput {
	inputList := make([]*api.BalanceInput, 0)

	for _, config := range configs {
		if config.Identifier.Key == "" {
			continue
		}

		input := &api.BalanceInput{
			AreaID:     config.ID,
			Identifier: config.Identifier,
		}

		balanceDto := &api.BalanceDto{
			AreaType:     enums.AreaTypeLine,
			AllotType:    config.Allot,
			Now:          &now,
			IdentifyType: config.Identifier,
		}

		lineBalanceManageReq := api.LineBalanceManageReq{
			Now:        now,
			BalanceDto: balanceDto,
			LineId:     feederId,
		}

		var calculateResponse *api.CalculateResponse

		switch config.Identifier {
		case enums.IdentifyVoltageQualified:
			calculateResponse = s.calcLineVoltagePassPercentage(ctx, config, lineBalanceManageReq)
			if calculateResponse != nil {
				input.RealValue = float32(calculateResponse.Value)
			}
		case enums.IdentifyLineNotOverload:
			calculateResponse = s.calcLineNotOverLoaded(ctx, config, lineBalanceManageReq)
			if calculateResponse != nil {
				input.RealValue = float32(calculateResponse.Value)
			}
		case enums.IdentifyExchangePower:
			calculateResponse = s.calcLineExchangePower(ctx, config, lineBalanceManageReq)
			if calculateResponse != nil {
				input.RealValue = float32(calculateResponse.Value)
			}
		}

		if input.RealValue == 0 {
			input.ControlValue = 0
		} else {
			expression := fmt.Sprintf("%f %s %f", input.RealValue, config.LimitCondition.Symbol(), config.LimitValue)
			if utils.ExpressionBoolEval(expression) {
				input.ControlValue = 0
			} else {
				if calculateResponse != nil {
					p := s.calcLineExchangePowerP(ctx, lineBalanceManageReq, calculateResponse)
					input.ControlValue = float32(math.Round(float64(p)))
				}
			}
		}

		inputList = append(inputList, input)
	}

	return inputList
}

// calcLineVoltagePassPercentage 计算线路电压合格率
// 方法作用：计算馈线下各开关设备的电压合格率
// 必要性：用于电压合格调节的判断依据
func (s *lineBalanceService) calcLineVoltagePassPercentage(ctx context.Context, balanceConfig *api.BalanceConfig, req api.LineBalanceManageReq) *api.CalculateResponse {
	lineId := req.LineId
	now := req.Now

	response := api.NewCalculateResponse()
	response.Type = enums.IdentifyVoltageQualified
	response.BalanceConfig = balanceConfig

	// 1. 获取馈线信息
	feeders, err := s.baseFeederService.ListByMridList(ctx, &feeder.FeederQueryDTO{MridSet: []string{lineId}})
	if err != nil || len(feeders) == 0 {
		response.ToNext = true
		response.Reason = "馈线信息为空"
		return response
	}
	req.LineInfo = feeders[0]

	// 2. 获取计算参数
	calculateParam := req.CalculateVoltagePassRateParam
	if calculateParam == nil {
		defaultParam := api.DefaultCalculateVoltagePassRateParam()
		req.CalculateVoltagePassRateParam = &defaultParam
		calculateParam = req.CalculateVoltagePassRateParam
	}
	if calculateParam.CalculateIntervalSeconds <= 0 {
		calculateParam.IsCurrentDayPoint = true
	}

	// 3. 获取馈线下的开关设备
	switchEquipmentVOs, err := s.iYfkAdapterService.ListSwitch(ctx, lineId)
	if err != nil || len(switchEquipmentVOs) == 0 {
		response.ToNext = true
		response.Reason = "馈线下开关的智能终端为空"
		return response
	}

	// 4. 构建开关设备映射
	mrid2Switch := make(map[string]*api.SwitchEquipmentVO)
	for _, vo := range switchEquipmentVOs {
		if vo.FirstMrid != "" {
			mrid2Switch[vo.FirstMrid] = vo
		}
	}

	// 5. 计算数据起始时间（过去24小时）
	dataStart := now.Add(-24 * time.Hour)

	// 6. 获取开关终端ID列表
	terminalOfSwitchIds := make([]string, 0, len(mrid2Switch))
	for mrid := range mrid2Switch {
		terminalOfSwitchIds = append(terminalOfSwitchIds, mrid)
	}

	if len(terminalOfSwitchIds) == 0 {
		response.ToNext = true
		response.Reason = fmt.Sprintf("馈线id:【%s】,对应开关终端为空", lineId)
		return response
	}

	// 7. 查询历史电压数据
	voltagePropertyName := GetQueryVoltageProp()
	mrid2VoltageHistoryYc, err := s.iYfkAdapterService.ListHistoryYc(ctx, terminalOfSwitchIds, voltagePropertyName,
		dataStart.Format(time.RFC3339), now.Format(time.RFC3339))
	if err != nil || len(mrid2VoltageHistoryYc) == 0 {
		response.ToNext = true
		response.Reason = fmt.Sprintf("馈线id:【%s】,未获取到电压的量测点历史数据", lineId)
		return response
	}

	// 8. 计算电压合格率
	notPassSwitchEquipmentStatusList := make([]*api.SwitchEquipmentStatusVO, 0)
	passSwitchEquipmentStatusList := make([]*api.SwitchEquipmentStatusVO, 0)
	qualifiedVoltagePassPercentageList := make([]float32, 0)
	currentLinePass := true

	for _, historyYcVo := range mrid2VoltageHistoryYc {
		firstMrid := historyYcVo.Mrid
		total := historyYcVo.Total

		if total == 0 {
			continue
		}

		data := historyYcVo.Data
		// TODO: 按时间排序

		vo, exists := mrid2Switch[firstMrid]
		if !exists {
			continue
		}

		// 额定电压
		ratedVoltage := float32(vo.RatedVoltage)
		if ratedVoltage == 0 {
			continue
		}

		// 电压上下限（默认93%~107%）
		upperLimitU := float64(ratedVoltage) * calculateParam.OverVoltageRate
		lowLimitU := float64(ratedVoltage) * calculateParam.LowVoltageRate

		// 添加当前电压值
		currentU := s.queryCurrentU(vo.FirstMrid)
		total = total + 1
		data = append(data, api.HistoryRecordData{Value: float64(currentU)})

		// 计算合格率
		passNum := 0
		for _, record := range data {
			value := record.Value
			if value == 0 {
				total--
				continue
			}
			if value >= lowLimitU && value <= upperLimitU {
				passNum++
			}
		}

		var voltagePassPercentage float32
		if total == 0 {
			voltagePassPercentage = 100.0
		} else {
			voltagePassPercentage = 100 * float32(passNum) / float32(total)
		}

		// 构建开关设备状态
		switchEquipmentStatusVO := api.SwitchEquipmentStatusVO{
			FirstMrid:          vo.FirstMrid,
			FirstEquipmentName: vo.Name,
			RatedVoltage:       float64(ratedVoltage),
			CurrentValue:       float64(voltagePassPercentage),
			CurrentU:           float64(currentU),
			CurrentI:           float64(s.queryCurrentI(vo.FirstMrid)),
			CurrentP1:          float64(s.queryCurrentP(vo.FirstMrid)),
			IdentifyType:       balanceConfig.Identifier,
		}

		// 判断是否合格
		expression := fmt.Sprintf("%f %s %f", voltagePassPercentage, balanceConfig.LimitCondition.Symbol(), balanceConfig.LimitValue)
		if utils.ExpressionBoolEval(expression) {
			qualifiedVoltagePassPercentageList = append(qualifiedVoltagePassPercentageList, voltagePassPercentage)
			passSwitchEquipmentStatusList = append(passSwitchEquipmentStatusList, &switchEquipmentStatusVO)
		} else {
			notPassSwitchEquipmentStatusList = append(notPassSwitchEquipmentStatusList, &switchEquipmentStatusVO)
			currentLinePass = false
		}
	}

	response.PassFlag = currentLinePass
	if currentLinePass {
		response.P = 0
		response.ToNext = true
	}
	response.Now = now

	// 设置返回值
	if len(notPassSwitchEquipmentStatusList) == 0 {
		// 全部合格，取平均值
		var sum float32 = 0
		for _, v := range qualifiedVoltagePassPercentageList {
			sum += v
		}
		average := float64(sum / float32(len(qualifiedVoltagePassPercentageList)))
		response.Value = average
		response.SwitchEquipmentStatusList = passSwitchEquipmentStatusList
	} else {
		// 有不合格，取最不正常的（最小值）
		minValue := notPassSwitchEquipmentStatusList[0].CurrentValue
		for _, vo := range notPassSwitchEquipmentStatusList {
			if vo.CurrentValue < minValue {
				minValue = vo.CurrentValue
			}
		}
		response.Value = minValue
		response.SwitchEquipmentStatusList = notPassSwitchEquipmentStatusList
	}

	response.LineBalanceManageReq = &req
	return response
}

// getSwitchFromPointKey 从测点key获取开关ID
// 例如：PD_0111_ad1a6ba6-fb27-4189-b623-025e4103b2d9:Ua/Uab1 -> PD_0111_ad1a6ba6-fb27-4189-b623-025e4103b2d9
// 方法作用：从测点key中解析出开关设备ID
// 必要性：历史数据查询返回的key包含测点类型，需要提取设备ID
func (s *lineBalanceService) getSwitchFromPointKey(pointKey string) string {
	if pointKey == "" {
		return ""
	}
	// 从后往前查找冒号位置
	for i := len(pointKey) - 1; i > 0; i-- {
		if pointKey[i] == ':' {
			return pointKey[:i]
		}
	}
	return ""
}

// queryCurrentU 查询当前电压（线电压）
// 方法作用：从Redis获取开关设备的当前电压值
// 必要性：用于电压合格率计算时补充当前实时电压数据
func (s *lineBalanceService) queryCurrentU(mrid string) float32 {
	prop := GetQueryVoltageProp()
	return s.queryCurrentValue(mrid, prop)
}

// queryCurrentI 查询当前电流（相电流）
// 方法作用：从Redis获取开关设备的当前电流值
// 必要性：用于计算负载率等场景
func (s *lineBalanceService) queryCurrentI(mrid string) float32 {
	prop := GetQueryElectricityProp()
	return s.queryCurrentValue(mrid, prop)
}

// queryCurrentP 查询当前功率（有功功率）
// 方法作用：从Redis获取开关设备的当前有功功率值
// 必要性：用于计算交换功率等场景
func (s *lineBalanceService) queryCurrentP(mrid string) float32 {
	prop := "P"
	return s.queryCurrentValue(mrid, prop)
}

// queryCurrentValue 通用查询当前值（电压/电流/功率）
// 方法作用：从Redis或本地缓存获取实时数据
// 必要性：统一处理模拟模式和Redis查询逻辑
func (s *lineBalanceService) queryCurrentValue(mrid, prop string) float32 {
	key := "t_dt_yc:" + mrid + ":" + prop

	// 1. 检查是否处于模拟模式
	if s.isMockMode() {
		if val, exists := localCache.Load(key); exists && val != nil {
			if f, err := strconv.ParseFloat(fmt.Sprintf("%v", val), 64); err == nil {
				return float32(f)
			}
		}
	}

	// 2. 从Redis获取实时数据
	if s.redisClient == nil || s.redisClient.Client == nil {
		return 0.0
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	val, err := s.redisClient.Client.HGet(ctx, key, "value").Result()
	if err != nil || val == "" {
		return 0.0
	}

	// 3. 解析并返回值
	if f, err := strconv.ParseFloat(val, 64); err == nil {
		return float32(f)
	}

	return 0.0
}

// calcLineNotOverLoaded 计算线路是否重过载
// 方法作用：计算馈线下开关设备的负载率，判断是否持续重过载
// 必要性：用于线路重过载调节的判断依据
func (s *lineBalanceService) calcLineNotOverLoaded(ctx context.Context, balanceConfig *api.BalanceConfig, req api.LineBalanceManageReq) *api.CalculateResponse {
	response := api.NewCalculateResponse()
	response.Type = enums.IdentifyLineNotOverload
	response.BalanceConfig = balanceConfig

	lineId := req.LineId
	now := req.Now

	// 1. 获取馈线下的开关设备
	switchEquipmentList, err := s.iYfkAdapterService.ListSwitch(ctx, lineId)
	if err != nil || len(switchEquipmentList) == 0 {
		response.ToNext = true
		response.Reason = "馈线下开关的智能终端为空"
		return response
	}

	// 2. 构建开关设备映射
	mrid2Switch := make(map[string]*api.SwitchEquipmentVO)
	for _, vo := range switchEquipmentList {
		if vo.FirstMrid != "" {
			mrid2Switch[vo.FirstMrid] = vo
		}
	}
	switchIds := make([]string, 0, len(mrid2Switch))
	for mrid := range mrid2Switch {
		switchIds = append(switchIds, mrid)
	}

	// 3. 计算负载率
	var IaRatioList []float32
	var overLoadSwitchs []*api.SwitchEquipmentStatusVO
	var notOverLoadButHasValueSwitchs []*api.SwitchEquipmentStatusVO
	switchIdsUse80 := make(map[string]bool)

	// 先使用当前电流判断
	for _, switchMrid := range switchIds {
		currentIa := s.queryCurrentI(switchMrid)
		switchEquipmentVO := mrid2Switch[switchMrid]
		ratedCurrent := switchEquipmentVO.RatedVoltage // 注意：这里应该使用额定电流字段

		if ratedCurrent == 0 {
			continue
		}

		// 过滤掉当前电流等于0的开关
		if currentIa == 0 {
			continue
		}

		// 计算最新负载率
		IaRatioNewest := currentIa / ratedCurrent * 100
		IaRatioList = append(IaRatioList, IaRatioNewest)

		if IaRatioNewest >= 100.0 {
			// 重过载
			switchEquipmentStatusVO := s.fromSwitchEquipmentVO(switchEquipmentVO)
			switchEquipmentStatusVO.CurrentValue = float64(IaRatioNewest)
			switchEquipmentStatusVO.IdentifyType = response.Type
			overLoadSwitchs = append(overLoadSwitchs, &switchEquipmentStatusVO)
		} else {
			switchIdsUse80[switchMrid] = true
		}
	}

	// 4. 查询历史数据（过去2小时）
	minuteIntervalUnit := 5
	calcOverLoadedMinutes := 120 // 2小时
	currentIntervalNow := s.getIntervalDataTime(now, minuteIntervalUnit)
	twoHoursBefore := currentIntervalNow.Add(-time.Duration(calcOverLoadedMinutes) * time.Minute)

	switchIdsUse80List := make([]string, 0, len(switchIdsUse80))
	for id := range switchIdsUse80 {
		switchIdsUse80List = append(switchIdsUse80List, id)
	}

	electricityPropertyName := GetQueryElectricityProp()
	mrid2IHistoryYc, _ := s.iYfkAdapterService.ListHistoryYc(ctx, switchIdsUse80List, electricityPropertyName,
		twoHoursBefore.Format(time.RFC3339), now.Format(time.RFC3339))

	// 5. 处理历史数据，判断持续过载
	I_time_table := s.toTimeTable(mrid2IHistoryYc, minuteIntervalUnit)

	response.SwitchEquipmentStatusList = overLoadSwitchs

	for pointKey, historyPoint := range I_time_table {
		switchMrid := s.getSwitchFromPointKey(pointKey)
		if len(historyPoint) == 0 {
			continue
		}

		// 合并历史点和当前点
		value := append(historyPoint, api.HistoryRecordData{
			Time:  now.Unix(),
			Value: float64(s.queryCurrentI(switchMrid)),
		})

		over80Num := 0
		isOverload := false
		switchEquipmentVO := mrid2Switch[switchMrid]
		ratedCurrent := switchEquipmentVO.RatedVoltage // 应该使用额定电流
		if ratedCurrent == 0 {
			continue
		}

		for _, vo := range value {
			ratio := float32(math.Abs(vo.Value)) / ratedCurrent * 100
			expression := fmt.Sprintf("%f %s %f", ratio, balanceConfig.LimitCondition.Symbol(), balanceConfig.LimitValue)

			if !utils.ExpressionBoolEval(expression) {
				over80Num++
			} else {
				over80Num = 0
			}
		}

		if over80Num == len(value) {
			isOverload = true
			response.Reason = "过载持续两个小时"
		}

		IaRatioNewest := float32(value[len(value)-1].Value) / ratedCurrent * 100

		if isOverload {
			switchEquipmentStatusVO := s.fromSwitchEquipmentVO(switchEquipmentVO)
			switchEquipmentStatusVO.CurrentValue = float64(IaRatioNewest)
			switchEquipmentStatusVO.IdentifyType = response.Type
			overLoadSwitchs = append(overLoadSwitchs, &switchEquipmentStatusVO)
		} else {
			switchEquipmentStatusVO := s.fromSwitchEquipmentVO(switchEquipmentVO)
			switchEquipmentStatusVO.CurrentValue = float64(IaRatioNewest)
			switchEquipmentStatusVO.IdentifyType = response.Type
			notOverLoadButHasValueSwitchs = append(notOverLoadButHasValueSwitchs, &switchEquipmentStatusVO)
		}
	}

	// 6. 设置响应结果
	if len(overLoadSwitchs) == 0 {
		// 没有重过载，取最大负载率
		maxRatio := float32(0)
		for _, ratio := range IaRatioList {
			if ratio > maxRatio {
				maxRatio = ratio
			}
		}
		response.Value = float64(maxRatio)
		response.ToNext = true
		response.PassFlag = true
		response.Reason = "当前线路不重过载"

		// 如果没有历史数据，需要加入最新值
		if len(notOverLoadButHasValueSwitchs) == 0 {
			chosenSwitchId := ""
			IaRatioTemp := float32(0)
			for _, switchId := range switchIds {
				switchEquipmentVO := mrid2Switch[switchId]
				switchEquipmentStatusVO := s.fromSwitchEquipmentVO(switchEquipmentVO)
				ratedCurrent := switchEquipmentVO.RatedVoltage
				if ratedCurrent == 0 {
					ratedCurrent = 12 // 默认值
				}
				IaRatioNewestP := 100 * s.queryCurrentI(switchId) / ratedCurrent
				if IaRatioNewestP > IaRatioTemp {
					IaRatioTemp = IaRatioNewestP
					chosenSwitchId = switchId
				}
				switchEquipmentStatusVO.CurrentValue = float64(IaRatioNewestP)
				switchEquipmentStatusVO.IdentifyType = response.Type
				notOverLoadButHasValueSwitchs = append(notOverLoadButHasValueSwitchs, &switchEquipmentStatusVO)
			}
			currentP := s.queryCurrentP(chosenSwitchId)
			if currentP >= 0 {
				response.Value = math.Abs(response.Value)
			} else {
				response.Value = -math.Abs(response.Value)
			}
		}
		response.SwitchEquipmentStatusList = notOverLoadButHasValueSwitchs
	} else {
		// 有重过载，取最大负载率
		maxRatio := float64(0)
		for _, vo := range overLoadSwitchs {
			if vo.CurrentValue > maxRatio {
				maxRatio = vo.CurrentValue
			}
		}
		response.Value = maxRatio
		response.ToNext = false
		response.PassFlag = false
	}

	return response
}

// fromSwitchEquipmentVO 从SwitchEquipmentVO创建SwitchEquipmentStatusVO
func (s *lineBalanceService) fromSwitchEquipmentVO(vo *api.SwitchEquipmentVO) api.SwitchEquipmentStatusVO {
	return api.SwitchEquipmentStatusVO{
		FirstMrid:    vo.FirstMrid,
		RatedVoltage: float64(vo.RatedVoltage),
	}
}

// getIntervalDataTime 获取规整后的时间点（按5分钟间隔）
func (s *lineBalanceService) getIntervalDataTime(t time.Time, interval int) time.Time {
	minute := t.Minute()
	intervalMinute := (minute / interval) * interval
	return time.Date(t.Year(), t.Month(), t.Day(), t.Hour(), intervalMinute, 0, 0, t.Location())
}

// toTimeTable 将历史数据转换为时间表
func (s *lineBalanceService) toTimeTable(historyYcList []*api.HistoryYcVo, interval int) map[string][]api.HistoryRecordData {
	result := make(map[string][]api.HistoryRecordData)
	for _, historyYc := range historyYcList {
		if historyYc != nil {
			result[historyYc.Mrid] = historyYc.Data
		}
	}
	return result
}

// calcLineExchangePower 计算线路交换功率
// 方法作用：计算馈线的交换功率变化率，判断是否需要进行功率调节
// 必要性：用于交换功率调节的判断依据
func (s *lineBalanceService) calcLineExchangePower(ctx context.Context, balanceConfig *api.BalanceConfig, req api.LineBalanceManageReq) *api.CalculateResponse {
	response := api.NewCalculateResponse()
	response.Type = balanceConfig.Identifier
	response.BalanceConfig = balanceConfig
	response.LineBalanceManageReq = &req
	response.Now = req.Now

	lineId := req.LineId

	// 查询馈线的额定分配功率
	ratedPower := balanceConfig.OtherInfo
	if ratedPower == "" {
		ratedPower = "100" // 默认100kW
	}

	// 查询最新交换功率
	powerInfo, err := s.iYfkAdapterService.GetStatisticData(ctx, "", lineId, "")
	if err != nil || powerInfo == nil {
		response.Value = 0
		response.ToNext = true
		response.Reason = "馈线下当前实时交换功率为空" + lineId
		return response
	}

	nowPower := powerInfo.TransformerPac
	if nowPower == 0 {
		response.Value = 0
		response.ToNext = true
		response.Reason = "馈线下当前实时交换功率为空" + lineId
		return response
	}

	// 查询上一时刻功率（过去24小时的历史数据）
	startTime := req.Now.Add(-24 * time.Hour).Format(time.RFC3339)
	endTime := req.Now.Format(time.RFC3339)
	historyRecordDataList, err := s.iYfkAdapterService.ListHistoryYc(ctx, []string{lineId}, "transformerPac", startTime, endTime)
	if err != nil || len(historyRecordDataList) == 0 {
		response.ToNext = true
		response.Value = 0
		response.Reason = fmt.Sprintf("馈线id:【%s】,交换功率历史数据为空", lineId)
		return response
	}

	// 获取历史数据中的第一个值
	var lastPower float64
	for _, historyYc := range historyRecordDataList {
		if len(historyYc.Data) > 0 {
			lastPower = historyYc.Data[0].Value
			break
		}
	}
	if lastPower == 0 {
		response.ToNext = true
		response.Value = 0
		response.Reason = "馈线下前一时刻交换功率为空" + lineId
		return response
	}

	// 实际值 = （Pnow - Plast）/ Pz * 100 (此时刻交换功率-上一时刻交换功率)/这条馈线分配的交换功率
	ratedPowerFloat, _ := strconv.ParseFloat(ratedPower, 64)
	if ratedPowerFloat == 0 {
		ratedPowerFloat = 100
	}

	realValue := (nowPower - lastPower) / ratedPowerFloat * 100
	response.Value = math.Abs(realValue)

	expression := fmt.Sprintf("%f %s %f", math.Abs(realValue), balanceConfig.LimitCondition.Symbol(), balanceConfig.LimitValue)
	flag := utils.ExpressionBoolEval(expression)

	// 满足条件，不需要进入计算
	if flag {
		response.PassFlag = true
		response.ToNext = true
		response.Reason = "交换功率平滑不满足条件，不进行计算" + lineId
		response.P = 0
	}

	return response
}

// calcLineExchangePowerP 计算交换功率调节量 P
// 方法作用：根据当前交换功率与目标值的偏差，计算需要调节的功率值
// 必要性：用于确定馈线主动平衡的具体调节量
// 计算公式：ΔP = (Pnow - Plast) - Pz * LimitValue% 或根据当前值与限制值的偏差计算
func (s *lineBalanceService) calcLineExchangePowerP(ctx context.Context, req api.LineBalanceManageReq, response *api.CalculateResponse) float64 {
	balanceConfig := response.BalanceConfig
	if balanceConfig == nil {
		return 0
	}

	// 查询馈线的额定分配功率
	ratedPower := balanceConfig.OtherInfo
	if ratedPower == "" {
		ratedPower = "100" // 默认100kW
	}

	ratedPowerFloat, _ := strconv.ParseFloat(ratedPower, 64)
	if ratedPowerFloat == 0 {
		ratedPowerFloat = 100
	}

	// 获取当前计算值
	value := response.Value

	// 计算调节功率
	// (value > 0 ? value - limitValue : value + limitValue) * ratedPower / 100
	var adjustPower float64
	if value > 0 {
		adjustPower = (value - float64(balanceConfig.LimitValue)) * ratedPowerFloat / 100
	} else {
		adjustPower = (value + float64(balanceConfig.LimitValue)) * ratedPowerFloat / 100
	}

	// 保留2位小数
	p := math.Round(adjustPower*100) / 100

	if p == 0 {
		response.PassFlag = true
		response.ToNext = true
	}
	response.P = p

	return p
}

// getHistoryLineParam 查询历史线路参数
// 方法作用：根据BalanceManager查询历史的输入输出参数
// 必要性：用于获取已完成的平衡管理记录的输入输出数据
func (s *lineBalanceService) getHistoryLineParam(ctx context.Context, paramVo *api.LineBalanceParamVo, balanceManager *api.BalanceManager) (*api.LineBalanceParamVo, error) {
	// 1. 查询输入参数
	inputList, err := s.balanceInputRepo.ListByControlManageId(ctx, balanceManager.ID)
	if err != nil {
		return paramVo, err
	}

	// 计算调节命令值总和
	var counts float32 = 0
	for _, input := range inputList {
		if input.ControlValue != 0 {
			counts += input.ControlValue
		}
	}

	// 按优先级排序
	sort.Slice(inputList, func(i, j int) bool {
		return inputList[i].PriorityLevel.Code < inputList[j].PriorityLevel.Code
	})

	paramVo.Inputs = inputList
	paramVo.Counts = counts

	// 2. 查询输出参数
	outputList, err := s.balanceOutputRepo.ListByControlManageId(ctx, balanceManager.ID)
	if err != nil {
		return paramVo, err
	}
	paramVo.Outputs = outputList

	// 3. 如果管理状态为已完成，生成结论
	if balanceManager.ManagerProcessStatus == enums.ManagerStatusCompleted {
		for _, input := range inputList {
			if input.ControlValue != 0 && !isZero(input.ControlValue, 2) {
				conclusion := ""
				if input.Identifier == enums.IdentifyLineNotOverload {
					if input.RealValue != 0 && input.AfterBalanceValue != 0 {
						conclusion = fmt.Sprintf("线路%s在调节前负载率为%.2f%%，调节后负载率为%.2f%%",
							balanceManager.FeederName,
							math.Abs(float64(input.RealValue)),
							math.Abs(float64(input.AfterBalanceValue)))
					}
				}
				paramVo.Conclusion = conclusion
			}
		}
	}

	return paramVo, nil
}

// onlyStorageEnable 是否仅启用储能
// 方法作用：判断是否仅使用储能设备进行主动平衡
// 必要性：根据配置决定可调能力的计算范围（仅储能或全部设备）
func (s *lineBalanceService) onlyStorageEnable() bool {
	return GetOnlyStorageEnable()
}

// SendLbYkCmd 馈线平衡调控命令下发
// 方法作用：根据管理ID下发馈线平衡调控命令
// 必要性：支持手动下发馈线平衡调控命令
func (s *lineBalanceService) SendLbYkCmd(ctx context.Context, param *api.LbYkCmdParamVO) (bool, error) {
	// 1. 参数校验
	if param.LineId == "" {
		return false, fmt.Errorf("馈线ID不能为空")
	}
	if param.ManageId == "" {
		return false, fmt.Errorf("管理ID不能为空")
	}
	if len(param.ControlList) == 0 {
		return false, fmt.Errorf("控制列表不能为空")
	}

	// 2. 查询该馈线和管理ID关联的控制日志
	logs, err := s.balanceControlLogRepo.ListByFeederIdAndManageId(ctx, param.LineId, param.ManageId)
	if err != nil {
		return false, fmt.Errorf("查询控制日志失败: %w", err)
	}

	// 构建台区ID到控制日志的映射
	logMap := make(map[string]*api.BalanceControlLog)
	for _, log := range logs {
		if log.AreaID != "" {
			logMap[log.AreaID] = log
		}
	}

	// 3. 遍历控制列表，下发命令
	toUpdate := make([]*api.BalanceControlLog, 0)
	for _, zoneCmd := range param.ControlList {
		if zoneCmd == nil {
			continue
		}

		// 查找对应的控制日志
		controlLog, exists := logMap[zoneCmd.ZoneId]
		if !exists {
			log.Printf("台区：%s找不到控制记录", zoneCmd.ZoneId)
			continue
		}

		// 检查是否已下发
		if controlLog.HasSendYkCmd {
			log.Printf("台区：%s已经下发过一次yk指令", zoneCmd.ZoneId)
			continue
		}

		// 检查控制值是否为0
		if zoneCmd.Value == 0 || isZero(zoneCmd.Value, 2) {
			log.Printf("台区：%s控制指令为0", zoneCmd.ZoneId)
			continue
		}

		// 设置发送信息
		now := time.Now()
		controlLog.SendTime = &now
		controlLog.HasSendYkCmd = true
		controlLog.ManualSendValue = zoneCmd.Value

		// 计算下发值：manualSendValue + realValue
		sendValue := controlLog.ManualSendValue + controlLog.RealValue
		sendValueStr := fmt.Sprintf("%.2f", sendValue)

		log.Printf("对台区的scu：【%s】发送指令，类型：储能,下发平衡值：%s,调节指令：%s",
			controlLog.ControlID, sendValueStr, controlLog.ID)

		// 馈线手动下发受线路开关控制（与台区自动/手动开关均无关）
		if GetLineAutoSendYk() {
			// 4. 发送控制命令（暂时只有储能下发）
			err := s.iYfkAdapterService.SendSetParamCmd(
				ctx,
				controlLog.ControlID,
				"@@DISPATCH@@",
				"",                  // tokenId
				"TotW_Set_StorageD", // propertyName
				sendValueStr,        // value
				1,                   // execType
				controlLog.ID,       // execId
			)
			if err != nil {
				log.Printf("下发控制命令失败: %v", err)
				continue
			}
		}

		toUpdate = append(toUpdate, controlLog)
	}

	// 5. 批量更新控制日志
	if len(toUpdate) > 0 {
		err = s.balanceControlLogRepo.SaveOrUpdateBatch(ctx, toUpdate)
		if err != nil {
			return false, fmt.Errorf("更新控制日志失败: %w", err)
		}
	}

	return true, nil
}

// ClearMockData 清除模拟数据
// 方法作用：清除数据库中 MOCK 类型的模拟数据及相关联表数据
// 必要性：用于手动清理模拟调试残留的数据
func (s *lineBalanceService) ClearMockData(ctx context.Context, vo *api.ClearMockDataVO) (bool, error) {
	if len(vo.FeederIds) == 0 && !vo.ClearAllWhenFeederIdsEmpty {
		return false, nil
	}

	// 1. 查询 MOCK 类型的 BalanceManager
	conditions := map[string]interface{}{"data_type": "MOCK"}
	managerList, err := s.balanceManagerRepo.List(ctx, conditions)
	if err != nil {
		return false, fmt.Errorf("查询模拟管理记录失败: %w", err)
	}
	if len(managerList) == 0 {
		return true, nil
	}

	// 按 feederIds 过滤
	var filteredManagers []*api.BalanceManager
	if len(vo.FeederIds) > 0 {
		feederIdSet := make(map[string]bool)
		for _, id := range vo.FeederIds {
			feederIdSet[id] = true
		}
		for _, m := range managerList {
			if feederIdSet[m.FeederID] {
				filteredManagers = append(filteredManagers, m)
			}
		}
	} else {
		filteredManagers = managerList
	}

	if len(filteredManagers) == 0 {
		return true, nil
	}

	// 提取管理ID列表
	managerIds := make([]string, 0, len(filteredManagers))
	for _, m := range filteredManagers {
		managerIds = append(managerIds, m.ID)
	}

	// 2. 删除 BalanceManager
	for _, m := range filteredManagers {
		if err := s.balanceManagerRepo.Delete(ctx, m.ID); err != nil {
			log.Printf("删除管理记录失败: %v", err)
		}
	}

	// 3. 删除 SwitchEquipmentStatus
	for _, manageId := range managerIds {
		if err := s.switchEquipmentStatusRepo.DeleteByManageId(ctx, manageId); err != nil {
			log.Printf("删除开关状态失败: %v", err)
		}
	}

	// 4. 删除 BalanceInput
	if err := s.balanceInputRepo.DeleteByManageIds(ctx, managerIds); err != nil {
		log.Printf("删除输入记录失败: %v", err)
	}

	// 5. 删除 BalanceOutput
	if err := s.balanceOutputRepo.DeleteByManageIds(ctx, managerIds); err != nil {
		log.Printf("删除输出记录失败: %v", err)
	}

	// 6. 删除 BalanceControlLog
	if err := s.balanceControlLogRepo.DeleteByManageIds(ctx, managerIds); err != nil {
		log.Printf("删除控制日志失败: %v", err)
	}

	// 7. 清理内存缓存
	//if task, ok := s.lineBalanceTask.(*SensitivityLineBalanceTask); ok {
	//	task.ClearMock()
	//}
	//localCache.Range(func(key, value interface{}) bool {
	//	localCache.Delete(key)
	//	return true
	//})
	//threadLocalMockTag.Store("mock", false)
	//threadLocalMockTag.Delete("mockId")
	//threadLocalMockTag.Delete("currentLine")
	//threadLocalMockKeys.Range(func(key, value interface{}) bool {
	//	threadLocalMockKeys.Delete(key)
	//	return true
	//})

	log.Printf("模拟数据已清除，管理记录数量: %d", len(filteredManagers))
	return true, nil
}
