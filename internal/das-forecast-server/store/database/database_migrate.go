// @File database_migrate.go
// @Description forecast 数据源表结构迁移
// @Author  wuhanqin

package database

import (
	"fmt"
	"time"

	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/actualweatherdata"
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
	// forecast_accuracy_record 在 AutoMigrate 之前先清理历史重复行。
	//
	// 背景：该表新增了 (stat_date, mrid, model_type, algorithm_type) 复合唯一索引，
	// 而旧版本写入侧用的是普通 Create（无 ON CONFLICT），任务重跑 / 补数重算会留下重复行。
	// GORM AutoMigrate 为已有表补建唯一索引时，若库中已存在违反唯一约束的数据，
	// 会直接报错并导致整个迁移失败（进而服务启动失败）。
	// 因此必须先按唯一键去重（保留每组 id 最大、即最新写入的一条），再建索引。
	if err := dedupForecastAccuracyRecord(db); err != nil {
		return err
	}

	if err := db.AutoMigrate(
		&flywayschemahistory.FlywaySchemaHistory{},
		&tbaseforecastmodel.TBaseForecastModel{},
		&forecastaccuracyrecord.ForecastAccuracyRecord{},
	); err != nil {
		return err
	}

	// 手动建唯一索引：保证 (stat_date, mrid, model_type, algorithm_type) 唯一，
	// 同一模型 + 台账 + 日期只允许一条准确率记录。
	// 必须在上面的去重清理之后执行，否则重复数据会导致建索引失败。
	if err := forecastaccuracyrecord.EnsureUniqueIndex(db); err != nil {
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
		// （SQLite 索引名 schema-wide 唯一）。
		if err := forecastweatherdata.EnsureUniqueIndex(db, suffix); err != nil {
			return err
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
		if err := actualweatherdata.EnsureUniqueIndex(db, suffix); err != nil {
			return err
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
		if err := historyrealdata.EnsureUniqueIndex(db, suffix); err != nil {
			return err
		}
	}
	return nil
}

// dedupForecastAccuracyRecord 清理 forecast_accuracy_record 表内的历史重复行。
//
// 唯一键：(stat_date, mrid, model_type, algorithm_type)。
// 保留策略：每组保留 create_time_stamp 最大的一条（最新计算结果）；
// create_time_stamp 相同时保留 id 字典序最大的一条，保证结果确定、可重复执行。
//
// 存在的原因：加唯一索引前，写入侧用普通 Create，任务重跑会留下重复行；
// 而 AutoMigrate 建唯一索引时遇到重复数据会直接失败，进而阻塞服务启动。
// 故必须在 AutoMigrate 之前先清理。
func dedupForecastAccuracyRecord(db *gorm.DB) error {
	table := forecastaccuracyrecord.TableNameForecastAccuracyRecord

	// 表不存在时无需清理（首次启动会由 AutoMigrate 建表）。
	if !db.Migrator().HasTable(table) {
		return nil
	}

	// 探测是否存在重复组；无重复则直接返回，避免不必要的写操作与锁竞争。
	var dupCount int64
	if err := db.Table(table).
		Select("COUNT(*)").
		Group("stat_date, mrid, model_type, algorithm_type").
		Having("COUNT(*) > 1").
		Count(&dupCount).Error; err != nil {
		return fmt.Errorf("检查 %s 重复数据失败: %w", table, err)
	}
	if dupCount == 0 {
		return nil
	}
	log.Warnf("%s 存在 %d 组重复数据（唯一键: stat_date + mrid + model_type + algorithm_type），"+
		"建唯一索引前先保留每组最新一条并删除其余", table, dupCount)

	// SQLite / MySQL 通用写法：借助子查询保留每组最大行，其余删除。
	// 用 id 做兜底排序键，保证同一组内 create_time_stamp 相同时结果稳定。
	keepCond := fmt.Sprintf(
		"%s NOT IN (SELECT id FROM (SELECT id, ROW_NUMBER() OVER ("+
			"PARTITION BY stat_date, mrid, model_type, algorithm_type "+
			"ORDER BY create_time_stamp DESC, id DESC) AS rn FROM %s) t WHERE t.rn = 1)",
		"id", table)

	res := db.Exec(fmt.Sprintf("DELETE FROM %s WHERE %s", table, keepCond))
	if res.Error != nil {
		return fmt.Errorf("清理 %s 重复数据失败: %w", table, res.Error)
	}
	log.Infof("%s 重复数据清理完成, 删除 %d 条", table, res.RowsAffected)
	return nil
}
