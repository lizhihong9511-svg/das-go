package service

import (
	"context"
	"encoding/json"
	"fmt"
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

/**
 * @author yangdingming
 * @time 2026/5/22
 * @desc 遥控结果监听服务（对应Java的RemoteControlResultListener）
 * @version 1.0
 */

// MQTT消息类型常量（对应Java的UniversalMsgEnum.MsgType）
const (
	MsgTypeFaultIsolationResult    = "FAULT_ISOLATION_RESULT"
	MsgTypeTransferOperation       = "TRANSFER_OPERATION"
	MsgTypeFaultRecoverySuccess    = "FAULT_RECOVERY_SUCCESS"
	MsgTypeFaultSelfHealingSuccess = "FAULT_SELF_HEALING_SUCCESS"
	MsgTypeFaultSelfHealingFailure = "FAULT_SELF_HEALING_FAILURE"
)

// RemoteControlResultService 遥控结果处理服务接口
type RemoteControlResultService interface {
	HandleRemoteControlResult(msg string) error
}

type remoteControlResultService struct {
	redisClientDB1            *redis.Client
	operationRepo             store.OperationRepository
	faultRecoveryRecordRepo   store.FaultRecoveryRecordRepository
	faBasicFunction           *FaBasicFunction
	topoService               httpclient.TopoAnalysisService
	faultLineConfigService    FaultLineConfigService
	faultProcessRecordService FaultProcessRecordService
	faultAreaColorService     FaultAreaColorService
}

func newRemoteControlResultService(
	operationRepo store.OperationRepository,
	faultRecoveryRecordRepo store.FaultRecoveryRecordRepository,
	faBasicFunction *FaBasicFunction,
	topoService httpclient.TopoAnalysisService,
	faultLineConfigService FaultLineConfigService,
	faultProcessRecordService FaultProcessRecordService,
	faultAreaColorService FaultAreaColorService,
) *remoteControlResultService {

	redisDB1, err := utils.RedisDB("DB1")
	if err != nil {
		log.Error("init redis db1 failed", zap.Error(err))
	}

	return &remoteControlResultService{
		redisClientDB1:            redisDB1,
		operationRepo:             operationRepo,
		faultRecoveryRecordRepo:   faultRecoveryRecordRepo,
		faBasicFunction:           faBasicFunction,
		topoService:               topoService,
		faultLineConfigService:    faultLineConfigService,
		faultProcessRecordService: faultProcessRecordService,
		faultAreaColorService:     faultAreaColorService,
	}
}

// HandleRemoteControlResult 处理遥控返回消息（对应Java的handleRemoteControlResult）
func (s *remoteControlResultService) HandleRemoteControlResult(msg string) error {
	log.Info("----监听到遥控返回消息，完整的信息为：" + msg)

	var resultMsg api.RemoteControlResultMessage
	if err := json.Unmarshal([]byte(msg), &resultMsg); err != nil {
		log.Error("解析遥控返回消息失败", zap.Error(err), zap.String("msg", msg))
		return errors.WithCode(code.ErrBusinessCode, "解析遥控返回消息失败")
	}

	if len(resultMsg.Data) == 0 {
		log.Warn("遥控返回消息data为空")
		return errors.WithCode(code.ErrBusinessCode, "遥控返回消息data为空")
	}

	data := resultMsg.Data[0]
	uuid := data.UUID
	deviceId := data.DeviceID
	faultId := data.FaultID
	result := data.Result
	reason := data.Reason

	// 如果消息不关联故障，直接返回
	if faultId == "" {
		log.Info("----接收到遥控上送非故障消息返回：对应的遥控设备id为 -> " + deviceId + "，原因：" + reason)
		return errors.WithCode(code.ErrBusinessCode, "接收到遥控上送非故障消息返回")
	}

	// 返回原因包含"正在执行"，说明设备仍在执行遥控中，不进行失败逻辑处理
	if strings.Contains(reason, "正在执行") {
		log.Info("----接收到遥控上送故障消息返回：对应的遥控设备id为 -> " + deviceId + "，原因：" + reason + "，不进行失败逻辑处理")
		return nil
	}

	ctx := context.Background()

	// 获取故障相关信息
	//faultRecordTable := utils.GetSingleFaultRecordTable(ctx, faultId, s.redisClientDB1)
	deviceInfo, err := s.topoService.QuerySingleNode(ctx, deviceId)
	if err != nil {
		log.Error("查询设备信息失败", zap.Error(err), zap.String("deviceId", deviceId))
	}
	if deviceInfo == nil {
		deviceInfo = &graphapi.NodeDTO{ID: deviceId, Name: deviceId}
	}

	log.Info("----接收到遥控返回消息：对应的遥控设备id为 -> " + deviceId + "；名称为 -> " + deviceInfo.Name + "；故障ID -> " + faultId)

	// 查询当前操作票
	currentOperation, err := s.operationRepo.GetByOperationID(ctx, uuid)
	if err != nil {
		log.Warn("未找到对应的操作票，设备ID: "+deviceId+"，故障ID: "+faultId, zap.Error(err))
		return errors.WithCode(code.ErrBusinessCode, "未找到对应的操作票，设备ID: "+deviceId+"，故障ID: "+faultId)
	}
	if currentOperation == nil {
		log.Warn("未找到对应的操作票，设备ID: " + deviceId + "，故障ID: " + faultId)
		return errors.WithCode(code.ErrBusinessCode, "未找到对应的操作票，设备ID: "+deviceId+"，故障ID: "+faultId)
	}

	// 根据遥控结果更新操作票状态
	if result == 1 {
		currentOperation.OperateResult = enums.OperateResultExecuted
	} else {
		currentOperation.OperateResult = enums.OperateResultExecuteFail
	}
	now := time.Now()
	currentOperation.UpdateTime = &now
	currentOperation.ControlResults = 1
	currentOperation.WarnMessage = reason
	if err := s.operationRepo.UpdateOperationList(ctx, []*api.Operation{currentOperation}); err != nil {
		log.Error("更新操作票状态失败", zap.Error(err), zap.String("operationId", uuid))
	}

	faultProcessMessage := api.FaultProcessMessage{
		SendTime: time.Now(),
		Result:   result,
	}

	// 根据操作类型向前端推送MQTT消息
	if currentOperation.ProcessType == enums.ProcessTypeFaultIsolation {
		faultProcessMessage.Data = api.FaultProcessMessageData{
			FaultID:      faultId,
			ProcessID:    uuid,
			DeviceName:   deviceInfo.Name,
			DeviceMrid:   deviceInfo.ID,
			ProcessStage: MsgTypeFaultIsolationResult,
		}
		s.publishMQTTMsg(fmt.Sprintf("/UIOT/FAULT_NEWRECOVERY/%s/%s", MsgTypeFaultIsolationResult, deviceId), faultProcessMessage)
		log.Info("----给前端发送隔离操作结果MQTT消息，设备名称为：" + deviceInfo.Name)
	} else if currentOperation.ProcessType == enums.ProcessTypeLoadShift {
		faultProcessMessage.Data = api.FaultProcessMessageData{
			FaultID:      faultId,
			ProcessID:    uuid,
			DeviceName:   deviceInfo.Name,
			DeviceMrid:   deviceInfo.ID,
			ProcessStage: MsgTypeTransferOperation,
		}
		s.publishMQTTMsg(fmt.Sprintf("/UIOT/FAULT_NEWRECOVERY/%s/%s", MsgTypeTransferOperation, deviceId), faultProcessMessage)
		log.Info("----给前端发送转供操作结果MQTT消息，设备名称为：" + deviceInfo.Name)
	} else if currentOperation.ProcessType == enums.ProcessTypeFaultRecovery {
		faultProcessMessage.Data = api.FaultProcessMessageData{
			FaultID:      faultId,
			ProcessID:    uuid,
			DeviceName:   deviceInfo.Name,
			DeviceMrid:   deviceInfo.ID,
			ProcessStage: MsgTypeFaultRecoverySuccess,
		}
		s.publishMQTTMsg(fmt.Sprintf("/UIOT/FAULT_NEWRECOVERY/%s/%s", MsgTypeFaultRecoverySuccess, deviceId), faultProcessMessage)
		log.Info("----给前端发送恢复操作结果MQTT消息，设备名称为：" + deviceInfo.Name)
	}

	// 根据遥控结果处理后续逻辑
	if result == 1 {
		s.handleSuccessfulControl(ctx, faultId, deviceInfo, currentOperation, faultProcessMessage)
	} else {
		s.handleFailedControl(ctx, faultId, deviceId, deviceInfo, currentOperation, result, faultProcessMessage)
	}

	return nil
}

// handleSuccessfulControl 遥控成功时的处理逻辑
func (s *remoteControlResultService) handleSuccessfulControl(ctx context.Context, faultId string, deviceInfo *graphapi.NodeDTO, currentOperation *api.Operation, faultProcessMessage api.FaultProcessMessage) {
	deviceId := deviceInfo.ID
	log.Info("遥控成功，设备ID: " + deviceId + "，故障ID: " + faultId)

	remainingOperations, err := s.getOperationTicketSequence(ctx, faultId)
	if err != nil {
		log.Error("获取操作票序列失败", zap.Error(err), zap.String("faultId", faultId))
		return
	}
	log.Info("获取到操作票序列", zap.Int("count", len(remainingOperations)))

	faultRecordTable := utils.GetSingleFaultRecordTable(ctx, faultId, s.redisClientDB1)
	expandIsolation := faultRecordTable.ExpandIsolation

	if len(remainingOperations) == 0 {
		log.Info("----故障 " + faultId + " 的所有操作已完成，剩余操作数为 0")

		// 固化转供方案
		s.fixTransferScheme(ctx, faultId)

		tryReleaseFeederLock(ctx, s.redisClientDB1, s.topoService, faultId, faultRecordTable.FeederID)
		// 更新故障记录，标记已解除故障区间
		faultRecord := map[string]interface{}{
			"ziyusuccess": "1",
		}
		_ = utils.SetFaultRecordTable(ctx, faultId, faultRecord, s.redisClientDB1)

		faultRecoveryRecord, err := s.faultRecoveryRecordRepo.GetFaultRecoveryRecordByFaultId(ctx, faultId)
		if err != nil {
			log.Error("查询故障自愈记录失败", zap.Error(err), zap.String("faultId", faultId))
		}
		if faultRecoveryRecord != nil {
			now := time.Now()
			faultRecoveryRecord.FinishTime = &now
			faultRecoveryRecord.OperateResult = enums.OperateResultExecuted
			if err := s.faultRecoveryRecordRepo.Update(ctx, faultRecoveryRecord); err != nil {
				log.Error("更新故障自愈记录失败", zap.Error(err), zap.String("faultId", faultId))
			}
		}

		// 向前端推送故障自愈成功的消息
		faultProcessMessage.Data = api.FaultProcessMessageData{
			FaultID:      faultId,
			ProcessID:    currentOperation.OperationID,
			DeviceName:   deviceInfo.Name,
			DeviceMrid:   deviceInfo.ID,
			ProcessStage: MsgTypeFaultRecoverySuccess,
		}
		s.publishMQTTMsg(fmt.Sprintf("/UIOT/FAULT_NEWRECOVERY/%s/%s", MsgTypeFaultSelfHealingSuccess, deviceId), faultProcessMessage)
		log.Info("----给前端发送故障自愈成功结果MQTT消息，设备名称为：" + deviceInfo.Name)

		topoSet, err := s.faultAreaColorService.GetAreaColor(ctx, faultId, 4)
		if err != nil {
			log.Error("获取故障区域颜色失败", zap.Error(err), zap.String("faultId", faultId))
		}
		devSet := make(map[string]*graphapi.SwitchDTO)
		for _, id := range topoSet {
			devSet[id] = &graphapi.SwitchDTO{ID: id}
		}
		areaInfoKey := constant.FA_AREA_AREAINFO + faultId
		areaInfoData := make(map[string]interface{})
		for k, v := range map[string][]*graphapi.SwitchDTO{
			"faultLoadDEV": switchDTOMapToSlice(devSet),
		} {
			jsonBytes, _ := json.Marshal(v)
			areaInfoData[k] = string(jsonBytes)
		}
		if err := s.redisClientDB1.HSet(ctx, areaInfoKey, areaInfoData).Err(); err != nil {
			log.Error("保存故障区域信息失败", zap.Error(err), zap.String("faultId", faultId))
		}
	} else {
		if expandIsolation == 1 {
			return
		}
		// 检查故障执行方式，单步执行不自动下发后续操作
		executeMethodStr, err := s.redisClientDB1.Get(ctx, constant.FA_EXECUTE_TYPE+faultId).Result()
		if err == nil && executeMethodStr != "" {
			if executeMethod, err := strconv.Atoi(executeMethodStr); err == nil && executeMethod == 1 {
				log.Info("----故障 " + faultId + " 执行方式为单步执行，不进行后续操作")
				return
			}
		}
		// 上下游流水线相互隔离：下一票优先取当前操作同侧（上游/下游）的票，本侧无票才回退全局第一张
		nextOperation := s.pickNextOperation(remainingOperations, currentOperation)
		if nextOperation == nil {
			return
		}
		log.Info("准备执行下一个操作", zap.String("deviceId", nextOperation.DeviceID),
			zap.String("operateContent", string(nextOperation.OperateContent)),
			zap.String("operateArea", nextOperation.OperateArea.String()))

		// 目标流水线（同区域或同侧）内存在失败票（该侧冻结，等待人工处理）或执行中票（等待其遥控回调推进）时不自动下发，
		// 保证各侧"先隔离后转供"的侧内顺序，且一侧的失败/执行状态不影响另一侧
		operationList, err := s.operationRepo.GetOperationListByFaultId(ctx, faultId)
		if err != nil {
			log.Error("查询操作票失败", zap.Error(err), zap.String("faultId", faultId))
		}
		pipelineBusy := false
		for _, blocking := range operationList {
			if blocking == nil {
				continue
			}
			if (blocking.OperateResult == enums.OperateResultExecuteFail || blocking.OperateResult == enums.OperateResultExecuting) &&
				samePipeline(blocking.OperateArea, nextOperation.OperateArea) {
				pipelineBusy = true
				break
			}
		}
		if pipelineBusy {
			log.Info("----故障 " + faultId + " 目标流水线[" + nextOperation.OperateArea.String() + "]存在失败或执行中的操作票，暂不自动执行下一票[" + nextOperation.OperationID + "]")
			return
		}

		switchDTO := &graphapi.SwitchDTO{
			ID:   nextOperation.DeviceID,
			Name: nextOperation.DeviceName,
		}

		// 更新操作票状态为执行中
		t := time.Now()
		nextOperation.OperateResult = enums.OperateResultExecuting
		nextOperation.UpdateTime = &t
		if err := s.operationRepo.UpdateOperationList(ctx, []*api.Operation{nextOperation}); err != nil {
			log.Error("更新下一操作票状态失败", zap.Error(err), zap.String("operationId", nextOperation.OperationID))
		}
		faultRecoveryRecord, err := s.faultRecoveryRecordRepo.GetFaultRecoveryRecordByFaultId(ctx, faultId)
		if err != nil {
			log.Error("查询故障自愈记录失败", zap.Error(err), zap.String("faultId", faultId))
		}
		if faultRecoveryRecord != nil {
			faultRecoveryRecord.OperateResult = enums.OperateResultExecuting
			if err := s.faultRecoveryRecordRepo.Update(ctx, faultRecoveryRecord); err != nil {
				log.Error("更新故障自愈记录失败", zap.Error(err), zap.String("faultId", faultId))
			}
		}

		// 发送遥控命令
		controlValue := 0
		if nextOperation.OperateContent == enums.OperateContentClose {
			controlValue = 1
		}
		if err := s.faBasicFunction.SendYKCmd(ctx, switchDTO, 3, controlValue, faultId, nextOperation.OperationID); err != nil {
			log.Error("发送遥控命令失败", zap.Error(err), zap.String("deviceId", switchDTO.ID))
		}

		log.Info("----遥控命令已下发，设备[" + switchDTO.Name + "]，操作[" + string(nextOperation.OperateContent) + "]")
	}
}

// pickNextOperation 选取下一张待执行操作票（上下游流水线相互隔离）：
// 1. 与当前成功操作同区域（operateArea 完全相同）的票优先；
// 2. 其次取同侧（上游=FAULT_UP_ISOLATION/FAULT_UPSTREAM，下游=FAULT_DOWN_ISOLATION/FAULT_DOWNSTREAM）的票，
// 实现"上游隔离→上游转供"的侧内流转，不涉及另一侧；
// 3. 本侧已无待执行票时回退全局第一张，用于启动另一侧流水线（另一侧的后续推进由其自身的遥控结果回调触发）。
func (s *remoteControlResultService) pickNextOperation(remainingOperations []*api.Operation, currentOperation *api.Operation) *api.Operation {
	if len(remainingOperations) == 0 {
		return nil
	}
	currentArea := currentOperation.OperateArea
	// 同区域优先
	for _, op := range remainingOperations {
		if op != nil && op.OperateArea == currentArea {
			return op
		}
	}
	// 同侧（同为上游或同为下游）次之
	currentSide := sideOf(currentArea)
	if currentSide != 0 {
		for _, op := range remainingOperations {
			if op != nil && sideOf(op.OperateArea) == currentSide {
				return op
			}
		}
	}
	// 回退全局第一张
	return remainingOperations[0]
}

// sideOf 操作区域的上下游归属：1=上游，-1=下游，0=无上下游属性
func sideOf(area enums.OperateAreaEnum) int {
	if area == enums.OperateAreaFaultUpIsolation || area == enums.OperateAreaFaultUpstream {
		return 1
	}
	if area == enums.OperateAreaFaultDownIsolation || area == enums.OperateAreaFaultDownstream {
		return -1
	}
	return 0
}

// samePipeline 两个操作是否属于同一条流水线：区域完全相同，或同属上游/下游。
// 无上下游属性的区域（FAULT_AREA、FAULT_ISOLATION、POWER_LOSS_INTERVAL、INDEPENDENT_POWER_SUPPLY）仅区域完全相同时才算
func samePipeline(areaA, areaB enums.OperateAreaEnum) bool {
	if areaA == areaB {
		return true
	}
	sideA := sideOf(areaA)
	sideB := sideOf(areaB)
	return sideA != 0 && sideA == sideB
}

// fixTransferScheme 固化转供方案（对应Java的fixTransferScheme）
func (s *remoteControlResultService) fixTransferScheme(ctx context.Context, faultId string) {
	defer func() {
		if r := recover(); r != nil {
			log.Error("故障 "+faultId+" 转供方案固化失败", zap.Any("panic", r))
		}
	}()

	// 查询该故障下已选择的转供操作
	operationList, err := s.operationRepo.GetOperationListByFaultId(ctx, faultId)
	if err != nil {
		log.Error("查询操作票失败", zap.Error(err), zap.String("faultId", faultId))
		return
	}
	var transferOperations []*api.Operation
	for _, op := range operationList {
		if op != nil && op.ProcessType == enums.ProcessTypeLoadShift && op.BlockSchemeSelected == 1 {
			transferOperations = append(transferOperations, op)
		}
	}
	if len(transferOperations) == 0 {
		log.Info("----故障 " + faultId + " 没有转供操作，不进行转供方案固化")
		return
	}
	for _, op := range transferOperations {
		if op.OperateResult != enums.OperateResultExecuted {
			log.Info("----故障 " + faultId + " 转供的操作未全部执行完毕，不进行转供方案固化")
			return
		}
	}
	blockSchemeNos := make([]string, 0)
	for _, op := range transferOperations {
		blockSchemeNos = append(blockSchemeNos, op.BlockSchemeNo)
	}
	log.Info("----故障 "+faultId+" 转供方案固化，转供块内方案号（blockSchemeNo）", zap.Strings("blockSchemeNos", blockSchemeNos))

	// 转供区域编号
	transferAreaNo := -1
	for _, blockSchemeNo := range blockSchemeNos {
		valStr, err := s.redisClientDB1.Get(ctx, blockSchemeNo).Result()
		if err != nil {
			log.Warn("----故障 " + faultId + " 转供方案固化失败，Redis中不存在该转供方案key: " + blockSchemeNo)
			continue
		}
		var dto api.LoadTransferAnalysisDTO
		if err := json.Unmarshal([]byte(valStr), &dto); err != nil {
			log.Warn("Redis中的数据类型不正确，key: " + blockSchemeNo)
			continue
		}
		transferAreaNo = dto.TransferAreaNo
		log.Info("----故障 "+faultId+" 转供方案固化，转供区域编号（transferAreaNo）", zap.Int("transferAreaNo", transferAreaNo))
	}
	// operation -> blockSchemeNo -> transferAreaPlanNo -> transferAreaNo -> list -> isFixedLine为true
	// 从Redis获取转供方案key集合
	schemeSetKey := fmt.Sprintf("%s:%s", constant.FA_LOAD_TRANSFER_SCHEME, faultId)
	schemeKeys, err := s.redisClientDB1.SMembers(ctx, schemeSetKey).Result()
	if err != nil {
		log.Error("获取Redis方案集合失败", zap.Error(err), zap.String("faultId", faultId))
		return
	}
	for _, key := range schemeKeys {
		valStr, err := s.redisClientDB1.Get(ctx, key).Result()
		if err != nil {
			log.Warn("----故障 " + faultId + " 转供方案固化失败，不存在该转供方案key: " + key)
			continue
		}
		var dto api.LoadTransferAnalysisDTO
		if err := json.Unmarshal([]byte(valStr), &dto); err != nil {
			log.Warn("Redis数据类型转换错误，key: " + key)
			continue
		}
		if dto.TransferAreaNo == transferAreaNo {
			dto.IsFixedLine = true
			jsonBytes, err := json.Marshal(dto)
			if err != nil {
				log.Error("序列化转供方案失败", zap.Error(err), zap.String("key", key))
				continue
			}
			if err := s.redisClientDB1.Set(ctx, key, string(jsonBytes), 0).Err(); err != nil {
				log.Error("更新转供方案失败", zap.Error(err), zap.String("key", key))
				continue
			}
			log.Info("方案固化完成，" + dto.SeqNo)
		}
	}
}

// handleFailedControl 遥控失败时的处理逻辑
func (s *remoteControlResultService) handleFailedControl(ctx context.Context, faultId, deviceId string, deviceInfo *graphapi.NodeDTO, currentOperation *api.Operation, result int, faultProcessMessage api.FaultProcessMessage) {
	log.Info("----开关 " + deviceInfo.Name + " 遥控失败")

	// 获取故障自愈记录表，更新为执行失败
	faultRecoveryRecord, err := s.faultRecoveryRecordRepo.GetFaultRecoveryRecordByFaultId(ctx, faultId)
	if err != nil {
		log.Error("查询故障自愈记录失败", zap.Error(err), zap.String("faultId", faultId))
	}
	if faultRecoveryRecord != nil {
		now := time.Now()
		faultRecoveryRecord.FinishTime = &now
		faultRecoveryRecord.OperateResult = enums.OperateResultExecuteFail
		if err := s.faultRecoveryRecordRepo.Update(ctx, faultRecoveryRecord); err != nil {
			log.Error("更新故障自愈记录失败", zap.Error(err), zap.String("faultId", faultId))
		}
		log.Info("----故障 " + faultId + " 遥控失败，更新故障自愈记录表")
	}

	faultRecordTable := utils.GetSingleFaultRecordTable(ctx, faultId, s.redisClientDB1)
	faultConfigParamDTO := &api.FaultConfigParamDTO{LineID: faultRecordTable.FeederID}
	lineCfg, err := s.faultLineConfigService.GetLineCfg(ctx, faultConfigParamDTO)
	if err != nil {
		log.Error("获取线路配置失败", zap.Error(err), zap.String("faultId", faultId))
	}
	if lineCfg == nil {
		lineCfg = &api.FaultConfigVO{}
	}

	// 将遥控失败的设备ID存入Redis
	redisKey := constant.FA_CONTROL_FAILSUDEV + faultId
	// 检查设备是否已有失败记录，如果没有则初始化为0
	currentCountStr, err := s.redisClientDB1.HGet(ctx, redisKey, deviceInfo.ID).Result()
	currentCount := 0
	if err == nil && currentCountStr != "" {
		if c, err := strconv.Atoi(currentCountStr); err == nil {
			currentCount = c + 1
		} else {
			currentCount = 1
		}
	}
	// 失败次数存入Redis
	s.redisClientDB1.HSet(ctx, redisKey, deviceId, strconv.Itoa(currentCount))

	devRemoteControlTimes := 3
	if lineCfg.FaDownRecoveryDTO != nil && lineCfg.AutoProcessDTO != nil {
		devRemoteControlTimes = lineCfg.AutoProcessDTO.DevRemoteControlTimes
	}
	if currentCount >= devRemoteControlTimes {
		failDevKey := constant.FA_CONTROL_FAILDEV + faultId
		s.redisClientDB1.SAdd(ctx, failDevKey, deviceId)
		log.Info("遥控失败超过" + strconv.Itoa(devRemoteControlTimes) + "次，终止遥控，故障ID: " + faultId)
		return
	}

	faRecordKey := constant.FA_RECORD + faultId
	s.redisClientDB1.HSet(ctx, faRecordKey, "expandIsolation", "1")

	// 向前端推送故障自愈失败消息
	faultProcessMessage.Data = api.FaultProcessMessageData{
		FaultID:      faultId,
		ProcessID:    currentOperation.OperationID,
		DeviceName:   deviceInfo.Name,
		DeviceMrid:   deviceInfo.ID,
		ProcessStage: MsgTypeFaultRecoverySuccess,
	}
	s.publishMQTTMsg(fmt.Sprintf("/UIOT/FAULT_NEWRECOVERY/%s/%s", MsgTypeFaultSelfHealingFailure, deviceId), faultProcessMessage)
	log.Info("----给前端发送遥控失败结果MQTT消息，设备名称为：" + deviceInfo.Name)

	// 检查线路配置中的隔离失败策略
	func() {
		defer func() {
			if r := recover(); r != nil {
				log.Error("处理遥控失败策略时发生异常", zap.String("faultId", faultId), zap.Any("panic", r))
			}
		}()
		if currentOperation.ProcessType != enums.ProcessTypeFaultIsolation {
			return
		}
		if lineCfg.FaDownRecoveryDTO != nil && lineCfg.FaDownRecoveryDTO.IsolateFailStrategy == enums.IsolateFailStrategyAutoToManual {
			// 配置为自动转手动，推送消息转为人工处理
			s.redisClientDB1.HSet(ctx, faRecordKey, "isautos", "1")

			manualModeMsg := struct {
				FaultID  string `json:"faultId"`
				Code     string `json:"code"`
				SendTime string `json:"sendTime"`
				Result   int    `json:"result"`
			}{
				FaultID:  faultId,
				Code:     "MANUAL_MODE",
				SendTime: time.Now().Format("2006-01-02 15:04:05"),
				Result:   result,
			}
			s.publishMQTTMsg("/UIOT/FAULT_NEWEXECUTE/MANUAL_MODE", manualModeMsg)

			log.Info("隔离遥控失败，根据配置转为人工处理模式，故障ID: " + faultId)
		} else {
			// 扩大隔离范围，重新生成转供方案
			log.Info("隔离遥控失败，执行扩大隔离策略，故障ID: " + faultId)
			// 重新创建故障转供计算
			if err := s.faultProcessRecordService.LoadTransfer(ctx, faultId); err != nil {
				log.Error("重新创建故障转供计算失败", zap.Error(err), zap.String("faultId", faultId))
			}
			if _, err := s.faultProcessRecordService.ExecuteScheme(ctx, faultId, 2); err != nil {
				log.Error("执行转供方案失败", zap.Error(err), zap.String("faultId", faultId))
			}
		}
	}()

	// 检查线路配置中的转供失败策略
	func() {
		defer func() {
			if r := recover(); r != nil {
				log.Error("处理转供遥控失败策略时发生异常", zap.String("faultId", faultId), zap.Any("panic", r))
			}
		}()
		if currentOperation.ProcessType != enums.ProcessTypeLoadShift {
			return
		}
		if lineCfg.FaDownRecoveryDTO != nil && lineCfg.FaDownRecoveryDTO.TransferFailStrategy == enums.TransferFailStrategyAutoToManual {
			// 配置为自动转手动，推送消息转为人工处理
			s.redisClientDB1.HSet(ctx, faRecordKey, "isautos", "1")

			manualModeMsg := struct {
				FaultID  string `json:"faultId"`
				Code     string `json:"code"`
				SendTime string `json:"sendTime"`
				Result   int    `json:"result"`
			}{
				FaultID:  faultId,
				Code:     "MANUAL_MODE",
				SendTime: time.Now().Format("2006-01-02 15:04:05"),
				Result:   result,
			}
			s.publishMQTTMsg("/UIOT/FAULT_NEWEXECUTE/MANUAL_MODE", manualModeMsg)

			log.Info("隔离遥控失败，根据配置转为人工处理模式，故障ID: " + faultId)
		} else {
			// 扩大隔离范围，重新生成转供方案
			log.Info("转供遥控失败，执行多次转供策略，故障ID: " + faultId)
			// 设置扩大隔离标志
			loadfailsu := 0
			hasKey, _ := s.redisClientDB1.HExists(ctx, faRecordKey, "loadfailsu").Result()
			if hasKey {
				valStr, _ := s.redisClientDB1.HGet(ctx, faRecordKey, "loadfailsu").Result()
				loadfailsu = getIntData(valStr) + 1
			} else {
				loadfailsu = 1
			}
			s.redisClientDB1.HSet(ctx, faRecordKey, "loadfailsu", strconv.Itoa(loadfailsu))

			transferRetryTimes := 3
			if lineCfg.FaDownRecoveryDTO != nil {
				transferRetryTimes = lineCfg.FaDownRecoveryDTO.TransferRetryTimes
			}
			if loadfailsu >= transferRetryTimes {
				log.Info("负荷转供超过" + strconv.Itoa(transferRetryTimes) + "次，终止负荷转供，故障ID: " + faultId)
				return
			}
			// 重新创建故障转供计算
			if err := s.faultProcessRecordService.LoadTransfer(ctx, faultId); err != nil {
				log.Error("重新创建故障转供计算失败", zap.Error(err), zap.String("faultId", faultId))
			}
			if _, err := s.faultProcessRecordService.ExecuteScheme(ctx, faultId, 2); err != nil {
				log.Error("执行转供方案失败", zap.Error(err), zap.String("faultId", faultId))
			}
		}
	}()
}

// getOperationTicketSequence 获取操作票序列（对应Java的getOperationTicketSequence）
func (s *remoteControlResultService) getOperationTicketSequence(ctx context.Context, faultId string) ([]*api.Operation, error) {
	if strings.TrimSpace(faultId) == "" {
		return nil, fmt.Errorf("faultId为空")
	}
	log.Info("获取操作票序列", zap.String("faultId", faultId))

	operationList, err := s.operationRepo.GetOperationListByFaultId(ctx, faultId)
	if err != nil {
		log.Error("查询操作票失败", zap.Error(err), zap.String("faultId", faultId))
		return nil, err
	}

	// 过滤出未执行且已选择的操作票
	var unExecuteOperations []*api.Operation
	for _, op := range operationList {
		if op != nil && op.OperateResult == enums.OperateResultUnExecute && op.BlockSchemeSelected == 1 {
			unExecuteOperations = append(unExecuteOperations, op)
		}
	}

	result := s.sortByOpenThenCloseWithTransferBlockNo(unExecuteOperations)
	log.Info("获取到未执行操作票数量", zap.Int("count", len(result)))
	return result, nil
}

// sortByOpenThenCloseWithTransferBlockNo 按分前合后排序，同时按transferBlockNo、blockOperationSeq排序
func (s *remoteControlResultService) sortByOpenThenCloseWithTransferBlockNo(operations []*api.Operation) []*api.Operation {
	if len(operations) == 0 {
		return []*api.Operation{}
	}

	// 先按transferBlockNo、blockOperationSeq排序
	sortedBySeq := make([]*api.Operation, len(operations))
	copy(sortedBySeq, operations)
	sort.Slice(sortedBySeq, func(i, j int) bool {
		if sortedBySeq[i].TransferBlockNo != sortedBySeq[j].TransferBlockNo {
			return sortedBySeq[i].TransferBlockNo < sortedBySeq[j].TransferBlockNo
		}
		return sortedBySeq[i].BlockOperationSeq < sortedBySeq[j].BlockOperationSeq
	})

	// 分闸操作
	openList := make([]*api.Operation, 0)
	// 合闸操作
	closeList := make([]*api.Operation, 0)
	for _, op := range sortedBySeq {
		if op.OperateContent == enums.OperateContentOpen {
			openList = append(openList, op)
		} else {
			closeList = append(closeList, op)
		}
	}

	// 合并：分前合后
	result := make([]*api.Operation, 0, len(openList)+len(closeList))
	result = append(result, openList...)
	result = append(result, closeList...)
	return result
}

// publishMQTTMsg 发布MQTT消息（支持任意可JSON序列化的消息体）
func (s *remoteControlResultService) publishMQTTMsg(topic string, msg any) {
	if mqttclient.Cli == nil || mqttclient.Cli.Client == nil {
		log.Warn("MQTT客户端未初始化，跳过消息发布")
		return
	}
	payload, err := json.Marshal(msg)
	if err != nil {
		log.Error("序列化MQTT消息失败", zap.Error(err))
		return
	}
	if token := mqttclient.Cli.Publish(topic, 0, false, payload); token.Wait() && token.Error() != nil {
		log.Error("发布MQTT消息失败", zap.Error(token.Error()), zap.String("topic", topic))
	} else {
		log.Info("发布MQTT消息成功", zap.String("topic", topic))
	}
}

// tryReleaseFeederLock 尝试释放馈线锁定
func tryReleaseFeederLock(ctx context.Context, redisClient *redis.Client, topoService httpclient.TopoAnalysisService, faultId, feederId string) {
	if feederId == "" {
		return
	}
	func() {
		defer func() {
			if r := recover(); r != nil {
				log.Error("释放故障馈线锁定失败", zap.String("faultId", faultId), zap.Any("panic", r))
			}
		}()
		adjacentFeeds, err := topoService.QueryAdjacentFaGraphAndFeederTopology(ctx, feederId)
		if err != nil {
			log.Error("释放故障馈线锁定失败", zap.String("faultId", faultId), zap.Error(err))
			return
		}
		lockedFeeders := make(map[string]struct{})
		for _, v := range adjacentFeeds {
			lockedFeeders[v] = struct{}{}
		}
		lockedFeeders[feederId] = struct{}{}
		var delKeys []string
		for k := range lockedFeeders {
			delKeys = append(delKeys, k)
		}
		if len(delKeys) > 0 {
			if err := redisClient.HDel(ctx, constant.FA_LOCK_DEALFEEDS, delKeys...).Err(); err != nil {
				log.Error("删除馈线锁定失败", zap.Error(err), zap.String("faultId", faultId))
			}
		}
		log.Info("故障操作完成，已释放馈线锁定", zap.String("faultId", faultId), zap.Any("lockedFeeders", lockedFeeders))
	}()
}
