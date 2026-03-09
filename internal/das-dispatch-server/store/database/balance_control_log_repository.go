package database

import (
	"context"
	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"git.utapp.cn/das-go/internal/das-dispatch-server/enums"
	"gorm.io/gorm"
)

type BalanceControlLogRepository struct {
	db *gorm.DB
}

func NewBalanceControlLogRepository(ds *datastore) *BalanceControlLogRepository {
	return &BalanceControlLogRepository{db: ds.db}
}

func (repo *BalanceControlLogRepository) GetByAreaId(ctx context.Context, areaId string, assessType enums.AssessTypeEnum) ([]*api.BalanceControlLog, error) {
	var logs []*api.BalanceControlLog
	query := repo.db.WithContext(ctx)
	if areaId != "" {
		query = query.Where("area_id = ?", areaId)
	}
	// 根据控制类型筛选：ACTIVE-有功控制, REACTIVE-无功控制
	if assessType != "" {
		query = query.Where("control_type = ?", assessType)
	}
	err := query.Find(&logs).Error
	if err != nil {
		return nil, err
	}
	return logs, nil
}
