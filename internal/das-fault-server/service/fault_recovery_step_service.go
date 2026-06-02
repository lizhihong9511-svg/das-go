package service

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/das-go/internal/das-fault-server/constant"
	"git.utapp.cn/das-go/internal/das-fault-server/enums"
	"git.utapp.cn/das-go/internal/das-fault-server/store"
	"git.utapp.cn/das-go/internal/das-fault-server/utils"
	graphapi "git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"github.com/redis/go-redis/v9"
)

/**
 * @author wangshuo1
 * @time 2026/5/29 14:44
 * @desc
 * @version 1.0
 */

type FaultRecoveryStepService interface {
	DealFaultIsolation(ctx context.Context, faultAreaSwitches []*graphapi.SwitchDTO,
		idPropertyMap map[string]map[string]string, switchVOList []*api.SwitchVO,
		graphID string, faultID string, feederID string) error
}

// FaultRecoveryStepService 业务实现
type faultRecoveryStepService struct {
	operationRepo    store.OperationRepository
	topoService      httpclient.TopoAnalysisService
	equipmentService httpclient.EquipmentService
	feederService    httpclient.FeederService
	redisClientDB1   *redis.Client
}

func newFaultRecoveryStepService(operationRepo store.OperationRepository, topoService httpclient.TopoAnalysisService,
	feederService httpclient.FeederService,
	equipmentService httpclient.EquipmentService,
) (*faultRecoveryStepService, error) {

	redisDB1, err := utils.RedisDB("DB1")
	if err != nil {
		return nil, fmt.Errorf("init redis db1 failed: %w", err)
	}

	return &faultRecoveryStepService{
		operationRepo:    operationRepo,
		topoService:      topoService,
		equipmentService: equipmentService,
		feederService:    feederService,
		redisClientDB1:   redisDB1,
	}, nil
}

type FaultRecoveryContext struct {
	StrAllDevJudge    map[string]*graphapi.SwitchDTO
	AllSwitchDTO      map[string][]*graphapi.SwitchDTO
	ParentMap         map[string]*graphapi.SwitchDTO
	IsolationDeviceID map[string]*graphapi.SwitchDTO
	TrueDeviceID      map[string]*graphapi.SwitchDTO
	ControlDailDevID  map[string]struct{}
	MaxLOADShift      int
}

func NewFaultRecoveryContext() *FaultRecoveryContext {
	return &FaultRecoveryContext{
		StrAllDevJudge:    make(map[string]*graphapi.SwitchDTO),
		AllSwitchDTO:      make(map[string][]*graphapi.SwitchDTO),
		ParentMap:         make(map[string]*graphapi.SwitchDTO),
		IsolationDeviceID: make(map[string]*graphapi.SwitchDTO),
		ControlDailDevID:  make(map[string]struct{}),
		TrueDeviceID:      make(map[string]*graphapi.SwitchDTO),
	}
}
func (s *faultRecoveryStepService) DealFaultIsolation(
	ctx context.Context, faultAreaSwitches []*graphapi.SwitchDTO,
	idPropertyMap map[string]map[string]string, switchVOList *[]*api.SwitchVO,
	graphId string, faultId string, feederId string) error {

	redisClient := s.redisClientDB1

	frctx := &FaultRecoveryContext{
		StrAllDevJudge:    make(map[string]*graphapi.SwitchDTO),
		AllSwitchDTO:      make(map[string][]*graphapi.SwitchDTO),
		ParentMap:         make(map[string]*graphapi.SwitchDTO),
		IsolationDeviceID: make(map[string]*graphapi.SwitchDTO),
		TrueDeviceID:      make(map[string]*graphapi.SwitchDTO),
		ControlDailDevID:  make(map[string]struct{}),
	}

	// 1. 获取故障记录
	faultRecordTable := utils.GetSingleFaultRecordTable(ctx, faultId, redisClient)
	tripEquipId := faultRecordTable.TripEquipID

	// 2. 获取区域信息
	areaInfo, err := utils.GetFaultAreaInfo(ctx, faultId, redisClient)
	if err != nil {
		slog.ErrorContext(ctx, "获取故障区域信息失败", slog.Any("error", err))
	}

	// 3. 获取遥控失败设备集合
	redisKey := constant.FA_CONTROL_FAILDEV + faultId
	controlFailDevSet, err := redisClient.SMembers(ctx, redisKey).Result()
	if err != nil {
		slog.WarnContext(ctx, "获取遥控失败设备集合失败", slog.Any("error", err))
	}

	for _, id := range controlFailDevSet {
		frctx.ControlDailDevID[id] = struct{}{}
	}

	// 4. 获取馈线信息
	feeder, err := s.feederService.GetFeeder(feederId)
	if err != nil {
		slog.ErrorContext(ctx, "获取馈线信息失败", slog.Any("error", err))
	}

	// 5. 获取故障前合分状态，构建邻接表和父节点映射
	allDevOnOffListBefore, err := s.topoService.QueryRelatedOpenSwitchBySwitchId(feeder.MonitorGraph, tripEquipId)
	if err != nil {
		slog.ErrorContext(ctx, "获取故障前开关状态失败", slog.Any("error", err))
	}

	for _, list := range allDevOnOffListBefore {
		if len(list) < 2 {
			continue
		}
		for i := 0; i < len(list)-1; i++ {
			current := list[i]
			next := list[i+1]
			frctx.AllSwitchDTO[current.ID] = append(frctx.AllSwitchDTO[current.ID], next)
			frctx.ParentMap[next.ID] = current
			frctx.StrAllDevJudge[current.ID] = current
			frctx.StrAllDevJudge[next.ID] = next
		}
	}

	loadSideOperations := make([]*api.Operation, 0)
	fstDevSet := areaInfo["FstDev"]

	// 6. 查找实时电源点
	powerSet, err := s.topoService.QueryBusbarSectionPathBySwitchId(faultRecordTable.GraphID, tripEquipId)
	if err != nil {
		slog.ErrorContext(ctx, "查询电源点失败", slog.Any("error", err))
	}
	if len(powerSet) == 0 {
		slog.InfoContext(ctx, tripEquipId+"设备无实时电源点")
	}

	if len(powerSet) == 1 {
		for _, criDto := range fstDevSet {
			fstDev := criDto.ID
			isTrueProType := s.conBeforeBranchFaultSingle(ctx, fstDev, frctx)
			if isTrueProType && !criDto.IsOpen {
				frctx.IsolationDeviceID[fstDev] = criDto
			} else {
				powerID := s.judgeFaultEndEquipment(ctx, fstDev, frctx)
				if powerID != "" {
					frctx.IsolationDeviceID[powerID] = frctx.StrAllDevJudge[powerID]
				}
			}
		}
	}

	if len(powerSet) > 1 {
		slog.InfoContext(ctx, tripEquipId+"设备所在馈线存在合环运行")
	}

	// 7. 遍历 CriticalDev，处理非首端设备
	criticalDev := areaInfo["CriticalDev"]
	for _, switchDTO := range criticalDev {
		if utils.ContainsByFunc(fstDevSet, func(item *graphapi.SwitchDTO) bool {
			return item.ID == switchDTO.ID
		}) {
			continue
		}
		devId := switchDTO.ID
		isTrueProType := s.conBeforeBranchFaultSingle(ctx, devId, frctx)
		if isTrueProType && !switchDTO.IsOpen {
			if switchDTO.Type == constant.EQUIPMENT_BK {
				frctx.TrueDeviceID[devId] = switchDTO
			}
		} else {
			if _, ok := frctx.StrAllDevJudge[devId]; ok {
				for _, nowDto := range frctx.AllSwitchDTO[devId] {
					s.conAfterBranchFaultSingle(ctx, nowDto.ID, nowDto, frctx)
				}
			}
		}
	}

	// 8. 合并 TrueDeviceId，构造 SwitchVO 列表
	for k, v := range frctx.TrueDeviceID {
		frctx.IsolationDeviceID[k] = v
	}
	for _, switchDTO := range frctx.IsolationDeviceID {
		if !switchDTO.IsOpen {
			*switchVOList = append(*switchVOList, &api.SwitchVO{
				FaultID:       faultId,
				ProcessType:   enums.ProcessTypeEnum(enums.OperateAreaFaultIsolation),
				FeederID:      feederId,
				ControlResult: false,
				SwitchDTO:     switchDTO,
			})
		}
	}

	// 9. 生成隔离操作票
	maxIsolation, err := s.getNextOperationVersion(ctx, faultId, string(enums.OperateAreaFaultIsolation))
	if err != nil {
		slog.ErrorContext(ctx, "获取隔离操作版本号失败", slog.Any("error", err))
	}

	for _, switchVO := range *switchVOList {
		if switchVO.SwitchDTO.IsOpen {
			continue
		}
		switchInfo := idPropertyMap[switchVO.SwitchDTO.ID]
		if switchInfo == nil {
			continue
		}
		now := time.Now()
		loadSideOperations = append(loadSideOperations, &api.Operation{
			FaultID:          faultId,
			IntervalType:     enums.IntervalTypeLoadSide,
			OperateArea:      enums.OperateAreaFaultIsolation,
			FeederID:         feederId,
			OperateContent:   enums.OperateContentOpen,
			DeviceName:       switchInfo["name"],
			DeviceID:         switchInfo["id"],
			MainType:         switchInfo["type"],
			SubType:          switchInfo["PSRType"],
			OperationVersion: maxIsolation,
			OperateResult:    enums.OperateResultUnExecute,
			ProcessType:      enums.ProcessTypeFaultIsolation,
			BaseModel: api.BaseModel{
				CreateTime: now,
				CreateBy:   "System",
			},
		})
	}

	if len(loadSideOperations) > 0 {
		if err := s.operationRepo.SaveBatch(ctx, loadSideOperations); err != nil {
			slog.ErrorContext(ctx, "批量保存隔离操作票失败", slog.Any("error", err))
		}
	}

	// 10. 检查故障区域开关
	if len(faultAreaSwitches) == 0 {
		slog.ErrorContext(ctx, "开关数量为空,结束负荷转供流程")
		return fmt.Errorf("开关数量为空,结束负荷转供流程")
	}

	// 11. 负荷转供版本号与上下游处理
	maxLoadShift, err := s.getNextOperationVersion(ctx, faultId, "LOAD_SHIFT")
	if err != nil {
		slog.ErrorContext(ctx, "获取负荷转供版本号失败", slog.Any("error", err))
	}
	frctx.MaxLOADShift = maxLoadShift

	leftEndSwitches := make([]*graphapi.SwitchDTO, len(faultAreaSwitches))
	copy(leftEndSwitches, faultAreaSwitches)
	loadSideOperationsShift := make([]*api.Operation, 0)
	s.upStreamSwitchHandle(ctx, graphId, feederId, faultAreaSwitches, faultId, leftEndSwitches, loadSideOperationsShift, *switchVOList, areaInfo, frctx)
	s.downStreamSwitchHandle(ctx, graphId, faultId, feederId, *switchVOList, leftEndSwitches, loadSideOperationsShift, areaInfo, frctx)
	return nil
}

// getNextOperationVersion 查询并返回下一个操作版本号
func (s *faultRecoveryStepService) getNextOperationVersion(ctx context.Context, faultId string, processType string) (int, error) {
	if faultId == "" {
		slog.WarnContext(ctx, "getNextOperationVersion: faultId为空")
		return 1, nil
	}

	maxIsolation, err := s.operationRepo.GetMaxOperationVersion(ctx, faultId, processType)
	if err != nil {
		slog.ErrorContext(ctx, "获取操作版本号失败", slog.Any("error", err))
		return 1, err
	}

	// 3. 无数据时返回1
	if maxIsolation == 0 {
		slog.DebugContext(ctx, "getNextOperationVersion: 未查询到版本号，使用默认版本1",
			slog.String("faultId", faultId))
		return 1, nil
	}

	// 4. 版本号 +1 返回
	nextVersion := maxIsolation + 1
	slog.DebugContext(ctx, "获取下一个操作版本号成功",
		slog.String("faultId", faultId),
		slog.Int("currentMaxVersion", maxIsolation),
		slog.Int("nextVersion", nextVersion))

	return nextVersion, nil

}

// judgeFaultEndEquipment 递归向上游查找真正的故障末端设备
func (s *faultRecoveryStepService) judgeFaultEndEquipment(ctx context.Context, strEndDevId string, frctx *FaultRecoveryContext) string {
	switchDTO := frctx.StrAllDevJudge[strEndDevId]
	if switchDTO == nil || switchDTO.IsOpen {
		return ""
	}
	if switchDTO.Type == constant.EQUIPMENT_BK {
		if s.conBeforeBranchFaultSingle(ctx, switchDTO.ID, frctx) {
			return strEndDevId
		}
	}
	parent, ok := frctx.ParentMap[strEndDevId]
	if !ok || parent == nil {
		return ""
	}
	strBefDevID := parent.ID
	if strBefDevID != "" && strBefDevID != "nil" {
		return s.judgeFaultEndEquipment(ctx, strBefDevID, frctx)
	}
	return ""
}

// conBeforeBranchFaultSingle 判断设备是否满足隔离前置条件
// 返回 false 表示不满足隔离条件（非自动化、遥控失败、不在线、已挂牌等）
func (s *faultRecoveryStepService) conBeforeBranchFaultSingle(ctx context.Context, strEndDevId string, frctx *FaultRecoveryContext) bool {
	switchDTO := frctx.StrAllDevJudge[strEndDevId]
	if switchDTO == nil {
		return false
	}
	strDevType := switchDTO.Type
	//isonsw := false

	// 仅对断路器进行自动化/在线/挂牌校验
	if strDevType != constant.EQUIPMENT_BK {
		return true
	}

	// 1. 获取设备信息，校验是否自动化
	device, err := s.equipmentService.ListVo(strEndDevId)
	if err != nil {
		slog.WarnContext(ctx, "获取设备信息失败",
			slog.String("deviceId", strEndDevId),
			slog.Any("error", err))
		return false
	}
	parentMrid := device.ParentMrid
	if parentMrid == "" {
		slog.InfoContext(ctx, "开关设备"+switchDTO.Name+"非自动化，不进行隔离")
		return false
	}

	// 2. 校验是否遥控失败设备
	boolResult := true
	if _, ok := frctx.ControlDailDevID[switchDTO.ID]; ok {
		slog.InfoContext(ctx, "开关设备"+switchDTO.Name+"遥控失败设备，不进行隔离")
		boolResult = false
	}

	// 3. 校验终端是否在线（Redis Key: iot:device:active:{parentId}）
	redisClientDB1 := s.redisClientDB1
	termMrid := constant.FA_TERMINAL_ACTIVE + parentMrid
	exists, err := redisClientDB1.Exists(ctx, termMrid).Result()
	if err != nil || exists == 0 {
		slog.InfoContext(ctx, "开关设备"+switchDTO.Name+parentMrid+"终端不在线，不进行区间判定")
		return false
	}
	value, err := redisClientDB1.Get(ctx, termMrid).Result()
	if err != nil || value == "0" {
		slog.InfoContext(ctx, "开关设备"+switchDTO.Name+parentMrid+"终端不在线，不进行隔离")
		return false
	}

	// 4. 校验设备挂牌状态
	//if !isconsw {
	//	endDevTagInfo, err := s.tagService.QueryTagsByDeviceID(ctx, strEndDevId)
	//	if err != nil {
	//		slog.WarnContext(ctx, "查询设备挂牌信息失败",
	//			slog.String("deviceId", strEndDevId),
	//			slog.Any("error", err))
	//	}
	//	for _, tagDTO := range endDevTagInfo {
	//		if containsString(tagList, tagDTO.TagName) {
	//			slog.InfoContext(ctx, switchDTO.Name+"不进行隔离"+tagDTO.TagName)
	//			return false
	//		}
	//	}
	//}

	return boolResult

}

// conAfterBranchFaultSingle 递归遍历下游分支，记录真实故障设备
func (s *faultRecoveryStepService) conAfterBranchFaultSingle(ctx context.Context, nowDevId string,
	switchDTO *graphapi.SwitchDTO, frctx *FaultRecoveryContext) bool {
	nowDto := frctx.StrAllDevJudge[nowDevId]
	if nowDto == nil || nowDto.IsOpen {
		return false
	}
	if nowDto.Type == constant.EQUIPMENT_BK {
		if s.conBeforeBranchFaultSingle(ctx, nowDevId, frctx) {
			frctx.TrueDeviceID[nowDevId] = switchDTO
			return false
		}
	}
	for _, nextDto := range frctx.AllSwitchDTO[nowDevId] {
		if nextDto.ID != "" {
			if s.conAfterBranchFaultSingle(ctx, nextDto.ID, nextDto, frctx) {
				return true
			}
		}
	}
	return false
}

func containsString(slice []string, target string) bool {
	for _, s := range slice {
		if s == target {
			return true
		}
	}
	return false
}

// upStreamSwitchHandle 处理上游恢复：搜索上游已打开的开关，生成合闸操作票
func (s *faultRecoveryStepService) upStreamSwitchHandle(ctx context.Context, graphId string, feederId string,
	faultAreaSwitchSet []*graphapi.SwitchDTO, faultId string, leftEndSwitches []*graphapi.SwitchDTO, loadSideOperations []*api.Operation,
	switchVOList []*api.SwitchVO, AreaInfo map[string][]*graphapi.SwitchDTO, context *FaultRecoveryContext,
) {
	if len(faultAreaSwitchSet) == 0 {
		slog.WarnContext(ctx, "faultAreaSwitches 为空，无法处理上游恢复")
		return
	}

	faultStartSwitch := faultAreaSwitchSet[0]
	slog.InfoContext(ctx, "start 开关的PointId", slog.String("pointId", faultStartSwitch.PointID))

	upstreamOpenSwitches, err := s.topoService.SearchFaultUpstreamOpenSwitchById(graphId, faultStartSwitch.ID)
	if err != nil {
		slog.WarnContext(ctx, "查询上游打开开关失败",
			slog.String("deviceId", faultStartSwitch.ID),
			slog.Any("error", err))
		return
	}
	slog.InfoContext(ctx, "上游打开的开关", slog.Any("switches", upstreamOpenSwitches))

	// FstDto 目前在这段逻辑中未实际使用（被注释掉了），保留取值以备扩展
	_ = AreaInfo["FstDev"]

	// 去除 start 开关
	upstreamOpenSwitches = filterSwitches(upstreamOpenSwitches, func(item *graphapi.SwitchDTO) bool {
		return item.ID != faultStartSwitch.ID
	})

	// 去除已在隔离列表中的开关
	upstreamOpenSwitches = filterSwitches(upstreamOpenSwitches, func(item *graphapi.SwitchDTO) bool {
		_, exists := context.IsolationDeviceID[item.ID]
		return !exists
	})

	slog.InfoContext(ctx, "剩下的开关", slog.Any("switches", upstreamOpenSwitches))

	if len(upstreamOpenSwitches) == 0 {
		slog.WarnContext(ctx, "上游无开闸开关, 无上游恢复方案")
	} else {
		// 合闸开关，恢复上游供电
		names := make([]string, 0, len(upstreamOpenSwitches))
		for _, sw := range upstreamOpenSwitches {
			names = append(names, sw.Name)
		}
		openUpstreamNames := strings.Join(names, ", ")
		slog.InfoContext(ctx, "合闸开关恢复故障上游供电", slog.String("switches", openUpstreamNames))

		for _, switchDTO := range upstreamOpenSwitches {
			switchVO := &api.SwitchVO{
				SwitchDTO:     switchDTO,
				FaultID:       faultId,
				FeederID:      feederId,
				ControlResult: false,
				ProcessType:   enums.ProcessTypeLoadShift,
			}
			switchVOList = append(switchVOList, switchVO)
		}

		operations := make([]*api.Operation, 0, len(upstreamOpenSwitches))
		for _, device := range upstreamOpenSwitches {
			operations = append(operations, &api.Operation{
				IntervalType:     enums.IntervalTypePowerSide,
				FaultID:          faultId,
				OperateArea:      enums.OperateAreaFaultUpstream,
				FeederID:         feederId,
				OperateContent:   enums.OperateContentClose,
				DeviceName:       device.Name,
				DeviceID:         device.ID,
				MainType:         device.Type,
				OperationVersion: context.MaxLOADShift,
				SubType:          device.PsrTypeID,
				OperateResult:    enums.OperateResultUnExecute,
				ProcessType:      enums.ProcessTypeLoadShift,
				BaseModel: api.BaseModel{
					CreateTime: time.Now(),
					CreateBy:   "System",
				},
			})
		}

		if err := s.operationRepo.SaveBatch(ctx, operations); err != nil {
			slog.ErrorContext(ctx, "保存上游恢复操作票失败", slog.Any("error", err))
		} else {
			loadSideOperations = append(loadSideOperations, operations...)
		}
	}

	// 从 leftEndSwitches 中移除 start 开关
	leftEndSwitches = filterSwitches(leftEndSwitches, func(item *graphapi.SwitchDTO) bool {
		return item.ID != faultStartSwitch.ID
	})
	slog.InfoContext(ctx, "获取下游的开关", slog.Any("switches", leftEndSwitches))
}

// downStreamSwitchHandle 处理下游恢复：检查下游联络开关并生成合闸操作票
// 返回 true 表示处理成功（包括无下游方案也视为成功，除非 check 失败）
func (s *faultRecoveryStepService) downStreamSwitchHandle(ctx context.Context, graphId string, faultId string, feederId string,
	switchVOList []*api.SwitchVO, leftEndSwitches []*graphapi.SwitchDTO, loadSideOperations []*api.Operation,
	areaInfo map[string][]*graphapi.SwitchDTO, context *FaultRecoveryContext,
) bool {
	// 0、检查下游开关
	_ = areaInfo["CriticalDev"]

	downLinkSwitches, ok := s.downStreamSwitchCheck(ctx, graphId, leftEndSwitches, context)
	if !ok {
		return false
	}

	// 1、开启下游开关的联络开关
	downOneLinkSwitches := make([]*graphapi.SwitchDTO, 0, len(downLinkSwitches))
	for _, downLinkSwitch := range downLinkSwitches {
		if len(downLinkSwitch) == 0 {
			slog.WarnContext(ctx, "馈线末梢故障, 无当前开关下游恢复方案")
			continue
		}

		// 使用第一个联络开关合闸
		downLinkSwitchItem := downLinkSwitch[0]
		switchVO := &api.SwitchVO{
			SwitchDTO:     downLinkSwitchItem,
			FaultID:       faultId,
			FeederID:      feederId,
			ControlResult: false,
			ProcessType:   enums.ProcessTypeLoadShift,
		}
		switchVOList = append(switchVOList, switchVO)
		downOneLinkSwitches = append(downOneLinkSwitches, downLinkSwitchItem)
	}

	operations := make([]*api.Operation, 0, len(downOneLinkSwitches))
	for _, device := range downOneLinkSwitches {
		operations = append(operations, &api.Operation{
			IntervalType:     enums.IntervalTypeLoadSide,
			FaultID:          faultId,
			OperateArea:      enums.OperateAreaFaultDownstream,
			FeederID:         feederId,
			OperateContent:   enums.OperateContentClose,
			DeviceName:       device.Name,
			DeviceID:         device.ID,
			MainType:         device.Type,
			SubType:          device.PsrTypeID,
			OperationVersion: context.MaxLOADShift,
			OperateResult:    enums.OperateResultUnExecute,
			ProcessType:      enums.ProcessTypeLoadShift,
			BaseModel: api.BaseModel{
				CreateTime: time.Now(),
				CreateBy:   "System",
			},
		})
	}

	if err := s.operationRepo.SaveBatch(ctx, operations); err != nil {
		slog.ErrorContext(ctx, "保存下游恢复操作票失败", slog.Any("error", err))
	} else {
		loadSideOperations = append(loadSideOperations, operations...)
	}

	names := make([]string, 0, len(downOneLinkSwitches))
	for _, sw := range downOneLinkSwitches {
		names = append(names, sw.Name)
	}
	linkGateString := strings.Join(names, ",")
	slog.InfoContext(ctx, "合闸联络开关恢复故障下游供电", slog.String("switches", linkGateString))

	return true
}

// downStreamSwitchCheck 检查下游开关的联络开关，返回二维切片（每个下游开关对应一组联络开关）
func (s *faultRecoveryStepService) downStreamSwitchCheck(ctx context.Context, graphId string,
	leftEndSwitchSet []*graphapi.SwitchDTO, context *FaultRecoveryContext) ([][]*graphapi.SwitchDTO, bool) {
	if len(leftEndSwitchSet) == 0 {
		slog.InfoContext(ctx, "下游的开关 为空，负荷转供流程结束")
		return nil, false
	}
	if len(context.IsolationDeviceID) == 0 {
		slog.InfoContext(ctx, "下游的隔离开关为空，负荷转供流程结束")
		return nil, false
	}

	downLinkSwitches := make([][]*graphapi.SwitchDTO, 0, len(leftEndSwitchSet))
	for _, switchDTO := range leftEndSwitchSet {
		// 查询当前开关的下游联络开关集合
		downLinkSwitch, err := s.topoService.SearchFaultDownstreamLinkSwitchById(graphId, switchDTO.ID)
		if err != nil {
			slog.WarnContext(ctx, "查询下游联络开关失败",
				slog.String("deviceId", switchDTO.ID),
				slog.Any("error", err))
			continue
		}

		// 去除开关自身
		downLinkSwitch = filterSwitches(downLinkSwitch, func(item *graphapi.SwitchDTO) bool {
			return item.ID != switchDTO.ID
		})

		if _, isIsolated := context.IsolationDeviceID[switchDTO.ID]; !isIsolated {
			downLinkSwitch = nil
		}

		downLinkSwitches = append(downLinkSwitches, downLinkSwitch)
		slog.InfoContext(ctx, "下游的联络开关", slog.Any("downLinkSwitches", downLinkSwitches))
	}

	if len(downLinkSwitches) == 0 {
		slog.InfoContext(ctx, "下游的联络开关 为空，负荷转供流程结束")
		return downLinkSwitches, false
	}
	return downLinkSwitches, true
}

// filterSwitches 辅助函数：按条件过滤开关列表
func filterSwitches(source []*graphapi.SwitchDTO, keep func(*graphapi.SwitchDTO) bool) []*graphapi.SwitchDTO {
	result := make([]*graphapi.SwitchDTO, 0, len(source))
	for _, s := range source {
		if keep(s) {
			result = append(result, s)
		}
	}
	return result
}
