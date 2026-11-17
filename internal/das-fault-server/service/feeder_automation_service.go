package service

/**
 * @author yangdingming
 * @version 1.0
 * Create by 2026/5/26
 * @description: 馈线自动化服务
 */

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"sort"
	"strconv"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/das-go/internal/das-fault-server/constant"
	"git.utapp.cn/das-go/internal/das-fault-server/enums"
	"git.utapp.cn/das-go/internal/das-fault-server/store"
	"git.utapp.cn/das-go/internal/das-fault-server/store/mqttclient"
	"git.utapp.cn/das-go/internal/das-fault-server/utils"
	graphapi "git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// FeederAutomationService 馈线自动化服务接口
type FeederAutomationService interface {
	FaultSimulation(ctx context.Context, graphId, deviceId string) (*api.SimulationRespDTO, error)
	Monitor(ctx context.Context, faultId string) (*api.FaultMonitorRespDTO, error)
	//Simulation(ctx context.Context, id string) (*api.SimulationRespDTO, error)
	FaultSimulationLogInfo(ctx context.Context, graphId, deviceId, faultId string) (*api.FaultLogInfoVO, error)
	FaultSimulationLogInfoByFaultId(ctx context.Context, faultId string) (*api.FaultLogInfoVO, error)
	FaultLogInfoByFaultId(ctx context.Context, faultId string) (*api.FaultLogInfoVO, error)
	GetFaultEventDetail(ctx context.Context, faultId string) ([]*api.AlarmEventDetail, error)
	MonitorDriveWithEquipment(ctx context.Context, faultDriveVO *api.FaultDriveVO) (bool, error)
}

type feederAutomationService struct {
	topoService               httpclient.TopoAnalysisService
	ykfHttpClient             httpclient.YfkHttpClient
	faultRecoveryRecordRepo   store.FaultRecoveryRecordRepository
	faultSimulationRecordRepo store.FaultSimulationRecordRepository
	operationRepo             store.OperationRepository
	redisClientDB1            *redis.Client
	faBasicFunction           *FaBasicFunction
}

func newFeederAutomationService(
	topoService httpclient.TopoAnalysisService,
	ykfHttpClient httpclient.YfkHttpClient,
	faultRecoveryRecordRepo store.FaultRecoveryRecordRepository,
	faultSimulationRecordRepo store.FaultSimulationRecordRepository,
	operationRepo store.OperationRepository,
	faBasicFunction *FaBasicFunction,
) (*feederAutomationService, error) {
	redisDB1, err := utils.RedisDB("DB1")
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "init redis db1 failed: %v", err)
	}
	return &feederAutomationService{
		topoService:               topoService,
		ykfHttpClient:             ykfHttpClient,
		faultRecoveryRecordRepo:   faultRecoveryRecordRepo,
		faultSimulationRecordRepo: faultSimulationRecordRepo,
		operationRepo:             operationRepo,
		redisClientDB1:            redisDB1,
		faBasicFunction:           faBasicFunction,
	}, nil
}

// Monitor 自愈记录监视
func (s *feederAutomationService) Monitor(ctx context.Context, faultId string) (*api.FaultMonitorRespDTO, error) {
	if strings.TrimSpace(faultId) == "" {
		return nil, errors.New("faultId为空")
	}
	faultRecoveryRecord, err := s.faultRecoveryRecordRepo.GetFaultRecoveryRecordByFaultId(ctx, faultId)
	if err != nil {
		log.Error("获取故障恢复记录失败", zap.Error(err), zap.String("faultId", faultId))
		return nil, errors.WithCode(code.ErrBusinessCode, "获取故障恢复记录失败: %v", err)
	}
	if faultRecoveryRecord == nil {
		log.Error("故障恢复记录不存在", zap.String("faultId", faultId))
		return nil, errors.WithCode(code.ErrBusinessCode, "故障恢复记录不存在")
	}

	redisClient := s.redisClientDB1

	// 判定依据：优先解析DB中的judgeBasisJson，失败时回退读取Redis
	judgeBasisItemDTOList, err := JsonToJudgeBasisList(faultRecoveryRecord.JudgeBasisJson)
	if err != nil {
		log.Warn("judgeBasisJson解析失败，回退读取Redis判定依据数据", zap.Error(err), zap.String("faultId", faultId))
		val, redisErr := redisClient.Get(ctx, constant.FA_JUDGE_SIGNAL+faultId).Result()
		if redisErr != nil {
			log.Warn("Redis中不存在判定依据数据(FA_JUDGE)", zap.String("faultId", faultId))
			judgeBasisItemDTOList = nil
		} else {
			judgeBasisItemDTOList, err = JsonToJudgeBasisList(val)
			if err != nil {
				log.Error("Redis判定依据数据解析失败", zap.Error(err), zap.String("faultId", faultId))
				judgeBasisItemDTOList = nil
			}
		}
	}

	operationsList, err := s.operationRepo.GetOperationListByFaultId(ctx, faultId)
	if err != nil {
		log.Error("获取操作列表失败", zap.Error(err), zap.String("faultId", faultId))
		return nil, errors.WithCode(code.ErrBusinessCode, "获取操作列表失败: %v", err)
	}
	if operationsList == nil || len(operationsList) == 0 {
		log.Error("操作票列表为空", zap.String("faultId", faultId))
		return nil, errors.WithCode(code.ErrBusinessCode, "操作列表为空")
	}

	// ================== 故障发生 ==================
	var faultOccurOperations []*api.Operation
	for _, o := range operationsList {
		if o.ProcessType == enums.ProcessTypeFaultOverview {
			faultOccurOperations = append(faultOccurOperations, o)
		}
	}

	var faultOccurChildren []*api.FaultMonitorItemDTO
	for _, i := range judgeBasisItemDTOList {
		itemTime := i.Time
		for _, operation := range faultOccurOperations {
			if i.DeviceId == operation.DeviceID && operation.ProcessType == enums.ProcessTypeFaultOverview {
				if i.SignalType == enums.SignalProtectAction && operation.OperateContent == enums.OperateContentFaultPro {
					itemTime = operation.CreateTime.Format("2006-01-02 15:04:05.000")
				} else if i.SignalType == enums.SignalBreakerOpen && operation.OperateContent == enums.OperateContentOpen {
					itemTime = operation.CreateTime.Format("2006-01-02 15:04:05.000")
				}
			}
		}

		child := &api.FaultMonitorItemDTO{
			ID:            i.DeviceId,
			Desc:          i.DeviceName + i.SignalType.Desc(),
			Time:          itemTime,
			OperateResult: enums.OperateResultExecuted,
		}
		if i.SignalType == enums.SignalBreakerOpen {
			child.Status = enums.OperateContentOpen.Value()
		}
		faultOccurChildren = append(faultOccurChildren, child)
	}

	faultOccur := &api.FaultMonitorItemDTO{
		Time:          faultRecoveryRecord.CreateTime.Format("2006-01-02 15:04:05.000"),
		ID:            faultRecoveryRecord.FeederId,
		Desc:          "故障区域判定为：" + faultRecoveryRecord.SnapName,
		OperateResult: enums.OperateResultExecuted,
		Children:      faultOccurChildren,
	}

	// ================== 故障隔离 ==================
	var faultIsolationOperations []*api.Operation
	for _, o := range operationsList {
		if o.ProcessType == enums.ProcessTypeFaultIsolation && o.BlockSchemeSelected == 1 {
			faultIsolationOperations = append(faultIsolationOperations, o)
		}
	}
	// 重试去重：同一设备+同一操作内容+操作阶段仅保留最新一条（重试成功后剔除之前失败的记录）
	faultIsolationOperations = dedupLatestOperations(faultIsolationOperations)
	shouldWriteIsolationDesc := len(faultIsolationOperations) > 0

	var isolationChildren []*api.FaultMonitorItemDTO
	for _, o := range faultIsolationOperations {
		isDownLink := o.OperateResult.Desc() == enums.OperateResultExecuteFail.Desc()

		child := &api.FaultMonitorItemDTO{
			ID:            o.DeviceID,
			Desc:          o.DeviceName + "闭锁",
			Time:          o.UpdateTime.Format("2006-01-02 15:04:05.000"),
			Status:        enums.OperateContentShut.Value(),
			OperateResult: o.OperateResult,
			Children: []*api.FaultMonitorItemDTO{
				{
					ID:            o.DeviceID,
					Status:        o.OperateContent.Value(),
					Time:          o.UpdateTime.Format("2006-01-02 15:04:05.000"),
					OperateResult: o.OperateResult,
					Desc: func() string {
						if isDownLink {
							return o.DeviceName + "分闸遥控失败"
						}
						return o.DeviceName + "分闸"
					}(),
				},
			},
		}
		isolationChildren = append(isolationChildren, child)
	}

	isolation := &api.FaultMonitorItemDTO{
		ID:            faultRecoveryRecord.FeederId,
		OperateResult: ProcessOperationResult(faultIsolationOperations),
		Time:          ProcessOperationTime(faultIsolationOperations),
		Children:      isolationChildren,
		Desc: func() string {
			if shouldWriteIsolationDesc {
				return "完成故障区间隔离"
			}
			return "无隔离开关条件"
		}(),
	}

	// ================== 负荷转供 ==================
	var loadShiftOperations []*api.Operation
	var faultUpstreamOperations []*api.Operation
	var faultDownstreamOperations []*api.Operation
	for _, o := range operationsList {
		if o.ProcessType != enums.ProcessTypeLoadShift {
			continue
		}
		// 仅取已选择(BlockSchemeSelected == 1)的操作票
		if o.BlockSchemeSelected != 1 {
			continue
		}
		loadShiftOperations = append(loadShiftOperations, o)
	}
	// 重试去重：同一设备+同一操作内容+操作阶段仅保留最新一条（重试成功后剔除之前失败的记录）
	loadShiftOperations = dedupLatestOperations(loadShiftOperations)
	// 去重后再按操作区域拆分上下游，保证子节点与整体状态判定口径一致
	for _, o := range loadShiftOperations {
		switch o.OperateArea {
		case enums.OperateAreaFaultUpstream:
			faultUpstreamOperations = append(faultUpstreamOperations, o)
		case enums.OperateAreaFaultDownstream:
			faultDownstreamOperations = append(faultDownstreamOperations, o)
		}
	}

	shouldWriteLoadShiftDesc := len(faultUpstreamOperations) > 0 || len(faultDownstreamOperations) > 0

	var loadShiftChildren []*api.FaultMonitorItemDTO

	if len(faultUpstreamOperations) > 0 {
		var upChildren []*api.FaultMonitorItemDTO
		for _, o := range faultUpstreamOperations {
			upChildren = append(upChildren, &api.FaultMonitorItemDTO{
				ID:            o.DeviceID,
				Desc:          o.DeviceName + "闭锁",
				OperateResult: o.OperateResult,
				Status:        enums.OperateContentShut.Value(),
				Time:          o.UpdateTime.Format("2006-01-02 15:04:05.000"),
				Children: []*api.FaultMonitorItemDTO{
					{
						ID:            o.DeviceID,
						Desc:          o.DeviceName + "合闸",
						Status:        o.OperateContent.Value(),
						Time:          o.UpdateTime.Format("2006-01-02 15:04:05.000"),
						OperateResult: o.OperateResult,
					},
				},
			})
		}
		loadShiftChildren = append(loadShiftChildren, &api.FaultMonitorItemDTO{
			Desc:          "完成故障上游复电",
			OperateResult: ProcessOperationResult(faultUpstreamOperations),
			Time:          ProcessOperationTime(faultUpstreamOperations),
			Children:      upChildren,
		})
	}

	if len(faultDownstreamOperations) > 0 {
		var downChildren []*api.FaultMonitorItemDTO
		for _, o := range faultDownstreamOperations {
			downChildren = append(downChildren, &api.FaultMonitorItemDTO{
				ID:            o.DeviceID,
				Desc:          o.DeviceName + "闭锁",
				Status:        enums.OperateContentShut.Value(),
				OperateResult: o.OperateResult,
				Time:          o.UpdateTime.Format("2006-01-02 15:04:05.000"),
				Children: []*api.FaultMonitorItemDTO{
					{
						ID:            o.DeviceID,
						Status:        o.OperateContent.Value(),
						Desc:          o.DeviceName + "合闸",
						Time:          o.UpdateTime.Format("2006-01-02 15:04:05.000"),
						OperateResult: o.OperateResult,
					},
				},
			})
		}
		loadShiftChildren = append(loadShiftChildren, &api.FaultMonitorItemDTO{
			Desc:          "完成故障下游复电",
			OperateResult: ProcessOperationResult(faultDownstreamOperations),
			Time:          ProcessOperationTime(faultDownstreamOperations),
			Children:      downChildren,
		})
	}

	loadShift := &api.FaultMonitorItemDTO{
		OperateResult: ProcessOperationResult(loadShiftOperations),
		Time:          ProcessOperationTime(loadShiftOperations),
		Children:      loadShiftChildren,
		Desc: func() string {
			if shouldWriteLoadShiftDesc {
				return "完成负荷转供"
			}
			return "无转供路径"
		}(),
	}

	// ================== 故障恢复 ==================
	var faultRecoveryOperations []*api.Operation
	for _, o := range operationsList {
		if o.ProcessType == enums.ProcessTypeFaultRecovery && o.BlockSchemeSelected == 1 {
			faultRecoveryOperations = append(faultRecoveryOperations, o)
		}
	}
	// 重试去重：同一设备+同一操作内容+操作阶段仅保留最新一条（重试成功后剔除之前失败的记录）
	faultRecoveryOperations = dedupLatestOperations(faultRecoveryOperations)
	var faultRecovery *api.FaultMonitorItemDTO
	if len(faultRecoveryOperations) > 0 {
		var recoveryChildren []*api.FaultMonitorItemDTO
		for _, o := range faultRecoveryOperations {
			recoveryChildren = append(recoveryChildren, &api.FaultMonitorItemDTO{
				ID:            o.DeviceID,
				Desc:          o.DeviceName + o.OperateContent.Desc(),
				OperateResult: o.OperateResult,
				Time:          o.UpdateTime.Format("2006-01-02 15:04:05.000"),
			})
		}
		faultRecovery = &api.FaultMonitorItemDTO{
			Desc:          "完成故障恢复",
			OperateResult: ProcessOperationResult(faultRecoveryOperations),
			Time:          ProcessOperationTime(faultRecoveryOperations),
			Children:      recoveryChildren,
		}
	}

	// 从Redis获取负荷转供信息
	redisKey := constant.FA_Isolation_LoadShiftINFO + faultId
	data, err := redisClient.HGet(ctx, redisKey, faultId).Bytes()
	if err != nil {
		log.Error("获取负荷转供信息失败,(t_fa_Isolation_LoadShiftInfo)", zap.String("faultId", faultId), zap.Error(err))
	}

	var isolationAndLoadShiftDTOS []*api.IsolationAndLoadShiftDTO
	if err := json.Unmarshal(data, &isolationAndLoadShiftDTOS); err != nil {
		log.Error("解析负荷转供信息失败", zap.String("faultId", faultId), zap.Error(err))
	}

	faultRecordTable, _ := s.faBasicFunction.GetSingleFaultRecordTable(faultId)
	var expandIsolation int
	if faultRecordTable != nil {
		expandIsolation = faultRecordTable.ExpandIsolation
	}

	// ================== 独立供电（低压侧独立供电台区） ==================
	// 参照 FaultSimulationLogInfoByFaultId：graphId 取自故障记录，deviceId 取判定依据首个设备（故障设备）
	var independentPowerSupplyList *api.FaultMonitorItemDTO
	if len(judgeBasisItemDTOList) > 0 {
		graphId := strconv.FormatUint(faultRecoveryRecord.GraphId, 10)
		deviceId := judgeBasisItemDTOList[0].DeviceId
		lowVoltageSwitches, lvErr := s.topoService.QueryLowVoltageSwitchByFaultAreaSwitchId(ctx, deviceId, graphId)
		if lvErr != nil {
			log.Warnf("查询低压开关失败: %v", lvErr)
		}
		if len(lowVoltageSwitches) > 0 {
			children := make([]*api.FaultMonitorItemDTO, 0, len(lowVoltageSwitches))
			for _, n := range lowVoltageSwitches {
				children = append(children, &api.FaultMonitorItemDTO{ID: n.ID, Desc: n.Name})
			}
			independentPowerSupplyList = &api.FaultMonitorItemDTO{Children: children}
		}
	}

	return &api.FaultMonitorRespDTO{
		FaultOccur:                 faultOccur,
		Isolation:                  isolation,
		LoadShift:                  loadShift,
		FaultRecovery:              faultRecovery,
		IndependentPowerSupplyList: independentPowerSupplyList,
		IsolationAndLoadShift:      isolationAndLoadShiftDTOS,
		ExpandIsolation:            expandIsolation,
	}, nil
}

// FaultSimulation 故障模拟
func (s *feederAutomationService) FaultSimulation(ctx context.Context, graphId, deviceId string) (*api.SimulationRespDTO, error) {
	// 获取故障开关信息
	faultAreaNodeDTO, err := s.topoService.QuerySingleNode(ctx, deviceId)
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "查询故障节点失败: %v", err)
	}
	if faultAreaNodeDTO == nil {
		return nil, errors.WithCode(code.ErrBusinessCode, fmt.Sprintf("未找到故障节点: %s", deviceId))
	}

	// 获取故障上游开关，只包含断路器
	faultUpstreamSwitchList, err := s.topoService.SearchFaultUpstreamBreakerById(ctx, graphId, deviceId)
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "查询故障上游断路器失败: %v", err)
	}
	log.Infof("faultSimulation faultUpstreamSwitchList: %+v", faultUpstreamSwitchList)

	// 查找跳闸开关
	tripSwitchDTO := &graphapi.SwitchDTO{}
	isBreak := false
	for i := 0; i < len(faultUpstreamSwitchList); i++ {
		if isBreak {
			break
		}
		switchDTO := faultUpstreamSwitchList[i]
		baseEquipmentSmalltypeDto, err := s.ykfHttpClient.EquipmentService().ListLedgerCaseByEquipmentMrid(ctx, switchDTO.ID, nil)
		if err != nil {
			log.Warnf("查询设备台账失败: %v", err)
			continue
		}
		objectModelLedger := baseEquipmentSmalltypeDto.ObjectModelLedger
		log.Infof("faultSimulation %s: %v", switchDTO.ID, objectModelLedger)
		for _, modelXML := range objectModelLedger {
			if modelXML.Name == "PTOC_Op_I_Putoperation" {
				if modelXML.Mrid == "1" {
					tripSwitchDTO = switchDTO
					isBreak = true
					break
				}
			}
		}
	}
	if !isBreak {
		if len(faultUpstreamSwitchList) != 1 {
			tripSwitchDTO = faultUpstreamSwitchList[len(faultUpstreamSwitchList)-1]
		} else {
			tripSwitchDTO = faultUpstreamSwitchList[0]
		}
	}

	// 整合故障上游的提示信息（过流信号和跳闸信号）
	faultUpstreamSwitchItemDTOList := make([]*api.SimulationRespItemDTO, 0, len(faultUpstreamSwitchList))
	for _, s := range faultUpstreamSwitchList {
		faultUpstreamSwitchItemDTOList = append(faultUpstreamSwitchItemDTOList, &api.SimulationRespItemDTO{
			ID:   s.ID,
			Desc: s.Name + "保护动作",
		})
	}
	if len(faultUpstreamSwitchList) > 0 {
		brokenSwitchDTO := tripSwitchDTO
		brokenSwitchDTO.IsOpen = true
		faultUpstreamSwitchItemDTOList = append(faultUpstreamSwitchItemDTOList, &api.SimulationRespItemDTO{
			ID:     brokenSwitchDTO.ID,
			Desc:   brokenSwitchDTO.Name + "跳闸",
			Status: enums.OperateContentOpen.Ptr(),
		})
		// 反转列表
		for i, j := 0, len(faultUpstreamSwitchItemDTOList)-1; i < j; i, j = i+1, j-1 {
			faultUpstreamSwitchItemDTOList[i], faultUpstreamSwitchItemDTOList[j] = faultUpstreamSwitchItemDTOList[j], faultUpstreamSwitchItemDTOList[i]
		}
	}
	tripSwitchDTONow := tripSwitchDTO

	// 故障区域隔离
	faultAreaNodeDTOList, err := s.topoService.SearchFaultAreaSwitchBySwitchId(ctx, graphId, deviceId)
	if err != nil {
		return nil, fmt.Errorf("查询故障区域开关失败: %w", err)
	}
	if len(faultAreaNodeDTOList) == 0 {
		return nil, errors.WithCode(code.ErrBusinessCode, "调用拓扑服务查询故障区域失败(SearchFaultAreaSwitchBySwitchId)")
	}
	faultAreaIds := make([]string, 0, len(faultAreaNodeDTOList))
	faultAreaNames := make([]string, 0, len(faultAreaNodeDTOList))
	for _, n := range faultAreaNodeDTOList {
		faultAreaIds = append(faultAreaIds, n.ID)
		faultAreaNames = append(faultAreaNames, n.Name)
	}
	desc := strings.Join(faultAreaNames, "、")
	if len(faultAreaNodeDTOList) > 1 {
		desc += "之间"
	} else {
		desc += "以下"
	}

	// 故障发生阶段信息
	faultOccur := &api.SimulationRespItemDTO{
		ID:           faultAreaNodeDTO.ID,
		Desc:         "故障区域判定为：" + desc,
		Children:     faultUpstreamSwitchItemDTOList,
		FaultAreaIDs: faultAreaIds,
	}

	// 获取馈线上所有联络开关
	faultDownstreamNodeDTOList, err := s.topoService.SearchFaultDownstreamLinkSwitchById(ctx, graphId, deviceId)
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "查询故障下游联络开关失败: %v", err)
	}

	// 获取故障下游各个分支的联络开关
	branchContactSwitches := make(map[string][]*graphapi.SwitchDTO)
	branchContactSwitchMap := make(map[string]*graphapi.SwitchDTO)
	for _, switchDTO := range faultAreaNodeDTOList {
		if switchDTO.ID != faultAreaNodeDTO.ID && !containsSwitch(faultDownstreamNodeDTOList, switchDTO) {
			branchLinkSwitches, err := s.topoService.SearchFaultDownstreamLinkSwitchById(ctx, graphId, switchDTO.ID)
			if err != nil {
				log.Warnf("查询分支联络开关失败: %v", err)
				continue
			}
			if len(branchLinkSwitches) > 0 {
				branchContactSwitches[switchDTO.ID] = branchLinkSwitches
				branchContactSwitchMap[switchDTO.ID] = switchDTO
			}
		}
	}

	// 记录不同隔离方案对应的不同转供路径
	allSchema := make([]*api.IsolationAndLoadShiftDTO, 0)
	allSwitches := make([]*graphapi.SwitchDTO, len(faultAreaNodeDTOList))
	copy(allSwitches, faultAreaNodeDTOList)

	for _, switchDTO := range allSwitches {
		// 如果当前开关就是联络开关，则从各个分支的联络开关中跳过
		if containsSwitch(faultDownstreamNodeDTOList, switchDTO) {
			continue
		}

		isolationAndLoadShiftDTO := &api.IsolationAndLoadShiftDTO{}
		faultAreaList, err := s.topoService.SearchFaultAreaSwitchBySwitchId(ctx, graphId, switchDTO.ID)
		if err != nil {
			log.Warnf("查询故障区域开关失败: %v", err)
			continue
		}

		// 记录当前区域和联络开关的交集
		intersectionSwitches := filterContains(faultAreaList, faultDownstreamNodeDTOList)

		// 获取当前拒动分支的联络开关
		nowLinkSwitches, err := s.topoService.SearchFaultDownstreamLinkSwitchById(ctx, graphId, switchDTO.ID)
		if err != nil {
			log.Warnf("查询下游联络开关失败: %v", err)
			continue
		}
		nowLinkSwitches = removeSwitches(nowLinkSwitches, intersectionSwitches)

		branchSwitches := copyBranchMap(branchContactSwitches)
		removeDuplicateSwitches(branchSwitches, nowLinkSwitches)
		if len(branchSwitches[switchDTO.ID]) > 0 {
			branchSwitches[switchDTO.ID] = removeSwitches(branchSwitches[switchDTO.ID], intersectionSwitches)
		}

		// 整合当前隔离方案需要操作的开关
		allSwitchSet := make(map[string]*graphapi.SwitchDTO)
		for _, s := range faultAreaNodeDTOList {
			allSwitchSet[s.ID] = s
		}
		for _, s := range faultAreaList {
			allSwitchSet[s.ID] = s
		}
		// 移除不需要的开关
		for id := range allSwitchSet {
			if id == faultAreaNodeDTO.ID || id == switchDTO.ID || containsSwitchID(faultDownstreamNodeDTOList, id) {
				delete(allSwitchSet, id)
			}
		}

		if len(allSwitchSet) > 0 {
			allSwitchList := make([]graphapi.SwitchDTO, 0, len(allSwitchSet))
			for _, s := range allSwitchSet {
				allSwitchList = append(allSwitchList, *s)
			}
			switchDTOListMap, err := s.topoService.SearchFaultDownstreamLinkSwitchMapBySwitchDTOList(ctx, graphId, allSwitchList)
			if err != nil {
				log.Warnf("查询下游联络开关映射失败: %v", err)
			} else {
				for k, v := range switchDTOListMap {
					branchSwitches[k.ID] = v
				}
			}
		}

		if deviceId != tripSwitchDTONow.ID {
			allSwitchSet = make(map[string]*graphapi.SwitchDTO)
			for _, s := range faultAreaNodeDTOList {
				allSwitchSet[s.ID] = s
			}
		}

		ids := make([]string, 0, len(allSwitchSet))
		for id := range allSwitchSet {
			ids = append(ids, id)
		}
		testValue := make([]*api.SimulationRespItemDTO, 0)
		for _, s := range allSwitchSet {
			if !s.IsOpen {
				testValue = append(testValue, &api.SimulationRespItemDTO{
					ID:     s.ID,
					Desc:   s.Name + "闭锁",
					Status: enums.OperateContentShut.Ptr(),
					Children: []*api.SimulationRespItemDTO{
						{ID: s.ID, Desc: s.Name + "分闸", Status: enums.OperateContentOpen.Ptr()},
					},
				})
			}
		}

		build := &api.SimulationRespItemDTO{
			Desc:         "完成故障区域隔离" + ternary(switchDTO.ID == faultAreaNodeDTO.ID, "", "("+switchDTO.Name+"遥控失败)"),
			ID:           ternary(switchDTO.ID == faultAreaNodeDTO.ID, "", switchDTO.ID),
			FaultAreaIDs: ids,
			Children:     testValue,
		}

		// 遍历并收集所有非空的 List<SwitchDTO>
		nonNullValues := make([][]*graphapi.SwitchDTO, 0)
		for _, v := range branchSwitches {
			if len(v) > 0 {
				nonNullValues = append(nonNullValues, v)
			}
		}

		// combinations用于存放所有可行的转供路径
		combinations := make([][]*graphapi.SwitchDTO, 0)
		current := make([]*graphapi.SwitchDTO, 0)
		getCombinations(nonNullValues, 0, current, &combinations)

		allLoadShift := make([]*api.SimulationRespItemDTO, 0)
		for _, switchList := range combinations {
			loadShiftPath := &api.SimulationRespItemDTO{Desc: "完成负荷转供", Children: make([]*api.SimulationRespItemDTO, 0)}
			faultupstreamLinkSwitchItemDTO := &api.SimulationRespItemDTO{Desc: "完成故障上游复电", Children: make([]*api.SimulationRespItemDTO, 0)}
			faultdownstreamLinkSwitchItemDTO := &api.SimulationRespItemDTO{Desc: "完成故障下游复电", Children: make([]*api.SimulationRespItemDTO, 0)}

			faultupstreamLinkSwitchItemDTOlist := []*api.SimulationRespItemDTO{
				{
					ID:     tripSwitchDTONow.ID,
					Desc:   tripSwitchDTONow.Name + "闭锁",
					Status: enums.OperateContentShut.Ptr(),
					Children: []*api.SimulationRespItemDTO{
						{ID: tripSwitchDTONow.ID, Desc: tripSwitchDTONow.Name + "合闸", Status: enums.OperateContentClose.Ptr()},
					},
				},
			}
			faultupstreamLinkSwitchItemDTO.Children = faultupstreamLinkSwitchItemDTOlist

			faultDownstreamLinkSwitchItemDTO := make([]*api.SimulationRespItemDTO, 0)
			if len(switchList) > 0 {
				for _, s := range switchList {
					faultDownstreamLinkSwitchItemDTO = append(faultDownstreamLinkSwitchItemDTO, &api.SimulationRespItemDTO{
						ID:     s.ID,
						Desc:   s.Name + "闭锁",
						Status: enums.OperateContentShut.Ptr(),
						Children: []*api.SimulationRespItemDTO{
							{ID: s.ID, Desc: s.Name + "合闸", Status: enums.OperateContentClose.Ptr()},
						},
					})
				}
				faultdownstreamLinkSwitchItemDTO.Children = faultDownstreamLinkSwitchItemDTO

				faultallstreamLinkSwitchItemDTOlist := make([]*api.SimulationRespItemDTO, 0)
				if deviceId != tripSwitchDTONow.ID {
					faultallstreamLinkSwitchItemDTOlist = append(faultallstreamLinkSwitchItemDTOlist, faultupstreamLinkSwitchItemDTO)
				}
				faultallstreamLinkSwitchItemDTOlist = append(faultallstreamLinkSwitchItemDTOlist, faultdownstreamLinkSwitchItemDTO)
				loadShiftPath.Children = faultallstreamLinkSwitchItemDTOlist
			} else {
				faultallstreamLinkSwitchItemDTOlist := make([]*api.SimulationRespItemDTO, 0)
				if deviceId != tripSwitchDTONow.ID {
					faultallstreamLinkSwitchItemDTOlist = append(faultallstreamLinkSwitchItemDTOlist, faultupstreamLinkSwitchItemDTO)
				}
				loadShiftPath.Children = faultallstreamLinkSwitchItemDTOlist
			}
			if len(loadShiftPath.Children) > 0 {
				allLoadShift = append(allLoadShift, loadShiftPath)
			}
		}

		if build != nil && len(build.Children) > 0 {
			isolationAndLoadShiftDTO.IsolationSchema = build
		}
		if len(allLoadShift) > 0 {
			isolationAndLoadShiftDTO.LoadShiftSchema = allLoadShift
		}
		if isolationAndLoadShiftDTO.IsolationSchema != nil && len(isolationAndLoadShiftDTO.IsolationSchema.Children) > 0 {
			allSchema = append(allSchema, isolationAndLoadShiftDTO)
		}
	}

	// 获取低压侧独立供电台区
	lowVoltageSwitches, err := s.topoService.QueryLowVoltageSwitchByFaultAreaSwitchId(ctx, deviceId, graphId)
	if err != nil {
		log.Warnf("查询低压开关失败: %v", err)
	}
	lowVoltageSwitch := &api.SimulationRespItemDTO{}
	if len(lowVoltageSwitches) > 0 {
		children := make([]*api.SimulationRespItemDTO, 0, len(lowVoltageSwitches))
		for _, n := range lowVoltageSwitches {
			children = append(children, &api.SimulationRespItemDTO{ID: n.ID, Desc: n.Name})
		}
		lowVoltageSwitch.Children = children
	}

	return &api.SimulationRespDTO{
		IndependentPowerSupplyList: lowVoltageSwitch,
		FaultOccur:                 faultOccur,
		IsolationAndLoadShift:      allSchema,
	}, nil
}

// containsSwitch 判断 switchDTOs 中是否包含指定开关（按ID比较）
func containsSwitch(switchDTOs []*graphapi.SwitchDTO, target *graphapi.SwitchDTO) bool {
	for _, s := range switchDTOs {
		if s.ID == target.ID {
			return true
		}
	}
	return false
}

// containsSwitchID 判断 switchDTOs 中是否包含指定ID的开关
func containsSwitchID(switchDTOs []*graphapi.SwitchDTO, id string) bool {
	for _, s := range switchDTOs {
		if s.ID == id {
			return true
		}
	}
	return false
}

// filterContains 返回 src 中同时存在于 target 中的元素
func filterContains(src, target []*graphapi.SwitchDTO) []*graphapi.SwitchDTO {
	result := make([]*graphapi.SwitchDTO, 0)
	targetSet := make(map[string]struct{}, len(target))
	for _, t := range target {
		targetSet[t.ID] = struct{}{}
	}
	for _, s := range src {
		if _, ok := targetSet[s.ID]; ok {
			result = append(result, s)
		}
	}
	return result
}

// removeSwitches 从 src 中移除存在于 removeList 中的元素（按ID比较）
func removeSwitches(src, removeList []*graphapi.SwitchDTO) []*graphapi.SwitchDTO {
	removeSet := make(map[string]struct{}, len(removeList))
	for _, r := range removeList {
		removeSet[r.ID] = struct{}{}
	}
	result := make([]*graphapi.SwitchDTO, 0, len(src))
	for _, s := range src {
		if _, ok := removeSet[s.ID]; !ok {
			result = append(result, s)
		}
	}
	return result
}

// copyBranchMap 深拷贝分支开关映射
func copyBranchMap(src map[string][]*graphapi.SwitchDTO) map[string][]*graphapi.SwitchDTO {
	dst := make(map[string][]*graphapi.SwitchDTO, len(src))
	for k, v := range src {
		copied := make([]*graphapi.SwitchDTO, len(v))
		copy(copied, v)
		dst[k] = copied
	}
	return dst
}

// removeDuplicateSwitches 从 branchSwitches 的每个 value 中移除与 nowLinkSwitches 重复的元素
func removeDuplicateSwitches(branchSwitches map[string][]*graphapi.SwitchDTO, nowLinkSwitches []*graphapi.SwitchDTO) {
	nowLinkSet := make(map[string]struct{}, len(nowLinkSwitches))
	for _, s := range nowLinkSwitches {
		nowLinkSet[s.ID] = struct{}{}
	}
	for key, list := range branchSwitches {
		filtered := make([]*graphapi.SwitchDTO, 0, len(list))
		for _, s := range list {
			if _, ok := nowLinkSet[s.ID]; !ok {
				filtered = append(filtered, s)
			}
		}
		branchSwitches[key] = filtered
	}
}

// getCombinations 获取所有组合的递归方法
func getCombinations(lists [][]*graphapi.SwitchDTO, index int, current []*graphapi.SwitchDTO, combinations *[][]*graphapi.SwitchDTO) {
	if index == len(lists) {
		copied := make([]*graphapi.SwitchDTO, len(current))
		copy(copied, current)
		*combinations = append(*combinations, copied)
		return
	}
	list := lists[index]
	for _, switchDTO := range list {
		current = append(current, switchDTO)
		getCombinations(lists, index+1, current, combinations)
		current = current[:len(current)-1]
	}
}

// ternary 三元运算辅助函数
func ternary(cond bool, trueVal, falseVal string) string {
	if cond {
		return trueVal
	}
	return falseVal
}

const (
	// mqttJumpToDebugTopic 传动调试界面消息主题
	mqttJumpToDebugTopic = "/UIOT/JUMP_TO_DEBUG"
)

// jumpToDebugMsg 传动调试消息体
type jumpToDebugMsg struct {
	Time     string `json:"time"`
	Desc     string `json:"desc"`
	DeviceId string `json:"deviceId"`
	FaultId  string `json:"faultId"`
}

// formatIsoDateTime 时间转ISO字符串（秒级，含毫秒时带毫秒）
func formatIsoDateTime(t *time.Time) string {
	if t == nil {
		return ""
	}
	if t.Nanosecond() == 0 {
		return t.Format("2006-01-02T15:04:05")
	}
	return t.Format("2006-01-02T15:04:05.000")
}

// addMillisLogTime 时间加毫秒偏移后格式化为日志时间（yyyy-MM-dd HH:mm:ss.SSS）
func addMillisLogTime(t *time.Time, offsetMs int64) string {
	if t == nil {
		return ""
	}
	return t.Add(time.Duration(offsetMs) * time.Millisecond).Format("2006-01-02 15:04:05.000")
}

// addMillisIsoTime 时间加毫秒偏移后格式化为ISO字符串
func addMillisIsoTime(t *time.Time, offsetMs int64) string {
	if t == nil {
		return ""
	}
	added := t.Add(time.Duration(offsetMs) * time.Millisecond)
	return formatIsoDateTime(&added)
}

// buildFaultUpstreamItems 整合故障上游提示信息：各开关"保护动作"，末位开关跳闸后整体反转
func buildFaultUpstreamItems(faultUpstreamSwitchList []*graphapi.SwitchDTO) []*api.SimulationRespItemDTO {
	items := make([]*api.SimulationRespItemDTO, 0, len(faultUpstreamSwitchList)+1)
	for _, sw := range faultUpstreamSwitchList {
		items = append(items, &api.SimulationRespItemDTO{ID: sw.ID, Desc: sw.Name + "保护动作"})
	}
	if len(faultUpstreamSwitchList) > 0 {
		brokenSwitchDTO := faultUpstreamSwitchList[0]
		brokenSwitchDTO.IsOpen = true
		faultUpstreamSwitchList[len(faultUpstreamSwitchList)-1] = brokenSwitchDTO
		items = append(items, &api.SimulationRespItemDTO{
			ID:     brokenSwitchDTO.ID,
			Desc:   brokenSwitchDTO.Name + "跳闸",
			Status: enums.OperateContentOpen.Ptr(),
		})
		for i, j := 0, len(items)-1; i < j; i, j = i+1, j-1 {
			items[i], items[j] = items[j], items[i]
		}
	}
	return items
}

// removeIntersectionByID 去除两个开关列表的交集，返回各自剩余部分（按ID比较）
func removeIntersectionByID(src, other []*graphapi.SwitchDTO) (srcRest, otherRest []*graphapi.SwitchDTO) {
	otherSet := make(map[string]struct{}, len(other))
	for _, o := range other {
		otherSet[o.ID] = struct{}{}
	}
	srcSet := make(map[string]struct{}, len(src))
	for _, s := range src {
		srcSet[s.ID] = struct{}{}
	}
	srcRest = make([]*graphapi.SwitchDTO, 0, len(src))
	for _, s := range src {
		if _, ok := otherSet[s.ID]; !ok {
			srcRest = append(srcRest, s)
		}
	}
	otherRest = make([]*graphapi.SwitchDTO, 0, len(other))
	for _, o := range other {
		if _, ok := srcSet[o.ID]; !ok {
			otherRest = append(otherRest, o)
		}
	}
	return srcRest, otherRest
}

// stripSuffixDesc 去掉描述中的动作后缀，得到开关名称
func stripSuffixDesc(desc string, suffixes ...string) string {
	name := desc
	for _, suffix := range suffixes {
		name = strings.ReplaceAll(name, suffix, "")
	}
	return name
}

// joinAreaDesc 拼接故障区域描述（名称用顿号连接，多于一个追加"之间"，否则追加"以下"）
func joinAreaDesc(switchList []*graphapi.SwitchDTO) string {
	names := make([]string, 0, len(switchList))
	for _, n := range switchList {
		names = append(names, n.Name)
	}
	desc := strings.Join(names, "、")
	if len(switchList) > 1 {
		desc += "之间"
	} else {
		desc += "以下"
	}
	return desc
}

// Simulation 简化版故障模拟（单一设备ID入口）
//func (s *feederAutomationService) Simulation(ctx context.Context, id string) (*api.SimulationRespDTO, error) {
//	// 获取故障开关信息
//	faultAreaNodeDTO, err := s.topoService.QuerySingleNode(ctx, id)
//	if err != nil {
//		return nil, errors.WithCode(code.ErrBusinessCode, "查询故障节点失败: %v", err)
//	}
//	if faultAreaNodeDTO == nil {
//		return nil, errors.WithCode(code.ErrBusinessCode, "未找到故障节点: %s", id)
//	}
//
//	// 故障区域判定：查找上游全部开关
//	faultUpstreamSwitchList, err := s.topoService.SearchFaultUpstreamSwitchListById(ctx, id)
//	if err != nil {
//		return nil, errors.WithCode(code.ErrBusinessCode, "查询故障上游开关失败: %v", err)
//	}
//	faultUpstreamSwitchItemDTOList := buildFaultUpstreamItems(faultUpstreamSwitchList)
//
//	// 故障区域隔离
//	faultAreaNodeDTOList, err := s.topoService.SearchFaultAreaSwitchListById(ctx, id)
//	if err != nil {
//		return nil, errors.WithCode(code.ErrBusinessCode, "查询故障区域开关失败: %v", err)
//	}
//
//	// 负荷转供：查询下游联络开关
//	faultDownstreamNodeDTOList, err := s.topoService.SearchFaultDownstreamLinkSwitchListById(ctx, id)
//	if err != nil {
//		return nil, errors.WithCode(code.ErrBusinessCode, "查询故障下游联络开关失败: %v", err)
//	}
//
//	// 去除故障区域和故障下游联络开关的公共区域
//	faultAreaNodeDTOList, faultDownstreamNodeDTOList = removeIntersectionByID(faultAreaNodeDTOList, faultDownstreamNodeDTOList)
//
//	// 负荷转供部分
//	loadShift := &api.SimulationRespItemDTO{Desc: "完成负荷转供", Children: make([]*api.SimulationRespItemDTO, 0)}
//
//	downstreamLinkItems := make([]*api.SimulationRespItemDTO, 0, len(faultDownstreamNodeDTOList))
//	for _, n := range faultDownstreamNodeDTOList {
//		downstreamLinkItems = append(downstreamLinkItems, &api.SimulationRespItemDTO{
//			ID:     n.ID,
//			Desc:   "合闸" + n.Name,
//			Status: enums.OperateContentClose.Value(),
//		})
//	}
//
//	// 跳过第一个（站内断路器），取上游仍处于分位的开关
//	upstreamOpenItems := make([]*api.SimulationRespItemDTO, 0)
//	for i, sw := range faultUpstreamSwitchList {
//		if i == 0 {
//			continue
//		}
//		if sw.IsOpen {
//			upstreamOpenItems = append(upstreamOpenItems, &api.SimulationRespItemDTO{
//				ID:     sw.ID,
//				Desc:   "合闸" + sw.Name,
//				Status: enums.OperateContentClose.Value(),
//			})
//		}
//	}
//
//	if len(upstreamOpenItems) > 0 {
//		loadShift.Children = append(loadShift.Children, &api.SimulationRespItemDTO{
//			Desc:     "完成故障上游复电",
//			Children: upstreamOpenItems,
//		})
//	}
//	if len(downstreamLinkItems) > 0 {
//		loadShift.Children = append(loadShift.Children, &api.SimulationRespItemDTO{
//			Desc:     "完成故障下游复电",
//			Children: downstreamLinkItems,
//		})
//	}
//	if len(loadShift.Children) == 0 {
//		loadShift.Children = nil
//		loadShift.Desc = "无转供路径"
//	}
//
//	// 故障恢复
//	faultRecoveryChildren := make([]*api.SimulationRespItemDTO, 0, len(faultAreaNodeDTOList)+len(faultDownstreamNodeDTOList))
//	for _, n := range faultAreaNodeDTOList {
//		faultRecoveryChildren = append(faultRecoveryChildren, &api.SimulationRespItemDTO{
//			ID:     n.ID,
//			Desc:   "合闸" + n.Name,
//			Status: enums.OperateContentClose.Value(),
//		})
//	}
//	for _, n := range faultDownstreamNodeDTOList {
//		faultRecoveryChildren = append(faultRecoveryChildren, &api.SimulationRespItemDTO{
//			ID:     n.ID,
//			Desc:   "分闸" + n.Name,
//			Status: enums.OperateContentOpen.Ptr(),
//		})
//	}
//	faultRecovery := &api.SimulationRespItemDTO{Desc: "完成故障恢复", Children: faultRecoveryChildren}
//
//	// 故障隔离
//	isolationChildren := make([]*api.SimulationRespItemDTO, 0, len(faultAreaNodeDTOList))
//	for _, n := range faultAreaNodeDTOList {
//		isolationChildren = append(isolationChildren, &api.SimulationRespItemDTO{
//			ID:   n.ID,
//			Desc: n.Name + "闭锁",
//			Children: []*api.SimulationRespItemDTO{
//				{ID: n.ID, Desc: n.Name + "分闸", Status: enums.OperateContentOpen.Ptr()},
//			},
//		})
//	}
//	isolation := &api.SimulationRespItemDTO{
//		ID:       faultAreaNodeDTO.ID,
//		Desc:     "完成故障区域隔离",
//		Children: isolationChildren,
//	}
//
//	return &api.SimulationRespDTO{
//		FaultOccur: &api.SimulationRespItemDTO{
//			ID:       faultAreaNodeDTO.ID,
//			Desc:     "故障区域判定为：" + faultAreaNodeDTO.Name,
//			Children: faultUpstreamSwitchItemDTOList,
//		},
//		Isolation:     isolation,
//		LoadShift:     loadShift,
//		FaultRecovery: faultRecovery,
//	}, nil
//}

// branchEntry 故障区域分支的联络开关集合
type branchEntry struct {
	branch *graphapi.SwitchDTO
	links  []*graphapi.SwitchDTO
}

// FaultSimulationLogInfo 查询故障模拟过程的开关动作日志（调试开始时间为时间基准）
func (s *feederAutomationService) FaultSimulationLogInfo(ctx context.Context, graphId, deviceId, faultId string) (*api.FaultLogInfoVO, error) {
	faultSimulationRecord, err := s.faultSimulationRecordRepo.GetByFaultId(ctx, faultId)
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "查询故障模拟记录失败: %v", err)
	}
	if faultSimulationRecord == nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "故障模拟记录不存在")
	}

	faultLogInfoVO := &api.FaultLogInfoVO{
		ReportNum:      strconv.FormatInt(time.Now().UnixMilli(), 10),
		FaultAccorTime: formatIsoDateTime(faultSimulationRecord.TestStartTime),
		Operator:       "system",
	}

	// 线路名称（依赖图服务开关反查馈线接口，暂未实现，待接口就绪后启用）
	// feederDTO, err := s.topoService.QueryFeederBySwitchId(ctx, deviceId)
	// if err != nil {
	// 	log.Warnf("查询开关所属馈线失败: %v", err)
	// 	faultLogInfoVO.LineName = ""
	// } else if feederDTO != nil {
	// 	faultLogInfoVO.LineName = feederDTO.Name
	// }
	faultLogInfoVO.LineName = ""

	// 获取故障开关信息
	faultAreaNodeDTO, err := s.topoService.QuerySingleNode(ctx, deviceId)
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "查询故障节点失败: %v", err)
	}
	if faultAreaNodeDTO == nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "未找到故障节点: %s", deviceId)
	}

	// 故障区域隔离
	faultAreaNodeDTOList, err := s.topoService.SearchFaultAreaSwitchBySwitchId(ctx, graphId, deviceId)
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "查询故障区域开关失败: %v", err)
	}
	// 故障区间描述
	faultLogInfoVO.FaultAreaDesc = joinAreaDesc(faultAreaNodeDTOList)

	faultUpstreamSwitchList, err := s.topoService.SearchFaultUpstreamBreakerById(ctx, graphId, deviceId)
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "查询故障上游断路器失败: %v", err)
	}
	faultUpstreamSwitchItemDTOList := buildFaultUpstreamItems(faultUpstreamSwitchList)

	var tempValue int64
	// 故障发生
	faultAccor := make([]*api.SwitchLogVO, 0, len(faultUpstreamSwitchItemDTOList))
	for _, itemDTO := range faultUpstreamSwitchItemDTOList {
		tempValue++
		signalType := enums.SignalProtectAction
		if strings.Contains(itemDTO.Desc, "跳闸") {
			signalType = enums.SignalBreakerOpen
		}
		faultAccor = append(faultAccor, &api.SwitchLogVO{
			SwitchId:     itemDTO.ID,
			SignalType:   signalType,
			SwitchName:   stripSuffixDesc(itemDTO.Desc, "跳闸", "保护动作"),
			ExecuteTime:  addMillisLogTime(faultSimulationRecord.TestStartTime, tempValue*888),
			ExecuteState: enums.OperateResultExecuted,
		})
	}
	faultLogInfoVO.FaultAccor = faultAccor

	// 故障隔离（区域中处于分位的开关，逐一分闸+闭锁）
	faultIsolation := make([]*api.SwitchLogVO, 0)
	for _, n := range faultAreaNodeDTOList {
		if n.IsOpen {
			continue
		}
		tempValue++
		faultIsolation = append(faultIsolation,
			&api.SwitchLogVO{
				SwitchId:      n.ID,
				SwitchName:    n.Name,
				CurrentState:  "合闸",
				OperatorState: "分闸",
				ExecuteTime:   addMillisLogTime(faultSimulationRecord.TestStartTime, tempValue*888),
				ExecuteState:  enums.OperateResultExecuted,
			},
			&api.SwitchLogVO{
				SwitchId:      n.ID,
				SwitchName:    n.Name,
				CurrentState:  "分闸",
				OperatorState: "闭锁",
				ExecuteTime:   addMillisLogTime(faultSimulationRecord.TestStartTime, tempValue*888+432),
				ExecuteState:  enums.OperateResultExecuted,
			},
		)
	}
	faultLogInfoVO.FaultIsolation = faultIsolation

	// 负荷转供部分：查询下游联络开关
	faultDownstreamNodeDTOList, err := s.topoService.SearchFaultDownstreamLinkSwitchById(ctx, graphId, deviceId)
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "查询故障下游联络开关失败: %v", err)
	}

	// 去除故障区域和故障下游联络开关的公共区域
	faultAreaNodeDTOList, _ = removeIntersectionByID(faultAreaNodeDTOList, faultDownstreamNodeDTOList)

	// 获取故障下游各个分支的联络开关
	branchEntries := make([]branchEntry, 0)
	for _, switchDTO := range faultAreaNodeDTOList {
		if switchDTO.ID == faultAreaNodeDTO.ID {
			continue
		}
		branchLinkSwitches, err := s.topoService.SearchFaultDownstreamLinkSwitchById(ctx, graphId, switchDTO.ID)
		if err != nil {
			log.Warnf("查询分支联络开关失败: %v", err)
			continue
		}
		branchEntries = append(branchEntries, branchEntry{branch: switchDTO, links: branchLinkSwitches})
	}

	var faultDownstreamLinkSwitchItemDTOList []*api.SimulationRespItemDTO
	for _, entry := range branchEntries {
		var usefulSwitches []*graphapi.SwitchDTO
		for _, link := range entry.links {
			if link.IsOpen {
				usefulSwitches = append(usefulSwitches, link)
			}
		}
		if len(usefulSwitches) == 0 {
			continue
		}
		first := usefulSwitches[0]
		faultDownstreamLinkSwitchItemDTOList = append(faultDownstreamLinkSwitchItemDTOList, &api.SimulationRespItemDTO{
			ID:             first.ID,
			BranchSwitchID: entry.branch.ID,
			Desc:           first.Name + "闭锁",
			Status:         enums.OperateContentClose.Ptr(),
			Children: []*api.SimulationRespItemDTO{
				{ID: first.ID, Desc: first.Name + "合闸", Status: enums.OperateContentClose.Ptr()},
			},
		})
	}

	// 负荷转供日志
	loadTransaction := make([]*api.SwitchLogVO, 0)
	for _, itemDTO := range faultDownstreamLinkSwitchItemDTOList {
		for _, child := range itemDTO.Children {
			tempValue++
			name := stripSuffixDesc(child.Desc, "合闸")
			loadTransaction = append(loadTransaction,
				&api.SwitchLogVO{
					SwitchId:      child.ID,
					SwitchName:    name,
					ExecuteTime:   addMillisLogTime(faultSimulationRecord.TestStartTime, tempValue*888),
					CurrentState:  "分闸",
					OperatorState: "合闸",
					ExecuteState:  enums.OperateResultExecuted,
				},
				&api.SwitchLogVO{
					SwitchId:      child.ID,
					SwitchName:    name,
					ExecuteTime:   addMillisLogTime(faultSimulationRecord.TestStartTime, tempValue*888+433),
					CurrentState:  "合闸",
					OperatorState: "闭锁",
					ExecuteState:  enums.OperateResultExecuted,
				},
			)
		}
	}
	faultLogInfoVO.LoadTransaction = loadTransaction

	return faultLogInfoVO, nil
}

// FaultSimulationLogInfoByFaultId 根据自愈故障ID查询动作日志（记录创建时间为时间基准）
func (s *feederAutomationService) FaultSimulationLogInfoByFaultId(ctx context.Context, faultId string) (*api.FaultLogInfoVO, error) {
	if strings.TrimSpace(faultId) == "" {
		return nil, errors.New("faultId为空")
	}
	faultRecoveryRecord, err := s.faultRecoveryRecordRepo.GetFaultRecoveryRecordByFaultId(ctx, faultId)
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "查询故障记录失败: %v", err)
	}
	if faultRecoveryRecord == nil {
		log.Info("找不到故障记录，对应的故障id为：" + faultId)
		return nil, errors.WithCode(code.ErrBusinessCode, "找不到故障记录，对应的故障id为：%s", faultId)
	}

	faultLogInfoVO := &api.FaultLogInfoVO{
		ReportNum:      faultRecoveryRecord.RecordNumber,
		FaultAccorTime: formatIsoDateTime(faultRecoveryRecord.CreateTime),
		Operator:       "system",
	}
	graphId := strconv.FormatUint(faultRecoveryRecord.GraphId, 10)
	judgeBasisItemDTOList, err := JsonToJudgeBasisList(faultRecoveryRecord.JudgeBasisJson)
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "判定依据数据解析失败: %v", err)
	}
	if len(judgeBasisItemDTOList) == 0 {
		return nil, errors.WithCode(code.ErrBusinessCode, "判定依据数据为空，无法定位故障设备")
	}
	deviceId := judgeBasisItemDTOList[0].DeviceId

	// 故障区域隔离
	faultAreaNodeDTOList, err := s.topoService.SearchFaultAreaSwitchBySwitchId(ctx, graphId, deviceId)
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "查询故障区域开关失败: %v", err)
	}
	// 故障区间描述
	faultLogInfoVO.FaultAreaDesc = joinAreaDesc(faultAreaNodeDTOList)

	faultUpstreamSwitchList, err := s.topoService.SearchFaultUpstreamBreakerById(ctx, graphId, deviceId)
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "查询故障上游断路器失败: %v", err)
	}
	faultUpstreamSwitchItemDTOList := buildFaultUpstreamItems(faultUpstreamSwitchList)

	// 故障发生（执行时间统一取记录创建时间）
	faultAccor := make([]*api.SwitchLogVO, 0, len(faultUpstreamSwitchItemDTOList))
	for _, itemDTO := range faultUpstreamSwitchItemDTOList {
		signalType := enums.SignalProtectAction
		if strings.Contains(itemDTO.Desc, "跳闸") {
			signalType = enums.SignalBreakerOpen
		}
		faultAccor = append(faultAccor, &api.SwitchLogVO{
			SwitchId:     itemDTO.ID,
			SignalType:   signalType,
			SwitchName:   stripSuffixDesc(itemDTO.Desc, "跳闸", "保护动作"),
			ExecuteTime:  formatIsoDateTime(faultRecoveryRecord.CreateTime),
			ExecuteState: enums.OperateResultExecuted,
		})
	}
	faultLogInfoVO.FaultAccor = faultAccor

	operations, err := s.operationRepo.GetOperationListByFaultId(ctx, faultId)
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "获取操作列表失败: %v", err)
	}

	// 故障隔离
	faultIsolation := make([]*api.SwitchLogVO, 0)
	for _, operation := range operations {
		if operation.ProcessType != enums.ProcessTypeFaultIsolation {
			continue
		}
		faultIsolation = append(faultIsolation,
			&api.SwitchLogVO{
				SwitchId:      operation.DeviceID,
				SwitchName:    operation.DeviceName,
				CurrentState:  "合闸",
				OperatorState: "分闸",
				ExecuteTime:   formatIsoDateTime(operation.CreateTime),
				ExecuteState:  operation.OperateResult,
			},
			&api.SwitchLogVO{
				SwitchId:      operation.DeviceID,
				SwitchName:    operation.DeviceName,
				CurrentState:  "分闸",
				OperatorState: "闭锁",
				ExecuteTime:   addMillisIsoTime(operation.CreateTime, 443),
				ExecuteState:  operation.OperateResult,
			},
		)
	}
	faultLogInfoVO.FaultIsolation = faultIsolation

	// 负荷转供
	loadTransaction := make([]*api.SwitchLogVO, 0)
	for _, operation := range operations {
		if operation.ProcessType != enums.ProcessTypeLoadShift {
			continue
		}
		loadTransaction = append(loadTransaction,
			&api.SwitchLogVO{
				SwitchId:      operation.DeviceID,
				SwitchName:    operation.DeviceName,
				ExecuteTime:   formatIsoDateTime(operation.UpdateTime),
				CurrentState:  "分闸",
				OperatorState: "合闸",
				ExecuteState:  operation.OperateResult,
			},
			&api.SwitchLogVO{
				SwitchId:      operation.DeviceID,
				SwitchName:    operation.DeviceName,
				ExecuteTime:   addMillisIsoTime(operation.CreateTime, 443),
				CurrentState:  "合闸",
				OperatorState: "闭锁",
				ExecuteState:  operation.OperateResult,
			},
		)
	}
	faultLogInfoVO.LoadTransaction = loadTransaction

	return faultLogInfoVO, nil
}

// FaultLogInfoByFaultId 根据自愈故障ID查询真实故障日志（结合Redis故障记录表）
func (s *feederAutomationService) FaultLogInfoByFaultId(ctx context.Context, faultId string) (*api.FaultLogInfoVO, error) {
	if strings.TrimSpace(faultId) == "" {
		return nil, errors.New("faultId为空")
	}
	faultRecordTable, _ := s.faBasicFunction.GetSingleFaultRecordTable(faultId)
	faultRecoveryRecord, err := s.faultRecoveryRecordRepo.GetFaultRecoveryRecordByFaultId(ctx, faultId)
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "查询故障记录失败: %v", err)
	}
	if faultRecoveryRecord == nil {
		log.Info("找不到故障记录，对应的故障id为：" + faultId)
		return nil, errors.WithCode(code.ErrBusinessCode, "找不到故障记录，对应的故障id为：%s", faultId)
	}

	faultLogInfoVO := &api.FaultLogInfoVO{
		ReportNum:           faultRecoveryRecord.RecordNumber,
		FaultAccorTime:      formatIsoDateTime(faultRecoveryRecord.CreateTime),
		Operator:            "system",
		FaultType:           faultRecoveryRecord.FaultTypeEnum.Desc(),
		ExecMode:            "集中型",
		FaultAreaDesc:       faultRecoveryRecord.SnapName,
		ProcessEndTime:      formatIsoDateTime(faultRecoveryRecord.FinishTime),
		AffectedPubTransNum: 0,
		OutagePubTransNum:   0,
		AffectedPriTransNum: 0,
		OutagePriTransNum:   0,
	}
	if faultRecordTable != nil {
		faultLogInfoVO.LineName = faultRecordTable.FeederName
		faultLogInfoVO.ProcessStartTime = faultRecordTable.HappenTime
		// 受影响公变/专变数量：取故障记录（跳闸开关下游统计）
		faultLogInfoVO.AffectedPubTransNum = faultRecordTable.PublicPtNums
		faultLogInfoVO.AffectedPriTransNum = faultRecordTable.PrivatePtNums
	}

	graphId := strconv.FormatUint(faultRecoveryRecord.GraphId, 10)
	judgeBasisItemDTOList, err := JsonToJudgeBasisList(faultRecoveryRecord.JudgeBasisJson)
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "判定依据数据解析失败: %v", err)
	}
	if len(judgeBasisItemDTOList) == 0 {
		return nil, errors.WithCode(code.ErrBusinessCode, "判定依据数据为空，无法定位故障设备")
	}
	deviceId := judgeBasisItemDTOList[0].DeviceId

	// 获取所有操作票
	operations, err := s.operationRepo.GetOperationListByFaultId(ctx, faultId)
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "获取操作列表失败: %v", err)
	}

	// 停电数量默认等于受影响数量（未转供成功时全部停电，直接按fault_record_table数据返回）
	faultLogInfoVO.OutagePubTransNum = faultLogInfoVO.AffectedPubTransNum
	faultLogInfoVO.OutagePriTransNum = faultLogInfoVO.AffectedPriTransNum

	// 转供成功判定：故障自愈记录操作结果为已执行，才做 停电 = 受影响 - 转供 的相减
	if faultRecoveryRecord.OperateResult == enums.OperateResultExecuted {
		// 从Redis获取已选转供方案的公变/专变数量
		schemeSetKey := constant.FA_LOAD_TRANSFER_SCHEME + ":" + faultId
		schemeKeys, err := s.redisClientDB1.SMembers(ctx, schemeSetKey).Result()
		if err != nil {
			log.Warn("未查询到故障转供方案，转供用户数为默认", zap.String("faultId", faultId), zap.Error(err))
		}
		transferPubTransNum := 0
		transferPriTransNum := 0
		for _, key := range schemeKeys {
			valStr, err := s.redisClientDB1.Get(ctx, key).Result()
			if err != nil {
				log.Warn("不存在该转供方案key: "+key, zap.String("faultId", faultId))
				continue
			}
			var dto api.LoadTransferAnalysisDTO
			if err := json.Unmarshal([]byte(valStr), &dto); err != nil {
				log.Warn("Redis数据类型转换错误，key: "+key, zap.String("faultId", faultId))
				continue
			}
			// 优先取已选方案，兜底取第一个有数据的方案
			if dto.IsSelected || (transferPubTransNum == 0 && transferPriTransNum == 0 && (dto.PublicPtNums != 0 || dto.PrivatePtNums != 0)) {
				transferPubTransNum = dto.PublicPtNums
				transferPriTransNum = dto.PrivatePtNums
			}
			if dto.IsSelected {
				break
			}
		}
		faultLogInfoVO.OutagePubTransNum = max(faultLogInfoVO.AffectedPubTransNum-transferPubTransNum, 0)
		faultLogInfoVO.OutagePriTransNum = max(faultLogInfoVO.AffectedPriTransNum-transferPriTransNum, 0)
	}

	faultUpstreamSwitchList, err := s.topoService.SearchFaultUpstreamBreakerById(ctx, graphId, deviceId)
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "查询故障上游断路器失败: %v", err)
	}
	buildFaultUpstreamItems(faultUpstreamSwitchList)

	// 故障发生：优先取操作票，无操作票时回退判定依据
	faultAccor := make([]*api.SwitchLogVO, 0)
	for _, operation := range operations {
		if operation.ProcessType != enums.ProcessTypeFaultOverview {
			continue
		}
		logVO := &api.SwitchLogVO{
			SwitchId:     operation.DeviceID,
			SwitchName:   operation.DeviceName,
			ExecuteTime:  formatIsoDateTime(operation.CreateTime),
			ExecuteState: enums.OperateResultExecuted,
		}
		if operation.OperateContent == enums.OperateContentOpen {
			logVO.SignalType = enums.SignalBreakerOpen
		}
		if operation.OperateContent == enums.OperateContentFaultPro {
			logVO.SignalType = enums.SignalProtectAction
		}
		faultAccor = append(faultAccor, logVO)
	}
	if len(faultAccor) == 0 {
		for _, judgeBasisItemDTO := range judgeBasisItemDTOList {
			faultAccor = append(faultAccor, &api.SwitchLogVO{
				SwitchId:     judgeBasisItemDTO.DeviceId,
				SwitchName:   judgeBasisItemDTO.DeviceName,
				ExecuteTime:  judgeBasisItemDTO.Time,
				ExecuteState: enums.OperateResultExecuted,
				SignalType:   judgeBasisItemDTO.SignalType,
			})
		}
	}
	faultLogInfoVO.FaultAccor = faultAccor

	// 故障隔离
	faultIsolation := make([]*api.SwitchLogVO, 0)
	for _, operation := range operations {
		if operation.ProcessType != enums.ProcessTypeFaultIsolation {
			continue
		}
		faultIsolation = append(faultIsolation,
			&api.SwitchLogVO{
				SwitchId:      operation.DeviceID,
				SwitchName:    operation.DeviceName,
				CurrentState:  "合闸",
				OperatorState: "分闸",
				ExecuteTime:   formatIsoDateTime(operation.UpdateTime),
				ExecuteState:  operation.OperateResult,
			},
			&api.SwitchLogVO{
				SwitchId:      operation.DeviceID,
				SwitchName:    operation.DeviceName,
				CurrentState:  "分闸",
				OperatorState: "闭锁",
				ExecuteTime:   addMillisIsoTime(operation.UpdateTime, 443),
				ExecuteState:  operation.OperateResult,
			},
		)
	}
	faultLogInfoVO.FaultIsolation = faultIsolation

	// 负荷转供
	loadTransaction := make([]*api.SwitchLogVO, 0)
	for _, operation := range operations {
		if operation.ProcessType != enums.ProcessTypeLoadShift {
			continue
		}
		loadTransaction = append(loadTransaction,
			&api.SwitchLogVO{
				SwitchId:      operation.DeviceID,
				SwitchName:    operation.DeviceName,
				ExecuteTime:   formatIsoDateTime(operation.UpdateTime),
				CurrentState:  "分闸",
				OperatorState: "合闸",
				ExecuteState:  operation.OperateResult,
			},
			&api.SwitchLogVO{
				SwitchId:      operation.DeviceID,
				SwitchName:    operation.DeviceName,
				ExecuteTime:   addMillisIsoTime(operation.UpdateTime, 443),
				CurrentState:  "合闸",
				OperatorState: "闭锁",
				ExecuteState:  operation.OperateResult,
			},
		)
	}
	faultLogInfoVO.LoadTransaction = loadTransaction

	return faultLogInfoVO, nil
}

// randomMonitorSleep 随机休眠1~2秒，模拟传动节奏
func randomMonitorSleep() {
	time.Sleep(time.Duration(rand.Int63n(1000)+1000) * time.Millisecond)
}

// GetFaultEventDetail 查询故障事件明细（按故障发生/故障隔离/负荷转供顺序输出）
func (s *feederAutomationService) GetFaultEventDetail(ctx context.Context, faultId string) ([]*api.AlarmEventDetail, error) {
	// 获取所有操作票并按创建时间升序
	operations, err := s.operationRepo.GetOperationListByFaultId(ctx, faultId)
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "获取操作列表失败: %v", err)
	}
	sort.Slice(operations, func(i, j int) bool {
		a, b := operations[i].CreateTime, operations[j].CreateTime
		if a == nil {
			return false
		}
		if b == nil {
			return true
		}
		return a.Before(*b)
	})

	alarmEventDetails := make([]*api.AlarmEventDetail, 0)

	// 故障发生
	for _, operation := range operations {
		if operation.ProcessType != enums.ProcessTypeFaultOverview {
			continue
		}
		alarmDesc := "故障发生：" + operation.DeviceName
		if operation.OperateContent == enums.OperateContentOpen {
			alarmDesc += " " + enums.SignalBreakerOpen.Desc()
		}
		if operation.OperateContent == enums.OperateContentFaultPro {
			alarmDesc += " " + enums.SignalProtectAction.Desc()
		}
		alarmEventDetails = append(alarmEventDetails, &api.AlarmEventDetail{
			AlarmTime: addMillisLogTime(operation.CreateTime, 0),
			AlarmDesc: alarmDesc,
		})
	}

	// 故障隔离
	for _, operation := range operations {
		if operation.ProcessType != enums.ProcessTypeFaultIsolation {
			continue
		}
		alarmEventDetails = append(alarmEventDetails,
			&api.AlarmEventDetail{
				AlarmTime: addMillisLogTime(operation.UpdateTime, 0),
				AlarmDesc: "故障隔离：" + operation.DeviceName + " 分闸",
			},
			&api.AlarmEventDetail{
				AlarmTime: addMillisLogTime(operation.UpdateTime, 443),
				AlarmDesc: "故障隔离：" + operation.DeviceName + " 闭锁",
			},
		)
	}

	// 负荷转供
	for _, operation := range operations {
		if operation.ProcessType != enums.ProcessTypeLoadShift {
			continue
		}
		alarmEventDetails = append(alarmEventDetails,
			&api.AlarmEventDetail{
				AlarmTime: addMillisLogTime(operation.UpdateTime, 0),
				AlarmDesc: "负荷转供：" + operation.DeviceName + " 合闸",
			},
			&api.AlarmEventDetail{
				AlarmTime: addMillisLogTime(operation.UpdateTime, 443),
				AlarmDesc: "负荷转供：" + operation.DeviceName + " 闭锁",
			},
		)
	}

	return alarmEventDetails, nil
}

// MonitorDriveWithEquipment 传动调试：按故障模拟流程向调试界面推送开关变位消息
func (s *feederAutomationService) MonitorDriveWithEquipment(ctx context.Context, faultDriveVO *api.FaultDriveVO) (bool, error) {
	if faultDriveVO.DeviceId == "" || faultDriveVO.FaultId == "" || faultDriveVO.GraphId == "" {
		return false, errors.WithCode(code.ErrBusinessCode, "传参错误")
	}

	faultUpstreamSwitchList, err := s.topoService.SearchFaultUpstreamBreakerById(ctx, faultDriveVO.GraphId, faultDriveVO.DeviceId)
	if err != nil {
		return false, errors.WithCode(code.ErrBusinessCode, "查询故障上游断路器失败: %v", err)
	}
	if len(faultUpstreamSwitchList) == 0 {
		log.Error("故障上游开关不存在", zap.String("deviceId", faultDriveVO.DeviceId))
		return false, nil
	}

	// 整合故障上游提示信息（此处不反转，保持上游→故障点顺序）
	items := make([]*api.SimulationRespItemDTO, 0, len(faultUpstreamSwitchList)+1)
	for _, sw := range faultUpstreamSwitchList {
		items = append(items, &api.SimulationRespItemDTO{ID: sw.ID, Desc: sw.Name + "保护动作"})
	}
	brokenSwitchDTO := faultUpstreamSwitchList[0]
	brokenSwitchDTO.IsOpen = true
	faultUpstreamSwitchList[len(faultUpstreamSwitchList)-1] = brokenSwitchDTO
	items = append(items, &api.SimulationRespItemDTO{
		ID:     brokenSwitchDTO.ID,
		Desc:   brokenSwitchDTO.Name + "跳闸",
		Status: enums.OperateContentOpen.Ptr(),
	})

	for _, itemDTO := range items {
		if strings.Contains(itemDTO.Desc, "跳闸") {
			msg := &jumpToDebugMsg{
				Time:     time.Now().Format("2006-01-02 15:04:05.000"),
				Desc:     strings.Replace(itemDTO.Desc, "跳闸", "开关位置 分", -1),
				DeviceId: itemDTO.ID,
				FaultId:  faultDriveVO.FaultId,
			}
			s.publishJumpToDebugMsg(msg)
			randomMonitorSleep()
		} else if strings.Contains(itemDTO.Desc, "保护动作") {
			msg := &jumpToDebugMsg{
				Time:     time.Now().Format("2006-01-02 15:04:05.000"),
				Desc:     strings.Replace(itemDTO.Desc, "保护动作", "过流I段动作 出现", -1),
				DeviceId: itemDTO.ID,
				FaultId:  faultDriveVO.FaultId,
			}
			s.publishJumpToDebugMsg(msg)
			randomMonitorSleep()
			msg = &jumpToDebugMsg{
				Time:     time.Now().Format("2006-01-02 15:04:05.000"),
				Desc:     strings.Replace(itemDTO.Desc, "保护动作", "过流I段告警 出现", -1),
				DeviceId: itemDTO.ID,
				FaultId:  faultDriveVO.FaultId,
			}
			s.publishJumpToDebugMsg(msg)
			randomMonitorSleep()
		}
		randomMonitorSleep()
	}

	s.publishJumpToDebugMsg(&jumpToDebugMsg{
		Time:    time.Now().Format("2006-01-02 15:04:05.000"),
		FaultId: faultDriveVO.FaultId,
		Desc:    "over",
	})

	return true, nil
}

// publishJumpToDebugMsg 推送传动调试消息至MQTT
func (s *feederAutomationService) publishJumpToDebugMsg(msg *jumpToDebugMsg) {
	if mqttclient.Cli == nil || mqttclient.Cli.Client == nil {
		log.Warn("MQTT客户端未初始化，跳过传动调试消息发布")
		return
	}
	payload, err := json.Marshal(msg)
	if err != nil {
		log.Error("序列化传动调试消息失败", zap.Error(err))
		return
	}
	if token := mqttclient.Cli.Publish(mqttJumpToDebugTopic, 0, false, payload); token.Wait() && token.Error() != nil {
		log.Error("发布传动调试消息失败", zap.String("topic", mqttJumpToDebugTopic), zap.Error(token.Error()))
	}
}
