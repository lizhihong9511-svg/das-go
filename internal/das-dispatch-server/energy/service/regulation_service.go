package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sort"
	"strconv"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/api/power_area"
	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	energyApi "git.utapp.cn/das-go/internal/das-dispatch-server/energy/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/energy/enums"
	"git.utapp.cn/das-go/internal/das-dispatch-server/energy/model"
	"git.utapp.cn/das-go/internal/das-dispatch-server/energy/optimizer"
	dispatchEnums "git.utapp.cn/das-go/internal/das-dispatch-server/enums"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store/mqttclient"
	"git.utapp.cn/das-go/internal/das-dispatch-server/utils"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
)

// RegulationService 能源调控服务接口
type RegulationService interface {
	RegulateEnergy(ctx context.Context) error
}

// YfkAdapter 云辅控适配器接口（精简版，避免循环依赖）
type YfkAdapter interface {
	GetRadioAreaByType(ctx context.Context, dto *api.RadioAreaDTO) ([]*api.RadioAreaAndTransformerVO, error)
	GetEconomicStrategies(ctx context.Context, areaId string) ([]*api.EconomicStrategyVo, error)
	GetNetworkDataVo(ctx context.Context, areaId string) (*api.NetworkDataVO, error)
	GetTransformerByNetId(ctx context.Context, tokenId, netId string) (*api.DeviceInfo, error)
	GetVoltageOverTime(ctx context.Context, tokenId, deviceId string) (*float32, error)
	GetOverLoadValue(ctx context.Context, tokenId, deviceId string) (*float32, error)
	GetRangeData(ctx context.Context, tenantId, lineId, courtsId string) (*api.RangeDataVO, error)
	GetListByTypes(ctx context.Context, tokenId, lineId string, areaId string, types []string) ([]*api.Equipment, error)
	SendSetParamCmd(ctx context.Context, controlId, operator, tokenId, propertyName, value string, execType int, execId string) error
}

// regulationService 能源调控服务实现
type regulationService struct {
	balanceManagerRepo  store.BalanceManagerRepository
	balanceConfigRepo   store.BalanceConfigRepository
	balanceInputRepo    store.BalanceInputRepository
	balanceOutputRepo   store.BalanceOutputRepository
	balanceControlRepo  store.BalanceControlLogRepository
	yfkAdapter          YfkAdapter
	basePowerAreaClient httpclient.BasePowerAreaClient
	optimizer           *optimizer.UnifiedOptimizer
}

// NewRegulationService 创建能源调控服务
func NewRegulationService(
	balanceManagerRepo store.BalanceManagerRepository,
	balanceConfigRepo store.BalanceConfigRepository,
	balanceInputRepo store.BalanceInputRepository,
	balanceOutputRepo store.BalanceOutputRepository,
	balanceControlRepo store.BalanceControlLogRepository,
	yfkAdapter YfkAdapter,
	basePowerAreaClient httpclient.BasePowerAreaClient,
) RegulationService {
	return &regulationService{
		balanceManagerRepo:  balanceManagerRepo,
		balanceConfigRepo:   balanceConfigRepo,
		balanceInputRepo:    balanceInputRepo,
		balanceOutputRepo:   balanceOutputRepo,
		balanceControlRepo:  balanceControlRepo,
		yfkAdapter:          yfkAdapter,
		basePowerAreaClient: basePowerAreaClient,
		optimizer:           optimizer.NewUnifiedOptimizer(),
	}
}

// RegulateEnergy 执行能源调控
func (s *regulationService) RegulateEnergy(ctx context.Context) error {
	// 查询全部微电网供区
	areas, err := s.basePowerAreaClient.List(ctx, &power_area.PowerAreaQueryDTO{})
	if err != nil {
		return fmt.Errorf("查询微电网供区失败: %w", err)
	}

	now := time.Now()

	for _, area := range areas {
		areaId := area.Mrid
		areaName := area.Name

		// 查询策略配置
		strategies, err := s.yfkAdapter.GetEconomicStrategies(ctx, areaId)
		if err != nil || len(strategies) == 0 {
			continue
		}

		// 查找当前时间匹配的策略
		currentStrategy := s.findMatchedStrategy(now, strategies)
		if currentStrategy == nil {
			continue
		}

		// 采集系统状态
		status := s.collectSystemStatus(ctx, areaId, currentStrategy)
		if !status.NeedCtl {
			// 平衡状态，更新 BalanceManager
			s.handleBalanceManagerWhenInBalance(ctx, areaId, now)
			continue
		}

		// 需要调控
		manager := s.genBalanceManager(ctx, areaId, areaName, now, dispatchEnums.BalanceStatusNoBalance, dispatchEnums.DataTypeHistoryPointCount)

		// 按优先级排序资源策略
		sortedStrategies := s.sortStrategiesByPriority(currentStrategy)

		// 执行各资源调控
		s.executeResourceStrategies(sortedStrategies, status)

		if status.CtlPower == 0 {
			continue
		}

		// 查询配置
		configs, err := s.balanceConfigRepo.ListByAreaIdAndType(ctx, areaId, dispatchEnums.AreaTypeMiniNetwork, dispatchEnums.StatusRun)
		if err != nil || len(configs) == 0 {
			continue
		}

		// 查询配变
		deviceInfo, err := s.yfkAdapter.GetTransformerByNetId(ctx, "", areaId)
		if err != nil || deviceInfo == nil {
			continue
		}

		// 构建输入参数
		inputList := s.buildBalanceInputs(ctx, areaId, currentStrategy, status, manager, configs, deviceInfo, now)
		if len(inputList) > 0 {
			s.balanceInputRepo.BatchSave(ctx, inputList)
		}

		// 构建输出参数
		outputList := s.buildBalanceOutputs(ctx, areaId, status, manager.ID)
		if len(outputList) > 0 {
			s.balanceOutputRepo.SaveOrUpdateBatch(ctx, outputList)
		}

		// 下发控制指令
		s.sendControlCommands(ctx, areaId, areaName, status, manager, outputList, deviceInfo)
	}

	return nil
}

// findMatchedStrategy 查找当前时间匹配的策略
func (s *regulationService) findMatchedStrategy(now time.Time, strategies []*api.EconomicStrategyVo) *api.EconomicStrategyVo {
	currentTime := now.Format("15:04")
	for _, strategy := range strategies {
		if s.isTimeInPeriod(currentTime, strategy.StartTime, strategy.EndTime) {
			return strategy
		}
	}
	return nil
}

// isTimeInPeriod 判断当前时间是否在策略时段内（支持跨天）
func (s *regulationService) isTimeInPeriod(currentTime, startTime, endTime string) bool {
	current, _ := time.Parse("15:04", currentTime)
	start, _ := time.Parse("15:04", startTime)
	end, _ := time.Parse("15:04", endTime)

	currentMin := current.Hour()*60 + current.Minute()
	startMin := start.Hour()*60 + start.Minute()
	endMin := end.Hour()*60 + end.Minute()

	if startMin > endMin {
		// 跨天
		return currentMin >= startMin || currentMin <= endMin
	}
	return currentMin >= startMin && currentMin <= endMin
}

// collectSystemStatus 采集系统当前状态
func (s *regulationService) collectSystemStatus(ctx context.Context, areaId string, strategy *api.EconomicStrategyVo) *model.SystemStatus {
	status := &model.SystemStatus{}

	vo, err := s.yfkAdapter.GetNetworkDataVo(ctx, areaId)
	if err != nil || vo == nil {
		return status
	}

	if vo.StoragePac != nil {
		status.EnergyCurrentPower = *vo.StoragePac
	}
	if vo.StorageRatePac != nil {
		status.EnergyStorageRatedPower = *vo.StorageRatePac
	}
	if vo.StorageSoc != nil {
		status.EnergyStorageSOC = *vo.StorageSoc
	}
	if vo.PhotovoltaicPac != nil {
		status.PVCurrentPower = *vo.PhotovoltaicPac
	}
	if vo.PhotovoltaicRatePac != nil {
		status.PVMaxPower = *vo.PhotovoltaicRatePac
	}
	if vo.BiogasPac != nil {
		status.BiogasCurrentPower = *vo.BiogasPac
	}
	if vo.BiogasRatePac != nil {
		status.BiogasMaxPossiblePower = *vo.BiogasRatePac
	}
	if vo.LoadPac != nil {
		status.LoadPower = *vo.LoadPac
	}
	if vo.LoadMinPac != nil {
		status.LoadMinPower = *vo.LoadMinPac
	}
	if vo.LoadMaxPac != nil {
		status.LoadMaxPower = *vo.LoadMaxPac
	}
	if vo.TransformerPac != nil {
		status.TransformerCurrentPower = *vo.TransformerPac
	}

	// 判断是否需要调控
	if strategy.RegulationTarget == enums.StorageTarget.Description {
		if status.EnergyCurrentPower >= 0 && status.EnergyStorageSOC < 95 {
			status.NeedCtl = true
			status.TotalLoad = 0
		}
	} else if strategy.RegulationTarget == enums.SwitchTarget.Description {
		if status.TransformerCurrentPower > 0 {
			status.NeedCtl = true
			status.TotalLoad = status.TransformerCurrentPower
		}
	}

	return status
}

// sortStrategiesByPriority 按优先级排序资源策略
func (s *regulationService) sortStrategiesByPriority(strategy *api.EconomicStrategyVo) []*energyApi.EconomicStrategyInfoDTO {
	if strategy == nil || len(strategy.EconomicStrategyInfos) == 0 {
		return []*energyApi.EconomicStrategyInfoDTO{}
	}

	// 按优先级升序排序（priority值越小优先级越高）
	sorted := make([]*api.EconomicStrategyInfoDTO, len(strategy.EconomicStrategyInfos))
	copy(sorted, strategy.EconomicStrategyInfos)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].Priority < sorted[j].Priority
	})

	// 转换为 energyApi 类型
	result := make([]*energyApi.EconomicStrategyInfoDTO, len(sorted))
	for i, info := range sorted {
		result[i] = &energyApi.EconomicStrategyInfoDTO{
			RegulationResource: info.RegulationResource,
			TargetStatus:       info.TargetStatus,
			Priority:           info.Priority,
		}
	}
	return result
}

// executeResourceStrategies 执行资源调控策略
func (s *regulationService) executeResourceStrategies(strategies []*energyApi.EconomicStrategyInfoDTO, status *model.SystemStatus) {
	totalDemand := status.TotalLoad
	totalSupply := 0.0

	for _, strategy := range strategies {
		switch strategy.RegulationResource {
		case "BIOMASS":
			status.BiogasCtlPower = s.executeBiogasStrategy(strategy, status, totalDemand-totalSupply)
			totalSupply += status.BiogasCtlPower
		case "STORAGE":
			status.EnergyCtlPower = s.executeStorageStrategy(strategy, status, totalDemand-totalSupply)
			totalSupply += status.EnergyCtlPower
		case "SWITCH":
			status.LoadCtlPower = s.executeLoadStrategy(strategy, status, totalDemand-totalSupply)
			totalSupply += status.LoadCtlPower
		}
	}

	status.CtlPower = totalSupply
}

// executeBiogasStrategy 执行沼气调控策略
func (s *regulationService) executeBiogasStrategy(strategy *energyApi.EconomicStrategyInfoDTO, status *model.SystemStatus, remainingDemand float64) float64 {
	maxPower := status.BiogasMaxPossiblePower
	minPower := 0.3 * maxPower
	targetPower := remainingDemand

	if strategy.TargetStatus == "UP" {
		needPower := remainingDemand + status.BiogasCurrentPower
		if needPower > maxPower {
			targetPower = needPower - maxPower
			status.BiogasCtlPower = maxPower
		} else {
			status.BiogasCtlPower = needPower
		}
		return targetPower
	} else if strategy.TargetStatus == "DOWN" {
		needPower := status.BiogasCurrentPower - remainingDemand
		if needPower > minPower {
			status.BiogasCtlPower = needPower
		} else {
			targetPower = minPower - needPower
			status.BiogasCtlPower = minPower
		}
		return targetPower
	}

	return 0
}

// executeStorageStrategy 执行储能调控策略
func (s *regulationService) executeStorageStrategy(strategy *energyApi.EconomicStrategyInfoDTO, status *model.SystemStatus, remainingDemand float64) float64 {
	if strategy.TargetStatus == "CHARGE" {
		chargePower := status.EnergyStorageRatedPower * 0.8
		if status.EnergyStorageSOC >= 95 {
			return remainingDemand
		}
		status.EnergyCtlPower = chargePower
		return chargePower
	} else if strategy.TargetStatus == "DISCHARGE" {
		if status.EnergyStorageSOC <= 5 {
			return remainingDemand
		}
		needPower := status.EnergyCurrentPower + remainingDemand
		if needPower > status.EnergyStorageRatedPower {
			status.EnergyCtlPower = status.EnergyStorageRatedPower
			return status.EnergyStorageRatedPower - status.EnergyCurrentPower
		} else {
			status.EnergyCtlPower = needPower
			return remainingDemand
		}
	}
	return remainingDemand
}

// executeLoadStrategy 执行可控负荷调控策略
func (s *regulationService) executeLoadStrategy(strategy *energyApi.EconomicStrategyInfoDTO, status *model.SystemStatus, remainingDemand float64) float64 {
	if strategy.TargetStatus == "DOWN" {
		if remainingDemand <= 0 {
			return 0
		}
		needPower := status.LoadPower - remainingDemand
		if status.LoadMinPower <= needPower {
			status.LoadCtlPower = needPower
			return remainingDemand
		} else {
			status.LoadCtlPower = status.LoadMinPower
			return status.LoadMinPower - needPower
		}
	} else if strategy.TargetStatus == "UP" {
		needPower := status.LoadPower + remainingDemand
		if needPower > status.LoadMaxPower {
			status.LoadCtlPower = status.LoadMaxPower
			return needPower - status.LoadMaxPower
		} else {
			status.LoadCtlPower = needPower
			return remainingDemand
		}
	}
	return status.TotalLoad
}

// handleBalanceManagerWhenInBalance 平衡时处理 BalanceManager
func (s *regulationService) handleBalanceManagerWhenInBalance(ctx context.Context, areaId string, now time.Time) {
	lastManager, _ := s.balanceManagerRepo.QueryLastManager(ctx, areaId)
	if lastManager != nil &&
		lastManager.BalanceStatus == dispatchEnums.BalanceStatusHasBalance &&
		lastManager.DataType == dispatchEnums.DataTypeHistoryPointCount &&
		(lastManager.BalanceDispatchType == nil || lastManager.SumCalculateBalanceValue == 0) {
		lastManager.UpdateTime = now
		s.balanceManagerRepo.UpdateBalanceManager(ctx, lastManager)
		return
	}

	manager := s.genBalanceManager(ctx, areaId, "", now, dispatchEnums.BalanceStatusHasBalance, dispatchEnums.DataTypeHistoryPointCount)
	s.balanceManagerRepo.SaveBalanceManager(ctx, manager)
}

// genBalanceManager 生成 BalanceManager
func (s *regulationService) genBalanceManager(ctx context.Context, areaId, areaName string, now time.Time,
	balanceStatus dispatchEnums.BalanceStatus, dataType dispatchEnums.DataType) *api.BalanceManager {
	managerId := utils.GenerateUUID()
	return &api.BalanceManager{
		ID:                   managerId,
		ManagerProcessStatus: dispatchEnums.ManagerStatusDataInit,
		BalanceStatus:        balanceStatus,
		FeederID:             areaId,
		CreateTime:           now,
		UpdateTime:           now,
		DataType:             dataType,
	}
}

// buildBalanceInputs 构建平衡输入参数
func (s *regulationService) buildBalanceInputs(ctx context.Context, areaId string, strategy *api.EconomicStrategyVo,
	status *model.SystemStatus, manager *api.BalanceManager, configs []*api.BalanceConfig,
	deviceInfo *api.DeviceInfo, now time.Time) []*api.BalanceInput {
	inputList := make([]*api.BalanceInput, 0)

	for _, config := range configs {
		if config.Identifier.Key == dispatchEnums.IdentifyEconomicObjectives.Key {
			input := &api.BalanceInput{
				ID:              utils.GenerateUUID(),
				Identifier:      config.Identifier,
				AreaID:          areaId,
				LimitUnit:       strategy.StartTime + "-" + strategy.EndTime + "," + strategy.RegulationTarget,
				LimitValue:      0,
				ControlTime:     &now,
				PriorityLevel:   config.PriorityLevel,
				ControlManageID: manager.ID,
				ControlValue:    float32(status.CtlPower),
			}

			if strategy.RegulationTarget == enums.SwitchTarget.Description {
				input.RealValue = float32(status.TransformerCurrentPower)
				input.LimitCondition = dispatchEnums.ConditionLEEQ
			} else if strategy.RegulationTarget == enums.StorageTarget.Description {
				input.RealValue = float32(status.EnergyStorageSOC)
				input.LimitCondition = dispatchEnums.ConditionLE
			}

			inputList = append(inputList, input)
			continue
		}

		input := &api.BalanceInput{
			ID:              utils.GenerateUUID(),
			AreaID:          areaId,
			Identifier:      config.Identifier,
			PriorityLevel:   config.PriorityLevel,
			LimitCondition:  config.LimitCondition,
			LimitValue:      config.LimitValue,
			LimitUnit:       config.LimitUnit,
			ControlManageID: manager.ID,
		}

		// 查询当前控制目标的最新值
		realValue, err := s.calcCourtRealValue(ctx, deviceInfo.Id, config.Identifier)
		if err == nil && realValue != nil {
			input.RealValue = *realValue
		}

		inputList = append(inputList, input)
	}

	return inputList
}

// buildBalanceOutputs 构建平衡输出参数
func (s *regulationService) buildBalanceOutputs(ctx context.Context, areaId string, status *model.SystemStatus, manageId string) []*api.BalanceOutput {
	balanceOutputs := make([]*api.BalanceOutput, 0)
	now := time.Now()

	// 创建储能、光伏、沼气、负荷输出
	storage := s.genBalanceOutput("StorageDevice", areaId)
	photoVoltaic := s.genBalanceOutput("PhotoVoltaicDevice", areaId)
	biogas := s.genBalanceOutput("BiogasDevice", areaId)
	load := s.genBalanceOutput("LoadDevice", areaId)

	balanceOutputs = append(balanceOutputs, storage, photoVoltaic, biogas, load)

	// 获取调节范围信息
	rangeData, err := s.yfkAdapter.GetRangeData(ctx, "", "", areaId)
	if err != nil || rangeData == nil {
		return balanceOutputs
	}

	// 储能
	storage.UpValue = float32(rangeData.StorageUp)
	storage.DownValue = float32(rangeData.StorageDown)
	storage.ControlAreaType = "StorageDevice"
	storage.ControlManageID = manageId
	storage.ControlTime = &now

	// 光伏
	photoVoltaic.UpValue = float32(rangeData.PhotovoltaicUp)
	photoVoltaic.DownValue = float32(rangeData.PhotovoltaicDown)
	photoVoltaic.ControlAreaType = "PhotoVoltaicDevice"
	photoVoltaic.ControlManageID = manageId
	photoVoltaic.ControlTime = &now

	// 沼气
	biogas.UpValue = float32(rangeData.BiogasUp)
	biogas.DownValue = float32(rangeData.BiogasDown)
	biogas.ControlAreaType = "BiogasDevice"
	biogas.ControlManageID = manageId
	biogas.ControlTime = &now

	// 负荷
	load.UpValue = float32(rangeData.LoadUp)
	load.DownValue = float32(rangeData.LoadDown)
	load.ControlAreaType = "LoadDevice"
	load.ControlManageID = manageId
	load.ControlTime = &now

	return balanceOutputs
}

// sendControlCommands 发送控制指令
func (s *regulationService) sendControlCommands(ctx context.Context, areaId, areaName string,
	status *model.SystemStatus, manager *api.BalanceManager, outputs []*api.BalanceOutput, deviceInfo *api.DeviceInfo) {
	if !status.NeedCtl {
		return
	}

	controlLogs := make([]*api.BalanceControlLog, 0)
	var sumCtlValue float32 = 0

	for _, output := range outputs {
		if output.TargetValue != 0 {
			controlLog := &api.BalanceControlLog{
				ID:              utils.GenerateUUID(),
				AreaID:          areaId,
				AreaName:        areaName,
				ControlID:       output.ControlAreaID,
				ControlName:     output.ControlAreaName,
				ControlType:     dispatchEnums.AssessActive,
				ControlStatus:   dispatchEnums.ControlStatusRun,
				PlanValue:       output.TargetValue,
				RealValue:       output.RealValue,
				SendTime:        output.ControlTime,
				ControlManageID: manager.ID,
			}
			sumCtlValue += output.TargetValue
			controlLogs = append(controlLogs, controlLog)
		}
	}

	if sumCtlValue == 0 {
		log.Println("调控功率为0，无需调控设备")
		return
	}

	// 保存控制日志
	if len(controlLogs) > 0 {
		err := s.balanceControlRepo.SaveOrUpdateBatch(ctx, controlLogs)
		if err != nil {
			log.Printf("保存控制日志失败: %v", err)
			return
		}
	}

	// 查询可视化APP
	equipmentList, err := s.yfkAdapter.GetListByTypes(ctx, "", "", areaId, []string{strconv.Itoa(dispatchEnums.SCU_APP.Label)})
	if err != nil || len(equipmentList) == 0 {
		log.Printf("微电网 %s 无可视化APP", areaId)
		return
	}

	scuApp := equipmentList[0]

	// 下发控制命令
	for _, controlLog := range controlLogs {
		propertyName := s.getControlPropertyName(controlLog.ControlID)
		planValueStr := fmt.Sprintf("%.2f", controlLog.PlanValue)
		err := s.yfkAdapter.SendSetParamCmd(ctx, controlLog.ControlID, "@@", "", propertyName, planValueStr, 1, scuApp.Mrid)
		if err != nil {
			log.Printf("下发控制命令失败: %v", err)
		} else {
			// 设置已发送标志和发送时间
			now := time.Now()
			controlLog.HasSendYkCmd = true
			controlLog.SendTime = &now
			// 3分钟后超时检测
			go func(logId string) {
				time.AfterFunc(3*time.Minute, func() {
					timeoutCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
					defer cancel()
					log.Printf("3分钟后对下发的平衡控制指令进行超时检测: %s", logId)
					s.balanceControlRepo.UpdateControlStatus(timeoutCtx, logId)
				})
			}(controlLog.ID)
		}
	}

	// 更新manager状态
	manager.SumCalculateBalanceValue = float64(sumCtlValue)
	manager.ManagerProcessStatus = dispatchEnums.ManagerStatusInProgress
	s.balanceManagerRepo.UpdateBalanceManager(ctx, manager)

	// 更新控制日志（发送状态和发送时间）
	if len(controlLogs) > 0 {
		s.balanceControlRepo.SaveOrUpdateBatch(ctx, controlLogs)
	}

	// MQTT推送
	hasControlVO := api.HasControlVO{
		AreaTypeEnum:       dispatchEnums.AreaTypeMiniNetwork,
		FeederId:           areaId,
		ControlValue:       sumCtlValue,
		SendControlTime:    controlLogs[0].SendTime,
		BalanceControlLogs: controlLogs,
	}

	topic := "/UIOT/dispatch/lb/ins-send"
	data, _ := json.Marshal(hasControlVO)
	token := mqttclient.Cli.Publish(topic, 1, false, data)
	log.Printf("sendMsg: mqttGateWay.sendToMqtt：mqtt.topic=%s, mqtt.data=%s", topic, string(data))
	if token.Wait() && token.Error() != nil {
		log.Printf("MQTT推送失败: %v", token.Error())
	}
}

// getControlPropertyName 根据控制区域ID获取控制属性名
func (s *regulationService) getControlPropertyName(controlAreaId string) string {
	switch controlAreaId {
	case "BiogasDevice":
		return "TotW_Set_BiogasD"
	case "LoadDevice":
		return "TotW_Set_LoadD"
	case "StorageDevice":
		return "TotW_Set_StorageD"
	default:
		return "targetPower"
	}
}

// calcCourtRealValue 计算控制目标的真实数值
func (s *regulationService) calcCourtRealValue(ctx context.Context, deviceId string, identifier dispatchEnums.IdentifyTypeEnum) (*float32, error) {
	var realValue *float32

	if s.yfkAdapter == nil {
		value := api.CTL_VALUE
		return &value, nil
	}

	switch identifier.Key {
	case dispatchEnums.IdentifyVoltageQualified.Key:
		value, err := s.yfkAdapter.GetVoltageOverTime(ctx, "", deviceId)
		if err != nil {
			return nil, err
		}
		realValue = value

	case dispatchEnums.IdentifyTransformerNotOver.Key:
		value, err := s.yfkAdapter.GetOverLoadValue(ctx, "", deviceId)
		if err != nil {
			return nil, err
		}
		realValue = value

	case dispatchEnums.IdentifyGreenPowerSupply.Key:
		value := api.CTL_VALUE
		realValue = &value

	case dispatchEnums.IdentifyEnergyConsumption.Key:
		value := api.CTL_VALUE
		realValue = &value

	default:
		return nil, fmt.Errorf("不支持的标识类型: %s", identifier.Key)
	}

	return realValue, nil
}

// genBalanceOutput 生成平衡输出
func (s *regulationService) genBalanceOutput(xnyType string, areaId string) *api.BalanceOutput {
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
	case "StorageDevice":
		return "储能"
	case "PhotoVoltaicDevice":
		return "光伏"
	case "BiogasDevice":
		return "沼气"
	case "LoadDevice":
		return "负荷"
	default:
		return ""
	}
}
