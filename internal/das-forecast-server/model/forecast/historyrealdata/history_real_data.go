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
//   - 手动新增/更新冲突时业务报错，批量导入冲突时"先删后插"覆盖（见 DeleteByMridAndRecordTimes）。
//
// Mrid / RecordTime 必须声明 size（定长 varchar）：
//   - MySQL 对无 size 的 string 会映射成 longtext，而 TEXT/BLOB 列不能直接作索引键列
//     （报错 1170: BLOB/TEXT column used in key specification without a key length）；
//   - SQL Server 对无 size 的 string 会映射成 nvarchar(MAX)，同样不能作索引键列；
//   - 191 是 utf8mb4 下索引键长度 764 字节（<= InnoDB 767 字节旧限制）的安全值。
package historyrealdata

import (
	"fmt"
	"time"

	"git.utapp.cn/das-go/internal/pkg/dbindex"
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
	ColModelType       = "model_type"
)

// HistoryRealData 历史实时数据。
// 表名根据 RecordTimeStamp 自动路由到对应月份子表（history_real_data_YYYYMM）。
type HistoryRealData struct {
	// 主键ID
	ID string `gorm:"column:id;primaryKey;autoIncrement:false;size:255;type:varchar(255);comment:主键ID" json:"id"`
	// 模型类型
	ModelType string `gorm:"column:model_type;not null;size:32;type:varchar(32);comment:模型类型" json:"modelType"`
	// 台区mrid
	RadioAreaMrid string `gorm:"column:radio_area_mrid;size:255;type:varchar(255);comment:台区mrid" json:"radioAreaMrid"`
	// 设备台账mrid
	Mrid string `gorm:"column:mrid;not null;size:191;type:varchar(191);comment:设备台账mrid" json:"mrid"`
	// 采集点mrid
	MonitorMrid string `gorm:"column:monitor_mrid;size:255;type:varchar(255);comment:采集点mrid" json:"monitorMrid"`
	// 记录时间
	RecordTime string `gorm:"column:record_time;not null;size:32;type:varchar(32);comment:记录时间 YYYY-MM-DD HH:mm:ss" json:"recordTime"`
	// 记录时间戳(秒)
	RecordTimeStamp int64 `gorm:"column:record_time_stamp;not null;type:BIGINT;comment:记录时间戳(秒)" json:"recordTimeStamp"`
	// 功率值
	Value float64 `gorm:"column:value;type:DOUBLE;comment:功率值" json:"value"`
	// 创建时间
	CreateTime string `gorm:"column:create_time;size:32;type:varchar(32);comment:创建时间" json:"createTime"`
	// 创建时间戳(秒)
	CreateTimeStamp int64 `gorm:"column:create_time_stamp;type:BIGINT;comment:创建时间戳(秒)" json:"createTimeStamp"`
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

// EnsureUniqueIndex 在指定月份子表上建唯一索引（按月命名避免索引名跨表冲突）。
//
// 索引：(mrid, record_time) 联合唯一。
// 命名：uk_history_real_data_mrid_time_YYYYMM（YYYYMM = 202610 这种 6 位字符串）。
//
// 幂等：由 dbindex.EnsureUniqueIndex 先查系统目录判断索引是否存在，不存在才建；
// SQLite / MySQL / 达梦 DM8 / SQL Server 方言均可用。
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
	return dbindex.EnsureUniqueIndex(db, TableNameByMonth(yyyymm), idxName, "mrid", "record_time")
}

// DeleteByMridAndRecordTimes 按 (mrid, record_time) 复合键删除子表中已存在的行，
// 用于写入前"先删后插"的覆盖语义（替代 ON CONFLICT UPSERT）。
//
// 为什么不使用 ON CONFLICT / UPSERT：该语法依赖方言支持与列匹配，
// 在目标数据库上可能静默失效（表现为重复插入或报唯一键冲突），不易排查；
// delete + insert 语义直白，跨 SQLite / MySQL 行为一致。
//
// 为控制 SQL 数量，先按 mrid 聚合，再对每个 mrid 用 record_time IN (...) 一次删除，
// 避免"每行一次 DELETE"导致 N 次网络往返。
//
// 入参 db 需为调用方的事务句柄（*gorm.DB 的 Transaction tx），
// 以保证删除与后续插入在同一事务内：插入失败时随事务回滚，不会出现
// "删成功、插失败"导致历史数据丢失的窗口。
//
// 返回被删除的总行数（0 表示均为首次写入，属正常情况）。
func DeleteByMridAndRecordTimes(db *gorm.DB, yyyymm string, rows []*HistoryRealData) (int64, error) {
	if !IsValidMonthSuffix(yyyymm) {
		return 0, fmt.Errorf("historyrealdata: invalid month suffix %q (want YYYYMM)", yyyymm)
	}
	if len(rows) == 0 {
		return 0, nil
	}
	table := TableNameByMonth(yyyymm)

	// 1. 按 mrid 聚合 record_time 集合；同一 (mrid, record_time) 只保留一次。
	byMrid := make(map[string]map[string]struct{})
	for _, r := range rows {
		if r == nil || r.Mrid == "" || r.RecordTime == "" {
			continue
		}
		if _, ok := byMrid[r.Mrid]; !ok {
			byMrid[r.Mrid] = make(map[string]struct{})
		}
		byMrid[r.Mrid][r.RecordTime] = struct{}{}
	}

	// 2. 逐 mrid 执行 DELETE ... WHERE mrid = ? AND record_time IN (...).
	total := int64(0)
	for mrid, timeSet := range byMrid {
		times := make([]string, 0, len(timeSet))
		for t := range timeSet {
			times = append(times, t)
		}
		res := db.Table(table).
			Where(ColMrid+" = ? AND "+ColRecordTime+" IN ?", mrid, times).
			Delete(&HistoryRealData{})
		if res.Error != nil {
			return total, res.Error
		}
		total += res.RowsAffected
	}
	return total, nil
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
	ModelType     string  `json:"modelType"`
}
