package database

import (
	"context"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/das-go/internal/das-fault-server/enums"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

/**
 * @author wangshuo1
 * @time 2026/5/21 14:00
 * @desc
 * @version 1.0
 */

type OperationRepository struct {
	db *gorm.DB
}

// NewOperationRepository 创建实例
func NewOperationRepository(ds *datastore) *OperationRepository {
	return &OperationRepository{
		db: ds.db,
	}
}

// GetOperationListByFaultId 根据故障ID查询操作票列表
func (r *OperationRepository) GetOperationListByFaultId(ctx context.Context, faultId string) ([]*api.Operation, error) {
	var list []*api.Operation
	err := r.db.WithContext(ctx).
		Where("fault_id = ?", faultId).
		Find(&list).Error

	if err != nil {
		return nil, err
	}
	return list, nil
}

func (r *OperationRepository) UpdateOperationList(ctx context.Context, operations []*api.Operation) error {
	if len(operations) == 0 {
		return nil
	}
	now := time.Now()
	for _, op := range operations {
		op.UpdateTime = &now
	}
	if err := r.db.WithContext(ctx).Save(operations).Error; err != nil {
		return err
	}
	return nil
}

func (r *OperationRepository) GetMaxOperationVersion(
	ctx context.Context,
	faultId string,
	processType enums.ProcessTypeEnum,
) (int, error) {
	var maxVersion int

	err := r.db.WithContext(ctx).
		Model(&api.Operation{}). // 实际表名 t_operation，见 api.Operation.TableName
		Select("COALESCE(MAX(operation_version), 0) as maxVersion").
		Where("fault_id = ?", faultId).
		Where("process_type = ?", processType).
		Where("operate_content != ?", enums.OperateContentFaultPro).
		Where("process_type != ?", enums.ProcessTypeFaultOverview).
		Scan(&maxVersion).Error

	if err != nil {
		return 0, err
	}
	return maxVersion, nil
}

func (r *OperationRepository) Save(ctx context.Context, operation *api.Operation) error {
	if operation == nil {
		return nil
	}
	return r.db.WithContext(ctx).Create(operation).Error
}

func (r *OperationRepository) SaveBatch(ctx context.Context, operations []*api.Operation) error {
	if len(operations) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).CreateInBatches(operations, 100).Error
}

// GetByOperationID 根据操作项ID查询操作票
func (r *OperationRepository) GetByOperationID(ctx context.Context, operationId string) (*api.Operation, error) {
	var op api.Operation
	err := r.db.WithContext(ctx).
		Where("operation_id = ?", operationId).
		First(&op).Error
	if err != nil {
		return nil, err
	}
	return &op, nil
}

// DeleteUnexecutedRecoveryOperations 删除未执行的故障恢复操作
func (r *OperationRepository) DeleteUnexecutedRecoveryOperations(ctx context.Context, faultId string) error {
	return r.db.WithContext(ctx).
		Where("fault_id = ?", faultId).
		Where("operate_result = ?", enums.OperateResultUnExecute). // 未执行枚举值
		Where("process_type = ?", enums.ProcessTypeFaultRecovery). // 故障恢复枚举值
		Delete(&api.Operation{}).Error
}

// DeleteOperationByIds 批量根据操作ID删除操作票
func (r *OperationRepository) DeleteOperationByIds(ctx context.Context, operationIds []string) error {
	if len(operationIds) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).
		Where("operation_id IN (?)", operationIds).
		Delete(&api.Operation{}).Error
}

// ListDistinctFaultIds 查询操作票表中所有去重的故障ID（用于与故障记录表比对找出脏数据）
func (r *OperationRepository) ListDistinctFaultIds(ctx context.Context) ([]string, error) {
	var ids []string
	err := r.db.WithContext(ctx).
		Model(&api.Operation{}).
		Distinct().
		Pluck("fault_id", &ids).Error
	if err != nil {
		return nil, err
	}
	return ids, nil
}

// DeleteByFaultIds 按故障ID批量删除操作票，返回删除行数。
// 分批执行避免 IN 参数过多；faultIds 为空时直接返回，防止误删全表。
func (r *OperationRepository) DeleteByFaultIds(ctx context.Context, faultIds []string) (int64, error) {
	if len(faultIds) == 0 {
		return 0, nil
	}
	const batchSize = 500
	var total int64
	for start := 0; start < len(faultIds); start += batchSize {
		end := start + batchSize
		if end > len(faultIds) {
			end = len(faultIds)
		}
		tx := r.db.WithContext(ctx).
			Where("fault_id IN (?)", faultIds[start:end]).
			Delete(&api.Operation{})
		if tx.Error != nil {
			return total, tx.Error
		}
		total += tx.RowsAffected
	}
	return total, nil
}

// SaveFaultOperation 保存故障操作票记录
func (r *OperationRepository) SaveFaultOperation(
	ctx context.Context,
	faultId string,
	deviceId string,
	devName string,
	actionTime time.Time,
	operateContent enums.OperateContentEnum,
	processType enums.ProcessTypeEnum,
) error {
	// 构建 Operation 对象
	operation := &api.Operation{
		OperationID:    strings.ReplaceAll(uuid.NewString(), "-", ""),
		FaultID:        faultId,
		DeviceID:       deviceId,
		DeviceName:     devName,
		OperateContent: operateContent,
		OperateArea:    enums.OperateAreaFaultArea,  // 对应 FAULT_AREA
		OperateResult:  enums.OperateResultExecuted, // 对应 EXECUTED
		WarnMessage:    "warnMessage",
		ProcessType:    processType,
		BaseModel: api.BaseModel{
			CreateTime: &actionTime,
			CreateBy:   "System"},
	}
	// 单条保存（GORM）
	return r.db.WithContext(ctx).Create(operation).Error
}
