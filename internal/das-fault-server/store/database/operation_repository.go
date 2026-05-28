package database

import (
	"context"
	"time"

	"git.utapp.cn/das-go/internal/das-fault-server/api"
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

func (r *OperationRepository) UpdateBlockSchemeSelected(ctx context.Context, operations []*api.Operation) error {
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
