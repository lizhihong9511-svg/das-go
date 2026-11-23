package database

import (
	"fmt"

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

	sql, _ := r.statisticSource()

	if err := r.db.WithContext(c).Raw(sql).Scan(&result).Error; err != nil {
		return nil, fmt.Errorf("查询告警统计数据失败: %w", err)
	}

	return &result, nil
}

// AlarmStatisticQuery 根据条件查询告警统计数据
func (r *alarmStatisticVORepository) AlarmStatisticQuery(c *gin.Context, subregionMrid string, stationMrid string, feederMrid string, radioAreaMrid string, startTime int64, endTime int64) (*alarm_statistic.AlarmStatisticVO, error) {
	var result alarm_statistic.AlarmStatisticVO

	sql, timeColumn := r.statisticSource()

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
		sql += " AND " + timeColumn + " >= ?"
		args = append(args, startTime)
	}
	if endTime != 0 {
		sql += " AND " + timeColumn + " <= ?"
		args = append(args, endTime)
	}

	if err := r.db.WithContext(c).Raw(sql, args...).Scan(&result).Error; err != nil {
		return nil, fmt.Errorf("根据条件查询告警统计数据失败: %w", err)
	}

	return &result, nil
}

// statisticSource 按数据库方言返回告警统计 SQL（含 WHERE 1=1）与时间列的引用写法。
// t_history_alarm 已不在 yfk_history 模式下，达梦下位于 yfk_basedata 模式；
// 别名必须用双引号包裹成小写：达梦会把未加引号的别名转成大写（ALL_TYPE），
// 而 GORM 按列名精确匹配结构体 DBName（all_type），匹配失败会静默返回 0。
func (r *alarmStatisticVORepository) statisticSource() (string, string) {
	// MySQL 用反引号且不带库前缀；SQLite 无 schema 概念，只能用裸表名；
	// 其余方言（达梦）显式指定 yfk_basedata 模式。time 在达梦是关键字，必须加引号。
	var table, timeColumn string
	switch r.db.Dialector.Name() {
	case "mysql":
		table, timeColumn = "`t_history_alarm`", "`time`"
	case "sqlite":
		table, timeColumn = `"t_history_alarm"`, `"time"`
	default:
		table, timeColumn = `"yfk_basedata"."t_history_alarm"`, `"time"`
	}

	sql := `
		SELECT COUNT(*) AS "all_type",
			   COUNT(CASE WHEN alarm_category LIKE '%1%' THEN 1 END) AS "accident",
			   COUNT(CASE WHEN alarm_category LIKE '%2%' THEN 1 END) AS "abnormal",
			   COUNT(CASE WHEN alarm_category LIKE '%3%' THEN 1 END) AS "over_limit",
			   COUNT(CASE WHEN alarm_category LIKE '%4%' THEN 1 END) AS "displacement",
			   COUNT(CASE WHEN alarm_category LIKE '%5%' THEN 1 END) AS "inform"
		FROM ` + table + `
		WHERE 1=1
	`

	return sql, timeColumn
}
