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
// 唯一性语义：(stat_date, mrid, model_type, algorithm_type) 逻辑唯一键。
// 同一台账 + 同一模型类型 + 同一算法 + 同一天，只允许存在一条统计记录。
//
// 该唯一性由应用层保证（DB 侧不再使用复合唯一索引）：
//  1. 写入侧采用"先按唯一键删除、再插入"的显式覆盖策略（见 DeleteByUniqueKey），
//     且删+插放在同一事务内，保证原子性；
//  2. 写事务外由 service 层进程级互斥锁串行化（见 service 包 accuracyWriteMutex），
//     避免定时任务与手动触发并发时在同一事务内交错插出两条重复行；
//  3. 启动时按唯一键去重（见 store/database.dedupForecastAccuracyRecord），
//     清理历史遗留及极端情况下的重复行，避免台区聚合时 SUM(sample_count) /
//     AVG(mae) 被重复行放大。
//
// 说明：原本 DB 侧还有一条同列的复合唯一索引作兜底（并发写入时后到者因唯一键
// 冲突整笔回滚），现已按需求移除；移除后唯一性完全由上述应用层机制承担。
//
// 该表不保留任何索引：数据量小（每日每台账一行），且写入走"先删后插"，
// 无需额外的索引来支撑性能；避免索引带来的写入维护成本与并发约束干扰。
type ForecastAccuracyRecord struct {
	// 主键
	ID string `gorm:"column:id;primaryKey;autoIncrement:false;size:255;type:varchar(255);comment:主键" json:"id"`
	// 统计日期 YYYY-MM-DD
	StatDate string `gorm:"column:stat_date;not null;size:10;type:varchar(10);comment:统计日期 YYYY-MM-DD" json:"statDate"`
	// 台账mrid
	Mrid string `gorm:"column:mrid;not null;size:255;type:varchar(255);comment:台账mrid" json:"mrid"`
	// 台区mrid
	RadioAreaMrid string `gorm:"column:radio_area_mrid;size:255;type:varchar(255);comment:台区mrid" json:"radioAreaMrid"`
	// 模型类型
	ModelType string `gorm:"column:model_type;not null;size:32;type:varchar(32);comment:模型类型" json:"modelType"`
	// 算法类型
	AlgorithmType string `gorm:"column:algorithm_type;not null;size:32;type:varchar(32);comment:算法类型" json:"algorithmType"`
	// 误差指标参与统计的样本数
	SampleCount int64 `gorm:"column:sample_count;type:BIGINT;comment:误差指标参与统计的样本数" json:"sampleCount"`
	// MAE=Σ|pred-real|/n
	Mae float64 `gorm:"column:mae;type:DOUBLE;comment:MAE=Σ|pred-real|/n" json:"mae"`
	// MAPE(光伏:Σ|pred-real|/(n*|realMax|);负荷:Σ(|pred-real|/|real|)/n)
	Mape float64 `gorm:"column:mape;type:DOUBLE;comment:MAPE(光伏:Σ|pred-real|/(n*|realMax|);负荷:Σ(|pred-real|/|real|)/n)" json:"mape"`
	// 归一化RMSE=sqrt(Σ((pred-real)/real)²/n)
	Rmse float64 `gorm:"column:rmse;type:DOUBLE;comment:归一化RMSE=sqrt(Σ((pred-real)/real)²/n)" json:"rmse"`
	// 拟合优度/决定系数(1-SS_res/SS_tot,1=完美,<0劣于均值)
	Fit float64 `gorm:"column:fit;type:DOUBLE;comment:拟合优度/决定系数(1-SS_res/SS_tot,1=完美,<0劣于均值)" json:"fit"`
	// 准确率(光伏:(1-MAPE)*100;负荷:(1-RMSE)*100)
	Accuracy float64 `gorm:"column:accuracy;type:DOUBLE;comment:准确率(光伏:(1-MAPE)*100;负荷:(1-RMSE)*100)" json:"accuracy"`
	// 创建时间
	CreateTime string `gorm:"column:create_time;size:19;type:varchar(19);comment:创建时间" json:"createTime"`
	// 创建时间戳
	CreateTimeStamp int64 `gorm:"column:create_time_stamp;type:BIGINT;comment:创建时间戳" json:"createTimeStamp"`
}

// TableNameForecastAccuracyRecord 表名。
const TableNameForecastAccuracyRecord = "forecast_accuracy_record"

// AccUniqueColumns 唯一键覆盖的列名。
//
// 用于 DeleteByUniqueKey 的 WHERE 条件列（该表不保留任何索引，此处仅作唯一定义源），
// 杜绝删除条件各写各的导致列名漂移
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
// WHERE 条件由 AccUniqueColumns 生成，全表唯一定义源，杜绝列名漂移。
//
// 返回被删除的行数（0 表示此前不存在该唯一键，属正常首次写入）。
func DeleteByUniqueKey(db *gorm.DB, statDate, mrid, modelType, algorithmType string) (int64, error) {
	values := []any{statDate, mrid, modelType, algorithmType}
	if len(values) != len(AccUniqueColumns) {
		return 0, fmt.Errorf("forecastaccuracyrecord: 唯一键列数(%d)与参数个数(%d)不一致",
			len(AccUniqueColumns), len(values))
	}
	conds := make([]string, 0, len(AccUniqueColumns))
	for _, col := range AccUniqueColumns {
		conds = append(conds, col+" = ?")
	}
	res := db.Where(strings.Join(conds, " AND "), values...).
		Delete(&ForecastAccuracyRecord{})
	return res.RowsAffected, res.Error
}
