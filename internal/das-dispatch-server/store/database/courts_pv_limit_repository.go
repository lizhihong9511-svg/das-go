package database

import (
	"context"
	"errors"

	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store"
	"gorm.io/gorm"
)

// CourtsPvLimitRepository 台区光伏限功率状态仓储实现
type CourtsPvLimitRepository struct {
	db *gorm.DB
}

// NewCourtsPvLimitRepository 创建台区光伏限功率状态仓储实例
func NewCourtsPvLimitRepository(ds *datastore) store.CourtsPvLimitRepository {
	return &CourtsPvLimitRepository{
		db: ds.db,
	}
}

// GetByCourtsID 根据台区id查询光伏限功率状态
func (r *CourtsPvLimitRepository) GetByCourtsID(ctx context.Context, courtsId string) (*api.CourtsPvLimit, error) {
	var entity api.CourtsPvLimit
	err := r.db.WithContext(ctx).Where("courts_id = ?", courtsId).First(&entity).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &entity, nil
}

// Save 保存光伏限功率状态（不存在则新增，存在则更新）
func (r *CourtsPvLimitRepository) Save(ctx context.Context, limit *api.CourtsPvLimit) error {
	if limit == nil || limit.CourtsID == "" {
		return errors.New("光伏限功率状态为空")
	}
	existing, err := r.GetByCourtsID(ctx, limit.CourtsID)
	if err != nil {
		return err
	}
	if existing == nil {
		return r.db.WithContext(ctx).Create(limit).Error
	}
	limit.ID = existing.ID
	limit.CreateTime = existing.CreateTime
	return r.db.WithContext(ctx).Model(&api.CourtsPvLimit{}).Where("id = ?", existing.ID).Updates(map[string]interface{}{
		"area_name":             limit.AreaName,
		"is_limited":            limit.Limited,
		"percent":               limit.Percent,
		"rated_power":           limit.RatedPower,
		"limit_power":           limit.LimitPower,
		"control_manage_id":     limit.ControlManageID,
		"limit_time":            limit.LimitTime,
		"restore_time":          limit.RestoreTime,
		"last_restore_try_time": limit.LastRestoreTryTime,
		"reason":                limit.Reason,
		"update_time":           limit.UpdateTime,
	}).Error
}

// ListLimited 查询所有处于限功率状态的记录（用于超时兜底恢复）
func (r *CourtsPvLimitRepository) ListLimited(ctx context.Context) ([]*api.CourtsPvLimit, error) {
	var list []*api.CourtsPvLimit
	err := r.db.WithContext(ctx).Where("is_limited = ?", true).Find(&list).Error
	if err != nil {
		return nil, err
	}
	return list, nil
}
