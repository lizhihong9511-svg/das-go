package database_acq

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqprotocol"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type acqProtocolRepository struct {
	db *gorm.DB
}

func NewAcqProtocolRepository(ds *datastore) store.AcqProtocolRepository {
	return &acqProtocolRepository{
		db: ds.db,
	}
}

func (a acqProtocolRepository) GetOneById(c *gin.Context, temp string) (*tacqprotocol.TacqProtocol, error) {
	var result tacqprotocol.TacqProtocol
	if err := a.db.WithContext(c).First(&result, temp).Error; err != nil {
		return nil, err
	}
	return &result, nil
}
