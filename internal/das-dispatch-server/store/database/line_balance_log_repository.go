package database

import (
	"context"
	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store"
	"gorm.io/gorm"
)

// LineBalanceLogRepository 馈线主动平衡日志仓储实现
type LineBalanceLogRepository struct {
	db *gorm.DB
}

// NewLineBalanceLogRepository 创建馈线主动平衡日志仓储实例
func NewLineBalanceLogRepository(ds *datastore) store.LineBalanceLogRepository {
	return &LineBalanceLogRepository{
		db: ds.db,
	}
}

// PageLineBalanceLog 分页查询馈线主动平衡日志（从BalanceManager表查询）
func (r *LineBalanceLogRepository) PageLineBalanceLog(ctx context.Context, query *api.LineBalanceLogQuery) ([]*api.BalanceManager, int64, error) {
	var managers []*api.BalanceManager
	var total int64

	// 构建查询 - 从 BalanceManager 表查询
	db := r.db.WithContext(ctx).Model(&api.BalanceManager{})

	// 添加查询条件
	if query.FeederId != "" {
		db = db.Where("feeder_id = ?", query.FeederId)
	}
	if query.DataType != nil {
		db = db.Where("data_type = ?", *query.DataType)
	}

	// Java版本的额外条件
	db = db.Where("balance_dispatch_type IS NOT NULL")
	db = db.Where("sum_calculate_balance_value IS NOT NULL")
	db = db.Where("sum_calculate_balance_value != 0")

	// 查询总数
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 设置默认分页参数
	pageIndex := query.PageIndex
	if pageIndex <= 0 {
		pageIndex = 1
	}
	pageSize := query.PageSize
	if pageSize <= 0 {
		pageSize = 10
	}

	// 分页查询，按创建时间倒序
	offset := (pageIndex - 1) * pageSize
	if err := db.Offset(offset).Limit(pageSize).Order("create_time DESC").Find(&managers).Error; err != nil {
		return nil, 0, err
	}

	return managers, total, nil
}
