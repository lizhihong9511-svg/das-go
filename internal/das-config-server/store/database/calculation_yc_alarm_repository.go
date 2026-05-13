package database

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tcalculationycalarm"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type calculationYcAlarmRepository struct {
	db *gorm.DB
}

func NewCalculationYcAlarmRepository(ds *datastore) store.CalculationYcAlarmRepository {
	return &calculationYcAlarmRepository{db: ds.db}
}

func (r *calculationYcAlarmRepository) SaveOrUpdateBatch(list []*tcalculationycalarm.TCalculationYcAlarm) (bool, error) {
	if len(list) == 0 {
		return true, nil
	}
	// 使用 ON CONFLICT 实现批量插入或更新
	err := r.db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "mrid"}}, // 根据 MRID 判断冲突
		DoUpdates: clause.AssignmentColumns([]string{
			"name", "alarm_dband", "alarm_delay", "join_flag",
			"forbit_time", "reason_alarm_cfg", "rot_alarm_cfg", "limit1_high_cfg",
			"limit1_low_cfg", "limit2_high_cfg", "limit2_low_cfg", "limit3_high_cfg", "limit3_low_cfg",
			"extend", "detail_type", "detail_content",
		}),
	}).CreateInBatches(list, 200).Error // 每批 200 条

	if err != nil {
		return false, fmt.Errorf("批量保存遥测告警失败: %w", err)
	}

	return true, nil
}

func (r *calculationYcAlarmRepository) RemoveById(c *gin.Context, mrid string) (bool, error) {
	result := r.db.WithContext(c).Where("mrid = ?", mrid).Delete(&tcalculationycalarm.TCalculationYcAlarm{})
	if result.Error != nil {
		return false, fmt.Errorf("删除遥测告警失败: %w", result.Error)
	}
	return true, nil
}

func (r *calculationYcAlarmRepository) RemoveBatchByIds(c *gin.Context, list []string) (bool, error) {
	result := r.db.WithContext(c).Where("mrid in ?", list).Delete(&tcalculationycalarm.TCalculationYcAlarm{})
	if result.Error != nil {
		return false, fmt.Errorf("删除遥测告警失败: %w", result.Error)
	}
	return true, nil
}

func (r *calculationYcAlarmRepository) Add(c *gin.Context, alarm tcalculationycalarm.TCalculationYcAlarm) (bool, error) {
	var count int64
	result := r.db.WithContext(c).Model(&tcalculationycalarm.TCalculationYcAlarm{}).Where("mrid = ?", alarm.Mrid).Count(&count)
	if result.Error != nil {
		return false, fmt.Errorf("查询遥测告警失败: %w", result.Error)
	}
	if count > 0 {
		return false, fmt.Errorf("遥测告警已存在")
	}
	result = r.db.WithContext(c).Model(&tcalculationycalarm.TCalculationYcAlarm{}).Create(&alarm)
	if result.Error != nil {
		return false, fmt.Errorf("插入遥测告警失败: %w", result.Error)
	}
	return true, nil
}

func (r *calculationYcAlarmRepository) Update(c *gin.Context, alarm tcalculationycalarm.TCalculationYcAlarm) (bool, error) {
	result := r.db.WithContext(c).Model(&tcalculationycalarm.TCalculationYcAlarm{}).Where("mrid = ?", alarm.Mrid).Updates(&alarm)
	if result.Error != nil {
		return false, fmt.Errorf("更新遥测告警失败: %w", result.Error)
	}
	return true, nil
}

func (r *calculationYcAlarmRepository) Delete(c *gin.Context, mrid string) (bool, error) {
	result := r.db.WithContext(c).Where("mrid = ?", mrid).Delete(&tcalculationycalarm.TCalculationYcAlarm{})
	if result.Error != nil {
		return false, fmt.Errorf("删除遥测告警失败: %w", result.Error)
	}
	return true, nil
}
func (r *calculationYcAlarmRepository) BatchDelete(c *gin.Context, list []string) (bool, error) {
	result := r.db.WithContext(c).Where("mrid in ?", list).Delete(&tcalculationycalarm.TCalculationYcAlarm{})
	if result.Error != nil {
		return false, fmt.Errorf("删除遥测告警失败: %w", result.Error)
	}
	return true, nil
}

func (r *calculationYcAlarmRepository) GetById(c *gin.Context, mrid string) (*tcalculationycalarm.TCalculationYcAlarm, error) {
	var alarm tcalculationycalarm.TCalculationYcAlarm
	result := r.db.WithContext(c).Where("mrid = ?", mrid).First(&alarm)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, result.Error
	}
	return &alarm, nil
}
