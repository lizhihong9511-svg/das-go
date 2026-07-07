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

	ctx := context.Background()

	// 获取故障相关信息
	faultRecordTable := utils.GetSingleFaultRecordTable(ctx, faultId, s.redisClientDB1)
	deviceInfo, err := s.topoService.QuerySingleNode(faultRecordTable.GraphID, map[string]string{"id": deviceId})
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

			// 向前端推送故障自愈成功的消息
			faultProcessMessage.Data = api.FaultProcessMessageData{
				FaultID:      faultId,
				ProcessID:    currentOperation.OperationID,
				DeviceName:   deviceInfo.Name,
				DeviceMrid:   deviceInfo.ID,
				ProcessStage: MsgTypeFaultSelfHealingSuccess,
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
		}
	} else {
		if expandIsolation == 1 {
			return
		}
		// 还有未执行的操作，按顺序执行下一个操作
		nextOperation := remainingOperations[0]
		log.Info("准备执行下一个操作", zap.String("deviceId", nextOperation.DeviceID), zap.String("operateContent", string(nextOperation.OperateContent)))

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

		// 发送遥控命令
		controlValue := 0
		if nextOperation.OperateContent == enums.OperateContentClose {
			controlValue = 1
		}
		if err := s.faBasicFunction.SendYKCmd(switchDTO, 3, controlValue, faultId, nextOperation.OperationID); err != nil {
			log.Error("发送遥控命令失败", zap.Error(err), zap.String("deviceId", switchDTO.ID))
		}

		log.Info("----遥控命令已下发，设备[" + switchDTO.Name + "]，操作[" + string(nextOperation.OperateContent) + "]")
	}
}

// handleFailedControl 遥控失败时的处理逻辑
func (s *remoteControlResultService) handleFailedControl(ctx context.Context, faultId, deviceId string, deviceInfo *graphapi.NodeDTO, currentOperation *api.Operation, result int, faultProcessMessage api.FaultProcessMessage) {
	log.Info("----开关 " + deviceInfo.Name + " 遥控失败")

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
	redisKey := constant.FA_CONTROL_FAILDEV + ":" + faultId
	currentCountStr, err := s.redisClientDB1.HGet(ctx, redisKey, deviceInfo.ID).Result()
	currentCount := 0
	if err == nil && currentCountStr != "" {
		if c, err := strconv.Atoi(currentCountStr); err == nil {
			currentCount = c + 1
		} else {
			currentCount = 1
		}
	} else {
		currentCount = 1
	}
	s.redisClientDB1.HSet(ctx, redisKey, deviceId, strconv.Itoa(currentCount))

	devRemoteControlTimes := 3
	if lineCfg.AutoProcessDTO != nil {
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
	if lineCfg.FaDownRecoveryDTO != nil && lineCfg.FaDownRecoveryDTO.IsolateFailStrategy == enums.IsolateFailStrategyAutoToManual &&
		currentOperation.ProcessType == enums.ProcessTypeFaultIsolation {
		// 配置为自动转手动
		s.redisClientDB1.HSet(ctx, faRecordKey, "isautos", "1")
		log.Info("隔离遥控失败，根据配置转为人工处理模式，故障ID: " + faultId)
	} else {
		// 扩大隔离范围，重新生成转供方案
		log.Info("隔离遥控失败，执行扩大隔离策略，故障ID: " + faultId)
		if err := s.faultProcessRecordService.LoadTransfer(ctx, faultId); err != nil {
			log.Error("重新创建故障转供计算失败", zap.Error(err), zap.String("faultId", faultId))
		}
		if _, err := s.faultProcessRecordService.ExecuteScheme(ctx, faultId, 2); err != nil {
			log.Error("执行转供方案失败", zap.Error(err), zap.String("faultId", faultId))
		}
	}

	// 检查线路配置中的转供失败策略
	if lineCfg.FaDownRecoveryDTO != nil && lineCfg.FaDownRecoveryDTO.TransferFailStrategy == enums.TransferFailStrategyAutoToManual &&
		currentOperation.ProcessType == enums.ProcessTypeLoadShift {
		// 配置为自动转手动
		s.redisClientDB1.HSet(ctx, faRecordKey, "isautos", "1")
		log.Info("转供遥控失败，根据配置转为人工处理模式，故障ID: " + faultId)
	} else {
		// 扩大隔离范围，重新生成转供方案
		log.Info("转供遥控失败，执行多次转供策略，故障ID: " + faultId)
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

// publishMQTTMsg 发布MQTT消息
func (s *remoteControlResultService) publishMQTTMsg(topic string, msg api.FaultProcessMessage) {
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
		adjacentFeeds, err := topoService.QueryAdjacentFaGraphAndFeederTopology(feederId)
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
