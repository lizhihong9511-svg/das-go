package database

import (
	"context"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipmenttype"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"gorm.io/gorm"
)

type equipmentTypeRepository struct {
	db *gorm.DB
}

func (e *equipmentTypeRepository) GetEquipmentTypeIds(ctx context.Context, equipmentClass int) ([]*tbaseequipmenttype.TBaseEquipmentType, error) {
	query := e.db.WithContext(ctx)
	query = query.Where("equipment_class = ?", equipmentClass)
	var list []*tbaseequipmenttype.TBaseEquipmentType
	if err := query.Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func NewEquipmentTypeRepository(ds *datastore) store.EquipmentTypeRepository {
	return &equipmentTypeRepository{
		db: ds.db,
	}
}
