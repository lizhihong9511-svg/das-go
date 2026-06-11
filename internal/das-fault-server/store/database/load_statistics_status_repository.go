package database

import (
	"errors"
	"time"

	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"gorm.io/gorm"
)

/**
 * @author wangshuo1
 * @time 2026/6/10 16:27
 * @desc
 * @version 1.0
 */

type LoadStatisticsStatusRepository struct {
	db *gorm.DB
}

// NewLoadStatisticsStatusRepository 创建实例
func NewLoadStatisticsStatusRepository(ds *datastore) *LoadStatisticsStatusRepository {
	return &LoadStatisticsStatusRepository{
		db: ds.db,
	}
}

// SelectLatestCompletedDataTime 查询最新的已完成写入的数据时间点
// 等价 Java：@Select("SELECT MAX(data_time) FROM load_statistics_status WHERE status = 1")
func (r *LoadStatisticsStatusRepository) SelectLatestCompletedDataTime() (time.Time, error) {
	var maxTime *time.Time

	err := r.db.Table("load_statistics_status").
		Where("status = ?", 1).
		Select("MAX(data_time)").
		Find(&maxTime).Error

	if err != nil {
		return time.Time{}, err
	}
	if maxTime == nil {
		return time.Time{}, nil
	}
	return *maxTime, nil
}

// SelectByDataTimeRange 查询指定时间点的状态（允许一定误差范围，30秒内）
// 等价 Java：SELECT * FROM load_statistics_status WHERE data_time BETWEEN ? AND ? ORDER BY data_time DESC LIMIT 1
func (r *LoadStatisticsStatusRepository) SelectByDataTimeRange(startTime, endTime time.Time) (*api.LoadStatisticsStatus, error) {
	var record api.LoadStatisticsStatus

	err := r.db.Where("data_time BETWEEN ? AND ?", startTime, endTime).
		Order("data_time DESC").
		Limit(1).
		First(&record).Error

	if errors.Is(gorm.ErrRecordNotFound, err) {
		return nil, nil
	}
	return &record, err
}

// SelectLastCompletedRecord 查询上一次成功完成的记录
// 等价 Java：SELECT * FROM load_statistics_status WHERE status = 1 ORDER BY data_time DESC LIMIT 1
func (r *LoadStatisticsStatusRepository) SelectLastCompletedRecord() (*api.LoadStatisticsStatus, error) {
	var record api.LoadStatisticsStatus

	err := r.db.Where("status = ?", 1).
		Order("data_time DESC").
		Limit(1).
		First(&record).Error

	if errors.Is(gorm.ErrRecordNotFound, err) {
		return nil, nil
	}
	return &record, err
}
