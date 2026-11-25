package database

import (
	"fmt"

	"git.utapp.cn/das-go/internal/das-config-server/api/alarm_statistic"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_history_alarm"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// alarmStatisticVORepository 告警统计仓储实现
type alarmStatisticVORepository struct {
	db *gorm.DB
}

// NewAlarmStatisticVORepository 创建告警统计仓储实例
func NewAlarmStatisticVORepository(ds *datastore) store.AlarmStatisticVORepository {
	return &alarmStatisticVORepository{
		db: ds.db,
	}
}

// AlarmStatistic 查询告警统计数据
func (r *alarmStatisticVORepository) AlarmStatistic(c *gin.Context) (*alarm_statistic.AlarmStatisticVO, error) {
	var result alarm_statistic.AlarmStatisticVO

	if err := r.statisticQuery(c).Scan(&result).Error; err != nil {
		return nil, fmt.Errorf("查询告警统计数据失败: %w", err)
	}

	return &result, nil
}

// AlarmStatisticQuery 根据条件查询告警统计数据
func (r *alarmStatisticVORepository) AlarmStatisticQuery(c *gin.Context, subregionMrid string, stationMrid string, feederMrid string, radioAreaMrid string, startTime int64, endTime int64) (*alarm_statistic.AlarmStatisticVO, error) {
	var result alarm_statistic.AlarmStatisticVO

	query := r.statisticQuery(c)
	if subregionMrid != "" {
		query = query.Where(likeAny(r.db, subregionMrid, t_history_alarm.ColSubregionMrid))
	}
	if stationMrid != "" {
		query = query.Where(likeAny(r.db, stationMrid, t_history_alarm.ColStationMrid))
	}
	if feederMrid != "" {
		query = query.Where(likeAny(r.db, feederMrid, t_history_alarm.ColFeederMrid))
	}
	if radioAreaMrid != "" {
		query = query.Where(likeAny(r.db, radioAreaMrid, t_history_alarm.ColRadioAreaMrid))
	}
	timeColumn := clause.Column{Name: t_history_alarm.ColTime}
	if startTime != 0 {
		query = query.Where("? >= ?", timeColumn, startTime)
	}
	if endTime != 0 {
		query = query.Where("? <= ?", timeColumn, endTime)
	}

	if err := query.Scan(&result).Error; err != nil {
		return nil, fmt.Errorf("根据条件查询告警统计数据失败: %w", err)
	}

	return &result, nil
}

func (r *alarmStatisticVORepository) statisticQuery(c *gin.Context) *gorm.DB {
	table := t_history_alarm.TableNameTHistoryAlarm
	if dialect := r.db.Dialector.Name(); dialect != "mysql" && dialect != "sqlite" {
		table = "yfk_basedata." + table
	}

	// 由 GORM 按方言引用别名，保留结构体映射所需的小写列名。
	return r.db.WithContext(c).Table(table).Select(`
		COUNT(*) AS ?,
		COUNT(CASE WHEN alarm_category LIKE '%1%' THEN 1 END) AS ?,
		COUNT(CASE WHEN alarm_category LIKE '%2%' THEN 1 END) AS ?,
		COUNT(CASE WHEN alarm_category LIKE '%3%' THEN 1 END) AS ?,
		COUNT(CASE WHEN alarm_category LIKE '%4%' THEN 1 END) AS ?,
		COUNT(CASE WHEN alarm_category LIKE '%5%' THEN 1 END) AS ?`,
		clause.Column{Name: "all_type"},
		clause.Column{Name: "accident"},
		clause.Column{Name: "abnormal"},
		clause.Column{Name: "over_limit"},
		clause.Column{Name: "displacement"},
		clause.Column{Name: "inform"},
	)
}
