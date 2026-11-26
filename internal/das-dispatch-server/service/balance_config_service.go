package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sort"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/api/feeder"
	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/enums"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store/mqttclient"
	"git.utapp.cn/das-go/internal/das-dispatch-server/utils"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
)

// BalanceConfigService 主动平衡配置服务接口
type BalanceConfigService interface {

	// GetConfigByAreaId 根据区域ID获取配置列表
	GetConfigByAreaId(ctx context.Context, areaId string) ([]*api.BalanceConfig, error)

	// SaveConfig 保存控制参数配置
	SaveConfig(ctx context.Context, configs []*api.BalanceConfig, regionId string) error

	// GetCourtsLastParam 查询台区最新主动平衡参数
	GetCourtsLastParam(ctx context.Context, areaId string) (*api.BalanceParamVo, error)

	// GetLastNetParam 查询微电网最新主动平衡参数
	GetLastNetParam(ctx context.Context, areaId string, areaType enums.AreaTypeEnum) (*api.NetWorkBalanceParamVo, error)

	// GetVoltageInfo 查询电压合格信息
	GetVoltageInfo(ctx context.Context, areaId string, token string) (*api.VoltageInfoVo, error)

	// MockBalanceVol 模拟主动平衡-电压
	MockBalanceVol(ctx context.Context, loadInfoVo *api.VoltageInfoVo, regionId string) (*api.BalanceDto, error)

	// MockBalance 模拟主动平衡-电流
	MockBalance(ctx context.Context, loadInfoVo *api.LoadInfoVo, regionId string) (*api.BalanceDto, error)

	// GetTransformerInfo 查询配变负载信息
	GetTransformerInfo(ctx context.Context, areaId string, token string) (*api.LoadInfoVo, error)

	// GetControlList 查询设备列表
	GetControlList(ctx context.Context, areaId string, regionId string) ([]*api.ControlAreaVo, error)

	// SendControlValue 下发调节命令值
	SendControlValue(ctx context.Context, list []*api.ControlAreaVo, regionId string, token string) (*api.ManualControlResultVo, error)

	// SpecialHandleConfig 特殊处理配置（根据线路ID获取启用的平衡配置）
	SpecialHandleConfig(ctx context.Context, lineId string) ([]*api.BalanceConfig, error)

	// ListRunConfigLineIds 获取所有运行的配置线路ID列表
	ListRunConfigLineIds(ctx context.Context) ([]string, error)
}

// balanceConfigService 实现类
type balanceConfigService struct {
	configRepo           store.BalanceConfigRepository
	inputRepo            store.BalanceInputRepository
	outputRepo           store.BalanceOutputRepository
	balanceManagerRepo   store.BalanceManagerRepository
	baseFeederService    httpclient.BaseFeederService
	baseRadioAreaService httpclient.BaseRadioAreaClient
	yfkAdapter           IYfkAdapterService
	courtsBalanceService CourtsBalanceService
}

// NewBalanceConfigService 创建主动平衡配置服务
func newBalanceConfigService(configRepo store.BalanceConfigRepository, inputRepo store.BalanceInputRepository, outputRepo store.BalanceOutputRepository, balanceManagerRepo store.BalanceManagerRepository, baseFeederService httpclient.BaseFeederService, baseRadioAreaService httpclient.BaseRadioAreaClient, courtsBalanceService CourtsBalanceService) BalanceConfigService {
	return &balanceConfigService{
		configRepo:           configRepo,
		inputRepo:            inputRepo,
		outputRepo:           outputRepo,
		balanceManagerRepo:   balanceManagerRepo,
		baseFeederService:    baseFeederService,
		baseRadioAreaService: baseRadioAreaService,
		yfkAdapter:           NewYfkAdapterService(),
		courtsBalanceService: courtsBalanceService,
	}
}

// GetConfigByAreaId 实现方法:Service
func (s *balanceConfigService) GetConfigByAreaId(ctx context.Context, areaId string) ([]*api.BalanceConfig, error) {
	list, err := s.configRepo.FindByAreaId(ctx, areaId)
	if err != nil {
		return nil, err
	}
	return list, nil
}

// SaveConfig 保存控制参数配置
func (s *balanceConfigService) SaveConfig(ctx context.Context, configs []*api.BalanceConfig, regionId string) error {
	if len(configs) == 0 {
		return nil
	}
	areaName := ""
	if configs[0].Type == enums.AreaTypeLine {
		dto := &feeder.FeederQueryDTO{
			MridSet: []string{configs[0].AreaId},
		}
		feeders, err := s.baseFeederService.ListByMridList(ctx, dto)
		if err == nil && len(feeders) > 0 {
			areaName = feeders[0].Name
		}
	} else if configs[0].Type == enums.AreaTypeCourts || configs[0].Type == enums.AreaTypeNetwork {
		radioArea, err := s.baseRadioAreaService.GetRadioAreaById(ctx, configs[0].AreaId)
		if err == nil && radioArea != nil {
			areaName = radioArea.Name
		}
	}
	for _, config := range configs {
		config.RegionId = regionId
		config.AreaName = areaName
		if config.ID == "" {
			config.ID = utils.GenerateUUID()
		}
	}
	return s.configRepo.SaveConfig(ctx, configs)
}

// GetLastNetParam 查询微电网最新主动平衡参数
// 方法作用：查询微电网的最新平衡参数，与台区逻辑不同，有专门的数据源和计算逻辑
func (s *balanceConfigService) GetLastNetParam(ctx context.Context, areaId string, areaType enums.AreaTypeEnum) (*api.NetWorkBalanceParamVo, error) {
	paramVo := &api.NetWorkBalanceParamVo{}

	if strings.TrimSpace(areaId) == "" {
		return nil, fmt.Errorf("缺少请求参数areaId")
	}

	// 查询管理表的状态
	balanceManager, err := s.balanceManagerRepo.QueryLastManager(ctx, areaId)
	if err != nil {
		return nil, fmt.Errorf("查询管理记录失败: %w", err)
	}

	if balanceManager != nil && balanceManager.ManagerProcessStatus != enums.ManagerStatusCompleted {
		paramVo.BalanceDispatchType = balanceManager.BalanceDispatchType
		paramVo.ManageID = balanceManager.ID
	}

	// 判断是否查询最新数据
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
			// 判断是否超过5分钟，超过五分钟才查最新
			if timeInterval >= 5 {
				queryLast = true
			}
		} else {
			queryLast = true
		}
	}

	if queryLast {
		// 查询最新的
		configList, err := s.configRepo.GetBalanceConfig(ctx, areaId, "RUN")
		if err != nil {
			return nil, fmt.Errorf("查询平衡配置失败: %w", err)
		}
		if len(configList) == 0 {
			return paramVo, nil
		}

		// 查询微电网功率数据
		powerInfo, err := s.yfkAdapter.GetPowerByNetId(ctx, "", areaId)
		if err != nil {
			return nil, fmt.Errorf("查询微电网功率数据失败: %w", err)
		}

		// 设置负荷和光伏发电
		if powerInfo != nil {
			paramVo.LoadValue = float32(powerInfo.LoadPac)
			paramVo.PhotovoltaicPower = float32(powerInfo.PhotovoltaicPac)
		}

		// 查询微电网下配变
		deviceInfo, err := s.yfkAdapter.GetTransformerByNetId(ctx, "", areaId)
		if err != nil {
			return nil, fmt.Errorf("查询微电网配变失败: %w", err)
		}

		// 构建输入参数列表
		inputVoList := make([]*api.BalanceInputVo, 0)
		for _, config := range configList {
			// 经济目标特殊处理
			if config.Identifier.Key == enums.IdentifyEconomicObjectives.Key {
				vo := &api.BalanceInputVo{
					Identifier:    config.Identifier,
					PriorityLevel: config.PriorityLevel,
				}

				// 查询经济策略列表
				strategies, err := s.yfkAdapter.GetEconomicStrategies(ctx, areaId)
				if err != nil || len(strategies) == 0 {
					// 未配置策略，跳过
					continue
				}

				// 查找当前时间匹配的策略
				currentStrategy := s.findMatchedStrategy(strategies)
				if currentStrategy == nil {
					// 当前时段未配置策略
					inputVoList = append(inputVoList, vo)
					continue
				}

				// 查询当前时间的目标
				vo.Parameter = currentStrategy.RegulationTarget
				vo.Times = currentStrategy.StartTime + "~" + currentStrategy.EndTime

				// 查询微电网实时数据
				networkData, err := s.yfkAdapter.GetNetworkDataVo(ctx, areaId)
				if err == nil && networkData != nil {
					// 根据调控目标设置实时值
					if currentStrategy.RegulationTarget == "STORAGE_TARGET" {
						if networkData.StoragePac != nil {
							vo.RealValue = fmt.Sprintf("%.2f", *networkData.StoragePac)
						}
					} else if currentStrategy.RegulationTarget == "SWITCH_TARGET" {
						if networkData.TransformerPac != nil {
							vo.RealValue = fmt.Sprintf("%.2f", *networkData.TransformerPac)
						}
					}
				} else {
					// 查询实时数据失败
				}

				inputVoList = append(inputVoList, vo)
				continue
			}

			paramVo.AreaName = config.AreaName
			vo := &api.BalanceInputVo{
				Identifier:     config.Identifier,
				PriorityLevel:  config.PriorityLevel,
				LimitCondition: config.LimitCondition,
				LimitValue:     config.LimitValue,
				LimitUnit:      config.LimitUnit,
			}

			// 查询当前控制目标的最新值
			if deviceInfo != nil && deviceInfo.Id != "" {
				realValue, err := s.calcNetRealValue(ctx, deviceInfo.Id, config.Identifier)
				if err == nil && realValue != nil {
					vo.RealValue = fmt.Sprintf("%.2f", *realValue)
				} else {
					vo.RealValue = "--"
				}
			} else {
				vo.RealValue = "--"
			}

			inputVoList = append(inputVoList, vo)
		}
		paramVo.Inputs = inputVoList

		// 查询输出参数
		outputList := s.handleNetOutputList(ctx, areaId)
		paramVo.Outputs = outputList

		// 计算微电网控制值
		s.calculateNetCounts(paramVo, outputList)
	} else {
		// 查询历史数据
		s.getHistoryNetParam(ctx, paramVo, balanceManager)
	}

	// 根据调节值生成结论
	if paramVo.Counts > 0 {
		paramVo.Conclusion = fmt.Sprintf("微电网需要向上调节 %.2f kW", paramVo.Counts)
	} else if paramVo.Counts < 0 {
		paramVo.Conclusion = fmt.Sprintf("微电网需要向下调节 %.2f kW", -paramVo.Counts)
	} else {
		paramVo.Conclusion = "微电网当前处于平衡状态"
	}

	return paramVo, nil
}

// calcNetRealValue 计算微电网控制目标的真实数值
func (s *balanceConfigService) calcNetRealValue(ctx context.Context, deviceId string, identifier enums.IdentifyTypeEnum) (*float32, error) {
	var realValue *float32

	if s.yfkAdapter == nil {
		value := api.CTL_VALUE
		return &value, nil
	}

	switch identifier.Key {
	case enums.IdentifyVoltageQualified.Key:
		value, err := s.yfkAdapter.GetVoltageOverTime(ctx, "", deviceId)
		if err != nil {
			return nil, err
		}
		realValue = value

	case enums.IdentifyTransformerNotOver.Key:
		value, err := s.yfkAdapter.GetOverLoadValue(ctx, "", deviceId)
		if err != nil {
			return nil, err
		}
		realValue = value

	case enums.IdentifyGreenPowerSupply.Key:
		value := api.CTL_VALUE
		realValue = &value

	case enums.IdentifyEnergyConsumption.Key:
		value := api.CTL_VALUE
		realValue = &value

	default:
		return nil, fmt.Errorf("不支持的标识类型: %s", identifier.Key)
	}

	return realValue, nil
}

// handleNetOutputList 处理微电网输出列表
func (s *balanceConfigService) handleNetOutputList(ctx context.Context, areaId string) []*api.BalanceOutput {
	balanceOutputs := make([]*api.BalanceOutput, 0)

	// 创建储能、光伏、沼气、可控负荷输出
	storage := s.genBalanceOutput("StorageDevice", areaId)
	photoVoltaicDevice := s.genBalanceOutput("PhotoVoltaicDevice", areaId)
	biogasDevice := s.genBalanceOutput("BiogasDevice", areaId)
	loadDevice := s.genBalanceOutput("LoadDevice", areaId)

	balanceOutputs = append(balanceOutputs, storage, photoVoltaicDevice, biogasDevice, loadDevice)

	// 获取调节范围信息
	rangeInfo, err := s.yfkAdapter.GetAdjustRange(ctx, "", areaId)
	if err != nil || rangeInfo == nil {
		return balanceOutputs
	}

	// StorageDevice 储能
	storage.UpValue = rangeInfo.StorageUpper
	storage.DownValue = rangeInfo.StorageLower
	storage.ControlAreaType = "StorageDevice"

	// 光伏发电 PhotoVoltaicDevice
	photoVoltaicDevice.UpValue = rangeInfo.PhotovoltaicUpper
	photoVoltaicDevice.DownValue = rangeInfo.PhotovoltaicLower
	photoVoltaicDevice.ControlAreaType = "PhotoVoltaicDevice"

	biogasDevice.UpValue = rangeInfo.ChargingPileGunUpper
	biogasDevice.DownValue = rangeInfo.ChargingPileGunLower
	biogasDevice.ControlAreaType = "BiogasDevice"

	loadDevice.UpValue = rangeInfo.LoadUpper
	loadDevice.DownValue = rangeInfo.LoadLower
	loadDevice.ControlAreaType = "LoadDevice"

	return balanceOutputs
}

// calculateNetCounts 计算微电网控制值
func (s *balanceConfigService) calculateNetCounts(paramVo *api.NetWorkBalanceParamVo, outputList []*api.BalanceOutput) {
	if len(outputList) == 0 {
		return
	}

	var counts float32 = 0

	// 前4个 Counts = 0
	for _, input := range paramVo.Inputs {
		if input.ControlValue != 0 {
			counts += input.ControlValue
			break
		}
	}

	if counts == 0 {
		if paramVo.PhotovoltaicPower != 0 && paramVo.LoadValue != 0 {
			counts = paramVo.PhotovoltaicPower - paramVo.LoadValue
		}
	}

	paramVo.CourtsValue = counts
	paramVo.Counts = counts
}

// getHistoryNetParam 获取微电网历史参数
func (s *balanceConfigService) getHistoryNetParam(ctx context.Context, paramVo *api.NetWorkBalanceParamVo, balanceManager *api.BalanceManager) {
	// 查询输入参数
	inputList, err := s.inputRepo.ListByControlManageId(ctx, balanceManager.ID)
	if err != nil {
		return
	}

	inputVoList := make([]*api.BalanceInputVo, 0)
	var counts float32 = 0
	for _, input := range inputList {
		vo := &api.BalanceInputVo{
			Identifier:     input.Identifier,
			PriorityLevel:  input.PriorityLevel,
			LimitCondition: input.LimitCondition,
			LimitValue:     input.LimitValue,
			LimitUnit:      input.LimitUnit,
			ControlValue:   input.ControlValue,
		}
		if input.RealValue != 0 {
			vo.RealValue = fmt.Sprintf("%.2f", input.RealValue)
		}
		counts += input.ControlValue
		inputVoList = append(inputVoList, vo)
	}
	paramVo.Inputs = inputVoList
	paramVo.Counts = counts

	// 查询输出参数
	outputList, err := s.outputRepo.ListByControlManageId(ctx, balanceManager.ID)
	if err != nil {
		return
	}
	paramVo.Outputs = outputList
}

// findMatchedStrategy 查找当前时间匹配的策略
func (s *balanceConfigService) findMatchedStrategy(strategies []*api.EconomicStrategyVo) *api.EconomicStrategyVo {
	now := time.Now()
	for _, strategy := range strategies {
		if s.isTimeInPeriod(now, strategy) {
			return strategy
		}
	}
	return nil
}

// isTimeInPeriod 判断目标时间是否在策略定义的时段内（支持跨天）
// 时段格式：startTime和endTime为"HH:mm"格式的字符串（如"06:00"、"22:30"）
func (s *balanceConfigService) isTimeInPeriod(targetTime time.Time, strategy *api.EconomicStrategyVo) bool {
	// 解析时段的起止时间
	startTime, err := time.Parse("15:04", strategy.StartTime)
	if err != nil {
		return false
	}
	endTime, err := time.Parse("15:04", strategy.EndTime)
	if err != nil {
		return false
	}

	// 提取目标时间的时分部分
	targetHour := targetTime.Hour()
	targetMinute := targetTime.Minute()
	targetMinutes := targetHour*60 + targetMinute

	startMinutes := startTime.Hour()*60 + startTime.Minute()
	endMinutes := endTime.Hour()*60 + endTime.Minute()

	// 判断是否在时段内（支持跨天）
	if startMinutes > endMinutes {
		// 跨天场景（如22:00-06:00）：目标时间 >= 开始时间 或 <= 结束时间
		return targetMinutes >= startMinutes || targetMinutes <= endMinutes
	} else {
		// 非跨天场景（如06:00-18:00）：目标时间 >= 开始时间 且 <= 结束时间
		return targetMinutes >= startMinutes && targetMinutes <= endMinutes
	}
}

// GetCourtsLastParam 获取台区的最新参数
// 方法作用：查询台区的最新平衡参数，参考getLineLastParam逻辑，使用BalanceManager判断查询最新或历史数据
// 必要性：为台区提供与线路一致的参数查询机制，支持管理器状态判断和时间间隔控制
func (s *balanceConfigService) GetCourtsLastParam(ctx context.Context, courtsId string) (*api.BalanceParamVo, error) {
	paramVo := &api.BalanceParamVo{}

	if strings.TrimSpace(courtsId) == "" {
		return nil, fmt.Errorf("缺少请求参数courtsId")
	}

	// 查询管理表的状态
	balanceManager, err := s.balanceManagerRepo.QueryLastManager(ctx, courtsId)
	if err != nil {
		return nil, fmt.Errorf("查询管理记录失败: %w", err)
	}

	if balanceManager != nil && balanceManager.ManagerProcessStatus != enums.ManagerStatusCompleted {
		paramVo.BalanceDispatchType = balanceManager.BalanceDispatchType
		paramVo.ManageID = balanceManager.ID
	}

	// 判断是否查询最新数据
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

			// 上一次不平衡 -> 手动刷新 -> 新建了manager 超过2分钟，重新计算
			needToClearManager := timeInterval >= 2 &&
				balanceManager.BalanceStatus == enums.BalanceStatusNoBalance &&
				balanceManager.ManagerProcessStatus == enums.ManagerStatusDataInit

			if needToClearManager {
				err := s.balanceManagerRepo.ClearBalanceManager(ctx, balanceManager.ID)
				if err != nil {
					return nil, err
				}
				queryLast = true
			} else if timeInterval >= 5 {
				// 判断是否超过5分钟，超过五分钟才查最新
				queryLast = true
			}
		} else {
			queryLast = true
		}
	}

	// usedCalc 标记响应是否来自实算：兜底口径只对实算结果使用，历史回放是既有事实不做改写
	usedCalc := false

	if queryLast {
		// 查询最新的 - 调用核心计算方法，但不生成BalanceManager记录
		usedCalc = true
		calcResult, err := s.doCalcCourts(ctx, courtsId)
		if err != nil {
			return nil, fmt.Errorf("计算台区平衡参数失败: %w", err)
		}
		applyCourtsCalcResult(paramVo, calcResult)
	} else if !s.getHistoryCourtsParam(ctx, paramVo, balanceManager) {
		// 该管理器没有任何输入/输出明细：手动下发（DataType=MOCK）只写管理器与控制日志，
		// 回放只能得到 inputs/outputs 全空的响应。此时回落实时计算，保证前端有数据可显示。
		log.Printf("台区无历史快照，回落实时计算: courtsId=%s, managerId=%s, dataType=%s, processStatus=%s",
			courtsId, balanceManager.ID, balanceManager.DataType, balanceManager.ManagerProcessStatus)
		usedCalc = true
		calcResult, err := s.doCalcCourts(ctx, courtsId)
		if err != nil {
			return nil, fmt.Errorf("计算台区平衡参数失败: %w", err)
		}
		applyCourtsCalcResult(paramVo, calcResult)
	}
	// 查询微电网功率数据
	powerInfo, err := s.yfkAdapter.GetPowerByNetId(ctx, "", courtsId)
	if err != nil {
		return nil, fmt.Errorf("查询微电网功率数据失败: %w", err)
	}

	// 设置负荷和光伏发电
	if powerInfo != nil {
		paramVo.LoadValue = float32(powerInfo.LoadPac)
		paramVo.PhotovoltaicPower = float32(powerInfo.PhotovoltaicPac)
	}
	// 兜底口径与 calculateCourtsCounts 保持一致：Counts 为 ΔP_配变，
	// "光伏 - 负荷"即把配变有功拉回 0 所需的调节量，正值表示配变有功需增大。
	// 两个限定条件：只对实算结果兜底（回放的 0 就是 0，不能改写历史）；
	// 至少有一个指标参与（台区没配置指标时没有任何依据，编出调节量会误导现场）。
	if usedCalc && len(paramVo.Inputs) > 0 && paramVo.Counts == 0 {
		paramVo.Counts = paramVo.PhotovoltaicPower - paramVo.LoadValue
		paramVo.CourtsValue = paramVo.PhotovoltaicPower - paramVo.LoadValue
	}
	return paramVo, nil
}

// applyCourtsCalcResult 把核心计算结果回填到接口响应
// 必要性：实算分支与"回放无快照后的回落实算"共用同一套字段映射，避免两处漏字段
func applyCourtsCalcResult(paramVo *api.BalanceParamVo, calcResult *api.BalanceParamVo) {
	if calcResult == nil {
		return
	}
	paramVo.AreaName = calcResult.AreaName
	paramVo.Inputs = calcResult.Inputs
	paramVo.Counts = calcResult.Counts
	paramVo.CourtsValue = calcResult.CourtsValue
	paramVo.Outputs = calcResult.Outputs
	paramVo.Allot = calcResult.Allot
	paramVo.DataInvalid = calcResult.DataInvalid
}

// doCalcCourts 台区主动平衡核心计算方法
// 方法作用：计算台区平衡参数，不生成BalanceManager记录
// 必要性：被getCourtsLastParam调用，分离计算逻辑和记录生成逻辑
func (s *balanceConfigService) doCalcCourts(ctx context.Context, courtsId string) (*api.BalanceParamVo, error) {
	return s.courtsBalanceService.DoCalcCourts(ctx, courtsId)
}

// getHistoryCourtsParam 获取台区历史参数
// 返回值：是否存在可回放的明细（输入或输出任一非空）
// 必要性：手动下发（DataType=MOCK）只写管理器与控制日志、不写输入输出明细，
// 调用方依据返回值决定是否回落实时计算，避免返回 inputs/outputs 全空的响应
func (s *balanceConfigService) getHistoryCourtsParam(ctx context.Context, paramVo *api.BalanceParamVo, balanceManager *api.BalanceManager) bool {
	// 查询输入参数
	inputList, err := s.inputRepo.ListByControlManageId(ctx, balanceManager.ID)
	if err != nil {
		log.Printf("查询台区历史输入参数失败: managerId=%s, err=%v", balanceManager.ID, err)
		return false
	}

	inputVoList := make([]*api.BalanceInputVo, 0)
	var counts float32 = 0
	for _, input := range inputList {
		vo := &api.BalanceInputVo{
			Identifier:     input.Identifier,
			PriorityLevel:  input.PriorityLevel,
			LimitCondition: input.LimitCondition,
			LimitValue:     input.LimitValue,
			LimitUnit:      input.LimitUnit,
			ControlValue:   input.ControlValue,
		}
		if input.RealValue != 0 {
			vo.RealValue = fmt.Sprintf("%.2f", input.RealValue)
		}
		counts += input.ControlValue
		inputVoList = append(inputVoList, vo)
	}
	paramVo.Inputs = inputVoList
	paramVo.Counts = counts

	// 查询输出参数
	outputList, err := s.outputRepo.ListByControlManageId(ctx, balanceManager.ID)
	if err != nil {
		log.Printf("查询台区历史输出参数失败: managerId=%s, err=%v", balanceManager.ID, err)
		return len(inputVoList) > 0
	}
	for _, output := range outputList {
		output.ControlAreaType = output.ControlAreaID
	}
	paramVo.CourtsValue = counts
	paramVo.Outputs = outputList
	return len(inputVoList) > 0 || len(outputList) > 0
}

// SpecialHandleConfig 特殊处理配置（根据线路ID获取启用的平衡配置）
// 方法作用：查询线路的启用状态配置，处理分配方式，并按优先级排序
// 必要性：为线路平衡提供配置查询和预处理逻辑
func (s *balanceConfigService) SpecialHandleConfig(ctx context.Context, lineId string) ([]*api.BalanceConfig, error) {
	// 1. 根据区域ID、类型（LINE）、运行状态（RUN）查询配置
	configs, err := s.configRepo.ListByAreaIdAndType(ctx, lineId, enums.AreaTypeLine, enums.StatusRun)
	if err != nil {
		return nil, fmt.Errorf("查询平衡配置失败: %w", err)
	}

	if len(configs) == 0 {
		return []*api.BalanceConfig{}, nil
	}

	// 2. 按优先级降序排序（先找到 distributionInRun）
	sort.Slice(configs, func(i, j int) bool {
		return configs[i].PriorityLevel.Code > configs[j].PriorityLevel.Code
	})

	// 3. 分离出 identifier 为空的配置（distributionInRun）
	var res []*api.BalanceConfig
	var distributionInRun *api.BalanceConfig
	for _, config := range configs {
		if config.Identifier.Key == "" {
			distributionInRun = config
		} else {
			res = append(res, config)
		}
	}

	// 4. 将 distributionInRun 的 allot 设置给其他配置
	if distributionInRun != nil {
		for _, re := range res {
			re.Allot = distributionInRun.Allot
		}
	}

	// 5. 按优先级升序排序返回
	sort.Slice(res, func(i, j int) bool {
		return res[i].PriorityLevel.Code < res[j].PriorityLevel.Code
	})

	return res, nil
}

// ListRunConfigLineIds 获取所有运行的配置线路ID列表
func (s *balanceConfigService) ListRunConfigLineIds(ctx context.Context) ([]string, error) {
	// 查询所有运行状态的线路配置
	lineIds, err := s.configRepo.ListRunLineIds(ctx)
	if err != nil {
		return nil, fmt.Errorf("查询运行配置线路ID失败: %w", err)
	}
	return lineIds, nil
}

// GetVoltageInfo 查询电压合格信息
func (s *balanceConfigService) GetVoltageInfo(ctx context.Context, areaId string, token string) (*api.VoltageInfoVo, error) {
	if strings.TrimSpace(areaId) == "" {
		return nil, fmt.Errorf("区域ID不能为空")
	}

	// 查询台区下配变
	deviceInfo, err := s.yfkAdapter.GetTransformerById(ctx, token, areaId)
	if err != nil {
		return nil, fmt.Errorf("查询配变信息失败: %w", err)
	}
	if deviceInfo == nil || deviceInfo.Id == "" {
		return nil, fmt.Errorf("未查询到配变 %s", areaId)
	}

	// 获取设备详细信息
	equipmentDTO, err := s.yfkAdapter.GetDeviceById(ctx, "", deviceInfo.Id)
	if err != nil {
		return nil, fmt.Errorf("查询设备详细信息失败: %w", err)
	}
	if equipmentDTO == nil {
		return nil, fmt.Errorf("设备详细信息为空: %s", deviceInfo.Id)
	}

	// 构建返回结果
	loadInfoVo := &api.VoltageInfoVo{
		AreaId: areaId,
	}

	// 设置额定电压
	if equipmentDTO.RatedVoltage != nil && *equipmentDTO.RatedVoltage > 0 {
		loadInfoVo.RatedVoltage = *equipmentDTO.RatedVoltage
	} else {
		return nil, fmt.Errorf("配变没有配置额定电压")
	}

	// 设置当前电压
	if equipmentDTO.Voltage != nil {
		loadInfoVo.NowVoltage = *equipmentDTO.Voltage
	}

	// 设置当前负载率
	if equipmentDTO.LoadRate != nil {
		loadInfoVo.NowLoad = *equipmentDTO.LoadRate
	}

	// 设置电压合格率
	if equipmentDTO.NowLoad != nil {
		loadInfoVo.NowLoad = *equipmentDTO.NowLoad
	}

	// 计算电压上下限
	highVol := loadInfoVo.RatedVoltage * 1.1
	lowVol := loadInfoVo.RatedVoltage * 0.9
	loadInfoVo.OverVoltage = highVol
	loadInfoVo.LowVoltage = lowVol

	return loadInfoVo, nil
}

// MockBalanceVol 模拟主动平衡-电压
func (s *balanceConfigService) MockBalanceVol(ctx context.Context, loadInfoVo *api.VoltageInfoVo, regionId string) (*api.BalanceDto, error) {
	if loadInfoVo == nil || loadInfoVo.AreaId == "" {
		return nil, fmt.Errorf("区域ID不能为空")
	}

	// 查询电压合格的平衡配置
	configList, err := s.configRepo.ListByAreaIdAndType(ctx, loadInfoVo.AreaId, enums.AreaTypeCourts, enums.StatusRun)
	if err != nil {
		return nil, fmt.Errorf("查询平衡配置失败: %w", err)
	}

	// 过滤出电压合格的配置
	var voltageConfig *api.BalanceConfig
	for _, config := range configList {
		if config.Identifier.Key == enums.IdentifyVoltageQualified.Key && config.RunStatus == enums.StatusRun {
			voltageConfig = config
			break
		}
	}

	if voltageConfig == nil {
		return nil, fmt.Errorf("未找到电压合格的运行配置")
	}

	// 构建控制区域
	controlAreas := []api.ControlAreaDto{
		{
			ControlAreaId:   loadInfoVo.AreaId,
			ControlAreaName: voltageConfig.AreaName,
		},
	}

	// 调用 courtsBalanceService 计算电压平衡
	balanceDto, err := s.courtsBalanceService.CalcVoltageBalance(ctx, *voltageConfig, controlAreas, enums.AllotAdjustMean, enums.AreaTypeCourts, loadInfoVo.TestVoltage)
	if err != nil {
		return nil, fmt.Errorf("组装电压平衡调控值输入参数异常: %w", err)
	}

	if balanceDto == nil || len(balanceDto.ControlEquipments) == 0 {
		return nil, fmt.Errorf("电压平衡调控值输入参数控制列表，返回值为空")
	}

	// 智能调度算法-调节功率
	err = s.courtsBalanceService.AdjustPowerForBalance(ctx, balanceDto)
	if err != nil {
		return nil, fmt.Errorf("调节功率失败: %w", err)
	}

	// 校验并汇总台区总调节值，统一推送一次（台区场景 ControlEquipments 恒为配变一条）
	total, err := sumCourtsRegulateValue(balanceDto)
	if err != nil {
		return nil, err
	}
	s.pushMockBalanceResult(ctx, loadInfoVo.AreaId, loadInfoVo.MessageId, total)

	return balanceDto, nil
}

// sumCourtsRegulateValue 汇总台区总调节值(kW)
// NeedRegulateP 为 0 属于合法结果：配变不重过载/电压合格时本就无需调节
// （见 currentToPower 的"未越限不做有功调节"分支），不能当作计算失败；
// 只有控制元素缺失才说明组装环节出了问题。
func sumCourtsRegulateValue(balanceDto *api.BalanceDto) (float32, error) {
	if balanceDto == nil {
		return 0, fmt.Errorf("主动平衡计算错误，返回值为null")
	}
	total := float32(0)
	for _, dto := range balanceDto.ControlEquipments {
		if dto == nil {
			return 0, fmt.Errorf("主动平衡计算错误，返回值为null")
		}
		// NeedRegulateP 由 TotW(kW) 推导，单位本就是 kW，与前端功率口径一致，不再换算
		total += float32(dto.NeedRegulateP)
	}
	if total == 0 {
		// 无需调节时仍要返回 0 并推送，前端展示"调节量 0"，而不是报错
		log.Printf("主动平衡无需调节，总量为0（控制元素数=%d，标识=%s）",
			len(balanceDto.ControlEquipments), balanceDto.IdentifyType.Desc)
	}
	return total, nil
}

// pushMockBalanceResult 推送模拟试算结果到前端
// 方法作用：一次推送"台区总量 + 各设备类型分配明细"
// 必要性：多类型设备参与调控后，前端设备面板需要按类型取目标值与偏差；
// 且同一 messageId 的 topic 不能发多条同结构报文（前端无法区分，后到者覆盖先到者）
func (s *balanceConfigService) pushMockBalanceResult(ctx context.Context, areaId, messageId string, total float32) {
	if messageId == "" {
		log.Printf("模拟调节值推送跳过：messageId 为空, areaId=%s", areaId)
		return
	}

	vo := &api.ControlResultVo{
		Counts:      total,
		TargetValue: total,
		CourtsValue: total,
		LineValue:   0,
		Outputs:     s.buildMockControlOutputs(ctx, areaId, total),
	}
	topic := fmt.Sprintf("/UIOT/hb/Balance/%s", messageId)
	msg := api.NewMqttMessageVo(vo)
	data, err := json.Marshal(msg)
	if err != nil {
		log.Printf("模拟调节值序列化失败: %v", err)
		return
	}
	if mqttclient.Cli == nil || mqttclient.Cli.Client == nil || !mqttclient.Cli.IsConnected() {
		return
	}
	token := mqttclient.Cli.Publish(topic, 1, false, data)
	if token.Wait() && token.Error() != nil {
		log.Printf("MQTT推送调节值失败: %v", token.Error())
	} else {
		log.Printf("MQTT推送调节值成功: %s", data)
	}
}

// buildMockControlOutputs 生成各设备类型的模拟分配明细
// 说明：复用真实下发链路的跨类型分配逻辑（储能优先 → 充电桩 → 光伏），
// 试算只读不落库；可调范围查询失败时区间为 0，此时目标值为 0、偏差等于总量
func (s *balanceConfigService) buildMockControlOutputs(ctx context.Context, areaId string, total float32) []*api.ControlResultOutputVo {
	result := make([]*api.ControlResultOutputVo, 0, 3)
	if s.courtsBalanceService == nil || areaId == "" {
		return result
	}

	outputs := s.courtsBalanceService.AllocateMockOutputs(ctx, areaId, total)
	for _, output := range outputs {
		if output == nil {
			continue
		}
		result = append(result, &api.ControlResultOutputVo{
			ControlAreaType: output.ControlAreaType,
			ControlAreaName: output.ControlAreaName,
			UpValue:         output.UpValue,
			DownValue:       output.DownValue,
			TargetValue:     output.TargetValue,
			RealValue:       output.RealValue,
			Deviation:       output.Deviation,
		})
	}
	return result
}

// GetTransformerInfo 查询配变负载信息
func (s *balanceConfigService) GetTransformerInfo(ctx context.Context, areaId string, token string) (*api.LoadInfoVo, error) {
	if strings.TrimSpace(areaId) == "" {
		return nil, fmt.Errorf("区域ID不能为空")
	}

	// 查询台区下配变
	deviceInfo, err := s.yfkAdapter.GetTransformerById(ctx, token, areaId)
	if err != nil {
		return nil, fmt.Errorf("查询配变信息失败: %w", err)
	}
	if deviceInfo == nil || deviceInfo.Id == "" {
		return nil, fmt.Errorf("未查询到配变 %s", areaId)
	}

	// 获取设备详细信息
	equipmentDTO, err := s.yfkAdapter.GetDeviceById(ctx, "", deviceInfo.Id)
	if err != nil {
		return nil, fmt.Errorf("查询设备详细信息失败: %w", err)
	}
	if equipmentDTO == nil {
		return nil, fmt.Errorf("设备详细信息为空: %s", deviceInfo.Id)
	}

	// 构建返回结果
	loadInfoVo := &api.LoadInfoVo{
		AreaId:    areaId,
		MessageId: areaId,
	}

	// 设置当前负载率
	if equipmentDTO.LoadRate != nil {
		loadInfoVo.NowLoad = *equipmentDTO.LoadRate
	}

	// 设置额定电流
	if equipmentDTO.RatedCurrent != nil {
		loadInfoVo.RatedCurrent = *equipmentDTO.RatedCurrent
	}

	// 查询主动平衡配置参数（配变不过载）
	configList, err := s.configRepo.ListByAreaIdAndType(ctx, areaId, enums.AreaTypeCourts, enums.StatusRun)
	if err != nil {
		return nil, fmt.Errorf("查询平衡配置失败: %w", err)
	}

	// 过滤出配变不过载的配置
	var transformerNotOverConfig *api.BalanceConfig
	for _, config := range configList {
		if config.Identifier.Key == enums.IdentifyTransformerNotOver.Key && config.RunStatus == enums.StatusRun {
			transformerNotOverConfig = config
			break
		}
	}

	if transformerNotOverConfig == nil {
		return nil, fmt.Errorf("台区 %s，未查询主动平衡配置参数", areaId)
	}

	// 设置目标负载率
	loadInfoVo.TargetLoad = transformerNotOverConfig.LimitValue

	// 计算目标电流
	if loadInfoVo.RatedCurrent != 0 {
		loadInfoVo.TargetCurrent = transformerNotOverConfig.LimitValue * loadInfoVo.RatedCurrent / 100
	} else {
		return nil, fmt.Errorf("配变 %s 未配置额定电流", deviceInfo.Name)
	}

	// 设置当前电流
	if equipmentDTO.Current != nil {
		loadInfoVo.NowCurrent = *equipmentDTO.Current
	}

	return loadInfoVo, nil
}

// MockBalance 模拟主动平衡-电流
func (s *balanceConfigService) MockBalance(ctx context.Context, loadInfoVo *api.LoadInfoVo, regionId string) (*api.BalanceDto, error) {
	if loadInfoVo == nil || loadInfoVo.AreaId == "" {
		return nil, fmt.Errorf("区域ID不能为空")
	}

	// 查询配变不过载的平衡配置
	configList, err := s.configRepo.ListByAreaIdAndType(ctx, loadInfoVo.AreaId, enums.AreaTypeCourts, enums.StatusRun)
	if err != nil {
		return nil, fmt.Errorf("查询平衡配置失败: %w", err)
	}

	// 过滤出配变不过载的配置
	var transformerNotOverConfig *api.BalanceConfig
	for _, config := range configList {
		if config.Identifier.Key == enums.IdentifyTransformerNotOver.Key && config.RunStatus == enums.StatusRun {
			transformerNotOverConfig = config
			break
		}
	}

	if transformerNotOverConfig == nil {
		return nil, fmt.Errorf("未找到配变不过载的运行配置")
	}

	// 构建控制区域
	controlAreas := []api.ControlAreaDto{
		{
			ControlAreaId:   loadInfoVo.AreaId,
			ControlAreaName: transformerNotOverConfig.AreaName,
		},
	}

	// 调用 courtsBalanceService 计算电流平衡
	balanceDto, err := s.courtsBalanceService.CalcCurrentBalance(ctx, *transformerNotOverConfig, controlAreas, enums.AllotAdjustMean, enums.AreaTypeCourts, loadInfoVo.TestCurrent)
	if err != nil {
		return nil, fmt.Errorf("组装电流调节值输入参数异常: %w", err)
	}

	if balanceDto == nil || len(balanceDto.ControlEquipments) == 0 {
		return nil, fmt.Errorf("电流平衡调控值输入参数控制列表，返回值为空")
	}

	// 智能调度算法-调节功率
	err = s.courtsBalanceService.AdjustPowerForBalance(ctx, balanceDto)
	if err != nil {
		return nil, fmt.Errorf("调节功率失败: %w", err)
	}

	// 校验并汇总台区总调节值，统一推送一次（台区场景 ControlEquipments 恒为配变一条）
	total, err := sumCourtsRegulateValue(balanceDto)
	if err != nil {
		return nil, err
	}
	s.pushMockBalanceResult(ctx, loadInfoVo.AreaId, loadInfoVo.MessageId, total)

	return balanceDto, nil
}

// GetControlList 查询设备列表
// 方法作用：返回台区下可手动下发的设备（储能/光伏/充电桩），并带上当前功率、额定容量与可调上下限
// 必要性：手动下发直接控制设备本体，必须分类型给出设备信息与输入边界
func (s *balanceConfigService) GetControlList(ctx context.Context, areaId string, regionId string) ([]*api.ControlAreaVo, error) {
	if areaId == "" {
		return nil, fmt.Errorf("区域ID不能为空")
	}
	if s.courtsBalanceService == nil {
		return nil, fmt.Errorf("台区平衡服务未初始化")
	}
	return s.courtsBalanceService.ListManualControlDevices(ctx, areaId)
}

// SendControlValue 下发调节命令值
// 方法作用：把手动确认的目标功率逐台直接下发到设备本体，并落控制日志、进入回执闭环
// 必要性：模拟试算结论需人工确认后落地，且必须留下可查询的控制记录
func (s *balanceConfigService) SendControlValue(ctx context.Context, list []*api.ControlAreaVo, regionId string, token string) (*api.ManualControlResultVo, error) {
	if len(list) == 0 {
		return nil, fmt.Errorf("控制区域列表不能为空")
	}
	if s.courtsBalanceService == nil {
		return nil, fmt.Errorf("台区平衡服务未初始化")
	}

	// 以第一条设备的区域ID作为本次下发的归属台区
	areaId := ""
	for _, item := range list {
		if item != nil && item.AreaId != "" {
			areaId = item.AreaId
			break
		}
	}
	if areaId == "" {
		return nil, fmt.Errorf("区域ID不能为空")
	}

	// 统一回填区域ID，避免前端部分记录缺失导致控制日志分散
	for _, item := range list {
		if item != nil && item.AreaId == "" {
			item.AreaId = areaId
		}
	}

	areaName := ""
	if s.baseRadioAreaService != nil {
		if radioArea, err := s.baseRadioAreaService.GetRadioAreaById(ctx, areaId); err == nil && radioArea != nil {
			areaName = radioArea.Name
		}
	}

	return s.courtsBalanceService.SendManualControl(ctx, &api.ManualControlReqVo{
		AreaId:   areaId,
		AreaName: areaName,
		Items:    list,
	}, token)
}

// handleCourtsOutputList 处理台区输出列表
func (s *balanceConfigService) handleCourtsOutputList(ctx context.Context, areaId string) []*api.BalanceOutput {
	balanceOutputs := make([]*api.BalanceOutput, 0)

	// 创建储能、光伏、充电桩输出
	storage := s.genBalanceOutput("StorageDevice", areaId)
	photoVoltaicDevice := s.genBalanceOutput("PhotoVoltaicDevice", areaId)
	chotoVoltaicDevice := s.genBalanceOutput("ChargingGun", areaId)

	balanceOutputs = append(balanceOutputs, storage, photoVoltaicDevice, chotoVoltaicDevice)

	// 获取调节范围信息
	rangeInfo, err := s.yfkAdapter.GetRangeById(ctx, "", areaId)
	if err != nil || rangeInfo == nil {
		return balanceOutputs
	}

	// StorageDevice 储能
	storage.UpValue = rangeInfo.StorageUpper
	storage.DownValue = rangeInfo.StorageLower
	storage.ControlAreaType = "StorageDevice"

	// 光伏发电 PhotoVoltaicDevice
	photoVoltaicDevice.UpValue = rangeInfo.PhotovoltaicUpper
	photoVoltaicDevice.DownValue = rangeInfo.PhotovoltaicLower
	photoVoltaicDevice.ControlAreaType = "PhotoVoltaicDevice"

	// 充电桩 ChargingGun
	chotoVoltaicDevice.UpValue = rangeInfo.ChargingPileGunUpper
	chotoVoltaicDevice.DownValue = rangeInfo.ChargingPileGunLower
	chotoVoltaicDevice.ControlAreaType = "ChargingGun"

	return balanceOutputs
}

// genBalanceOutput 生成平衡输出
func (s *balanceConfigService) genBalanceOutput(xnyType string, areaId string) *api.BalanceOutput {
	return &api.BalanceOutput{
		TargetValue:     0,
		RealValue:       0,
		Deviation:       0,
		AreaID:          areaId,
		ControlAreaName: getXnyTypeDescription(xnyType),
		ControlAreaID:   xnyType,
		ControlAreaType: xnyType,
	}
}

// getStoredBalanceOutput 获取储能输出
func (s *balanceConfigService) getStoredBalanceOutput(outputList []*api.BalanceOutput) *api.BalanceOutput {
	if len(outputList) == 0 {
		return nil
	}
	for i := range outputList {
		if strings.HasPrefix(outputList[i].ControlAreaName, "储能") {
			return outputList[i]
		}
	}
	return nil
}

// calculateCourtsCounts 计算台区控制值
func (s *balanceConfigService) calculateCourtsCounts(paramVo *api.BalanceParamVo, outputList []*api.BalanceOutput) {
	if len(outputList) == 0 {
		return
	}

	var counts float32 = 0

	// 前4个 Counts = 0
	for _, input := range paramVo.Inputs {
		if input.ControlValue != 0 {
			counts += input.ControlValue
			break
		}
	}

	if counts == 0 {
		if paramVo.PhotovoltaicPower != 0 && paramVo.LoadValue != 0 {
			counts = paramVo.PhotovoltaicPower - paramVo.LoadValue
		}
	}

	paramVo.CourtsValue = counts
	paramVo.Counts = counts
}
