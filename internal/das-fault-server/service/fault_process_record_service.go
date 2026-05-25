package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/das-go/internal/das-fault-server/constant"
	"git.utapp.cn/das-go/internal/das-fault-server/enums"
	"git.utapp.cn/das-go/internal/das-fault-server/store"
	"git.utapp.cn/das-go/internal/das-fault-server/utils"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/json"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"github.com/bytedance/gopkg/util/logger"
	"go.uber.org/zap"
)

/**
 * @author wangshuo1
 * @time 2026/5/21 11:55
 * @desc 故障记录处理业务实现类
 * @version 1.0
 */

// FaultProcessRecordService 故障记录处理业务接口
type FaultProcessRecordService interface {
	QueryFaultStageRecord(ctx context.Context, faultId string) (*api.FaultMonitorRespDTO, error)
	LoadTransferAnalysis(ctx context.Context, faultId string) ([]*api.LoadTransferAnalysisDTO, error)
	GetOperationTicketSequence(ctx context.Context, faultId string) ([]*api.Operation, error)
}

// faultProcessRecordService 业务实现
type faultProcessRecordService struct {
	faultRecoveryRecordRepo store.FaultRecoveryRecordRepository
	operationRepo           store.OperationRepository
	redisClient             *redis.Redis
}

func newFaultProcessRecordService(
	faultRecoveryRecordRepo store.FaultRecoveryRecordRepository,
	operationRepo store.OperationRepository,
	redisClient *redis.Redis) *faultProcessRecordService {

	return &faultProcessRecordService{
		faultRecoveryRecordRepo: faultRecoveryRecordRepo,
		operationRepo:           operationRepo,
		redisClient:             redisClient,
	}
}

//func (s *faultProcessRecordService) redisDB(dbName string) (*redis.Redis, error) {
//	redisMgr := datasource.GetRedisManager()
//	if redisMgr == nil {
//		logger.Error("Redis管理器实例为空")
//		return nil, fmt.Errorf("redis管理器实例为空")
//	}
//	redisDatabase, err := redisMgr.GetClient(dbName)
//	if err != nil {
//		return nil, err
//	}
//	return redisDatabase, nil
//}

// QueryFaultStageRecord 查询故障阶段记录
func (s *faultProcessRecordService) QueryFaultStageRecord(ctx context.Context, faultId string) (*api.FaultMonitorRespDTO, error) {
	if strings.TrimSpace(faultId) == "" {
		return nil, fmt.Errorf("faultId为空")
	}

	// 1. 获取故障记录
	faultRecoveryRecord, err := s.faultRecoveryRecordRepo.GetFaultRecoveryRecordByFaultId(ctx, faultId)
	if err != nil {
		return nil, fmt.Errorf("查询故障记录失败: %w", err)
	}

	// 2. 获取操作票
	operations, err := s.operationRepo.GetOperationListByFaultId(ctx, faultId)
	if err != nil {
		return nil, fmt.Errorf("查询操作票失败: %w", err)
	}

	redisDatabase, err := utils.RedisDB("DB1")
	if err != nil {
		return nil, fmt.Errorf("获取Redis DB1实例失败: %w", err)
	}
	redisClient := redisDatabase.Client

	// 3. 获取故障记录redis数据
	faultRecordTable := utils.GetSingleFaultRecordTable(ctx, faultId, redisClient)

	// 4. 故障阶段集合
	faultStage := make(map[string]struct{})

	// ====================== 故障发生 ======================
	keyOccur := fmt.Sprintf("%s:%s", constant.FA_PRO_OCCURE, faultId)
	dataOccur, _ := redisClient.Get(ctx, keyOccur).Result()
	var faultOccur *api.ItemDTO
	if dataOccur != "" {
		faultStage[constant.FAULTOCCURE] = struct{}{}
	}
	dataOccur = strings.Trim(dataOccur, `"`)
	faultOccur = &api.ItemDTO{
		Time:          utils.TimeToStringWithMS(faultRecoveryRecord.CreateTime),
		Id:            faultRecoveryRecord.FeederId,
		Desc:          dataOccur,
		OperateResult: enums.OperateResultExecuted,
	}

	// ====================== 故障判定 ======================
	keyJudge := fmt.Sprintf("%s:%s", constant.FA_PRO_JUDGE, faultId)
	dataJudge, _ := redisClient.Get(ctx, keyJudge).Result()
	var faultJudge *api.ItemDTO
	if dataJudge != "" {
		faultStage = make(map[string]struct{})
		faultStage[constant.FAULTJUDGE] = struct{}{}
	}
	dataJudge = strings.Trim(dataJudge, `"`)
	faultJudge = &api.ItemDTO{
		Time:          utils.TimeToStringWithMS(faultRecoveryRecord.CreateTime),
		Id:            faultRecoveryRecord.FeederId,
		Desc:          dataJudge,
		OperateResult: enums.OperateResultExecuted,
	}

	// ====================== 故障隔离 ======================
	var faultIsolationOperations []*api.Operation
	for _, op := range operations {
		if op.ProcessType == enums.ProcessTypeFaultIsolation &&
			(op.OperateResult != enums.OperateResultUnExecute || op.BlockSchemeSelected == 1) {
			faultIsolationOperations = append(faultIsolationOperations, op)
		}
	}

	shouldWriteIsolation := len(faultIsolationOperations) > 0
	shouldWriteIsolationDesc := "无隔离开关条件"

	if shouldWriteIsolation {
		shouldWriteIsolationDesc = "完成故障区间隔离"
		faultStage = make(map[string]struct{})
		faultStage[constant.DOINSULATE] = struct{}{}
	}

	isolation := &api.ItemDTO{
		Desc:          shouldWriteIsolationDesc,
		Id:            faultRecoveryRecord.FeederId,
		OperateResult: ProcessOperationResult(faultIsolationOperations),
		Time:          ProcessOperationTime(faultIsolationOperations),
	}

	// 子节点
	var isoChildren []*api.ItemDTO
	for _, o := range faultIsolationOperations {
		isFail := o.OperateResult == enums.OperateResultExecuteFail
		desc := fmt.Sprintf("%s %s 分闸", utils.TimeToStringWithMS(o.UpdateTime), o.DeviceName)
		if isFail {
			desc = fmt.Sprintf("%s %s 分闸遥控失败", utils.TimeToStringWithMS(o.UpdateTime), o.DeviceName)
		}
		isoChildren = append(isoChildren, &api.ItemDTO{
			Id:            o.DeviceId,
			Desc:          desc,
			Status:        o.OperateContent.Value(),
			Time:          utils.TimeToStringWithMS(o.UpdateTime),
			OperateResult: o.OperateResult,
		})
	}
	isolation.Children = isoChildren

	// ====================== 负荷转供 ======================
	var loadShiftOperations []*api.Operation
	for _, op := range operations {
		if op.ProcessType == enums.ProcessTypeLoadShift && // LOAD_SHIFT
			(op.OperateResult != enums.OperateResultUnExecute || op.BlockSchemeSelected == 1) {
			loadShiftOperations = append(loadShiftOperations, op)
		}
	}

	// 上游 / 下游
	var faultUpstreamOperations []*api.Operation
	var faultDownstreamOperations []*api.Operation
	for _, op := range loadShiftOperations {
		if op.OperateArea == enums.OperateAreaFaultUpstream { // FAULT_UPSTREAM
			faultUpstreamOperations = append(faultUpstreamOperations, op)
		} else if op.OperateArea == enums.OperateAreaFaultDownstream { // FAULT_DOWNSTREAM
			faultDownstreamOperations = append(faultDownstreamOperations, op)
		}
	}

	shouldWriteLoadShift := len(faultUpstreamOperations) > 0 || len(faultDownstreamOperations) > 0

	shouldWriteLoadShiftDesc := "无转供路径"
	if shouldWriteLoadShift {
		shouldWriteLoadShiftDesc = "完成负荷转供"
	}

	if len(faultUpstreamOperations) > 0 {
		faultStage = make(map[string]struct{})
		faultStage[constant.UPRECOVER] = struct{}{}
	}
	if len(faultDownstreamOperations) > 0 {
		faultStage = make(map[string]struct{})
		faultStage[constant.DOWNRECOVER] = struct{}{}
	}

	loadShift := &api.ItemDTO{
		Desc:          shouldWriteLoadShiftDesc,
		OperateResult: ProcessOperationResult(loadShiftOperations),
		Time:          ProcessOperationTime(loadShiftOperations),
	}

	// 拼接上游 + 下游
	var loadChildren []*api.ItemDTO
	if len(faultUpstreamOperations) > 0 {
		upItem := &api.ItemDTO{
			Desc:          "完成故障上游复电",
			OperateResult: ProcessOperationResult(faultUpstreamOperations),
			Time:          ProcessOperationTime(faultUpstreamOperations),
		}
		var upChildren []*api.ItemDTO
		for _, o := range faultUpstreamOperations {
			upChildren = append(upChildren, &api.ItemDTO{
				Id:            o.DeviceId,
				Desc:          fmt.Sprintf("%s %s 合闸", utils.TimeToStringWithMS(o.UpdateTime), o.DeviceName),
				Status:        o.OperateContent.Value(),
				Time:          utils.TimeToStringWithMS(o.UpdateTime),
				OperateResult: o.OperateResult,
			})
		}
		upItem.Children = upChildren
		loadChildren = append(loadChildren, upItem)
	}
	if len(faultDownstreamOperations) > 0 {
		downItem := &api.ItemDTO{
			Desc:          "完成故障下游复电",
			OperateResult: ProcessOperationResult(faultDownstreamOperations),
			Time:          ProcessOperationTime(faultDownstreamOperations),
		}
		var downChildren []*api.ItemDTO
		for _, o := range faultDownstreamOperations {
			downChildren = append(downChildren, &api.ItemDTO{
				Id:            o.DeviceId,
				Desc:          fmt.Sprintf("%s %s 合闸", utils.TimeToStringWithMS(o.UpdateTime), o.DeviceName),
				Status:        o.OperateContent.Value(),
				Time:          utils.TimeToStringWithMS(o.UpdateTime),
				OperateResult: o.OperateResult,
			})
		}
		downItem.Children = downChildren
		loadChildren = append(loadChildren, downItem)
	}
	loadShift.Children = loadChildren

	// ====================== 故障恢复 ======================
	var faultRecoveryOperations []*api.Operation
	for _, op := range operations {
		if op.ProcessType == enums.ProcessTypeFaultRecovery { // FAULT_RECOVERY
			faultRecoveryOperations = append(faultRecoveryOperations, op)
		}
	}
	if len(faultRecoveryOperations) > 0 {
		faultStage = make(map[string]struct{})
		faultStage[constant.ZIYUEND] = struct{}{}
	}

	faultRecovery := &api.ItemDTO{
		Desc:          "完成故障恢复",
		OperateResult: ProcessOperationResult(faultRecoveryOperations),
		Time:          ProcessOperationTime(faultRecoveryOperations),
	}
	var recoveryChildren []*api.ItemDTO
	for _, o := range faultRecoveryOperations {
		recoveryChildren = append(recoveryChildren, &api.ItemDTO{
			Id:            o.DeviceId,
			Desc:          fmt.Sprintf("%s %s %s", utils.TimeToStringWithMS(o.UpdateTime), o.OperateContent.Desc(), o.DeviceName),
			OperateResult: o.OperateResult,
			Time:          utils.TimeToStringWithMS(o.UpdateTime),
		})
	}
	faultRecovery.Children = recoveryChildren

	// ====================== 处理进行中的操作 ======================
	// 上游隔离
	var upIsolateOperations []*api.Operation
	for _, o := range operations {
		if o.OperateArea == enums.OperateAreaFaultUpIsolation { // UP_ISOLATION
			upIsolateOperations = append(upIsolateOperations, o)
		}
	}
	for _, o := range upIsolateOperations {
		if o.OperateResult == enums.OperateResultUnExecute || o.OperateResult == enums.OperateResultExecuting { // UN_EXECUTE / EXECUTING
			faultStage[constant.UPINSULATE] = struct{}{}
		}
	}

	// 下游隔离
	var downIsolateOperations []*api.Operation
	for _, o := range operations {
		if o.OperateArea == enums.OperateAreaFaultDownIsolation { // DOWN_ISOLATION
			downIsolateOperations = append(downIsolateOperations, o)
		}
	}
	for _, o := range downIsolateOperations {
		if o.OperateResult == enums.OperateResultUnExecute || o.OperateResult == enums.OperateResultExecuting { // UN_EXECUTE / EXECUTING
			faultStage[constant.DOINSULATE] = struct{}{}
		}
	}

	// 故障解除标识
	if faultRecordTable != nil && faultRecordTable.FareMoveArea == "1" {
		faultStage[constant.FAULTRELEASE] = struct{}{}
	}

	// 转成数组返回
	var stageList []string
	for k := range faultStage {
		stageList = append(stageList, k)
	}

	// ====================== 返回 ======================
	return &api.FaultMonitorRespDTO{
		FaultOverview: dataOccur,
		FaultStage:    stageList,
		FaultOccur:    faultOccur,
		FaultJudge:    faultJudge,
		Isolation:     isolation,
		LoadShift:     loadShift,
		FaultRecovery: faultRecovery,
	}, nil
}

// LoadTransferAnalysis 转供方案分析
func (s *faultProcessRecordService) LoadTransferAnalysis(ctx context.Context, faultId string) ([]*api.LoadTransferAnalysisDTO, error) {
	if strings.TrimSpace(faultId) == "" {
		return nil, errors.New("faultId为空")

	}

	redisDatabase, err := utils.RedisDB("DB1")
	if err != nil {
		return nil, fmt.Errorf("获取Redis DB1实例失败: %w", err)
	}
	redisClient := redisDatabase.Client

	schemeKey := fmt.Sprintf("%s:%s", constant.FA_LOAD_TRANSFER_SCHEME, faultId)
	transferSchemeKeys, _ := redisClient.SMembers(ctx, schemeKey).Result()

	var schemeList []*api.LoadTransferAnalysisDTO
	if len(transferSchemeKeys) == 0 {
		logger.Infof("未找到转供方案，faultId: %s", faultId)
		return schemeList, nil
	}

	for _, schemeKey := range transferSchemeKeys {
		valStr, err := redisClient.Get(ctx, schemeKey).Result()
		if err != nil {
			logger.Error("获取Redis数据失败", zap.Error(err))
			continue
		}

		var dto *api.LoadTransferAnalysisDTO
		if err := json.Unmarshal([]byte(valStr), &dto); err != nil {
			logger.Error("解析json数据失败", zap.Error(err))
			continue
		}
		schemeList = append(schemeList, dto)
	}

	return schemeList, nil
}

func (s *faultProcessRecordService) GetOperationTicketSequence(ctx context.Context, faultId string) ([]*api.Operation, error) {

	if strings.TrimSpace(faultId) == "" {
		return nil, errors.New("faultId为空")
	}

	// 查询操作票
	operationList, err := s.operationRepo.GetOperationListByFaultId(ctx, faultId)
	if err != nil {
		return nil, fmt.Errorf("查询操作票失败: %w", err)
	}

	// 3. 按执行状态分组
	groupedByResult := make(map[enums.OperateResultEnum][]*api.Operation)
	for _, op := range operationList {
		groupedByResult[op.OperateResult] = append(groupedByResult[op.OperateResult], op)
	}
	result := make([]*api.Operation, 0, len(operationList))

	// 1. 已执行的（按transferBlockNo、blockOperationSeq排序）
	executedList := groupedByResult[enums.OperateResultExecuted]
	result = append(result, sortByTransferBlockNoAndSeq(executedList)...)

	// 2. 执行失败的（按transferBlockNo、blockOperationSeq排序）
	failedList := groupedByResult[enums.OperateResultExecuteFail]
	result = append(result, sortByTransferBlockNoAndSeq(failedList)...)

	// 3. 执行中的（按transferBlockNo、blockOperationSeq排序）
	executingList := groupedByResult[enums.OperateResultExecuting]
	result = append(result, sortByTransferBlockNoAndSeq(executingList)...)

	// 4. 未执行的（按transferBlockNo、blockOperationSeq排序，分前合后）
	unExecuteList := groupedByResult[enums.OperateResultUnExecute]
	result = append(result, sortByOpenThenCloseWithTransferBlockNo(unExecuteList)...)

	logger.Infof("获取到已选择操作票数量: %d, 已执行: %d, 执行失败: %d, 执行中: %d, 未执行: %d",
		len(operationList), len(executedList), len(failedList), len(executingList), len(unExecuteList))

	return result, nil
}

// ProcessOperationResult 工具类方法：处理操作结果
func ProcessOperationResult(operationsList []*api.Operation) enums.OperateResultEnum {
	// 遍历：只要有执行中/失败，直接返回
	for _, operation := range operationsList {
		if operation.OperateResult == enums.OperateResultExecuting {
			return enums.OperateResultExecuting
		}
		if operation.OperateResult == enums.OperateResultExecuteFail {
			return enums.OperateResultExecuteFail
		}
	}

	// 全部执行成功 → 返回成功；否则 → 未执行
	allExecuted := true
	for _, o := range operationsList {
		if o.OperateResult != enums.OperateResultExecuted {
			allExecuted = false
			break
		}
	}

	if allExecuted {
		return enums.OperateResultExecuted
	}
	return enums.OperateResultUnExecute
}

// ProcessOperationTime 处理操作时间
func ProcessOperationTime(operationsList []*api.Operation) string {
	var ans *time.Time // 时间变量，初始 nil

	for _, operation := range operationsList {
		updateTime := operation.UpdateTime // 操作时间

		// 只要不是“未执行”，就更新时间
		if operation.OperateResult != enums.OperateResultUnExecute {
			ans = &updateTime
		}
	}

	// 空就返回 ""，否则转字符串
	if ans == nil {
		return ""
	}
	return ans.Format("2006-01-02 15:04:05.000")
}

// 按 transferBlockNo 升序，再按 blockOperationSeq 升序
func sortByTransferBlockNoAndSeq(list []*api.Operation) []*api.Operation {
	sort.Slice(list, func(i, j int) bool {
		if list[i].TransferBlockNo != list[j].TransferBlockNo {
			return list[i].TransferBlockNo < list[j].TransferBlockNo
		}
		return list[i].BlockOperationSeq < list[j].BlockOperationSeq
	})
	return list
}
func sortByOpenThenCloseWithTransferBlockNo(list []*api.Operation) []*api.Operation {
	sort.Slice(list, func(i, j int) bool {
		if list[i].TransferBlockNo != list[j].TransferBlockNo {
			return list[i].TransferBlockNo < list[j].TransferBlockNo
		}
		return list[i].BlockOperationSeq < list[j].BlockOperationSeq
	})
	return list
}
