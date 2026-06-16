package database

/**
 * @author lizhihong
 * @version 1.0
 * Create by 2026/5/26
 * @description: 故障线路配置数据访问层
 */

import (
	"context"

	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"gorm.io/gorm"
)

type faultConfigRepository struct {
	db *gorm.DB
}

func NewFaultConfigRepository(ds *datastore) *faultConfigRepository {
	return &faultConfigRepository{db: ds.db}
}

func (r *faultConfigRepository) Save(ctx context.Context, cfg *api.FaultConfig) error {
	return r.db.WithContext(ctx).Create(cfg).Error
}

func (r *faultConfigRepository) Update(ctx context.Context, cfg *api.FaultConfig) error {
	return r.db.WithContext(ctx).Updates(cfg).Error
}

func (r *faultConfigRepository) GetByID(ctx context.Context, id string) (*api.FaultConfig, error) {
	var cfg api.FaultConfig
	err := r.db.WithContext(ctx).Where("id = ? AND status = ?", id, 1).First(&cfg).Error
	if err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (r *faultConfigRepository) GetByLineID(ctx context.Context, lineID string) (*api.FaultConfig, error) {
	var cfg api.FaultConfig
	err := r.db.WithContext(ctx).Where("line_id = ? AND status = ?", lineID, 1).First(&cfg).Error
	if err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (r *faultConfigRepository) GetByLineName(ctx context.Context, lineName string) (*api.FaultConfig, error) {
	var cfg api.FaultConfig
	err := r.db.WithContext(ctx).Where("line_name = ? AND status = ?", lineName, 1).First(&cfg).Error
	if err != nil {
		return nil, err
	}
	return &cfg, nil
}

func (r *faultConfigRepository) CountByLineID(ctx context.Context, lineID string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&api.FaultConfig{}).Where("line_id = ? AND status = ?", lineID, 1).Count(&count).Error
	return count, err
}

func (r *faultConfigRepository) Page(ctx context.Context, pageIndex, pageSize int, conds ...func(*gorm.DB) *gorm.DB) ([]*api.FaultConfig, int64, error) {
	var total int64
	db := r.db.WithContext(ctx).Model(&api.FaultConfig{}).Where("status = ?", 1)
	for _, cond := range conds {
		db = cond(db)
	}
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var list []*api.FaultConfig
	offset := (pageIndex - 1) * pageSize
	if err := db.Order("create_time DESC").Offset(offset).Limit(pageSize).Find(&list).Error; err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (r *faultConfigRepository) ListLineIDs(ctx context.Context) ([]string, error) {
	var lineIDs []string
	err := r.db.WithContext(ctx).Model(&api.FaultConfig{}).
		Where("status = ?", 1).
		Pluck("line_id", &lineIDs).Error
	return lineIDs, err
}

func (r *faultConfigRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Model(&api.FaultConfig{}).
		Where("id = ?", id).
		Update("status", 0).Error
}

func (r *faultConfigRepository) UpdateByLineId(ctx context.Context, lineID string, updates map[string]interface{}) error {
	return r.db.WithContext(ctx).Model(&api.FaultConfig{}).
		Where("line_id = ?", lineID).
		Updates(updates).Error
}
