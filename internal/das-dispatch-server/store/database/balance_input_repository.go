package database

import (
	"context"
	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"gorm.io/gorm"
)

// BalanceInputRepository 控制设定输入表 Repository 实现
type BalanceInputRepository struct {
	db *gorm.DB
}

// NewBalanceInputRepository 创建 BalanceInputRepository 实例
func NewBalanceInputRepository(ds *datastore) *BalanceInputRepository {
	return &BalanceInputRepository{db: ds.db}
}

// FindByAreaId 根据区域ID查询输入记录
func (r *BalanceInputRepository) FindByAreaId(ctx context.Context, areaId string) ([]*api.BalanceInput, error) {
	var inputs []*api.BalanceInput
	query := r.db.WithContext(ctx)
	if areaId != "" {
		query = query.Where("area_id = ?", areaId)
	}
	err := query.Find(&inputs).Error
	return inputs, err
}

// normalizeZeroControlTime 把零值控制时间指针置为 nil。
// 零值 time.Time 是非 nil 指针时，MySQL 驱动会序列化成 '0000-00-00 00:00:00'，
// 严格模式下报 Error 1292；置 nil 后写入 NULL，与 sqlite 零值时间的排序行为一致。
func normalizeZeroControlTime(input *api.BalanceInput) {
	if input != nil && input.ControlTime != nil && input.ControlTime.IsZero() {
		input.ControlTime = nil
	}
}

// normalizeZeroControlTimes 批量清洗
func normalizeZeroControlTimes(inputs []*api.BalanceInput) {
	for _, input := range inputs {
		normalizeZeroControlTime(input)
	}
}

// Save 保存输入记录
func (r *BalanceInputRepository) Save(ctx context.Context, input *api.BalanceInput) error {
	normalizeZeroControlTime(input)
	return r.db.WithContext(ctx).Save(input).Error
}

// GetLatestBalanceInput 查询最新的输入记录
func (r *BalanceInputRepository) GetLatestBalanceInput(ctx context.Context, areaId string, identifier string) (*api.BalanceInput, error) {
	var input api.BalanceInput
	query := r.db.WithContext(ctx)
	if areaId != "" {
		query = query.Where("area_id = ?", areaId)
	}
	if identifier != "" {
		query = query.Where("identifier = ?", identifier)
	}
	err := query.Order("control_time desc").First(&input).Error
	if err != nil {
		return nil, err
	}
	return &input, nil
}

// ListByControlManageId 根据控制管理ID查询输入记录
func (r *BalanceInputRepository) ListByControlManageId(ctx context.Context, controlManageId string) ([]*api.BalanceInput, error) {
	var inputs []*api.BalanceInput
	query := r.db.WithContext(ctx)
	if controlManageId != "" {
		query = query.Where("control_manage_id = ?", controlManageId)
	}
	err := query.Find(&inputs).Error
	return inputs, err
}

// BatchSave 批量保存输入记录
func (r *BalanceInputRepository) BatchSave(ctx context.Context, inputs []*api.BalanceInput) error {
	if len(inputs) == 0 {
		return nil
	}
	normalizeZeroControlTimes(inputs)
	return r.db.WithContext(ctx).Create(inputs).Error
}

// SaveOrUpdateBatch 批量保存或更新输入记录
func (r *BalanceInputRepository) SaveOrUpdateBatch(ctx context.Context, inputs []*api.BalanceInput) error {
	if len(inputs) == 0 {
		return nil
	}
	normalizeZeroControlTimes(inputs)
	// 使用 GORM 的 Save 方法批量保存（根据主键判断是插入还是更新）
	return r.db.WithContext(ctx).Save(inputs).Error
}

// DeleteByManageIds 根据管理ID集合删除输入记录
func (r *BalanceInputRepository) DeleteByManageIds(ctx context.Context, manageIds []string) error {
	if len(manageIds) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Where("control_manage_id IN ?", manageIds).Delete(&api.BalanceInput{}).Error
}
