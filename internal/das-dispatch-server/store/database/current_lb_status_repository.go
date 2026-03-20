package database

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/enums"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store"
	"git.utapp.cn/das-go/internal/das-dispatch-server/utils"
	"gorm.io/gorm"
	"time"
)

// CurrentLbStatusRepository 当前平衡状态仓储实现
type CurrentLbStatusRepository struct {
	db *gorm.DB
}

// NewCurrentLbStatusRepository 创建当前平衡状态仓储实例
func NewCurrentLbStatusRepository(ds *datastore) store.CurrentLbStatusRepository {
	return &CurrentLbStatusRepository{
		db: ds.db,
	}
}

// GetByID 根据ID查询
func (r *CurrentLbStatusRepository) GetByID(ctx context.Context, id string) (*api.CurrentLbStatus, error) {
	var status api.CurrentLbStatus
	err := r.db.WithContext(ctx).Where("id = ?", id).First(&status).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &status, nil
}

// GetByFeederIDAndType 根据馈线ID和类型查询
func (r *CurrentLbStatusRepository) GetByFeederIDAndType(ctx context.Context, feederID string, identifyType enums.IdentifyTypeEnum) (*api.CurrentLbStatus, error) {
	var status api.CurrentLbStatus
	err := r.db.WithContext(ctx).
		Where("feeder_id = ? AND identify_type = ?", feederID, identifyType.Key).
		First(&status).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &status, nil
}

// Save 保存（插入或更新）
func (r *CurrentLbStatusRepository) Save(ctx context.Context, status *api.CurrentLbStatus) error {
	if status.ID == "" {
		status.ID = utils.GenerateUUID()
	}
	now := time.Now()
	if status.CreateTime.IsZero() {
		status.CreateTime = now
	}
	status.UpdateTime = now
	return r.db.WithContext(ctx).Save(status).Error
}

// SaveOrUpdate 保存或更新
func (r *CurrentLbStatusRepository) SaveOrUpdate(ctx context.Context, status *api.CurrentLbStatus) error {
	return r.Save(ctx, status)
}

// DeleteByID 根据ID删除
func (r *CurrentLbStatusRepository) DeleteByID(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&api.CurrentLbStatus{}, "id = ?", id).Error
}

// ListByFeederID 根据馈线ID查询列表
func (r *CurrentLbStatusRepository) ListByFeederID(ctx context.Context, feederID string) ([]*api.CurrentLbStatus, error) {
	var statuses []*api.CurrentLbStatus
	err := r.db.WithContext(ctx).Where("feeder_id = ?", feederID).Find(&statuses).Error
	if err != nil {
		return nil, err
	}
	return statuses, nil
}

// SaveOrUpdateCommon 通用保存或更新
func (r *CurrentLbStatusRepository) SaveOrUpdateCommon(ctx context.Context, currentValue float64, feederID string, response *api.CalculateResponse) error {
	// 将response转换为JSON字符串作为detail
	detailBytes, err := json.Marshal(response)
	if err != nil {
		return fmt.Errorf("序列化response失败: %w", err)
	}

	now := time.Now()
	status := &api.CurrentLbStatus{
		FeederID:     feederID,
		CurrentValue: currentValue,
		Detail:       string(detailBytes),
		IdentifyType: response.Type,
		UpdateTime:   now,
	}

	// 尝试查询是否已存在
	existing, err := r.GetByFeederIDAndType(ctx, feederID, response.Type)
	if err != nil {
		return err
	}

	if existing != nil {
		// 更新
		status.ID = existing.ID
		status.CreateTime = existing.CreateTime
	} else {
		// 新建
		status.ID = utils.GenerateUUID()
		status.CreateTime = now
	}

	return r.Save(ctx, status)
}
