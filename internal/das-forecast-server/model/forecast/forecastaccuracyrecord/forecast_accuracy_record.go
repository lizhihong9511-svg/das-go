package forecastaccuracyrecord

import (
	"fmt"
	"strings"

	"gorm.io/gorm"
)

// ForecastAccuracyRecord 预测准确率统计记录（每日一行）。
//
// 由每日 23:50:00 定时任务写入，记录当日预测准确率相关指标，
// 同时按 (mrid, model_type, algorithm_type) 三个维度分组聚合。
//
// 唯一性约束：(stat_date, mrid, model_type, algorithm_type) 复合唯一索引。
// 语义：同一台账 + 同一模型类型 + 同一算法 + 同一天，只允许存在一条统计记录。
//
// 写入侧采用"先按唯一键删除、再插入"的显式覆盖策略（见 DeleteByUniqueKey）：
//  1. 不依赖 ON CONFLICT / UPSERT —— 该语法在部分数据库方言（如目标库对
//     ON CONFLICT 的列匹配较严格的实现）上会静默失效，表现为重复插入或报错，
//     难以排查；
//  2. delete + insert 语义直白，跨 SQLite / MySQL 行为一致；
//  3. 配合下面的唯一索引，形成"应用层保证不重复 + 数据库层兜底防脏数据"的双保险。
//
// 注意：索引不用 GORM 的 uniqueIndex tag，而是由 store/database.EnsureUniqueIndex
// 手动创建，与 forecast_weather_data / actual_weather_data / history_real_data
// 等月分表保持同一套做法。原因见 EnsureUniqueIndex 注释：避免 GORM 硬编码索引名
// 在跨月子表下发生 schema-wide 命名冲突（SQLite 索引名全局唯一）。
type ForecastAccuracyRecord struct {
	ID              string  `gorm:"column:id;primaryKey;comment:主键" json:"id"`
	StatDate        string  `gorm:"column:stat_date;comment:统计日期 YYYY-MM-DD" json:"statDate"`
	Mrid            string  `gorm:"column:mrid;comment:台账mrid" json:"mrid"`
	RadioAreaMrid   string  `gorm:"column:radio_area_mrid;comment:台区mrid" json:"radioAreaMrid"`
	ModelType       string  `gorm:"column:model_type;comment:模型类型" json:"modelType"`
	AlgorithmType   string  `gorm:"column:algorithm_type;comment:算法类型" json:"algorithmType"`
	SampleCount     int64   `gorm:"column:sample_count;comment:误差指标参与统计的样本数" json:"sampleCount"`
	Mae             float64 `gorm:"column:mae;comment:MAE=Σ|pred-real|/n" json:"mae"`
	Mape            float64 `gorm:"column:mape;comment:MAPE(光伏:Σ|pred-real|/(n*|realMax|);负荷:Σ(|pred-real|/|real|)/n)" json:"mape"`
	Rmse            float64 `gorm:"column:rmse;comment:归一化RMSE=sqrt(Σ((pred-real)/real)²/n)" json:"rmse"`
	Fit             float64 `gorm:"column:fit;comment:拟合优度/决定系数(1-SS_res/SS_tot,1=完美,<0劣于均值)" json:"fit"`
	Accuracy        float64 `gorm:"column:accuracy;comment:准确率(光伏:(1-MAPE)*100;负荷:(1-RMSE)*100)" json:"accuracy"`
	CreateTime      string  `gorm:"column:create_time;comment:创建时间" json:"createTime"`
	CreateTimeStamp int64   `gorm:"column:create_time_stamp;comment:创建时间戳" json:"createTimeStamp"`
}

// TableNameForecastAccuracyRecord 表名。
const TableNameForecastAccuracyRecord = "forecast_accuracy_record"

// ukAccStatModel 复合唯一索引名：(stat_date, mrid, model_type, algorithm_type)。
const ukAccStatModel = "uk_acc_stat_model"

// AccUniqueColumns 唯一键覆盖的列名。
//
// 同时用于：CREATE UNIQUE INDEX 的列清单、DeleteByUniqueKey 的 WHERE 条件列。
// 集中定义，杜绝建索引与删除条件两处列名漂移
// （那会导致删除命中不到旧行，退化为重复插入，且不报错，属隐蔽 bug）。
var AccUniqueColumns = []string{"stat_date", "mrid", "model_type", "algorithm_type"}

func (*ForecastAccuracyRecord) TableName() string {
	return TableNameForecastAccuracyRecord
}

// DeleteByUniqueKey 按 (stat_date, mrid, model_type, algorithm_type) 删除已存在的记录。
//
// 用于写入前的"先删后插"覆盖语义：保证同一模型 + 台账 + 日期在重跑 / 补数重算后
// 库中只保留一条，且是本次最新计算结果。
//
// 返回被删除的行数（0 表示此前不存在该唯一键，属正常首次写入）。
func DeleteByUniqueKey(db *gorm.DB, statDate, mrid, modelType, algorithmType string) (int64, error) {
	res := db.Where(
		"stat_date = ? AND mrid = ? AND model_type = ? AND algorithm_type = ?",
		statDate, mrid, modelType, algorithmType,
	).Delete(&ForecastAccuracyRecord{})
	return res.RowsAffected, res.Error
}

// EnsureUniqueIndex 创建 (stat_date, mrid, model_type, algorithm_type) 复合唯一索引。
//
// 用 CREATE UNIQUE INDEX IF NOT EXISTS 而非 GORM uniqueIndex tag：
//   - 幂等，重复调用安全；
//   - 与 forecast_weather_data / actual_weather_data / history_real_data
//     的手动建索引方式保持同一套风格；
//   - 避开 GORM 为 tag 硬编码的索引名在多表场景下的命名冲突（SQLite 索引名 schema-wide 唯一）。
//
// 前置条件：调用前必须已清理历史重复行，否则建索引会因违反唯一约束而失败。
// 清理逻辑见 store/database.dedupForecastAccuracyRecord。
func EnsureUniqueIndex(db *gorm.DB) error {
	sql := fmt.Sprintf(
		"CREATE UNIQUE INDEX IF NOT EXISTS %s ON %s(%s)",
		ukAccStatModel, TableNameForecastAccuracyRecord,
		strings.Join(AccUniqueColumns, ", "),
	)
	return db.Exec(sql).Error
}
