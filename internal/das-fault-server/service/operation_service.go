// @File operation_service.go
// @Description 操作票服务（对应Java的OperationService）
// @Author  yangdingming
// @Create  2026/5/26

package service

import (
	"context"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/das-go/internal/das-fault-server/enums"
	"git.utapp.cn/das-go/internal/das-fault-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/google/uuid"
)

// OperationService 操作票服务接口
type OperationService interface {
	// WriteOneOnOffRecord 写入单条开关操作记录（对应Java的writeoneonoffRecord）
	WriteOneOnOffRecord(ctx context.Context, faultId, deviceId, devName string, onoff int, actionTime time.Time, operateContent enums.OperateContentEnum, processType enums.ProcessTypeEnum) error
	// FailOperation 将操作票标记为执行失败并记录失败原因（operationId 为空或查无此票时仅记日志）
	FailOperation(ctx context.Context, operationId, reason string)
}

type operationService struct {
	operationRepo store.OperationRepository
}

func newOperationService(operationRepo store.OperationRepository) OperationService {
	return &operationService{
		operationRepo: operationRepo,
	}
}

// WriteOneOnOffRecord 写入单条开关操作记录
func (s *operationService) WriteOneOnOffRecord(ctx context.Context, faultId, deviceId, devName string, onoff int, actionTime time.Time, operateContent enums.OperateContentEnum, processType enums.ProcessTypeEnum) error {
	operation := &api.Operation{
		BaseModel: api.BaseModel{
			CreateTime: &actionTime,
			CreateBy:   "System",
		},
		OperationID:    uuid.New().String(),
		FaultID:        faultId,
		DeviceID:       deviceId,
		DeviceName:     devName,
		MainType:       "",
		SubType:        "",
		OperateContent: operateContent,
		OperateArea:    enums.OperateAreaFaultArea,
		OperateResult:  enums.OperateResultUnExecute,
		IntervalType:   "",
		FeederID:       "",
		WarnMessage:    "warnMessage",
		ProcessType:    processType,
	}

	if err := s.operationRepo.Save(ctx, operation); err != nil {
		log.Errorf("WriteOneOnOffRecord: 保存操作票失败, faultId=%s, deviceId=%s, err=%v", faultId, deviceId, err)
		return errors.WithCode(code.ErrBusinessCode, "WriteOneOnOffRecord,faultId:%s, deviceId:%s 保存操作票失败:%v", faultId, deviceId, err)
	}
	return nil
}

// FailOperation 将操作票标记为执行失败并记录失败原因
func (s *operationService) FailOperation(ctx context.Context, operationId, reason string) {
	if strings.TrimSpace(operationId) == "" {
		log.Warnf("FailOperation: operationId为空，跳过更新")
		return
	}
	operation, err := s.operationRepo.GetByOperationID(ctx, operationId)
	if err != nil || operation == nil {
		log.Errorf("FailOperation: 查询操作票失败, operationId=%s, err=%v", operationId, err)
		return
	}
	operation.OperateResult = enums.OperateResultExecuteFail
	operation.WarnMessage = reason
	if err := s.operationRepo.UpdateOperationList(ctx, []*api.Operation{operation}); err != nil {
		log.Errorf("FailOperation: 更新操作票失败, operationId=%s, err=%v", operationId, err)
	} else {
		log.Infof("FailOperation: 操作票已标记为执行失败, operationId=%s, reason=%s", operationId, reason)
	}
}
