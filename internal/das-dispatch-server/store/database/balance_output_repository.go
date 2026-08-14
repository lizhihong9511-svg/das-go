package database

import (
	"context"
	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"gorm.io/gorm"
)

// BalanceOutputRepository 控制设定输出表 Repository 实现
type BalanceOutputRepository struct {
	db *gorm.DB
}

// NewBalanceOutputRepository 创建 BalanceOutputRepository 实例
func NewBalanceOutputRepository(ds *datastore) *BalanceOutputRepository {
	return &BalanceOutputRepository{db: ds.db}
}

// FindByAreaId 根据区域ID查询输出记录
func (r *BalanceOutputRepository) FindByAreaId(ctx context.Context, areaId string) ([]*api.BalanceOutput, error) {
	var outputs []*api.BalanceOutput
	query := r.db.WithContext(ctx)
	if areaId != "" {
		query = query.Where("area_id = ?", areaId)
	}
	err := query.Find(&outputs).Error
	return outputs, err
}

// Save 保存输出记录
func (r *BalanceOutputRepository) Save(ctx context.Context, output *api.BalanceOutput) error {
	return r.db.WithContext(ctx).Save(output).Error
}

// GetBalanceOutputs 根据区域ID和控制管理ID查询输出记录
func (r *BalanceOutputRepository) GetBalanceOutputs(ctx context.Context, areaId string, controlManageId string) ([]*api.BalanceOutput, error) {
	var outputs []*api.BalanceOutput
	query := r.db.WithContext(ctx)
	if areaId != "" {
		query = query.Where("area_id = ?", areaId)
	}
	if controlManageId != "" {
		query = query.Where("control_manage_id = ?", controlManageId)
	}
	err := query.Find(&outputs).Error
	return outputs, err
}

// ListByControlManageId 根据控制管理ID查询输出记录
func (r *BalanceOutputRepository) ListByControlManageId(ctx context.Context, controlManageId string) ([]*api.BalanceOutput, error) {
	var outputs []*api.BalanceOutput
	query := r.db.WithContext(ctx)
	if controlManageId != "" {
		query = query.Where("control_manage_id = ?", controlManageId)
	}
	err := query.Find(&outputs).Error
	return outputs, err
}

// SaveOrUpdateBatch 批量保存或更新输出记录
func (r *BalanceOutputRepository) SaveOrUpdateBatch(ctx context.Context, outputs []*api.BalanceOutput) error {
	if len(outputs) == 0 {
		return nil
	}
	// 使用 GORM 的 Save 方法批量保存（根据主键判断是插入还是更新）
	return r.db.WithContext(ctx).Save(outputs).Error
}

// DeleteByManageIds 根据管理ID集合删除输出记录
func (r *BalanceOutputRepository) DeleteByManageIds(ctx context.Context, manageIds []string) error {
	if len(manageIds) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Where("control_manage_id IN ?", manageIds).Delete(&api.BalanceOutput{}).Error
}
