package database

import (
	"context"

	"git.utapp.cn/das-go/internal/das-basic-server/model"
	"gorm.io/gorm"
)

// HistoryOperateRepository 历史操作记录仓储实现
type HistoryOperateRepository struct {
	db *gorm.DB
}

// NewHistoryOperateRepository 创建实例
func NewHistoryOperateRepository(ds *datastore) *HistoryOperateRepository {
	return &HistoryOperateRepository{
		db: ds.db,
	}
}

// Page 分页查询
func (r *HistoryOperateRepository) Page(ctx context.Context, pageIndex, pageSize int, conds ...func(*gorm.DB) *gorm.DB) ([]*model.HistoryOperate, int64, error) {
	var list []*model.HistoryOperate
	var total int64

	db := r.db.WithContext(ctx).Model(&model.HistoryOperate{})
	for _, cond := range conds {
		db = cond(db)
	}

	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (pageIndex - 1) * pageSize
	if err := db.Offset(offset).Limit(pageSize).Find(&list).Error; err != nil {
		return nil, 0, err
	}

	return list, total, nil
}

// List 列表查询
func (r *HistoryOperateRepository) List(ctx context.Context, conds ...func(*gorm.DB) *gorm.DB) ([]*model.HistoryOperate, error) {
	var list []*model.HistoryOperate

	db := r.db.WithContext(ctx).Model(&model.HistoryOperate{})
	for _, cond := range conds {
		db = cond(db)
	}

	if err := db.Find(&list).Error; err != nil {
		return nil, err
	}

	return list, nil
}

// GetById 根据ID查询
func (r *HistoryOperateRepository) GetById(ctx context.Context, id string) (*model.HistoryOperate, error) {
	var record model.HistoryOperate
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&record).Error
	if err != nil {
		return nil, err
	}
	return &record, nil
}

// Save 保存记录
func (r *HistoryOperateRepository) Save(ctx context.Context, record *model.HistoryOperate) error {
	return r.db.WithContext(ctx).Create(record).Error
}

// UpdateById 根据ID更新记录
func (r *HistoryOperateRepository) UpdateById(ctx context.Context, record *model.HistoryOperate) error {
	return r.db.WithContext(ctx).Model(record).Where("id = ?", record.Id).Updates(record).Error
}
