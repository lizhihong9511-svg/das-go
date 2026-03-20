package database

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseelectricityusertype"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type electricityUserTypeRepository struct {
	db *gorm.DB
}

func NewElectricityUserTypeRepository(ds *datastore) store.ElectricityUserTypeRepository {
	return &electricityUserTypeRepository{db: ds.db}
}

func (r electricityUserTypeRepository) ListAll(c *gin.Context) ([]*tbaseelectricityusertype.TBaseElectricityUserType, error) {
	var electricityUserTypeList []*tbaseelectricityusertype.TBaseElectricityUserType
	query := r.db.WithContext(c).Model(&tbaseelectricityusertype.TBaseElectricityUserType{})
	result := query.Find(&electricityUserTypeList)
	if result.Error != nil {
		return nil, result.Error
	}
	return electricityUserTypeList, nil
}
