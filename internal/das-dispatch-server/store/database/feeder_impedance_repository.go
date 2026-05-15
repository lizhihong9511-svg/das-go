package database

import (
	"context"

	"git.utapp.cn/das-go/internal/das-dispatch-server/api"
	"gorm.io/gorm"
)

// FeederImpedanceRepository 馈线阻抗仓储实现
type FeederImpedanceRepository struct {
	db *gorm.DB
}

// NewFeederImpedanceRepository 创建馈线阻抗仓储实例
func NewFeederImpedanceRepository(ds *datastore) *FeederImpedanceRepository {
	return &FeederImpedanceRepository{db: ds.db}
}

// FindByFeederType 根据馈线型号查询阻抗信息
func (r *FeederImpedanceRepository) FindByFeederType(ctx context.Context, feederType string) (*api.FeederImpedance, error) {
	var impedance api.FeederImpedance
	err := r.db.WithContext(ctx).
		Where("feeder_type = ?", feederType).
		First(&impedance).Error
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &impedance, nil
}

// SelectAll 查询所有馈线阻抗
func (r *FeederImpedanceRepository) SelectAll(ctx context.Context) ([]*api.FeederImpedance, error) {
	var list []*api.FeederImpedance
	err := r.db.WithContext(ctx).Find(&list).Error
	return list, err
}
