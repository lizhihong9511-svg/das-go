package forecastaccuracyrecord

// ForecastAccuracyRecord 预测准确率统计记录（每日一行）。
//
// 由每日 23:50:00 定时任务写入，记录当日预测准确率相关指标，
// 同时按 (mrid, model_type, algorithm_type) 三个维度分组聚合。
type ForecastAccuracyRecord struct {
	ID              string  `gorm:"column:id;primaryKey;comment:主键" json:"id"`
	StatDate        string  `gorm:"column:stat_date;comment:统计日期 YYYY-MM-DD" json:"statDate"`
	Mrid            string  `gorm:"column:mrid;comment:台账mrid" json:"mrid"`
	RadioAreaMrid   string  `gorm:"column:radio_area_mrid;comment:台区mrid" json:"radioAreaMrid"`
	ModelType       string  `gorm:"column:model_type;comment:模型类型" json:"modelType"`
	AlgorithmType   string  `gorm:"column:algorithm_type;comment:算法类型" json:"algorithmType"`
	SampleCount     int64   `gorm:"column:sample_count;comment:对比样本数" json:"sampleCount"`
	Mae             float64 `gorm:"column:mae;comment:平均绝对误差" json:"mae"`
	Mape            float64 `gorm:"column:mape;comment:平均绝对百分比误差(0-1)" json:"mape"`
	Rmse            float64 `gorm:"column:rmse;comment:均方根误差" json:"rmse"`
	Accuracy        float64 `gorm:"column:accuracy;comment:1-mape 的综合准确率" json:"accuracy"`
	CreateTime      string  `gorm:"column:create_time;comment:创建时间" json:"createTime"`
	CreateTimeStamp int64   `gorm:"column:create_time_stamp;comment:创建时间戳" json:"createTimeStamp"`
}

const TableNameForecastAccuracyRecord = "forecast_accuracy_record"

func (*ForecastAccuracyRecord) TableName() string {
	return TableNameForecastAccuracyRecord
}
