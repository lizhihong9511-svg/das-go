package database_acq

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqsystable"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"time"
)

type acqSysTableRepository struct {
	db *gorm.DB
}

func (a acqSysTableRepository) GetById(context *gin.Context, name string) (*tacqsystable.TSysTable, error) {
	var result tacqsystable.TSysTable
	res := a.db.WithContext(context).Model(&tacqsystable.TSysTable{}).First(&result, "name = ?", name)
	if res.Error != nil {
		return nil, res.Error
	}
	return &result, nil
}

func (a acqSysTableRepository) Publish(context *gin.Context, name string) error {
	times := time.Now().UnixMilli()
	res := a.db.WithContext(context).Model(&tacqsystable.TSysTable{}).Where("name = ?", name).
		UpdateColumn("publish_flag", 1).UpdateColumn("publish_time", times).
		UpdateColumn("version", gorm.Expr("version + 1"))
	if res.Error != nil {
		return res.Error
	}
	return nil
}

func NewAcqSysTableRepository(ds *datastore) store.AcqSysTableRepository {
	return &acqSysTableRepository{
		db: ds.db,
	}
}
