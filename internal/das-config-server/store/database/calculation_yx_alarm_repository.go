package database

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tcalculationyxalarm"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type calculationYxAlarmRepository struct {
	db *gorm.DB
}

func NewCalculationYxAlarmRepository(ds *datastore) store.CalculationYxAlarmRepository {
	return &calculationYxAlarmRepository{db: ds.db}
}

func (r *calculationYxAlarmRepository) SaveOrUpdateBatch(list []*tcalculationyxalarm.TCalculationYxAlarm) (bool, error) {
	if len(list) == 0 {
		return true, nil
	}
	// 使用 ON CONFLICT 实现批量插入或更新
	err := r.db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "mrid"}}, // 根据 MRID 判断冲突
		DoUpdates: clause.AssignmentColumns([]string{
			"name", "alarm_delay", "forbit_time", "d1to0_alarm_cfg",
			"d0to1_alarm_cfg", "join_flag", "extend", "detail_type", "detail_content",
		}),
	}).CreateInBatches(list, 200).Error // 每批 200 条

	if err != nil {
		return false, fmt.Errorf("批量保存遥信告警失败: %w", err)
	}

	return true, nil
}
