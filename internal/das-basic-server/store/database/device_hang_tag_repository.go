package database

import (
	"context"

	"git.utapp.cn/das-go/internal/das-basic-server/model"
	"gorm.io/gorm"
)

// DeviceHangTagRepository 设备挂牌仓储实现
type DeviceHangTagRepository struct {
	db *gorm.DB
}

// NewDeviceHangTagRepository 创建实例
func NewDeviceHangTagRepository(ds *datastore) *DeviceHangTagRepository {
	return &DeviceHangTagRepository{
		db: ds.db,
	}
}

// GetByEquipmentAndTagType 根据设备和牌类型查询
func (r *DeviceHangTagRepository) GetByEquipmentAndTagType(ctx context.Context, equipmentMrid, tagTypeId string) (*model.DeviceHangTag, error) {
	var record model.DeviceHangTag
	err := r.db.WithContext(ctx).Where("equipment_mrid = ? AND tag_type_id = ?", equipmentMrid, tagTypeId).First(&record).Error
	if err != nil {
		return nil, err
	}
	return &record, nil
}

// Save 保存记录
func (r *DeviceHangTagRepository) Save(ctx context.Context, record *model.DeviceHangTag) error {
	return r.db.WithContext(ctx).Create(record).Error
}

// ListByEquipmentId 根据设备ID查询挂牌列表
func (r *DeviceHangTagRepository) ListByEquipmentId(ctx context.Context, equipmentMrid string) ([]*model.DeviceHangTag, error) {
	var list []*model.DeviceHangTag
	if err := r.db.WithContext(ctx).Where("equipment_mrid = ?", equipmentMrid).Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

// ListByTagTypeId 根据牌类型ID查询挂牌列表
func (r *DeviceHangTagRepository) ListByTagTypeId(ctx context.Context, tagTypeId string) ([]*model.DeviceHangTag, error) {
	var list []*model.DeviceHangTag
	if err := r.db.WithContext(ctx).Where("tag_type_id = ?", tagTypeId).Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}
