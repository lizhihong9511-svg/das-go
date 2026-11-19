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

// ListAllFaultIds 查询故障记录表中全部故障ID（脏数据清理的有效基准集合）
func (r *FaultRecoveryRecordRepository) ListAllFaultIds(ctx context.Context) ([]string, error) {
	var ids []string
	err := r.db.WithContext(ctx).
		Model(&api.FaultRecoveryRecord{}).
		Pluck("fault_id", &ids).Error
	if err != nil {
		return nil, err
	}
	return ids, nil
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

// ListExecutingRecords 查询状态为执行中的故障自愈记录
func (r *FaultRecoveryRecordRepository) ListExecutingRecords(
	ctx context.Context,
) ([]*api.FaultRecoveryRecord, error) {
	var list []*api.FaultRecoveryRecord
	err := r.db.WithContext(ctx).
		Where("operate_result = ?", enums.OperateResultExecuting).
		Order("create_time DESC").
		Find(&list).Error

	if err != nil {
		return nil, err
	}

	return list, nil
}

// UpdateExecutingRecordByFeederId 根据馈线ID更新执行中的记录为已完成
func (r *FaultRecoveryRecordRepository) UpdateExecutingRecordByFeederId(
	ctx context.Context,
	feederId string,
) error {
	// 构建更新条件 + 更新字段
	err := r.db.WithContext(ctx).
		Model(&api.FaultRecoveryRecord{}).
		Where("operate_result = ? AND feeder_id = ?", enums.OperateResultExecuting, feederId).
		Updates(map[string]interface{}{
			"operate_result": enums.OperateResultExecuted,
			"finish_time":    time.Now(),
		}).Error

	return err
}

// Update 更新故障自愈记录
func (r *FaultRecoveryRecordRepository) Update(ctx context.Context, record *api.FaultRecoveryRecord) error {
	return r.db.WithContext(ctx).
		Model(&api.FaultRecoveryRecord{}).
		Where("fault_id = ?", record.FaultId).
		Updates(record).Error
}

// UpdateFaultAreaDesc 更新故障区域描述
func (r *FaultRecoveryRecordRepository) UpdateFaultAreaDesc(ctx context.Context, faultId, faultAreaDesc, updateBy string) error {
	return r.db.WithContext(ctx).
		Model(&api.FaultRecoveryRecord{}).
		Where("fault_id = ?", faultId).
		Updates(map[string]interface{}{
			"fault_area_desc": faultAreaDesc,
			"update_by":       updateBy,
		}).Error
}

func (r *FaultRecoveryRecordRepository) CreateFaultRecoveryRecord(ctx context.Context, faultRecoveryRecord *api.FaultRecoveryRecord) error {
	return r.db.WithContext(ctx).Create(faultRecoveryRecord).Error
}
