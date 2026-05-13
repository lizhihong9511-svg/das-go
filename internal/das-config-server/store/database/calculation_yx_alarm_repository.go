package database

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tcalculationyxalarm"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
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

func (r *calculationYxAlarmRepository) RemoveById(c *gin.Context, mrid string) (bool, error) {
	result := r.db.Where("mrid = ?", mrid).Delete(&tcalculationyxalarm.TCalculationYxAlarm{})
	if result.Error != nil {
		return false, fmt.Errorf("删除遥信告警失败: %w", result.Error)
	}
	return true, nil
}

func (r *calculationYxAlarmRepository) RemoveBatchByIds(c *gin.Context, list []string) (bool, error) {
	result := r.db.Where("mrid in ?", list).Delete(&tcalculationyxalarm.TCalculationYxAlarm{})
	if result.Error != nil {
		return false, fmt.Errorf("删除遥信告警失败: %w", result.Error)
	}
	return true, nil
}
func (r *calculationYxAlarmRepository) Add(c *gin.Context, alarm tcalculationyxalarm.TCalculationYxAlarm) (bool, error) {
	var count int64
	result := r.db.WithContext(c).Model(&tcalculationyxalarm.TCalculationYxAlarm{}).Where("mrid = ?", alarm.Mrid).Count(&count)
	if result.Error != nil {
		return false, fmt.Errorf("查询遥信告警失败: %w", result.Error)
	}
	if count > 0 {
		return false, fmt.Errorf("遥信告警已存在")
	}
	result = r.db.WithContext(c).Model(&tcalculationyxalarm.TCalculationYxAlarm{}).Create(&alarm)
	if result.Error != nil {
		return false, fmt.Errorf("插入遥信告警失败: %w", result.Error)
	}
	return true, nil
}

func (r *calculationYxAlarmRepository) Update(c *gin.Context, alarm tcalculationyxalarm.TCalculationYxAlarm) (bool, error) {
	result := r.db.WithContext(c).Model(&tcalculationyxalarm.TCalculationYxAlarm{}).Where("mrid = ?", alarm.Mrid).Updates(&alarm)
	if result.Error != nil {
		return false, fmt.Errorf("更新遥信告警失败: %w", result.Error)
	}
	return true, nil
}

func (r *calculationYxAlarmRepository) Delete(c *gin.Context, mrid string) (bool, error) {
	result := r.db.WithContext(c).Where("mrid = ?", mrid).Delete(&tcalculationyxalarm.TCalculationYxAlarm{})
	if result.Error != nil {
		return false, fmt.Errorf("删除遥信告警失败: %w", result.Error)
	}
	return true, nil
}
func (r *calculationYxAlarmRepository) BatchDelete(c *gin.Context, list []string) (bool, error) {
	result := r.db.WithContext(c).Where("mrid in ?", list).Delete(&tcalculationyxalarm.TCalculationYxAlarm{})
	if result.Error != nil {
		return false, fmt.Errorf("删除遥信告警失败: %w", result.Error)
	}
	return true, nil
}

func (r *calculationYxAlarmRepository) GetById(c *gin.Context, mrid string) (*tcalculationyxalarm.TCalculationYxAlarm, error) {
	var alarm tcalculationyxalarm.TCalculationYxAlarm
	result := r.db.WithContext(c).Where("mrid = ?", mrid).First(&alarm)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, result.Error
	}
	return &alarm, nil
}
