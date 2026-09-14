package service

/**
* @author yangzhao
* @version 1.0
* Create by 2026/5/26
* @description:  故障遥控命令服务（简化Java的FaultServiceStep+FaultRecoveryProcess调用层）
 */

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/das-go/internal/das-fault-server/enums"
	"git.utapp.cn/das-go/internal/das-fault-server/store"
	graphapi "git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

const (
	// FA_YKCMD_UUID_FAULT RedisKey: uuid -> faultId
	FA_YKCMD_UUID_FAULT = "FA_YKCMD_UUID_FAULT:"
	// FA_YKCMD_UUID_CMD RedisKey: uuid -> YkCmdDTO JSON
	FA_YKCMD_UUID_CMD = "FA_YKCMD_UUID_CMD:"
	// FA_YKCMD_LIST RedisKey: faultId -> []uuid JSON
	FA_YKCMD_LIST = "FA_YKCMD_LIST:"
)

// FaultYKService 故障遥控命令服务接口
type FaultYKService interface {
	FaultYKCmd(ctx context.Context, faultID, faultStepType string) (bool, error)
}

type faultYKService struct {
	operationRepo   store.OperationRepository
	faBasicFunction *FaBasicFunction
}

// 内存级UUID映射（简化实现，对应Java的ConcurrentHashMap）
// 如需进程重启后仍可恢复，可迁移至Redis
var (
	ykCmdUUIDFaultMap = make(map[string]string)        // uuid -> faultId
	ykCmdUUIDCmdMap   = make(map[string]*api.YkCmdDTO) // uuid -> YkCmdDTO
	ykCmdListMap      = make(map[string][]string)      // faultId -> []uuid
	ykCmdMutex        sync.RWMutex
)

func newFaultYKService(
	operationRepo store.OperationRepository,
	faBasicFunction *FaBasicFunction,
) FaultYKService {
	return &faultYKService{
		operationRepo:   operationRepo,
		faBasicFunction: faBasicFunction,
	}
}

// FaultYKCmd 故障处理——下发遥控命令（简化版）
// 对应Java: FaultController.faultYKCmd -> FaultServiceStep.faultYKCmd -> FaultRecoveryProcess.faultYKCmd -> sendYkCmdByOperation
func (s *faultYKService) FaultYKCmd(ctx context.Context, faultID, faultStepType string) (bool, error) {
	if strings.TrimSpace(faultID) == "" {
		return false, errors.WithCode(code.ErrBusinessCode, "故障ID不能为空")
	}

	// 1. 查询该故障的所有操作记录
	operations, err := s.operationRepo.GetOperationListByFaultId(ctx, faultID)
	if err != nil {
		log.Error("查询操作记录失败", zap.Error(err), zap.String("faultId", faultID))
		return false, errors.WithCode(code.ErrBusinessCode, "查询操作记录失败: %v", err)
	}
	if len(operations) == 0 {
		log.Error("无法查询到操作记录", zap.String("faultId", faultID))
		return false, errors.WithCode(code.ErrBusinessCode, fmt.Sprintf("无法查询%s的操作记录", faultID))
	}

	// 2. 根据 faultStepType 确定流程类型
	var targetProcessType enums.ProcessTypeEnum
	switch faultStepType {
	case "isolation":
		targetProcessType = enums.ProcessTypeFaultIsolation
	case "loadshift":
		targetProcessType = enums.ProcessTypeLoadShift
	default:
		targetProcessType = enums.ProcessTypeFaultOverview
	}

	// 3. 过滤出目标流程类型的操作
	var typeOperations []*api.Operation
	for _, op := range operations {
		if op != nil && op.ProcessType == targetProcessType {
			typeOperations = append(typeOperations, op)
		}
	}

	if len(typeOperations) == 0 {
		log.Warn("未找到对应流程类型的操作记录", zap.String("faultId", faultID), zap.String("faultStepType", faultStepType))
		return false, errors.WithCode(code.ErrBusinessCode, "未找到对应流程类型的操作记录")
	}

	// 4. 构建 YkCmdDTO 并存储 UUID 映射
	var uuidList []string
	for i, op := range typeOperations {
		ykCmdDTO := s.buildYkCmdDTO(op)

		// 判断是否为当前阶段的最后一个动作
		if i == len(typeOperations)-1 {
			ykCmdDTO.StageEnd = true
		} else if i < len(typeOperations)-1 {
			nextOp := typeOperations[i+1]
			if nextOp.OperateArea != op.OperateArea {
				ykCmdDTO.StageEnd = true
			}
		}

		uuid := ykCmdDTO.UUID
		uuidList = append(uuidList, uuid)

		// 存储映射（对应Java的YK_CMD_UUID_FAULT / YK_CMD_UUID_CMD / YK_CMD_LIST）
		s.storeYkCmdMapping(faultID, uuid, ykCmdDTO)
	}

	// 5. 根据阶段类型选择首个遥控命令并发送
	if faultStepType == "isolation" {
		return s.sendYKCmd(ctx, ykCmdUUIDCmdMap[uuidList[0]])
	}
	if faultStepType == "loadshift" {
		for _, uid := range uuidList {
			dto := ykCmdUUIDCmdMap[uid]
			if dto != nil && dto.MsgType == string(enums.MsgTypeTransferOperation) {
				return s.sendYKCmd(ctx, dto)
			}
		}
	}

	// 默认发送第一个
	return s.sendYKCmd(ctx, ykCmdUUIDCmdMap[uuidList[0]])
}

// buildYkCmdDTO 封装YKCmd对象（对应Java的setYkCmdDTO）
func (s *faultYKService) buildYkCmdDTO(op *api.Operation) *api.YkCmdDTO {
	ykCmdDTO := &api.YkCmdDTO{
		ID:   op.DeviceID,
		Type: 3, // 直接控制
		UUID: uuid.New().String(),
		Name: op.DeviceName,
		Desc: op.OperateContent.Desc(),
	}

	switch op.OperateArea {
	case enums.OperateAreaFaultArea:
		ykCmdDTO.Value = 0
		ykCmdDTO.MsgType = string(enums.MsgTypeFaultIsolationResult)
	case enums.OperateAreaFaultUpstream, enums.OperateAreaFaultDownstream:
		ykCmdDTO.Value = 1
		ykCmdDTO.MsgType = string(enums.MsgTypeTransferOperation)
	}

	return ykCmdDTO
}

// storeYkCmdMapping 存储遥控命令映射到内存（对应Java的ConcurrentHashMap）
func (s *faultYKService) storeYkCmdMapping(faultID, uuid string, dto *api.YkCmdDTO) {
	ykCmdMutex.Lock()
	defer ykCmdMutex.Unlock()

	ykCmdUUIDFaultMap[uuid] = faultID
	ykCmdUUIDCmdMap[uuid] = dto

	if _, ok := ykCmdListMap[faultID]; !ok {
		ykCmdListMap[faultID] = []string{}
	}
	ykCmdListMap[faultID] = append(ykCmdListMap[faultID], uuid)
}

// sendYKCmd 发送单个遥控命令（简化调用层，直接复用FaBasicFunction）
func (s *faultYKService) sendYKCmd(ctx context.Context, ykCmdDTO *api.YkCmdDTO) (bool, error) {
	if ykCmdDTO == nil {
		return false, fmt.Errorf("遥控命令DTO为空")
	}

	log.Info("下发遥控命令",
		zap.String("deviceId", ykCmdDTO.ID),
		zap.String("deviceName", ykCmdDTO.Name),
		zap.Int("type", ykCmdDTO.Type),
		zap.Int("value", ykCmdDTO.Value),
		zap.String("uuid", ykCmdDTO.UUID),
	)

	// 构造SwitchDTO用于复用FaBasicFunction.SendYKCmd
	switchDTO := &graphapi.SwitchDTO{
		ID:   ykCmdDTO.ID,
		Name: ykCmdDTO.Name,
	}

	if err := s.faBasicFunction.SendYKCmd(ctx, switchDTO, ykCmdDTO.Type, ykCmdDTO.Value, "", ykCmdDTO.UUID); err != nil {
		log.Error("发送遥控命令失败", zap.Error(err), zap.String("deviceId", ykCmdDTO.ID))
		return false, errors.WithCode(code.ErrBusinessCode, "发送遥控命令失败: %v", err)
	}

	return true, nil
}

// GetYkCmdByUUID 根据UUID获取存储的遥控命令DTO（供外部如MQTT回调使用）
func GetYkCmdByUUID(uuid string) *api.YkCmdDTO {
	ykCmdMutex.RLock()
	defer ykCmdMutex.RUnlock()
	return ykCmdUUIDCmdMap[uuid]
}

// GetFaultIDByUUID 根据UUID获取关联的故障ID
func GetFaultIDByUUID(uuid string) string {
	ykCmdMutex.RLock()
	defer ykCmdMutex.RUnlock()
	return ykCmdUUIDFaultMap[uuid]
}

// GetUUIDListByFaultID 根据故障ID获取UUID列表
func GetUUIDListByFaultID(faultID string) []string {
	ykCmdMutex.RLock()
	defer ykCmdMutex.RUnlock()
	if list, ok := ykCmdListMap[faultID]; ok {
		result := make([]string, len(list))
		copy(result, list)
		return result
	}
	return nil
}

// ClearYkCmdMapping 清除指定故障ID的遥控命令映射（对应Java的clearYKCMD）
func ClearYkCmdMapping(faultID string) {
	ykCmdMutex.Lock()
	defer ykCmdMutex.Unlock()

	uuids := ykCmdListMap[faultID]
	for _, id := range uuids {
		delete(ykCmdUUIDFaultMap, id)
		delete(ykCmdUUIDCmdMap, id)
	}
	delete(ykCmdListMap, faultID)
}

// jsonMarshal 辅助JSON序列化
func jsonMarshal(v interface{}) string {
	data, _ := json.Marshal(v)
	return string(data)
}
