// @File actual_weather_data.go
// @Description 实测气象数据（来自 Open-Meteo Archive API），按月分表：actual_weather_data_YYYYMM
// @Description 与 forecast_weather_data_YYYYMM 同构（字段完全一致），区别仅在于数据语义和物理表名。
// @Description 这样实测/预测互不覆盖，跨表对比（准确率统计）也能独立完成。

package actualweatherdata

import (
	"fmt"
	"time"

	"git.utapp.cn/das-go/internal/pkg/dbindex"
	"gorm.io/gorm"
)

// ActualWeatherTablePrefix 月度子表命名前缀。
const ActualWeatherTablePrefix = "actual_weather_data"

// ActualWeatherTableFormat 月度子表格式化模板（YYYYMM）。
const ActualWeatherTableFormat = "actual_weather_data_%s"

// ActualWeatherSubTableMonthLayout YYYYMM 解析格式。
const ActualWeatherSubTableMonthLayout = "200601"

// ActualWeatherData 实测气象（来自 Open-Meteo Archive API 的逐 15 分钟实测数据）。
//
// 每个采样点对应一条记录；每天 24h * 4 = 96 个点。
// 表名按 DataTimeStamp 自动路由到 actual_weather_data_YYYYMM 月表。
//
// 唯一性约束：同子区域同观测时刻只能存在一条记录——
//   - (subregion_mrid, data_time_stamp) 联合唯一索引
//   - 索引名按月动态生成：uk_actual_subregion_data_time_YYYYMM
//     （不可硬编码，因为 SQLite 的索引名是 schema-wide 唯一的，
//     跨月表同名会触发 "index already exists"）。
//   - 由 BatchSaveActual 的"先删后插"覆盖写入保证"新值覆盖旧值"语义
//   - 由 DB 唯一索引兜底（防并发竞态）
//
// 索引的创建路径由本包 EnsureUniqueIndex(db, yyyymm) 提供：
//   - 启动期：migrateDatabase 在 AutoMigrate 之后调用，预热当前月 ±1 月；
//   - 写前：saveActualWeatherRowsWithAutoMigrate / BatchSaveActual 兜底建表后立即调用；
//   - 幂等：走 dbindex.EnsureUniqueIndex，先查系统目录判断索引是否存在再建，
//     SQLite / MySQL / 达梦 DM8 / SQL Server 方言均可用。
//
// SubregionMrid 必须声明 size（定长 varchar）：
//   - MySQL 对无 size 的 string 会映射成 longtext，而 TEXT/BLOB 列不能直接作索引键列
//     （报错 1170: BLOB/TEXT column used in key specification without a key length）；
//   - SQL Server 对无 size 的 string 会映射成 nvarchar(MAX)，同样不能作索引键列；
//   - 191 是 utf8mb4 下索引键长度 764 字节（<= InnoDB 767 字节旧限制）的安全值。
//
// 字段含义：
//   - DataTime / DataTimeStamp：观测时间点（小时整 15min 边界），用于分表 + 查询。
//   - Radiation：当前时刻的短波辐射（W/m²）。
//   - Temp：当前时刻的气温（℃）。
//   - Source：数据来源（archive）。
type ActualWeatherData struct {
	// 主键
	ID string `gorm:"column:id;primaryKey;autoIncrement:false;size:255;type:varchar(255);comment:主键" json:"id"`
	// 子区域mrid
	SubregionMrid string `gorm:"column:subregion_mrid;not null;size:191;type:varchar(191);comment:子区域mrid" json:"subregionMrid"`
	// 地区名称
	SubregionName string `gorm:"column:subregion_name;not null;size:128;type:varchar(128);comment:地区名称" json:"subregionName"`
	// 纬度
	Latitude float64 `gorm:"column:latitude;type:DOUBLE;comment:纬度" json:"latitude"`
	// 经度
	Longitude float64 `gorm:"column:longitude;type:DOUBLE;comment:经度" json:"longitude"`
	// 观测时间 YYYY-MM-DD HH:mm:ss
	DataTime string `gorm:"column:data_time;not null;size:19;type:varchar(19);comment:观测时间 YYYY-MM-DD HH:mm:ss" json:"dataTime"`
	// 观测时间戳(秒)
	DataTimeStamp int64 `gorm:"column:data_time_stamp;type:BIGINT;comment:观测时间戳(秒)" json:"dataTimeStamp"`
	// 短波辐射 W/m2
	Radiation float64 `gorm:"column:radiation;type:DOUBLE;comment:短波辐射 W/m2" json:"radiation"`
	// 气温 ℃
	Temp float64 `gorm:"column:temp;type:DOUBLE;comment:气温 ℃" json:"temp"`
	// 数据来源
	Source string `gorm:"column:source;size:64;type:varchar(64);comment:数据来源" json:"source"`
	// 创建时间
	CreateTime string `gorm:"column:create_time;size:19;type:varchar(19);comment:创建时间" json:"createTime"`
	// 创建时间戳(秒)
	CreateTimeStamp int64 `gorm:"column:create_time_stamp;type:BIGINT;comment:创建时间戳(秒)" json:"createTimeStamp"`
}

// TableName 根据 DataTimeStamp 返回对应月份子表名；为空时回退到当前时间。
func (a *ActualWeatherData) TableName() string {
	ts := a.DataTimeStamp
	if ts <= 0 {
		ts = time.Now().Unix()
	}
	return TableNameByTimestamp(ts)
}

// TableNameByTimestamp 给定秒级时间戳，返回对应 actual_weather_data_YYYYMM 子表名。
func TableNameByTimestamp(ts int64) string {
	return fmt.Sprintf(ActualWeatherTableFormat, time.Unix(ts, 0).UTC().Format(ActualWeatherSubTableMonthLayout))
}

// TableNameByMonth 给定 YYYYMM（如 202609），返回对应 actual_weather_data_YYYYMM 子表名。
func TableNameByMonth(yyyymm string) string {
	return fmt.Sprintf(ActualWeatherTableFormat, yyyymm)
}

// IsValidMonthSuffix 验证 month 是否符合 YYYYMM。
func IsValidMonthSuffix(month string) bool {
	if len(month) != 6 {
		return false
	}
	if _, err := time.Parse(ActualWeatherSubTableMonthLayout, month); err != nil {
		return false
	}
	return true
}

// EnsureUniqueIndex 在指定月份子表上建唯一索引（按月命名避免索引名跨表冲突）。
//
// 索引：(subregion_mrid, data_time_stamp) 联合唯一。
// 命名：uk_actual_subregion_data_time_YYYYMM（YYYYMM = 202610 这种 6 位字符串）。
//
// 幂等：由 dbindex.EnsureUniqueIndex 先查系统目录判断索引是否存在，不存在才建；
// SQLite / MySQL / 达梦 DM8 / SQL Server 方言均可用。
//
// 调用时机（任选其一）：
//   - 启动期 migrateDatabase 在 AutoMigrate 后对 ±1 月预热；
//   - 写数据前 saveActualWeatherRowsWithAutoMigrate / BatchSaveActual 兜底建表后立即调用；
//   - 任意对历史月首次写入的场景。
//
// 入参校验：yyyymm 必须符合 YYYYMM 格式（IsValidMonthSuffix），否则直接报错不拼 SQL。
func EnsureUniqueIndex(db *gorm.DB, yyyymm string) error {
	if !IsValidMonthSuffix(yyyymm) {
		return fmt.Errorf("actualweatherdata: invalid month suffix %q (want YYYYMM)", yyyymm)
	}
	idxName := "uk_actual_subregion_data_time_" + yyyymm
	return dbindex.EnsureUniqueIndex(db, TableNameByMonth(yyyymm), idxName, "subregion_mrid", "data_time_stamp")
}

// DeleteBySubregionAndStamps 按 (subregion_mrid, data_time_stamp) 复合键删除子表既有行，
// 用于写入前"先删后插"的覆盖语义（替代 ON CONFLICT UPSERT）。
//
// 为什么不使用 ON CONFLICT / UPSERT：该语法依赖方言支持与列匹配，
// 在目标数据库上可能静默失效（表现为重复插入或报唯一键冲突），不易排查；
// delete + insert 语义直白，跨 SQLite / MySQL 行为一致。
//
// 为控制 SQL 数量，先按 subregion_mrid 聚合，再对每个子区域用
// data_time_stamp IN (...) 一次删除，避免"每行一次 DELETE"导致 N 次网络往返。
//
// 入参 db 需为调用方的事务句柄（Transaction 的 tx），以保证删除与后续插入在同一事务内：
// 插入失败时随事务回滚，不会出现"删成功、插失败"的数据丢失窗口。
//
// 返回被删除的总行数（0 表示均为首次写入，属正常情况）。
func DeleteBySubregionAndStamps(db *gorm.DB, yyyymm string, rows []*ActualWeatherData) (int64, error) {
	if !IsValidMonthSuffix(yyyymm) {
		return 0, fmt.Errorf("actualweatherdata: invalid month suffix %q (want YYYYMM)", yyyymm)
	}
	if len(rows) == 0 {
		return 0, nil
	}
	table := TableNameByMonth(yyyymm)

	// 1. 按 subregion_mrid 聚合 data_time_stamp 集合；同一键只保留一次。
	bySubregion := make(map[string]map[int64]struct{})
	for _, r := range rows {
		if r == nil || r.DataTimeStamp <= 0 {
			continue
		}
		if _, ok := bySubregion[r.SubregionMrid]; !ok {
			bySubregion[r.SubregionMrid] = make(map[int64]struct{})
		}
		bySubregion[r.SubregionMrid][r.DataTimeStamp] = struct{}{}
	}

	// 2. 逐子区域执行 DELETE ... WHERE subregion_mrid = ? AND data_time_stamp IN (...).
	total := int64(0)
	for subregion, stampSet := range bySubregion {
		stamps := make([]int64, 0, len(stampSet))
		for s := range stampSet {
			stamps = append(stamps, s)
		}
		res := db.Table(table).
			Where("subregion_mrid = ? AND data_time_stamp IN ?", subregion, stamps).
			Delete(&ActualWeatherData{})
		if res.Error != nil {
			return total, res.Error
		}
		total += res.RowsAffected
	}
	return total, nil
}
