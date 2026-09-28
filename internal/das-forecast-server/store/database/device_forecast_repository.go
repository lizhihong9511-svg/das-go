// @File device_forecast_repository.go
// @Description 预测任务仓储实现
// @Author  wuhanqin

package database

import (
	"context"
	"errors"

	"git.utapp.cn/das-go/internal/das-forecast-server/store"
	"gorm.io/gorm"
)

// deviceForecastRepository 预测任务仓储 GORM 实现
type deviceForecastRepository struct {
	db *gorm.DB
}

// NewDeviceForecastRepository 构造预测任务仓储
func NewDeviceForecastRepository(ds *datastore) store.DeviceForecastRepository {
	return &deviceForecastRepository{db: ds.db}
}

func (r *deviceForecastRepository) Save(ctx context.Context, task interface{}) error {
	if task == nil {
		return errors.New("task is nil")
	}
	return r.db.WithContext(ctx).Create(task).Error
}

func (r *deviceForecastRepository) Ping(ctx context.Context) error {
	if r.db == nil {
		return errors.New("db is nil")
	}
	sqlDB, err := r.db.DB()
	if err != nil {
		return err
	}
	return sqlDB.PingContext(ctx)
}