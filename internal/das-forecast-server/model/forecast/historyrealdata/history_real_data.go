// Package historyrealdata 历史实时数据表（真实历史功率数据，手动维护为主）。
//
// 分表策略：按月分表，表名 history_real_data_YYYYMM，按 RecordTimeStamp 自动路由
// （与 forecast_data_YYYYMM 同一套一月一表模式）。启动时预热「当前月 ± 1 月」，
// 其他历史月由写入路径（Add / BatchSave 兜底建表）按需创建。
//
// 唯一性约束：唯一索引 uk_history_real_data_mrid_time_YYYYMM (mrid, record_time)
// 保证"一个设备台账 mrid + 一个记录时间"在子表内只允许一条数据——
//   - 索引名按月动态命名（SQLite 索引名 schema-wide 唯一，跨月子表同名会冲突）；
//   - 由本包 EnsureUniqueIndex 在启动预热 / 写入兜底建表后创建（幂等）；
//   - 手动新增/更新冲突时业务报错，Excel 导入冲突时 UPSERT 覆盖。
package historyrealdata

import (
	"fmt"
	"time"

	"gorm.io/gorm"
)

// HistoryRealDataTablePrefix 月度子表命名前缀。
const HistoryRealDataTablePrefix = "history_real_data"

// HistoryRealDataTableFormat 月度子表格式化模板（YYYYMM）。
const HistoryRealDataTableFormat = "history_real_data_%s"

// HistoryRealDataSubTableMonthLayout YYYYMM 解析格式。
const HistoryRealDataSubTableMonthLayout = "200601"

const (
	ColId              = "id"
	ColRadioAreaMrid   = "radio_area_mrid"
	ColMrid            = "mrid"
	ColMonitorMrid     = "monitor_mrid"
	ColRecordTime      = "record_time"
	ColRecordTimeStamp = "record_time_stamp"
	ColValue           = "value"
)

// HistoryRealData 历史实时数据。
// 表名根据 RecordTimeStamp 自动路由到对应月份子表（history_real_data_YYYYMM）。
type HistoryRealData struct {
	ID              string  `gorm:"column:id;primaryKey;comment:主键ID" json:"id"`
	RadioAreaMrid   string  `gorm:"column:radio_area_mrid;comment:台区mrid" json:"radioAreaMrid"`
	Mrid            string  `gorm:"column:mrid;comment:设备台账mrid" json:"mrid"`
	MonitorMrid     string  `gorm:"column:monitor_mrid;comment:采集点mrid" json:"monitorMrid"`
	RecordTime      string  `gorm:"column:record_time;comment:记录时间" json:"recordTime"`
	RecordTimeStamp int64   `gorm:"column:record_time_stamp;comment:记录时间戳(秒)" json:"recordTimeStamp"`
	Value           float64 `gorm:"column:value;comment:功率值" json:"value"`
	CreateTime      string  `gorm:"column:create_time;comment:创建时间" json:"createTime"`
	CreateTimeStamp int64   `gorm:"column:create_time_stamp;comment:创建时间戳(秒)" json:"createTimeStamp"`
}

// TableName 根据 RecordTimeStamp 返回对应月份子表名；为空时回退到当前时间。
func (h *HistoryRealData) TableName() string {
	ts := h.RecordTimeStamp
	if ts <= 0 {
		ts = time.Now().Unix()
	}
	return TableNameByTimestamp(ts)
}

// TableNameByTimestamp 给定秒级时间戳，返回对应 history_real_data_YYYYMM 子表名。
func TableNameByTimestamp(ts int64) string {
	return fmt.Sprintf(HistoryRealDataTableFormat, time.Unix(ts, 0).Format(HistoryRealDataSubTableMonthLayout))
}

// TableNameByMonth 给定 YYYYMM（如 202610），返回对应 history_real_data_YYYYMM 子表名。
func TableNameByMonth(yyyymm string) string {
	return fmt.Sprintf(HistoryRealDataTableFormat, yyyymm)
}

// IsValidMonthSuffix 验证 month 是否符合 YYYYMM。
func IsValidMonthSuffix(month string) bool {
	if len(month) != 6 {
		return false
	}
	if _, err := time.Parse(HistoryRealDataSubTableMonthLayout, month); err != nil {
		return false
	}
	return true
}

// EnsureUniqueIndex 在指定月份子表上建唯一索引（按月命名避免 SQLite schema-wide 唯一冲突）。
//
// 索引：(mrid, record_time) 联合唯一。
// 命名：uk_history_real_data_mrid_time_YYYYMM（YYYYMM = 202610 这种 6 位字符串）。
//
// 幂等：使用 SQLite 原生 "CREATE UNIQUE INDEX IF NOT EXISTS"，已存在则跳过。
//
// 调用时机（任选其一）：
//   - 启动期 migrateDatabase 在 AutoMigrate 后对 ±1 月预热；
//   - 写数据前 Add / BatchSave 兜底建表后立即调用；
//   - 任意对历史月首次写入的场景。
//
// 入参校验：yyyymm 必须符合 YYYYMM 格式（IsValidMonthSuffix），否则直接报错不拼 SQL。
func EnsureUniqueIndex(db *gorm.DB, yyyymm string) error {
	if !IsValidMonthSuffix(yyyymm) {
		return fmt.Errorf("historyrealdata: invalid month suffix %q (want YYYYMM)", yyyymm)
	}
	idxName := "uk_history_real_data_mrid_time_" + yyyymm
	sql := fmt.Sprintf(
		"CREATE UNIQUE INDEX IF NOT EXISTS %s ON %s(mrid, record_time)",
		idxName, TableNameByMonth(yyyymm),
	)
	return db.Exec(sql).Error
}

// HistoryRealDataImportVO 单行 Excel 导入结构（Field 名与 ExcelConfig.Headers 对应）。
//
// Excel 表头（必须严格按此顺序）：
// 设备台账mrid | 台区mrid | 采集点mrid | 记录时间 | 功率值
type HistoryRealDataImportVO struct {
	Mrid          string  `json:"mrid"`
	RadioAreaMrid string  `json:"radioAreaMrid"`
	MonitorMrid   string  `json:"monitorMrid"`
	RecordTime    string  `json:"recordTime"`
	Value         float64 `json:"value"`
}
