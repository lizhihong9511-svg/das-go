package database

import (
	"context"

	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/das-go/internal/das-fault-server/enums"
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

// Page 分页查询故障自愈记录
func (r *FaultRecoveryRecordRepository) Page(
	ctx context.Context,
	pageIndex, pageSize int,
	conds ...func(*gorm.DB) *gorm.DB,
) ([]*api.FaultRecoveryRecord, int64, error) {
	if pageIndex <= 0 {
		pageIndex = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}

	var total int64
	db := r.db.WithContext(ctx).Model(&api.FaultRecoveryRecord{})
	for _, cond := range conds {
		db = cond(db)
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var list []*api.FaultRecoveryRecord
	if err := db.Order("create_time DESC").
		Offset((pageIndex - 1) * pageSize).
		Limit(pageSize).
		Find(&list).Error; err != nil {
		return nil, 0, err
	}

	return list, total, nil
}

// ListExecuting 查询执行中的自愈记录（自动模式+真实故障+指定区域）
func (r *FaultRecoveryRecordRepository) ListExecuting(
	ctx context.Context,
	region string,
) ([]*api.FaultRecoveryRecord, error) {
	var list []*api.FaultRecoveryRecord
	err := r.db.WithContext(ctx).
		Where("execute_method = ?", enums.ExecuteMethodAutomatic).
		Where("fault_type = ?", enums.FaultRecoveryTypeReal).
		Where("region_id = ?", region).
		Order("create_time DESC").
		Find(&list).Error
	if err != nil {
		return nil, err
	}
	return list, nil
}
