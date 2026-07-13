package database

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayxalarm"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type scadaYxAlarmRepository struct {
	db *gorm.DB
}

func NewScadaYxAlarmRepository(ds *datastore) store.ScadaYxAlarmRepository {
	return &scadaYxAlarmRepository{
		db: ds.db,
	}
}

func (s scadaYxAlarmRepository) Add(c *gin.Context, alarm tscadayxalarm.TScadaYxAlarm) (bool, error) {
	var count int64
	if err := s.db.WithContext(c).Model(&tscadayxalarm.TScadaYxAlarm{}).
		Where("mrid = ?", alarm.Mrid).
		Count(&count).Error; err != nil {
		return false, err
	}
	if count > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "遥信告警配置信息:唯一标识重复！") // Changed from return false, "记录已存在"
	}
	if err := s.db.WithContext(c).Create(&alarm).Error; err != nil {
		return false, err
	}
	return true, nil
}

func (s scadaYxAlarmRepository) Update(c *gin.Context, yxAlarm tscadayxalarm.TScadaYxAlarm) (bool, error) {
	var count int64
	if err := s.db.WithContext(c).Model(&tscadayxalarm.TScadaYxAlarm{}).
		Where("mrid = ?", yxAlarm.Mrid).
		Count(&count).Error; err != nil {
		return false, err
	}
	if count == 0 {
		if yxAlarm.Mrid == "" {
			return false, errors.WithCode(code.ErrBusinessCode, "遥信告警配置信息:唯一标识为空！")
		}
		s.db.WithContext(c).Model(&tscadayxalarm.TScadaYxAlarm{}).Create(&yxAlarm)
		return true, nil
	}
	res := s.db.WithContext(c).Model(&tscadayxalarm.TScadaYxAlarm{}).Where("mrid = ?", yxAlarm.Mrid).Updates(yxAlarm)
	if res.Error != nil {
		return false, res.Error
	}
	return true, nil
}

func (s scadaYxAlarmRepository) ListMridsByMrids(c *gin.Context, mrids []string) ([]string, error) {
	if len(mrids) == 0 {
		return []string{}, nil
	}
	var result []string
	if err := s.db.WithContext(c).Model(&tscadayxalarm.TScadaYxAlarm{}).
		Where("mrid IN ?", mrids).
		Pluck("mrid", &result).Error; err != nil {
		return nil, err
	}
	return result, nil
}

func (s scadaYxAlarmRepository) SaveBatch(c *gin.Context, list []*tscadayxalarm.TScadaYxAlarm) (bool, error) {
	if len(list) == 0 {
		return true, nil
	}
	if err := s.db.WithContext(c).CreateInBatches(list, 200).Error; err != nil {
		return false, err
	}
	return true, nil
}

func (s scadaYxAlarmRepository) DeleteByMrids(c *gin.Context, mrids []string) (bool, error) {
	if len(mrids) == 0 {
		return true, nil
	}
	if err := s.db.WithContext(c).Model(&tscadayxalarm.TScadaYxAlarm{}).
		Where("mrid IN ?", mrids).
		Delete(&tscadayxalarm.TScadaYxAlarm{}).Error; err != nil {
		return false, err
	}
	return true, nil
}

func (s scadaYxAlarmRepository) DeleteByMrid(c *gin.Context, mrids string) (bool, error) {
	if err := s.db.WithContext(c).Model(&tscadayxalarm.TScadaYxAlarm{}).
		Where("mrid = ?", mrids).
		Delete(&tscadayxalarm.TScadaYxAlarm{}).Error; err != nil {
		return false, err
	}
	return true, nil
}

func (s scadaYxAlarmRepository) UpdateByMrids(c *gin.Context, mrids []string, alarm *tscadayxalarm.TScadaYxAlarm, mark *scada_api.BatchUpdateMarkYXAlarmDTO) (bool, error) {
	if len(mrids) == 0 {
		return true, nil
	}
	updates := make(map[string]interface{})
	if mark.MarkAlarmDelay {
		updates["alarm_delay"] = alarm.AlarmDelay
	}
	if mark.MarkForbitTime {
		updates["forbit_time"] = alarm.ForbitTime
	}
	if mark.MarkD01to10AlarmCfg {
		updates["d1to0_alarm_cfg"] = alarm.D1to0AlarmCfg
		updates["d0to1_alarm_cfg"] = alarm.D0to1AlarmCfg
	}
	if mark.MarkJoinFlag {
		updates["join_flag"] = alarm.JoinFlag
	}
	if len(updates) == 0 {
		return true, nil
	}
	if err := s.db.WithContext(c).Model(&tscadayxalarm.TScadaYxAlarm{}).
		Where("mrid IN ?", mrids).
		Updates(updates).Error; err != nil {
		return false, err
	}
	return true, nil
}

func (s scadaYxAlarmRepository) GetById(c *gin.Context, mrids string) (*tscadayxalarm.TScadaYxAlarm, error) {
	var result tscadayxalarm.TScadaYxAlarm
	if err := s.db.WithContext(c).Model(&tscadayxalarm.TScadaYxAlarm{}).
		Where("mrid = ?", mrids).
		First(&result).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		} else {
			return nil, err
		}
	}
	return &result, nil
}
func (s scadaYxAlarmRepository) SaveOrUpdateBatch(c *gin.Context, list []*tscadayxalarm.TScadaYxAlarm) (bool, error) {
	if len(list) == 0 {
		return true, nil
	}

	tx := s.db.WithContext(c).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	for _, item := range list {
		var existing tscadayxalarm.TScadaYxAlarm
		result := tx.Where("mrid = ?", item.Mrid).First(&existing)

		if result.Error != nil {
			if errors.Is(result.Error, gorm.ErrRecordNotFound) {
				// Record doesn't exist, create new
				if err := tx.Create(item).Error; err != nil {
					tx.Rollback()
					return false, err
				}
			} else {
				// Other error occurred
				tx.Rollback()
				return false, result.Error
			}
		} else {
			// Record exists, update it
			if err := tx.Model(&existing).Updates(item).Error; err != nil {
				tx.Rollback()
				return false, err
			}
		}
	}

	if err := tx.Commit().Error; err != nil {
		return false, err
	}
	return true, nil
}
