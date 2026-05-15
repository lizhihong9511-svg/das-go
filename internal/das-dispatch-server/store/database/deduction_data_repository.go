package database

import (
	"context"
	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"gorm.io/gorm"
)

type DeductionDataRepository struct {
	db *gorm.DB
}

func NewDeductionDataRepository(ds *datastore) *DeductionDataRepository {
	return &DeductionDataRepository{db: ds.db}
}

// SelectLatestDataByEquipmentIds 根据设备ID列表查询最新实时数据
func (repo *DeductionDataRepository) SelectLatestDataByEquipmentIds(ctx context.Context, equipmentIds []string) ([]*api.DeductionData, error) {
	if len(equipmentIds) == 0 {
		return []*api.DeductionData{}, nil
	}

	var list []*api.DeductionData
	err := repo.db.WithContext(ctx).
		Where("equipment_mrid IN ?", equipmentIds).
		Order("create_time DESC").
		Find(&list).Error
	if err != nil {
		return nil, err
	}
	return list, nil
}
