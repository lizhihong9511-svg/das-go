package database

import (
	"errors"

	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_basic_alarm"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type basicAlarmRepository struct {
	db *gorm.DB
}

func NewBasicAlarmRepository(ds *datastore) store.BasicAlarmRepository {
	return &basicAlarmRepository{
		db: ds.db,
	}
}

// GetById 根据ID获取基础告警
func (r *basicAlarmRepository) GetById(c *gin.Context, id string) (*t_basic_alarm.TBasicAlarm, error) {
	var basicAlarm t_basic_alarm.TBasicAlarm
	err := r.db.WithContext(c).Where("id = ?", id).First(&basicAlarm).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &basicAlarm, nil
}

// GetOne 获取单个基础告警
func (r *basicAlarmRepository) GetOne(c *gin.Context, condition map[string]interface{}) (*t_basic_alarm.TBasicAlarm, error) {
	var basicAlarm t_basic_alarm.TBasicAlarm
	query := r.db.WithContext(c)
	for k, v := range condition {
		query = query.Where(k+" = ?", v)
	}
	err := query.First(&basicAlarm).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &basicAlarm, nil
}

// Save 保存基础告警
func (r *basicAlarmRepository) Save(c *gin.Context, basicAlarm *t_basic_alarm.TBasicAlarm) (bool, error) {
	err := r.db.WithContext(c).Create(basicAlarm).Error
	if err != nil {
		return false, err
	}
	return true, nil
}

// Update 更新基础告警
func (r *basicAlarmRepository) Update(c *gin.Context, basicAlarm *t_basic_alarm.TBasicAlarm) (bool, error) {
	err := r.db.WithContext(c).Model(&t_basic_alarm.TBasicAlarm{}).Where("id = ?", basicAlarm.Id).Updates(basicAlarm).Error
	if err != nil {
		return false, err
	}
	return true, nil
}

// SaveOrUpdate 保存或更新基础告警
func (r *basicAlarmRepository) SaveOrUpdate(c *gin.Context, basicAlarm *t_basic_alarm.TBasicAlarm) (bool, error) {
	var existing t_basic_alarm.TBasicAlarm
	result := r.db.WithContext(c).Where("id = ?", basicAlarm.Id).First(&existing)

	// 如果记录不存在，则创建新记录
	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		err := r.db.WithContext(c).Create(basicAlarm).Error
		if err != nil {
			return false, err
		}
		return true, nil
	} else if result.Error != nil {
		// 其他错误情况
		return false, result.Error
	}

	// 如果记录存在，则更新记录
	err := r.db.WithContext(c).Model(&existing).Updates(basicAlarm).Error
	if err != nil {
		return false, err
	}
	return true, nil
}

// Page 分页查询基础告警
func (r *basicAlarmRepository) Page(c *gin.Context, pageNum, pageSize int, stationMrid, subregionMrid, radioAreaMrid, feederMrid *string, operationType, alarmState *int, keyword *string) ([]*t_basic_alarm.TBasicAlarm, int64, error) {
	var basicAlarms []*t_basic_alarm.TBasicAlarm
	var total int64

	db := r.db.WithContext(c).Model(&t_basic_alarm.TBasicAlarm{})

	// 构建查询条件
	if feederMrid != nil && *feederMrid != "" {
		db = db.Where("feeder_mrid = ?", *feederMrid)
	}
	if stationMrid != nil && *stationMrid != "" {
		db = db.Where("station_mrid = ?", *stationMrid)
	}
	if radioAreaMrid != nil && *radioAreaMrid != "" {
		db = db.Where("radio_area_mrid = ?", *radioAreaMrid)
	}
	if subregionMrid != nil && *subregionMrid != "" {
		db = db.Where("subregion_mrid = ?", *subregionMrid)
	}
	if operationType != nil {
		db = db.Where("operation_type = ?", *operationType)
	}
	if alarmState != nil {
		db = db.Where("alarm_state = ?", *alarmState)
	}
	if keyword != nil && *keyword != "" {
		db = db.Where("equipment_name LIKE ?", "%"+*keyword+"%")
	}

	// 获取总数
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询并按告警时间降序排列
	offset := (pageNum - 1) * pageSize
	if err := db.Offset(offset).Limit(pageSize).Order("alarm_time DESC").Find(&basicAlarms).Error; err != nil {
		return nil, 0, err
	}

	return basicAlarms, total, nil
}

// CountType 统计不同类型的基础告警
func (r *basicAlarmRepository) CountType(c *gin.Context, stationMrid, subregionMrid, radioAreaMrid, feederMrid *string, operationType, alarmState *int, keyword *string) (*api.TBasicAlarmDTO, error) {
	var result api.TBasicAlarmDTO

	db := r.db.WithContext(c).Model(&t_basic_alarm.TBasicAlarm{})

	// 构建查询条件
	if feederMrid != nil && *feederMrid != "" {
		db = db.Where("feeder_mrid = ?", *feederMrid)
	}
	if stationMrid != nil && *stationMrid != "" {
		db = db.Where("station_mrid = ?", *stationMrid)
	}
	if radioAreaMrid != nil && *radioAreaMrid != "" {
		db = db.Where("radio_area_mrid = ?", *radioAreaMrid)
	}
	if subregionMrid != nil && *subregionMrid != "" {
		db = db.Where("subregion_mrid = ?", *subregionMrid)
	}
	if operationType != nil {
		db = db.Where("operation_type = ?", *operationType)
	}
	if alarmState != nil {
		db = db.Where("alarm_state = ?", *alarmState)
	}
	if keyword != nil && *keyword != "" {
		db = db.Where("equipment_name LIKE ?", "%"+*keyword+"%")
	}

	// 执行统计查询
	type CountResult struct {
		AlarmTotal         int64 `json:"alarm_total"`
		SetTotal           int64 `json:"set_total"`
		TagTotal           int64 `json:"tag_total"`
		JumpTotal          int64 `json:"jump_total"`
		YxBlockTotal       int64 `json:"yx_block_total"`
		AlarmSuppressTotal int64 `json:"alarm_suppress_total"`
	}

	var countResult CountResult
	err := db.Select(`
		COUNT(*) as alarm_total,
		SUM(CASE WHEN operation_type = 1 THEN 1 ELSE 0 END) as set_total,
		SUM(CASE WHEN operation_type = 2 THEN 1 ELSE 0 END) as tag_total,
		SUM(CASE WHEN operation_type = 3 THEN 1 ELSE 0 END) as jump_total,
		SUM(CASE WHEN operation_type = 4 THEN 1 ELSE 0 END) as yx_block_total,
		SUM(CASE WHEN operation_type = 5 THEN 1 ELSE 0 END) as alarm_suppress_total
	`).Scan(&countResult).Error

	if err != nil {
		return nil, err
	}

	// 设置结果
	result.AlarmTotal = &countResult.AlarmTotal
	result.SetTotal = &countResult.SetTotal
	result.TagTotal = &countResult.TagTotal
	result.JumpTotal = &countResult.JumpTotal
	result.YxBlockTotal = &countResult.YxBlockTotal
	result.AlarmSuppressTotal = &countResult.AlarmSuppressTotal

	return &result, nil
}
