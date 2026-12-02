package database

import (
	"fmt"

	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/frequent_alarm"
	"git.utapp.cn/das-go/internal/das-config-server/enums/alarm_status"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_frequent_alarm"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// frequentAlarmRepository 频繁告警仓储实现
type frequentAlarmRepository struct {
	db *gorm.DB
}

// NewFrequentAlarmRepository 创建频繁告警仓储实例
func NewFrequentAlarmRepository(ds *datastore) store.FrequentAlarmRepository {
	return &frequentAlarmRepository{db: ds.db}
}

// PageFrequentAlarm 分页查询频繁告警
func (r *frequentAlarmRepository) PageFrequentAlarm(c *gin.Context, query *api.FrequentAlarmQuery) (*frequent_alarm.PageResult, error) {
	var records []*t_frequent_alarm.TFrequentAlarm

	// 构建查询条件
	db := r.db.WithContext(c).Model(&t_frequent_alarm.TFrequentAlarm{})

	if query.EquipmentName != "" {
		db = db.Where("equipment_name LIKE ?", "%"+query.EquipmentName+"%")
	}

	if query.AlarmStatus != nil {
		db = db.Where("alarm_status IN ?", query.AlarmStatus.StorageValues())
	}

	if query.SubregionMrid != "" {
		db = db.Where("subregion_mrid = ?", query.SubregionMrid)
	}

	if query.RegionMrid != "" {
		db = db.Where("region_mrid = ?", query.RegionMrid)
	}

	if query.JitterStartTime != "" {
		db = db.Where("jitter_start_time >= ?", query.JitterStartTime)
	}

	if query.JitterLastUpdateTime != "" {
		db = db.Where("jitter_last_update_time <= ?", query.JitterLastUpdateTime)
	}

	// 计算总数
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("查询频繁告警总数失败: %w", err)
	}

	// 设置默认分页参数
	page := query.Page
	if page <= 0 {
		page = 1
	}
	rows := query.Rows
	if rows <= 0 {
		rows = 20
	}

	// 分页查询
	offset := (page - 1) * rows
	if err := db.Offset(offset).Limit(rows).Order("jitter_start_time DESC").Find(&records).Error; err != nil {
		return nil, fmt.Errorf("分页查询频繁告警失败: %w", err)
	}

	// 将指针切片转换为值切片
	convertedRecords := make([]t_frequent_alarm.TFrequentAlarm, len(records))
	for i, record := range records {
		convertedRecords[i] = *record
	}

	return &frequent_alarm.PageResult{
		Records: convertedRecords,
		Page:    page,
		Size:    rows,
		Total:   total,
	}, nil
}

// RestoreAlarm 根据ID列表恢复告警
func (r *frequentAlarmRepository) RestoreAlarm(c *gin.Context, ids []string) (bool, error) {
	if len(ids) == 0 {
		return false, fmt.Errorf("ID列表不能为空")
	}

	// 更新告警状态为已恢复
	status := alarm_status.HAS_RESTORE
	result := r.db.WithContext(c).Model(&t_frequent_alarm.TFrequentAlarm{}).
		Where("id IN ?", ids).
		Update("alarm_status", status)

	if result.Error != nil {
		return false, fmt.Errorf("更新告警状态失败: %w", result.Error)
	}

	return result.RowsAffected > 0, nil
}

// GetFrequentAlarmsByIds 根据ID列表获取频繁告警记录
func (r *frequentAlarmRepository) GetFrequentAlarmsByIds(c *gin.Context, ids []string) ([]*t_frequent_alarm.TFrequentAlarm, error) {
	var records []*t_frequent_alarm.TFrequentAlarm

	if len(ids) == 0 {
		return records, nil
	}

	if err := r.db.WithContext(c).Where("id IN ?", ids).Find(&records).Error; err != nil {
		return nil, fmt.Errorf("根据ID列表查询频繁告警失败: %w", err)
	}

	return records, nil
}

// GetById 根据ID获取频繁告警
// 对应Java: getById
func (r *frequentAlarmRepository) GetById(c *gin.Context, id int64) (*t_frequent_alarm.TFrequentAlarm, error) {
	var alarm t_frequent_alarm.TFrequentAlarm

	if err := r.db.WithContext(c).Where("id = ?", id).First(&alarm).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil // 记录不存在，返回nil
		}
		return nil, fmt.Errorf("根据ID查询频繁告警失败: %w", err)
	}

	return &alarm, nil
}

// SaveOrUpdate 保存或更新频繁告警（对应Java: saveOrUpdate）
// 逻辑：ID为空 或 数据库中不存在 → INSERT；ID存在 → UPDATE
func (r *frequentAlarmRepository) SaveOrUpdate(c *gin.Context, alarm *t_frequent_alarm.TFrequentAlarm) (bool, error) {
	if alarm == nil {
		return false, fmt.Errorf("告警对象不能为空")
	}

	// 对应Java: StringUtils.checkValNull(idVal)
	// 如果ID为0（空），直接插入
	if alarm.Id == 0 {
		if err := r.db.WithContext(c).Create(alarm).Error; err != nil {
			return false, fmt.Errorf("保存频繁告警失败: %w", err)
		}
		return true, nil
	}

	// 对应Java: Objects.isNull(getById((Serializable) idVal))
	// 查询数据库中是否存在该记录
	existingAlarm, err := r.GetById(c, alarm.Id)
	if err != nil {
		return false, fmt.Errorf("查询频繁告警失败: %w", err)
	}

	// 判断：记录不存在 → INSERT；记录存在 → UPDATE
	if existingAlarm == nil {
		// INSERT（对应Java: save(entity)）
		// 模型中配置 autoIncrement:false，GORM不会尝试SET IDENTITY_INSERT
		if err := r.db.WithContext(c).Create(alarm).Error; err != nil {
			return false, fmt.Errorf("保存频繁告警失败: %w", err)
		}
	} else {
		// UPDATE（对应Java: updateById(entity)）
		result := r.db.WithContext(c).Model(&t_frequent_alarm.TFrequentAlarm{}).
			Where("id = ?", alarm.Id).
			Updates(alarm)

		if result.Error != nil {
			return false, fmt.Errorf("更新频繁告警失败: %w", result.Error)
		}
	}

	return true, nil
}

// UpdateById 根据ID更新频繁告警
// 对应Java: updateById
func (r *frequentAlarmRepository) UpdateById(c *gin.Context, alarm *t_frequent_alarm.TFrequentAlarm) (bool, error) {
	if alarm == nil {
		return false, fmt.Errorf("告警对象不能为空")
	}

	if alarm.Id == 0 {
		return false, fmt.Errorf("ID不能为0")
	}

	// 频繁动作仅更新计数、时间和开关位，手动恢复状态由 RestoreAlarm 更新。
	result := r.db.WithContext(c).Model(&t_frequent_alarm.TFrequentAlarm{}).
		Where("id = ?", alarm.Id).
		Updates(map[string]interface{}{
			"current_status":          alarm.CurrentStatus,
			"action_count":            alarm.ActionCount,
			"jitter_last_update_time": alarm.JitterLastUpdateTime,
		})

	if result.Error != nil {
		return false, fmt.Errorf("根据ID更新频繁告警失败: %w", result.Error)
	}

	return result.RowsAffected > 0, nil
}
