package database

import (
	"context"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipmentsmalltype"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"gorm.io/gorm"
)

type equipmentSmallTypeRepository struct {
	db *gorm.DB
}

func NewEquipmentSmallTypeRepository(ds *datastore) store.EquipmentSmallTypeRepository {
	return &equipmentSmallTypeRepository{db: ds.db}
}

func (r *equipmentSmallTypeRepository) GetEquipmentSmallTypeIdsByAliasName(ctx context.Context, aliasName []string) ([]*tbaseequipmentsmalltype.TBaseEquipmentSmalltype, error) {
	var result []*tbaseequipmentsmalltype.TBaseEquipmentSmalltype
	return result, r.db.WithContext(ctx).Where("alias_name IN ?", aliasName).Find(&result).Error
}
