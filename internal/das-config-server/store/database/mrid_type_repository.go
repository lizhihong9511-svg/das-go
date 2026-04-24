package database

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasemridtype"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type mridTypeRepository struct {
	db *gorm.DB
}

func NewMridTypeRepository(ds *datastore) store.MridTypeRepository {
	return &mridTypeRepository{
		db: ds.db,
	}
}

func (r *mridTypeRepository) List(c *gin.Context) ([]*tbasemridtype.TBaseMridType, error) {
	var mridTypes []*tbasemridtype.TBaseMridType
	if err := r.db.WithContext(c).Find(&mridTypes).Error; err != nil {
		return nil, err
	}
	return mridTypes, nil
}
