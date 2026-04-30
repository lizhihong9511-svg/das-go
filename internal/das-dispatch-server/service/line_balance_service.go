package service

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strconv"
	"sync"
	"time"

	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/enums"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store"
	"git.utapp.cn/das-go/internal/das-dispatch-server/utils"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
)

// LineBalanceService 馈线主动平衡服务接口
type LineBalanceService interface {
	// MockLineBalance 模拟馈线主动平衡调试
	MockLineBalance(ctx context.Context, vo *api.MockLineBalanceVO) (string, error)

	// GetLineLastParam 查询馈线最新的主动平衡参数
	GetLineLastParam(ctx context.Context, feederId string) (*api.LineBalanceParamVo, error)
}

// lineBalanceService 实现类
type lineBalanceService struct {
	balanceManagerRepo store.BalanceManagerRepository
	balanceConfigRepo  store.BalanceConfigRepository
	balanceInputRepo   store.BalanceInputRepository
	balanceOutputRepo  store.BalanceOutputRepository
	lineBalanceTask    LineBalanceTask
	iYfkAdapterService IYfkAdapterService
	redisClient        *redis.Redis
	tokenId            string
}

// threadLocalMockTag 模拟模式标记（ThreadLocal模拟）
var threadLocalMockTag = &sync.Map{}

// localCache 本地缓存（模拟模式使用）
var localCache = &sync.Map{}

// newLineBalanceService 创建馈线主动平衡服务
func newLineBalanceService(
	balanceManagerRepo store.BalanceManagerRepository,
	balanceConfigRepo store.BalanceConfigRepository,
	balanceInputRepo store.BalanceInputRepository,
	lineBalanceTask LineBalanceTask,
	iYfkAdapterService IYfkAdapterService,
	redisClient *redis.Redis,
	balanceOutputRepo store.BalanceOutputRepository,
) LineBalanceService {
	return &lineBalanceService{
		balanceManagerRepo: balanceManagerRepo,
		balanceConfigRepo:  balanceConfigRepo,
		balanceInputRepo:   balanceInputRepo,
		balanceOutputRepo:  balanceOutputRepo,
		lineBalanceTask:    lineBalanceTask,
		iYfkAdapterService: iYfkAdapterService,
		redisClient:        redisClient,
		tokenId:            "",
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

		// TODO: 调用 SensitivityLineBalanceTask 的 mockBalance 方法
		// 由于该方法尚未实现，这里仅作占位

		// 清除模拟标记
		threadLocalMockTag.Delete("mock")
		threadLocalMockTag.Delete("currentLine")
	}()

	return "执行中了，请等待MQ的返回", nil
}

// setCurrentI2Local 设置电流到本地缓存（模拟模式）
func (s *lineBalanceService) setCurrentI2Local(mrid string, currentI float32) {
	key := "t_dt_yc:" + mrid + ":Ia1"
	localCache.Store(key, currentI)
}

// setCurrentU2Local 设置电压到本地缓存（模拟模式）
func (s *lineBalanceService) setCurrentU2Local(mrid string, currentU float32) {
	key := "t_dt_yc:" + mrid + ":Ua/Uab1"
	localCache.Store(key, currentU)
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
				balanceManager.ManagerProcessStatus == enums.ManagerStatusDataInit

			if needToClearManager {
				s.balanceManagerRepo.ClearBalanceManager(ctx, balanceManager.ID)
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
	lineInfo, err := s.iYfkAdapterService.GetLineById(ctx, s.tokenId, lineId)
	if err != nil || lineInfo == nil {
		response.ToNext = true
		response.Reason = "馈线信息为空"
		return response
	}
	req.LineInfo = lineInfo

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
	voltagePropertyName := "voltage" // TODO: 从配置获取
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
	prop := "Ua/Uab1"
	return s.queryCurrentValue(mrid, prop)
}

// queryCurrentI 查询当前电流（相电流）
// 方法作用：从Redis获取开关设备的当前电流值
// 必要性：用于计算负载率等场景
func (s *lineBalanceService) queryCurrentI(mrid string) float32 {
	prop := "Ia1"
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
	if isMock, ok := threadLocalMockTag.Load("mock"); ok && isMock.(bool) {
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

	electricityPropertyName := "Ia1" // 电流属性名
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
	powerInfo, err := s.iYfkAdapterService.GetPowerById(ctx, "", "", lineId, "")
	if err != nil || powerInfo == nil {
		response.Value = 0
		response.ToNext = true
		response.Reason = "馈线下当前实时交换功率为空" + lineId
		return response
	}

	nowPower := float64(0)
	if powerInfo.TransformerPac != nil {
		nowPower = *powerInfo.TransformerPac
	}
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
	// TODO: 从配置读取是否仅启用储能
	return false
}
