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

// ListByManagerIds 根据管理ID集合查询控制记录
func (repo *BalanceControlLogRepository) ListByManagerIds(ctx context.Context, managerIds []string) ([]*api.BalanceControlLog, error) {
	// 如果管理ID集合为空，返回空列表
	if len(managerIds) == 0 {
		return []*api.BalanceControlLog{}, nil
	}

	var logs []*api.BalanceControlLog
	query := repo.db.WithContext(ctx)

	// 使用 IN 查询管理ID集合
	query = query.Where("control_manage_id IN ?", managerIds)

	err := query.Find(&logs).Error
	if err != nil {
		return nil, err
	}
	return logs, nil
}
