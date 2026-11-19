// @File database_migrate.go
// @Description forecast 数据源表结构迁移
// @Author  wuhanqin

package database

import (
	"time"

	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/actualweatherdata"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/coldstartmodel"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/flywayschemahistory"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/forecastaccuracyrecord"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/forecastdata"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/forecastweatherdata"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/historyrealdata"
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/tbaseforecastmodel"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"gorm.io/gorm"
)

// migrateDatabase 执行 forecast 库的表迁移
//
// 1. 主表：t_base_forecast_model、forecast_accuracy_record 等
// 2. 分表：
//   - forecast_data 按月分表，启动时为「当前月 ± 1 月」建表
//   - forecast_weather_data 按月分表，启动时为「当前月 ± 1 月」建表（预测气象）
//   - actual_weather_data 按月分表，启动时为「当前月 ± 1 月」建表（实测气象）
//   - history_real_data 按月分表，启动时为「当前月 ± 1 月」建表（历史实时数据，手动维护为主）
//
// 冷启动写入路径：其他历史月可由定时任务 / Import 触发 AutoMigrate 兜底建表。
func migrateDatabase(db *gorm.DB) error {

	if err := db.AutoMigrate(
		&flywayschemahistory.FlywaySchemaHistory{},
		&tbaseforecastmodel.TBaseForecastModel{},
		&forecastaccuracyrecord.ForecastAccuracyRecord{},
		&coldstartmodel.ColdStartModel{},
	); err != nil {
		return err
	}

	now := time.Now()
	months := []time.Time{
		now.AddDate(0, -1, 0),
		now,
		now.AddDate(0, 1, 0),
	}

	// forecast_data 月分表
	for _, m := range months {
		suffix := m.Format(forecastdata.ForecastDataSubTableMonthLayout)
		if err := db.Table(forecastdata.TableNameByMonth(suffix)).
			AutoMigrate(&forecastdata.ForecastData{}); err != nil {
			return err
		}
	}

	// forecast_weather_data 月分表（预测气象）。
	for _, m := range months {
		suffix := m.Format(forecastweatherdata.ForecastWeatherSubTableMonthLayout)
		tableName := forecastweatherdata.TableNameByMonth(suffix)
		if err := db.Table(tableName).
			AutoMigrate(&forecastweatherdata.ForecastWeatherData{}); err != nil {
			return err
		}
		// 手动建唯一索引：避开 GORM hardcoded uniqueIndex tag 跨月表同名冲突
		// （SQLite / 达梦 DM8 的索引名是 schema 级唯一）。
		// 索引 DDL 由 dbindex.EnsureUniqueIndex 统一适配各方言。
		// 索引仅作并发兜底（业务语义由"先删后插"保证），
		// 建不上不应阻断服务启动，记录告警后继续。
		if err := forecastweatherdata.EnsureUniqueIndex(db, suffix); err != nil {
			log.Warnf("创建唯一索引失败(不影响业务, 建议人工核查) table=%s: %v", tableName, err)
		}
	}

	// actual_weather_data 月分表（实测气象）。
	// 启动预热当前月 ±1 月；其他月份由 service.saveActualWeatherRowsWithAutoMigrate
	// 写入时 AutoMigrate 兜底建表（幂等操作）。
	for _, m := range months {
		suffix := m.Format(actualweatherdata.ActualWeatherSubTableMonthLayout)
		tableName := actualweatherdata.TableNameByMonth(suffix)
		if err := db.Table(tableName).
			AutoMigrate(&actualweatherdata.ActualWeatherData{}); err != nil {
			return err
		}
		// 手动建唯一索引（同上，跨月表避免索引名冲突）。
		// 索引仅作并发兜底，建不上不阻断启动。
		if err := actualweatherdata.EnsureUniqueIndex(db, suffix); err != nil {
			log.Warnf("创建唯一索引失败(不影响业务, 建议人工核查) table=%s: %v", tableName, err)
		}
	}

	// history_real_data 月分表（历史实时数据，手动维护为主）。
	// 启动预热当前月 ±1 月；其他月份由 service.ensureTable
	//（Add / BatchSave 写入路径）兜底建表（幂等操作）。
	// 唯一索引 uk_history_real_data_mrid_time_YYYYMM 按月动态命名，
	// 保证"一个设备台账 mrid + 一个记录时间"在子表内只允许一条数据。
	for _, m := range months {
		suffix := m.Format(historyrealdata.HistoryRealDataSubTableMonthLayout)
		tableName := historyrealdata.TableNameByMonth(suffix)
		if err := db.Table(tableName).
			AutoMigrate(&historyrealdata.HistoryRealData{}); err != nil {
			return err
		}
		// 手动建唯一索引（同上，跨月表避免索引名冲突）。
		// 索引仅作并发兜底，建不上不阻断启动。
		if err := historyrealdata.EnsureUniqueIndex(db, suffix); err != nil {
			log.Warnf("创建唯一索引失败(不影响业务, 建议人工核查) table=%s: %v", tableName, err)
		}
	}
	return nil
}
