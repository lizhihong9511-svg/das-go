package database

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipmentclass"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type equipmentClassRepository struct {
	db *gorm.DB
}

func NewEquipmentClassRepository(ds *datastore) store.EquipmentClassRepository {
	return &equipmentClassRepository{
		db: ds.db,
	}
}

func (r *equipmentClassRepository) List(c *gin.Context) ([]*tbaseequipmentclass.TBaseEquipmentClass, error) {
	var equipmentClasses []*tbaseequipmentclass.TBaseEquipmentClass
	if err := r.db.Find(&equipmentClasses).Error; err != nil {
		return nil, err
	}
	return equipmentClasses, nil
}
