package database

import (
	"context"

	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"gorm.io/gorm"
)

// BalanceManagerRepository 平衡管理 Repository 接口
type BalanceManagerRepository interface {
	// GetByID 根据ID查询
	GetByID(ctx context.Context, id string) (*api.BalanceManager, error)

	// GetByFeederID 根据馈线ID查询
	GetByFeederID(ctx context.Context, feederID string) ([]*api.BalanceManager, error)

	// Save 保存
	Save(ctx context.Context, entity *api.BalanceManager) error

	// Update 更新
	Update(ctx context.Context, entity *api.BalanceManager) error

	// Delete 删除
	Delete(ctx context.Context, id string) error

	// List 查询列表
	List(ctx context.Context, conditions map[string]interface{}) ([]*api.BalanceManager, error)
}

// balanceManagerRepository 实现类
type balanceManagerRepository struct {
	db *gorm.DB
}

// NewBalanceManagerRepository 创建 Repository
func NewBalanceManagerRepository(db *gorm.DB) BalanceManagerRepository {
	return &balanceManagerRepository{db: db}
}

// GetByID 根据ID查询
func (r *balanceManagerRepository) GetByID(ctx context.Context, id string) (*api.BalanceManager, error) {
	var entity api.BalanceManager
	if err := r.db.WithContext(ctx).Where("id = ?", id).First(&entity).Error; err != nil {
		return nil, err
	}
	return &entity, nil
}

// GetByFeederID 根据馈线ID查询
func (r *balanceManagerRepository) GetByFeederID(ctx context.Context, feederID string) ([]*api.BalanceManager, error) {
	var entities []*api.BalanceManager
	if err := r.db.WithContext(ctx).Where("feeder_id = ?", feederID).Find(&entities).Error; err != nil {
		return nil, err
	}
	return entities, nil
}

// Save 保存
func (r *balanceManagerRepository) Save(ctx context.Context, entity *api.BalanceManager) error {
	return r.db.WithContext(ctx).Create(entity).Error
}

// Update 更新
func (r *balanceManagerRepository) Update(ctx context.Context, entity *api.BalanceManager) error {
	return r.db.WithContext(ctx).Save(entity).Error
}

// Delete 删除
func (r *balanceManagerRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Where("id = ?", id).Delete(&api.BalanceManager{}).Error
}

// List 查询列表
func (r *balanceManagerRepository) List(ctx context.Context, conditions map[string]interface{}) ([]*api.BalanceManager, error) {
	var entities []*api.BalanceManager
	db := r.db.WithContext(ctx)
	for key, value := range conditions {
		db = db.Where(key+" = ?", value)
	}
	if err := db.Find(&entities).Error; err != nil {
		return nil, err
	}
	return entities, nil
}
