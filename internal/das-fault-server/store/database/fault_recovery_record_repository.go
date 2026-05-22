package database

import (
	"context"

	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"gorm.io/gorm"
)

/**
 * @author wangshuo1
 * @time 2026/5/21 15:14
 * @desc
 * @version 1.0
 */

type FaultRecoveryRecordRepository struct {
	db *gorm.DB
}

// NewFaultRecoveryRecordRepository 创建实例
func NewFaultRecoveryRecordRepository(ds *datastore) *FaultRecoveryRecordRepository {
	return &FaultRecoveryRecordRepository{
		db: ds.db,
	}
}

// GetFaultRecoveryRecordByFaultId 根据故障ID查询故障自愈记录
func (r *FaultRecoveryRecordRepository) GetFaultRecoveryRecordByFaultId(
	ctx context.Context,
	faultId string,
) (*api.FaultRecoveryRecord, error) {
	var record api.FaultRecoveryRecord

	err := r.db.WithContext(ctx).
		Where("fault_id = ?", faultId).
		First(&record).Error

	if err != nil {
		return nil, err
	}
	return &record, nil
}
