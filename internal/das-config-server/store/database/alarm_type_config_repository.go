package database

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasealarmtype"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type alarmTypeConfigRepository struct {
	db *gorm.DB
}

func NewAlarmTypeConfigRepository(ds *datastore) store.AlarmTypeConfigRepository {
	return &alarmTypeConfigRepository{
		db: ds.db,
	}
}

func (r *alarmTypeConfigRepository) List(c *gin.Context) ([]*tbasealarmtype.TBaseAlarmType, error) {
	var alarmTypes []*tbasealarmtype.TBaseAlarmType
	if err := r.db.WithContext(c).Find(&alarmTypes).Error; err != nil {
		return nil, err
	}
	return alarmTypes, nil
}
