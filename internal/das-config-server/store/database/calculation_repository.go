package database

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tcalculation"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type calculationRepository struct {
	db *gorm.DB
}

func NewCalculationRepository(ds *datastore) store.CalculationRepository {
	return &calculationRepository{db: ds.db}
}

func (r *calculationRepository) GetByMrids(set []string) ([]*tcalculation.TCalculation, error) {
	var calculations []*tcalculation.TCalculation
	if err := r.db.Where("mrid IN ?", set).Find(&calculations).Error; err != nil {
		return nil, err
	}
	return calculations, nil
}

func (r *calculationRepository) SaveOrUpdateBatch(list []*tcalculation.TCalculation) (bool, error) {
	if len(list) == 0 {
		return false, nil
	}
	// 使用 ON CONFLICT 实现批量插入或更新
	err := r.db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "mrid"}}, // 根据 MRID 判断冲突
		DoUpdates: clause.AssignmentColumns([]string{
			"name", "alarm_dband", "description", "expr",
			"mrid_type", "eval_type", "type", "period",
			"station_mrid", "equipment_mrid", "enable_flag", "save_period", "delay",
			"reset", "extreme_flag",
		}),
	}).CreateInBatches(list, 200).Error // 每批 200 条

	if err != nil {
		return false, fmt.Errorf("批量保存计算点失败: %w", err)
	}

	return true, nil
}
