package database

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasevoltagelevel"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type voltageLevelRepository struct {
	db *gorm.DB
}

func NewVoltageLevelRepository(ds *datastore) store.VoltageLevelRepository {
	return &voltageLevelRepository{
		db: ds.db,
	}
}

func (v voltageLevelRepository) ListVoltageLevel(c *gin.Context, mrid string, base *int64, name string) ([]*tbasevoltagelevel.TBaseVoltageLevel, error) {
	var voltageLevels []*tbasevoltagelevel.TBaseVoltageLevel
	query := v.db.WithContext(c).Model(&tbasevoltagelevel.TBaseVoltageLevel{})
	if mrid != "" {
		query = query.Where("station_mrid = ?", mrid)
	}
	if base != nil && *base != 0 {
		query = query.Where("voltage_base = ?", base)
	}
	if name != "" {
		query = query.Where("name like ?", "%"+name+"%")
	}
	err := query.Find(&voltageLevels).Error
	return voltageLevels, err
}
