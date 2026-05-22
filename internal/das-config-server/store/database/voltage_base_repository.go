package database

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasevoltagebase"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type voltageBaseRepository struct {
	db *gorm.DB
}

func NewVoltageBaseRepository(ds *datastore) store.VoltageBaseRepository {
	return &voltageBaseRepository{
		db: ds.db,
	}
}

func (v voltageBaseRepository) GetAllMrid(c *gin.Context) []*tbasevoltagebase.TBaseVoltageBase {
	var result []*tbasevoltagebase.TBaseVoltageBase
	v.db.WithContext(c).Model(&tbasevoltagebase.TBaseVoltageBase{}).Where("res_id is not null or res_id != ''").Find(&result)
	return result
}

func (v voltageBaseRepository) List(c *gin.Context) ([]*tbasevoltagebase.TBaseVoltageBase, error) {
	var result []*tbasevoltagebase.TBaseVoltageBase
	v.db.WithContext(c).Model(&tbasevoltagebase.TBaseVoltageBase{}).Find(&result)
	return result, nil
}
