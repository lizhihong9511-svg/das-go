package database

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseradioarea"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type radioAreaRepository struct {
	db *gorm.DB
}

func NewRadioAreaRepository(ds *datastore) store.RadioAreaRepository {
	return &radioAreaRepository{
		db: ds.db,
	}
}

func (r *radioAreaRepository) ListAll(c *gin.Context) ([]*tbaseradioarea.TBaseRadioArea, error) {
	var radioAreas []*tbaseradioarea.TBaseRadioArea
	query := r.db.WithContext(c).Model(&tbaseradioarea.TBaseRadioArea{})
	result := query.Find(&radioAreas)
	if result.Error != nil {
		return nil, result.Error
	}
	return radioAreas, nil
}
