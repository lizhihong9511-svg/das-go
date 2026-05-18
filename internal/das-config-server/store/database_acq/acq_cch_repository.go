package database_acq

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqcch"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type acqCchRepository struct {
	db *gorm.DB
}

func NewAcqCchRepository(ds *datastore) store.AcqCchRepository {
	return &acqCchRepository{
		db: ds.db,
	}
}

func (r acqCchRepository) AddChannel(context *gin.Context, channel *tacqcch.TacqCch) (bool, error) {
	if err := r.db.WithContext(context).Model(&tacqcch.TacqCch{}).Create(&channel).Error; err != nil {
		return false, err
	}
	return true, nil
}
