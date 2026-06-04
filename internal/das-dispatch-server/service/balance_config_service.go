package service

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/api/feeder"
	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/enums"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store"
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
}

// NewBalanceConfigService 创建主动平衡配置服务
func newBalanceConfigService(configRepo store.BalanceConfigRepository, inputRepo store.BalanceInputRepository, outputRepo store.BalanceOutputRepository, balanceManagerRepo store.BalanceManagerRepository, baseFeederService httpclient.BaseFeederService, baseRadioAreaService httpclient.BaseRadioAreaClient) BalanceConfigService {
	return &balanceConfigService{
		configRepo:           configRepo,
		inputRepo:            inputRepo,
		outputRepo:           outputRepo,
		balanceManagerRepo:   balanceManagerRepo,
		baseFeederService:    baseFeederService,
		baseRadioAreaService: baseRadioAreaService,
		yfkAdapter:           NewYfkAdapterService(),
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
		feeders, err := s.baseFeederService.ListByMridList(dto)
		if err == nil && len(feeders) > 0 {
			areaName = feeders[0].Name
		}
	} else if configs[0].Type == enums.AreaTypeCourts || configs[0].Type == enums.AreaTypeNetwork {
		radioArea, err := s.baseRadioAreaService.GetRadioAreaById(configs[0].AreaId)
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

	if queryLast {
		// 查询最新的 - 调用核心计算方法，但不生成BalanceManager记录
		calcResult, err := s.doCalcCourts(ctx, courtsId)
		if err != nil {
			return nil, fmt.Errorf("计算台区平衡参数失败: %w", err)
		}
		if calcResult != nil {
			paramVo.AreaName = calcResult.AreaName
			paramVo.Inputs = calcResult.Inputs
			paramVo.Counts = calcResult.Counts
			paramVo.Outputs = calcResult.Outputs
		}
	} else {
		// 查询历史数据
		s.getHistoryCourtsParam(ctx, paramVo, balanceManager)
	}

	return paramVo, nil
}

// doCalcCourts 台区主动平衡核心计算方法
// 方法作用：计算台区平衡参数，不生成BalanceManager记录
// 必要性：被getCourtsLastParamPlus调用，分离计算逻辑和记录生成逻辑
func (s *balanceConfigService) doCalcCourts(ctx context.Context, courtsId string) (*api.BalanceParamVo, error) {
	paramVo := &api.BalanceParamVo{}

	// 1、查询主动平衡目标参数
	configList, err := s.configRepo.GetBalanceConfig(ctx, courtsId, "RUN")
	if err != nil {
		return nil, fmt.Errorf("查询平衡配置失败: %w", err)
	}

	if len(configList) == 0 {
		return paramVo, nil
	}

	paramVo.AreaName = configList[0].AreaName

	// 2、查询主动平衡输入参数
	inputVoList := make([]*api.BalanceInputVo, 0)
	for _, config := range configList {
		if config.Identifier.Key == "" {
			continue
		}

		vo := &api.BalanceInputVo{
			Identifier:     config.Identifier,
			PriorityLevel:  config.PriorityLevel,
			LimitCondition: config.LimitCondition,
			LimitValue:     config.LimitValue,
			LimitUnit:      config.LimitUnit,
		}

		// 查询当前控制目标的最新值
		input, err := s.inputRepo.GetLatestBalanceInput(ctx, courtsId, config.Identifier.Key)
		if err == nil && input != nil {
			vo.RealValue = fmt.Sprintf("%.2f", input.RealValue)
			vo.ControlValue = input.ControlValue
		}

		inputVoList = append(inputVoList, vo)
	}
	paramVo.Inputs = inputVoList

	// 3、查询主动平衡输出参数
	outputList := s.handleCourtsOutputList(ctx, courtsId)

	// 处理台区平衡控制值
	s.calculateCourtsCounts(paramVo, outputList)

	// 设置线路值为0
	paramVo.LineValue = 0

	// 台区总的调节
	paramVo.Counts = paramVo.Counts + paramVo.LineValue

	// 分配调节值
	if paramVo.CourtsValue != 0 {
		balanceOutput := s.getStoredBalanceOutput(outputList)
		if balanceOutput != nil {
			counts := paramVo.Counts
			balanceOutput.TargetValue = counts
			balanceOutput.RealValue = counts

			if balanceOutput.DownValue <= counts && counts <= balanceOutput.UpValue {
				balanceOutput.Deviation = 0
			} else {
				var controlledDeviation float32
				if counts > 0 {
					controlledDeviation = counts - balanceOutput.UpValue
				} else if counts < 0 {
					controlledDeviation = counts - balanceOutput.DownValue
				} else {
					controlledDeviation = 0
				}
				balanceOutput.Deviation = controlledDeviation
			}
		}
	}
	paramVo.Outputs = outputList

	return paramVo, nil
}

// getHistoryCourtsParam 获取台区历史参数
func (s *balanceConfigService) getHistoryCourtsParam(ctx context.Context, paramVo *api.BalanceParamVo, balanceManager *api.BalanceManager) {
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

// handleCourtsOutputList 处理台区输出列表
func (s *balanceConfigService) handleCourtsOutputList(ctx context.Context, areaId string) []*api.BalanceOutput {
	balanceOutputs := make([]*api.BalanceOutput, 0)

	// 创建储能、光伏、充电桩输出
	storage := s.genBalanceOutput("STORAGE_DEVICE", areaId)
	photoVoltaicDevice := s.genBalanceOutput("PHOTO_VOLTAIC_DEVICE", areaId)
	chotoVoltaicDevice := s.genBalanceOutput("CHARGING_PILE", areaId)

	balanceOutputs = append(balanceOutputs, storage, photoVoltaicDevice, chotoVoltaicDevice)

	// 获取调节范围信息
	rangeInfo, err := s.yfkAdapter.GetRangeById(ctx, "", areaId)
	if err != nil || rangeInfo == nil {
		return balanceOutputs
	}

	// STORAGE_DEVICE 储能
	storage.UpValue = rangeInfo.StorageUpper
	storage.DownValue = rangeInfo.StorageLower
	storage.ControlAreaType = "STORAGE_DEVICE"

	// 光伏发电 PHOTO_VOLTAIC_DEVICE
	photoVoltaicDevice.UpValue = rangeInfo.PhotovoltaicUpper
	photoVoltaicDevice.DownValue = rangeInfo.PhotovoltaicLower
	photoVoltaicDevice.ControlAreaType = "PHOTO_VOLTAIC_DEVICE"

	// 充电桩 CHARGING_PILE
	chotoVoltaicDevice.UpValue = rangeInfo.ChargingPileGunUpper
	chotoVoltaicDevice.DownValue = rangeInfo.ChargingPileGunLower
	chotoVoltaicDevice.ControlAreaType = "CHARGING_PILE"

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
