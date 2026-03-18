package database

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseradioareatype"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type radioAreaTypeRepository struct {
	db *gorm.DB
}

func NewRadioAreaTypeRepository(ds *datastore) store.RadioAreaTypeRepository {
	return &radioAreaTypeRepository{
		db: ds.db,
	}
}

func (r *radioAreaTypeRepository) ListAll(c *gin.Context) ([]*tbaseradioareatype.TBaseRadioAreaType, error) {
	var radioAreaTypes []*tbaseradioareatype.TBaseRadioAreaType
	query := r.db.WithContext(c).Model(&tbaseradioareatype.TBaseRadioAreaType{})
	result := query.Find(&radioAreaTypes)
	if result.Error != nil {
		return nil, result.Error
	}
	return radioAreaTypes, nil
}

func (r *radioAreaTypeRepository) FindById(c *gin.Context, id int64) (*tbaseradioareatype.TBaseRadioAreaType, error) {
	var radioAreaType *tbaseradioareatype.TBaseRadioAreaType
	query := r.db.WithContext(c).Model(&tbaseradioareatype.TBaseRadioAreaType{})
	result := query.Where("id = ?", id).First(&radioAreaType)
	if result.Error != nil {
		return nil, result.Error
	}
	return radioAreaType, nil
}
