package service

import (
	"context"
	"fmt"
	"strings"

	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/enums"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store"
)

// BalanceConfigService 主动平衡配置服务接口
type BalanceConfigService interface {
	// GetBalanceConfig 获取所有配置（保留原有方法）
	//GetBalanceConfig() ([]*api.BalanceConfig, error)

	// GetConfigByAreaId 根据区域ID获取配置列表
	GetConfigByAreaId(ctx context.Context, areaId string) ([]*api.BalanceConfig, error)

	// SaveConfig 保存控制参数配置
	SaveConfig(ctx context.Context, configs []*api.BalanceConfig, regionId string) error

	// GetLastParam 查询最新主动平衡参数
	GetLastParam(ctx context.Context, areaId string, areaType enums.AreaTypeEnum) (*api.BalanceParamVo, error)
}

// balanceConfigService 实现类
type balanceConfigService struct {
	configRepo store.BalanceConfigRepository
	inputRepo  store.BalanceInputRepository
	outputRepo store.BalanceOutputRepository
}

// NewBalanceConfigService 创建主动平衡配置服务
func newBalanceConfigService(configRepo store.BalanceConfigRepository, inputRepo store.BalanceInputRepository, outputRepo store.BalanceOutputRepository) BalanceConfigService {
	return &balanceConfigService{
		configRepo: configRepo,
		inputRepo:  inputRepo,
		outputRepo: outputRepo,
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
	for _, config := range configs {
		config.RegionID = regionId
	}
	return s.configRepo.SaveConfig(ctx, configs)
}

// GetLastParam 查询最新主动平衡参数
// 根据区域ID和区域类型查询最新的平衡配置参数
func (s *balanceConfigService) GetLastParam(ctx context.Context, areaId string, areaType enums.AreaTypeEnum) (*api.BalanceParamVo, error) {
	// 参数校验
	if strings.TrimSpace(areaId) == "" {
		return nil, fmt.Errorf("缺少请求参数areaId")
	}

	// 根据区域类型分发处理
	switch areaType {
	case enums.AreaTypeLine:
		return s.getLastParamPlus(ctx, areaId, areaType)
	case enums.AreaTypeCourts, enums.AreaTypeNetwork:
		return s.getCourtsLastParam(ctx, areaId, areaType)
	default:
		return nil, fmt.Errorf("不支持的业务AreaType")
	}
}

// getCourtsLastParam 获取台区的最新参数
func (s *balanceConfigService) getCourtsLastParam(ctx context.Context, areaId string, areaType enums.AreaTypeEnum) (*api.BalanceParamVo, error) {
	paramVo := &api.BalanceParamVo{}

	// 1、查询主动平衡目标参数
	configList, err := s.configRepo.GetBalanceConfig(ctx, areaId, "RUN")
	if err != nil {
		return nil, fmt.Errorf("get balance config failed: %w", err)
	}
	if len(configList) == 0 {
		return paramVo, nil
	}

	// 2、查询主动平衡输入参数
	paramVo.AreaName = configList[0].AreaName

	// 构建输入参数列表
	inputVoList := make([]*api.BalanceInputVo, 0)
	for _, config := range configList {
		vo := &api.BalanceInputVo{
			Identifier:     config.Identifier,
			PriorityLevel:  config.PriorityLevel,
			LimitCondition: config.LimitCondition,
			LimitValue:     config.LimitValue,
			LimitUnit:      config.LimitUnit,
		}

		// 查询当前控制目标的最新值
		input, err := s.inputRepo.GetLatestBalanceInput(ctx, areaId, config.Identifier.Key)
		if err == nil && input != nil {
			vo.RealValue = fmt.Sprintf("%.2f", input.RealValue)
			vo.ControlValue = input.ControlValue
		}

		inputVoList = append(inputVoList, vo)
	}
	paramVo.Inputs = inputVoList

	// 3、查询主动平衡输出参数
	outputList, err := s.outputRepo.FindByAreaId(ctx, areaId)
	if err != nil {
		return nil, err
	}
	paramVo.Outputs = outputList

	return paramVo, nil
}

// getLastParamPlus 获取线路最新参数增强版
func (s *balanceConfigService) getLastParamPlus(ctx context.Context, areaId string, areaType enums.AreaTypeEnum) (*api.BalanceParamVo, error) {
	paramVo := &api.BalanceParamVo{}

	if strings.TrimSpace(areaId) == "" {
		return nil, fmt.Errorf("缺少请求参数areaId")
	}

	// 1、查询主动平衡目标参数
	configList, err := s.configRepo.GetBalanceConfig(ctx, areaId, "RUN")
	if err != nil {
		return nil, fmt.Errorf("get balance config failed: %w", err)
	}
	if len(configList) == 0 {
		return paramVo, nil
	}

	paramVo.AreaName = configList[0].AreaName

	// 收集标识列表
	identifiers := make([]string, 0)
	for _, config := range configList {
		identifiers = append(identifiers, config.Identifier.Key)
	}

	// 查询每个标识的最新输入
	inputList := make([]*api.BalanceInput, 0)
	for _, identify := range identifiers {
		one, err := s.inputRepo.GetLatestBalanceInput(ctx, areaId, identify)
		if err == nil && one != nil {
			inputList = append(inputList, one)
		}
	}

	// 构建配置映射
	keyMap := make(map[string]*api.BalanceConfig)
	for _, config := range configList {
		keyMap[config.Identifier.Key] = config
	}

	inputVoList := make([]*api.BalanceInputVo, 0)
	var counts float32 = 0
	for _, balanceInput := range inputList {
		config := keyMap[balanceInput.Identifier.Key]
		if config == nil {
			continue
		}
		vo := &api.BalanceInputVo{
			Identifier:     balanceInput.Identifier,
			PriorityLevel:  config.PriorityLevel,
			LimitCondition: config.LimitCondition,
			LimitValue:     config.LimitValue,
			LimitUnit:      config.LimitUnit,
		}

		value := balanceInput.RealValue
		vo.RealValue = fmt.Sprintf("%.2f%s", value, config.LimitUnit)
		inputVoList = append(inputVoList, vo)

		counts += balanceInput.ControlValue
	}

	paramVo.Inputs = inputVoList
	paramVo.Counts = counts

	// 3、查询主动平衡输出参数
	if len(inputList) > 0 {
		outputList, err := s.outputRepo.GetBalanceOutputs(ctx, areaId, inputList[0].ControlManageID)
		if err != nil {
			return nil, err
		}
		paramVo.Outputs = outputList
	}

	return paramVo, nil
}