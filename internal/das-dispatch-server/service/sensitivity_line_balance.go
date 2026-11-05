package service

import (
	"context"
	"encoding/json"
	"fmt"
	"go.uber.org/zap"
	"log"
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/api/feeder"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasefeeder"
	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/enums"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store/mqttclient"
	"git.utapp.cn/das-go/internal/das-dispatch-server/utils"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
)

// SensitivityLineBalanceTask 线路平衡灵敏度计算任务
type SensitivityLineBalanceTask struct {
	balanceInputRepo             store.BalanceInputRepository
	balanceOutputRepo            store.BalanceOutputRepository
	balanceManagerRepo           store.BalanceManagerRepository
	balanceControlLogRepo        store.BalanceControlLogRepository
	balanceConfigService         BalanceConfigService
	lineBalanceHelper            LineBalanceHelper
	iYfkAdapterService           IYfkAdapterService
	currentLbStatusService       CurrentLbStatusService
	switchEquipmentStatusService SwitchEquipmentStatusService
	sensitivityService           SensitivityService
	topoService                  httpclient.TopoAnalysisService
	baseFeederService            httpclient.BaseFeederService
	redisClient                  *redis.Redis
	// 配置参数
	tenantId                          string
	tokenId                           string
	voltageProp                       string // 从配置文件读取，默认"Ua/Uab1"
	electricityProp                   string // 从配置文件读取，默认"Ia1"
	calcOverLoadedMinutes             int    // 从配置文件读取，默认120分钟
	autoSendYkFlag                    bool   // 从配置文件读取，默认false
	balanceNodeNum                    int    // 从配置文件读取，需要几个台区进行馈线平衡，默认3个
	toCloseStorageTag                 bool   // 从配置文件读取，是否关闭储能标志 true
	queryToCloseStorageManagerMinutes int    // 从配置文件读取，查询关闭储能管理器的时间范围（分钟） 45
	toCloseStorageAfterMinutes        int64  // 从配置文件读取，关闭储能的延迟时间（分钟）15

	// 线程本地变量
	currentLine           sync.Map
	hasClosedStorageMgrId sync.Map // 缓存已关闭储能的管理器ID，key: lineId, value: managerId
	localCache            sync.Map // 本地缓存，用于模拟调试
}

// LineBalanceHelper 线路平衡辅助接口
type LineBalanceHelper interface {
	StorageCharge()
	StorageDischarge()
	Clear()
	PutLogCount(managerId string, logCount int)
	ClearLogCount(managerId string)
	GetNeedToHandleCount(managerId string) *atomic.Int32
	CompleteManager(controlManageId string)
}

// DefaultCalculateVoltagePassRateParam 返回默认的电压合格率计算参数
func DefaultCalculateVoltagePassRateParam() api.CalculateVoltagePassRateParam {
	return api.DefaultCalculateVoltagePassRateParam()
}

// DefaultCalculateLoadRateParam 返回默认的负载率计算参数
func DefaultCalculateLoadRateParam() api.CalculateLoadRateParam {
	return api.DefaultCalculateLoadRateParam()
}

// NewSensitivityLineBalanceTask 创建任务实例
func NewSensitivityLineBalanceTask(
	balanceInputRepo store.BalanceInputRepository,
	balanceOutputRepo store.BalanceOutputRepository,
	balanceManagerRepo store.BalanceManagerRepository,
	balanceControlLogRepo store.BalanceControlLogRepository,
	balanceConfigService BalanceConfigService,
	lineBalanceHelper LineBalanceHelper,
	iYfkAdapterService IYfkAdapterService,
	currentLbStatusService CurrentLbStatusService,
	switchEquipmentStatusService SwitchEquipmentStatusService,
	sensitivityService SensitivityService,
	topoService httpclient.TopoAnalysisService,
	redisClient *redis.Redis,
	baseFeederService httpclient.BaseFeederService,
	voltageProp string,
	electricityProp string,
	calcOverLoadedMinutes int,
	autoSendYk bool,
	balanceNodeNum int,
	toCloseStorageTag bool,
	queryToCloseStorageManagerMinutes int,
	toCloseStorageAfterMinutes int,
) *SensitivityLineBalanceTask {
	return &SensitivityLineBalanceTask{
		balanceInputRepo:                  balanceInputRepo,
		balanceOutputRepo:                 balanceOutputRepo,
		balanceManagerRepo:                balanceManagerRepo,
		balanceControlLogRepo:             balanceControlLogRepo,
		balanceConfigService:              balanceConfigService,
		lineBalanceHelper:                 lineBalanceHelper,
		iYfkAdapterService:                iYfkAdapterService,
		currentLbStatusService:            currentLbStatusService,
		switchEquipmentStatusService:      switchEquipmentStatusService,
		sensitivityService:                sensitivityService,
		topoService:                       topoService,
		baseFeederService:                 baseFeederService,
		redisClient:                       redisClient,
		tenantId:                          "yfk",
		tokenId:                           "",
		voltageProp:                       voltageProp,
		electricityProp:                   electricityProp,
		calcOverLoadedMinutes:             calcOverLoadedMinutes,
		autoSendYkFlag:                    autoSendYk,
		balanceNodeNum:                    balanceNodeNum,
		toCloseStorageTag:                 toCloseStorageTag,
		queryToCloseStorageManagerMinutes: queryToCloseStorageManagerMinutes,
		toCloseStorageAfterMinutes:        int64(toCloseStorageAfterMinutes),
	}
}

// CalcLineBalance 计算线路平衡
func (t *SensitivityLineBalanceTask) CalcLineBalance(ctx context.Context, lineId string) error {
	_, err := t.TaskCalcLine(ctx, lineId, true)
	return err
}

// LineBalance 定时主动平衡处理
func (t *SensitivityLineBalanceTask) LineBalance() error {
	// 1、获取所有运行的馈线
	ctx := context.Background()
	lineIds, err := t.balanceConfigService.ListRunConfigLineIds(ctx)
	if err != nil {
		log.Printf("获取运行配置线路ID失败: %v", err)
		return err
	}

	if len(lineIds) == 0 {
		return nil
	}

	for _, lineId := range lineIds {
		func(lineId string) {
			defer func() {
				if r := recover(); r != nil {
					log.Printf("馈线主动平衡出错了: %s, 错误: %v", lineId, r)
				}
			}()
			_, err := t.TaskCalcLine(ctx, lineId, true)
			if err != nil {
				log.Printf("馈线主动平衡出错了: %s, 错误: %v", lineId, err)
			}
		}(lineId)
	}
	return nil
}

// TaskCalcLine 馈线主动平衡处理（核心方法）
func (t *SensitivityLineBalanceTask) TaskCalcLine(ctx context.Context, lineId string, needToSendControl bool) (*api.LineBalanceParamVo, error) {
	// 清除模拟残留的状态，设置在上下文设置此次平衡的馈线id
	t.ClearMock()
	t.currentLine.Store("current", lineId)

	// 1、查询当前馈线主动平衡的启用的配置信息
	balanceConfigs, err := t.balanceConfigService.SpecialHandleConfig(ctx, lineId)
	if err != nil {
		return nil, fmt.Errorf("查询平衡配置失败: %w", err)
	}

	if len(balanceConfigs) == 0 {
		return nil, fmt.Errorf("未配置控制参数: %s", lineId)
	}

	now := time.Now()

	// 1.计算实际值、命令调节值
	lbFirstCalculateResponse := t.calculateRealValueAndP(ctx, balanceConfigs, now, lineId)
	calculateResponses := lbFirstCalculateResponse.CalculateResponses
	calculateResponseToBalance := lbFirstCalculateResponse.CalculateResponseToBalance

	// 2.对input信息进行保存，需要判断是否全部平衡
	allBalance := len(calculateResponseToBalance) == 0

	dataType := enums.DataTypeHistoryPointCount

	// 保存开关状态
	var balanceManager *api.BalanceManager
	if allBalance {
		balanceManager = t.handleBalanceManagerWhenInBalance(ctx, lineId, now)
		err := t.switchEquipmentStatusService.RemoveByManageId(ctx, balanceManager.ID)
		if err != nil {
			return nil, err
		}
	} else {
		t.clearInitManager(ctx, lineId)
		balanceManager = t.genBalanceManager(lineId, now, enums.BalanceStatusNoBalance, dataType)
	}

	// 处理开关设备状态
	t.handleSwitchEquipmentStatus(ctx, calculateResponses, balanceManager, dataType)

	res := &api.LineBalanceParamVo{}

	// 处理input，因为所有都平衡时候，input是重新计算的，不用入库保存，到这一步肯定是不平衡的
	inputs := make([]*api.BalanceInput, 0)
	for i := range calculateResponses {
		input := t.genInput(calculateResponses[i], balanceManager)
		calculateResponses[i].BalanceInput = input
		inputs = append(inputs, input)

		if calculateResponses[i].BalanceManageVO != nil {
			calculateResponses[i].BalanceManageVO.BalanceInput = input
		}
	}

	if allBalance {
		res.Inputs = inputs
		// 关闭储能
		t.closeStorageWhenInBalance(ctx, lineId, now)
		return res, nil
	}

	// 保存输入
	err = t.balanceInputRepo.SaveOrUpdateBatch(ctx, inputs)
	if err != nil {
		return nil, err
	}

	// 3.对不全平衡的时候，进行调度处理
	// 3.1 根据计算出来的ΔP进行调度
	for _, calculate := range calculateResponseToBalance {
		var balanceManageVO *api.BalanceManageVO

		if calculate.NeedToAllocateP {
			balanceManageVO = t.toBalance(ctx, calculate, balanceManager, needToSendControl)
		} else {
			balanceManageVO = calculate.BalanceManageVO
			if balanceManageVO != nil {
				balanceManageVO.BalanceManager = balanceManager
				t.handleBalanceManageVO(ctx, balanceManageVO, needToSendControl)
			}
		}

		// 保存这次平衡
		err = t.saveThisManage(ctx, balanceManageVO, calculate)
		if err != nil {
			return nil, fmt.Errorf("保存这次管理失败: %w", err)
		}

		if needToSendControl {
			// 处理output，并且更新下发的功率,并且发指令
			t.saveControlAndSendCmd(ctx, balanceManageVO)

			// 推送处理
			t.pushControl(ctx, balanceManageVO, lineId)
		}

		res.ManageId = balanceManager.ID
		res.BalanceDispatchType = balanceManager.BalanceDispatchType

		outputs := make([]*api.BalanceOutput, 0)
		if balanceManageVO != nil {
			for _, output := range balanceManageVO.OutputMap {
				outputs = append(outputs, &output)
			}
		}
		res.Outputs = outputs

		break
	}

	// 按优先级排序
	sort.Slice(inputs, func(i, j int) bool {
		return inputs[i].PriorityLevel.Code < inputs[j].PriorityLevel.Code
	})

	res.Inputs = inputs
	counts := float32(0)
	for _, vo := range inputs {
		counts += vo.ControlValue
	}
	res.Counts = counts

	t.currentLine.Delete("current")
	return res, nil
}

// handleSwitchEquipmentStatus 处理开关设备状态
func (t *SensitivityLineBalanceTask) handleSwitchEquipmentStatus(ctx context.Context, calculateResponses []*api.CalculateResponse, balanceManager *api.BalanceManager, dataType enums.DataType) {
	for i := range calculateResponses {
		switchEquipmentStatusList := calculateResponses[i].SwitchEquipmentStatusList
		if len(switchEquipmentStatusList) == 0 {
			continue
		}

		switchEquipmentStatuses := t.genSwitchEquipmentStatus(switchEquipmentStatusList, calculateResponses[i].Now, balanceManager.ID, dataType)
		calculateResponses[i].SwitchEquipmentStatuses = switchEquipmentStatuses
		err := t.switchEquipmentStatusService.SaveOrUpdateBatch(ctx, switchEquipmentStatuses)
		if err != nil {
			return
		}
	}
}

// genSwitchEquipmentStatus 生成SwitchEquipmentStatus列表
func (t *SensitivityLineBalanceTask) genSwitchEquipmentStatus(switchEquipmentStatusList []*api.SwitchEquipmentStatusVO, now time.Time, manageId string, dataType enums.DataType) []*api.SwitchEquipmentStatus {
	switchEquipmentStatuses := make([]*api.SwitchEquipmentStatus, 0, len(switchEquipmentStatusList))

	for _, balanceSwitch := range switchEquipmentStatusList {
		switchEquipmentStatus := &api.SwitchEquipmentStatus{
			Id:                 utils.GenerateUUID(),
			CreateTime:         now,
			FirstMrid:          balanceSwitch.FirstMrid,
			FirstEquipmentName: balanceSwitch.FirstEquipmentName,
			SecondMrid:         balanceSwitch.SecondMrid,
			CourtsId:           balanceSwitch.CourtsId,
			CurrentU:           balanceSwitch.CurrentU,
			CurrentP1:          balanceSwitch.CurrentP1,
			CurrentI:           balanceSwitch.CurrentI,
			RatedI:             balanceSwitch.RatedI,
			RatedVoltage:       balanceSwitch.RatedVoltage,
			IdentifyType:       balanceSwitch.IdentifyType,
			CurrentValue:       balanceSwitch.CurrentValue,
			ManageId:           manageId,
			DataType:           dataType,
			ChosenFlag:         balanceSwitch.ChosenFlag,
		}
		switchEquipmentStatuses = append(switchEquipmentStatuses, switchEquipmentStatus)
	}
	return switchEquipmentStatuses
}

// genInput 生成BalanceInput
func (t *SensitivityLineBalanceTask) genInput(response *api.CalculateResponse, balanceManager *api.BalanceManager) *api.BalanceInput {
	balanceConfig := response.BalanceConfig

	input := &api.BalanceInput{
		ID:              utils.GenerateUUID(),
		Identifier:      balanceConfig.Identifier,
		AreaID:          balanceConfig.AreaId,
		ControlTime:     &response.Now,
		LimitCondition:  balanceConfig.LimitCondition,
		PriorityLevel:   balanceConfig.PriorityLevel,
		LimitValue:      balanceConfig.LimitValue,
		LimitUnit:       balanceConfig.LimitUnit,
		ControlManageID: balanceManager.ID,
		ControlValue:    0.0,
	}

	// 设置实际值
	input.RealValue = float32(response.Value)

	return input
}

// CalcLinePFunc 计算线路 P 的函数类型
// 方法作用：根据线路平衡管理请求和计算响应，计算线路的调节功率
// 必要性：用于模拟平衡时注入不同的计算逻辑（电压/电流/交换功率）
type CalcLinePFunc func(ctx context.Context, req api.LineBalanceManageReq, response *api.CalculateResponse)

// MockBalance 模拟进行平衡处理
// 方法作用：根据前端传入的模拟参数执行平衡调度
// 必要性：用于模拟调试平衡算法，不实际下发控制命令
func (t *SensitivityLineBalanceTask) MockBalance(ctx context.Context, mockLineBalanceVO *api.MockLineBalanceVO, balanceDto *api.BalanceDto, dataType enums.DataType, calcLinePFunc CalcLinePFunc) *api.BalanceManageVO {
	toBalanceSwitch := mockLineBalanceVO.EquipmentStatusVOs
	response := api.NewCalculateResponse()
	lineBalanceManageReq := api.LineBalanceManageReq{}

	// 当前时间
	now := balanceDto.Now
	if now == nil {
		n := time.Now()
		now = &n
	}
	lineBalanceManageReq.Now = *now
	lineId := mockLineBalanceVO.LineId
	t.currentLine.Store("current", lineId)
	lineBalanceManageReq.BalanceDto = balanceDto
	lineBalanceManageReq.LineId = lineId
	response.SwitchEquipmentStatusList = toBalanceSwitch
	response.BalanceConfig = mockLineBalanceVO.BalanceConfig
	response.Type = mockLineBalanceVO.IdentifyType
	response.Value = float64(mockLineBalanceVO.MockValue)

	// 计算线路不重过载的ΔI，ΔP;电压合格率等
	calcLinePFunc(ctx, lineBalanceManageReq, response)
	if response.PassFlag || response.ToNext {
		balanceManageVO := &api.BalanceManageVO{
			BreakUp: true,
		}
		return balanceManageVO
	}

	balanceManager := t.genBalanceManager(lineId, *now, enums.BalanceStatusNoBalance, dataType)

	switchEquipmentStatusList := response.SwitchEquipmentStatusList
	if len(switchEquipmentStatusList) > 0 {
		switchEquipmentStatuses := t.genSwitchEquipmentStatus(switchEquipmentStatusList, *now, balanceManager.ID, dataType)
		response.SwitchEquipmentStatuses = switchEquipmentStatuses
		err := t.switchEquipmentStatusService.SaveOrUpdateBatch(ctx, switchEquipmentStatuses)
		if err != nil {
			log.Printf("保存开关设备状态失败: %v", err)
		}
	}

	input := t.genInput(response, balanceManager)
	err := t.balanceInputRepo.SaveOrUpdateBatch(ctx, []*api.BalanceInput{input})
	if err != nil {
		log.Printf("保存输入记录失败: %v", err)
	}

	var balanceManageVO *api.BalanceManageVO
	if mockLineBalanceVO.IdentifyType == enums.IdentifyVoltageQualified || mockLineBalanceVO.IdentifyType == enums.IdentifyLineNotOverload {
		balanceManageVO = response.BalanceManageVO
		if balanceManageVO == nil || response.ToNext {
			return nil
		}
		balanceManageVO.BalanceManager = balanceManager
		t.handleBalanceManageVO(ctx, balanceManageVO, true)
	} else {
		balanceManageVO = t.toBalance(ctx, response, balanceManager, true)
	}

	balanceManageVO.BalanceInput = input
	err = t.saveThisManage(ctx, balanceManageVO, response)
	if err != nil {
		log.Printf("保存管理记录失败: %v", err)
	}
	t.saveControlAndSendCmd(ctx, balanceManageVO)

	balanceConfigs, _ := t.balanceConfigService.SpecialHandleConfig(ctx, lineId)
	t.buQuanInput(ctx, balanceConfigs, lineId, map[enums.IdentifyTypeEnum]bool{response.Type: true}, balanceManager.ID, nil)

	return balanceManageVO
}

// buQuanInput 补全Input，相当于补丁代码
func (t *SensitivityLineBalanceTask) buQuanInput(ctx context.Context, list []*api.BalanceConfig, lineId string, hasGenInputTypes map[enums.IdentifyTypeEnum]bool, manageId string, historyLastManager *api.BalanceManager) {
	buDingInputs := make([]*api.BalanceInput, 0)

	for _, balanceConfig := range list {
		if balanceConfig.Identifier.Key == "" {
			continue
		}
		// 排除已经调节的
		if hasGenInputTypes[balanceConfig.Identifier] {
			continue
		}

		// 此处打一个补丁 todo,后续删除
		// 按优先级进行执行，执行了一个就跳出。下面要调的等待前面调的
		vo := &api.BalanceInput{
			ID:              utils.GenerateUUID(),
			ControlManageID: manageId,
			Identifier:      balanceConfig.Identifier,
			PriorityLevel:   balanceConfig.PriorityLevel,
			LimitCondition:  balanceConfig.LimitCondition,
			LimitValue:      balanceConfig.LimitValue,
			LimitUnit:       balanceConfig.LimitUnit,
		}

		expression := fmt.Sprintf("0 %s %f", balanceConfig.LimitCondition.Symbol(), balanceConfig.LimitValue)

		if utils.ExpressionBoolEval(expression) {
			vo.ControlValue = 0.0
			vo.RealValue = 0.0
		} else {
			vo.ControlValue = 0.0
			vo.RealValue = 100.0
		}

		buDingInputs = append(buDingInputs, vo)
	}

	err := t.balanceInputRepo.SaveOrUpdateBatch(ctx, buDingInputs)
	if err != nil {
		log.Printf("补全Input保存失败: %v", err)
	}
}

// closeStorageWhenInBalance 当发生重过载情况时，调控完成后，关闭储能的充放电
// 防止一次性储能充(放)完，后续不平衡就无法调控了
func (t *SensitivityLineBalanceTask) closeStorageWhenInBalance(ctx context.Context, lineId string, now time.Time) {
	if !t.toCloseStorageTag {
		// 不关闭直接退出
		return
	}

	// 平衡状态，超过预定的平衡调控时间，考虑关闭充电的储能
	lastNotBalanceManagers, err := t.balanceManagerRepo.ListLastNotBalance(ctx, lineId, now.Add(-time.Duration(t.queryToCloseStorageManagerMinutes)*time.Minute))
	if err != nil {
		log.Printf("查询最近不平衡管理记录失败: %v", err)
		return
	}
	if len(lastNotBalanceManagers) == 0 {
		return
	}

	// 按时间倒序
	sort.Slice(lastNotBalanceManagers, func(i, j int) bool {
		return lastNotBalanceManagers[i].CreateTime.After(lastNotBalanceManagers[j].CreateTime)
	})

	// 获取缓存中已关闭储能的管理器ID
	lastManagerIdInCache := t.getHasClosedStorageManagerId(lineId)
	lastNotBalanceManager := lastNotBalanceManagers[0]

	if lastNotBalanceManager.ID == lastManagerIdInCache {
		log.Printf("当前检测平衡，检测到上次不平衡调度已经关闭储能, lineId=%s", lineId)
		return
	}

	// 此时恰好有调度的情况
	if lastNotBalanceManager.ManagerProcessStatus == enums.ManagerStatusInProgress {
		return
	}

	// 检查时间间隔
	minutesSinceCreate := int64(now.Sub(lastNotBalanceManager.CreateTime).Minutes())
	if minutesSinceCreate <= t.toCloseStorageAfterMinutes {
		return
	}

	// 查询控制记录
	managerIds := make([]string, 0, len(lastNotBalanceManagers))
	for _, manager := range lastNotBalanceManagers {
		managerIds = append(managerIds, manager.ID)
	}
	balanceControlLogs, err := t.balanceControlLogRepo.ListByManagerIds(ctx, managerIds)
	if err != nil {
		log.Printf("查询控制记录失败: %v", err)
		return
	}
	if len(balanceControlLogs) == 0 {
		return
	}

	// 按controlId去重
	controlIdToLogMap := make(map[string]*api.BalanceControlLog)
	for _, logInfo := range balanceControlLogs {
		if _, exists := controlIdToLogMap[logInfo.ControlID]; !exists {
			controlIdToLogMap[logInfo.ControlID] = logInfo
		}
	}

	// 遍历处理每个控制记录
	for _, controlLog := range controlIdToLogMap {
		// 查看是否已经是关闭状态
		powerInfo, err := t.iYfkAdapterService.GetStatisticData(ctx, t.tokenId, controlLog.AreaID, "")
		if err != nil {
			log.Printf("获取功率信息失败: %v", err)
			continue
		}
		if powerInfo == nil {
			continue
		}

		// 判断储能功率是否为零
		if !utils.IsZeroFloat64(powerInfo.StoragePac, 2) {
			log.Printf("关闭储能充电: areaId=%s, areaName=%s", controlLog.AreaID, controlLog.AreaName)
			t.setHasClosedStorageManagerIdToCache(lineId, lastNotBalanceManager.ID)

			// 关闭储能 - 设置功率为0
			err := t.iYfkAdapterService.SendSetParamCmd(ctx, controlLog.ControlID, "@@DISPATCH@@",
				t.tokenId, "TotW_Set_StorageD",
				"0",
				1, utils.GenerateUUID())
			if err != nil {
				log.Printf("发送关闭储能命令失败: %v", err)
			}
		}
	}
}

// getHasClosedStorageManagerId 获取已关闭储能的管理器ID
func (t *SensitivityLineBalanceTask) getHasClosedStorageManagerId(lineId string) string {
	value, ok := t.hasClosedStorageMgrId.Load(lineId)
	if !ok {
		return ""
	}
	return value.(string)
}

// setHasClosedStorageManagerIdToCache 设置已关闭储能的管理器ID到缓存
func (t *SensitivityLineBalanceTask) setHasClosedStorageManagerIdToCache(lineId, managerId string) {
	t.hasClosedStorageMgrId.Store(lineId, managerId)
}

// handleBalanceManagerWhenInBalance 平衡时处理管理器
// 当处于平衡的时候，处理 BalanceManager 管理表
func (t *SensitivityLineBalanceTask) handleBalanceManagerWhenInBalance(ctx context.Context, lineId string, now time.Time) *api.BalanceManager {
	// 查询最新的管理记录
	balanceManagerLast, err := t.balanceManagerRepo.QueryLastManager(ctx, lineId)

	// 判断是否不需要生成新的记录
	noNeedToGen := err == nil && balanceManagerLast != nil &&
		balanceManagerLast.BalanceStatus == enums.BalanceStatusHasBalance &&
		balanceManagerLast.DataType == enums.DataTypeHistoryPointCount &&
		(balanceManagerLast.BalanceDispatchType == nil ||
			balanceManagerLast.SumCalculateBalanceValue == 0)

	if noNeedToGen {
		// 更新已有记录
		balanceManagerLast.UpdateTime = now
		err := t.balanceManagerRepo.UpdateBalanceManager(ctx, balanceManagerLast)
		if err != nil {
			return nil
		}
		return balanceManagerLast
	}

	// 生成新的管理记录
	balanceManager := t.genBalanceManager(lineId, now, enums.BalanceStatusHasBalance, "HISTORY_POINT_COUNT")
	err = t.balanceManagerRepo.SaveBalanceManager(ctx, balanceManager)
	if err != nil {
		return nil
	}
	return balanceManager
}

// genBalanceManager 生成平衡管理器
func (t *SensitivityLineBalanceTask) genBalanceManager(lineId string, now time.Time, status enums.BalanceStatus, dataType enums.DataType) *api.BalanceManager {
	return &api.BalanceManager{
		ID:                   utils.GenerateUUID(),
		FeederID:             lineId,
		CreateTime:           now,
		UpdateTime:           now,
		BalanceStatus:        status,
		ManagerProcessStatus: enums.ManagerStatusDataInit,
		DataType:             dataType,
	}
}

// calculateRealValueAndP 计算实际值和调节值
func (t *SensitivityLineBalanceTask) calculateRealValueAndP(ctx context.Context, balanceConfigs []*api.BalanceConfig, now time.Time, lineId string) *api.LbFirstCalculateResponse {
	calculateResponses := make([]*api.CalculateResponse, 0)
	hasGenInputTypes := make(map[enums.IdentifyTypeEnum]bool)

	for _, balanceConfig := range balanceConfigs {
		balanceDto := api.BalanceDto{
			AreaType:  enums.AreaTypeLine,
			Now:       &now,
			AllotType: balanceConfig.Allot,
		}

		lineBalanceManageReq := api.LineBalanceManageReq{
			LineId:     lineId,
			Now:        now,
			BalanceDto: &balanceDto,
		}

		switch balanceConfig.Identifier {
		case enums.IdentifyVoltageQualified:
			balanceDto.IdentifyType = enums.IdentifyVoltageQualified
			calculateResponse := t.calcLineVoltagePassPercentage(ctx, balanceConfig, lineBalanceManageReq)
			if !calculateResponse.ToNext {
				t.calcLineVoltageToBalanceP(ctx, lineBalanceManageReq, calculateResponse)
			}
			calculateResponses = append(calculateResponses, calculateResponse)
			hasGenInputTypes[enums.IdentifyVoltageQualified] = true

		case enums.IdentifyLineNotOverload:
			balanceDto.IdentifyType = enums.IdentifyLineNotOverload
			calculateResponse := t.calcLineNotOverLoaded(ctx, balanceConfig, lineBalanceManageReq)
			if !calculateResponse.ToNext {
				t.calcLineOverLoadedP(ctx, lineBalanceManageReq, calculateResponse)
			}
			calculateResponses = append(calculateResponses, calculateResponse)
			hasGenInputTypes[enums.IdentifyLineNotOverload] = true

		case enums.IdentifyExchangePower:
			balanceDto.IdentifyType = enums.IdentifyExchangePower
			calculateResponse := t.calcLineExchangePower(ctx, balanceConfig, lineBalanceManageReq)
			if !calculateResponse.ToNext {
				t.calcLineExchangePowerP(ctx, lineBalanceManageReq, calculateResponse)
			}
			calculateResponses = append(calculateResponses, calculateResponse)
			hasGenInputTypes[enums.IdentifyExchangePower] = true

		case enums.IdentifyGreenPowerSupply:
			calculateResponse := api.NewCalculateResponse()
			calculateResponse.BalanceConfig = balanceConfig
			calculateResponse.Value = 100
			calculateResponse.P = 0
			calculateResponse.PassFlag = true
			calculateResponse.ToNext = true
			calculateResponses = append(calculateResponses, calculateResponse)
			hasGenInputTypes[enums.IdentifyGreenPowerSupply] = true
		}
	}

	calculateResponseToBalance := make([]*api.CalculateResponse, 0)
	allBalance := true

	for _, temp := range calculateResponses {
		allBalance = allBalance && temp.PassFlag

		if temp.PassFlag || temp.ToNext {
			continue
		}
		calculateResponseToBalance = append(calculateResponseToBalance, temp)
	}

	return &api.LbFirstCalculateResponse{
		CalculateResponses:         calculateResponses,
		HasGenInputTypes:           hasGenInputTypes,
		CalculateResponseToBalance: calculateResponseToBalance,
	}
}

// clearInitManager 清除初始化状态的管理器
func (t *SensitivityLineBalanceTask) clearInitManager(ctx context.Context, lineId string) {
	balanceManagerLast, err := t.balanceManagerRepo.QueryLastManager(ctx, lineId)
	if err != nil {
		return
	}

	if balanceManagerLast != nil &&
		balanceManagerLast.ManagerProcessStatus == enums.ManagerStatusDataInit &&
		balanceManagerLast.BalanceStatus == enums.BalanceStatusNoBalance {
		err := t.balanceManagerRepo.ClearBalanceManager(ctx, balanceManagerLast.ID)
		if err != nil {
			return
		}
	}
}

// calcLineVoltagePassPercentage 计算线路电压合格率
func (t *SensitivityLineBalanceTask) calcLineVoltagePassPercentage(ctx context.Context, balanceConfig *api.BalanceConfig, req api.LineBalanceManageReq) *api.CalculateResponse {
	lineId := req.LineId

	response := api.NewCalculateResponse()
	response.BalanceConfig = balanceConfig
	response.Type = enums.IdentifyVoltageQualified

	feeders, err := t.baseFeederService.ListByMridList(ctx, &feeder.FeederQueryDTO{MridSet: []string{lineId}})
	if err != nil || len(feeders) == 0 {
		response.ToNext = true
		response.Value = 0
		response.Reason = "馈线信息为空"
		return response
	}

	req.LineInfo = feeders[0]
	balanceDto := req.BalanceDto

	calculateVoltagePassRateParam := req.CalculateVoltagePassRateParam
	if calculateVoltagePassRateParam == nil {
		defaultParam := DefaultCalculateVoltagePassRateParam()
		req.CalculateVoltagePassRateParam = &defaultParam
		calculateVoltagePassRateParam = &defaultParam
	}
	if calculateVoltagePassRateParam.CalculateIntervalSeconds < 0 {
		calculateVoltagePassRateParam.IsCurrentDayPoint = true
	}

	// 1.1 找出馈线下的开关
	switchEquipmentVOs, err := t.iYfkAdapterService.ListSwitch(ctx, lineId)
	if err != nil || len(switchEquipmentVOs) == 0 {
		response.ToNext = true
		response.Value = 0
		response.Reason = "馈线下开关的智能终端为空"
		return response
	}

	// 生成字典 开关的mrid -> SwitchEquipmentVO
	mrid2Switch := make(map[string]*api.SwitchEquipmentVO)
	for _, vo := range switchEquipmentVOs {
		mrid2Switch[vo.FirstMrid] = vo
	}

	now := req.Now

	// 取过去24小时的电压合格点作为计算
	dataStart := now.Add(-24 * time.Hour)

	// 开关终端
	terminalOfSwitchIds := make([]string, 0, len(mrid2Switch))
	for mrid := range mrid2Switch {
		terminalOfSwitchIds = append(terminalOfSwitchIds, mrid)
	}

	if len(terminalOfSwitchIds) == 0 {
		log.Printf("馈线id:【%s】,对应开关终端为空\n", lineId)
		response.ToNext = true
		response.Value = 0
		response.Reason = fmt.Sprintf("馈线id:【%s】,对应开关终端为空", lineId)
		return response
	}

	// 电压
	voltagePropertyName := t.voltageProp

	// 调用历史数据
	mrid2VoltageHistoryYc, err := t.iYfkAdapterService.ListHistoryYc(ctx, terminalOfSwitchIds, voltagePropertyName,
		dataStart.Format("2006-01-02 15:04:05"),
		now.Format("2006-01-02 15:04:05"))
	if err != nil || len(mrid2VoltageHistoryYc) == 0 {
		log.Printf("馈线id:【%s】,未获取到电压的量测点历史数据\n", lineId)
		response.ToNext = true
		response.Value = 0
		response.Reason = fmt.Sprintf("馈线id:【%s】,未获取到电压的量测点历史数据", lineId)
		return response
	}

	// 馈线计算的点
	linePointSum := 0
	// 馈线合格量测点
	linePassPointSum := 0

	controlEquipments := make([]*api.ControlEquipment, 0, len(mrid2VoltageHistoryYc))
	balanceDto.ControlEquipments = controlEquipments

	// 不合格的开关
	notPassSwitchEquipmentStatusList := make([]*api.SwitchEquipmentStatusVO, 0)
	response.SwitchEquipmentStatusList = notPassSwitchEquipmentStatusList

	passSwitchEquipmentStatusList := make([]*api.SwitchEquipmentStatusVO, 0)

	currentLinePass := true

	// 合格的电压合格率列表
	qualifiedVoltagePassPercentageList := make([]float32, 0)

	// 此处有问题，是否按五分钟采上来，未知
	for _, historyYcVo := range mrid2VoltageHistoryYc {
		firstMrid := t.getSwitchFromPointKey(historyYcVo.Mrid)
		totle := historyYcVo.Total

		if totle == 0 {
			continue
		}

		// 需要排序
		data := historyYcVo.Data
		sort.Slice(data, func(i, j int) bool {
			return data[i].Time < data[j].Time
		})

		passNum := 0

		vo, exists := mrid2Switch[firstMrid]
		if !exists {
			continue
		}

		// 额定电压
		ratedVoltage := vo.RatedVoltage
		if ratedVoltage == 0 {
			log.Printf("开关：【%s】未获取到额定电压，忽略。\n", firstMrid)
			continue
		}

		upperLimitU := ratedVoltage * float32(calculateVoltagePassRateParam.OverVoltageRate)
		lowLimitU := ratedVoltage * float32(calculateVoltagePassRateParam.LowVoltageRate)

		// 为了严谨性，历史数据可能存在滞后，设置当前的点作为计算
		currentU := t.queryCurrentU(vo.FirstMrid)
		currentHistoryRecordData := api.HistoryRecordData{
			Value: float64(currentU),
		}
		totle = totle + 1
		data = append(data, currentHistoryRecordData)

		// 合格率逐一判断
		for _, record := range data {
			linePointSum++
			value := record.Value
			// 排除0，null的点
			if value == 0 || utils.IsZeroFloat64(value, 2) {
				totle--
				linePointSum--
				continue
			}

			if value >= float64(lowLimitU) && value <= float64(upperLimitU) {
				passNum++
				linePassPointSum++
			}
		}

		var voltagePassPercentage float32
		// 电压合格百分比
		if totle == 0 {
			voltagePassPercentage = 100.0
			log.Printf("计算电压合格率存在不合格点的记录，为零或者为空，合格率设定为100%%.馈线id:%s\n", lineId)
		} else {
			voltagePassPercentage = 100 * float32(passNum) / float32(totle)
		}

		expression := fmt.Sprintf("%f %s %f", voltagePassPercentage, balanceConfig.LimitCondition.Symbol(), balanceConfig.LimitValue)

		// 开关状态
		switchEquipmentStatusVO := api.SwitchEquipmentStatusVO{
			FirstMrid:          vo.FirstMrid,
			SecondMrid:         firstMrid,
			RatedVoltage:       float64(ratedVoltage),
			FirstEquipmentName: vo.Name,
			CurrentValue:       float64(voltagePassPercentage),
			CurrentU:           float64(currentU),
			CurrentI:           float64(t.queryCurrentI(vo.FirstMrid)),
			CurrentP1:          float64(t.queryCurrentP(vo.FirstMrid)),
			IdentifyType:       balanceConfig.Identifier,
		}

		if utils.ExpressionBoolEval(expression) {
			qualifiedVoltagePassPercentageList = append(qualifiedVoltagePassPercentageList, voltagePassPercentage)
			// 合格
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
	// 电压正常的取正常的
	if len(notPassSwitchEquipmentStatusList) == 0 {
		average := utils.AverageFloat32(qualifiedVoltagePassPercentageList)
		response.Value = float64(average)
		response.SwitchEquipmentStatusList = passSwitchEquipmentStatusList
		err := t.currentLbStatusService.SaveOrUpdateCommon(ctx, response.Value, lineId, response)
		if err != nil {
			return api.NewCalculateResponse()
		}
	} else {
		// 电压不正常的取最不正常的
		sort.Slice(notPassSwitchEquipmentStatusList, func(i, j int) bool {
			return notPassSwitchEquipmentStatusList[i].CurrentValue < notPassSwitchEquipmentStatusList[j].CurrentValue
		})
		switchEquipmentStatusVO := notPassSwitchEquipmentStatusList[0]
		response.Value = switchEquipmentStatusVO.CurrentValue
		response.SwitchEquipmentStatusList = notPassSwitchEquipmentStatusList
	}

	response.LineBalanceManageReq = &req
	return response
}

// calcLineNotOverLoaded 计算线路不重过载
// 方法作用：计算馈线下开关设备的负载率，判断是否持续重过载
// 必要性：用于线路重过载调节的判断依据
func (t *SensitivityLineBalanceTask) calcLineNotOverLoaded(ctx context.Context, balanceConfig *api.BalanceConfig, req api.LineBalanceManageReq) *api.CalculateResponse {
	response := api.NewCalculateResponse()
	response.Type = enums.IdentifyLineNotOverload
	response.BalanceConfig = balanceConfig

	lineId := req.LineId
	now := req.Now

	// 1. 获取馈线下的开关设备
	switchEquipmentList, err := t.iYfkAdapterService.ListSwitch(ctx, lineId)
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
		currentIa := t.queryCurrentI(switchMrid)
		switchEquipmentVO := mrid2Switch[switchMrid]
		ratedCurrent := switchEquipmentVO.RatedCurrent

		if ratedCurrent == 0 {
			log.Printf("执行线路不重过载，一次设备开关：%s，没有配置额定电流，忽略该开关的计算", switchMrid)
			continue
		}

		// 过滤掉当前电流等于0的开关
		if currentIa == 0 {
			continue
		}

		// 计算最新负载率
		IaRatioNewest := currentIa / ratedCurrent
		IaRatioList = append(IaRatioList, IaRatioNewest*100)

		if IaRatioNewest >= 1.0 {
			// 重过载
			switchEquipmentStatusVO := t.fromSwitchEquipmentVO(switchEquipmentVO)
			switchEquipmentStatusVO.CurrentValue = float64(IaRatioNewest * 100)
			switchEquipmentStatusVO.IdentifyType = response.Type
			overLoadSwitchs = append(overLoadSwitchs, &switchEquipmentStatusVO)
		} else {
			switchIdsUse80[switchMrid] = true
		}
	}

	// 4. 查询历史数据（过去2小时）
	minuteIntervalUnit := 5
	calcOverLoadedMinutes := t.calcOverLoadedMinutes
	if calcOverLoadedMinutes == 0 {
		calcOverLoadedMinutes = 120
	}
	currentIntervalNow := t.getIntervalDataTime(now, minuteIntervalUnit)
	twoHoursBefore := currentIntervalNow.Add(-time.Duration(calcOverLoadedMinutes) * time.Minute)

	switchIdsUse80List := make([]string, 0, len(switchIdsUse80))
	for id := range switchIdsUse80 {
		switchIdsUse80List = append(switchIdsUse80List, id)
	}

	electricityPropertyName := t.electricityProp
	if electricityPropertyName == "" {
		electricityPropertyName = "Ia1"
	}
	mrid2IHistoryYc, _ := t.iYfkAdapterService.ListHistoryYc(ctx, switchIdsUse80List, electricityPropertyName,
		twoHoursBefore.Format("2006-01-02 15:04:05"), now.Format("2006-01-02 15:04:05"))

	if len(mrid2IHistoryYc) == 0 {
		log.Printf("馈线下开关的智能终端的电流的历史记录为空，只会使用当前的电流，一次设备的开关id：%v", switchIdsUse80List)
	}

	// 5. 处理历史数据，判断持续过载
	I_time_table := t.toTimeTable(mrid2IHistoryYc, minuteIntervalUnit)

	response.SwitchEquipmentStatusList = overLoadSwitchs

	for pointKey, historyPoint := range I_time_table {
		switchMrid := t.getSwitchFromPointKey(pointKey)
		if len(historyPoint) == 0 {
			continue
		}

		// 合并历史点和当前点
		value := append(historyPoint, api.HistoryRecordData{
			Time:  now.Unix(),
			Value: float64(t.queryCurrentI(switchMrid)),
		})

		over80Num := 0
		isOverload := false
		switchEquipmentVO := mrid2Switch[switchMrid]
		if switchEquipmentVO == nil {
			continue
		}
		ratedCurrent := switchEquipmentVO.RatedCurrent
		if ratedCurrent == 0 {
			continue
		}

		for _, vo := range value {
			if vo == (api.HistoryRecordData{}) {
				continue
			}

			ratio := float32(math.Abs(vo.Value)) / ratedCurrent
			expression := fmt.Sprintf("%f %s %f", 100*ratio, balanceConfig.LimitCondition.Symbol(), balanceConfig.LimitValue)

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

		IaRatioNewest := float32(value[len(value)-1].Value) / ratedCurrent

		if isOverload {
			switchEquipmentStatusVO := t.fromSwitchEquipmentVO(switchEquipmentVO)
			switchEquipmentStatusVO.CurrentValue = float64(IaRatioNewest * 100)
			switchEquipmentStatusVO.IdentifyType = response.Type
			overLoadSwitchs = append(overLoadSwitchs, &switchEquipmentStatusVO)
		} else {
			switchEquipmentStatusVO := t.fromSwitchEquipmentVO(switchEquipmentVO)
			switchEquipmentStatusVO.CurrentValue = float64(IaRatioNewest * 100)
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
				switchEquipmentStatusVO := t.fromSwitchEquipmentVO(switchEquipmentVO)
				ratedCurrent := switchEquipmentVO.RatedCurrent
				if ratedCurrent == 0 {
					ratedCurrent = 12 // 默认值
				}
				IaRatioNewestP := 100 * t.queryCurrentI(switchId) / ratedCurrent
				if IaRatioNewestP > IaRatioTemp {
					IaRatioTemp = IaRatioNewestP
					chosenSwitchId = switchId
				}
				switchEquipmentStatusVO.CurrentValue = float64(IaRatioNewestP)
				switchEquipmentStatusVO.IdentifyType = response.Type
				notOverLoadButHasValueSwitchs = append(notOverLoadButHasValueSwitchs, &switchEquipmentStatusVO)
			}
			currentP := t.queryCurrentP(chosenSwitchId)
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

	// 保存当前线路平衡状态
	err = t.currentLbStatusService.SaveOrUpdateCommon(ctx, response.Value, lineId, response)
	if err != nil {
		log.Printf("保存线路平衡状态失败: %v", err)
	}

	return response
}

// calcLineOverLoadedP 计算重过载调节功率
// 方法作用：根据线路重过载情况计算需要调节的功率值
// 必要性：用于线路重过载时的主动平衡调节
func (t *SensitivityLineBalanceTask) calcLineOverLoadedP(ctx context.Context, req api.LineBalanceManageReq, response *api.CalculateResponse) float64 {
	lineId := req.LineId
	now := req.Now
	response.Now = now

	overLoadSwitchs := response.SwitchEquipmentStatusList
	if len(overLoadSwitchs) == 0 {
		log.Printf("计算馈线不重过载，馈线【%s】上的智能终端为空。", lineId)
		response.Value = 0
		return 0
	}

	// 选择其中一个开关进行平衡处理
	chosenSwitch := t.chooseSwitchToBalanceI(overLoadSwitchs)
	chosenSwitch.ChosenFlag = true
	response.ChosenSwitch = chosenSwitch

	// 当前有功功率
	currentP1 := t.queryCurrentP(chosenSwitch.FirstMrid)
	chosenSwitch.CurrentP1 = float64(currentP1)

	currentI := chosenSwitch.CurrentI
	ratedI := chosenSwitch.RatedI
	balanceDto := req.BalanceDto
	if balanceDto != nil {
		balanceDto.CurrentI = currentI
		balanceDto.CurrentU = chosenSwitch.CurrentU
		balanceDto.CurrentP1 = currentP1
	}

	// 以下有点问题 todo
	secondMrid := chosenSwitch.SecondMrid
	// 这块可能有问题。这个对象是给灵敏度算法用，暂时没用
	controlEquipmentDto := &api.ControlEquipmentDto{
		ControlEquipmentId: secondMrid,
		RegionId:           lineId,
	}

	// 计算ΔI。需要注意单位
	firstMrid := chosenSwitch.FirstMrid
	currentU := chosenSwitch.CurrentU
	balanceConfig := response.BalanceConfig
	// 需要调到哪个比值以下
	toBalanceRateI := 0.8
	if balanceConfig != nil && balanceConfig.LimitValue != 0 {
		toBalanceRateI = float64(balanceConfig.LimitValue) / 100.0
	}

	I0 := currentI - toBalanceRateI*ratedI
	controlEquipmentDto.I = I0
	controlEquipmentDto.CurrentU = currentU
	controlEquipmentDto.CurrentI = currentI

	// ΔI
	if balanceDto != nil {
		balanceDto.SumI = I0
	}

	// 电流重过载，是电流量过大，计算吊塔p的时候，需要取反，是上送功率
	p0 := t.pCalculateWithIa(I0, firstMrid)
	// 调用光伏发电预测接口获取差值p1
	p1 := t.calculatePvForecastDiff(ctx, lineId, now)
	// 调用负荷预测接口获取p2
	p2 := t.calculateLoadForecastDiff(ctx, lineId, now)
	p := p0 + p1 + p2

	// 正向重过载往上输送功率，反向重过载需要吸收功率
	var balanceDispatchType enums.BalanceDispatchType
	if chosenSwitch.CurrentP1 >= 0.0 {
		balanceDispatchType = enums.BalanceDispatchToUp
	} else {
		balanceDispatchType = enums.BalanceDispatchToDown
	}

	if balanceDispatchType == enums.BalanceDispatchToUp {
		response.Value = math.Abs(response.Value)
	} else {
		response.Value = -math.Abs(response.Value)
	}

	if balanceDispatchType == enums.BalanceDispatchToUp {
		response.P = math.Abs(p)
	} else {
		response.P = -math.Abs(p)
	}

	if response.P == 0 {
		response.ToNext = true
		response.Value = 0
		response.PassFlag = true
	}

	feeders, err := t.baseFeederService.ListByMridList(ctx, &feeder.FeederQueryDTO{MridSet: []string{lineId}})
	if err != nil || len(feeders) == 0 {
		log.Printf("计算馈线的线路【%s】上的负载率，从配置服务获取馈线信息为空或者绑定的图形id为空", lineId)
		response.P = 0
		response.ToNext = true
		response.PassFlag = true
		return 0
	}

	// 此处只取台区储能进行调整，光伏暂时不考虑
	t.allocateP0WithSensitivityOverload(ctx, feeders[0], balanceDispatchType, response, chosenSwitch, math.Abs(p))

	return response.P
}

// chooseSwitchToBalanceI 选择需要调节的开关（按电流负载率）
// 方法作用：从重过载开关列表中选择一个进行平衡处理（选择负载率最大的）
// 必要性：确定电流调节的目标开关
func (t *SensitivityLineBalanceTask) chooseSwitchToBalanceI(switchList []*api.SwitchEquipmentStatusVO) *api.SwitchEquipmentStatusVO {
	if len(switchList) == 0 {
		return nil
	}
	// 选择负载率最大的开关
	maxRatio := float64(0)
	chosenIndex := 0
	for i, sw := range switchList {
		ratio := sw.CurrentValue
		if ratio > maxRatio {
			maxRatio = ratio
			chosenIndex = i
		}
	}
	return switchList[chosenIndex]
}

// pCalculateWithIa 根据电流计算功率
// 方法作用：根据电流偏差计算需要调节的功率值
// 必要性：用于电流重过载时的功率计算
func (t *SensitivityLineBalanceTask) pCalculateWithIa(I0 float64, firstMrid string) float64 {
	// 简化实现：使用电流偏差乘以电压估算功率
	// P = I * U * sqrt(3) （三相功率计算）
	currentU := float64(t.queryCurrentU(firstMrid))
	if currentU == 0 {
		currentU = 380 // 默认电压
	}
	// 三相功率公式：P = √3 * U * I
	return math.Sqrt(3) * currentU * I0 / 1000 // 转换为kW
}

// calculatePvForecastDiff 计算光伏发电预测差值
// 方法作用：获取光伏发电预测值与实际值的差值
// 必要性：用于功率调节计算
func (t *SensitivityLineBalanceTask) calculatePvForecastDiff(ctx context.Context, lineId string, now time.Time) float64 {
	// : 实现光伏发电预测接口调用
	return 0
}

// calculateLoadForecastDiff 计算负荷预测差值
// 方法作用：获取负荷预测值与实际值的差值
// 必要性：用于功率调节计算
func (t *SensitivityLineBalanceTask) calculateLoadForecastDiff(ctx context.Context, lineId string, now time.Time) float64 {
	// : 实现负荷预测接口调用
	return 0
}

// calcLineExchangePower 计算线路交换功率
// 方法作用：计算馈线的交换功率变化率，判断是否需要进行功率调节
// 必要性：用于交换功率调节的判断依据
func (t *SensitivityLineBalanceTask) calcLineExchangePower(ctx context.Context, balanceConfig *api.BalanceConfig, req api.LineBalanceManageReq) *api.CalculateResponse {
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
		log.Printf("分配功率为null，采用默认配置100kW")
	}

	// 查询最新交换功率
	powerInfo, err := t.iYfkAdapterService.GetStatisticData(ctx, "", lineId, "")
	if err != nil || powerInfo == nil {
		response.Value = 0
		response.ToNext = true
		response.Reason = "馈线下当前实时交换功率为空" + lineId
		log.Printf(response.Reason)
		return response
	}

	nowPower := powerInfo.TransformerPac
	if nowPower == 0 {
		response.Value = 0
		response.ToNext = true
		response.Reason = "馈线下当前实时交换功率为空" + lineId
		log.Printf(response.Reason)
		return response
	}

	// 查询上一时刻功率（过去1小时的历史数据）
	startTime := req.Now.Add(-1 * time.Hour).Format("2006-01-02 15:04:05")
	endTime := req.Now.Format("2006-01-02 15:04:05")
	historyRecordDataList, err := t.iYfkAdapterService.TransformerPowerLine(ctx, lineId, startTime, endTime)
	if err != nil || len(historyRecordDataList) == 0 {
		log.Printf("馈线下交换功率历史数据为空" + lineId)
		response.ToNext = true
		response.Value = 0
		response.Reason = fmt.Sprintf("馈线id:【%s】,交换功率历史数据为空", lineId)
		return response
	}

	// 获取历史数据中的第一个值
	var lastPower float64
	for _, historyYc := range historyRecordDataList {
		lastPower = historyYc.Value
	}
	if lastPower == 0 {
		response.ToNext = true
		response.Value = 0
		response.Reason = "馈线下前一时刻交换功率为空" + lineId
		log.Printf(response.Reason)
		return response
	}

	log.Printf("最新功率：%f, 分配功率：%s", nowPower, ratedPower)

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
		log.Printf(response.Reason)
	}

	// 保存当前线路平衡状态
	err = t.currentLbStatusService.SaveOrUpdateCommon(ctx, response.Value, lineId, response)
	if err != nil {
		log.Printf("保存线路平衡状态失败: %v", err)
	}

	return response
}

// getSwitchFromPointKey 从测点key获取开关ID
func (t *SensitivityLineBalanceTask) getSwitchFromPointKey(key string) string {
	// 实现逻辑：从测点key解析出开关mrid
	// 例如：MRID:Ua/Uab1 -> MRID
	parts := strings.Split(key, ":")
	if len(parts) >= 1 {
		return parts[0]
	}
	return key
}

// queryCurrentU 获取当前的电压（线电压）
func (t *SensitivityLineBalanceTask) queryCurrentU(mrid string) float32 {
	prop := t.voltageProp
	if prop == "" {
		prop = "Ua/Uab1"
	}
	return t.queryCurrentValue(mrid, prop)
}

// queryCurrentI 获取当前的电流
func (t *SensitivityLineBalanceTask) queryCurrentI(mrid string) float32 {
	prop := t.electricityProp
	if prop == "" {
		prop = "Ia1"
	}
	return t.queryCurrentValue(mrid, prop)
}

// queryCurrentP 获取当前的有功功率
func (t *SensitivityLineBalanceTask) queryCurrentP(mrid string) float32 {
	return t.queryCurrentValue(mrid, "P1")
}

// queryCurrentValue 通用查询当前值（电压/电流/功率）
func (t *SensitivityLineBalanceTask) queryCurrentValue(mrid, prop string) float32 {
	key := "t_dt_yc:" + mrid + ":" + prop

	// 1. 检查模拟缓存
	if t.isMockMode() {
		if val, exists := localCache.Load(key); exists && val != nil {
			if f, err := strconv.ParseFloat(fmt.Sprintf("%v", val), 64); err == nil {
				return float32(f)
			}
		}
	}

	// 2. 从Redis获取实时数据
	if t.redisClient == nil || t.redisClient.Client == nil {
		log.Printf("Redis未初始化，返回默认值0: key=%s", key)
		return 0.0
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	val, err := t.redisClient.Client.HGet(ctx, key, "value").Result()
	if err != nil || val == "" {
		return 0.0
	}

	// 3. 解析并返回
	if f, err := strconv.ParseFloat(val, 64); err == nil {
		return float32(f)
	}

	return 0.0
}

// calcLineVoltageToBalanceP 计算电压调节功率 ΔP
// 方法作用：根据电压偏差计算需要调节的功率值，使用灵敏度算法
// 必要性：用于电压不合格时的主动平衡调节
func (t *SensitivityLineBalanceTask) calcLineVoltageToBalanceP(ctx context.Context, req api.LineBalanceManageReq, response *api.CalculateResponse) float64 {
	switchEquipmentStatusVOS := response.SwitchEquipmentStatusList
	if len(switchEquipmentStatusVOS) == 0 {
		log.Printf("计算馈线【%s】上的电压合格率，开关为空。\n", req.LineId)
		response.P = 0
		return 0
	}

	lineId := req.LineId
	now := req.Now
	response.Now = now

	balanceDto := req.BalanceDto
	// 选择其中一个开关进行平衡处理
	chosenSwitch := t.chooseSwitchToBalance(switchEquipmentStatusVOS)
	chosenSwitch.ChosenFlag = true
	response.ChosenSwitch = chosenSwitch

	secondMrid := chosenSwitch.SecondMrid
	// 这块可能有问题。这个对象是给灵敏度算法用，暂时没用
	controlEquipmentDto := &api.ControlEquipmentDto{
		ControlEquipmentId: secondMrid,
		RegionId:           lineId,
	}

	// 计算ΔV。需要注意单位
	firstMrid := chosenSwitch.FirstMrid
	currentU := t.queryCurrentU(firstMrid)
	v := currentU - float32(chosenSwitch.RatedVoltage)
	controlEquipmentDto.U = float64(v)
	controlEquipmentDto.CurrentU = float64(currentU)
	currentIFloat := float64(t.queryCurrentI(firstMrid))
	controlEquipmentDto.CurrentI = currentIFloat

	// ΔV
	if balanceDto != nil {
		balanceDto.SumU = float64(v)
	}

	if v == 0 {
		log.Printf("计算馈线【%s】上的当前电压为0。\n", req.LineId)
		response.P = 0
		response.ToNext = true
		response.PassFlag = true
		return 0
	}

	feeders, err := t.baseFeederService.ListByMridList(ctx, &feeder.FeederQueryDTO{MridSet: []string{lineId}})
	if err != nil || len(feeders) == 0 {
		log.Printf("计算馈线【%s】上的电压合格率，从配置服务获取馈线信息为空或者绑定的图形id为空\n", lineId)
		response.P = 0
		response.ToNext = true
		response.PassFlag = true
		return 0
	}

	// 获取可调节节点
	var balanceDispatchType enums.BalanceDispatchType
	if v > 0 {
		balanceDispatchType = enums.BalanceDispatchToDown
	} else {
		balanceDispatchType = enums.BalanceDispatchToUp
	}

	// 此处只取台区储能进行调整，光伏暂时不考虑
	t.allocateP0WithSensitivityVoltage(ctx, feeders[0], balanceDispatchType, response, chosenSwitch, float64(v))

	return response.P
}

// chooseSwitchToBalance 选择需要调节的开关
// 方法作用：从开关列表中选择一个进行平衡处理（选择电压偏差最大的）
// 必要性：确定电压调节的目标开关
func (t *SensitivityLineBalanceTask) chooseSwitchToBalance(switchList []*api.SwitchEquipmentStatusVO) *api.SwitchEquipmentStatusVO {
	if len(switchList) == 0 {
		return nil
	}
	// 选择电压偏差最大的开关
	maxDeviation := float64(0)
	chosenIndex := 0
	for i, sw := range switchList {
		deviation := math.Abs(sw.CurrentU - sw.RatedVoltage)
		if deviation > maxDeviation {
			maxDeviation = deviation
			chosenIndex = i
		}
	}
	return switchList[chosenIndex]
}

// allocateP0WithSensitivityVoltage 使用灵敏度算法分配电压调节功率
// 方法作用：根据电压偏差和灵敏度计算各台区的功率分配
// 必要性：核心算法，用于确定各储能设备的调节量
func (t *SensitivityLineBalanceTask) allocateP0WithSensitivityVoltage(ctx context.Context, lineInfo *tbasefeeder.TBaseFeeder, balanceDispatchType enums.BalanceDispatchType, response *api.CalculateResponse, chosenSwitch *api.SwitchEquipmentStatusVO, deltaV float64) {
	// 初始化分配为0
	if response.P == 0 {
		response.P = 0
	}

	if lineInfo == nil {
		log.Printf("lineInfo为空\n")
		return
	}

	lineId := lineInfo.Mrid
	monitorGraph := lineInfo.MonitorGraph

	if monitorGraph == "" {
		log.Printf("获取线路图形ID为空：%s\n", lineId)
		return
	}

	// 获取灵敏度对象
	sensitivityOut := t.getSensitivityByGraphId(monitorGraph, lineId)
	if sensitivityOut == nil {
		log.Printf("获取灵敏度对象SensitivityOut为空：%s\n", lineId)
		return
	}

	// 获取编号映射
	generatrixId2No := sensitivityOut.IdToNumber
	sensitivityArray := sensitivityOut.SensitivityP

	noOfSwitch := generatrixId2No[chosenSwitch.FirstMrid]
	if noOfSwitch == 0 {
		log.Printf("获取灵敏度noOfSwitch为空：%s:%s\n", chosenSwitch.FirstEquipmentName, chosenSwitch.FirstMrid)
		return
	}

	// 获取台区变电站列表（只取储能）
	radioAreaAndTransformerList := t.getRadioAreaAndTransformer(lineId, enums.STORAGE)
	if len(radioAreaAndTransformerList) == 0 {
		log.Printf("馈线的台区变电站列表为空：%s，%v\n", lineId, enums.STORAGE)
		return
	}

	// 获取可调台区信息
	zoneInfos, err := t.iYfkAdapterService.GetControlZoneByLine(ctx, t.tokenId, lineId)
	if err != nil {
		log.Printf("获取可控台区失败：%v\n", err)
		return
	}

	meetZoneIdToZone := make(map[string]api.ZoneInfo)
	for _, zone := range zoneInfos {
		meetZoneIdToZone[zone.Mrid] = zone
	}

	// 台区id -> 变电站
	courtsId2RadioAreaAndTransformerVO := make(map[string]api.RadioAreaAndTransformerVO)
	for _, radioAreaAndTransformerVO := range radioAreaAndTransformerList {
		if _, exists := meetZoneIdToZone[radioAreaAndTransformerVO.RadioAreaMrid]; !exists {
			continue
		}
		courtsId2RadioAreaAndTransformerVO[radioAreaAndTransformerVO.RadioAreaMrid] = radioAreaAndTransformerVO
	}

	// 查找平衡节点
	balanceNodeList := t.findBalanceNodes(lineId, courtsId2RadioAreaAndTransformerVO, balanceDispatchType, api.RangeVOFromStorage, enums.STORAGE)

	// 处理灵敏度系数
	sensitivityBalanceNodes := t.handleSensitivityFunOfDianya(balanceNodeList, generatrixId2No, noOfSwitch, balanceDispatchType, sensitivityArray, chosenSwitch.FirstMrid)

	if len(sensitivityBalanceNodes) == 0 {
		response.ToNext = true
		response.Reason = "没有平衡节点"
		return
	}

	// 创建平衡管理VO
	balanceManageVO := &api.BalanceManageVO{
		CurrentU:            chosenSwitch.CurrentU,
		CurrentI:            chosenSwitch.CurrentI,
		BalanceDispatchType: balanceDispatchType,
		MeetZoneIdToZone:    meetZoneIdToZone,
		Now:                 response.Now.Format(time.RFC3339),
	}

	// 根据调节方向进行功率分配
	toEffect := math.Abs(deltaV)

	var valueFun func(*api.RangeVO) float64
	if balanceDispatchType == enums.BalanceDispatchToUp {
		valueFun = func(rv *api.RangeVO) float64 { return rv.UpValue }
	} else {
		valueFun = func(rv *api.RangeVO) float64 { return rv.DownValue }
	}

	allot := enums.AllotAdjustMean
	if response.BalanceConfig != nil {
		allot = response.BalanceConfig.Allot
	}

	t.commonToBalanceWithSensitivity(toEffect, sensitivityBalanceNodes, balanceManageVO, allot, valueFun)

	// 计算总分配功率
	allocatedP := float64(0)
	for _, node := range sensitivityBalanceNodes {
		if node.AllocatedP != 0 {
			allocatedP += node.AllocatedP
		}
	}

	balanceManageVO.Type2BalanceNode = make(map[enums.EquipmentTypeEnum][]api.BalanceNode)
	balanceManageVO.SumNeedToBalanceP = allocatedP
	balanceManageVO.Type2BalanceNode[enums.STORAGE] = t.convertToBalanceNodes(sensitivityBalanceNodes)

	response.P = allocatedP
	response.BalanceManageVO = balanceManageVO
	response.NeedToAllocateP = false
}

// allocateP0WithSensitivityOverload 使用灵敏度算法分配重过载调节功率
// 方法作用：根据电流偏差和灵敏度计算各台区的功率分配（重过载场景）
// 必要性：核心算法，用于确定各储能设备在重过载时的调节量
func (t *SensitivityLineBalanceTask) allocateP0WithSensitivityOverload(ctx context.Context, lineInfo *tbasefeeder.TBaseFeeder, balanceDispatchType enums.BalanceDispatchType, response *api.CalculateResponse, chosenSwitch *api.SwitchEquipmentStatusVO, p float64) {
	// 初始化分配为0
	if response.P == 0 {
		response.P = 0
	}

	if lineInfo == nil {
		log.Printf("lineInfo为空\n")
		return
	}

	lineId := lineInfo.Mrid
	monitorGraph := lineInfo.MonitorGraph

	if monitorGraph == "" {
		log.Printf("获取线路图形ID为空：%s\n", lineId)
		return
	}

	// 获取灵敏度对象（电流灵敏度 - 重过载场景）
	sensitivityOut, err := t.sensitivityService.GetSensitivityOfCurrent(ctx, monitorGraph, lineId)
	if err != nil {
		log.Printf("获取电流灵敏度对象失败：%s, %v\n", lineId, err)
		return
	}
	if sensitivityOut == nil {
		log.Printf("获取电流灵敏度对象SensitivityOut为空：%s\n", lineId)
		return
	}

	// 获取编号映射
	generatrixId2No := sensitivityOut.IdToNumber
	sensitivityArray := sensitivityOut.SensitivityP

	noOfSwitch := generatrixId2No[chosenSwitch.FirstMrid]
	if noOfSwitch == 0 {
		log.Printf("获取灵敏度noOfSwitch为空：%s:%s\n", chosenSwitch.FirstEquipmentName, chosenSwitch.FirstMrid)
		return
	}

	// 获取台区变电站列表（只取储能）
	radioAreaAndTransformerList := t.getRadioAreaAndTransformer(lineId, enums.STORAGE)
	if len(radioAreaAndTransformerList) == 0 {
		log.Printf("馈线的台区变电站列表为空：%s，%v\n", lineId, enums.STORAGE)
		return
	}

	// 获取可调台区信息
	zoneInfos, err := t.iYfkAdapterService.GetControlZoneByLine(ctx, t.tokenId, lineId)
	if err != nil {
		log.Printf("获取可控台区失败：%v\n", err)
		return
	}

	meetZoneIdToZone := make(map[string]api.ZoneInfo)
	for _, zone := range zoneInfos {
		meetZoneIdToZone[zone.Mrid] = zone
	}

	// 台区id -> 变电站
	courtsId2RadioAreaAndTransformerVO := make(map[string]api.RadioAreaAndTransformerVO)
	for _, radioAreaAndTransformerVO := range radioAreaAndTransformerList {
		if _, exists := meetZoneIdToZone[radioAreaAndTransformerVO.RadioAreaMrid]; !exists {
			continue
		}
		courtsId2RadioAreaAndTransformerVO[radioAreaAndTransformerVO.RadioAreaMrid] = radioAreaAndTransformerVO
	}

	// 查找平衡节点
	balanceNodeList := t.findBalanceNodes(lineId, courtsId2RadioAreaAndTransformerVO, balanceDispatchType, api.RangeVOFromStorage, enums.STORAGE)

	// 处理灵敏度系数（重过载场景）
	sensitivityBalanceNodes := t.handleSensitivityFunOfOverload(balanceNodeList, generatrixId2No, noOfSwitch, balanceDispatchType, sensitivityArray, chosenSwitch.FirstMrid)

	if len(sensitivityBalanceNodes) == 0 {
		response.ToNext = true
		response.Reason = "没有平衡节点"
		return
	}

	// 创建平衡管理VO
	balanceManageVO := &api.BalanceManageVO{
		CurrentU:            chosenSwitch.CurrentU,
		CurrentI:            chosenSwitch.CurrentI,
		BalanceDispatchType: balanceDispatchType,
		MeetZoneIdToZone:    meetZoneIdToZone,
		Now:                 response.Now.Format(time.RFC3339),
	}

	// 根据调节方向进行功率分配
	toEffect := p

	var valueFun func(*api.RangeVO) float64
	if balanceDispatchType == enums.BalanceDispatchToUp {
		valueFun = func(rv *api.RangeVO) float64 { return rv.UpValue }
	} else {
		valueFun = func(rv *api.RangeVO) float64 { return rv.DownValue }
	}

	allot := enums.AllotAdjustMean
	if response.BalanceConfig != nil {
		allot = response.BalanceConfig.Allot
	}

	t.commonToBalanceWithSensitivity(toEffect, sensitivityBalanceNodes, balanceManageVO, allot, valueFun)

	// 计算总分配功率
	allocatedP := float64(0)
	for _, node := range sensitivityBalanceNodes {
		if node.AllocatedP != 0 {
			allocatedP += node.AllocatedP
		}
	}

	balanceManageVO.Type2BalanceNode = make(map[enums.EquipmentTypeEnum][]api.BalanceNode)
	balanceManageVO.SumNeedToBalanceP = allocatedP
	balanceManageVO.Type2BalanceNode[enums.STORAGE] = t.convertToBalanceNodes(sensitivityBalanceNodes)

	response.P = allocatedP
	response.BalanceManageVO = balanceManageVO
	response.NeedToAllocateP = false
}

// handleSensitivityFunOfOverload 处理重过载灵敏度系数
// 方法作用：根据灵敏度矩阵计算各节点的灵敏度系数并排序（重过载场景）
// 必要性：确定功率调节的优先级
func (t *SensitivityLineBalanceTask) handleSensitivityFunOfOverload(balanceNodeList []*api.SensitivityBalanceNode, generatrixId2No map[string]int, noOfSwitch int, balanceDispatchType enums.BalanceDispatchType, sensitivityArray [][]float64, switchMrid string) []*api.SensitivityBalanceNode {
	newNodes := make([]*api.SensitivityBalanceNode, 0)

	for _, node := range balanceNodeList {
		no := generatrixId2No[node.RelatedSwitchId]
		if no == 0 {
			log.Printf("平衡节点关联的开关:[%s]对应的灵敏度编号为空，退出生成平衡节点", node.RelatedSwitchId)
			continue
		}
		if no >= len(sensitivityArray) || noOfSwitch >= len(sensitivityArray[no]) {
			continue
		}
		k := sensitivityArray[no][noOfSwitch]

		if k == 0 {
			continue
		}
		node.K = math.Abs(k)

		if balanceDispatchType == enums.BalanceDispatchToUp {
			rangeVO := node.RangeVO
			if rangeVO != nil {
				node.GenMaxEffect = math.Ceil(math.Abs(rangeVO.UpValue * k))
			}
		} else {
			rangeVO := node.RangeVO
			if rangeVO != nil {
				node.GenMaxEffect = math.Ceil(math.Abs(rangeVO.DownValue * k))
			}
		}
		newNodes = append(newNodes, node)
	}

	if len(newNodes) == 0 {
		return newNodes
	}

	// 此处必须保证一个台区对应一个node
	rawCourstId2BalanceNode := make(map[string]*api.SensitivityBalanceNode)
	for _, node := range newNodes {
		if _, exists := rawCourstId2BalanceNode[node.CourtsId]; !exists {
			rawCourstId2BalanceNode[node.CourtsId] = node
		}
	}

	// 先获取台区id
	zoneIdSet := make(map[string]bool)
	for _, node := range newNodes {
		zoneIdSet[node.CourtsId] = true
	}

	orderNearestZoneIdList := t.getOrderNearestZoneIdList(zoneIdSet, enums.STORAGE, switchMrid)

	res := make([]*api.SensitivityBalanceNode, 0, len(rawCourstId2BalanceNode))
	notMeet := make([]*api.SensitivityBalanceNode, 0)

	// 按照topo按照距离给出的台区id进行对节点进行排序
	for _, zoneId := range orderNearestZoneIdList {
		if node, ok := rawCourstId2BalanceNode[zoneId]; ok {
			res = append(res, node)
		}
	}
	// 对未在topo给出的台区，重新拼接在结果后面
	for _, node := range rawCourstId2BalanceNode {
		if !containIn(orderNearestZoneIdList, node.CourtsId) {
			notMeet = append(notMeet, node)
		}
	}
	res = append(res, notMeet...)
	return res
}

// getOrderNearestZoneIdList 获取按拓扑距离排序的台区列表
// 方法作用：根据拓扑关系获取距离最近的台区顺序
// 必要性：确定功率调节的优先级
func (t *SensitivityLineBalanceTask) getOrderNearestZoneIdList(zoneIdSet map[string]bool, equipmentType enums.EquipmentTypeEnum, switchMrid string) []string {
	value, ok := t.currentLine.Load("current")
	if !ok {
		return make([]string, 0)
	}
	lineId, ok := value.(string)
	if !ok || lineId == "" {
		return make([]string, 0)
	}

	radioAreaAndTransformerList := t.getRadioAreaAndTransformer(lineId, equipmentType)
	if len(radioAreaAndTransformerList) == 0 {
		log.Printf("获取的%s台区列表为空：%s", equipmentType, lineId)
		return make([]string, 0)
	}

	transformerId2RadioArea := make(map[string]string)
	for _, vo := range radioAreaAndTransformerList {
		if !zoneIdSet[vo.RadioAreaMrid] {
			continue
		}
		for _, transformerId := range vo.TransformerIds {
			transformerId2RadioArea[transformerId] = vo.RadioAreaMrid
			break
		}
	}

	if len(transformerId2RadioArea) == 0 {
		log.Printf("满足台区%s的列表为空，馈线%s", equipmentType, lineId)
		return make([]string, 0)
	}

	transformerIds := make([]string, 0, len(transformerId2RadioArea))
	for id := range transformerId2RadioArea {
		transformerIds = append(transformerIds, id)
	}

	balanceRespDTOS, err := t.topoService.OrderNearestTransformerList(context.TODO(), switchMrid, transformerIds)
	if err != nil {
		log.Printf("调用topo获取变压器失败: %v", err)
		return make([]string, 0)
	}

	res := make([]string, 0, len(balanceRespDTOS))
	for _, dto := range balanceRespDTOS {
		if dto == nil || dto.TransformerNodeDTO == nil {
			continue
		}
		transformerId := dto.TransformerNodeDTO.MRID
		zoneId := transformerId2RadioArea[transformerId]
		if zoneId != "" {
			res = append(res, zoneId)
		}
	}

	return res
}

// containIn 检查字符串是否在切片中
func containIn(list []string, val string) bool {
	for _, v := range list {
		if v == val {
			return true
		}
	}
	return false
}

// getSensitivityByGraphId 根据图形ID获取灵敏度
// 方法作用：从灵敏度服务获取线路的灵敏度矩阵
// 必要性：灵敏度算法的基础数据
func (t *SensitivityLineBalanceTask) getSensitivityByGraphId(monitorGraph, lineId string) *api.SensitivityOut {
	ctx := context.Background()
	sensitivityOut, err := t.sensitivityService.GetSensitivityByGraphId(ctx, monitorGraph, lineId)
	if err != nil {
		log.Printf("获取灵敏度矩阵失败: %v", err)
		return nil
	}
	return sensitivityOut
}

// getRadioAreaAndTransformer 获取台区变电站列表
// 方法作用：获取线路下指定类型的台区变电站信息
// 必要性：确定可调节的设备范围
func (t *SensitivityLineBalanceTask) getRadioAreaAndTransformer(lineId string, equipmentType enums.EquipmentTypeEnum) []api.RadioAreaAndTransformerVO {
	ctx := context.Background()
	dto := &api.RadioAreaDTO{
		FeederMrid: lineId,
		Types:      []*enums.EquipmentTypeEnum{&equipmentType},
	}
	data, err := t.iYfkAdapterService.GetRadioAreaByType(ctx, dto)
	if err != nil {
		log.Printf("获取台区变压器列表失败: %v", err)
		return []api.RadioAreaAndTransformerVO{}
	}
	result := make([]api.RadioAreaAndTransformerVO, 0, len(data))
	for _, vo := range data {
		if vo != nil {
			result = append(result, *vo)
		}
	}
	return result
}

// findBalanceNodes 查找平衡节点
// 方法作用：根据台区信息查找可用于功率调节的节点
// 必要性：确定具体的调节设备
func (t *SensitivityLineBalanceTask) findBalanceNodes(lineId string, courtsId2RadioArea map[string]api.RadioAreaAndTransformerVO, balanceDispatchType enums.BalanceDispatchType, rangeFun func(*api.RangeDataVO) *api.RangeVO, equipmentType enums.EquipmentTypeEnum) []*api.SensitivityBalanceNode {
	ctx := context.Background()
	balanceNodeList := make([]*api.SensitivityBalanceNode, 0)

	for courtsId, radioArea := range courtsId2RadioArea {
		// 获取调节范围数据
		rangeData, err := t.iYfkAdapterService.GetRangeData(ctx, t.tenantId, lineId, courtsId)
		if err != nil || rangeData == nil {
			log.Printf("获取台区[%s]调节范围数据失败: %v", courtsId, err)
			continue
		}

		// 查询关联的开关ID
		relatedSwitchId := t.queryRelatedSwitchIdByCourtId(radioArea)
		log.Printf("关联的开关：%s，台区：%s, 变压器：%v", relatedSwitchId, courtsId, radioArea.TransformerIds)

		if relatedSwitchId == "" {
			log.Printf("该台区：%s关联的开关为空", courtsId)
			continue
		}

		// 创建平衡节点
		balanceNode := &api.SensitivityBalanceNode{
			CourtsId:        courtsId,
			CourtsName:      "",
			EquipmentType:   equipmentType,
			RelatedSwitchId: relatedSwitchId,
			RangeDataVO:     rangeData,
			RangeVO:         rangeFun(rangeData),
		}

		// 根据调度类型检查调节能力
		rangeVO := balanceNode.RangeVO
		if balanceDispatchType == enums.BalanceDispatchToUp {
			if rangeVO == nil || rangeVO.UpValue == 0 {
				log.Printf("该台区【%s】的【%s】上调能力为零", courtsId, equipmentType)
				continue
			}
		} else {
			if rangeVO == nil || rangeVO.DownValue == 0 {
				log.Printf("该台区【%s】的【%s】下调能力为零", courtsId, equipmentType)
				continue
			}
		}

		balanceNodeList = append(balanceNodeList, balanceNode)
	}
	return balanceNodeList
}

// queryRelatedSwitchIdByCourtId 根据台区查询关联的开关ID
// 方法作用：查询台区关联的开关设备ID
// 必要性：建立台区与开关设备的关联关系
func (t *SensitivityLineBalanceTask) queryRelatedSwitchIdByCourtId(radioArea api.RadioAreaAndTransformerVO) string {
	if len(radioArea.TransformerIds) == 0 {
		return ""
	}

	for _, transformerId := range radioArea.TransformerIds {
		switchDTOList, err := t.topoService.QueryRelatedSwitchByTransformerId(context.TODO(), transformerId)
		if err != nil {
			log.Printf("查询变压器[%s]关联的开关失败: %v", transformerId, err)
			continue
		}
		for _, switchDTO := range switchDTOList {
			//&& switchDTO.Type == "Breaker"
			if switchDTO != nil && switchDTO.ID != "" {
				return switchDTO.ID
			}
		}
	}

	return ""
}

// handleSensitivityFunOfDianya 处理电压灵敏度系数
// 方法作用：根据灵敏度矩阵计算各节点的灵敏度系数并排序
// 必要性：确定功率调节的优先级
func (t *SensitivityLineBalanceTask) handleSensitivityFunOfDianya(balanceNodeList []*api.SensitivityBalanceNode, generatrixId2No map[string]int, noOfSwitch int, balanceDispatchType enums.BalanceDispatchType, sensitivityArray [][]float64, switchMrid string) []*api.SensitivityBalanceNode {
	newNodes := make([]*api.SensitivityBalanceNode, 0)

	if noOfSwitch < 0 || noOfSwitch >= len(sensitivityArray) {
		log.Printf("开关对应的灵敏度编号为空或越界，退出生成平衡节点")
		return newNodes
	}

	for _, node := range balanceNodeList {
		// 使用关联开关ID查询灵敏度编号（与Java一致）
		no := generatrixId2No[node.RelatedSwitchId]
		if no == 0 {
			log.Printf("平衡节点关联的开关:[%s]对应的灵敏度编号为空，退出生成平衡节点", node.RelatedSwitchId)
			continue
		}
		if no >= len(sensitivityArray) || noOfSwitch >= len(sensitivityArray[no]) {
			continue
		}

		// 获取原始灵敏度系数
		k0 := sensitivityArray[no][noOfSwitch]
		if k0 == 0 {
			continue
		}

		// 系数k：台区 -> 开关（除以1000，与Java一致）
		k := sensitivityArray[no][noOfSwitch] / 1000.0
		node.K = math.Abs(k)

		// 根据调度类型计算最大影响值
		if balanceDispatchType == enums.BalanceDispatchToUp {
			rangeVO := node.RangeVO
			if rangeVO != nil {
				node.GenMaxEffect = math.Abs(rangeVO.UpValue * k)
			}
		} else {
			rangeVO := node.RangeVO
			if rangeVO != nil {
				node.GenMaxEffect = math.Abs(math.Abs(rangeVO.DownValue) * k)
			}
		}
		newNodes = append(newNodes, node)
	}

	// 按GenMaxEffect降序排序（与Java一致）
	sort.Slice(newNodes, func(i, j int) bool {
		return newNodes[i].GenMaxEffect > newNodes[j].GenMaxEffect
	})

	return newNodes
}

// commonToBalanceWithSensitivity 通用灵敏度功率分配
// 方法作用：根据灵敏度系数和配置策略分配功率到各节点
// 必要性：实现功率的优化分配（均分或轮控策略）
func (t *SensitivityLineBalanceTask) commonToBalanceWithSensitivity(toEffect float64, sensitivityBalanceNodes []*api.SensitivityBalanceNode, balanceManageVO *api.BalanceManageVO, allot enums.AllotTypeEnum, valueFun func(*api.RangeVO) float64) {
	if len(sensitivityBalanceNodes) == 0 || toEffect <= 0 {
		return
	}

	firstBalanceNode := sensitivityBalanceNodes[0]
	firstBalanceEffectV := firstBalanceNode.GenMaxEffect

	// 判断距离最短的储能ΔPc是否满足ΔP，直接调节
	if firstBalanceEffectV >= toEffect {
		firstBalanceNode.AllocatedP = math.Ceil(toEffect / firstBalanceNode.K)
		firstBalanceNode.LackToBalanceP0 = 0
		balanceManageVO.WillToP = 0
		balanceManageVO.WillToEffect = 0
		return
	}

	if allot.Key == enums.AllotAdjustAllot.Key {
		// 均分策略
		perEffect := toEffect / float64(len(sensitivityBalanceNodes))
		nodeCount := float64(len(sensitivityBalanceNodes))
		newEffect := perEffect * nodeCount

		balanceManageVO.SumNeedToBalanceEffect = newEffect

		sumNeedToBalanceP := 0.0
		sumNeedToEffect := 0.0
		sumCanAllocateP0 := 0.0
		sumCanEffect := 0.0
		canRemainNodes := make([]*api.SensitivityBalanceNode, 0)

		for _, node := range sensitivityBalanceNodes {
			balanceValue := math.Abs(valueFun(node.RangeVO))
			genMaxEffect := node.GenMaxEffect
			remainEffect := perEffect - genMaxEffect
			k := node.K

			if remainEffect > 0 {
				// 不够平均值
				node.AllocatedP = balanceValue
				node.AllocatedEffect = genMaxEffect
				node.CanToAllocateP = 0
				node.LackToEffect = math.Abs(remainEffect)
				sumNeedToEffect += node.LackToEffect
			} else {
				// 远超平均值
				node.AllocatedP = math.Ceil(perEffect / k)
				node.AllocatedEffect = perEffect
				node.LackToBalanceP0 = 0
				node.LackToEffect = 0
				node.CanToEffect = math.Abs(remainEffect)
				node.CanToAllocateP = math.Ceil(math.Abs(remainEffect) / k)
				sumCanAllocateP0 += node.CanToAllocateP
				sumCanEffect += node.CanToEffect
				canRemainNodes = append(canRemainNodes, node)
			}
		}

		// 以储能优先为第一原则，将剩下的按轮控进行分配
		if sumNeedToEffect > 0 && sumCanEffect > 0 {
			for _, node := range canRemainNodes {
				k := node.K
				canEffect := node.CanToEffect
				oldEffect := sumNeedToEffect
				sumNeedToEffect -= canEffect

				if sumNeedToEffect > 0 {
					// 不能满足剩下待分配的
					node.AllocatedP = node.AllocatedP + math.Ceil(canEffect/k)
					node.AllocatedEffect = node.AllocatedP * k
					node.CanToAllocateP = 0
					node.CanToEffect = 0
					sumNeedToBalanceP -= math.Ceil(sumCanEffect / node.AllocatedP)
				} else {
					// 能满足剩下待分配的
					node.AllocatedP = node.AllocatedP + math.Ceil(oldEffect/k)
					node.AllocatedEffect = node.AllocatedP * k
					node.CanToAllocateP = math.Abs(sumNeedToBalanceP)
					balanceManageVO.WillToP = 0
					sumNeedToBalanceP = 0
					break
				}
			}
		}

		balanceManageVO.WillToP = sumNeedToBalanceP

		sumAllocatedP := 0.0
		allocatedEffect := 0.0
		for _, node := range sensitivityBalanceNodes {
			sumAllocatedP += node.AllocatedP
			allocatedEffect += node.AllocatedEffect
		}

		if allocatedEffect > toEffect {
			balanceManageVO.SumNeedToBalanceP = sumAllocatedP
			balanceManageVO.SumNeedToBalanceEffect = allocatedEffect
			balanceManageVO.WillToP = 0
			balanceManageVO.WillToEffect = 0
		} else {
			balanceManageVO.SumNeedToBalanceEffect = toEffect
			balanceManageVO.WillToEffect = toEffect - allocatedEffect
		}
	} else {
		// 默认轮控策略
		v0 := toEffect
		for _, node := range sensitivityBalanceNodes {
			k := node.K
			temp := v0 - node.GenMaxEffect
			balanceValue := math.Abs(valueFun(node.RangeVO))

			if temp >= 0 {
				node.AllocatedP = balanceValue
				node.AllocatedEffect = node.GenMaxEffect
				v0 = temp
			} else {
				node.AllocatedP = math.Ceil(v0 / k)
				node.AllocatedEffect = v0
				balanceManageVO.WillToP = 0
				balanceManageVO.WillToEffect = 0
				return
			}
			balanceManageVO.WillToEffect = temp
		}
	}
}

// convertToBalanceNodes 转换为BalanceNode结构体
// 方法作用：将灵敏度平衡节点转换为通用平衡节点结构体
// 必要性：统一数据结构，便于存储和处理
func (t *SensitivityLineBalanceTask) convertToBalanceNodes(sensitivityBalanceNodes []*api.SensitivityBalanceNode) []api.BalanceNode {
	result := make([]api.BalanceNode, 0, len(sensitivityBalanceNodes))
	for _, node := range sensitivityBalanceNodes {
		if node != nil {
			balanceNode := api.BalanceNode{
				CourtsId:    node.CourtsId,
				AllocatedP:  node.AllocatedP,
				RangeDataVO: nil,
				RangeVO:     node.RangeVO,
			}
			result = append(result, balanceNode)
		}
	}
	return result
}

// calcLineExchangePowerP 计算交换功率调节量 P
// 方法作用：根据当前交换功率与目标值的偏差，计算需要调节的功率值
// 必要性：用于确定馈线主动平衡的具体调节量
// 计算公式：ΔP = (Pnow - Plast) - Pz * LimitValue% 或根据当前值与限制值的偏差计算
func (t *SensitivityLineBalanceTask) calcLineExchangePowerP(ctx context.Context, req api.LineBalanceManageReq, response *api.CalculateResponse) float64 {
	balanceConfig := response.BalanceConfig
	if balanceConfig == nil {
		return 0
	}

	// 查询馈线的额定分配功率
	ratedPower := balanceConfig.OtherInfo
	if ratedPower == "" {
		ratedPower = "100" // 默认100kW
		log.Printf("分配功率为null，采用默认配置100kW")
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

// toBalance 执行平衡调度
// 方法作用：根据计算结果执行平衡调度，分配功率到各调节设备
// 必要性：核心调度方法，将计算出的调节功率分配到储能、光伏等设备
func (t *SensitivityLineBalanceTask) toBalance(ctx context.Context, calculate *api.CalculateResponse, balanceManager *api.BalanceManager, needToSendControl bool) *api.BalanceManageVO {
	temp := calculate.P
	now := calculate.Now
	feederId := balanceManager.FeederID
	balanceConfig := calculate.BalanceConfig

	// RoundingMode.UP 远离0的取整
	if temp == 0 {
		temp = 0
	}
	// 向上取整
	tempP := math.Ceil(temp)

	manageId := balanceManager.ID

	chosenSwitch := calculate.ChosenSwitch

	// 初始化主动平衡管理类
	balanceManageVO := &api.BalanceManageVO{
		SumNeedToBalanceP: tempP,
		WillToP:           tempP,
		Now:               now.Format(time.RFC3339),
		Type2BalanceNode:  make(map[enums.EquipmentTypeEnum][]api.BalanceNode),
	}

	swtichMrid := ""
	if chosenSwitch != nil {
		swtichMrid = chosenSwitch.FirstMrid
		balanceManageVO.CurrentI = chosenSwitch.CurrentI
		balanceManageVO.CurrentU = chosenSwitch.CurrentU
		balanceManageVO.CurrentP1 = float32(chosenSwitch.CurrentP1)
	}
	balanceManageVO.ControlManageId = manageId
	outputMap := make(map[string]api.BalanceOutput)
	balanceManageVO.OutputMap = outputMap
	balanceManageVO.BalanceInput = calculate.BalanceInput
	balanceManageVO.BalanceManager = balanceManager

	// 获取台区信息
	zoneInfos, err := t.iYfkAdapterService.GetControlZoneByLine(ctx, t.tokenId, feederId)
	if err != nil {
		log.Printf("获取台区信息失败: %v", err)
		return balanceManageVO
	}

	zoneIdToZone := make(map[string]api.ZoneInfo)
	for _, zone := range zoneInfos {
		zoneIdToZone[zone.Mrid] = zone
	}

	// 确定调度类型
	var balanceDispatchType enums.BalanceDispatchType
	if tempP > 0 {
		balanceDispatchType = enums.BalanceDispatchToUp
	} else {
		balanceDispatchType = enums.BalanceDispatchToDown
	}
	balanceManageVO.BalanceDispatchType = balanceDispatchType
	balanceManageVO.MeetZoneIdToZone = zoneIdToZone

	// 1.使用储能进行主动平衡
	t.toBalanceUseEnergyStorage(ctx, feederId, balanceManageVO, swtichMrid, balanceConfig)

	// 2.使用光伏进行主动平衡
	willToP := balanceManageVO.WillToP
	// 判断是否已经调度完
	if willToP > 0 && !t.onlyStorageEnable() {
		// 进行光伏调度
		t.toBalanceUsePhotovoltaic(ctx, feederId, balanceManageVO, swtichMrid, balanceConfig)
	}

	balanceControlLogs := make([]*api.BalanceControlLog, 0)
	balanceManageVO.BalanceControlLogs = balanceControlLogs

	for equipmentType, balanceNodes := range balanceManageVO.Type2BalanceNode {
		for _, balanceNode := range balanceNodes {
			if balanceNode.AllocatedP == 0 {
				log.Printf("该台区【%s】分配【%s】功率为零，忽略", balanceNode.CourtsId, equipmentType)
				continue
			}

			output := outputMap[balanceNode.CourtsId]
			t.genOrSetOutput(&output, outputMap, &balanceNode, zoneIdToZone, balanceManageVO, feederId, balanceDispatchType)

			// 发送指令日志，进行储能，光伏平衡
			if needToSendControl {
				balanceControlLog := t.genBalanceControlLog(&balanceNode, zoneIdToZone, balanceManageVO, balanceDispatchType, equipmentType, feederId)
				balanceControlLogs = append(balanceControlLogs, balanceControlLog)
			}
		}
	}

	// 3.使用负荷专供
	willToP = balanceManageVO.WillToP
	// 判断是否已经调度完
	if willToP != 0 {
		// 进行负荷专供
	} else {
		log.Printf("储能和光伏能够已经调度完成，不需要进行负荷专供。馈线id：%s", feederId)
	}

	return balanceManageVO
}

// onlyStorageEnable 是否仅启用储能
func (t *SensitivityLineBalanceTask) onlyStorageEnable() bool {
	return GetOnlyStorageEnable()
}

// toBalanceUseEnergyStorage 使用储能进行主动平衡
// 方法作用：调用储能设备进行功率调节
// 必要性：实现储能参与主动平衡
func (t *SensitivityLineBalanceTask) toBalanceUseEnergyStorage(ctx context.Context, lineId string, balanceManageVO *api.BalanceManageVO, switchMrid string, balanceConfig *api.BalanceConfig) {
	// 1.获取储能的调节能力
	if switchMrid == "" {
		t.commonGetRange(ctx, lineId, balanceManageVO, enums.STORAGE, api.RangeVOFromStorage, true)
	} else {
		t.commonGetRangeWithTopo(ctx, lineId, balanceManageVO, switchMrid, enums.STORAGE, enums.STORAGE, api.RangeVOFromStorage)
	}

	balanceNodeList := balanceManageVO.Type2BalanceNode[enums.STORAGE]
	if len(balanceNodeList) == 0 {
		log.Printf("暂无可调能力的储能台区，%s，待调节:%f", lineId, balanceManageVO.WillToP)
		reason := balanceManageVO.Reason
		if reason != "" {
			reason = reason + "暂无可调能力的储能台区;"
		} else {
			reason = "暂无可调能力的储能台区;"
		}
		balanceManageVO.Reason = reason
		return
	}

	// 2.根据p的状态进行调度
	t.commonToBalance(balanceNodeList, balanceManageVO, balanceConfig.Allot)
}

// commonGetRange 获取调节范围（通用方法）
// 方法作用：获取指定设备类型的调节范围
// 必要性：确定各台区的调节能力
func (t *SensitivityLineBalanceTask) commonGetRange(ctx context.Context, lineId string, balanceManageVO *api.BalanceManageVO, equipmentType enums.EquipmentTypeEnum, rangeFun func(*api.RangeDataVO) *api.RangeVO, needToGetLimitNum bool) {
	// 获取台区变电站列表
	radioAreaAndTransformerList := t.getRadioAreaAndTransformer(lineId, equipmentType)
	if len(radioAreaAndTransformerList) == 0 {
		log.Printf("馈线的台区变电站列表为空：%s，%v", lineId, equipmentType)
		return
	}

	// 获取可调台区信息
	zoneInfos, err := t.iYfkAdapterService.GetControlZoneByLine(ctx, t.tokenId, lineId)
	if err != nil {
		log.Printf("获取可控台区失败：%v", err)
		return
	}

	meetZoneIdToZone := make(map[string]api.ZoneInfo)
	for _, zone := range zoneInfos {
		meetZoneIdToZone[zone.Mrid] = zone
	}

	// 台区id -> 变电站
	courtsId2RadioAreaAndTransformerVO := make(map[string]api.RadioAreaAndTransformerVO)
	for _, radioAreaAndTransformerVO := range radioAreaAndTransformerList {
		if _, exists := meetZoneIdToZone[radioAreaAndTransformerVO.RadioAreaMrid]; !exists {
			continue
		}
		courtsId2RadioAreaAndTransformerVO[radioAreaAndTransformerVO.RadioAreaMrid] = radioAreaAndTransformerVO
	}

	// 查找平衡节点
	balanceNodeList := make([]api.BalanceNode, 0)
	balanceDispatchType := balanceManageVO.BalanceDispatchType

	for courtsId, _ := range courtsId2RadioAreaAndTransformerVO {
		// 获取调节范围数据
		rangeData, err := t.iYfkAdapterService.GetRangeData(ctx, t.tenantId, lineId, courtsId)
		if err != nil || rangeData == nil {
			log.Printf("获取台区[%s]调节范围数据失败: %v", courtsId, err)
			continue
		}

		rangeVO := rangeFun(rangeData)
		if rangeVO == nil {
			continue
		}

		// 根据调度类型检查调节能力
		if balanceDispatchType == enums.BalanceDispatchToUp {
			if rangeVO.UpValue == 0 {
				log.Printf("该台区【%s】的【%s】上调能力为零", courtsId, equipmentType)
				continue
			}
		} else {
			if rangeVO.DownValue == 0 {
				log.Printf("该台区【%s】的【%s】下调能力为零", courtsId, equipmentType)
				continue
			}
		}

		// 创建平衡节点
		balanceNode := api.BalanceNode{
			CourtsId:    courtsId,
			AllocatedP:  0,
			RangeDataVO: rangeData,
			RangeVO:     rangeVO,
		}

		balanceNodeList = append(balanceNodeList, balanceNode)
	}

	balanceManageVO.Type2BalanceNode[equipmentType] = balanceNodeList
}

// commonGetRangeWithTopo 获取调节范围（带拓扑关系）
// 方法作用：根据开关拓扑关系获取调节范围，按照拓扑距离排序
// 必要性：考虑拓扑关系确定调节能力，优先选择距离近的台区
func (t *SensitivityLineBalanceTask) commonGetRangeWithTopo(ctx context.Context, lineId string, balanceManageVO *api.BalanceManageVO, switchMrid string, equipmentType enums.EquipmentTypeEnum, configEquipmentType enums.EquipmentTypeEnum, rangeFun func(*api.RangeDataVO) *api.RangeVO) {
	balanceDispatchType := balanceManageVO.BalanceDispatchType
	zoneIdToZone := balanceManageVO.MeetZoneIdToZone

	// 1. 先获取台区id
	radioAreaAndTransformerList := t.getRadioAreaAndTransformer(lineId, equipmentType)
	if len(radioAreaAndTransformerList) == 0 {
		zap.S().Infof("台区列表为空：%s，%v", lineId, equipmentType)
		return
	}

	// 构建变压器ID到台区ID的映射
	transformerId2RadioArea := make(map[string]string)
	for _, vo := range radioAreaAndTransformerList {
		// 排除不适合的台区
		if _, exists := zoneIdToZone[vo.RadioAreaMrid]; !exists {
			continue
		}
		// 每个台区只取第一个变压器ID
		if len(vo.TransformerIds) > 0 {
			transformerId2RadioArea[vo.TransformerIds[0]] = vo.RadioAreaMrid
		}
	}

	if len(transformerId2RadioArea) == 0 {
		zap.S().Infof("满足台区%v列表为空，馈线%s", equipmentType, lineId)
		return
	}

	// 2. 调用topo获取开关按距离排序的台区列表
	transformerIds := make([]string, 0, len(transformerId2RadioArea))
	for id := range transformerId2RadioArea {
		transformerIds = append(transformerIds, id)
	}

	balanceResps, err := t.topoService.OrderNearestTransformerList(ctx, switchMrid, transformerIds)
	if err != nil || len(balanceResps) == 0 {
		zap.S().Infof("从topo中获取的按距离排序的台区列表为空：%s，%v，进入随机选择前三个台区", lineId, equipmentType)
		// 降级到通用方法
		t.commonGetRange(ctx, lineId, balanceManageVO, equipmentType, rangeFun, true)
		return
	}

	// 3. 按拓扑距离顺序获取调节范围
	balanceNodeList := make([]api.BalanceNode, 0)

	for index, dto := range balanceResps {
		if index >= t.balanceNodeNum {
			break
		}

		transformerNodeDTO := dto.TransformerNodeDTO
		if transformerNodeDTO == nil {
			continue
		}

		transformerId := transformerNodeDTO.ID
		// 变电站反查台区
		courtsId, exists := transformerId2RadioArea[transformerId]
		if !exists {
			continue
		}

		// 获取调节范围数据
		rangeData, err := t.iYfkAdapterService.GetRangeData(ctx, t.tenantId, lineId, courtsId)
		if err != nil || rangeData == nil {
			zap.S().Warnf("获取台区[%s]调节范围数据失败: %v", courtsId, err)
			continue
		}

		rangeVO := rangeFun(rangeData)
		if rangeVO == nil {
			continue
		}

		// 根据调度类型检查调节能力
		if balanceDispatchType == enums.BalanceDispatchToUp {
			if rangeVO.UpValue == 0 {
				zap.S().Infof("该台区【%s】的【%v】上调能力为零", courtsId, equipmentType)
				continue
			}
		} else {
			if rangeVO.DownValue == 0 {
				zap.S().Infof("该台区【%s】的【%v】下调能力为零", courtsId, equipmentType)
				continue
			}
		}

		// 创建平衡节点
		balanceNode := api.BalanceNode{
			CourtsId:    courtsId,
			AllocatedP:  0,
			RangeDataVO: rangeData,
			RangeVO:     rangeVO,
		}

		balanceNodeList = append(balanceNodeList, balanceNode)
	}

	balanceManageVO.Type2BalanceNode[configEquipmentType] = balanceNodeList
}

// commonToBalance 通用平衡调度
// 方法作用：根据调节能力和待调节功率进行分配
// 必要性：实现功率的优化分配
func (t *SensitivityLineBalanceTask) commonToBalance(balanceNodeList []api.BalanceNode, balanceManageVO *api.BalanceManageVO, allotType enums.AllotTypeEnum) {
	if len(balanceNodeList) == 0 {
		return
	}

	willToP := balanceManageVO.WillToP
	if willToP == 0 {
		return
	}

	// 判断调度方向：TO_DOWN-电压过高储能充电，TO_UP-电压过低储能放电
	if balanceManageVO.BalanceDispatchType == enums.BalanceDispatchToDown {
		// 电压过高，储能充电（使用DownValue）
		t.commonToBalance0(math.Abs(willToP), balanceNodeList, balanceManageVO, allotType, func(rangeVO *api.RangeVO) float64 {
			return rangeVO.DownValue
		})
	} else {
		// 电压过低，储能放电（使用UpValue）
		t.commonToBalance0(math.Abs(willToP), balanceNodeList, balanceManageVO, allotType, func(rangeVO *api.RangeVO) float64 {
			return rangeVO.UpValue
		})
	}
}

// BalanceNodeValueFunc 节点值函数类型
type BalanceNodeValueFunc func(rangeVO *api.RangeVO) float64

// commonToBalance0 通用平衡调度核心逻辑
// 方法作用：根据分配策略（均分/轮控）进行功率分配
// 必要性：实现精细化的功率分配算法
func (t *SensitivityLineBalanceTask) commonToBalance0(
	p float64,
	balanceNodeList []api.BalanceNode,
	balanceManageVO *api.BalanceManageVO,
	allotType enums.AllotTypeEnum,
	valueFunc BalanceNodeValueFunc,
) {
	sourceP := p
	firstBalanceNode := &balanceNodeList[0]

	// 判断距离最短的储能ΔPc是否满足ΔP，直接调节
	var firstBalanceValue float64 = 0
	if firstBalanceNode.RangeVO != nil {
		firstBalanceValue = math.Abs(valueFunc(firstBalanceNode.RangeVO))
	}

	if firstBalanceValue >= p {
		// 距离最短的储能ΔPc满足ΔP，直接调节
		firstBalanceNode.AllocatedP = p
		firstBalanceNode.LackToBalanceP0 = firstBalanceValue - p
		balanceManageVO.WillToP = 0
		return
	}

	// 第一个不能满足，按配置选择均分或者轮控
	// 如果 allotType 为空值，默认使用轮控策略
	if allotType.Key == "" {
		allotType = enums.AllotAdjustMean
	}
	if allotType == enums.AllotAdjustAllot {
		// 均分策略
		t.handleAllotStrategy(p, sourceP, balanceNodeList, balanceManageVO, valueFunc)
	} else {
		// 默认轮控策略
		t.handleRoundRobinStrategy(p, balanceNodeList, balanceManageVO, valueFunc)
	}
}

// handleAllotStrategy 处理均分策略
func (t *SensitivityLineBalanceTask) handleAllotStrategy(
	p float64,
	sourceP float64,
	balanceNodeList []api.BalanceNode,
	balanceManageVO *api.BalanceManageVO,
	valueFunc BalanceNodeValueFunc,
) {
	nodeCount := float64(len(balanceNodeList))

	// 向上取整：远离0向上取整
	perP := math.Ceil(p/nodeCount*100) / 100 // 保留2位小数
	newP := perP * nodeCount
	balanceManageVO.SumNeedToBalanceP = newP

	// 剩下总的待分配的
	sumNeedToBalanceP := 0.0
	// 节点总的还可以分配的功率
	sumCanAllocateP0 := 0.0
	// 可以继续分配的节点
	canRemainNodes := make([]*api.BalanceNode, 0)

	for i := range balanceNodeList {
		node := &balanceNodeList[i]
		var balanceValue float64 = 0
		if node.RangeVO != nil {
			balanceValue = math.Abs(valueFunc(node.RangeVO))
		}

		// 剩余的待分配的功率
		remainP0 := perP - balanceValue

		if remainP0 > 0 {
			// 可调能力不足
			node.AllocatedP = balanceValue
			node.LackToBalanceP0 = math.Abs(remainP0)
			node.CanToAllocateP = 0
			sumNeedToBalanceP += node.LackToBalanceP0
		} else {
			// 可调能力充足
			node.AllocatedP = perP
			node.LackToBalanceP0 = 0
			node.CanToAllocateP = math.Abs(remainP0)
			sumCanAllocateP0 += node.CanToAllocateP
			canRemainNodes = append(canRemainNodes, node)
		}
	}

	// 以储能为优先第一原则，将剩下的按轮控进行分配
	if sumNeedToBalanceP > 0 && sumCanAllocateP0 > 0 {
		for _, node := range canRemainNodes {
			balanceValue := node.CanToAllocateP
			oldP := sumNeedToBalanceP
			sumNeedToBalanceP -= balanceValue

			if sumNeedToBalanceP > 0 {
				// 还需要继续分配
				node.AllocatedP += balanceValue
				node.CanToAllocateP = 0
			} else {
				// 分配完成
				node.AllocatedP += oldP
				node.CanToAllocateP = math.Abs(sumNeedToBalanceP)
				balanceManageVO.WillToP = 0
				sumNeedToBalanceP = 0
				break
			}
		}
	}

	balanceManageVO.WillToP = sumNeedToBalanceP

	// 计算总分配功率
	allocatedP := 0.0
	for i := range balanceNodeList {
		allocatedP += balanceNodeList[i].AllocatedP
	}

	if allocatedP > sourceP {
		balanceManageVO.SumNeedToBalanceP = allocatedP
		balanceManageVO.WillToP = 0
	} else {
		balanceManageVO.SumNeedToBalanceP = sourceP
		balanceManageVO.WillToP = sourceP - allocatedP
	}
}

// handleRoundRobinStrategy 处理轮控策略
func (t *SensitivityLineBalanceTask) handleRoundRobinStrategy(
	p float64,
	balanceNodeList []api.BalanceNode,
	balanceManageVO *api.BalanceManageVO,
	valueFunc BalanceNodeValueFunc,
) {
	for i := range balanceNodeList {
		node := &balanceNodeList[i]
		var balanceValue float64 = 0
		if node.RangeVO != nil {
			balanceValue = math.Abs(valueFunc(node.RangeVO))
		}

		oldP := p
		p -= balanceValue

		if p > 0 {
			// 还需要继续分配
			node.AllocatedP = balanceValue
		} else {
			// 分配完成
			node.AllocatedP = oldP
			balanceManageVO.WillToP = 0
			return
		}
	}

	balanceManageVO.WillToP = math.Abs(p)
}

// toBalanceUsePhotovoltaic 使用光伏进行主动平衡
// 方法作用：调用光伏设备进行功率调节
// 必要性：实现光伏参与主动平衡
func (t *SensitivityLineBalanceTask) toBalanceUsePhotovoltaic(ctx context.Context, feederId string, balanceManageVO *api.BalanceManageVO, switchMrid string, balanceConfig *api.BalanceConfig) {
	p := balanceManageVO.WillToP

	// 1.获取光伏的调节能力
	if switchMrid == "" {
		t.commonGetRange(ctx, feederId, balanceManageVO, enums.PHOTOVOLTAIC, api.RangeVOFromPhotovoltaic, true)
	} else {
		t.commonGetRangeWithTopo(ctx, feederId, balanceManageVO, switchMrid, enums.PHOTOVOLTAIC, enums.PHOTOVOLTAIC, api.RangeVOFromPhotovoltaic)
	}

	// 获取光伏平衡节点列表
	balanceNodeList, exists := balanceManageVO.Type2BalanceNode[enums.PHOTOVOLTAIC]
	if !exists || len(balanceNodeList) == 0 {
		zap.S().Infof("暂无可调能力的光伏台区，%s，待调节:%.2f", feederId, p)
		reason := balanceManageVO.Reason
		if reason != "" {
			reason = reason + "暂无可调能力的光伏台区"
		} else {
			reason = "暂无可调能力的光伏台区"
		}
		balanceManageVO.Reason = reason
		return
	}

	// 2.根据p的状态进行调度
	t.commonToBalance(balanceNodeList, balanceManageVO, balanceConfig.Allot)
}

// genOrSetOutput 生成或设置输出
// 方法作用：生成或更新平衡输出记录
// 必要性：记录各台区的调节输出
func (t *SensitivityLineBalanceTask) genOrSetOutput(output *api.BalanceOutput, outputMap map[string]api.BalanceOutput, balanceNode *api.BalanceNode, zoneIdToZone map[string]api.ZoneInfo, balanceManageVO *api.BalanceManageVO, feederId string, balanceDispatchType enums.BalanceDispatchType) {
	isNew := output == nil || output.ID == ""

	zoneInfo, exists := zoneIdToZone[balanceNode.CourtsId]

	if isNew {
		output = &api.BalanceOutput{}
		output.ID = utils.GenerateUUID()
		output.AreaID = feederId
		output.ControlAreaID = balanceNode.CourtsId
		if exists {
			output.ControlAreaName = zoneInfo.Name
		}
		if balanceNode.RangeVO != nil {
			output.UpValue = float32(balanceNode.RangeVO.UpValue)
			output.DownValue = float32(balanceNode.RangeVO.DownValue)
		}
		now := time.Now()
		output.ControlTime = &now

		allocatedP := balanceNode.AllocatedP
		if balanceDispatchType == enums.BalanceDispatchToUp {
			output.TargetValue = float32(math.Abs(allocatedP))
		} else {
			output.TargetValue = float32(-math.Abs(allocatedP))
		}

		output.ControlManageID = balanceManageVO.ControlManageId
		output.FeederID = feederId
		output.BalanceDispatchType = string(balanceDispatchType)
	} else {
		if balanceNode.RangeVO != nil {
			output.UpValue += float32(balanceNode.RangeVO.UpValue)
			output.DownValue += float32(balanceNode.RangeVO.DownValue)
		}

		allocatedP := balanceNode.AllocatedP
		var thisTargetValue float32
		if balanceDispatchType == enums.BalanceDispatchToUp {
			thisTargetValue = float32(math.Abs(allocatedP))
		} else {
			thisTargetValue = float32(-math.Abs(allocatedP))
		}
		output.TargetValue += thisTargetValue
	}

	outputMap[balanceNode.CourtsId] = *output
}

// genBalanceControlLog 生成平衡控制日志
// 方法作用：生成控制指令日志记录
// 必要性：记录控制指令用于追踪和审计
func (t *SensitivityLineBalanceTask) genBalanceControlLog(balanceNode *api.BalanceNode, zoneIdToZone map[string]api.ZoneInfo, balanceManageVO *api.BalanceManageVO, balanceDispatchType enums.BalanceDispatchType, equipmentType enums.EquipmentTypeEnum, feederId string) *api.BalanceControlLog {
	zoneInfo, exists := zoneIdToZone[balanceNode.CourtsId]
	if !exists {
		return nil
	}

	balanceControlLog := &api.BalanceControlLog{
		ID:              utils.GenerateUUID(),
		AreaID:          balanceNode.CourtsId,
		AreaName:        zoneInfo.Name,
		FeederID:        feederId,
		ControlManageID: balanceManageVO.ControlManageId,
		Type:            equipmentType,
		BalanceType:     "LINE",
		ControlStatus:   enums.ControlStatusRun,
		ControlType:     enums.AssessActive,
		HasSendYkCmd:    false,
	}

	// 获取台区配变有功功率的值
	powerInfo, err := t.iYfkAdapterService.GetStatisticData(context.Background(), "", "", balanceNode.CourtsId)
	if err != nil {
		log.Printf("获取台区功率信息失败: %v, courtsId=%s", err, balanceNode.CourtsId)
		// 如果获取失败，使用默认值
		balanceControlLog.RealValue = 0
		balanceControlLog.TransformerValueInSend = 0
	} else if powerInfo != nil {
		// 储能功率
		currentPOfZoneStorage := powerInfo.StoragePac
		balanceControlLog.RealValue = float32(currentPOfZoneStorage)

		// 配变功率
		balanceControlLog.TransformerValueInSend = float32(powerInfo.TransformerPac)

		// 根据调度类型设置自动下发值
		if balanceDispatchType == enums.BalanceDispatchToUp {
			// 上调：正值
			balanceControlLog.AutoSendValue = float32(math.Abs(balanceNode.AllocatedP))
		} else {
			// 下调：负值
			balanceControlLog.AutoSendValue = float32(-math.Abs(balanceNode.AllocatedP))
		}

		// 计划值 = 当前储能功率 + 自动下发值
		balanceControlLog.PlanValue = float32(currentPOfZoneStorage) + balanceControlLog.AutoSendValue
	}

	// 查询台区的SCU设备ID
	courtsScuId, err := t.iYfkAdapterService.QueryCourtsScuId(context.Background(), balanceNode.CourtsId)
	if err != nil {
		log.Printf("查询台区SCU ID失败: %v, courtsId=%s", err, balanceNode.CourtsId)
	} else {
		balanceControlLog.ControlID = courtsScuId
	}

	return balanceControlLog
}

// handleBalanceManageVO 处理平衡管理VO
// 方法作用：处理平衡管理VO，生成输出记录和控制日志
// 必要性：根据平衡节点生成输出和控制指令
func (t *SensitivityLineBalanceTask) handleBalanceManageVO(ctx context.Context, balanceManageVO *api.BalanceManageVO, needToSendControl bool) {
	if balanceManageVO == nil {
		return
	}

	zoneIdToZone := balanceManageVO.MeetZoneIdToZone
	balanceDispatchType := balanceManageVO.BalanceDispatchType
	balanceManager := balanceManageVO.BalanceManager

	if balanceManager == nil {
		log.Printf("平衡管理器为空")
		return
	}

	feederId := balanceManager.FeederID

	// 初始化输出映射和控制日志列表
	outputMap := make(map[string]api.BalanceOutput)
	balanceManageVO.OutputMap = outputMap
	balanceManageVO.ControlManageId = balanceManager.ID

	balanceControlLogs := make([]*api.BalanceControlLog, 0)
	balanceManageVO.BalanceControlLogs = balanceControlLogs

	// 遍历所有类型的平衡节点
	for equipmentType, balanceNodes := range balanceManageVO.Type2BalanceNode {
		for _, balanceNode := range balanceNodes {
			// 跳过分配功率为零的节点
			if balanceNode.AllocatedP == 0 {
				log.Printf("该台区【%s】分配【%v】功率为零，忽略", balanceNode.CourtsId, equipmentType)
				continue
			}

			// 生成或更新输出记录
			output := outputMap[balanceNode.CourtsId]
			t.genOrSetOutput(&output, outputMap, &balanceNode, zoneIdToZone, balanceManageVO, feederId, balanceDispatchType)

			// 生成下发指令日志
			if needToSendControl {
				balanceControlLog := t.genBalanceControlLog(&balanceNode, zoneIdToZone, balanceManageVO, balanceDispatchType, equipmentType, feederId)
				if balanceControlLog != nil {
					balanceControlLogs = append(balanceControlLogs, balanceControlLog)
				}
			}
		}
	}

	// 更新控制日志列表
	balanceManageVO.BalanceControlLogs = balanceControlLogs
}

// saveThisManage 保存这次管理
func (t *SensitivityLineBalanceTask) saveThisManage(ctx context.Context, balanceManageVO *api.BalanceManageVO, response *api.CalculateResponse) error {
	if balanceManageVO == nil {
		return nil
	}

	// 返回给前端展示的模块
	input := balanceManageVO.BalanceInput
	if input != nil {
		input.ControlValue = float32(math.Abs(balanceManageVO.SumNeedToBalanceP))
		err := t.balanceInputRepo.SaveOrUpdateBatch(ctx, []*api.BalanceInput{input})
		if err != nil {
			return fmt.Errorf("保存输入记录失败: %w", err)
		}
	}

	outputMap := balanceManageVO.OutputMap
	balanceManager := balanceManageVO.BalanceManager

	if balanceManager != nil {
		balanceManager.SumCalculateBalanceValue = balanceManageVO.SumNeedToBalanceP
		balanceManager.BalanceDispatchType = &balanceManageVO.BalanceDispatchType

		err := t.balanceManagerRepo.UpdateBalanceManager(ctx, balanceManager)
		if err != nil {
			return fmt.Errorf("更新管理记录失败: %w", err)
		}
	}

	// 保存输出记录
	if len(outputMap) > 0 && balanceManager != nil {
		outputs := make([]*api.BalanceOutput, 0, len(outputMap))
		for _, value := range outputMap {
			v := value
			v.ControlManageID = balanceManager.ID
			v.ControlTime = &balanceManager.UpdateTime
			outputs = append(outputs, &v)
		}
		err := t.balanceOutputRepo.SaveOrUpdateBatch(ctx, outputs)
		if err != nil {
			return fmt.Errorf("保存输出记录失败: %w", err)
		}
	}

	// 保存开关设备状态
	if response != nil && len(response.SwitchEquipmentStatuses) > 0 {
		err := t.switchEquipmentStatusService.SaveOrUpdateBatch(ctx, response.SwitchEquipmentStatuses)
		if err != nil {
			return fmt.Errorf("保存开关设备状态失败: %w", err)
		}
	}

	return nil
}

// saveControlAndSendCmd 保存控制并发送命令
// 方法作用：保存控制日志并下发控制指令到设备
// 必要性：执行实际的控制操作，将计算出的调节值下发到储能/光伏设备
func (t *SensitivityLineBalanceTask) saveControlAndSendCmd(ctx context.Context, balanceManageVO *api.BalanceManageVO) {
	if balanceManageVO == nil || len(balanceManageVO.BalanceControlLogs) == 0 {
		return
	}

	for _, balanceControlLog := range balanceManageVO.BalanceControlLogs {
		if balanceControlLog.SendTime == nil {
			now := time.Now()
			balanceControlLog.SendTime = &now
		}
	}

	// 保存控制日志
	err := t.balanceControlLogRepo.SaveOrUpdateBatch(ctx, balanceManageVO.BalanceControlLogs)
	if err != nil {
		log.Printf("保存控制日志失败: %v", err)
		return
	}

	// 判断是否需要发送指令：自动下发且非模拟模式
	toSendCmd := t.autoSendYkFlag && !t.isMockMode()

	// 未下发（开关关闭或模拟模式）：标记 NOT_SENT，不进入等待回执流程
	if !toSendCmd {
		for _, balanceControlLog := range balanceManageVO.BalanceControlLogs {
			if balanceControlLog == nil {
				continue
			}
			balanceControlLog.ControlStatus = enums.ControlStatusNotSent
			balanceControlLog.HasSendYkCmd = false
		}
		if err := t.balanceControlLogRepo.SaveOrUpdateBatch(ctx, balanceManageVO.BalanceControlLogs); err != nil {
			log.Printf("保存未下发控制日志失败: %v", err)
		}
		return
	}

	for _, balanceControlLog := range balanceManageVO.BalanceControlLogs {
		if balanceControlLog == nil {
			continue
		}

		// 记录日志
		log.Printf("生产balanceControlLog，对台区的scu：【%s】发送指令，类型：%v,下发平衡值：%f,调节指令：%s",
			balanceControlLog.ControlID, balanceControlLog.Type, balanceControlLog.PlanValue, balanceControlLog.ID)

		// 发送控制指令
		if toSendCmd {
			id := balanceControlLog.ID
			log.Printf("对该调节值进行自动下发，logId:%s", id)

			// 发送设置参数命令
			err := t.iYfkAdapterService.SendSetParamCmd(ctx, balanceControlLog.ControlID, "@@DISPATCH@@", "", "TotW_Set_StorageD",
				fmt.Sprintf("%.2f", balanceControlLog.PlanValue), 1, id)
			if err != nil {
				log.Printf("发送控制指令失败: %v", err)
				// 下发失败不会再有回执：直接置失败，避免后续被误判为超时
				balanceControlLog.HasSendYkCmd = false
				balanceControlLog.ControlStatus = enums.ControlStatusFail
				balanceControlLog.Reason = fmt.Sprintf("下发控制指令失败: %v", err)
				continue
			}

			// 更新发送状态
			now := time.Now()
			balanceControlLog.HasSendYkCmd = true
			balanceControlLog.SendTime = &now

			// 三分钟后超时检测，并按该管理器下全部日志聚合回管理器
			managerId := balanceControlLog.ControlManageID
			scheduler := utils.GetScheduler()
			scheduler.Schedule(id, 3*time.Minute, func() {
				log.Printf("三分钟之后对下发的平衡控制指令balanceControlLog进行超时检测：%s", id)
				timeoutCtx := context.Background()
				if err := t.balanceControlLogRepo.UpdateControlStatus(timeoutCtx, id); err != nil {
					log.Printf("更新控制状态失败: %v", err)
					return
				}
				t.aggregateLineManagerStatus(timeoutCtx, managerId)
			})
		}
	}

	// 更新管理器状态：全部下发失败则直接置失败，避免无回执可等导致流程悬挂
	manager := balanceManageVO.BalanceManager
	if manager != nil {
		sentCount := 0
		for _, balanceControlLog := range balanceManageVO.BalanceControlLogs {
			if balanceControlLog != nil && balanceControlLog.HasSendYkCmd {
				sentCount++
			}
		}
		if sentCount == 0 {
			manager.ManagerProcessStatus = enums.ManagerStatusFailed
		} else {
			manager.ManagerProcessStatus = enums.ManagerStatusInProgress
		}
		if err := t.balanceManagerRepo.UpdateBalanceManager(ctx, manager); err != nil {
			log.Printf("更新管理器状态失败: %v", err)
		}

		// 记录日志数量
		log.Printf("记录控制日志数量，managerId: %s, count: %d, 下发成功: %d", manager.ID, len(balanceManageVO.BalanceControlLogs), sentCount)
	}

	// 再次保存更新后的控制日志
	if err := t.balanceControlLogRepo.SaveOrUpdateBatch(ctx, balanceManageVO.BalanceControlLogs); err != nil {
		log.Printf("保存更新后的控制日志失败: %v", err)
	}
}

// aggregateLineManagerStatus 将某管理器下所有控制日志的终态聚合回管理器
// 聚合规则：全部终态且无失败 -> COMPLETED；任一 FAIL/TIME_OUT -> FAILED；仍有 RUN -> 保持进行中
// 必要性：线路一次调节会下发多条指令（多台区），需以全部指令终态为粒度闭环管理器
func (t *SensitivityLineBalanceTask) aggregateLineManagerStatus(ctx context.Context, managerId string) {
	if managerId == "" {
		return
	}

	manager, err := t.balanceManagerRepo.GetByID(ctx, managerId)
	if err != nil || manager == nil {
		log.Printf("线路回执聚合：管理器不存在: %s, err=%v", managerId, err)
		return
	}

	// 已终态的管理器不再回写
	if manager.ManagerProcessStatus == enums.ManagerStatusCompleted ||
		manager.ManagerProcessStatus == enums.ManagerStatusFailed {
		return
	}

	logs, err := t.balanceControlLogRepo.ListByManagerIds(ctx, []string{managerId})
	if err != nil {
		log.Printf("线路回执聚合：查询控制日志失败: %v, managerId=%s", err, managerId)
		return
	}

	pending := 0
	hasFail := false
	sentCount := 0
	for _, item := range logs {
		if item == nil {
			continue
		}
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

	// 未下发任何指令（开关关闭、模拟模式、下发失败）：不进入等待回执状态
	if sentCount == 0 {
		return
	}

	manager.UpdateTime = time.Now()
	if pending > 0 {
		// 仍有设备未回执，保持进行中
		return
	}

	if hasFail {
		manager.ManagerProcessStatus = enums.ManagerStatusFailed
	} else {
		manager.ManagerProcessStatus = enums.ManagerStatusCompleted
	}

	if err := t.balanceManagerRepo.UpdateBalanceManager(ctx, manager); err != nil {
		log.Printf("线路回执聚合：更新管理器失败: %v, managerId=%s", err, managerId)
		return
	}

	// 流程闭环，清理本地回执计数
	if t.lineBalanceHelper != nil {
		t.lineBalanceHelper.ClearLogCount(managerId)
	}

	log.Printf("线路回执聚合完成: managerId=%s, status=%s, sentCount=%d, hasFail=%v",
		managerId, manager.ManagerProcessStatus, sentCount, hasFail)
}

// clearMock 清除模拟状态
// 方法作用：清除本地缓存和线程本地变量中的模拟数据
// 必要性：确保每次模拟测试前状态干净，避免数据污染
func (t *SensitivityLineBalanceTask) ClearMock() {
	// 清除本地缓存中记录的key
	keys, ok := threadLocalMockKeys.Load("keys")
	if !ok {
		return
	}

	keyList, ok := keys.([]string)
	if !ok {
		return
	}

	// 从localCache中删除所有记录的key
	for _, key := range keyList {
		t.localCache.Delete(key)
	}

	// 清除线程本地变量
	threadLocalMockTag.Store("mock", false)
	threadLocalMockKeys.Delete("keys")
	t.currentLine.Store("current", "")
}

// isMockMode 是否为模拟模式
func (t *SensitivityLineBalanceTask) isMockMode() bool {
	if isMock, ok := threadLocalMockTag.Load("mock"); ok && isMock.(bool) {
		return true
	}
	return false
}

// pushControl 推送控制信息
// 方法作用：通过MQTT推送控制指令到前端
// 必要性：将平衡控制结果通知给前端系统
func (t *SensitivityLineBalanceTask) pushControl(ctx context.Context, balanceManageVO *api.BalanceManageVO, lineId string) {
	if balanceManageVO == nil {
		log.Println("pushControl: balanceManageVO为空，跳过MQTT发送")
		return
	}

	// 构建HasControlVO
	hasControlVO := api.HasControlVO{
		AreaTypeEnum:    enums.AreaTypeLine,
		FeederId:        lineId,
		BreakUp:         balanceManageVO.BreakUp,
		ControlManageId: balanceManageVO.ControlManageId,
	}

	if balanceManageVO.BreakUp {
		// 全部平衡状态
		hasControlVO.ControlValue = 0.0
		hasControlVO.BalanceControlLogs = make([]*api.BalanceControlLog, 0)
		hasControlVO.Reason = balanceManageVO.Reason
	} else {
		// 需要调节
		if balanceManageVO.BalanceInput != nil {
			hasControlVO.ControlValue = balanceManageVO.BalanceInput.ControlValue
			hasControlVO.SendControlTime = balanceManageVO.BalanceInput.ControlTime
		}
		hasControlVO.BalanceControlLogs = balanceManageVO.BalanceControlLogs
	}

	// MQTT推送
	topic := "/UIOT/dispatch/lb/ins-send"
	data, err := json.Marshal(hasControlVO)
	if err != nil {
		log.Printf("pushControl: JSON序列化失败: %v", err)
		return
	}

	// 检查MQTT客户端连接状态
	if mqttclient.Cli == nil || mqttclient.Cli.Client == nil || !mqttclient.Cli.IsConnected() {
		log.Printf("pushControl: MQTT客户端未连接，跳过发送: topic=%s, data=%s", topic, string(data))
		return
	}

	// 发送MQTT消息
	token := mqttclient.Cli.Publish(topic, 1, false, data)
	log.Printf("pushControl: mqttGateWay.sendToMqtt：mqtt.topic=%s, mqtt.data=%s", topic, string(data))
	if token.Wait() && token.Error() != nil {
		log.Printf("pushControl: MQTT推送失败: %v", token.Error())
	}
}

// testU 调试电压合格率
// 方法作用：测试指定线路的电压合格率计算
// 必要性：用于调试和验证电压合格率计算逻辑
func (t *SensitivityLineBalanceTask) testU(lineId string) {
	ctx := context.Background()
	t.ClearMock()
	t.SetCurrentLine(lineId)

	balanceConfigs, err := t.balanceConfigService.SpecialHandleConfig(ctx, lineId)
	if err != nil || len(balanceConfigs) == 0 {
		zap.S().Warnf("testU: 线路 %s 没有平衡配置", lineId)
		return
	}

	// 使用今天0点作为开始时间计算
	startTime := time.Date(time.Now().Year(), time.Now().Month(), time.Now().Day(), 0, 0, 0, 0, time.Now().Location())
	lbFirstCalculateResponse := t.calculateRealValueAndP(ctx, balanceConfigs, startTime, lineId)

	if lbFirstCalculateResponse != nil {
		zap.S().Infof("testU: 线路 %s 电压合格率计算完成", lineId)
	}
}

// SetCurrentLine 设置当前线路
func (t *SensitivityLineBalanceTask) SetCurrentLine(lineId string) {
	t.currentLine.Store("current", lineId)
}

// GetCurrentLine 获取当前线路
func (t *SensitivityLineBalanceTask) GetCurrentLine() string {
	value, ok := t.currentLine.Load("current")
	if !ok {
		return ""
	}
	return value.(string)
}

// Ensure SensitivityLineBalanceTask implements LineBalanceTask srv_interface
var _ LineBalanceTask = (*SensitivityLineBalanceTask)(nil)

// LineBalanceTask 线路平衡任务接口（在service/line_balance.go中定义）
type LineBalanceTask interface {
	TaskCalcLine(ctx context.Context, lineId string, needCalc bool) (*api.LineBalanceParamVo, error)
	LineBalance() error
	MockBalance(ctx context.Context, mockLineBalanceVO *api.MockLineBalanceVO, balanceDto *api.BalanceDto, dataType enums.DataType, calcLinePFunc CalcLinePFunc) *api.BalanceManageVO
	ClearMock()
}

// fromSwitchEquipmentVO 从SwitchEquipmentVO创建SwitchEquipmentStatusVO
// 方法作用：转换开关设备VO为状态VO
// 必要性：统一数据结构，便于状态记录
func (t *SensitivityLineBalanceTask) fromSwitchEquipmentVO(vo *api.SwitchEquipmentVO) api.SwitchEquipmentStatusVO {
	return api.SwitchEquipmentStatusVO{
		FirstMrid:    vo.FirstMrid,
		RatedVoltage: float64(vo.RatedVoltage),
		RatedI:       float64(vo.RatedCurrent),
	}
}

// getIntervalDataTime 获取规整后的时间点（按5分钟间隔）
// 方法作用：将时间规整到指定的分钟间隔
// 必要性：历史数据查询需要按固定间隔对齐
func (t *SensitivityLineBalanceTask) getIntervalDataTime(t1 time.Time, interval int) time.Time {
	minute := t1.Minute()
	intervalMinute := (minute / interval) * interval
	return time.Date(t1.Year(), t1.Month(), t1.Day(), t1.Hour(), intervalMinute, 0, 0, t1.Location())
}

// toTimeTable 将历史数据转换为时间表
// 方法作用：将历史数据数组转换为以mrid为键的数据表
// 必要性：便于按开关ID查找历史数据
func (t *SensitivityLineBalanceTask) toTimeTable(historyYcList []*api.HistoryYcVo, interval int) map[string][]api.HistoryRecordData {
	result := make(map[string][]api.HistoryRecordData)
	for _, historyYc := range historyYcList {
		if historyYc != nil {
			result[historyYc.Mrid] = historyYc.Data
		}
	}
	return result
}

// queryFeeder 查询馈线名称
// 方法作用：从Redis缓存中查询馈线名称
// 必要性：用于获取馈线的显示名称
const queryFeederKey = "t_base_feeder:"

func (t *SensitivityLineBalanceTask) queryFeeder(feederId string) string {
	key := queryFeederKey + feederId
	if t.redisClient == nil || t.redisClient.Client == nil {
		return ""
	}
	name, err := t.redisClient.Client.HGet(context.Background(), key, "name").Result()
	if err != nil || name == "" {
		// TODO: RPC调用获取馈线名称
		zap.S().Warnf("queryFeeder: 馈线 %s 名称未找到", feederId)
		return ""
	}
	return name
}

// setCurrentI 设置电流到Redis
// 方法作用：模拟设置设备的电流值到Redis
// 必要性：用于模拟调试场景
func (t *SensitivityLineBalanceTask) setCurrentI(mrid string, currentI float64) {
	if t.redisClient == nil || t.redisClient.Client == nil {
		return
	}
	ctx := context.Background()
	prop := "Ia1"
	key := fmt.Sprintf("t_dt_yc:%s:%s", mrid, prop)

	t.redisClient.Client.HSet(ctx, key, "value", currentI)
	t.redisClient.Client.HSet(ctx, key, "quality", 1)
}

// setCurrentI2Local 设置电流到本地缓存
// 方法作用：模拟设置设备的电流值到本地缓存
// 必要性：用于模拟调试场景，避免频繁操作Redis
func (t *SensitivityLineBalanceTask) setCurrentI2Local(mrid string, currentI float64) {
	prop := "Ia1"
	key := fmt.Sprintf("t_dt_yc:%s:%s", mrid, prop)
	t.localCache.Store(key, currentI)

	// 记录到threadLocal用于清理
	keys, _ := threadLocalMockKeys.Load("keys")
	if keys == nil {
		keys = make([]string, 0)
	}
	keyList := keys.([]string)
	keyList = append(keyList, key)
	threadLocalMockKeys.Store("keys", keyList)
}

// setCurrentU2Local 设置电压到本地缓存
// 方法作用：模拟设置设备的电压值到本地缓存
// 必要性：用于模拟调试场景
func (t *SensitivityLineBalanceTask) setCurrentU2Local(mrid string, currentU float64) {
	prop := "Ua/Uab1"
	key := fmt.Sprintf("t_dt_yc:%s:%s", mrid, prop)
	t.localCache.Store(key, currentU)

	// 记录到threadLocal用于清理
	keys, _ := threadLocalMockKeys.Load("keys")
	if keys == nil {
		keys = make([]string, 0)
	}
	keyList := keys.([]string)
	keyList = append(keyList, key)
	threadLocalMockKeys.Store("keys", keyList)
}

// setCurrentP1ToLocal 设置功率到本地缓存
// 方法作用：模拟设置设备的功率值到本地缓存
// 必要性：用于模拟调试场景
func (t *SensitivityLineBalanceTask) setCurrentP1ToLocal(mrid string, currentP float64) {
	prop := "P1"
	key := fmt.Sprintf("t_dt_yc:%s:%s", mrid, prop)
	t.localCache.Store(key, currentP)

	// 记录到threadLocal用于清理
	keys, _ := threadLocalMockKeys.Load("keys")
	if keys == nil {
		keys = make([]string, 0)
	}
	keyList := keys.([]string)
	keyList = append(keyList, key)
	threadLocalMockKeys.Store("keys", keyList)
}

// setCurrentU 设置电压到Redis
// 方法作用：模拟设置设备的电压值到Redis
// 必要性：用于模拟调试场景
func (t *SensitivityLineBalanceTask) setCurrentU(mrid string, currentU float64) {
	if t.redisClient == nil || t.redisClient.Client == nil {
		return
	}
	ctx := context.Background()
	prop := "Ua/Uab1"
	key := fmt.Sprintf("t_dt_yc:%s:%s", mrid, prop)

	t.redisClient.Client.HSet(ctx, key, "value", currentU)
	t.redisClient.Client.HSet(ctx, key, "quality", 1)
}

// queryRatedStorageCapacity 查询储能的额定容量
// 方法作用：从Redis中查询储能设备的额定容量
// 必要性：用于计算储能设备的调节能力
const ratedStorageCapacityKeyTemplate = "t_dt_yc:%s:TotLoad_StorageD"

func (t *SensitivityLineBalanceTask) queryRatedStorageCapacity(mrid string) float64 {
	if t.redisClient == nil || t.redisClient.Client == nil {
		return 0
	}
	ctx := context.Background()
	key := fmt.Sprintf(ratedStorageCapacityKeyTemplate, mrid)

	quality, err := t.redisClient.Client.HGet(ctx, key, "quality").Result()
	if err != nil || quality != "1" {
		return 0
	}

	value, err := t.redisClient.Client.HGet(ctx, key, "value").Result()
	if err != nil || value == "" {
		zap.S().Warnf("queryRatedStorageCapacity: 储能容量 %s 为空", key)
		return 0
	}

	// 解析float64
	var capacity float64
	_, scanErr := fmt.Sscanf(value, "%f", &capacity)
	if scanErr != nil {
		zap.S().Warnf("queryRatedStorageCapacity: 转换后的容量 %s:%s 为空", key, value)
		return 0
	}

	return capacity
}

// pCalculateWithU 根据电压计算功率
// 方法作用：P = I * U，计算有功功率
// 必要性：用于功率计算和分配
func (t *SensitivityLineBalanceTask) pCalculateWithU(voltage float64, mrid string) float64 {
	currentI := t.queryCurrentI(mrid)
	return float64(currentI) * voltage
}

// calculateDiffBySensitivity 根据灵敏度计算差值
// 方法作用：计算灵敏度相关的差值（预留方法）
// 必要性：Java版本中为空实现，保留用于后续扩展
func (t *SensitivityLineBalanceTask) calculateDiffBySensitivity(value float64) float64 {
	// Java版本也是空实现，返回0
	return 0
}
