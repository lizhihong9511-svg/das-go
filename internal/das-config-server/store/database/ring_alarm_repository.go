package database

import (
	"fmt"

	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_ring_alarm"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type ringAlarmRepository struct {
	db *gorm.DB
}

func NewRingAlarmRepository(ds *datastore) store.RingAlarmRepository {
	return &ringAlarmRepository{
		db: ds.db,
	}
}

// Page 根据条件分页查询合环告警
// 对应MyBatis: baseMapper.page(page,stationMridList,stationMrid,feederMrid,keyword,startTimeStamp,endTimeStamp)
func (r *ringAlarmRepository) Page(c *gin.Context, stationMridList []string, stationMrid, feederMrid, keyword string, startTime, endTime int64, page, rows int64) ([]*t_ring_alarm.TRingAlarm, int64, error) {
	var total int64
	query := r.db.WithContext(c).Model(&t_ring_alarm.TRingAlarm{})

	// 厂站ID列表条件（来自子区域）
	if len(stationMridList) > 0 {
		query = query.Where("station_one_mrid IN ? OR station_two_mrid IN ?", stationMridList, stationMridList)
	}

	// 厂站ID条件（单个）
	if stationMrid != "" {
		query = query.Where("station_one_mrid = ? OR station_two_mrid = ?", stationMrid, stationMrid)
	}

	// 馈线ID条件
	if feederMrid != "" {
		query = query.Where("feeder_one_mrid = ? OR feeder_two_mrid = ?", feederMrid, feederMrid)
	}

	// 关键字条件（模糊搜索设备名称、站点名称、馈线名称）
	if keyword != "" {
		query = query.Where("equipment_name LIKE ? OR station_one_name LIKE ? OR station_two_name LIKE ? OR feeder_one_name LIKE ? OR feeder_two_name LIKE ?",
			keyword, keyword, keyword, keyword, keyword)
	}

	// 时间范围条件（使用毫秒时间戳进行比较）
	if startTime != 0 {
		query = query.Where("date_time_stamp >= ?", startTime)
	}
	if endTime != 0 {
		query = query.Where("date_time_stamp <= ?", endTime)
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}

	// 分页查询数据
	var records []*t_ring_alarm.TRingAlarm
	limit := int(rows)
	offset := int((page - 1) * rows)
	if err := query.
		Limit(limit).
		Offset(offset).
		Order("date_time_stamp desc").
		Find(&records).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}

	return records, total, nil
}

// Create 创建合环告警记录
func (r *ringAlarmRepository) Create(c *gin.Context, ringAlarm *t_ring_alarm.TRingAlarm) error {
	if err := r.db.WithContext(c).Create(ringAlarm).Error; err != nil {
		return fmt.Errorf("创建合环告警记录失败: %w", err)
	}
	return nil
}
