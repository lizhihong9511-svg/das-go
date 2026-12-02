package service

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/das-go/internal/das-fault-server/constant"
	"git.utapp.cn/das-go/internal/das-fault-server/enums"
	"git.utapp.cn/das-go/internal/das-fault-server/store"
	"git.utapp.cn/das-go/internal/das-fault-server/utils"
	graphapi "git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/json"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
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
	LoadTransfer(ctx context.Context, faultId string) error
	GetOperationTicketSequence(ctx context.Context, faultId string) ([]*api.OperationTicketSequenceVO, error)
	ConfirmScheme(ctx context.Context, list []api.LoadTransferAnalysisDTO) (*bool, error)
	ExecuteSchemeOne(ctx context.Context, operation api.Operation) (*bool, error)
	ExecuteScheme(ctx context.Context, faultId string, executeMethod int) (*bool, error)
	ReleaseFaultInterval(ctx context.Context, faultId string) error
	FaultIsolation2(ctx context.Context, faultId string) error
	FaultIsolation(ctx context.Context, faultId string) error
	FaultRecovery(ctx context.Context, faultId string) error
}

// faultProcessRecordService 业务实现
type faultProcessRecordService struct {
	faultRecoveryStepService   FaultRecoveryStepService
	faultProcessService        FaultProcessService
	faultLineConfigService     FaultLineConfigService
	faultSectionJudgeService   FaultSectionJudgeService
	faultRecoveryRecordService FaultRecoveryRecordService
	faLoadTransferService      FaLoadTransferService
	faBasicFunction            *FaBasicFunction
	faultRecoveryRecordRepo    store.FaultRecoveryRecordRepository
	operationRepo              store.OperationRepository
	topoService                httpclient.TopoAnalysisService
	redisClientDB0             *redis.Client
	redisClientDB1             *redis.Client
}

func newFaultProcessRecordService(
	faultRecoveryStepService FaultRecoveryStepService,
	faultProcessService FaultProcessService,
	faultLineConfigService FaultLineConfigService,
	faultSectionJudgeService FaultSectionJudgeService,
	faultRecoveryRecordService FaultRecoveryRecordService,
	faLoadTransferService FaLoadTransferService,
	faBasicFunction *FaBasicFunction,
	faultRecoveryRecordRepo store.FaultRecoveryRecordRepository,
	operationRepo store.OperationRepository,
	topoService httpclient.TopoAnalysisService) (*faultProcessRecordService, error) {

	redisDB0, err := utils.RedisDB("DB0")
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "init redis db0 failed: %v", err)
	}

	redisDB1, err := utils.RedisDB("DB1")
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "init redis db1 failed: %v", err)
	}
	return &faultProcessRecordService{
		faultRecoveryStepService:   faultRecoveryStepService,
		faultProcessService:        faultProcessService,
		faultLineConfigService:     faultLineConfigService,
		faultSectionJudgeService:   faultSectionJudgeService,
		faultRecoveryRecordService: faultRecoveryRecordService,
		faLoadTransferService:      faLoadTransferService,
		faBasicFunction:            faBasicFunction,
		faultRecoveryRecordRepo:    faultRecoveryRecordRepo,
		operationRepo:              operationRepo,
		topoService:                topoService,
		redisClientDB0:             redisDB0,
		redisClientDB1:             redisDB1,
	}, nil
}

// QueryFaultStageRecord 查询故障阶段记录
func (s *faultProcessRecordService) QueryFaultStageRecord(ctx context.Context, faultId string) (*api.FaultMonitorRespDTO, error) {
	if strings.TrimSpace(faultId) == "" {
		log.Error("faultId为空")
		return nil, errors.WithCode(code.ErrBusinessCode, "faultId为空")
	}

	// 1. 获取故障记录
	faultRecoveryRecord, err := s.faultRecoveryRecordRepo.GetFaultRecoveryRecordByFaultId(ctx, faultId)
	if err != nil {
		// 记录不存在时返回明确的业务异常提示
		if errors.Is(gorm.ErrRecordNotFound, err) {
			log.Info(fmt.Sprintf("找不到故障记录，对应的故障id为：%s", faultId))
			return nil, errors.WithCode(code.ErrBusinessCode, "找不到故障记录，对应的故障id为：%s", faultId)
		}
		log.Error("查询故障记录失败", zap.Error(err))
		return nil, errors.WithCode(code.ErrBusinessCode, "查询故障记录失败: %v", err)
	}

	// 2. 获取操作票
	operations, err := s.operationRepo.GetOperationListByFaultId(ctx, faultId)
	if err != nil {
		log.Error("查询操作票失败", zap.Error(err))
		return nil, errors.WithCode(code.ErrBusinessCode, "查询操作票失败: %v", err)
	}

	redisClient := s.redisClientDB1
	// 3. 获取故障记录redis数据
	faultRecordTable, _ := s.faBasicFunction.GetSingleFaultRecordTable(faultId)

	// 4. 故障阶段集合
	faultStage := make(map[string]struct{})

	// ====================== 故障发生 ======================
	keyOccur := fmt.Sprintf("%s:%s", constant.FA_PRO_OCCURE, faultId)
	dataOccur, _ := redisClient.Get(ctx, keyOccur).Result()
	var faultOccur *api.FaultMonitorItemDTO
	if dataOccur != "" {
		faultStage[constant.FAULTOCCURE] = struct{}{}
	}

	faultOccur = &api.FaultMonitorItemDTO{
		Time:          utils.TimeToStringWithMS(faultRecoveryRecord.CreateTime),
		ID:            faultRecoveryRecord.FeederId,
		Desc:          dataOccur,
		OperateResult: enums.OperateResultExecuted,
	}
	// 解析judgeBasisJson，填充故障发生的判定依据children
	faultOccur.Children = buildJudgeBasisChildren(faultRecoveryRecord.JudgeBasisJson, faultId)

	// ====================== 故障判定 ======================
	keyJudge := fmt.Sprintf("%s:%s", constant.FA_PRO_JUDGE, faultId)
	dataJudge, _ := redisClient.Get(ctx, keyJudge).Result()
	var faultJudge *api.FaultMonitorItemDTO
	if dataJudge != "" {
		faultStage = make(map[string]struct{})
		faultStage[constant.FAULTJUDGE] = struct{}{}
	}
	faultJudge = &api.FaultMonitorItemDTO{
		Time:          utils.TimeToStringWithMS(faultRecoveryRecord.CreateTime),
		ID:            faultRecoveryRecord.FeederId,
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
	// 重试去重：同一设备+同一操作内容仅保留最新一条（重试成功后剔除之前失败的记录）
	faultIsolationOperations = dedupLatestOperations(faultIsolationOperations)

	shouldWriteIsolation := len(faultIsolationOperations) > 0
	shouldWriteIsolationDesc := "无隔离开关条件"

	if shouldWriteIsolation {
		shouldWriteIsolationDesc = "完成故障区间隔离"
		faultStage = make(map[string]struct{})
		faultStage[constant.DOINSULATE] = struct{}{}
	}

	isolation := &api.FaultMonitorItemDTO{
		Desc:          shouldWriteIsolationDesc,
		ID:            faultRecoveryRecord.FeederId,
		OperateResult: ProcessOperationResult(faultIsolationOperations),
		Time:          ProcessOperationTime(faultIsolationOperations),
	}

	// 子节点
	var isoChildren []*api.FaultMonitorItemDTO
	for _, o := range faultIsolationOperations {
		isFail := o.OperateResult == enums.OperateResultExecuteFail
		desc := fmt.Sprintf("%s %s 分闸", utils.TimeToStringWithMS(o.UpdateTime), o.DeviceName)
		if isFail {
			desc = fmt.Sprintf("%s %s 分闸遥控失败", utils.TimeToStringWithMS(o.UpdateTime), o.DeviceName)
		}
		isoChildren = append(isoChildren, &api.FaultMonitorItemDTO{
			ID:            o.DeviceID,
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
	// 重试去重
	loadShiftOperations = dedupLatestOperations(loadShiftOperations)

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

	// 上游操作按(故障ID, 设备ID, 操作内容)去重保留先出现的，避免重复展示；下游不去重
	updistinctOperations := distinctUpstreamOperations(faultUpstreamOperations)
	downdistinctOperations := faultDownstreamOperations

	shouldWriteLoadShiftDesc := "无转供路径"
	if len(updistinctOperations) > 0 || len(downdistinctOperations) > 0 {
		shouldWriteLoadShiftDesc = "完成负荷转供"
	}

	if len(updistinctOperations) > 0 {
		faultStage = make(map[string]struct{})
		faultStage[constant.UPRECOVER] = struct{}{}
	}
	if len(downdistinctOperations) > 0 {
		faultStage = make(map[string]struct{})
		faultStage[constant.DOWNRECOVER] = struct{}{}
	}

	loadShift := &api.FaultMonitorItemDTO{
		Desc:          shouldWriteLoadShiftDesc,
		OperateResult: ProcessOperationResult(loadShiftOperations),
		Time:          ProcessOperationTime(loadShiftOperations),
	}

	// 拼接上游 + 下游
	var loadChildren []*api.FaultMonitorItemDTO
	if len(updistinctOperations) > 0 {
		upItem := &api.FaultMonitorItemDTO{
			Desc:          "完成故障上游复电",
			OperateResult: ProcessOperationResult(updistinctOperations),
			Time:          ProcessOperationTime(updistinctOperations),
		}
		var upChildren []*api.FaultMonitorItemDTO
		for _, o := range updistinctOperations {
			upChildren = append(upChildren, &api.FaultMonitorItemDTO{
				ID:            o.DeviceID,
				Desc:          fmt.Sprintf("%s %s 合闸", utils.TimeToStringWithMS(o.UpdateTime), o.DeviceName),
				Status:        o.OperateContent.Value(),
				Time:          utils.TimeToStringWithMS(o.UpdateTime),
				OperateResult: o.OperateResult,
			})
		}
		upItem.Children = upChildren
		loadChildren = append(loadChildren, upItem)
	}
	if len(downdistinctOperations) > 0 {
		downItem := &api.FaultMonitorItemDTO{
			Desc:          "完成故障下游复电",
			OperateResult: ProcessOperationResult(downdistinctOperations),
			Time:          ProcessOperationTime(downdistinctOperations),
		}
		var downChildren []*api.FaultMonitorItemDTO
		for _, o := range downdistinctOperations {
			downChildren = append(downChildren, &api.FaultMonitorItemDTO{
				ID:            o.DeviceID,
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
	// 重试去重
	faultRecoveryOperations = dedupLatestOperations(faultRecoveryOperations)
	if len(faultRecoveryOperations) > 0 {
		faultStage = make(map[string]struct{})
		faultStage[constant.ZIYUEND] = struct{}{}
	}

	// 有恢复操作时展示"完成故障恢复"，否则展示"无恢复数据"
	var faultRecovery *api.FaultMonitorItemDTO
	if len(faultRecoveryOperations) > 0 {
		faultRecovery = &api.FaultMonitorItemDTO{
			Desc:          "完成故障恢复",
			OperateResult: ProcessOperationResult(faultRecoveryOperations),
			Time:          ProcessOperationTime(faultRecoveryOperations),
		}
		var recoveryChildren []*api.FaultMonitorItemDTO
		for _, o := range faultRecoveryOperations {
			recoveryChildren = append(recoveryChildren, &api.FaultMonitorItemDTO{
				ID:            o.DeviceID,
				Desc:          fmt.Sprintf("%s %s %s", utils.TimeToStringWithMS(o.UpdateTime), o.OperateContent.Desc(), o.DeviceName),
				OperateResult: o.OperateResult,
				Time:          utils.TimeToStringWithMS(o.UpdateTime),
			})
		}
		faultRecovery.Children = recoveryChildren
	} else {
		faultRecovery = &api.FaultMonitorItemDTO{
			Desc: "无恢复数据",
		}
	}

	// ====================== 处理进行中的操作 ======================
	// 均需重试去重：同一操作只按最新一条记录判定状态，避免残留的旧未执行/执行中记录误标阶段
	// 上游隔离
	var upIsolateOperations []*api.Operation
	for _, o := range operations {
		if o.OperateArea == enums.OperateAreaFaultUpIsolation { // UP_ISOLATION
			upIsolateOperations = append(upIsolateOperations, o)
		}
	}
	upIsolateOperations = dedupLatestOperations(upIsolateOperations)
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
	downIsolateOperations = dedupLatestOperations(downIsolateOperations)
	for _, o := range downIsolateOperations {
		if o.OperateResult == enums.OperateResultUnExecute || o.OperateResult == enums.OperateResultExecuting { // UN_EXECUTE / EXECUTING
			faultStage[constant.DOINSULATE] = struct{}{}
		}
	}

	// 上游复电存在未执行/执行中操作时，补标UPRECOVER阶段
	var upRecoverOperations []*api.Operation
	for _, o := range operations {
		if o.OperateArea == enums.OperateAreaFaultUpstream { // FAULT_UPSTREAM
			upRecoverOperations = append(upRecoverOperations, o)
		}
	}
	upRecoverOperations = dedupLatestOperations(upRecoverOperations)
	for _, o := range upRecoverOperations {
		if o.OperateResult == enums.OperateResultUnExecute || o.OperateResult == enums.OperateResultExecuting {
			faultStage[constant.UPRECOVER] = struct{}{}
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

// buildJudgeBasisChildren 解析judgeBasisJson构建故障发生的判定依据children
// 解析失败时仅记录日志并返回空，不中断流程
func buildJudgeBasisChildren(judgeBasisJson, faultId string) []*api.FaultMonitorItemDTO {
	list, err := JsonToJudgeBasisList(judgeBasisJson)
	if err != nil {
		log.Error(fmt.Sprintf("故障[%s]判断依据数据转换失败(judgeBasisJson): %v", faultId, err))
		return nil
	}
	children := make([]*api.FaultMonitorItemDTO, 0, len(list))
	for _, item := range list {
		children = append(children, &api.FaultMonitorItemDTO{
			Time:          item.Time,
			ID:            item.DeviceId,
			Desc:          item.DeviceName + item.SignalType.Desc(),
			OperateResult: enums.OperateResultExecuted,
		})
	}
	return children
}

// distinctUpstreamOperations 按(faultId, deviceId, operateContent)去重，保留先出现的
// 相同(故障ID, 设备ID, 操作内容)保留先出现的记录
func distinctUpstreamOperations(list []*api.Operation) []*api.Operation {
	seen := make(map[string]struct{}, len(list))
	result := make([]*api.Operation, 0, len(list))
	for _, o := range list {
		key := fmt.Sprintf("%s|%s|%v", o.FaultID, o.DeviceID, o.OperateContent)
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, o)
	}
	return result
}

// LoadTransferAnalysis 转供方案分析
func (s *faultProcessRecordService) LoadTransferAnalysis(ctx context.Context, faultId string) ([]*api.LoadTransferAnalysisDTO, error) {
	if strings.TrimSpace(faultId) == "" {
		log.Error("faultId为空")
		return nil, errors.WithCode(code.ErrBusinessCode, "faultId为空")
	}

	redisClient := s.redisClientDB1

	schemeKey := fmt.Sprintf("%s:%s", constant.FA_LOAD_TRANSFER_SCHEME, faultId)
	transferSchemeKeys, _ := redisClient.SMembers(ctx, schemeKey).Result()

	var schemeList []*api.LoadTransferAnalysisDTO
	if len(transferSchemeKeys) == 0 {
		log.Warn("未找到转供方案", zap.String("faultId", faultId))
		// 无方案时返回空列表而非报错
		return make([]*api.LoadTransferAnalysisDTO, 0), nil
	}

	for _, schemeKey := range transferSchemeKeys {
		valStr, err := redisClient.Get(ctx, schemeKey).Result()
		if err != nil {
			log.Error("获取Redis数据失败", zap.Error(err), zap.String("schemeKey", schemeKey))
			continue
		}

		var dto *api.LoadTransferAnalysisDTO
		if err := json.Unmarshal([]byte(valStr), &dto); err != nil {
			log.Error("解析json数据失败", zap.Error(err), zap.String("schemeKey", schemeKey))
			continue
		}
		schemeList = append(schemeList, dto)
	}

	return schemeList, nil
}

// FaultIsolation 新故障隔离
func (s *faultProcessRecordService) FaultIsolation(ctx context.Context, faultId string) error {
	log.Info("执行故障隔离计算", zap.String("faultId", faultId))
	// 先清除已有方案，重新计算
	redisClient := s.redisClientDB1

	// 手动触发负荷转供时标记故障记录 isautos=1（controller写Redis的动作下沉到业务层）
	if err := redisClient.HSet(ctx, fmt.Sprintf("%s:%s", constant.FA_RECORD, faultId), "isautos", 1).Err(); err != nil {
		log.Warn("Redis写入isautos失败", zap.Error(err), zap.String("faultId", faultId))
	}

	singleFaultRecordTable, _ := s.faBasicFunction.GetSingleFaultRecordTable(faultId)
	if singleFaultRecordTable == nil {
		log.Error("未找到故障记录", zap.String("faultId", faultId))
		return errors.WithCode(code.ErrBusinessCode, "未找到故障记录")
	}

	schemeKey := fmt.Sprintf("%s:%s", constant.FA_LOAD_TRANSFER_SCHEME, faultId)
	// 先逐个删除集合成员指向的方案数据key，再删除集合本身
	if transferSchemeKeys, err := redisClient.SMembers(ctx, schemeKey).Result(); err == nil && len(transferSchemeKeys) > 0 {
		for _, key := range transferSchemeKeys {
			if err := redisClient.Del(ctx, key).Err(); err != nil {
				log.Warn("删除转供方案数据失败", zap.Error(err), zap.String("key", key))
			}
		}
	}
	if err := redisClient.Del(ctx, schemeKey).Err(); err != nil {
		log.Warn("清除已有转供方案失败", zap.Error(err), zap.String("faultId", faultId))
	}

	// 删除该故障所有未执行的操作票
	var operationList []*api.Operation
	operationList, err := s.operationRepo.GetOperationListByFaultId(ctx, faultId)
	if err != nil {
		log.Error("查询操作票失败", zap.Error(err), zap.String("faultId", faultId))
		return errors.WithCode(code.ErrBusinessCode, "查询操作票失败: %v", err)
	}

	// 2. 过滤出未执行(UN_EXECUTE) 的操作票
	var unExecuteOperations []*api.Operation
	for _, op := range operationList {
		if op != nil && op.OperateResult == enums.OperateResultUnExecute {
			unExecuteOperations = append(unExecuteOperations, op)
		}
	}

	if len(unExecuteOperations) > 0 {
		var operationIds []string
		for _, op := range unExecuteOperations {
			operationIds = append(operationIds, op.OperationID)
		}
		err := s.operationRepo.DeleteOperationByIds(ctx, operationIds)
		if err != nil {
			log.Error("删除操作票失败", zap.Error(err), zap.String("faultId", faultId))
		}
		log.Info("已删除故障的未执行操作票", zap.String("faultId", faultId), zap.Int("count", len(unExecuteOperations)))
	}

	faLoadTransferDto := &api.FaLoadTransferDTO{
		NService:        1,
		NReqKind:        1,
		FaultId:         faultId,
		FeederID:        singleFaultRecordTable.FeederID,
		FeederName:      singleFaultRecordTable.FeederName,
		StationName:     singleFaultRecordTable.StationName,
		GraphID:         singleFaultRecordTable.GraphID,
		TripDevID:       singleFaultRecordTable.TripEquipID,
		StrDelAreaID:    "",
		StrTransferList: "",
		StrDelEquip:     "",
		IsAutos:         1,
	}

	if err := s.faLoadTransferService.MainLoadTransfer(ctx, faLoadTransferDto); err != nil {
		return errors.WithCode(code.ErrBusinessCode, "执行负荷转供计算失败: %v", err)
	}
	return nil
}

// LoadTransfer 负荷转供
func (s *faultProcessRecordService) LoadTransfer(ctx context.Context, faultId string) error {
	log.Info("执行负荷转供计算", zap.String("faultId", faultId))
	// 先清除已有方案，重新计算
	redisClient := s.redisClientDB1

	// 手动触发负荷转供时标记故障记录 isautos=1（controller写Redis的动作下沉到业务层）
	if err := redisClient.HSet(ctx, fmt.Sprintf("%s:%s", constant.FA_RECORD, faultId), "isautos", 1).Err(); err != nil {
		log.Warn("Redis写入isautos失败", zap.Error(err), zap.String("faultId", faultId))
	}

	singleFaultRecordTable, _ := s.faBasicFunction.GetSingleFaultRecordTable(faultId)
	if singleFaultRecordTable == nil {
		log.Error("未找到故障记录", zap.String("faultId", faultId))
		return errors.WithCode(code.ErrBusinessCode, "未找到故障记录")
	}

	schemeKey := fmt.Sprintf("%s:%s", constant.FA_LOAD_TRANSFER_SCHEME, faultId)
	// 先逐个删除集合成员指向的方案数据key，再删除集合本身
	if transferSchemeKeys, err := redisClient.SMembers(ctx, schemeKey).Result(); err == nil && len(transferSchemeKeys) > 0 {
		for _, key := range transferSchemeKeys {
			if err := redisClient.Del(ctx, key).Err(); err != nil {
				log.Warn("删除转供方案数据失败", zap.Error(err), zap.String("key", key))
			}
		}
	}
	if err := redisClient.Del(ctx, schemeKey).Err(); err != nil {
		log.Warn("清除已有转供方案失败", zap.Error(err), zap.String("faultId", faultId))
	}

	// 删除该故障所有未执行的操作票
	var operationList []*api.Operation
	operationList, err := s.operationRepo.GetOperationListByFaultId(ctx, faultId)
	if err != nil {
		log.Error("查询操作票失败", zap.Error(err), zap.String("faultId", faultId))
		return errors.WithCode(code.ErrBusinessCode, "查询操作票失败: %v", err)
	}

	// 2. 过滤出未执行(UN_EXECUTE) 且非故障概述(FAULT_OVERVIEW) 的操作票
	var unExecuteOperations []*api.Operation
	for _, op := range operationList {
		if op != nil && op.OperateResult == enums.OperateResultUnExecute {
			unExecuteOperations = append(unExecuteOperations, op)
		}
	}

	if len(unExecuteOperations) > 0 {
		var operationIds []string
		for _, op := range unExecuteOperations {
			operationIds = append(operationIds, op.OperationID)
		}
		err := s.operationRepo.DeleteOperationByIds(ctx, operationIds)
		if err != nil {
			log.Error("删除操作票失败", zap.Error(err), zap.String("faultId", faultId))
		}
		log.Info("已删除故障的未执行操作票", zap.String("faultId", faultId), zap.Int("count", len(unExecuteOperations)))
	}

	faLoadTransferDto := &api.FaLoadTransferDTO{
		NService:        1,
		NReqKind:        4,
		FaultId:         faultId,
		FeederID:        singleFaultRecordTable.FeederID,
		FeederName:      singleFaultRecordTable.FeederName,
		StationName:     singleFaultRecordTable.StationName,
		GraphID:         singleFaultRecordTable.GraphID,
		TripDevID:       singleFaultRecordTable.TripEquipID,
		StrDelAreaID:    "",
		StrTransferList: "",
		StrDelEquip:     "",
		IsAutos:         1,
	}

	if err := s.faLoadTransferService.MainLoadTransfer(ctx, faLoadTransferDto); err != nil {
		return errors.WithCode(code.ErrBusinessCode, "执行负荷转供计算失败: %v", err)
	}
	return nil
}

func (s *faultProcessRecordService) GetOperationTicketSequence(ctx context.Context, faultId string) ([]*api.OperationTicketSequenceVO, error) {

	if strings.TrimSpace(faultId) == "" {
		log.Error("faultId为空")
		return nil, errors.WithCode(code.ErrBusinessCode, "faultId为空")
	}
	// 查询操作票
	operationList, err := s.operationRepo.GetOperationListByFaultId(ctx, faultId)
	if err != nil {
		log.Error("查询操作票失败", zap.Error(err), zap.String("faultId", faultId))
		return nil, errors.WithCode(code.ErrBusinessCode, "查询操作票失败: %v", err)
	}
	// 仅保留已选择(BlockSchemeSelected=1)的操作票
	selectedList := make([]*api.Operation, 0, len(operationList))
	for _, op := range operationList {
		if op != nil && op.BlockSchemeSelected == 1 {
			selectedList = append(selectedList, op)
		}
	}
	// 按操作区域(OperateArea)分组
	groupedByArea := make(map[enums.OperateAreaEnum][]*api.Operation)
	for _, op := range selectedList {
		groupedByArea[op.OperateArea] = append(groupedByArea[op.OperateArea], op)
	}

	// 操作区域固定顺序：识别故障区域 → 故障区间隔离 → 上游隔离 → 下游隔离 →
	// 上游恢复 → 下游恢复 → 故障前状态恢复 → 独立供电
	areaOrder := []enums.OperateAreaEnum{
		enums.OperateAreaFaultArea,
		enums.OperateAreaFaultIsolation,
		enums.OperateAreaFaultUpIsolation,
		enums.OperateAreaFaultDownIsolation,
		enums.OperateAreaFaultUpstream,
		enums.OperateAreaFaultDownstream,
		enums.OperateAreaPowerLossInterval,
		enums.OperateAreaIndependentPowerSupply,
	}

	// 组内按创建时间升序（空时间排最后），按区域顺序拼接
	result := make([]*api.Operation, 0, len(selectedList))
	areaCounts := make([]zap.Field, 0, len(areaOrder)+1)
	for _, area := range areaOrder {
		group := groupedByArea[area]
		if len(group) == 0 {
			continue
		}
		sort.SliceStable(group, func(i, j int) bool {
			if group[i].CreateTime == nil || group[j].CreateTime == nil {
				return group[i].CreateTime != nil
			}
			return group[i].CreateTime.Before(*group[j].CreateTime)
		})
		result = append(result, group...)
		areaCounts = append(areaCounts, zap.Int(string(area), len(group)))
		delete(groupedByArea, area)
	}

	// 兜底：未知/空操作区域的操作票排在最后，避免丢失
	unknownList := make([]*api.Operation, 0)
	for _, group := range groupedByArea {
		unknownList = append(unknownList, group...)
	}
	if len(unknownList) > 0 {
		sort.SliceStable(unknownList, func(i, j int) bool {
			if unknownList[i].CreateTime == nil || unknownList[j].CreateTime == nil {
				return unknownList[i].CreateTime != nil
			}
			return unknownList[i].CreateTime.Before(*unknownList[j].CreateTime)
		})
		result = append(result, unknownList...)
		areaCounts = append(areaCounts, zap.Int("unknownArea", len(unknownList)))
		log.Warn("存在未知操作区域的操作票，已排在序列末尾",
			zap.String("faultId", faultId), zap.Int("count", len(unknownList)))
	}

	log.Info("获取操作票顺序",
		append([]zap.Field{zap.String("faultId", faultId), zap.Int("total", len(selectedList))}, areaCounts...)...)

	// 返回 VO：时间字段统一格式化为 yyyy-MM-dd HH:mm:ss.SSS
	voList := make([]*api.OperationTicketSequenceVO, 0, len(result))
	for _, op := range result {
		voList = append(voList, api.NewOperationTicketSequenceVO(op))
	}
	return voList, nil
}

func (s *faultProcessRecordService) ConfirmScheme(ctx context.Context, dtoList []api.LoadTransferAnalysisDTO) (*bool, error) {
	// ========== 1. 参数校验 ==========
	if len(dtoList) == 0 {
		log.Error("参数为空")
		return nil, errors.WithCode(code.ErrBusinessCode, "参数为空")
	}

	firstDto := dtoList[0]
	if firstDto.FaultId == "" {
		log.Error("faultId为空")
		return nil, errors.WithCode(code.ErrBusinessCode, "faultId为空")
	}
	faultId := firstDto.FaultId

	log.Info("方案确认", zap.String("faultId", faultId), zap.Int("scheme数量", len(dtoList)))

	// ========== 2. 构建Redis Key，获取方案集合 ==========
	redisClient := s.redisClientDB1

	schemeKey := fmt.Sprintf("%s:%s", constant.FA_LOAD_TRANSFER_SCHEME, faultId)
	transferSchemeKeys, err := redisClient.SMembers(ctx, schemeKey).Result()

	if err != nil {
		log.Error("获取Redis方案集合失败", zap.Error(err), zap.String("faultId", faultId))
		return nil, err
	}
	if len(transferSchemeKeys) == 0 {
		log.Warn("未找到转供方案", zap.String("faultId", faultId))
		return nil, errors.WithCode(code.ErrBusinessCode, "未找到转供方案")
	}
	existingKeyMap := make(map[string]struct{}, len(transferSchemeKeys))
	for _, key := range transferSchemeKeys {
		existingKeyMap[key] = struct{}{}
	}

	// ========== 3. 查询未执行的操作票 ==========
	operationList, err := s.operationRepo.GetOperationListByFaultId(ctx, faultId)
	if err != nil {
		log.Error("查询未执行操作票失败", zap.Error(err), zap.String("faultId", faultId))
		return nil, errors.WithCode(code.ErrBusinessCode, "查询未执行操作票失败: %v", err)
	}

	// 2. 过滤出未执行(UN_EXECUTE) 的操作票
	var unExecuteOperations []*api.Operation
	for _, op := range operationList {
		if op != nil && op.OperateResult == enums.OperateResultUnExecute {
			unExecuteOperations = append(unExecuteOperations, op)
		}
	}

	log.Info("未执行操作票数量", zap.Int("count", len(unExecuteOperations)))

	// ========== 4. 遍历操作票数据，更新Redis ==========
	// 需要更新数据库的方案：planNo -> isSelected
	updateSchemeMap := make(map[string]bool)
	for _, frontDto := range dtoList {
		if frontDto.FaultId == "" {
			log.Warn("方案数据为空，跳过")
			continue
		}
		planNo := frontDto.SeqNo

		// planNo为空则跳过
		if strings.TrimSpace(planNo) == "" {
			log.Warn("方案planNo为空，跳过")
			continue
		}

		// Redis不存在该方案，跳过
		if _, exists := existingKeyMap[planNo]; !exists {
			log.Warn("Redis中不存在该方案", zap.String("planNo", planNo))
			continue
		}

		// 从Redis获取原有DTO
		var redisDto api.LoadTransferAnalysisDTO
		strVal, err := redisClient.Get(ctx, planNo).Result()
		if err != nil {
			log.Warn("Redis获取失败", zap.Error(err), zap.String("key", planNo))
			continue
		}
		if err := json.Unmarshal([]byte(strVal), &redisDto); err != nil {
			log.Warn("Redis数据格式不正确", zap.Error(err), zap.String("key", planNo))
			continue
		}
		redisSelected := redisDto.IsSelected
		frontSelected := frontDto.IsSelected
		// 状态无变化，跳过
		if redisSelected == frontSelected {
			log.Info("方案无变化", zap.String("planNo", planNo))
			continue
		}

		// ========== 状态有变化：删除旧数据，重新写入 ==========
		_, delErr := redisClient.Del(ctx, planNo).Result()
		if delErr != nil {
			log.Error("删除Redis旧方案失败", zap.Error(delErr), zap.String("planNo", planNo))
			continue
		}
		redisDto.IsSelected = frontSelected
		frontDtoBytes, marshalErr := json.Marshal(redisDto)
		if marshalErr != nil {
			log.Error("方案序列化失败", zap.Error(marshalErr), zap.String("planNo", planNo))
			continue
		}
		setErr := redisClient.Set(ctx, planNo, frontDtoBytes, 0).Err()
		if setErr != nil {
			log.Error("写入Redis新方案失败", zap.Error(setErr), zap.String("planNo", planNo))
			continue
		}

		log.Info("方案已更新",
			zap.String("planNo", planNo),
			zap.Bool("old", redisSelected),
			zap.Bool("new", frontSelected))

		// 加入待更新map
		updateSchemeMap[planNo] = frontSelected
	}
	// ============= 5. 批量更新数据库操作票================
	if len(updateSchemeMap) > 0 {
		totalUpdated := 0
		for _, op := range unExecuteOperations {
			if op == nil {
				continue
			}
			blockSchemeNo := op.BlockSchemeNo
			// 不在待更新列表，跳过
			isSelected, exists := updateSchemeMap[blockSchemeNo]
			if !exists {
				continue
			}
			// 核心逻辑：选中则取反，未选中则直接设为0
			if isSelected {
				original := op.BlockSchemeSelected
				if original == 1 {
					op.BlockSchemeSelected = 0
				} else {
					op.BlockSchemeSelected = 1
				}
			} else {
				op.BlockSchemeSelected = 0
			}
			totalUpdated++
		}
		// 批量更新
		if totalUpdated > 0 {
			//	operations, err := s.operationRepo.GetOperationListByFaultId(ctx, faultId)
			err := s.operationRepo.UpdateOperationList(ctx, unExecuteOperations)
			if err != nil {
				log.Error("批量更新操作票失败", zap.Error(err))
				return nil, errors.WithCode(code.ErrBusinessCode, "批量更新操作票失败: %v", err)
			}
			log.Info("批量更新操作票blockSchemeSelected完成", zap.Int("更新数量", totalUpdated))
		}
	}
	log.Info("方案确认完成", zap.String("faultId", faultId))
	return nil, nil
}

func (s *faultProcessRecordService) ExecuteSchemeOne(ctx context.Context, operation api.Operation) (*bool, error) {
	faultId := operation.FaultID
	if strings.TrimSpace(faultId) == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "faultId为空")
	}

	redisClient := s.redisClientDB1
	faRecordKey := fmt.Sprintf("%s:%s", constant.FA_RECORD, faultId)
	if err := redisClient.HSet(ctx, faRecordKey, "isautos", 1).Err(); err != nil {
		log.Warn("Redis写入isautos失败", zap.Error(err), zap.String("key", faRecordKey))
	}
	log.Info("方案单步执行", zap.String("faultId", faultId), zap.String("schemeId", operation.BlockSchemeNo))

	// 构造设备信息
	switchDTO := graphapi.SwitchDTO{
		ID:   operation.DeviceID,
		Name: operation.DeviceName,
	}
	// 默认分闸(0)，合闸为1
	value := 0
	if operation.OperateContent == enums.OperateContentClose {
		value = 1
	}
	log.Infof("faultId: %s, schemeId: %s, value: %d ,switchDTO : %s",
		faultId, operation.BlockSchemeNo, value, switchDTO.Name)

	// 下发遥控命令（type=3直接控制，经config服务sendYkCmd下发，失败仅记录日志不中断后续流程）
	if err := s.faBasicFunction.SendYKCmd(ctx, &switchDTO, 3, value, faultId, operation.OperationID); err != nil {
		log.Error("下发遥控命令失败", zap.Error(err), zap.String("deviceId", operation.DeviceID))
	}

	// 设置故障执行类型标记为单步，有效期30天
	if err := redisClient.Set(ctx, constant.FA_EXECUTE_TYPE+faultId, enums.FaultExecuteTypeSingleStep, 30*24*time.Hour).Err(); err != nil {
		log.Warn("设置故障执行类型失败", zap.Error(err), zap.String("faultId", faultId))
	} else {
		log.Info("设置故障执行类型成功", zap.String("faultId", faultId), zap.String("executeMethod", "单步"))
	}
	return nil, nil
}

func (s *faultProcessRecordService) ExecuteScheme(ctx context.Context, faultId string, executeMethod int) (*bool, error) {
	if strings.TrimSpace(faultId) == "" {
		log.Error("faultId为空")
		return nil, errors.WithCode(code.ErrBusinessCode, "faultId为空")
	}
	log.Info("方案执行", zap.String("faultId", faultId), zap.Int("executeMethod", executeMethod))

	redisClient := s.redisClientDB1
	faRecordKey := fmt.Sprintf("%s:%s", constant.FA_RECORD, faultId)
	// 顺序执行方案标记 isautos=0（手动模式）
	if err := redisClient.HSet(ctx, faRecordKey, "isautos", 0).Err(); err != nil {
		log.Warn("Redis写入isautos失败", zap.Error(err), zap.String("key", faRecordKey))
	}
	log.Info("方案执行", zap.String("faultId", faultId), zap.Int("executeMethod", executeMethod))

	// 获取所有未执行且已选择的操作票
	operationList, err := s.getOperationTicketSequenceOwn(ctx, faultId)

	if err != nil {
		log.Error("获取操作票序列失败", zap.Error(err))
		return nil, err
	}

	if len(operationList) == 0 {
		log.Warn("未找到需要执行的操作票", zap.String("faultId", faultId))
		return nil, err
	}
	log.Infof("获取到待执行操作票数量: %d", len(operationList))
	operation := operationList[0]
	operation.OperateResult = enums.OperateResultExecuting
	now := time.Now()
	operation.UpdateTime = &now

	if err := s.operationRepo.UpdateOperationList(ctx, []*api.Operation{operation}); err != nil {
		log.Error("更新操作票状态失败", zap.Error(err), zap.String("faultId", faultId), zap.String("operationId", operation.OperationID))
		return nil, err
	}

	// 构造设备信息
	switchDTO := graphapi.SwitchDTO{
		ID:   operation.DeviceID,
		Name: operation.DeviceName,
	}
	// 默认分闸(0)，合闸为1
	value := 0
	if operation.OperateContent == enums.OperateContentClose {
		value = 1
	}
	log.Infof("faultId: %s, schemeId: %s, value: %d ,switchDTO : %s",
		faultId, operation.BlockSchemeNo, value, switchDTO.Name)
	// 下发遥控命令（type=3直接控制，经config服务sendYkCmd下发，失败仅记录日志不中断后续流程）
	if err := s.faBasicFunction.SendYKCmd(ctx, &switchDTO, 3, value, faultId, operation.OperationID); err != nil {
		log.Error("下发遥控命令失败", zap.Error(err), zap.String("deviceId", operation.DeviceID))
	}

	// 更新故障恢复记录为执行中
	if err := s.faultRecoveryRecordRepo.Update(ctx, &api.FaultRecoveryRecord{
		FaultId:       faultId,
		OperateResult: enums.OperateResultExecuting,
		BaseModel: api.BaseModel{
			UpdateBy: "System",
		},
	}); err != nil {
		log.Error("更新故障恢复记录失败", zap.Error(err), zap.String("faultId", faultId))
	} else {
		log.Info("下发遥控命令，记录已更新为->EXECUTING", zap.String("faultId", faultId))
	}

	// 设置故障执行类型标记，有效期30天
	if err := redisClient.Set(ctx, constant.FA_EXECUTE_TYPE+operation.FaultID, executeMethod, 30*24*time.Hour).Err(); err != nil {
		log.Warn("设置故障执行类型失败", zap.Error(err), zap.String("faultId", faultId))
	} else {
		log.Info("设置故障执行类型成功", zap.String("faultId", faultId), zap.Int("executeMethod", executeMethod))
	}
	log.Info("方案执行完成", zap.String("faultId", faultId))
	return nil, nil
}

func (s *faultProcessRecordService) ReleaseFaultInterval(ctx context.Context, faultId string) error {
	if strings.TrimSpace(faultId) == "" {
		return errors.WithCode(code.ErrBusinessCode, "faultId为空")
	}
	redisClient := s.redisClientDB1
	areaInfo, err := s.faBasicFunction.GetFaultAreaInfo(ctx, faultId)
	if err != nil {
		log.Error("获取故障区域信息失败", zap.Error(err))
		return fmt.Errorf("获取故障区域信息失败: %w", err)
	}
	switchSet, _ := areaInfo["faultAreaAllDEV"]
	if len(switchSet) > 0 {
		// 遍历故障区域设备，从 Redis Hash 中移除
		for _, sw := range switchSet {
			if err := redisClient.HDel(ctx, constant.FA_AREA_ALLLSONLINE, sw.ID).Err(); err != nil {
				log.Error("删除故障区间设备缓存失败", zap.Error(err), zap.String("faultId", faultId), zap.String("deviceId", sw.ID))
			}
		}
	} else {
		log.Warn("未找到故障区域设备", zap.String("faultId", faultId))
	}

	// 更新故障记录，标记已解除故障区间（无论是否存在故障区域设备均写入）
	faultRecord := map[string]interface{}{
		"faremovearea": "1",
	}
	if err := s.faBasicFunction.SetFaultRecordTable(faultId, faultRecord); err != nil {
		log.Error("更新故障记录表失败", zap.Error(err), zap.String("faultId", faultId))
	}

	log.Info("解除故障区间", zap.String("faultId", faultId))
	return nil

}

func (s *faultProcessRecordService) FaultIsolation2(ctx context.Context, faultId string) error {

	if strings.TrimSpace(faultId) == "" {
		return errors.WithCode(code.ErrBusinessCode, "faultId为空")
	}
	log.Info("故障隔离", zap.String("faultId", faultId))

	i := 0
	faultRecordTable, _ := s.faBasicFunction.GetSingleFaultRecordTable(faultId)
	graphId := faultRecordTable.GraphID
	faultAreaInfo, err := s.faBasicFunction.GetFaultAreaInfo(ctx, faultId)
	if err != nil {
		log.Error("获取故障区域信息失败", zap.Error(err), zap.String("faultId", faultId))
	}
	fstDevSet := faultAreaInfo["FstDev"]
	faultAreaNodeDTOSet := faultAreaInfo["CriticalDev"]
	for _, faultAreaNodeDTO := range fstDevSet {
		// // 获取故障上游开关，只包含断路器
		faultUpstreamSwitchSet, err := s.topoService.SearchFaultUpstreamBreakerById(ctx, graphId, faultAreaNodeDTO.ID)
		if err != nil {
			log.Error("调用topo服务,获取故障上游断路器失败", zap.Error(err), zap.String("faultId", faultId), zap.String("devId", faultAreaNodeDTO.ID))
			return errors.WithCode(code.ErrBusinessCode, "调用topo服务,获取故障上游断路器失败: %v", err)
		}
		log.Infof("faultId: %s, fstDev: %s, faultUpstreamSwitchSet: %v", faultId, faultAreaNodeDTO.ID, faultUpstreamSwitchSet)
		// 故障下游  获取馈线上所有联络开关
		faultDownstreamSet, err := s.topoService.SearchFaultDownstreamLinkSwitchById(ctx, graphId, faultAreaNodeDTO.ID)
		if err != nil {
			log.Error("调用topo服务,获取故障下游设备失败", zap.Error(err), zap.String("faultId", faultId), zap.String("devId", faultAreaNodeDTO.ID))
			return errors.WithCode(code.ErrBusinessCode, "调用topo服务,获取故障下游设备失败: %v", err)
		}
		// 获取故障下游各个分支的联络开关
		branchContactSwitchSet := make(map[string][]*graphapi.SwitchDTO)
		for _, criticalDev := range faultAreaNodeDTOSet {
			if criticalDev.ID != faultAreaNodeDTO.ID &&
				utils.ContainsByFunc(faultDownstreamSet, func(item *graphapi.SwitchDTO) bool {
					return item.ID == criticalDev.ID
				}) {
				branchLinkSwitchSet, err := s.topoService.SearchFaultDownstreamLinkSwitchById(ctx, graphId, criticalDev.ID)
				if err != nil {
					log.Error("调用topo服务,获取故障下游设备失败", zap.Error(err), zap.String("faultId", faultId), zap.String("devId", criticalDev.ID))
					return errors.WithCode(code.ErrBusinessCode, "调用topo服务,获取故障下游设备失败: %v", err)
				}
				if len(branchLinkSwitchSet) > 0 {
					branchContactSwitchSet[criticalDev.ID] = branchLinkSwitchSet
				}
			}
		}
		// 记录不同隔离方案对应的不同转供路径
		idPropertyMap, err := s.topoService.QueryBreakerByGraphId(ctx, graphId)
		if err != nil {
			log.Error("调用topo服务,获取故障隔离方案失败", zap.Error(err), zap.String("faultId", faultId))
			return errors.WithCode(code.ErrBusinessCode, "调用topo服务,获取故障隔离方案失败: %v", err)
		}

		// 构造故障区域开关列表
		faultAreaDevSet := faultAreaInfo["faultAreaDEV"]
		faultAreaSwitchSet := make([]*graphapi.SwitchDTO, 0, len(faultAreaDevSet))
		for _, faultAreaDev := range faultAreaDevSet {
			faultAreaSwitchSet = append(faultAreaSwitchSet, faultAreaDev)
		}

		// 调用故障隔离处理
		switchVOSet := make([]*api.SwitchVO, 0)
		if err := s.faultRecoveryStepService.DealFaultIsolation(ctx, faultAreaSwitchSet, idPropertyMap, switchVOSet,
			graphId, faultId, faultRecordTable.FeederID); err != nil {
			log.Error("执行故障隔离处理失败", zap.Error(err), zap.String("faultId", faultId))
			continue
		}

		//  提取隔离开关列表
		allIsolation := make([]*graphapi.SwitchDTO, 0, len(switchVOSet))
		for _, switchVO := range switchVOSet {
			allIsolation = append(allIsolation, switchVO.SwitchDTO)
		}

		// 遍历所有隔离开关，构造隔离方案 FaultMonitorItemDTO
		allSwitches := make([]*graphapi.SwitchDTO, len(allIsolation))
		copy(allSwitches, allIsolation)

		for _, switchDTO := range allSwitches {
			branchSwitches := make(map[string][]*graphapi.SwitchDTO, len(branchContactSwitchSet))
			for k, v := range branchContactSwitchSet {
				copied := make([]*graphapi.SwitchDTO, len(v))
				copy(copied, v)
				branchSwitches[k] = copied
			}

			// 若当前开关本身就是联络开关，则跳过（Java 中直接 return，即 continue）
			if utils.ContainsByFunc(faultDownstreamSet, func(item *graphapi.SwitchDTO) bool {
				return item.ID == switchDTO.ID
			}) {
				continue
			}

			// 以下两个对象创建后未使用，
			//_ = &IsolationAndLoadShiftDTO{}
			//if len(faultUpstreamSwitchSet) > 0 {
			//	_ = faultUpstreamSwitchSet[len(faultUpstreamSwitchSet)-1]
			//}
			//_ = &IsolationAndLoadShiftDTO{}

			// 查询当前开关的故障区域
			faultAreaSet, err := s.topoService.SearchFaultAreaSwitchBySwitchId(ctx, graphId, switchDTO.ID)
			if err != nil {
				log.Error("查询故障区域开关失败", zap.Error(err), zap.String("deviceId", switchDTO.ID))
				continue
			}

			// 当前区域与联络开关的交集
			// 1. 求交集
			intersectionSwitchSet := utils.IntersectByFunc(
				faultAreaSet,
				faultDownstreamSet,
				func(a, b *graphapi.SwitchDTO) bool {
					return a.ID == b.ID // 按ID判断相等
				},
			)

			// 当前拒动分支的联络开关，并去除交集
			nowLinkSwitchSet, err := s.topoService.SearchFaultDownstreamLinkSwitchById(ctx, graphId, switchDTO.ID)
			if err != nil {
				log.Error("查询拒动分支联络开关失败", zap.Error(err), zap.String("deviceId", switchDTO.ID))
				continue
			}

			// 3. 移除交集
			finalSwitchSet := utils.RemoveAllByFunc(nowLinkSwitchSet, intersectionSwitchSet,
				func(a, b *graphapi.SwitchDTO) bool {
					return a.ID == b.ID
				},
			)

			removeDuplicateSwitches(branchSwitches, finalSwitchSet)
			// 去除重复联络开关

			if len(branchSwitches[switchDTO.ID]) > 0 {
				branchSwitches[switchDTO.ID] = utils.RemoveAllByFunc(branchSwitches[switchDTO.ID], intersectionSwitchSet, func(a, b *graphapi.SwitchDTO) bool {
					return a.ID == b.ID
				})
			}

			// 整合当前隔离方案需要操作的开关（Set 去重）
			allSwitchSet := make(map[string]*graphapi.SwitchDTO, len(faultAreaNodeDTOSet)+len(faultAreaSet))
			for _, s := range faultAreaNodeDTOSet {
				allSwitchSet[s.ID] = s
			}
			for _, s := range faultAreaSet {
				allSwitchSet[s.ID] = s
			}

			filteredSwitch := make([]graphapi.SwitchDTO, 0, len(allSwitchSet))
			for _, s := range allSwitchSet {
				if s.ID == faultAreaNodeDTO.ID || s.ID == switchDTO.ID ||
					utils.ContainsByFunc(faultDownstreamSet, func(item *graphapi.SwitchDTO) bool {
						return item.ID == s.ID
					}) {
					continue
				}
				filteredSwitch = append(filteredSwitch, *s)
			}

			// 查询剩余开关的下游联络开关映射并合并
			if len(filteredSwitch) > 0 {
				switchDTOListMap, err := s.topoService.SearchFaultDownstreamLinkSwitchMapBySwitchDTOList(ctx, graphId, filteredSwitch)
				if err != nil {
					log.Error("查询下游联络开关映射失败", zap.Error(err), zap.String("faultId", faultId))
				} else {
					for k, v := range switchDTOListMap {
						branchSwitches[k.ID] = v
					}
				}
			}

			ids := make([]string, 0, len(filteredSwitch))
			for _, s := range filteredSwitch {
				ids = append(ids, s.ID)
			}

			// 构造闭锁/分闸子步骤
			testValue := make([]*api.SimulationRespItemDTO, 0, len(filteredSwitch))
			for _, s := range filteredSwitch {
				if s.IsOpen {
					continue
				}
				child := &api.SimulationRespItemDTO{
					ID:     s.ID,
					Desc:   s.Name + enums.OperateContentOpen.Desc(),
					Status: enums.OperateContentOpen.Ptr(),
				}
				testValue = append(testValue, &api.SimulationRespItemDTO{
					ID:       s.ID,
					Desc:     s.Name + enums.OperateContentShut.Desc(),
					Status:   enums.OperateContentShut.Ptr(),
					Children: []*api.SimulationRespItemDTO{child},
				})
			}

			var itemID = ""
			if switchDTO.ID != faultAreaNodeDTO.ID {
				itemID = switchDTO.ID
			}
			desc := "完成故障区域隔离"
			if switchDTO.ID != faultAreaNodeDTO.ID {
				desc += "(" + switchDTO.Name + "遥控失败)"
			}
			j := i
			i++
			_ = &api.SimulationRespItemDTO{
				ID:           itemID,
				Desc:         desc,
				Number:       &j,
				FaultAreaIDs: ids,
				Children:     testValue,
			}

			log.Info("故障隔离完成", zap.String("faultId", faultId))

		}
	}
	return nil

}

func (s *faultProcessRecordService) FaultRecovery(ctx context.Context, faultId string) error {

	if strings.TrimSpace(faultId) == "" {
		return errors.WithCode(code.ErrBusinessCode, "faultId为空")
	}
	log.Info("故障恢复", zap.String("faultId", faultId))

	faultRecordTable, _ := s.faBasicFunction.GetSingleFaultRecordTable(faultId)
	feederId := faultRecordTable.FeederID
	faultBeforeStatus, err := s.faBasicFunction.GetFaultBeforeStatus(ctx, faultId)
	if err != nil {
		log.Error("获取故障前状态失败", zap.Error(err), zap.String("faultId", faultId))
		return errors.WithCode(code.ErrBusinessCode, "获取故障前状态失败: %v", err)
	}
	operationsList, err := s.operationRepo.GetOperationListByFaultId(ctx, faultId)
	if err != nil {
		log.Error("获取操作列表失败", zap.Error(err), zap.String("faultId", faultId))
		return errors.WithCode(code.ErrBusinessCode, "获取操作列表失败: %v", err)
	}

	var executedOperations []*api.Operation
	for _, op := range operationsList {
		if op.OperateResult == enums.OperateResultExecuted ||
			op.OperateResult == enums.OperateResultExecuting ||
			op.OperateResult == enums.OperateResultExecuteFail {
			executedOperations = append(executedOperations, op)
		}
	}

	// 收集设备ID（去重）
	executedDevIds := make(map[string]struct{}, len(executedOperations))
	for _, op := range executedOperations {
		if op.DeviceID != "" {
			executedDevIds[op.DeviceID] = struct{}{}
		}
	}

	executedDevMap := make(map[string]*api.Operation, len(executedOperations))
	for _, op := range executedOperations {
		devID := op.DeviceID
		if devID == "" {
			continue
		}
		executedDevIds[devID] = struct{}{}
		// map冲突策略：已有key则保留原有，不覆盖，
		if _, exists := executedDevMap[devID]; !exists {
			executedDevMap[devID] = op
		}
	}

	// 计算最大 transferBlockNo
	maxTransferBlockNo := -1
	for _, op := range executedOperations {
		if op.TransferBlockNo > maxTransferBlockNo {
			maxTransferBlockNo = op.TransferBlockNo
		}
	}
	startTransferBlockNo := maxTransferBlockNo + 1
	log.Info("计算transferBlockNo",
		zap.Int("maxTransferBlockNo", maxTransferBlockNo),
		zap.Int("startTransferBlockNo", startTransferBlockNo))

	// 获取故障前拓扑数据，构建设备快速查找Map
	topoFaData, err := s.topoService.QueryOneFeedRelatedBySwitchId(ctx, feederId, faultRecordTable.TripEquipID)
	if err != nil {
		return errors.WithCode(code.ErrBusinessCode, "获取故障前拓扑数据失败: %v", err)
	}

	allDevicesMap := make(map[string]*graphapi.SwitchDTO)
	for parent, children := range topoFaData.AdjacencyMap {
		if parent != "" {
			allDevicesMap[parent] = topoFaData.Nodes[parent]
		}
		for child := range children {
			if child != "" {
				allDevicesMap[child] = topoFaData.Nodes[child]
			}
		}
	}

	// 删除该故障下未执行的恢复操作票
	if err := s.operationRepo.DeleteUnexecutedRecoveryOperations(ctx, faultId); err != nil {
		log.Error("删除未执行恢复操作票失败", zap.Error(err))
	}

	// 获取线路配置
	faultConfigParamDTO := &api.FaultConfigParamDTO{
		LineID: feederId,
	}
	lineCfg, err := s.faultLineConfigService.GetLineCfg(ctx, faultConfigParamDTO)
	if lineCfg == nil || err != nil {
		log.Error("获取线路配置失败", zap.Error(err), zap.Any("线路配置", lineCfg))
		return errors.WithCode(code.ErrBusinessCode, "获取线路配置失败: %v", err)
	}
	isLineConfigNoLocal := true
	if lineCfg.FaultFeedConfigDTO != nil {
		if lineCfg.FaultFeedConfigDTO.FeederAutomationPattern == enums.FeedStageLocalIntelligent {
			isLineConfigNoLocal = false
		}
	}
	log.Info("获取线路配置成功", zap.Bool("isLineConfigNoLocal", isLineConfigNoLocal))

	// 生成恢复操作票
	recoveryOperations := make([]*api.Operation, 0)
	operationSeq := 0

	// 跳闸设备也需要恢复
	tripDevID := faultRecordTable.TripEquipID
	executedDevIds[tripDevID] = struct{}{}

	op := &api.Operation{
		FaultID:        faultId,
		OperateContent: enums.OperateContentOpen,
		DeviceID:       tripDevID,
	}
	executedDevMap[tripDevID] = op

	// 外层遍历执行过的设备ID集合
	for deviceID := range executedDevIds {
		switchDTO := allDevicesMap[deviceID]
		if switchDTO == nil {
			continue
		}

		// 只处理断路器、负荷开关
		strDevType := switchDTO.Type
		if strDevType != constant.EQUIPMENT_BK && strDevType != constant.EQUIPMENT_SW {
			continue
		}

		var operateContent enums.OperateContentEnum
		isOpen := switchDTO.IsOpen // 类型 *bool，对应Java Boolean可null

		if isLineConfigNoLocal {
			// 本地智能模式分支：依赖故障前状态faultBeforeStatus
			beforeState, ok := faultBeforeStatus[deviceID]
			if !ok {
				continue
			}

			// 计算当前状态字符串 true=0分闸，false=1合闸
			var currentState string
			if isOpen {
				currentState = "0"
			} else {
				currentState = "1"
			}

			// 当前和故障前状态一致，跳过
			if currentState == beforeState {
				log.Info("设备当前状态与故障前一致，无需恢复", zap.String("deviceId", deviceID))
				continue
			}

			// 故障前是0分闸，则需要分闸
			needOpen := beforeState == "0"
			// isOpen不为空且等于目标状态，直接跳过
			if isOpen == needOpen {
				log.Info("设备已处于目标状态，跳过", zap.String("deviceId", deviceID))
				continue
			}

			// 确定恢复操作：故障前合闸则合闸，分闸则分闸
			if beforeState == "1" {
				operateContent = enums.OperateContentClose
			} else {
				operateContent = enums.OperateContentOpen
			}
		} else {
			// else分支：非本地智能，反向执行历史操作
			executedOp, hasOp := executedDevMap[deviceID]
			if !hasOp || executedOp == nil {
				log.Warn("设备无历史操作记录，跳过恢复", zap.String("deviceId", deviceID))
				continue
			}

			// 反向操作：原来合就分，原来分就合
			if executedOp.OperateContent == enums.OperateContentClose {
				operateContent = enums.OperateContentOpen
			} else {
				operateContent = enums.OperateContentClose
			}

			needOpen := operateContent == enums.OperateContentOpen
			if isOpen == needOpen {
				log.Info("设备已处于目标状态，跳过", zap.String("deviceId", deviceID))
				continue
			}
		}

		// 获取下一个操作版本号
		maxRecoveryVersion, err := s.faBasicFunction.GetNextOperationVersion(
			ctx,
			faultId,
			enums.ProcessTypeFaultRecovery,
			s.operationRepo,
		)
		if err != nil {
			log.Warn("获取操作版本号失败", zap.Error(err), zap.String("deviceId", deviceID))
			continue
		}

		operationSeq++
		// 构建Operation对象，填充所有字段
		now := time.Now()
		operation := &api.Operation{
			OperationID:         strings.ReplaceAll(uuid.NewString(), "-", ""),
			FaultID:             faultId,
			DeviceID:            deviceID,
			DeviceName:          switchDTO.Name,
			MainType:            switchDTO.Type,
			SubType:             switchDTO.PsrTypeID,
			OperateContent:      operateContent,
			OperateArea:         enums.OperateAreaPowerLossInterval,
			IntervalType:        enums.IntervalTypeLoadSide,
			FeederID:            faultRecordTable.FeederID,
			ProcessType:         enums.ProcessTypeFaultRecovery,
			OperationVersion:    maxRecoveryVersion,
			ControlResults:      0,
			OperateResult:       enums.OperateResultUnExecute,
			TransferBlockNo:     startTransferBlockNo,
			BlockOperationSeq:   operationSeq,
			BlockSchemeSelected: 1,
			BaseModel: api.BaseModel{
				UpdateBy:   "System",
				CreateTime: &now,
			},
		}

		recoveryOperations = append(recoveryOperations, operation)

		// 完整打印操作票生成日志
		log.Infof("故障恢复操作票：设备 %s (%s), 操作: %s, transferBlockNo: %d, 序号: %d",
			deviceID,
			switchDTO.Name,
			operateContent.Desc(),
			startTransferBlockNo,
			operationSeq)
	}

	// 7. 批量保存故障恢复操作票
	if len(recoveryOperations) > 0 {
		if err := s.operationRepo.SaveBatch(ctx, recoveryOperations); err != nil {
			return errors.WithCode(code.ErrBusinessCode, "批量保存恢复操作票失败: %v", err)
		}
		log.Info("故障恢复操作票生成完成",
			zap.Int("count", len(recoveryOperations)),
			zap.Int("transferBlockNo", startTransferBlockNo),
			zap.Int("maxSeq", operationSeq))

		// 生成新的操作票后，更新故障恢复记录的操作结果为执行中
		record, err := s.faultRecoveryRecordRepo.GetFaultRecoveryRecordByFaultId(ctx, faultId)
		if err != nil {
			log.Warn("查询故障恢复记录失败", zap.Error(err), zap.String("faultId", faultId))
		} else if record != nil {
			record.OperateResult = enums.OperateResultExecuting
			if err := s.faultRecoveryRecordRepo.Update(ctx, record); err != nil {
				log.Error("更新故障恢复记录失败", zap.Error(err), zap.String("faultId", faultId))
			} else {
				log.Info("生成故障恢复操作票，恢复记录操作结果更新为执行中", zap.String("faultId", faultId))
			}
		}
	}
	return nil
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
			ans = updateTime
		}
	}

	// 空就返回 ""，否则转字符串
	if ans == nil {
		return ""
	}
	return ans.Format("2006-01-02 15:04:05.000")
}

// isNewerOperation 判断操作记录a是否比b更新（用于重试去重）：
// 优先比较创建时间，其次操作版本号，最后更新时间
func isNewerOperation(a, b *api.Operation) bool {
	if a.CreateTime != nil && b.CreateTime != nil && !a.CreateTime.Equal(*b.CreateTime) {
		return a.CreateTime.After(*b.CreateTime)
	}
	if a.OperationVersion != b.OperationVersion {
		return a.OperationVersion > b.OperationVersion
	}
	if a.UpdateTime != nil && b.UpdateTime != nil {
		return a.UpdateTime.After(*b.UpdateTime)
	}
	return false
}

// dedupLatestOperations 重试去重：同一设备+同一操作内容+同一操作阶段可能存在多条记录（重试前失败、重试后成功），
// 仅保留最新一条，保持原列表顺序
func dedupLatestOperations(list []*api.Operation) []*api.Operation {
	operationKey := func(o *api.Operation) string {
		return o.OperateArea.String() + ":" + o.DeviceID + ":" + string(o.OperateContent)
	}
	latestMap := make(map[string]*api.Operation)
	for _, o := range list {
		key := operationKey(o)
		if prev, ok := latestMap[key]; !ok || isNewerOperation(o, prev) {
			latestMap[key] = o
		}
	}
	result := make([]*api.Operation, 0, len(list))
	for _, o := range list {
		if latestMap[operationKey(o)] == o {
			result = append(result, o)
		}
	}
	return result
}

// sortByTransferBlockNoAndSeq 按 transferBlockNo 升序，再按 blockOperationSeq 升序
func sortByTransferBlockNoAndSeq(list []*api.Operation) []*api.Operation {
	sort.Slice(list, func(i, j int) bool {
		if list[i].TransferBlockNo != list[j].TransferBlockNo {
			return list[i].TransferBlockNo < list[j].TransferBlockNo
		}
		return list[i].BlockOperationSeq < list[j].BlockOperationSeq
	})
	return list
}

// sortByOpenThenCloseWithTransferBlockNo 按分前合后排序：先按transferBlockNo、blockOperationSeq升序，
// 再分闸(OPEN)操作在前、合闸(CLOSE)操作在后
func sortByOpenThenCloseWithTransferBlockNo(list []*api.Operation) []*api.Operation {
	if len(list) == 0 {
		return list
	}

	// 先按transferBlockNo、blockOperationSeq排序
	sortedBySeq := sortByTransferBlockNoAndSeq(list)

	// 分闸操作 / 合闸操作
	var openList, closeList []*api.Operation
	for _, op := range sortedBySeq {
		switch op.OperateContent {
		case enums.OperateContentOpen:
			openList = append(openList, op)
		case enums.OperateContentClose:
			closeList = append(closeList, op)
		}
	}

	// 合并：分前合后
	result := make([]*api.Operation, 0, len(sortedBySeq))
	result = append(result, openList...)
	result = append(result, closeList...)
	return result
}

// GetOperationTicketSequenceOwn 获取操作票序列
// 逻辑：查询未执行且已选择的操作票，分闸操作排前面，再按 TransferBlockNo 排序，最后去重合并
func (s *faultProcessRecordService) getOperationTicketSequenceOwn(ctx context.Context, faultId string) ([]*api.Operation, error) {
	if strings.TrimSpace(faultId) == "" {
		return nil, errors.New("faultId为空")
	}

	log.Infof("获取操作票序列, faultId: %s", faultId)

	// 1. 查询该 faultId 下所有未执行且已选择的操作票
	operationList, err := s.operationRepo.GetOperationListByFaultId(ctx, faultId)
	if err != nil {
		log.Error("查询未执行操作票失败", zap.Error(err), zap.String("faultId", faultId))
		return nil, errors.WithCode(code.ErrBusinessCode, "查询未执行操作票失败: %v", err)
	}

	// 2. 过滤出未执行(UN_EXECUTE) 且 已选择 的操作票
	var unExecuteOperations []*api.Operation
	for _, op := range operationList {
		if op != nil && op.OperateResult == enums.OperateResultUnExecute && op.BlockSchemeSelected == 1 {
			unExecuteOperations = append(unExecuteOperations, op)
		}
	}
	sort.Slice(unExecuteOperations, func(i, j int) bool {
		return unExecuteOperations[i].BlockOperationSeq < unExecuteOperations[j].BlockOperationSeq
	})

	// 2. 分离分闸操作和非分闸操作
	openOperations := make([]*api.Operation, 0)
	nonOpenOperations := make([]*api.Operation, 0)

	for _, op := range unExecuteOperations {
		if op.OperateContent == enums.OperateContentOpen {
			openOperations = append(openOperations, op)
		} else {
			nonOpenOperations = append(nonOpenOperations, op)
		}
	}

	// 3. 分别按 TransferBlockNo 升序排序
	sort.Slice(openOperations, func(i, j int) bool {
		return openOperations[i].TransferBlockNo < openOperations[j].TransferBlockNo
	})
	sort.Slice(nonOpenOperations, func(i, j int) bool {
		return nonOpenOperations[i].TransferBlockNo < nonOpenOperations[j].TransferBlockNo
	})

	// 4. 合并，确保不重复（Go 中用 map 去重，对应 Java 的 contains + equals）
	seen := make(map[string]struct{}, len(operationList))
	combined := make([]*api.Operation, 0, len(operationList))

	for _, op := range openOperations {
		if _, ok := seen[op.OperationID]; !ok {
			seen[op.OperationID] = struct{}{}
			combined = append(combined, op)
		}
	}
	for _, op := range nonOpenOperations {
		if _, ok := seen[op.OperationID]; !ok {
			seen[op.OperationID] = struct{}{}
			combined = append(combined, op)
		}
	}

	log.Info("获取到已选择操作票数量", zap.Int("count", len(combined)))
	return combined, nil
}
