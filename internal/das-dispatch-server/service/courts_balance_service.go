package service

import (
	"context"
	"encoding/json"
	"fmt"
	"git.utapp.cn/das-go/internal/das-dispatch-server/utils"
	"log"
	"math"
	"sort"
	"time"

	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/enums"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store/mqttclient"
)

// CourtsBalanceService 台区平衡服务接口
type CourtsBalanceService interface {
	// DoCalcCourts 台区主动平衡核心计算
	DoCalcCourts(ctx context.Context, courtsId string) (*api.BalanceParamVo, error)

	// TaskCalcCourts 台区主动平衡定时任务计算
	TaskCalcCourts(ctx context.Context, courtsId string) (*api.BalanceParamVo, error)

	// CalcCourtsBalance 台区主动平衡计算（定时任务调用）
	CalcCourtsBalance() error

	// CalcVoltageBalance 计算电压平衡（用于模拟主动平衡）
	CalcVoltageBalance(ctx context.Context, item api.BalanceConfig, controlAreas []api.ControlAreaDto, allotType enums.AllotTypeEnum, areaType enums.AreaTypeEnum, testVoltage float32) (*api.BalanceDto, error)

	// CalcCurrentBalance 计算电流平衡（用于模拟主动平衡）
	CalcCurrentBalance(ctx context.Context, item api.BalanceConfig, controlAreas []api.ControlAreaDto, allotType enums.AllotTypeEnum, areaType enums.AreaTypeEnum, testCurrent float32) (*api.BalanceDto, error)

	// AdjustPowerForBalance 调节功率（用于模拟主动平衡）
	AdjustPowerForBalance(ctx context.Context, balanceDto *api.BalanceDto) error

	// AllocateMockOutputs 模拟试算：把台区总调节值分配到各设备类型（储能/光伏/充电桩），不落库
	AllocateMockOutputs(ctx context.Context, courtsId string, counts float32) []*api.BalanceOutput

	// ListManualControlDevices 查询台区可手动下发的设备清单（储能/光伏/充电桩）
	ListManualControlDevices(ctx context.Context, areaId string) ([]*api.ControlAreaVo, error)

	// SendManualControl 手动下发控制值：逐台直接控制设备本体
	SendManualControl(ctx context.Context, req *api.ManualControlReqVo, token string) (*api.ManualControlResultVo, error)
}

const (
	// CalculateLbIntervalMinutes 计算间隔分钟数（5分钟）
	CalculateLbIntervalMinutes = 5
	// ClearManagerIntervalMinutes 清除管理记录间隔（2分钟）
	ClearManagerIntervalMinutes = 2
	// courtsInProgressTimeoutMinutes 进行中流程的兜底超时分钟数（超时后强制对账并放行下一轮）
	courtsInProgressTimeoutMinutes = 10
	// 回执检测的检测点与截止时间统一见 controlResultCheckOffsets、controlResultTimeout
)

// courtsBalanceService 台区平衡服务实现
type courtsBalanceService struct {
	balanceManagerRepo    store.BalanceManagerRepository
	balanceConfigRepo     store.BalanceConfigRepository
	balanceInputRepo      store.BalanceInputRepository
	balanceOutputRepo     store.BalanceOutputRepository
	balanceControlLogRepo store.BalanceControlLogRepository
	courtsPvLimitRepo     store.CourtsPvLimitRepository
	activeBalanceService  ActiveBalanceService
	yfkAdapter            IYfkAdapterService
	tokenId               string
}

// newCourtsBalanceService 创建台区平衡服务实例
func newCourtsBalanceService(
	balanceManagerRepo store.BalanceManagerRepository,
	balanceConfigRepo store.BalanceConfigRepository,
	balanceInputRepo store.BalanceInputRepository,
	balanceOutputRepo store.BalanceOutputRepository,
	balanceControlLogRepo store.BalanceControlLogRepository,
	courtsPvLimitRepo store.CourtsPvLimitRepository,
	activeBalanceService ActiveBalanceService,

) CourtsBalanceService {
	service := &courtsBalanceService{
		balanceManagerRepo:    balanceManagerRepo,
		balanceConfigRepo:     balanceConfigRepo,
		balanceInputRepo:      balanceInputRepo,
		balanceOutputRepo:     balanceOutputRepo,
		balanceControlLogRepo: balanceControlLogRepo,
		courtsPvLimitRepo:     courtsPvLimitRepo,
		activeBalanceService:  activeBalanceService,
		yfkAdapter:            NewYfkAdapterService(),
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
	// 记录分配方式：设备级下发时用于类型目标到单台设备的分配
	paramVo.Allot = configList[0].Allot

	// 2、查询主动平衡输入参数
	// 查询台区下配变
	deviceInfo, err := s.yfkAdapter.GetTransformerById(ctx, "", courtsId)
	if err != nil {
		return nil, fmt.Errorf("查询配变信息失败: %w", err)
	}

	// 按优先级从高到低遍历：flag 保证只有第一个越限指标产生调节量，
	// 而数据库查询未加排序，若顺序不定则"实际采用的调节量"可能来自低优先级指标
	sort.SliceStable(configList, func(i, j int) bool {
		return configList[i].PriorityLevel.Code < configList[j].PriorityLevel.Code
	})

	inputVoList := make([]*api.BalanceInputVo, 0)
	flag := true
	dataInvalid := false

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
			// 数据无效（质量码非1/查询失败/解析失败）：不能当作 0 处理，
			// 否则会误判为"指标已满足"，进而得出台区已平衡的结论
			vo.RealValue = "--"
			vo.DataInvalid = true
			dataInvalid = true
			log.Printf("台区实时数据无效，跳过该指标判定: 标识=%s, courtsId=%s, deviceId=%s", config.Identifier.Key, courtsId, deviceInfo.Id)
		} else {
			vo.RealValue = fmt.Sprintf("%f", *realValue)
			vo.RealNumValue = *realValue
		}

		// 计算调控值
		controlValue := float32(0)
		if realValue != nil {
			expression := fmt.Sprintf("%f%s%f", *realValue, config.LimitCondition.Symbol(), config.LimitValue)

			if !utils.ExpressionBoolEval(expression) && flag {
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
					if balanceDto.ControlEquipments[0].NeedRegulateP != 0 {
						controlValue = float32(balanceDto.ControlEquipments[0].NeedRegulateP)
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
	paramVo.DataInvalid = dataInvalid

	// 3、查询主动平衡输出参数
	outputList := s.handleCourtsOutputList(ctx, courtsId)

	// 处理台区平衡控制值
	s.calculateCourtsCounts(paramVo, outputList)

	// 设置线路值为0
	paramVo.LineValue = 0

	// 台区总的调节
	paramVo.Counts = paramVo.CourtsValue + paramVo.LineValue

	// 分配调节值（阶段3：多设备分配——储能优先吸收，余量依次分摊给光伏/充电桩）
	if paramVo.Counts != 0 {
		s.allocateCourtsOutputs(outputList, paramVo.Counts)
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

	// 2、数据有效性守卫
	// 数据无效的指标只跳过其自身判定，不影响其余指标：
	// 调节量本就按单个指标独立计算（CalcCourtControlValue 只用当前指标的 config），
	// DoCalcCourts 中也已用 realValue != nil 拦住无效指标，不会污染其他指标。
	// 唯一必须整轮跳过的情况：全部指标都无效，此时没有任何指标参与判定，结论无从得出。
	if paramVo.DataInvalid {
		invalidKeys := make([]string, 0, len(paramVo.Inputs))
		validCount := 0
		for _, inputVo := range paramVo.Inputs {
			if inputVo.DataInvalid {
				invalidKeys = append(invalidKeys, inputVo.Identifier.Key)
				continue
			}
			validCount++
		}
		if validCount == 0 {
			log.Printf("台区全部指标实时数据无效，无可判定指标，本轮跳过: courtsId=%s, 无效标识=%v", courtsId, invalidKeys)
			return paramVo, nil
		}
		log.Printf("台区部分指标实时数据无效，跳过这些指标的判定，其余指标照常判断: courtsId=%s, 无效标识=%v",
			courtsId, invalidKeys)
	}

	// 3、判断是否全部平衡
	allBalance := true
	totalControlValue := float32(0)
	for _, inputVo := range paramVo.Inputs {
		if !isZero(inputVo.ControlValue, 2) {
			allBalance = false
			totalControlValue += inputVo.ControlValue
		}
	}

	// 4、生成或更新台区BalanceManager记录
	now := time.Now()
	var courtsBalanceManager *api.BalanceManager

	if allBalance {
		// 已平衡：将进行中的调节流程收尾为完成（控制已生效）
		s.completeInFlightManagerWhenBalanced(ctx, courtsId, now)
		courtsBalanceManager = s.handleCourtsBalanceManagerWhenInBalance(ctx, courtsId, now)
		// 光伏恢复：本轮已判定平衡，不再需要限功率，若设备侧仍处于限功率状态则恢复满出力
		// 但存在无效指标时恢复满出力等于用不完整数据做撤销动作，故本轮只记录不恢复
		if paramVo.DataInvalid {
			log.Printf("台区判定为已平衡，但存在无效指标，暂不恢复光伏满出力: courtsId=%s", courtsId)
		} else {
			s.restoreCourtsPvLimit(ctx, courtsId, "台区已平衡，恢复光伏满出力")
		}
	} else {
		// 防重入：上一轮调节流程仍在等待回执时跳过本轮，避免重复下发覆盖指令
		if s.isCourtsFlowBusy(ctx, courtsId, now) {
			log.Printf("台区存在进行中的调节流程，本轮跳过下发: courtsId=%s", courtsId)
			return paramVo, nil
		}

		courtsBalanceManager = s.genCourtsBalanceManager(courtsId, now, enums.BalanceStatusNoBalance, enums.DataTypeHistoryPointCount)
		err := s.balanceManagerRepo.SaveBalanceManager(ctx, courtsBalanceManager)
		if err != nil {
			return nil, err
		}

		// 5、不平衡时，保存输入输出记录并下发控制指令
		// 明细保存失败必须中止：本轮若照常下发，设备侧已动作但库里没有明细，
		// 回执聚合与事后追溯都失去依据，只能靠现场记忆还原
		if err := s.saveCourtsBalanceIO(ctx, courtsId, paramVo, courtsBalanceManager, now); err != nil {
			log.Printf("保存台区平衡明细失败，本轮不下发: courtsId=%s, managerId=%s, err=%v",
				courtsId, courtsBalanceManager.ID, err)
			return paramVo, nil
		}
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
	balanceOutputs := make([]*api.BalanceOutput, 0, len(courtsResourceSpecs))

	// 创建储能、光伏、充电桩输出
	storage := s.genBalanceOutput(courtsAreaStorage, areaId)
	photoVoltaicDevice := s.genBalanceOutput(courtsAreaPV, areaId)
	chotoVoltaicDevice := s.genBalanceOutput(courtsAreaCharging, areaId)

	balanceOutputs = append(balanceOutputs, storage, photoVoltaicDevice, chotoVoltaicDevice)

	// 油机：开关关闭时不生成输出，从而不参与分配、不下发、不展示
	var diesel *api.BalanceOutput
	if courtsResourceEnabled(courtsAreaDiesel) {
		diesel = s.genBalanceOutput(courtsAreaDiesel, areaId)
		balanceOutputs = append(balanceOutputs, diesel)
	}

	// 获取调节范围信息
	rangeInfo, err := s.yfkAdapter.GetRangeById(ctx, "", areaId)
	if err != nil || rangeInfo == nil {
		return balanceOutputs
	}

	// StorageDevice 储能
	storage.UpValue = rangeInfo.StorageUpper
	storage.DownValue = rangeInfo.StorageLower
	storage.ControlAreaType = courtsAreaStorage

	// 光伏发电 PhotoVoltaicDevice
	// 光伏物理约束：只能降低出力，不能增加出力，因此上调能力强制为0
	photoVoltaicDevice.UpValue = 0
	photoVoltaicDevice.DownValue = rangeInfo.PhotovoltaicLower
	photoVoltaicDevice.BaseValue = rangeInfo.Photovoltaic
	photoVoltaicDevice.RatedValue = rangeInfo.PhotovoltaicRated
	photoVoltaicDevice.ControlAreaType = courtsAreaPV

	// 充电桩 ChargingGun
	chotoVoltaicDevice.UpValue = rangeInfo.ChargingPileGunUpper
	chotoVoltaicDevice.DownValue = rangeInfo.ChargingPileGunLower
	chotoVoltaicDevice.ControlAreaType = courtsAreaCharging

	// 油机 DieselGenerator
	// 与光伏相反：上下限均可调（增发/降出力），BaseValue 记当前出力供绝对设定功率换算
	if diesel != nil {
		diesel.UpValue = rangeInfo.DieselUpper
		diesel.DownValue = rangeInfo.DieselLower
		diesel.BaseValue = rangeInfo.Diesel
		diesel.RatedValue = rangeInfo.DieselRated
		diesel.ControlAreaType = courtsAreaDiesel
	}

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
// 可控资源的名称取自 courts_resource_registry.go（单一来源），其余为未接入调管的展示名
func getXnyTypeDescription(xnyType string) string {
	if name, ok := courtsResourceDisplayName[xnyType]; ok {
		return name
	}
	switch xnyType {
	case "BiogasDevice":
		return "沼气"
	case "LoadDevice":
		return "负荷"
	default:
		return ""
	}
}

// 台区多设备分配：第一层——跨设备类型的顺序填充（阶段3）
// 方法作用：按成本与可逆性确定各类型参与调节的先后顺序，前序类型吃满自身可调能力后余量顺延
// 必要性：三类设备能力量纲同为kW，但成本/可逆性/政策口径不可比，不能用比例分摊代替顺序
// 排序依据：
//  1. 储能：调节无发电损失、双向可逆，优先承担全部量；
//  2. 充电桩：仅影响充电需求，下一轮可恢复，次之；
//  3. 光伏：弃光有发电损失与消纳考核代价，仅在"需增大配变有功"方向作兜底最后承担。
//
// 说明：光伏 UpValue 恒为0（物理上只能降出力、不能超发），"需减小配变有功"方向它无法承担
// 任何调节量，故该方向不列入顺序表，避免空转一轮。
// 该方向光伏唯一可用的手段是"解除此前的限功率"：若设备侧仍处于限功率状态，sendCourtsControlCmd
// 会因 TargetValue 为0且 pvLimited 为真补发恢复指令（恢复满出力），效果等价于增出力。
// 第二层（同一类型内多台设备）由 allocateCourtsDeviceTargets 按各设备可调能力比例水填充。
var (
	// courtsDispatchPriorityLoadDown counts<0（需减小配变有功）：储能放电 → 充电桩降充电功率 → 油机增发兜底
	// 油机排最后：燃油成本最高，仅在储能/充电桩能力耗尽后承担剩余调节量
	courtsDispatchPriorityLoadDown = []string{courtsAreaStorage, courtsAreaCharging, courtsAreaDiesel}
	// courtsDispatchPriorityLoadUp counts>0（需增大配变有功）：油机降出力 → 储能充电 → 充电桩增充电功率 → 光伏弃光兜底
	// 油机排最前：降出力/停机零成本且不弃光，比让储能充电、弃光更经济
	courtsDispatchPriorityLoadUp = []string{courtsAreaDiesel, courtsAreaStorage, courtsAreaCharging, courtsAreaPV}
)

// courtsDispatchPriorityByDirection 按 ΔP_配变 方向选取第一层跨类型分配顺序
// 方法作用：counts<0 走减载方向顺序表，counts>0（含0）走增载方向顺序表
// 必要性：两个方向上各设备能否承担调节量不同（光伏仅单向可用），顺序表必须区分方向
func courtsDispatchPriorityByDirection(counts float32) []string {
	if counts < 0 {
		return courtsDispatchPriorityLoadDown
	}
	return courtsDispatchPriorityLoadUp
}

// findCourtsOutputByType 按可控区域类型查找输出记录
func findCourtsOutputByType(outputList []*api.BalanceOutput, areaType string) *api.BalanceOutput {
	for i := range outputList {
		if outputList[i] != nil && outputList[i].ControlAreaType == areaType {
			return outputList[i]
		}
	}
	return nil
}

// courtsTargetSignByAreaType 返回"ΔP_配变 → 设备 target"的换算系数。
// 配变有功增大 ⇔ 设备少注入：储能/光伏 target 取负（负=充电/降出力）；
// 充电桩充电会增加台区负荷、使配变有功增大，故取正。
func courtsTargetSignByAreaType(areaType string) float32 {
	if areaType == courtsAreaCharging {
		return 1
	}
	return -1
}

// allocateCourtsOutputs 多设备分配台区总调节值（第一层：跨类型顺序填充）
// 方法作用：将counts（ΔP_配变）按方向相关的类型顺序换算并分摊到各类型TargetValue
// 必要性：阶段3支持多设备参与调控；单设备（仅储能有可调范围）场景下与原分配逻辑等价
// 分配规则（两层）：
//  1. 第一层（本方法）：按 counts 方向选取顺序表，依次吸收剩余调节量，每类型吸收量受其上下限钳位；
//  2. 第二层（allocateCourtsDeviceTargets）：已定类型的 TargetValue 在同类多台设备间按可调能力比例水填充。
//
// 顺序填充是"能动用就用到满"，后顺位并非按比例少调，而是在前序能力耗尽后承担剩余全部；
// 因此光伏排最后不等于少调，需求超过前序能力时它承担的份额反而最大。
//
// 输出值只表达"计划值"：
//   - 当前方向无可调能力的类型不参与分配（TargetValue保持原值），不计算误差；
//   - 供给能力不足时仅分配到能力上限，未吸收部分只记日志，不写入任何输出字段。
//
// Deviation语义是"下发值与反馈值的差值"，只能由回执阶段（fillCourtsControlDeviation）
// 按实测数据填写；分配阶段不得赋值，避免把"计划缺口"误报成"调控误差"。
func (s *courtsBalanceService) allocateCourtsOutputs(outputList []*api.BalanceOutput, counts float32) {
	// counts 为 ΔP_配变（正=配变有功需增大），分配时需换算到各设备 target 口径
	remaining := counts
	var areaID string

	for _, areaType := range courtsDispatchPriorityByDirection(counts) {
		output := findCourtsOutputByType(outputList, areaType)
		if output == nil {
			continue
		}
		if areaID == "" {
			areaID = output.AreaID
		}

		// 该类型在当前方向上没有调节能力：不分配、不写任何值，也就不产生误差
		if !courtsTypeCanAbsorb(output, counts) {
			log.Printf("台区该类型无可调能力，不参与分配: courtsId=%s, type=%s, counts=%.2f",
				output.AreaID, areaType, counts)
			continue
		}

		sign := courtsTargetSignByAreaType(areaType)
		// 先换算到设备 target 口径，再按设备可调范围吸收当前剩余调节量
		assigned := clampCourtsTarget(sign*remaining, output.UpValue, output.DownValue)
		output.TargetValue = assigned
		output.RealValue = assigned
		// 换算回 ΔP_配变 口径，得到该类型实际吸收量与剩余调节需求
		consumed := sign * assigned
		remaining -= consumed

		if isZero(remaining, 2) {
			remaining = 0
		}
	}

	// 未吸收部分是设备可调能力缺口，不是下发与反馈之间的误差，仅留痕供运维定位
	if !isZero(remaining, 2) {
		log.Printf("台区设备可调能力不足，未吸收调节量（仅记缺口，不计入误差）: courtsId=%s, counts=%.2f, 未吸收=%.2f",
			areaID, counts, remaining)
	}
}

// courtsTypeCanAbsorb 判断该类型在 counts 方向上能否承担调节量
// 方法作用：当前方向上 up/down 恒为0（如该方向的充电桩/光伏）视为无可调能力，直接跳过
// 必要性：无能力类型既无从下发也无从响应，参与计算只会把"计划缺口"显示成"调控误差"
func courtsTypeCanAbsorb(output *api.BalanceOutput, counts float32) bool {
	if output == nil {
		return false
	}
	sign := courtsTargetSignByAreaType(output.ControlAreaType)
	if sign*counts > 0 {
		return output.UpValue > 0
	}
	return output.DownValue < 0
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
		balanceManagerLast.DataType == enums.DataTypeHistoryPointCount &&
		(balanceManagerLast.BalanceDispatchType == nil ||
			balanceManagerLast.SumCalculateBalanceValue == 0)

	if noNeedToGen {
		balanceManagerLast.UpdateTime = now
		err := s.balanceManagerRepo.UpdateBalanceManager(ctx, balanceManagerLast)
		if err != nil {
			return nil
		}
		return balanceManagerLast
	}

	balanceManager := s.genCourtsBalanceManager(courtsId, now, enums.BalanceStatusHasBalance, enums.DataTypeHistoryPointCount)
	err := s.balanceManagerRepo.SaveBalanceManager(ctx, balanceManager)
	if err != nil {
		return nil
	}
	return balanceManager
}

// genCourtsBalanceManager 生成台区BalanceManager
func (s *courtsBalanceService) genCourtsBalanceManager(courtsId string, now time.Time, balanceStatus enums.BalanceStatus, dataType enums.DataType) *api.BalanceManager {
	managerId := utils.GenerateUUID()
	return &api.BalanceManager{
		ID:                   managerId,
		ManagerProcessStatus: enums.ManagerStatusDataInit,
		BalanceStatus:        balanceStatus,
		FeederID:             courtsId,
		CreateTime:           now,
		UpdateTime:           now,
		DataType:             dataType,
	}
}

// saveCourtsBalanceIO 保存台区平衡输入输出记录
// 返回值：任一环节保存失败都返回错误，由调用方中止本轮下发
// 必要性：这两张表是回执追溯与 /balance/getLastParam 回放的唯一数据来源，
// 静默失败会留下"有管理器、无明细"的空壳，事后无法定位
func (s *courtsBalanceService) saveCourtsBalanceIO(ctx context.Context, courtsId string, paramVo *api.BalanceParamVo, balanceManager *api.BalanceManager, now time.Time) error {
	managerId := balanceManager.ID

	// 1、保存BalanceInput记录
	inputList := make([]*api.BalanceInput, 0)
	for _, inputVo := range paramVo.Inputs {
		input := &api.BalanceInput{
			ID:              utils.GenerateUUID(),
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
		if err := s.balanceInputRepo.BatchSave(ctx, inputList); err != nil {
			return fmt.Errorf("保存台区平衡输入记录失败: %w", err)
		}
	}

	// 2、保存BalanceOutput记录
	if len(paramVo.Outputs) > 0 {
		outputList := make([]*api.BalanceOutput, len(paramVo.Outputs))
		for i, output := range paramVo.Outputs {
			output.ID = utils.GenerateUUID()
			output.ControlManageID = managerId
			output.ControlTime = &now
			outputList[i] = output
		}
		if err := s.balanceOutputRepo.SaveOrUpdateBatch(ctx, outputList); err != nil {
			return fmt.Errorf("保存台区平衡输出记录失败: %w", err)
		}
	}

	// 3、更新BalanceManager的调控总值
	balanceManager.SumCalculateBalanceValue = float64(paramVo.Counts)
	if err := s.balanceManagerRepo.UpdateBalanceManager(ctx, balanceManager); err != nil {
		return fmt.Errorf("更新台区平衡管理器调控总值失败: %w", err)
	}
	return nil
}

// sendCourtsControlCmd 下发台区控制指令
// 阶段3：多设备遍历下发——对每台分得调节量的设备从策略注册表取指令，逐台下发并闭环
// 单设备（仅储能有分配值）场景与阶段2行为一致
func (s *courtsBalanceService) sendCourtsControlCmd(ctx context.Context, courtsId string, paramVo *api.BalanceParamVo, balanceManager *api.BalanceManager) {
	if isZero(paramVo.Counts, 2) {
		log.Printf("台区调节值为0，无需下发: courtsId=%s, counts=%.2f, managerId=%s", courtsId, paramVo.Counts, balanceManager.ID)
		return
	}

	// 光伏是否处于限功率状态：若处于限功率但本轮光伏无调节量，需要附带恢复指令
	pvLimited := s.isCourtsPvLimited(ctx, courtsId)

	// 1、收集分得调节量的设备（阶段3分配后各设备TargetValue已写入；单设备场景仅储能非零）
	pendingOutputs := make([]*api.BalanceOutput, 0, len(paramVo.Outputs))
	for _, output := range paramVo.Outputs {
		if output == nil {
			continue
		}
		if !isZero(output.TargetValue, 2) {
			pendingOutputs = append(pendingOutputs, output)
			continue
		}
		// 光伏：本轮不再需要限功率但设备侧仍处于限功率状态时，需要下发恢复指令
		if output.ControlAreaType == courtsAreaPV && pvLimited {
			pendingOutputs = append(pendingOutputs, output)
		}
	}
	if len(pendingOutputs) == 0 {
		// 全部类型目标值都是0：通常是因为可调能力为0（实时功率/额定容量都取不到），
		// 此时没有可下发的设备，打日志便于区分"未分配"与"开关未开"
		targetDesc := ""
		for _, output := range paramVo.Outputs {
			if output == nil {
				continue
			}
			targetDesc += fmt.Sprintf("%s=%.2f ", output.ControlAreaType, output.TargetValue)
		}
		log.Printf("台区无可下发设备（各类型目标值均为0），本轮不下发: courtsId=%s, counts=%.2f, 目标值[%s], managerId=%s",
			courtsId, paramVo.Counts, targetDesc, balanceManager.ID)
		return
	}

	// 2、按下发模式构建指令（先构建完再统一发送，构建失败整轮放弃不改管理器）
	// SCU 模式：每个类型一条指令（目标为台区SCU）；DEVICE 模式：类型目标再分配到单台设备后逐台构建
	pendingCmds, err := s.buildCourtsCommands(ctx, courtsId, paramVo, pendingOutputs)
	if err != nil {
		// 构建失败（如查询控制ID出错）：中止本轮下发，不改变管理器状态
		log.Printf("构建台区控制指令失败，本轮不下发: courtsId=%s, mode=%s, err=%v", courtsId, GetCourtsDispatchMode(), err)
		return
	}
	if len(pendingCmds) == 0 {
		log.Printf("台区控制指令为空（无匹配下发策略或无可控设备），本轮不下发: courtsId=%s, mode=%s", courtsId, GetCourtsDispatchMode())
		return
	}

	// 3、统一发送并落库控制记录
	sentCount := s.dispatchCourtsCommands(ctx, courtsId, paramVo, balanceManager, pendingCmds)

	// 4、同步光伏限功率状态：本轮下发了限功率指令则登记，下发了恢复指令则注销
	pvOutput := findCourtsOutputByType(paramVo.Outputs, courtsAreaPV)
	syncCourtsPvLimitState(ctx, s, courtsId, pvOutput, balanceManager.ID, paramVo.AreaName, pendingCmds, sentCount)
}

// dispatchCourtsCommands 统一发送控制指令：落库控制记录、更新管理器状态、注册回执超时检测
// 返回值：下发成功的指令条数
// 必要性：正常调节与光伏限功率恢复共用同一套下发/回执闭环逻辑
func (s *courtsBalanceService) dispatchCourtsCommands(ctx context.Context, courtsId string, paramVo *api.BalanceParamVo,
	balanceManager *api.BalanceManager, pendingCmds []*courtsControlCommand) int {
	if len(pendingCmds) == 0 {
		return 0
	}

	// 检查台区自动下发遥控开关（与线路/馈线开关独立，只影响台区自动平衡流程）
	if !GetCourtsAutoSendYk() {
		log.Printf("台区自动下发遥控指令功能未启用（balance.line.courtsAutoSendYk=false），跳过发送控制命令: courtsId=%s, 待下发指令数=%d, managerId=%s",
			courtsId, len(pendingCmds), balanceManager.ID)
		// 把本轮"本应下发"的指令打印出来：不打开开关也能核对目标设备、属性名、下发值是否正确
		for _, cmd := range pendingCmds {
			if cmd == nil {
				continue
			}
			log.Printf("台区待下发指令[未发送]: courtsId=%s, 设备=%s(%s), 类型=%s, 属性=%s, 值=%s, planValue=%.2f",
				courtsId, cmd.controlName, cmd.controlId, cmd.controlAreaType, cmd.propertyName, cmd.value, cmd.planValue)
		}
		// 未下发：每台设备标记为 NOT_SENT，不进入等待回执流程
		notSentLogs := make([]*api.BalanceControlLog, 0, len(pendingCmds))
		for _, cmd := range pendingCmds {
			notSentLogs = append(notSentLogs, s.genCourtsControlLog(courtsId, paramVo, balanceManager, cmd, enums.ControlStatusNotSent))
		}
		if err := s.balanceControlLogRepo.SaveOrUpdateBatch(ctx, notSentLogs); err != nil {
			log.Printf("保存控制记录失败: %v, managerId=%s", err, balanceManager.ID)
		}
		return 0
	}

	// 逐台下发并落库控制记录
	sentCount := 0
	sentLogIds := make([]string, 0, len(pendingCmds))
	for _, cmd := range pendingCmds {
		// 预先生成控制记录ID：作为execId参与回执，超时检测按 logID+controlID 读取Redis结果
		logId := utils.GenerateUUID()
		controlLog := s.genCourtsControlLog(courtsId, paramVo, balanceManager, cmd, enums.ControlStatusRun)
		controlLog.ID = logId

		// 发送设置参数命令
		// execId: 控制记录ID，配网结果以 t_tmp_peiwang_result:<execId>:<controlId> 写回
		err := s.yfkAdapter.SendSetParamCmd(
			context.Background(),
			cmd.controlId, // controlId: 目标设备ID（策略解析）
			"@@DISPATCH@@",
			s.tokenId,        // tokenId: 租户ID
			cmd.propertyName, // propertyName: 策略提供的属性名
			cmd.value,        // value: 目标值字符串（策略已格式化）
			1,                // execType: 执行类型
			logId,            // execId: 控制记录ID（回执对齐）
		)
		if err != nil {
			log.Printf("发送台区控制命令失败: %v, controlId=%s, planValue=%.2f", err, cmd.controlId, cmd.planValue)
			// 下发失败不会再有回执：日志置失败，不注册超时；继续尝试其余设备
			controlLog.ControlStatus = enums.ControlStatusFail
			controlLog.Reason = fmt.Sprintf("下发控制指令失败: %v", err)
			if saveErr := s.balanceControlLogRepo.SaveOrUpdateBatch(ctx, []*api.BalanceControlLog{controlLog}); saveErr != nil {
				log.Printf("保存控制记录失败: %v, logId=%s", saveErr, controlLog.ID)
			}
			continue
		}

		controlLog.HasSendYkCmd = true
		sentCount++

		if err := s.balanceControlLogRepo.SaveOrUpdateBatch(ctx, []*api.BalanceControlLog{controlLog}); err != nil {
			log.Printf("保存控制记录失败: %v, logId=%s", err, controlLog.ID)
			// 保存失败不影响主流程，只记录日志
		}
		log.Printf("保存控制记录成功: logId=%s, areaId=%s, controlId=%s, planValue=%.2f", controlLog.ID, courtsId, cmd.controlId, cmd.planValue)
		sentLogIds = append(sentLogIds, logId)

		// 注册遥测采样：与回执检测并行，回执超时/失败的设备同样能采到实际出力，
		// 避免"回执失败"被误读成"设备没有执行"
		sampleSendTime := time.Now()
		if controlLog.SendTime != nil {
			sampleSendTime = *controlLog.SendTime
		}
		s.scheduleCourtsPowerSample(&courtsPowerSampleTarget{
			ManagerID:       balanceManager.ID,
			LogID:           logId,
			ControlID:       cmd.controlId,
			ControlAreaType: cmd.controlAreaType,
			SendTime:        sampleSendTime,
		})
	}

	// 全部下发失败：管理器置失败（等价单设备原行为）
	if sentCount == 0 {
		balanceManager.ManagerProcessStatus = enums.ManagerStatusFailed
		_ = s.balanceManagerRepo.UpdateBalanceManager(ctx, balanceManager)
		// 未成功下发即终态，不会再有回执触发聚合，需在此推送
		logs, _ := s.balanceControlLogRepo.ListByManagerIds(ctx, []string{balanceManager.ID})
		s.sendCourtsControlMessage(ctx, balanceManager, logs, "全部指令下发失败")
		return 0
	}

	// 至少一台下发成功：进入调节中状态，等待回执
	balanceManager.ManagerProcessStatus = enums.ManagerStatusInProgress
	balanceManager.BalanceStatus = enums.BalanceStatusNoBalanceHandling
	err1 := s.balanceManagerRepo.UpdateBalanceManager(ctx, balanceManager)
	if err1 != nil {
		log.Printf("更新管理器状态失败: %v, managerId=%s", err1, balanceManager.ID)
		return sentCount
	}

	// 对每台已下发设备注册回执超时检测：到点后对账（更新单条日志状态并聚合回管理器）
	for _, logId := range sentLogIds {
		s.scheduleCourtsTimeoutCheck(logId)
	}
	return sentCount
}

// genCourtsControlLog 生成台区控制日志（下发/未下发/失败共用）
func (s *courtsBalanceService) genCourtsControlLog(courtsId string, paramVo *api.BalanceParamVo,
	balanceManager *api.BalanceManager, cmd *courtsControlCommand, status enums.ControlStatusEnum) *api.BalanceControlLog {
	now := time.Now()
	return &api.BalanceControlLog{
		ID:              utils.GenerateUUID(),
		AreaID:          courtsId,
		AreaName:        paramVo.AreaName,
		FeederID:        courtsId,
		ControlManageID: balanceManager.ID,
		ControlID:       cmd.controlId,
		ControlName:     cmd.controlName,
		BalanceType:     "COURTS", // 台区平衡
		ControlStatus:   status,
		ControlType:     enums.AssessActive, // 有功控制
		ControlAreaType: cmd.controlAreaType,
		RealValue:       cmd.realValue,
		PlanValue:       cmd.planValue,
		// 绝对目标功率：方案值口径随设备类型不同（储能/充电桩为调节量、光伏为百分比），
		// 只有落库绝对目标值，遥测采回的实测功率才能统一按"实测-目标"算偏差
		TargetPower:   cmd.targetPower,
		AutoSendValue: cmd.planValue,
		SendTime:      &now,
		HasSendYkCmd:  status == enums.ControlStatusRun,
	}
}

// scheduleCourtsTimeoutCheck 注册台区控制日志的回执检测
// 方法作用：在回执有效期(TTL 120s)内提前检测并重试，将单条日志状态与管理器状态闭环
// 必要性：台区路径此前没有超时检测，管理器会永久停留在进行中
func (s *courtsBalanceService) scheduleCourtsTimeoutCheck(logId string) {
	scheduleControlResultCheck("courts_timeout_"+logId, logId, s.balanceControlLogRepo, func(ctx context.Context) {
		// 按该管理器下的全部日志对账，聚合回管理器
		s.refreshCourtsManagerStatus(ctx, logId)
	})
}

// refreshCourtsManagerStatus 按控制日志聚合结果更新管理器状态
// 方法作用：查询日志所属管理器，聚合其下所有日志状态并回写管理器
// 必要性：多设备参与调控时需要以"全部设备终态"为粒度闭环管理器
func (s *courtsBalanceService) refreshCourtsManagerStatus(ctx context.Context, logId string) {
	controlLog, err := s.balanceControlLogRepo.GetByID(ctx, logId)
	if err != nil || controlLog == nil {
		log.Printf("查询台区控制记录失败: %v, logId=%s", err, logId)
		return
	}
	s.aggregateCourtsManagerStatus(ctx, controlLog.ControlManageID)
}

// courtsControlPushTopic 台区回执结果推送topic
// 与馈线 /UIOT/dispatch/lb/ins-send 对称，前端按 topic 区分区域类型
const courtsControlPushTopic = "/UIOT/dispatch/courts/ins-send"

// 推送类型：同一 controlManageId 会先后推送两次，前端据此区分
const (
	// courtsPushTypeReceipt 指令回执聚合结果（是否送达/超时），不含遥测实测值
	courtsPushTypeReceipt = "RECEIPT"
	// courtsPushTypeResult 遥测采样得到的调控结果（含控制响应值与调控偏差）
	courtsPushTypeResult = "RESULT"
)

// sendCourtsControlMessage 推送台区回执聚合结果到前端
// 方法作用：管理器进入终态（COMPLETED/FAILED）时，把管理器状态与该轮逐台设备回执明细推给前端
// 必要性：台区查询接口 /balance/getLastParam 依赖 t_balance_input/t_balance_output，
// 而手动下发（DataTypeMock）只写管理器与控制日志，前端轮询拿不到本轮结果，只能靠推送闭环
func (s *courtsBalanceService) sendCourtsControlMessage(ctx context.Context, manager *api.BalanceManager,
	logs []*api.BalanceControlLog, reason string) {

	if manager == nil {
		return
	}
	s.pushCourtsControl(ctx, manager, logs, reason, courtsPushTypeReceipt,
		float32(manager.SumCalculateBalanceValue))
}

// sendCourtsSampleMessage 推送遥测采样得到的调控结果
// 与回执推送的区别：带 pushType=RESULT，且 totalValue 取本轮实际调节量（目标值-控制前值）
func (s *courtsBalanceService) sendCourtsSampleMessage(ctx context.Context, manager *api.BalanceManager,
	logs []*api.BalanceControlLog, reason string) {

	total := float32(0)
	for _, item := range logs {
		if item == nil || !item.HasSendYkCmd {
			continue
		}
		total += item.TargetPower - item.RealValue
	}
	s.pushCourtsControl(ctx, manager, logs, reason, courtsPushTypeResult, roundCourtsValue(total))
}

// pushCourtsControl 组装并发送台区控制报文
func (s *courtsBalanceService) pushCourtsControl(ctx context.Context, manager *api.BalanceManager,
	logs []*api.BalanceControlLog, reason string, pushType string, controlValue float32) {

	if manager == nil {
		return
	}

	// 回执推送可能晚于采样推送（回执截止 180s，采样最后一点 120s），
	// 此时日志里已有采样值，必须一并算出偏差，否则前端会被这条后到的报文覆盖成"无偏差"
	fillCourtsControlDeviation(logs)

	vo := &api.CourtsControlVO{
		AreaTypeEnum:         enums.AreaTypeCourts,
		AreaId:               manager.FeederID,
		AreaName:             manager.FeederName,
		ControlManageId:      manager.ID,
		ManagerProcessStatus: manager.ManagerProcessStatus,
		BalanceStatus:        manager.BalanceStatus,
		ControlValue:         controlValue,
		BalanceControlLogs:   logs,
		Reason:               reason,
		PushType:             pushType,
	}
	if !manager.CreateTime.IsZero() {
		sendTime := manager.CreateTime
		vo.SendControlTime = &sendTime
	}

	data, err := json.Marshal(vo)
	if err != nil {
		log.Printf("台区推送报文序列化失败: %v, managerId=%s", err, manager.ID)
		return
	}

	if mqttclient.Cli == nil || mqttclient.Cli.Client == nil || !mqttclient.Cli.IsConnected() {
		log.Printf("MQTT客户端未连接，跳过台区推送: topic=%s, data=%s", courtsControlPushTopic, string(data))
		return
	}

	token := mqttclient.Cli.Publish(courtsControlPushTopic, 1, false, data)
	log.Printf("台区推送: topic=%s, data=%s", courtsControlPushTopic, string(data))
	if token.Wait() && token.Error() != nil {
		log.Printf("台区MQTT推送失败: %v, managerId=%s", token.Error(), manager.ID)
	}
}

// buildCourtsAggregateReason 构建聚合原因
// 方法作用：统计该管理器下成功/失败/超时的设备台数，生成前端可直接展示的结论
func buildCourtsAggregateReason(logs []*api.BalanceControlLog) string {
	successCount, failCount, timeoutCount := 0, 0, 0
	for _, item := range logs {
		switch item.ControlStatus {
		case enums.ControlStatusSuccess:
			successCount++
		case enums.ControlStatusFail:
			failCount++
		case enums.ControlStatusTimeOut:
			timeoutCount++
		}
	}

	if failCount == 0 && timeoutCount == 0 {
		if successCount > 0 {
			return fmt.Sprintf("全部%d台设备回执成功", successCount)
		}
		return "无设备参与本轮调节"
	}

	return fmt.Sprintf("%d台成功，%d台失败，%d台超时未回执", successCount, failCount, timeoutCount)
}

// aggregateCourtsManagerStatus 将某管理器下所有控制日志的终态聚合回管理器
// 聚合规则：全部 SUCCESS -> COMPLETED+HAS_BALANCE；任一 FAIL/TIME_OUT -> FAILED；仍有 RUN -> 保持进行中
func (s *courtsBalanceService) aggregateCourtsManagerStatus(ctx context.Context, managerId string) {
	manager, err := s.balanceManagerRepo.GetByID(ctx, managerId)
	if err != nil || manager == nil {
		log.Printf("台区回执聚合：管理器不存在: %s, err=%v", managerId, err)
		return
	}

	// 已终态的管理器不再回写
	if manager.ManagerProcessStatus == enums.ManagerStatusCompleted ||
		manager.ManagerProcessStatus == enums.ManagerStatusFailed {
		return
	}

	logs, err := s.balanceControlLogRepo.ListByManagerIds(ctx, []string{managerId})
	if err != nil {
		log.Printf("台区回执聚合：查询控制日志失败: %v, managerId=%s", err, managerId)
		return
	}

	pending := 0
	hasFail := false
	sentCount := 0
	for _, item := range logs {
		switch item.ControlStatus {
		case enums.ControlStatusRun:
			pending++
		case enums.ControlStatusFail, enums.ControlStatusTimeOut:
			hasFail = true
		}
		if item.HasSendYkCmd {
			sentCount++
		}
	}

	// 未下发任何指令（如开关关闭、SCU缺失）：不进入等待回执状态
	if sentCount == 0 {
		return
	}

	now := time.Now()
	manager.UpdateTime = now
	if pending > 0 {
		// 仍有设备未回执，保持进行中
		return
	}

	if hasFail {
		manager.ManagerProcessStatus = enums.ManagerStatusFailed
	} else {
		manager.ManagerProcessStatus = enums.ManagerStatusCompleted
		manager.BalanceStatus = enums.BalanceStatusHasBalance
	}

	if err := s.balanceManagerRepo.UpdateBalanceManager(ctx, manager); err != nil {
		log.Printf("台区回执聚合：更新管理器失败: %v, managerId=%s", err, managerId)
		return
	}
	log.Printf("台区回执聚合完成: managerId=%s, status=%s, balanceStatus=%s",
		managerId, manager.ManagerProcessStatus, manager.BalanceStatus)

	// 推送终态结果到前端：管理器已由上方守卫保证只从非终态进入终态一次，此处不会重复推送
	// 注意放在失败恢复之前，推送的日志是"本轮下发"的快照，恢复指令属于后续动作，不混入本轮回执
	s.sendCourtsControlMessage(ctx, manager, logs, buildCourtsAggregateReason(logs))

	// 失败恢复：限功率指令执行失败时设备侧可能处于未知限功率状态，立即恢复满出力
	if hasFail {
		s.restoreCourtsPvLimitByManager(ctx, managerId)
	}
}

// isCourtsFlowBusy 判断台区是否存在进行中的调节流程
// 方法作用：防重入守卫，上一轮下发仍在等待回执时阻止重复下发
// 必要性：定时任务周期短于指令执行周期时，避免重复下发覆盖前一条指令
func (s *courtsBalanceService) isCourtsFlowBusy(ctx context.Context, courtsId string, now time.Time) bool {
	lastManager, err := s.balanceManagerRepo.QueryLastManager(ctx, courtsId)
	if err != nil || lastManager == nil {
		return false
	}

	// 仅关注下发后等待回执的流程
	// 兼容旧数据：历史记录下发后 BalanceStatus 未置为 NO_BALANCE_HANDLING，仍为 NO_BALANCE
	if lastManager.ManagerProcessStatus != enums.ManagerStatusInProgress {
		return false
	}
	if lastManager.BalanceStatus != enums.BalanceStatusNoBalanceHandling &&
		lastManager.BalanceStatus != enums.BalanceStatusNoBalance {
		return false
	}

	// 兜底：长时间未收到回执则先对账（可能超时检测未触发，如进程重启），再放行
	refTime := lastManager.UpdateTime
	if refTime.IsZero() {
		refTime = lastManager.CreateTime
	}
	if !refTime.IsZero() && now.Sub(refTime) >= courtsInProgressTimeoutMinutes*time.Minute {
		log.Printf("台区调节流程超过%v分钟未闭环，先对账后放行: courtsId=%s, managerId=%s",
			courtsInProgressTimeoutMinutes, courtsId, lastManager.ID)
		s.aggregateCourtsManagerStatus(ctx, lastManager.ID)
		// 对账后仍未终态（超时检测被跳过等）：强制置失败放行
		latest, err := s.balanceManagerRepo.GetByID(ctx, lastManager.ID)
		if err == nil && latest != nil &&
			latest.ManagerProcessStatus == enums.ManagerStatusInProgress {
			latest.ManagerProcessStatus = enums.ManagerStatusFailed
			latest.UpdateTime = now
			_ = s.balanceManagerRepo.UpdateBalanceManager(ctx, latest)
			log.Printf("台区调节流程超时强制置失败: managerId=%s", latest.ID)
			// 该路径绕过了聚合函数，需单独推送，否则前端收不到本轮结束
			logs, _ := s.balanceControlLogRepo.ListByManagerIds(ctx, []string{latest.ID})
			s.sendCourtsControlMessage(ctx, latest, logs, "调节流程超时未闭环，已强制置失败")
		}
		return false
	}

	return true
}

// completeInFlightManagerWhenBalanced 台区已平衡时收尾进行中的调节流程
// 方法作用：周期判断已平衡，但上一轮调节流程仍在等待回执时，将管理器闭环为已完成
// 必要性：控制生效后平衡状态自动恢复，若不收尾管理器会永久停留进行中并阻塞后续调节
func (s *courtsBalanceService) completeInFlightManagerWhenBalanced(ctx context.Context, courtsId string, now time.Time) {
	lastManager, err := s.balanceManagerRepo.QueryLastManager(ctx, courtsId)
	if err != nil || lastManager == nil {
		return
	}
	if lastManager.ManagerProcessStatus != enums.ManagerStatusInProgress {
		return
	}
	// 兼容旧数据：历史记录下发后 BalanceStatus 未置为 NO_BALANCE_HANDLING
	if lastManager.BalanceStatus != enums.BalanceStatusNoBalanceHandling &&
		lastManager.BalanceStatus != enums.BalanceStatusNoBalance {
		return
	}

	lastManager.ManagerProcessStatus = enums.ManagerStatusCompleted
	lastManager.BalanceStatus = enums.BalanceStatusHasBalance
	lastManager.UpdateTime = now
	if err := s.balanceManagerRepo.UpdateBalanceManager(ctx, lastManager); err != nil {
		log.Printf("台区已平衡收尾管理器失败: %v, managerId=%s", err, lastManager.ID)
		return
	}
	log.Printf("台区已平衡，收尾进行中的调节流程: managerId=%s", lastManager.ID)

	// 收尾同样是一次终态，需推送，否则前端停留在"调节中"
	logs, _ := s.balanceControlLogRepo.ListByManagerIds(ctx, []string{lastManager.ID})
	s.sendCourtsControlMessage(ctx, lastManager, logs, "台区已恢复平衡，调节流程收尾")
}

// isZero 判断浮点数是否接近零
func isZero(val float32, precision int) bool {
	if precision < 0 {
		precision = 2
	}
	multiplier := math.Pow(10, float64(precision))
	return math.Abs(float64(val)) < 1/multiplier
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

	// 补齐折算所需字段：AdjustPower 依赖 AllotType/IdentifyType 选择折算算法，
	// 依赖 SumU/SumI 与设备侧 CurrentU/CurrentQ/MaxP/Sensitivity 完成"电学量 -> 有功功率"折算。
	// 上述字段任一缺省，折算会被整体跳过（电流差被直接当成功率使用），因此这里整体赋值。
	balanceDto.IdentifyType = item.Identifier
	balanceDto.AllotType = allotType
	balanceDto.AreaType = areaType
	balanceDto.SumI = sumI
	balanceDto.SumU = sumU
	balanceDto.CurrentU = float64(deviceInfoDto.Voltage)
	balanceDto.CurrentI = float64(deviceInfoDto.Current)

	controlEquipments := make([]*api.ControlEquipment, 0)

	mean := sumU
	if allotType.Key == enums.AllotAdjustMean.Key {
		// 平均分配：台区场景控制区域即台区本身、一般只有一个配变，仍做除零保护
		if len(controlAreas) > 0 {
			mean = sumU / float64(len(controlAreas))
		}
	}

	for _, area := range controlAreas {
		equipmentDto := &api.ControlEquipment{}

		if device != nil && device.Id != "" && s.yfkAdapter != nil {
			deviceInfo, err := s.yfkAdapter.GetDeviceById(ctx, tenantId, device.Id)
			if err != nil || deviceInfo == nil {
				fmt.Printf("未查询到设备%s%s实时量测\n", area.ControlAreaId, area.ControlAreaName)
				continue
			}

			equipmentDto.ControlEquipmentId = device.Id
			equipmentDto.ControlEquipmentName = device.Name
			equipmentDto.RegionId = item.AreaId

			// 配变实时量测：折算公式的必需输入
			// P/Q 取实时遥测；U/I 取 getDeviceInfo 的口径（与差值 sumI 同源），
			// 否则模拟场景下差值基于 testCurrent、而 I 取实测值，折算结果会被放大数倍。
			currentP := float64(courtsFloat32OrZero(deviceInfo.ActivePower))
			currentQ := float64(courtsFloat32OrZero(deviceInfo.ReactivePower))
			currentU := float64(deviceInfoDto.Voltage)
			currentI := float64(deviceInfoDto.Current)

			equipmentDto.CurrentP = currentP
			equipmentDto.CurrentQ = currentQ
			// 当前有功功率：台区场景即配变当前有功(kW)，与馈线口径一致，供上层展示/判向使用
			balanceDto.CurrentP1 = float32(currentP)
			equipmentDto.CurrentU = currentU
			equipmentDto.CurrentI = currentI
			equipmentDto.MaxP = courtsMaxActivePower(deviceInfo, deviceInfoDto, sumI, item.Identifier)
			// 配变侧本身没有无功调节资源，可调无功上限即当前无功，使 NeedRegulateQ 恒为 0
			equipmentDto.MaxQ = currentQ
			equipmentDto.Sensitivity = courtsDefaultSensitivity
			equipmentDto.U = mean
			equipmentDto.I = mean

			// 计算需要调节的有功功率：
			// 先用"电流-功率线性比例"给一个可用的降级初值，AdjustPower 折算成功后会覆盖；
			// 折算因量测缺失而跳过时，该初值仍具备物理意义，避免把电流差(A)当作功率(kW)。
			// 仅配变过载/线路重载使用电流口径，电压类指标不能用电流差折算。
			needRegulateP := mean
			if isCourtsCurrentIdentify(item.Identifier) {
				if fallback, ok := courtsFallbackRegulateP(currentP, currentI, sumI); ok {
					needRegulateP = fallback
				}
			}
			equipmentDto.NeedRegulateP = needRegulateP
		} else {
			fmt.Printf("未查询到设备%s%s设备信息\n", area.ControlAreaId, area.ControlAreaName)
			continue
		}

		controlEquipments = append(controlEquipments, equipmentDto)
	}

	balanceDto.ControlEquipments = controlEquipments
	return balanceDto
}

// courtsDefaultSensitivity 电压-有功灵敏度缺省值(kV/kW)。
// 配变侧无灵敏度量测，取经验值仅用于让折算公式可运行；实际下发前仍受可调范围钳位。
const courtsDefaultSensitivity = 0.4

// courtsMinValidCurrent 电流折算下限(A)：小于该值无法按比例估算功率
const courtsMinValidCurrent = 0.1

// isCourtsCurrentIdentify 判断标识是否为电流口径（配变不过载、线路重载）
func isCourtsCurrentIdentify(identifier enums.IdentifyTypeEnum) bool {
	return identifier.Key == enums.IdentifyTransformerNotOver.Key ||
		identifier.Key == enums.IdentifyLineNotOverload.Key
}

// courtsFloat32OrZero 取指针值，nil 视为 0
func courtsFloat32OrZero(v *float32) float32 {
	if v == nil {
		return 0
	}
	return *v
}

// courtsMaxActivePower 折算用的"允许最大有功"(kW)，即配变在当前限值下允许的输出上限。
// 电流类指标（配变不过载/线路重载）：由限流值折算目标视在功率，再由无功不变反解有功幅值，
// 即 S2 = S1 × iLimit / I、MaxP = √(S2²-Q²)；
// 电压类指标：没有限流概念，退化为台账额定容量，仅作可调上限约束。
func courtsMaxActivePower(deviceInfo *api.DeviceDTO, info *api.DeviceInfoDto, sumI float64, identifier enums.IdentifyTypeEnum) float64 {
	if isCourtsCurrentIdentify(identifier) && info != nil && float64(info.Current) > courtsMinValidCurrent {
		iLimit := float64(info.Current) + sumI // sumI = 限值电流 - 实际电流，越限时为负
		if isFiniteNumber(iLimit) && iLimit > 0 {
			current := float64(info.Current)
			p := math.Abs(float64(info.ActivePower))
			q := float64(info.ReactivePower)
			// 视在功率与电流同比例：目标视在功率按 iLimit/current 缩放
			targetS := math.Hypot(p, q) * iLimit / current
			if targetS <= math.Abs(q) {
				// 无功已超过目标视在功率：仅调有功无法达标，按最大削减处理(MaxP=0 → ΔP=-P)
				log.Printf("配变限值折算无解：目标视在%.2fkVA不大于无功%.2fkvar，按最大削减处理",
					targetS, math.Abs(q))
				return 0
			}
			// 无功保持不变，反解允许的有功幅值；与 currentToPower 精确解同值，
			// 方向仍由 CurrentP 符号决定（正向过载削减、反向倒送增大）
			return math.Sqrt(targetS*targetS - q*q)
		}
		return 0
	}
	return courtsRatedCapacity(deviceInfo)
}

// courtsEffectiveRatedCurrent 折算限值电流用的等效额定电流(A)。
// 方法作用：由同一时刻的实测电流与负载率反算 Ie = I/(LoadRate/100)，使限值电流与越限判定
// (LoadRate)同口径，避免台账额定电流与实测数据不自洽时把调节方向算反。
// 回退：负载率缺失/非正或实测电流无效时返回台账额定电流，行为与改造前一致。
func courtsEffectiveRatedCurrent(ratedCurrent, measuredCurrent float32, loadRate *float32) float32 {
	if loadRate == nil || !isFiniteNumber(float64(*loadRate)) || *loadRate <= 0 {
		log.Printf("配变负载率缺失或非法(%.2f)，限值电流退回台账额定电流%.2fA",
			courtsFloat32OrZero(loadRate), ratedCurrent)
		return ratedCurrent
	}
	if float64(measuredCurrent) <= courtsMinValidCurrent {
		log.Printf("配变实测电流无效(%.2fA)，限值电流退回台账额定电流%.2fA",
			measuredCurrent, ratedCurrent)
		return ratedCurrent
	}
	return measuredCurrent * api.CTL_VALUE / *loadRate
}

// courtsRatedCapacity 台账额定容量(kVA)，缺失时返回 0
func courtsRatedCapacity(deviceInfo *api.DeviceDTO) float64 {
	if deviceInfo == nil || deviceInfo.RatedPower == nil {
		return 0
	}
	rated := float64(*deviceInfo.RatedPower)
	if !isFiniteNumber(rated) || rated <= 0 {
		return 0
	}
	return rated
}

// courtsFallbackRegulateP 按"电流-功率线性比例"估算配变需要调节的有功(kW)。
// 幅值 = |P| × |ΔI| / I，其中 ΔI 为需要调节的电流(A)；方向由当前有功符号决定：
// 正向过载需削减有功(负)，反向倒送需增大有功(正)，与 ΔP_配变 口径一致。
// 不依赖电压与功率因数，用于无功/电压量测缺失或公式退化时的兜底。
func courtsFallbackRegulateP(currentP, currentI, diffI float64) (float64, bool) {
	if !isFiniteNumber(currentP) || !isFiniteNumber(diffI) {
		return 0, false
	}
	if currentI <= courtsMinValidCurrent || !isFiniteNumber(currentI) {
		return 0, false
	}
	v := math.Abs(currentP) * math.Abs(diffI) / currentI
	if currentP >= 0 {
		v = -v
	}
	return v, true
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
		// 限值电流的基准按"两条路径两种口径"刻意分开：
		//
		// 1) 定时调控（current == nil）：用同一时刻的实测 (电流, 负载率) 反算等效额定电流
		//    Ie = I/(LoadRate/100)。越限判定用的就是负载率，而台账额定电流与实测数据常不同源
		//    （现场存在台账150A与负载率92%并存，此时0.8×150A=120A 远超实测54.2A，会把
		//    "正向过载"算成"仍有65A裕度"，最终输出 +71kW 的反向结论），故必须与判越限同口径。
		//
		// 2) 模拟试算（current != nil）：直接用台账额定电流。试算结果需要与界面展示的
		//    "额定电流 / 目标电流"可对账（GetTransformerInfo: TargetCurrent = LimitValue×RatedCurrent/100，
		//    其 RatedCurrent 同样取自 GetDeviceById 的台账值）。若试算也走负载率反算，
		//    会出现界面显示"目标70A"、而试算输入80A 却判定"未越限"的矛盾结论。
		if current != nil {
			currentValue = *current
		} else {
			ratedValue = courtsEffectiveRatedCurrent(ratedValue, currentValue, equipmentDTO.LoadRate)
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

	// 光伏限功率超时兜底恢复：防止光伏被长期压制在低出力（独立于台区配置，含已停运台区）
	s.restoreExpiredCourtsPvLimitAll(ctx)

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

	// 提取台区ID并去重（仅限台区类型，避免线路/微网配置误入台区平衡）
	courtsIdMap := make(map[string]struct{})
	for _, config := range configs {
		if config.Type.Label != enums.AreaTypeCourts.Label {
			continue
		}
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

// CalcVoltageBalance 计算电压平衡（用于模拟主动平衡）
func (s *courtsBalanceService) CalcVoltageBalance(ctx context.Context, item api.BalanceConfig, controlAreas []api.ControlAreaDto, allotType enums.AllotTypeEnum, areaType enums.AreaTypeEnum, testVoltage float32) (*api.BalanceDto, error) {
	// 调用内部的 getVolLineBalance 方法
	return s.getVolLineBalance(ctx, "", "", item, controlAreas, allotType, areaType, &testVoltage), nil
}

// CalcCurrentBalance 计算电流平衡（用于模拟主动平衡）
func (s *courtsBalanceService) CalcCurrentBalance(ctx context.Context, item api.BalanceConfig, controlAreas []api.ControlAreaDto, allotType enums.AllotTypeEnum, areaType enums.AreaTypeEnum, testCurrent float32) (*api.BalanceDto, error) {
	// 调用内部的 getVolLineBalance 方法
	return s.getVolLineBalance(ctx, "", "", item, controlAreas, allotType, areaType, &testCurrent), nil
}

// AdjustPowerForBalance 调节功率（用于模拟主动平衡）
func (s *courtsBalanceService) AdjustPowerForBalance(ctx context.Context, balanceDto *api.BalanceDto) error {
	return s.activeBalanceService.AdjustPower(ctx, balanceDto)
}

// AllocateMockOutputs 模拟试算：把台区总调节值分配到各设备类型，不落库
// 方法作用：按当前可调范围生成储能/光伏/充电桩三类输出记录，并复用真实下发链路的
// allocateCourtsOutputs 完成"跨类型顺序填充"，使试算结果与指令下发口径完全一致
// 必要性：模拟调控此前只推送台区总量，前端无法展示每类设备的目标值与偏差
func (s *courtsBalanceService) AllocateMockOutputs(ctx context.Context, courtsId string, counts float32) []*api.BalanceOutput {
	outputs := make([]*api.BalanceOutput, 0, 3)
	if courtsId == "" || s.yfkAdapter == nil {
		return outputs
	}

	outputs = s.handleCourtsOutputList(ctx, courtsId)
	if len(outputs) == 0 || isZero(counts, 2) {
		return outputs
	}

	s.allocateCourtsOutputs(outputs, counts)
	return outputs
}
