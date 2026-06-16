package database

import (
	"context"
	"time"

	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store"
	"gorm.io/gorm"
)

// balanceManagerRepository 实现类
type balanceManagerRepository struct {
	db *gorm.DB
}

// NewBalanceManagerRepository 创建 Repository
func NewBalanceManagerRepository(db *gorm.DB) store.BalanceManagerRepository {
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

// QueryLastManager 查询最新的管理记录
func (r *balanceManagerRepository) QueryLastManager(ctx context.Context, areaID string) (*api.BalanceManager, error) {
	var entity api.BalanceManager
	query := r.db.WithContext(ctx)
	if areaID != "" {
		query = query.Where("feeder_id = ?", areaID)
	}
	err := query.Order("create_time desc").First(&entity).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &entity, nil
}

// SaveBalanceManager 保存平衡管理记录
func (r *balanceManagerRepository) SaveBalanceManager(ctx context.Context, entity *api.BalanceManager) error {
	return r.db.WithContext(ctx).Create(entity).Error
}

// UpdateBalanceManager 更新平衡管理记录
func (r *balanceManagerRepository) UpdateBalanceManager(ctx context.Context, entity *api.BalanceManager) error {
	return r.db.WithContext(ctx).Save(entity).Error
}

// ClearBalanceManager 清除平衡管理记录（软删除或标记为完成）
func (r *balanceManagerRepository) ClearBalanceManager(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Where("id = ?", id).Delete(&api.BalanceManager{}).Error
}

// ListLastNotBalance 查询最近不平衡的管理记录
// 根据馈线ID查询状态为未平衡且处理状态为已完成或进行中的记录
func (r *balanceManagerRepository) ListLastNotBalance(ctx context.Context, lineId string, startTime time.Time) ([]*api.BalanceManager, error) {
	var entities []*api.BalanceManager
	query := r.db.WithContext(ctx)

	// 馈线ID条件
	if lineId != "" {
		query = query.Where("feeder_id = ?", lineId)
	}

	// 平衡状态为未平衡
	query = query.Where("balance_status = ?", "NO_BALANCE")

	// 处理状态为已完成或进行中
	query = query.Where("manager_process_status IN ?", []string{"已完成", "处理中"})

	// 创建时间不为空且大于等于startTime
	if !startTime.IsZero() {
		query = query.Where("create_time IS NOT NULL AND create_time >= ?", startTime)
	}

	// 按创建时间倒序排序
	err := query.Order("create_time desc").Find(&entities).Error
	if err != nil {
		return nil, err
	}
	return entities, nil
}
