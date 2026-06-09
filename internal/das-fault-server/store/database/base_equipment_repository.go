package database

import (
	"context"

	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"gorm.io/gorm"
)

// BaseEquipmentRepository 基础设备查询
type BaseEquipmentRepository struct {
	db *gorm.DB
}

// NewBaseEquipmentRepository 创建实例
func NewBaseEquipmentRepository(ds *datastore) *BaseEquipmentRepository {
	return &BaseEquipmentRepository{
		db: ds.db,
	}
}

// GetById 根据mrid查询基础设备
func (r *BaseEquipmentRepository) GetById(ctx context.Context, mrid string) (*api.BaseEquipment, error) {
	var equipment api.BaseEquipment
	err := r.db.WithContext(ctx).
		Where("mrid = ?", mrid).
		First(&equipment).Error
	if err != nil {
		return nil, err
	}
	return &equipment, nil
}
