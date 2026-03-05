package database

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasefeeder"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type feederRepository struct {
	db *gorm.DB
}

func NewFeederRepository(ds *datastore) store.FeederRepository {
	return &feederRepository{
		db: ds.db,
	}
}

func (r *feederRepository) ListAll(context *gin.Context) ([]*tbasefeeder.TBaseFeeder, error) {
	var feeders []*tbasefeeder.TBaseFeeder
	query := r.db.WithContext(context).Model(&tbasefeeder.TBaseFeeder{})
	result := query.Find(&feeders)
	if result.Error != nil {
		return nil, result.Error
	}
	return feeders, nil
}

func (r *feederRepository) ListByStationMrid(context *gin.Context, stationMrid string) ([]*tbasefeeder.TBaseFeeder, error) {
	var feeders []*tbasefeeder.TBaseFeeder
	query := r.db.WithContext(context).Model(&tbasefeeder.TBaseFeeder{})
	result := query.Where("station_mrid = ?", stationMrid).Find(&feeders)
	if result.Error != nil {
		return nil, result.Error
	}
	return feeders, nil
}
