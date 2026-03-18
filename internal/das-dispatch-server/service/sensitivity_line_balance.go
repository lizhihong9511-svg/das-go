package service

import (
	"context"
	"fmt"
	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/enums"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store"
	"git.utapp.cn/das-go/internal/das-dispatch-server/utils"
	"log"
	"math"
	"sort"
	"strings"
	"sync"
	"time"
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
	// 配置参数
	tenantId                          string
	tokenId                           string
	voltageProp                       string // 从配置文件读取，默认"Ua/Uab1"
	toCloseStorageTag                 bool   // 是否关闭储能标志
	queryToCloseStorageManagerMinutes int    // 查询关闭储能管理器的时间范围（分钟）
	toCloseStorageAfterMinutes        int64  // 关闭储能的延迟时间（分钟）

	// 线程本地变量
	currentLine           sync.Map
	hasClosedStorageMgrId sync.Map // 缓存已关闭储能的管理器ID，key: lineId, value: managerId
}

// LineBalanceHelper 线路平衡辅助接口
type LineBalanceHelper interface {
	StorageCharge()
	StorageDischarge()
	Clear()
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
		tenantId:                          "yfk",
		tokenId:                           "",
		voltageProp:                       "Ua/Uab1", // 默认值，可从配置文件读取
		toCloseStorageTag:                 true,      // 默认开启储能关闭功能
		queryToCloseStorageManagerMinutes: 30,        // 默认查询30分钟内的管理器
		toCloseStorageAfterMinutes:        10,        // 默认10分钟后关闭储能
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
	t.clearMock()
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
		// TODO: 先删除原来的开关状态
		err := t.switchEquipmentStatusService.RemoveByManageId(ctx, balanceManager.ID)
		if err != nil {
			return nil, err
		}
	} else {
		// TODO: 清除init状态数据
		t.clearInitManager(ctx, lineId)
		balanceManager = t.genBalanceManager(lineId, now, enums.BalanceStatusNoBalance, dataType)
	}

	// TODO: 处理开关设备状态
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
		// TODO: 关闭储能
		t.closeStorageWhenInBalance(ctx, lineId, now)
		return res, nil
	}

	// TODO: 保存输入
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
			// TODO: 处理output，并且更新下发的功率,并且发指令
			// t.saveControlAndSendCmd(ctx, balanceManageVO)

			// TODO: 推送处理
			// t.pushControl(ctx, balanceManageVO, lineId)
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

// clearMock 清除模拟状态
func (t *SensitivityLineBalanceTask) clearMock() {
	t.currentLine.Delete("current")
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
	for _, log := range balanceControlLogs {
		if _, exists := controlIdToLogMap[log.ControlID]; !exists {
			controlIdToLogMap[log.ControlID] = log
		}
	}

	// 遍历处理每个控制记录
	for _, controlLog := range controlIdToLogMap {
		// 查看是否已经是关闭状态
		powerInfo, err := t.iYfkAdapterService.GetPowerById(ctx, t.tenantId, t.tokenId, controlLog.AreaID)
		if err != nil {
			log.Printf("获取功率信息失败: %v", err)
			continue
		}
		if powerInfo == nil || powerInfo.StoragePac == nil {
			continue
		}

		// 判断储能功率是否为零
		if !utils.IsZeroFloat64(*powerInfo.StoragePac, 2) {
			log.Printf("关闭储能充电: areaId=%s, areaName=%s", controlLog.AreaID, controlLog.AreaName)
			t.setHasClosedStorageManagerIdToCache(lineId, lastNotBalanceManager.ID)

			// 关闭储能 - 设置功率为0
			err := t.iYfkAdapterService.SendSetParamCmd(ctx, controlLog.ControlID,
				t.tokenId, "TotW_Set_StorageD",
				"0",
				1, utils.GenerateUUID(), "@@DISPATCH@@")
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
		(balanceManagerLast.BalanceDispatchType == "" ||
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
			// TODO: 需要按照实际进行编写
			calculateResponse := &api.CalculateResponse{
				BalanceConfig: balanceConfig,
				Value:         100,
				P:             0,
				PassFlag:      true,
				ToNext:        true,
			}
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

	response := &api.CalculateResponse{
		BalanceConfig: balanceConfig,
		Type:          enums.IdentifyVoltageQualified,
	}

	lineInfo, err := t.iYfkAdapterService.GetLineById(ctx, t.tokenId, lineId)
	if err != nil || lineInfo == nil {
		response.ToNext = true
		response.Value = 0
		response.Reason = "馈线信息为空"
		return response
	}

	req.LineInfo = lineInfo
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

	// 此处有问题，todo，是否按五分钟采上来，未知
	for key, historyYcVo := range mrid2VoltageHistoryYc {
		firstMrid := t.getSwitchFromPointKey(key)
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
			log.Printf("开关：【%s】未获取到额定电压，忽略。\n", key)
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
			} else {
				log.Printf("有个不合格的电压点：%v\n", record)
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
			return &api.CalculateResponse{}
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
func (t *SensitivityLineBalanceTask) calcLineNotOverLoaded(ctx context.Context, balanceConfig *api.BalanceConfig, req api.LineBalanceManageReq) *api.CalculateResponse {
	// TODO: 实现线路不重过载计算
	return &api.CalculateResponse{
		BalanceConfig: balanceConfig,
		Value:         50,
		P:             0,
		PassFlag:      true,
		ToNext:        true,
		Now:           req.Now,
	}
}

// calcLineOverLoadedP 计算重过载调节功率
func (t *SensitivityLineBalanceTask) calcLineOverLoadedP(ctx context.Context, req api.LineBalanceManageReq, response *api.CalculateResponse) {
	// TODO: 实现重过载调节功率计算
}

// calcLineExchangePower 计算线路交换功率
func (t *SensitivityLineBalanceTask) calcLineExchangePower(ctx context.Context, balanceConfig *api.BalanceConfig, req api.LineBalanceManageReq) *api.CalculateResponse {
	// TODO: 实现交换功率计算
	return &api.CalculateResponse{
		BalanceConfig: balanceConfig,
		Value:         0,
		P:             0,
		PassFlag:      true,
		ToNext:        true,
		Now:           req.Now,
	}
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
		prop = "Ua/Uab1" // 默认电压属性
	}
	key := "t_dt_yc:" + mrid + ":" + prop

	// TODO: 实现Redis查询逻辑
	// 1. 检查模拟缓存
	// 2. 从Redis获取电压值
	// 3. 解析并返回

	// 临时返回0，需要接入Redis
	log.Printf("查询当前电压: key=%s\n", key)
	return 0.0
}

// queryCurrentI 获取当前的电流
func (t *SensitivityLineBalanceTask) queryCurrentI(mrid string) float32 {
	prop := "Ia" // 电流属性
	key := "t_dt_yc:" + mrid + ":" + prop

	// TODO: 实现Redis查询逻辑
	log.Printf("查询当前电流: key=%s\n", key)
	return 0.0
}

// queryCurrentP 获取当前的有功功率
func (t *SensitivityLineBalanceTask) queryCurrentP(mrid string) float32 {
	prop := "P" // 有功功率属性
	key := "t_dt_yc:" + mrid + ":" + prop

	// TODO: 实现Redis查询逻辑
	log.Printf("查询当前功率: key=%s\n", key)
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

	lineInfo, err := t.iYfkAdapterService.GetLineById(ctx, t.tokenId, lineId)
	if err != nil || lineInfo == nil {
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
	t.allocateP0WithSensitivityVoltage(ctx, lineInfo, balanceDispatchType, response, chosenSwitch, float64(v))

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
		deviation := math.Abs(sw.CurrentValue - sw.RatedVoltage)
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
func (t *SensitivityLineBalanceTask) allocateP0WithSensitivityVoltage(ctx context.Context, lineInfo interface{}, balanceDispatchType enums.BalanceDispatchType, response *api.CalculateResponse, chosenSwitch *api.SwitchEquipmentStatusVO, deltaV float64) {
	// 初始化分配为0
	if response.P == 0 {
		response.P = 0
	}

	// 从lineInfo中获取线路ID和图形ID
	lineInfoMap, ok := lineInfo.(map[string]interface{})
	if !ok {
		log.Printf("lineInfo类型错误\n")
		return
	}

	lineId, _ := lineInfoMap["mrid"].(string)
	monitorGraph, _ := lineInfoMap["monitorGraph"].(string)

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
	radioAreaAndTransformerList := t.getRadioAreaAndTransformer(lineId, enums.EquipmentEnergyStorage)
	if len(radioAreaAndTransformerList) == 0 {
		log.Printf("馈线的台区变电站列表为空：%s，%v\n", lineId, enums.EquipmentEnergyStorage)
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
		meetZoneIdToZone[zone.ZoneId] = zone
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
	balanceNodeList := make([]*api.SensitivityBalanceNode, 0)
	t.findBalanceNodes(balanceNodeList, lineId, courtsId2RadioAreaAndTransformerVO, balanceDispatchType, enums.EquipmentEnergyStorage)

	// 处理灵敏度系数
	sensitivityBalanceNodes := t.handleSensitivityFunOfDianya(balanceNodeList, generatrixId2No, noOfSwitch, balanceDispatchType, sensitivityArray, chosenSwitch.FirstMrid)

	if len(sensitivityBalanceNodes) == 0 {
		response.ToNext = true
		response.Reason = "没有平衡节点"
		return
	}

	// 创建平衡管理VO
	balanceManageVO := &api.BalanceManageVO{
		CurrentU:          chosenSwitch.CurrentU,
		CurrentI:          chosenSwitch.CurrentI,
		BalanceDispatchType: balanceDispatchType,
		MeetZoneIdToZone:  meetZoneIdToZone,
		Now:               response.Now.Format(time.RFC3339),
	}

	// 根据调节方向进行功率分配
	toEffect := math.Abs(deltaV)

	if balanceDispatchType == enums.BalanceDispatchToUp {
		t.commonToBalanceWithSensitivity(toEffect, sensitivityBalanceNodes, balanceManageVO, true)
	} else {
		t.commonToBalanceWithSensitivity(toEffect, sensitivityBalanceNodes, balanceManageVO, false)
	}

	// 计算总分配功率
	allocatedP := float64(0)
	for _, node := range sensitivityBalanceNodes {
		if node.AllocatedP != 0 {
			allocatedP += node.AllocatedP
		}
	}

	balanceManageVO.Type2BalanceNode = make(map[enums.EquipmentTypeEnum][]api.BalanceNode)
	balanceManageVO.SumNeedToBalanceP = allocatedP
	balanceManageVO.Type2BalanceNode[enums.EquipmentEnergyStorage] = t.convertToBalanceNodes(sensitivityBalanceNodes)

	response.P = allocatedP
	response.BalanceManageVO = balanceManageVO
	response.NeedToAllocateP = false
}

// getSensitivityByGraphId 根据图形ID获取灵敏度
// 方法作用：从灵敏度服务获取线路的灵敏度矩阵
// 必要性：灵敏度算法的基础数据
func (t *SensitivityLineBalanceTask) getSensitivityByGraphId(monitorGraph, lineId string) *api.SensitivityOut {
	// TODO: 实现从灵敏度服务获取数据
	// 简化实现：返回模拟数据
	return &api.SensitivityOut{
		IdToNumber: map[string]int{
			"switch_001": 1,
			"switch_002": 2,
		},
		SensitivityP: [][]float64{
			{0.1, 0.05},
			{0.05, 0.1},
		},
	}
}

// getRadioAreaAndTransformer 获取台区变电站列表
// 方法作用：获取线路下指定类型的台区变电站信息
// 必要性：确定可调节的设备范围
func (t *SensitivityLineBalanceTask) getRadioAreaAndTransformer(lineId string, equipmentType enums.EquipmentTypeEnum) []api.RadioAreaAndTransformerVO {
	// TODO: 实现从数据库或缓存获取
	// 简化实现：返回空列表
	return []api.RadioAreaAndTransformerVO{}
}

// findBalanceNodes 查找平衡节点
// 方法作用：根据台区信息查找可用于功率调节的节点
// 必要性：确定具体的调节设备
func (t *SensitivityLineBalanceTask) findBalanceNodes(balanceNodeList []*api.SensitivityBalanceNode, lineId string, courtsId2RadioArea map[string]api.RadioAreaAndTransformerVO, balanceDispatchType enums.BalanceDispatchType, equipmentType enums.EquipmentTypeEnum) {
	// TODO: 实现查找平衡节点逻辑
	// 简化实现：遍历台区创建节点
	for courtsId, radioArea := range courtsId2RadioArea {
		node := &api.SensitivityBalanceNode{
			CourtsId:      courtsId,
			CourtsName:    radioArea.RadioAreaName,
			EquipmentType: equipmentType,
		}
		balanceNodeList = append(balanceNodeList, node)
	}
}

// handleSensitivityFunOfDianya 处理电压灵敏度系数
// 方法作用：根据灵敏度矩阵计算各节点的灵敏度系数并排序
// 必要性：确定功率调节的优先级
func (t *SensitivityLineBalanceTask) handleSensitivityFunOfDianya(balanceNodeList []*api.SensitivityBalanceNode, generatrixId2No map[string]int, noOfSwitch int, balanceDispatchType enums.BalanceDispatchType, sensitivityArray [][]float64, switchMrid string) []*api.SensitivityBalanceNode {
	if len(balanceNodeList) == 0 || len(sensitivityArray) == 0 {
		return balanceNodeList
	}

	// 为每个节点计算灵敏度系数
	for _, node := range balanceNodeList {
		// 获取节点对应的编号
		nodeNo := generatrixId2No[node.CourtsId]
		if nodeNo == 0 || nodeNo > len(sensitivityArray) {
			continue
		}

		// 获取灵敏度系数
		if noOfSwitch > 0 && noOfSwitch <= len(sensitivityArray[nodeNo-1]) {
			sensitivity := sensitivityArray[nodeNo-1][noOfSwitch-1]
			node.Sensitivity = sensitivity
		}
	}

	// 根据灵敏度排序（灵敏度高的优先）
	sort.Slice(balanceNodeList, func(i, j int) bool {
		return math.Abs(balanceNodeList[i].Sensitivity) > math.Abs(balanceNodeList[j].Sensitivity)
	})

	return balanceNodeList
}

// commonToBalanceWithSensitivity 通用灵敏度功率分配
// 方法作用：根据灵敏度系数分配功率到各节点
// 必要性：实现功率的优化分配
func (t *SensitivityLineBalanceTask) commonToBalanceWithSensitivity(toEffect float64, sensitivityBalanceNodes []*api.SensitivityBalanceNode, balanceManageVO *api.BalanceManageVO, isUp bool) {
	if len(sensitivityBalanceNodes) == 0 || toEffect <= 0 {
		return
	}

	remainingEffect := toEffect
	nodeCount := len(sensitivityBalanceNodes)

	// 计算总灵敏度（用于按比例分配）
	totalSensitivity := float64(0)
	for _, node := range sensitivityBalanceNodes {
		totalSensitivity += math.Abs(node.Sensitivity)
	}

	if totalSensitivity == 0 {
		// 平均分配
		avgPower := toEffect / float64(nodeCount)
		for _, node := range sensitivityBalanceNodes {
			node.AllocatedP = avgPower
		}
		return
	}

	// 根据灵敏度比例分配
	for _, node := range sensitivityBalanceNodes {
		if remainingEffect <= 0 {
			break
		}

		// 根据灵敏度比例计算分配量
		proportion := math.Abs(node.Sensitivity) / totalSensitivity
		allocatedPower := toEffect * proportion

		// 应用分配比例限制（简化实现，不使用allot参数）

		// 根据方向设置正负
		if !isUp {
			allocatedPower = -allocatedPower
		}

		node.AllocatedP = allocatedPower
		remainingEffect -= math.Abs(allocatedPower)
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
				CourtsId:     node.CourtsId,
				AllocatedP:   node.AllocatedP,
				RangeDataVO:  nil,
				RangeVO:      node.RangeVO,
			}
			result = append(result, balanceNode)
		}
	}
	return result
}

// calcLineExchangePowerP 计算交换功率调节
func (t *SensitivityLineBalanceTask) calcLineExchangePowerP(ctx context.Context, req api.LineBalanceManageReq, response *api.CalculateResponse) {
	// TODO: 实现交换功率调节计算
}

// toBalance 执行平衡调度
func (t *SensitivityLineBalanceTask) toBalance(ctx context.Context, calculate *api.CalculateResponse, balanceManager *api.BalanceManager, needToSendControl bool) *api.BalanceManageVO {
	// TODO: 实现平衡调度逻辑
	return &api.BalanceManageVO{
		BalanceManager: balanceManager,
		OutputMap:      make(map[string]api.BalanceOutput),
	}
}

// handleBalanceManageVO 处理平衡管理VO
func (t *SensitivityLineBalanceTask) handleBalanceManageVO(ctx context.Context, balanceManageVO *api.BalanceManageVO, needToSendControl bool) {
	// TODO: 实现处理逻辑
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
		balanceManager.BalanceDispatchType = balanceManageVO.BalanceDispatchType

		err := t.balanceManagerRepo.UpdateBalanceManager(ctx, balanceManager)
		if err != nil {
			return fmt.Errorf("更新管理记录失败: %w", err)
		}
	}

	// 保存输出记录
	if len(outputMap) > 0 && balanceManager != nil {
		outputs := make([]*api.BalanceOutput, 0, len(outputMap))
		for _, value := range outputMap {
			value.ControlManageID = balanceManager.ID
			value.ControlTime = &balanceManager.UpdateTime
			outputs = append(outputs, &value)
		}
		err := t.balanceOutputRepo.BatchSave(ctx, outputs)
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
func (t *SensitivityLineBalanceTask) saveControlAndSendCmd(ctx context.Context, balanceManageVO *api.BalanceManageVO) {
	// TODO: 实现保存控制和发送命令逻辑
}

// pushControl 推送控制信息
func (t *SensitivityLineBalanceTask) pushControl(ctx context.Context, balanceManageVO *api.BalanceManageVO, lineId string) {
	// TODO: 实现推送逻辑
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

// Ensure SensitivityLineBalanceTask implements LineBalanceTask interface
var _ LineBalanceTask = (*SensitivityLineBalanceTask)(nil)

// LineBalanceTask 线路平衡任务接口（在service/line_balance.go中定义）
type LineBalanceTask interface {
	TaskCalcLine(ctx context.Context, lineId string, needCalc bool) (*api.LineBalanceParamVo, error)
	LineBalance() error
}
