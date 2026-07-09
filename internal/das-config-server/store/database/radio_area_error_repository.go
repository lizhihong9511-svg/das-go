package database

import (
	"context"
	"errors"
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_radio_area_error"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// RadioAreaErrorRepository 台区错误信息仓储实现
type RadioAreaErrorRepository struct {
	db *gorm.DB
}

// NewRadioAreaErrorRepository 创建台区错误信息仓储实例
func NewRadioAreaErrorRepository(ds *datastore) store.RadioAreaErrorRepository {
	return &RadioAreaErrorRepository{db: ds.db}
}

// GetByZoneAreaId 根据台区ID获取错误信息
func (r *RadioAreaErrorRepository) GetByZoneAreaId(ctx context.Context, zoneAreaId string) ([]*t_radio_area_error.TRadioAreaError, error) {
	var results []*t_radio_area_error.TRadioAreaError
	err := r.db.WithContext(ctx).
		Where("radio_area_mrid = ?", zoneAreaId).
		Find(&results).Error
	if err != nil {
		return nil, fmt.Errorf("查询台区错误信息失败: %w", err)
	}
	return results, nil
}

// GetByZoneIdsAndTime 根据台区ID列表和时间范围获取错误信息
func (r *RadioAreaErrorRepository) GetByZoneIdsAndTime(ctx context.Context, startTime, endTime *string, zoneIds []string) ([]*t_radio_area_error.TRadioAreaError, error) {
	if len(zoneIds) == 0 {
		return nil, errors.New("台区ID列表不能为空")
	}

	query := r.db.WithContext(ctx).Where("radio_area_mrid IN ?", zoneIds)

	if startTime != nil && *startTime != "" {
		query = query.Where("start_time >= ?", *startTime)
	}

	if endTime != nil && *endTime != "" {
		query = query.Where("start_time <= ?", *endTime)
	}

	var results []*t_radio_area_error.TRadioAreaError
	err := query.Find(&results).Error
	if err != nil {
		return nil, fmt.Errorf("查询台区错误信息失败: %w", err)
	}
	return results, nil
}

// GetByZoneId 根据台区ID获取错误信息
func (r *RadioAreaErrorRepository) GetByZoneId(ctx context.Context, zoneId string) ([]*t_radio_area_error.TRadioAreaError, error) {
	var results []*t_radio_area_error.TRadioAreaError
	err := r.db.WithContext(ctx).
		Where("radio_area_mrid = ?", zoneId).
		Find(&results).Error
	if err != nil {
		return nil, fmt.Errorf("查询台区错误信息失败: %w", err)
	}
	return results, nil
}

// GetByZoneIdsAndTimeAndType 根据台区ID列表、时间范围和类型获取错误信息
func (r *RadioAreaErrorRepository) GetByZoneIdsAndTimeAndType(ctx context.Context, zoneAreaIds []string, startTime, endTime, errorType string) ([]*t_radio_area_error.TRadioAreaError, error) {
	if len(zoneAreaIds) == 0 {
		return nil, errors.New("台区ID列表不能为空")
	}

	query := r.db.WithContext(ctx).Where("radio_area_mrid IN (?)", zoneAreaIds)

	if startTime != "" {
		query = query.Where("start_time >= ?", startTime)
	}

	if endTime != "" {
		query = query.Where("start_time <= ?", endTime)
	}

	if errorType != "" {
		query = query.Where("error_type = ?", errorType)
	}

	var results []*t_radio_area_error.TRadioAreaError
	err := query.Find(&results).Error
	if err != nil {
		return nil, fmt.Errorf("查询台区错误信息失败: %w", err)
	}
	return results, nil
}

// List 获取所有台区错误信息列表
// 对应Java MyBatis-Plus: service.list()
func (r *RadioAreaErrorRepository) List(c *gin.Context) ([]*t_radio_area_error.TRadioAreaError, error) {
	var results []*t_radio_area_error.TRadioAreaError
	err := r.db.WithContext(c).Find(&results).Error
	if err != nil {
		return nil, fmt.Errorf("查询台区错误信息列表失败: %w", err)
	}
	return results, nil
}

// GetByDeviceAndType 根据设备ID和错误类型获取最新的错误信息（end_time为NULL）
// 对应Java: getZoneAreaError中的查询逻辑
func (r *RadioAreaErrorRepository) GetByDeviceAndType(ctx context.Context, deviceID string, errorType string) ([]*t_radio_area_error.TRadioAreaError, error) {
	var results []*t_radio_area_error.TRadioAreaError
	err := r.db.WithContext(ctx).
		Where("equipment_mrid = ?", deviceID).
		Where("end_time IS NULL").
		Where("error_type = ?", errorType).
		Order("start_time DESC").
		Find(&results).Error
	if err != nil {
		return nil, fmt.Errorf("查询台区错误信息失败: %w", err)
	}
	return results, nil
}

// SaveOrUpdateBatch 批量保存或更新台区错误信息
// 对应Java: radioAreaErrorService.saveOrUpdateBatch()
func (r *RadioAreaErrorRepository) SaveOrUpdateBatch(ctx context.Context, errors []*t_radio_area_error.TRadioAreaError) (bool, error) {
	if len(errors) == 0 {
		return true, nil
	}

	// 使用GORM的CreateInBatches批量插入，遇到主键冲突自动更新
	err := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "id"}},
			DoUpdates: clause.AssignmentColumns([]string{"radio_area_mrid", "equipment_mrid", "error_value", "error_type", "start_time", "end_time", "save_flag"}),
		}).
		CreateInBatches(errors, 500).
		Error

	if err != nil {
		return false, fmt.Errorf("批量保存台区错误信息失败: %w", err)
	}
	return true, nil
}
