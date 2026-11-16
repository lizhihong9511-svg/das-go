package database

import (
	"fmt"
	"strings"

	"git.utapp.cn/das-go/internal/das-config-server/api/alarm_statistic"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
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

	sql := `
		SELECT COUNT(*) AS all_type,
			   COUNT(CASE WHEN alarm_category LIKE '%1%' THEN 1 END) AS accident,
			   COUNT(CASE WHEN alarm_category LIKE '%2%' THEN 1 END) AS abnormal,
			   COUNT(CASE WHEN alarm_category LIKE '%3%' THEN 1 END) AS over_limit,
			   COUNT(CASE WHEN alarm_category LIKE '%4%' THEN 1 END) AS displacement,
			   COUNT(CASE WHEN alarm_category LIKE '%5%' THEN 1 END) AS inform
		FROM "yfk_history"."t_history_alarm"
	`

	if r.db.Dialector.Name() == "sqlite" {
		// SQLite 没有 schema 概念，告警历史表在 config 数据源内，不带库名前缀。
		sql = strings.ReplaceAll(sql, `"yfk_history"."t_history_alarm"`, `"t_history_alarm"`)
	}

	if err := r.db.WithContext(c).Raw(sql).Scan(&result).Error; err != nil {
		return nil, fmt.Errorf("查询告警统计数据失败: %w", err)
	}

	return &result, nil
}

// AlarmStatisticQuery 根据条件查询告警统计数据
func (r *alarmStatisticVORepository) AlarmStatisticQuery(c *gin.Context, subregionMrid string, stationMrid string, feederMrid string, radioAreaMrid string, startTime int64, endTime int64) (*alarm_statistic.AlarmStatisticVO, error) {
	var result alarm_statistic.AlarmStatisticVO

	sql := `
		SELECT COUNT(*) AS all_type,
			   COUNT(CASE WHEN alarm_category LIKE '%1%' THEN 1 END) AS accident,
			   COUNT(CASE WHEN alarm_category LIKE '%2%' THEN 1 END) AS abnormal,
			   COUNT(CASE WHEN alarm_category LIKE '%3%' THEN 1 END) AS over_limit,
			   COUNT(CASE WHEN alarm_category LIKE '%4%' THEN 1 END) AS displacement,
			   COUNT(CASE WHEN alarm_category LIKE '%5%' THEN 1 END) AS inform
		FROM "yfk_history"."t_history_alarm"
		WHERE 1=1
	`

	var args []interface{}

	if subregionMrid != "" {
		sql += " AND subregion_mrid LIKE ? ESCAPE '\\'"
		args = append(args, subregionMrid)
	}
	if stationMrid != "" {
		sql += " AND station_mrid LIKE ? ESCAPE '\\'"
		args = append(args, stationMrid)
	}
	if feederMrid != "" {
		sql += " AND feeder_mrid LIKE ? ESCAPE '\\'"
		args = append(args, feederMrid)
	}
	if radioAreaMrid != "" {
		sql += " AND radio_area_mrid LIKE ? ESCAPE '\\'"
		args = append(args, radioAreaMrid)
	}
	if startTime != 0 {
		sql += " AND time >= ?"
		args = append(args, startTime)
	}
	if endTime != 0 {
		sql += " AND time <= ?"
		args = append(args, endTime)
	}

	if r.db.Dialector.Name() == "sqlite" {
		// SQLite 没有 schema 概念，告警历史表在 config 数据源内，不带库名前缀。
		sql = strings.ReplaceAll(sql, `"yfk_history"."t_history_alarm"`, `"t_history_alarm"`)
	}

	if err := r.db.WithContext(c).Raw(sql, args...).Scan(&result).Error; err != nil {
		return nil, fmt.Errorf("根据条件查询告警统计数据失败: %w", err)
	}

	return &result, nil
}
