package database

import (
	"context"
	"errors"

	"git.utapp.cn/das-go/internal/das-config-server/api/history"
	thistoryoperate "git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_history_operate"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type historyOperateRepository struct {
	db *gorm.DB
}

func NewHistoryOperateRepository(ds *datastore) store.HistoryOperateRepository {
	return &historyOperateRepository{
		db: ds.db,
	}
}

// GetById 根据ID获取遥控历史记录
func (r *historyOperateRepository) GetById(c *gin.Context, id int64) (*thistoryoperate.THistoryOperate, error) {
	var historyOperate thistoryoperate.THistoryOperate
	err := r.db.WithContext(c).Where("id = ?", id).First(&historyOperate).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &historyOperate, nil
}

// SaveOrUpdate 保存或更新遥控历史记录
func (r *historyOperateRepository) SaveOrUpdate(c *gin.Context, historyOperate *thistoryoperate.THistoryOperate) (bool, error) {
	var existing thistoryoperate.THistoryOperate
	result := r.db.WithContext(c).Where("id = ?", historyOperate.Id).First(&existing)

	// 如果记录不存在，则创建新记录
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		err := r.db.WithContext(c).Create(historyOperate).Error
		if err != nil {
			return false, err
		}
		return true, nil
	} else if result.Error != nil {
		// 其他错误情况
		return false, result.Error
	}

	// 如果记录存在，则更新记录
	err := r.db.WithContext(c).Model(&existing).Updates(historyOperate).Error
	if err != nil {
		return false, err
	}
	return true, nil
}

// SaveBatch 批量保存遥控历史记录
func (r *historyOperateRepository) SaveBatch(c *gin.Context, historyOperates []*thistoryoperate.THistoryOperate) (bool, error) {
	if len(historyOperates) == 0 {
		return true, nil
	}

	err := r.db.WithContext(c).CreateInBatches(historyOperates, 100).Error
	if err != nil {
		return false, err
	}
	return true, nil
}

// GetByCondition 根据条件查询历史操作记录
func (r *historyOperateRepository) GetByCondition(
	ctx *gin.Context,
	req *history.OperationReqDTO,
) ([]*thistoryoperate.THistoryOperate, error) {
	// 1. 构建查询
	query := r.db.WithContext(ctx).Model(&thistoryoperate.THistoryOperate{})

	// 2. 动态添加条件
	if req.DeviceId != nil && *req.DeviceId != "" {
		query = query.Where("equipment_mrid = ?", *req.DeviceId)
	}

	if req.Uuid != nil && *req.Uuid != "" {
		query = query.Where("task_id = ?", *req.Uuid)
	}

	// 3. 执行查询
	var records []*thistoryoperate.THistoryOperate
	err := query.Find(&records).Error

	return records, err
}

// DeleteByTimeRange 根据时间范围删除历史操作记录
func (r *historyOperateRepository) DeleteByTimeRange(ctx context.Context, beginTime, endTime int64) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&thistoryoperate.THistoryOperate{}).
		Where("time >= ? AND time <= ?", beginTime, endTime).
		Count(&count).Error

	if err != nil {
		return 0, err
	}

	if count > 0 {
		err = r.db.WithContext(ctx).
			Where("time >= ? AND time <= ?", beginTime, endTime).
			Delete(&thistoryoperate.THistoryOperate{}).Error

		if err != nil {
			return 0, err
		}
	}

	return count, nil
}

// CountByTimeRange 根据时间范围统计历史操作记录数量
func (r *historyOperateRepository) CountByTimeRange(ctx context.Context, beginTime, endTime int64) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&thistoryoperate.THistoryOperate{}).
		Where("time >= ? AND time <= ?", beginTime, endTime).
		Count(&count).Error

	return count, err
}
