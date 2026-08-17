package database

import (
	"context"
	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store"
	"git.utapp.cn/das-go/internal/das-dispatch-server/utils"
	"gorm.io/gorm"
	"time"
)

// switchEquipmentStatusRepository 开关设备状态仓储实现
type switchEquipmentStatusRepository struct {
	db *gorm.DB
}

// NewSwitchEquipmentStatusRepository 创建开关设备状态仓储实例
func NewSwitchEquipmentStatusRepository(db *gorm.DB) store.SwitchEquipmentStatusRepository {
	return &switchEquipmentStatusRepository{
		db: db,
	}
}

// GetByID 根据ID查询
func (r *switchEquipmentStatusRepository) GetByID(ctx context.Context, id string) (*api.SwitchEquipmentStatus, error) {
	var status api.SwitchEquipmentStatus
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&status).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &status, nil
}

// GetByManageId 根据管理ID查询
func (r *switchEquipmentStatusRepository) GetByManageId(ctx context.Context, manageId string) ([]*api.SwitchEquipmentStatus, error) {
	var statuses []*api.SwitchEquipmentStatus
	err := r.db.WithContext(ctx).Where("manage_id = ?", manageId).Find(&statuses).Error
	if err != nil {
		return nil, err
	}
	return statuses, nil
}

// Save 保存
func (r *switchEquipmentStatusRepository) Save(ctx context.Context, status *api.SwitchEquipmentStatus) error {
	if status.Id == "" {
		status.Id = utils.GenerateUUID()
	}
	now := time.Now()
	if status.CreateTime.IsZero() {
		status.CreateTime = now
	}
	return r.db.WithContext(ctx).Create(status).Error
}

// SaveOrUpdateBatch 批量保存或更新（根据ID判断是插入还是更新）
func (r *switchEquipmentStatusRepository) SaveOrUpdateBatch(ctx context.Context, statuses []*api.SwitchEquipmentStatus) error {
	if len(statuses) == 0 {
		return nil
	}
	now := time.Now()
	for _, status := range statuses {
		if status.Id == "" {
			status.Id = utils.GenerateUUID()
			status.CreateTime = now
		}
		// 使用Save方法：如果记录存在则更新，不存在则插入
		if err := r.db.WithContext(ctx).Save(status).Error; err != nil {
			return err
		}
	}
	return nil
}

// Update 更新
func (r *switchEquipmentStatusRepository) Update(ctx context.Context, status *api.SwitchEquipmentStatus) error {
	return r.db.WithContext(ctx).Save(status).Error
}

// DeleteByID 根据ID删除
func (r *switchEquipmentStatusRepository) DeleteByID(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&api.SwitchEquipmentStatus{}, "id = ?", id).Error
}

// DeleteByManageId 根据管理ID删除
func (r *switchEquipmentStatusRepository) DeleteByManageId(ctx context.Context, manageId string) error {
	return r.db.WithContext(ctx).Delete(&api.SwitchEquipmentStatus{}, "manage_id = ?", manageId).Error
}

// List 查询列表
func (r *switchEquipmentStatusRepository) List(ctx context.Context, conditions map[string]interface{}) ([]*api.SwitchEquipmentStatus, error) {
	var statuses []*api.SwitchEquipmentStatus
	query := r.db.WithContext(ctx)
	for key, value := range conditions {
		query = query.Where(key+" = ?", value)
	}
	err := query.Find(&statuses).Error
	if err != nil {
		return nil, err
	}
	return statuses, nil
}

// ListByConditions 根据条件查询列表（支持更多查询条件）
func (r *switchEquipmentStatusRepository) ListByConditions(ctx context.Context, queryVO *api.SwitchEquipmentStatusQueryVO) ([]*api.SwitchEquipmentStatus, error) {
	var statuses []*api.SwitchEquipmentStatus
	query := r.db.WithContext(ctx)

	// 根据管理ID查询
	if queryVO.ManageId != "" {
		query = query.Where("manage_id = ?", queryVO.ManageId)
	}

	// 根据标识类型查询
	if queryVO.IdentifyType != nil {
		query = query.Where("identify_type = ?", queryVO.IdentifyType.Key)
	}

	// 按创建时间倒序排列
	err := query.Order("create_time DESC").Find(&statuses).Error
	if err != nil {
		return nil, err
	}
	return statuses, nil
}
