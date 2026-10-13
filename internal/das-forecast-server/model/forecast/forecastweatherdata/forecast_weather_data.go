package forecastweatherdata

import (
	"fmt"
	"time"

	"gorm.io/gorm"
)

// ForecastWeatherTablePrefix 月度子表命名前缀。
const ForecastWeatherTablePrefix = "forecast_weather_data"

// ForecastWeatherTableFormat 月度子表格式化模板（YYYYMM）。
const ForecastWeatherTableFormat = "forecast_weather_data_%s"

// ForecastWeatherSubTableMonthLayout YYYYMM 解析格式。
const ForecastWeatherSubTableMonthLayout = "200601"

// ForecastWeatherData Open-Meteo 观测的逐 15 分钟气象数据。
//
// 每个采样点对应一条记录；每天 24h * 4 = 96 个点。
// 表名按 DataTimeStamp 自动路由到 forecast_weather_data_YYYYMM 月表。
//
// 唯一性约束：同子区域同观测时刻只能存在一条记录——
//   - (subregion_mrid, data_time_stamp) 联合唯一索引
//   - 索引名按月动态生成：uk_subregion_data_time_YYYYMM
//     （不可硬编码，因为 SQLite 的索引名是 schema-wide 唯一的，
//       跨月表同名会触发 "index already exists"）。
//   - 由 BatchSave 的 UPSERT 保证"新值覆盖旧值"语义
//   - 由 DB 唯一索引兜底（防并发竞态）
//
// 索引的创建路径由本包 EnsureUniqueIndex(db, yyyymm) 提供：
//   - 启动期：migrateDatabase 在 AutoMigrate 之后调用，预热当前月 ±1 月；
//   - 写前：saveWeatherRowsWithAutoMigrate / BatchSave 兜底建表后立即调用；
//   - 幂等：SQLite 原生 "CREATE UNIQUE INDEX IF NOT EXISTS"，已存在则跳过。
//
// 字段含义：
//   - DataTime / DataTimeStamp：观测时间点（小时整 15min 边界），用于分表 + 查询。
//   - Radiation：当前时刻的短波辐射（W/m²）。
//   - Temp：当前时刻的气温（℃）。
//   - Source：数据来源（openmeteo / excel）。
type ForecastWeatherData struct {
	ID              string  `gorm:"column:id;primaryKey;comment:主键" json:"id"`
	SubregionMrid   string  `gorm:"column:subregion_mrid;comment:子区域mrid" json:"subregionMrid"`
	SubregionName   string  `gorm:"column:subregion_name;comment:地区名称" json:"subregionName"`
	Latitude        float64 `gorm:"column:latitude;comment:纬度" json:"latitude"`
	Longitude       float64 `gorm:"column:longitude;comment:经度" json:"longitude"`
	DataTime        string  `gorm:"column:data_time;comment:观测时间 YYYY-MM-DD HH:mm:ss" json:"data_time"`
	DataTimeStamp   int64   `gorm:"column:data_time_stamp;comment:观测时间戳(秒)" json:"data_time_stamp"`
	Radiation       float64 `gorm:"column:radiation;comment:短波辐射 W/m2" json:"radiation"`
	Temp            float64 `gorm:"column:temp;comment:气温 ℃" json:"temp"`
	Source          string  `gorm:"column:source;comment:数据来源" json:"source"`
	CreateTime      string  `gorm:"column:create_time;comment:创建时间" json:"create_time"`
	CreateTimeStamp int64   `gorm:"column:create_time_stamp;comment:创建时间戳" json:"create_time_stamp"`
}

// TableName 根据 DataTimeStamp 返回对应月份子表名；为空时回退到当前时间。
func (f *ForecastWeatherData) TableName() string {
	ts := f.DataTimeStamp
	if ts <= 0 {
		ts = time.Now().Unix()
	}
	return TableNameByTimestamp(ts)
}

// TableNameByTimestamp 给定秒级时间戳，返回对应 forecast_weather_data_YYYYMM 子表名。
func TableNameByTimestamp(ts int64) string {
	return fmt.Sprintf(ForecastWeatherTableFormat, time.Unix(ts, 0).UTC().Format(ForecastWeatherSubTableMonthLayout))
}

// TableNameByMonth 给定 YYYYMM（如 202609），返回对应 forecast_weather_data_YYYYMM 子表名。
func TableNameByMonth(yyyymm string) string {
	return fmt.Sprintf(ForecastWeatherTableFormat, yyyymm)
}

// IsValidMonthSuffix 验证 month 是否符合 YYYYMM。
func IsValidMonthSuffix(month string) bool {
	if len(month) != 6 {
		return false
	}
	if _, err := time.Parse(ForecastWeatherSubTableMonthLayout, month); err != nil {
		return false
	}
	return true
}

// EnsureUniqueIndex 在指定月份子表上建唯一索引（按月命名避免 SQLite schema-wide 唯一冲突）。
//
// 索引：(subregion_mrid, data_time_stamp) 联合唯一。
// 命名：uk_subregion_data_time_YYYYMM（YYYYMM = 202610 这种 6 位字符串）。
//
// 幂等：使用 SQLite 原生 "CREATE UNIQUE INDEX IF NOT EXISTS"，已存在则跳过。
//
// 调用时机（任选其一）：
//   - 启动期 migrateDatabase 在 AutoMigrate 后对 ±1 月预热；
//   - 写数据前 saveWeatherRowsWithAutoMigrate / BatchSave 兜底建表后立即调用；
//   - 任意对历史月首次写入的场景。
//
// 入参校验：yyyymm 必须符合 YYYYMM 格式（IsValidMonthSuffix），否则直接报错不拼 SQL。
func EnsureUniqueIndex(db *gorm.DB, yyyymm string) error {
	if !IsValidMonthSuffix(yyyymm) {
		return fmt.Errorf("forecastweatherdata: invalid month suffix %q (want YYYYMM)", yyyymm)
	}
	idxName := "uk_subregion_data_time_" + yyyymm
	tableName := TableNameByMonth(yyyymm)
	sql := fmt.Sprintf(
		"CREATE UNIQUE INDEX IF NOT EXISTS %s ON %s(subregion_mrid, data_time_stamp)",
		idxName, tableName,
	)
	return db.Exec(sql).Error
}
