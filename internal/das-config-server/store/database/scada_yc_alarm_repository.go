package database

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadaycalarm"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type scadaYcAlarmRepository struct {
	db *gorm.DB
}

func NewScadaYcAlarmRepository(ds *datastore) store.ScadaYcAlarmRepository {
	return &scadaYcAlarmRepository{
		db: ds.db,
	}
}

func (s scadaYcAlarmRepository) UpdateByMrids(c *gin.Context, mrids []string, alarm *tscadaycalarm.TScadaYcAlarm, mark *scada_api.BatchUpdateMarkYCAlarmDTO) (bool, error) {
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
	if mark.MarkJoinFlag {
		updates["join_flag"] = alarm.JoinFlag
	}
	if mark.MarkLimit123HighLowCfg {
		updates["limit1_high_cfg"] = alarm.Limit1HighCfg
		updates["limit1_low_cfg"] = alarm.Limit1LowCfg
		updates["limit2_high_cfg"] = alarm.Limit2HighCfg
		updates["limit2_low_cfg"] = alarm.Limit2LowCfg
		updates["limit3_high_cfg"] = alarm.Limit3HighCfg
		updates["limit3_low_cfg"] = alarm.Limit3LowCfg
	}
	if len(updates) == 0 {
		return true, nil
	}
	if err := s.db.WithContext(c).Model(&tscadaycalarm.TScadaYcAlarm{}).
		Where("mrid IN ?", mrids).
		Updates(updates).Error; err != nil {
		return false, err
	}
	return true, nil
}

func (s scadaYcAlarmRepository) SaveBatch(c *gin.Context, alarms []*tscadaycalarm.TScadaYcAlarm) (bool, error) {
	if len(alarms) == 0 {
		return true, nil
	}
	if err := s.db.WithContext(c).CreateInBatches(alarms, 200).Error; err != nil {
		return false, err
	}
	return true, nil
}

func (s scadaYcAlarmRepository) DeleteByMrids(c *gin.Context, list []string) (bool, error) {
	if len(list) == 0 {
		return true, nil
	}
	if err := s.db.WithContext(c).Model(&tscadaycalarm.TScadaYcAlarm{}).
		Where("mrid IN ?", list).
		Delete(&tscadaycalarm.TScadaYcAlarm{}).Error; err != nil {
		return false, err
	}
	return true, nil
}

func (s scadaYcAlarmRepository) Add(c *gin.Context, alarm tscadaycalarm.TScadaYcAlarm) (bool, error) {
	var count int64
	if err := s.db.WithContext(c).Model(&tscadaycalarm.TScadaYcAlarm{}).
		Where("mrid = ?", alarm.Mrid).
		Count(&count).Error; err != nil {
		return false, err
	}
	if count > 0 {
		return false, errors.New("遥信告警配置信息:唯一标识重复！") // Changed from return false, "记录已存在"
	}
	if err := s.db.WithContext(c).Create(&alarm).Error; err != nil {
		return false, err
	}
	return true, nil
}

func (s scadaYcAlarmRepository) Update(c *gin.Context, alarm tscadaycalarm.TScadaYcAlarm) (bool, error) {
	var count int64
	if err := s.db.WithContext(c).Model(&tscadaycalarm.TScadaYcAlarm{}).
		Where("mrid = ?", alarm.Mrid).
		Count(&count).Error; err != nil {
		return false, err
	}
	if count == 0 {
		if alarm.Mrid == "" {
			return false, errors.WithCode(code.ErrBusinessCode, "遥测告警配置信息:唯一标识为空！")
		}
		s.db.WithContext(c).Model(&tscadaycalarm.TScadaYcAlarm{}).Create(&alarm)
		return true, nil
	}
	if err := s.db.WithContext(c).Model(&tscadaycalarm.TScadaYcAlarm{}).
		Where("mrid = ?", alarm.Mrid).
		Updates(alarm).Error; err != nil {
		return false, err
	}
	return true, nil
}

func (s scadaYcAlarmRepository) Delete(c *gin.Context, mrid string) (bool, error) {
	if err := s.db.WithContext(c).Model(&tscadaycalarm.TScadaYcAlarm{}).
		Where("mrid = ?", mrid).
		Delete(&tscadaycalarm.TScadaYcAlarm{}).Error; err != nil {
		return false, err
	}
	return true, nil
}

func (s scadaYcAlarmRepository) BatchDelete(c *gin.Context, list []string) (bool, error) {
	if len(list) == 0 {
		return true, nil
	}
	if err := s.db.WithContext(c).Model(&tscadaycalarm.TScadaYcAlarm{}).
		Where("mrid IN ?", list).
		Delete(&tscadaycalarm.TScadaYcAlarm{}).Error; err != nil {
		return false, err
	}
	return true, nil
}
func (s scadaYcAlarmRepository) GetById(c *gin.Context, mrid string) (*tscadaycalarm.TScadaYcAlarm, error) {
	var alarm tscadaycalarm.TScadaYcAlarm
	// 1. 查询
	err := s.db.WithContext(c).
		Model(&tscadaycalarm.TScadaYcAlarm{}).
		Where("mrid = ?", mrid).
		First(&alarm).Error

	// 2. 处理：没找到 → 不报错，返回 nil
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	// 3. 真正的异常才返回错误
	if err != nil {
		return nil, err
	}
	return &alarm, nil
}
