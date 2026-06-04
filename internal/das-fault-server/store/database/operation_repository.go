package database

import (
	"context"
	"time"

	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/das-go/internal/das-fault-server/enums"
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
		op.UpdateTime = now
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
		Table("operation"). // 表名：对应你的 operation 表
		Select("MAX(operation_version) as maxVersion").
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

// DeleteUnexecutedRecoveryOperations 删除未执行的故障恢复操作
func (r *OperationRepository) DeleteUnexecutedRecoveryOperations(ctx context.Context, faultId string) error {
	return r.db.WithContext(ctx).
		Where("fault_id = ?", faultId).
		Where("operate_result = ?", enums.OperateResultUnExecute). // 未执行枚举值
		Where("process_type = ?", enums.ProcessTypeFaultRecovery). // 故障恢复枚举值
		Delete(&api.Operation{}).Error
}
