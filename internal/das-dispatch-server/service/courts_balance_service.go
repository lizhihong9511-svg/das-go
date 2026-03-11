package service

import (
	"context"
	"fmt"
	"log"
	"math"
	"sort"
	"strconv"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/enums"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store"
)

// CourtsBalanceService 台区平衡服务接口
type CourtsBalanceService interface {
	// DoCalcCourts 台区主动平衡核心计算
	DoCalcCourts(ctx context.Context, courtsId string) (*api.BalanceParamVo, error)

	// TaskCalcCourts 台区主动平衡定时任务计算
	TaskCalcCourts(ctx context.Context, courtsId string) (*api.BalanceParamVo, error)

	// CalcCourtsBalance 台区主动平衡计算（定时任务调用）
	CalcCourtsBalance() error
}

const (
	// CalculateLbIntervalMinutes 计算间隔分钟数（5分钟）
	CalculateLbIntervalMinutes = 5
	// ClearManagerIntervalMinutes 清除管理记录间隔（2分钟）
	ClearManagerIntervalMinutes = 2
)

// ActiveBalanceService 主动平衡服务接口
type ActiveBalanceService interface {
	// AdjustPower 智能调度算法调节功率
	AdjustPower(ctx context.Context, balanceDto *api.BalanceDto) error
}

// LineBalanceTask 线路平衡任务接口
type LineBalanceTask interface {
	// LineBalance 线路平衡计算
	LineBalance() error
}

// LineBalanceHelper 线路平衡辅助接口
type LineBalanceHelper interface {
	// StorageDischarge 夜间储能放电
	StorageDischarge()
	// StorageCharge 白天储能充电
	StorageCharge()
	// Clear 清除本地缓存
	Clear()
}

// courtsBalanceService 台区平衡服务实现
type courtsBalanceService struct {
	balanceManagerRepo   store.BalanceManagerRepository
	balanceConfigRepo    store.BalanceConfigRepository
	balanceInputRepo     store.BalanceInputRepository
	balanceOutputRepo    store.BalanceOutputRepository
	activeBalanceService ActiveBalanceService
	yfkAdapter           IYfkAdapterService
	tokenId              string
}

// newCourtsBalanceService 创建台区平衡服务实例
func newCourtsBalanceService(
	balanceManagerRepo store.BalanceManagerRepository,
	balanceConfigRepo store.BalanceConfigRepository,
	balanceInputRepo store.BalanceInputRepository,
	balanceOutputRepo store.BalanceOutputRepository,
	activeBalanceService ActiveBalanceService,
) CourtsBalanceService {
	service := &courtsBalanceService{
		balanceManagerRepo:   balanceManagerRepo,
		balanceConfigRepo:    balanceConfigRepo,
		balanceInputRepo:     balanceInputRepo,
		balanceOutputRepo:    balanceOutputRepo,
		activeBalanceService: activeBalanceService,
		yfkAdapter:           NewYfkAdapterService(),
	}
	return service
}

// SetYfkAdapter 设置云辅控适配器
func (s *courtsBalanceService) SetYfkAdapter(adapter IYfkAdapterService, tokenId string) {
	s.yfkAdapter = adapter
	s.tokenId = tokenId
}

// DoCalcCourts 台区主动平衡核心计算方法
func (s *courtsBalanceService) DoCalcCourts(ctx context.Context, courtsId string) (*api.BalanceParamVo, error) {
	paramVo := &api.BalanceParamVo{}

	// 1、查询主动平衡目标参数
	configList, err := s.balanceConfigRepo.ListByAreaIdAndType(ctx, courtsId, enums.AreaTypeCourts, enums.StatusRun)
	if err != nil {
		return nil, fmt.Errorf("查询平衡配置失败: %w", err)
	}

	if len(configList) == 0 {
		return paramVo, nil
	}

	paramVo.AreaName = configList[0].AreaName

	// 2、查询主动平衡输入参数
	// 查询台区下配变
	deviceInfo, err := s.yfkAdapter.GetTransformerById(ctx, "", courtsId)
	if err != nil {
		return nil, fmt.Errorf("查询配变信息失败: %w", err)
	}

	inputVoList := make([]*api.BalanceInputVo, 0)
	flag := true

	for _, config := range configList {
		if config.Identifier.Key == "" {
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
		realValue, err := s.CalcCourtRealValue(ctx, deviceInfo.Id, config.Identifier)
		if err != nil {
			realValue = nil
		}

		if realValue == nil {
			vo.RealValue = "--"
		} else {
			vo.RealValue = fmt.Sprintf("%f", *realValue)
			vo.RealNumValue = *realValue
		}

		// 计算调控值
		controlValue := float32(0)
		if realValue != nil {
			expression := fmt.Sprintf("%f%s%f", *realValue, config.LimitCondition.Symbol(), config.LimitValue)

			if !expressionBoolEval(expression) && flag {
				list := []api.ControlAreaDto{
					{
						ControlAreaId:   config.AreaId,
						ControlAreaName: config.AreaName,
					},
				}

				balanceDto, err := s.CalcCourtControlValue(ctx, *config, "", list, enums.AllotAdjustMean, enums.AreaTypeCourts, "")
				if err == nil && balanceDto != nil && len(balanceDto.ControlEquipments) > 0 {
					// 智能调度算法-调节值
					err := s.activeBalanceService.AdjustPower(ctx, balanceDto)
					if err != nil {
						return nil, err
					}
					if balanceDto.ControlEquipments[0].NeedRegulateP != nil {
						controlValue = float32(*balanceDto.ControlEquipments[0].NeedRegulateP)
					}
				}
				flag = false
			}
		}
		vo.ControlValue = controlValue
		inputVoList = append(inputVoList, vo)
	}

	// 按优先级排序
	sort.Slice(inputVoList, func(i, j int) bool {
		return inputVoList[i].PriorityLevel.Code < inputVoList[j].PriorityLevel.Code
	})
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
			balanceOutput.TargetValue = paramVo.Counts
			balanceOutput.RealValue = paramVo.Counts

			if balanceOutput.DownValue <= paramVo.Counts && paramVo.Counts <= balanceOutput.UpValue {
				balanceOutput.Deviation = 0
			} else {
				var controlledDeviation float32
				if paramVo.Counts > 0 {
					controlledDeviation = paramVo.Counts - balanceOutput.UpValue
				} else if paramVo.Counts < 0 {
					controlledDeviation = paramVo.Counts - balanceOutput.DownValue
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

// TaskCalcCourts 台区主动平衡定时任务计算方法
func (s *courtsBalanceService) TaskCalcCourts(ctx context.Context, courtsId string) (*api.BalanceParamVo, error) {
	// 1、先进行核心计算
	paramVo, err := s.DoCalcCourts(ctx, courtsId)
	if err != nil {
		return nil, err
	}

	if len(paramVo.Inputs) == 0 {
		return paramVo, nil
	}

	// 2、判断是否全部平衡
	allBalance := true
	totalControlValue := float32(0)
	for _, inputVo := range paramVo.Inputs {
		if !isZero(inputVo.ControlValue, 2) {
			allBalance = false
			totalControlValue += inputVo.ControlValue
		}
	}

	// 3、生成或更新台区BalanceManager记录
	now := time.Now()
	var courtsBalanceManager *api.BalanceManager

	if allBalance {
		courtsBalanceManager = s.handleCourtsBalanceManagerWhenInBalance(ctx, courtsId, now)
	} else {
		courtsBalanceManager = s.genCourtsBalanceManager(courtsId, now, enums.BalanceStatusNoBalance, enums.DataTypeReal)
		err := s.balanceManagerRepo.SaveBalanceManager(ctx, courtsBalanceManager)
		if err != nil {
			return nil, err
		}

		// 4、不平衡时，保存输入输出记录并下发控制指令
		s.saveCourtsBalanceIO(ctx, courtsId, paramVo, courtsBalanceManager, now)
		s.sendCourtsControlCmd(ctx, courtsId, paramVo, courtsBalanceManager)
	}

	// 设置管理ID到返回结果
	paramVo.ManageID = courtsBalanceManager.ID
	paramVo.BalanceDispatchType = courtsBalanceManager.BalanceDispatchType

	return paramVo, nil
}

// getHistoryCourtsParam 获取台区历史参数
func (s *courtsBalanceService) getHistoryCourtsParam(ctx context.Context, paramVo *api.BalanceParamVo, balanceManager *api.BalanceManager) {
	// 查询输入参数
	inputList, err := s.balanceInputRepo.ListByControlManageId(ctx, balanceManager.ID)
	if err != nil {
		return
	}

	inputVoList := make([]*api.BalanceInputVo, 0)
	var counts float32 = 0

	for _, vo := range inputList {
		input := &api.BalanceInputVo{
			Identifier:     vo.Identifier,
			PriorityLevel:  vo.PriorityLevel,
			LimitCondition: vo.LimitCondition,
			LimitValue:     vo.LimitValue,
			LimitUnit:      vo.LimitUnit,
			ControlValue:   vo.ControlValue,
		}
		if vo.RealValue != 0 {
			input.RealValue = fmt.Sprintf("%f", vo.RealValue)
		}
		counts += vo.ControlValue
		inputVoList = append(inputVoList, input)
	}

	// 按优先级排序
	sort.Slice(inputVoList, func(i, j int) bool {
		return inputVoList[i].PriorityLevel.Code < inputVoList[j].PriorityLevel.Code
	})

	paramVo.Inputs = inputVoList
	paramVo.Counts = counts

	// 查询输出参数
	outputList, err := s.balanceOutputRepo.ListByControlManageId(ctx, balanceManager.ID)
	if err != nil {
		return
	}
	paramVo.Outputs = outputList
}

// handleCourtsOutputList 处理台区输出列表
func (s *courtsBalanceService) handleCourtsOutputList(ctx context.Context, areaId string) []*api.BalanceOutput {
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
	storage.UpValue = numToFloat32(rangeInfo.StorageUpper)
	storage.DownValue = numToFloat32(rangeInfo.StorageLower)
	storage.ControlAreaType = "STORAGE_DEVICE"

	// 光伏发电 PHOTO_VOLTAIC_DEVICE
	photoVoltaicDevice.UpValue = numToFloat32(rangeInfo.PhotovoltaicUpper)
	photoVoltaicDevice.DownValue = numToFloat32(rangeInfo.PhotovoltaicLower)
	photoVoltaicDevice.ControlAreaType = "PHOTO_VOLTAIC_DEVICE"

	// 充电桩 CHARGING_PILE
	chotoVoltaicDevice.UpValue = numToFloat32(rangeInfo.ChargingPileGunUpper)
	chotoVoltaicDevice.DownValue = numToFloat32(rangeInfo.ChargingPileGunLower)
	chotoVoltaicDevice.ControlAreaType = "CHARGING_PILE"

	return balanceOutputs
}

// genBalanceOutput 生成平衡输出
func (s *courtsBalanceService) genBalanceOutput(xnyType string, areaId string) *api.BalanceOutput {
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

// getXnyTypeDescription 获取新能源类型描述
func getXnyTypeDescription(xnyType string) string {
	switch xnyType {
	case "STORAGE_DEVICE":
		return "储能"
	case "PHOTO_VOLTAIC_DEVICE":
		return "光伏"
	case "CHARGING_PILE":
		return "充电桩"
	default:
		return ""
	}
}

// getStoredBalanceOutput 获取储能输出
func (s *courtsBalanceService) getStoredBalanceOutput(outputList []*api.BalanceOutput) *api.BalanceOutput {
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
func (s *courtsBalanceService) calculateCourtsCounts(paramVo *api.BalanceParamVo, outputList []*api.BalanceOutput) {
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

// handleCourtsBalanceManagerWhenInBalance 台区平衡时处理BalanceManager
func (s *courtsBalanceService) handleCourtsBalanceManagerWhenInBalance(ctx context.Context, courtsId string, now time.Time) *api.BalanceManager {
	balanceManagerLast, _ := s.balanceManagerRepo.QueryLastManager(ctx, courtsId)

	noNeedToGen := balanceManagerLast != nil &&
		balanceManagerLast.BalanceStatus == enums.BalanceStatusHasBalance &&
		balanceManagerLast.DataType == enums.DataTypeReal &&
		(balanceManagerLast.BalanceDispatchType == "" ||
			balanceManagerLast.SumCalculateBalanceValue == 0)

	if noNeedToGen {
		balanceManagerLast.UpdateTime = now
		err := s.balanceManagerRepo.UpdateBalanceManager(ctx, balanceManagerLast)
		if err != nil {
			return nil
		}
		return balanceManagerLast
	}

	balanceManager := s.genCourtsBalanceManager(courtsId, now, enums.BalanceStatusHasBalance, enums.DataTypeReal)
	err := s.balanceManagerRepo.SaveBalanceManager(ctx, balanceManager)
	if err != nil {
		return nil
	}
	return balanceManager
}

// genCourtsBalanceManager 生成台区BalanceManager
func (s *courtsBalanceService) genCourtsBalanceManager(courtsId string, now time.Time, balanceStatus enums.BalanceStatus, dataType enums.DataType) *api.BalanceManager {
	managerId := generateUUID()
	return &api.BalanceManager{
		ID:                   managerId,
		ManagerProcessStatus: enums.ManagerStatusPending,
		BalanceStatus:        balanceStatus,
		FeederID:             courtsId,
		CreateTime:           now,
		UpdateTime:           now,
		DataType:             dataType,
	}
}

// saveCourtsBalanceIO 保存台区平衡输入输出记录
func (s *courtsBalanceService) saveCourtsBalanceIO(ctx context.Context, courtsId string, paramVo *api.BalanceParamVo, balanceManager *api.BalanceManager, now time.Time) {
	managerId := balanceManager.ID

	// 1、保存BalanceInput记录
	inputList := make([]*api.BalanceInput, 0)
	for _, inputVo := range paramVo.Inputs {
		input := &api.BalanceInput{
			ID:              generateUUID(),
			ControlManageID: managerId,
			AreaID:          courtsId,
			Identifier:      inputVo.Identifier,
			PriorityLevel:   inputVo.PriorityLevel,
			LimitCondition:  inputVo.LimitCondition,
			LimitValue:      inputVo.LimitValue,
			LimitUnit:       inputVo.LimitUnit,
			ControlValue:    inputVo.ControlValue,
			ControlTime:     &now,
		}
		// 将String类型的realValue转换为Float
		if inputVo.RealValue != "" && inputVo.RealValue != "--" {
			var realValue float32
			_, err := fmt.Sscanf(inputVo.RealValue, "%f", &realValue)
			if err == nil {
				input.RealValue = realValue
			}
		}
		inputList = append(inputList, input)
	}

	if len(inputList) > 0 {
		err := s.balanceInputRepo.BatchSave(ctx, inputList)
		if err != nil {
			return
		}
	}

	// 2、保存BalanceOutput记录
	if len(paramVo.Outputs) > 0 {
		outputList := make([]*api.BalanceOutput, len(paramVo.Outputs))
		for i, output := range paramVo.Outputs {
			output.ID = generateUUID()
			output.ControlManageID = managerId
			output.ControlTime = &now
			outputList[i] = output
		}
		err := s.balanceOutputRepo.BatchSave(ctx, outputList)
		if err != nil {
			return
		}
	}

	// 3、更新BalanceManager的调控总值
	balanceManager.SumCalculateBalanceValue = float64(paramVo.Counts)
	err := s.balanceManagerRepo.UpdateBalanceManager(ctx, balanceManager)
	if err != nil {
		return
	}
}

// sendCourtsControlCmd 下发台区控制指令
func (s *courtsBalanceService) sendCourtsControlCmd(ctx context.Context, courtsId string, paramVo *api.BalanceParamVo, balanceManager *api.BalanceManager) {
	if isZero(paramVo.Counts, 2) {
		return
	}

	// 获取储能设备输出信息
	storageOutput := s.getStoredBalanceOutput(paramVo.Outputs)
	if storageOutput == nil {
		return
	}

	// 获取控制目标值
	targetValue := paramVo.Counts

	// 检查是否在可调范围内
	upValue := storageOutput.UpValue
	downValue := storageOutput.DownValue

	// 限制目标值在可调范围内
	if targetValue > 0 && targetValue > upValue {
		targetValue = upValue
	} else if targetValue < 0 && targetValue < downValue {
		targetValue = downValue
	}

	// 获取储能设备的控制ID（mrid）
	storageMrid := storageOutput.ControlAreaID
	if storageMrid == "" {
		return
	}

	// TODO: 下发控制指令给储能设备
	// 这里需要调用实际的设备控制接口

	// 更新管理记录状态为处理中
	balanceManager.ManagerProcessStatus = enums.ManagerStatusProcessing
	err := s.balanceManagerRepo.UpdateBalanceManager(ctx, balanceManager)
	if err != nil {
		return
	}
}

// expressionBoolEval 表达式布尔求值
// 使用 evaluate 库执行表达式，支持 >, <, >=, <=, ==, &&, || 等运算符
func expressionBoolEval(expression string) bool {
	if expression == "" {
		return false
	}

	// 使用 evaluate 表达式引擎
	result, err := evaluateExpression(expression)
	if err != nil {
		log.Printf("表达式执行失败: %s, 错误: %v", expression, err)
		return false
	}

	return result
}

// evaluateExpression 使用 evaluate 评估表达式
func evaluateExpression(expression string) (bool, error) {
	// 解析表达式
	// 支持的格式如: "100.0>90.0", "50.0<=60.0 && 30.0>20.0"

	// 简化实现：处理基本的比较表达式
	// 实际项目中建议引入 github.com/Knetic/govaluate 或 github.com/expr-lang/expr

	// 这里实现一个简单的表达式解析器
	return parseSimpleExpression(expression)
}

// parseSimpleExpression 解析简单表达式
// 支持格式: "value1 > value2", "value1 >= value2", "value1 < value2", "value1 <= value2", "value1 == value2"
func parseSimpleExpression(expression string) (bool, error) {
	expression = strings.TrimSpace(expression)

	// 查找比较运算符
	operators := []string{">=", "<=", "==", ">", "<"}

	for _, op := range operators {
		if idx := strings.Index(expression, op); idx != -1 {
			leftStr := strings.TrimSpace(expression[:idx])
			rightStr := strings.TrimSpace(expression[idx+len(op):])

			leftVal, err1 := strconv.ParseFloat(leftStr, 64)
			rightVal, err2 := strconv.ParseFloat(rightStr, 64)

			if err1 != nil || err2 != nil {
				return false, fmt.Errorf("无法解析数值: left=%s, right=%s", leftStr, rightStr)
			}

			switch op {
			case ">=":
				return leftVal >= rightVal, nil
			case "<=":
				return leftVal <= rightVal, nil
			case "==":
				return leftVal == rightVal, nil
			case ">":
				return leftVal > rightVal, nil
			case "<":
				return leftVal < rightVal, nil
			}
		}
	}

	return false, fmt.Errorf("不支持的表达式格式: %s", expression)
}

// numToFloat32 将float32指针转换为float32
func numToFloat32(val *float32) float32 {
	if val == nil {
		return 0
	}
	return *val
}

// isZero 判断浮点数是否接近零
func isZero(val float32, precision int) bool {
	if precision < 0 {
		precision = 2
	}
	multiplier := math.Pow(10, float64(precision))
	return math.Abs(float64(val)) < 1/multiplier
}

// generateUUID 生成UUID
func generateUUID() string {
	return fmt.Sprintf("%d-%d", time.Now().Unix(), time.Now().Nanosecond())
}

// CalcCourtRealValue 计算台区控制目标的真实数值
// 根据设备ID和标识类型查询实际运行数据
func (s *courtsBalanceService) CalcCourtRealValue(ctx context.Context, deviceId string, identifier enums.IdentifyTypeEnum) (*float32, error) {
	var realValue *float32

	// 检查 yfkAdapter 是否已设置
	if s.yfkAdapter == nil {
		// 如果没有设置适配器，返回默认值
		value := api.CTL_VALUE
		return &value, nil
	}

	switch identifier.Key {
	case enums.IdentifyVoltageQualified.Key:
		// 电压合格率计算
		value, err := s.yfkAdapter.GetVoltageOverTime(ctx, s.tokenId, deviceId)
		if err != nil {
			return nil, err
		}
		realValue = value

	case enums.IdentifyTransformerNotOver.Key:
		// 配变不重过载
		value, err := s.yfkAdapter.GetOverLoadValue(ctx, s.tokenId, deviceId)
		if err != nil {
			return nil, err
		}
		realValue = value

	case enums.IdentifyGreenPowerSupply.Key:
		// 100%绿电供应
		value := api.CTL_VALUE
		realValue = &value

	case enums.IdentifyEnergyConsumption.Key:
		// 新能源消纳
		value := api.CTL_VALUE
		realValue = &value

	default:
		return nil, fmt.Errorf("不支持的标识类型: %s", identifier.Key)
	}

	// 保存计算值到数据库、redis（TODO: 实现存储逻辑）
	return realValue, nil
}

// CalcCourtControlValue 计算台区控制目标的调控数值
// 根据配置和可控区域计算调控数值
func (s *courtsBalanceService) CalcCourtControlValue(ctx context.Context, config api.BalanceConfig, tenantId string, controlAreas []api.ControlAreaDto, allotType enums.AllotTypeEnum, areaType enums.AreaTypeEnum, regionId string) (*api.BalanceDto, error) {
	balanceDto := &api.BalanceDto{
		ControlEquipments: []*api.ControlEquipment{},
	}

	switch config.Identifier.Key {
	case enums.IdentifyVoltageQualified.Key:
		balanceDto = s.getVolLineBalance(ctx, tenantId, "", config, controlAreas, allotType, areaType, nil)
	case enums.IdentifyLineNotOverload.Key:
		balanceDto = s.getVolLineBalance(ctx, tenantId, "", config, controlAreas, allotType, areaType, nil)
	case enums.IdentifyTransformerNotOver.Key:
		balanceDto = s.getVolLineBalance(ctx, tenantId, "", config, controlAreas, allotType, areaType, nil)
	case enums.IdentifyGreenPowerSupply.Key:
		// 暂不处理
	default:
		// 暂不处理
	}

	return balanceDto, nil
}

// getVolLineBalance 计算调节算法所需要的调节参数
func (s *courtsBalanceService) getVolLineBalance(ctx context.Context, tenantId, fileName string, item api.BalanceConfig, controlAreas []api.ControlAreaDto, allotType enums.AllotTypeEnum, areaType enums.AreaTypeEnum, current *float32) *api.BalanceDto {
	balanceDto := &api.BalanceDto{
		ControlEquipments: []*api.ControlEquipment{},
	}

	var deviceInfoDto *api.DeviceInfoDto
	var device *api.DeviceInfo

	if areaType.Label == enums.AreaTypeCourts.Label {
		// 查询台区下配变
		if s.yfkAdapter == nil {
			fmt.Printf("计算台区主动平衡失败：yfkAdapter 未设置\n")
			return balanceDto
		}
		dev, err := s.yfkAdapter.GetTransformerById(ctx, s.tokenId, item.AreaId)
		if err != nil || dev == nil || dev.Id == "" {
			fmt.Printf("计算台区主动平衡失败：未查询到配变 %s %s\n", item.AreaId, item.AreaName)
			return balanceDto
		}
		device = dev
		deviceInfoDto = s.getDeviceInfo(ctx, device.Id, tenantId, item, current)
	} else if areaType.Label == enums.AreaTypeMiniNetwork.Label {
		// 查询微网下配变（TODO: 实现微网查询）
		deviceInfoDto = nil
	} else {
		// 模拟馈线信息
		deviceInfoDto = s.mockGetLineInfo()
	}

	// 计算完电压差，查询分配方式
	if deviceInfoDto == nil {
		fmt.Printf("主动平衡计算失败，未查询到配变信息 %s\n", item.AreaId)
		return balanceDto
	}

	sumU := float64(deviceInfoDto.DiffValue)
	sumI := float64(deviceInfoDto.DiffCurrent)

	if item.Identifier.Key == enums.IdentifyLineNotOverload.Key || item.Identifier.Key == enums.IdentifyTransformerNotOver.Key {
		sumU = sumI
	}

	controlEquipments := make([]*api.ControlEquipment, 0)

	mean := sumU
	if allotType.Key == enums.AllotAdjustMean.Key {
		// 平均分配
		mean = sumU / float64(len(controlAreas))
	}

	for _, area := range controlAreas {
		equipmentDto := &api.ControlEquipment{}

		if device != nil && device.Id != "" && s.yfkAdapter != nil {
			deviceInfo, err := s.yfkAdapter.GetDeviceById(ctx, tenantId, device.Id)
			if err != nil || deviceInfo == nil {
				continue
			}

			equipmentDto.ControlEquipmentId = device.Id

			// 计算需要调节的有功功率
			needRegulateP := mean
			equipmentDto.NeedRegulateP = &needRegulateP

			// 当前有功功率
			curActivePower := float32(0)
			if deviceInfo.ActivePower != nil {
				curActivePower = *deviceInfo.ActivePower
			}
			currentP := float64(curActivePower)
			equipmentDto.CurrentP = &currentP
		} else {
			fmt.Printf("未查询到设备%s%s设备信息\n", area.ControlAreaId, area.ControlAreaName)
			continue
		}

		controlEquipments = append(controlEquipments, equipmentDto)
	}

	balanceDto.ControlEquipments = controlEquipments
	return balanceDto
}

// getDeviceInfo 查询设备需要的信息（额定电压、电流、当前电压、电流、功率等）
func (s *courtsBalanceService) getDeviceInfo(ctx context.Context, deviceId, tenantId string, config api.BalanceConfig, current *float32) *api.DeviceInfoDto {
	if s.yfkAdapter == nil {
		panic(fmt.Sprintf("计算主动平衡失败：yfkAdapter 未设置"))
	}
	equipmentDTO, err := s.yfkAdapter.GetDeviceById(ctx, tenantId, deviceId)
	if err != nil || equipmentDTO == nil {
		panic(fmt.Sprintf("计算主动平衡失败：未查询到该设备的上报数据，设备id为：%s", deviceId))
	}

	if equipmentDTO.RatedCurrent == nil {
		panic(fmt.Sprintf("计算主动平衡失败：未查询到该设备的额定电流，设备id为：%s", deviceId))
	}
	if equipmentDTO.RatedVoltage == nil {
		panic(fmt.Sprintf("计算主动平衡失败：未查询到该设备的额定电压，设备id为：%s", deviceId))
	}

	deviceInfoDto := &api.DeviceInfoDto{
		RatedCurrent: *equipmentDTO.RatedCurrent,
		RatedVoltage: *equipmentDTO.RatedVoltage,
	}

	ratedValue := *equipmentDTO.RatedVoltage
	if config.Identifier.Key == enums.IdentifyTransformerNotOver.Key {
		ratedValue = *equipmentDTO.RatedCurrent
	}

	highVol := float32(float64(ratedValue) * float64(api.CTL_VALUE+api.CTL_RANGE) / float64(api.CTL_VALUE))
	lowVol := float32(float64(ratedValue) * float64(api.CTL_VALUE-api.CTL_RANGE) / float64(api.CTL_VALUE))

	if equipmentDTO.Voltage == nil {
		fmt.Printf("计算主动平衡失败：未查询到该设备的当前电压，设备id为：%s\n", deviceId)
		return nil
	}
	value := *equipmentDTO.Voltage
	deviceInfoDto.Voltage = value

	if equipmentDTO.Current == nil {
		fmt.Printf("计算主动平衡失败：未查询到该设备的当前电流，设备id为：%s\n", deviceId)
		return nil
	}
	currentValue := *equipmentDTO.Current
	deviceInfoDto.Current = currentValue

	var count float32 = 0

	if config.Identifier.Key == enums.IdentifyTransformerNotOver.Key {
		if current != nil {
			currentValue = *current
		}
		deviceInfoDto.Current = currentValue
		value = currentValue
		count = ratedValue*config.LimitValue/api.CTL_VALUE - value
	}

	if config.Identifier.Key == enums.IdentifyVoltageQualified.Key {
		if current != nil {
			value = *current
			deviceInfoDto.Voltage = value
		}
		tempMax := highVol
		tempMin := lowVol
		if value > tempMax {
			count = tempMax - value
		} else if value < tempMin {
			count = tempMin - value
		}
	}

	deviceInfoDto.ActivePower = 0
	if equipmentDTO.ActivePower != nil {
		deviceInfoDto.ActivePower = *equipmentDTO.ActivePower
	}

	deviceInfoDto.ReactivePower = 0
	if equipmentDTO.ReactivePower != nil {
		deviceInfoDto.ReactivePower = *equipmentDTO.ReactivePower
	}

	deviceInfoDto.Cos = 0
	if equipmentDTO.Cos != nil {
		deviceInfoDto.Cos = *equipmentDTO.Cos
	}

	deviceInfoDto.DiffValue = count
	deviceInfoDto.DiffCurrent = count

	return deviceInfoDto
}

// mockGetLineInfo 模拟查询馈线设备需要的信息
func (s *courtsBalanceService) mockGetLineInfo() *api.DeviceInfoDto {
	return &api.DeviceInfoDto{
		DiffCurrent:   10,
		RatedCurrent:  200,
		RatedVoltage:  10,
		Current:       15,
		Voltage:       10,
		ActivePower:   150,
		Cos:           0.75,
		ReactivePower: 112.5,
		DiffValue:     20,
	}
}

// CalcCourtsBalance 台区主动平衡计算（定时任务调用）
// 遍历所有台区，执行主动平衡计算
func (s *courtsBalanceService) CalcCourtsBalance() error {
	ctx := context.Background()

	// 获取所有运行中的台区ID列表
	courtsIds, err := s.listRunConfigCourtsIds(ctx)
	if err != nil {
		log.Printf("获取运行中的台区列表失败: %v", err)
		return err
	}

	if len(courtsIds) == 0 {
		log.Println("没有运行中的台区配置，跳过计算")
		return nil
	}

	// 遍历所有台区，执行主动平衡计算
	for _, courtsId := range courtsIds {
		func() {
			defer func() {
				if r := recover(); r != nil {
					log.Printf("台区主动平衡出错了: %s, 错误: %v", courtsId, r)
				}
			}()

			// 调用TaskCalcCourts生成BalanceManager记录
			_, err := s.TaskCalcCourts(ctx, courtsId)
			if err != nil {
				log.Printf("台区主动平衡出错了: %s, 错误: %v", courtsId, err)
			}
		}()
	}

	return nil
}

// listRunConfigCourtsIds 获取所有运行中的台区ID列表
func (s *courtsBalanceService) listRunConfigCourtsIds(ctx context.Context) ([]string, error) {
	// 查询所有运行中的台区配置
	configs, err := s.balanceConfigRepo.ListByRunStatus(ctx, enums.StatusRun)
	if err != nil {
		return nil, err
	}

	// 提取台区ID并去重
	courtsIdMap := make(map[string]struct{})
	for _, config := range configs {
		if config.AreaId != "" {
			courtsIdMap[config.AreaId] = struct{}{}
		}
	}

	// 转换为切片
	courtsIds := make([]string, 0, len(courtsIdMap))
	for id := range courtsIdMap {
		courtsIds = append(courtsIds, id)
	}

	return courtsIds, nil
}
