package forecastdata

import (
	"fmt"
	"time"
)

// ForecastDataTablePrefix 分表前缀；月度子表命名规则：forecast_data_YYYYMM。
// 例如：2026 年 09 月份数据落在 forecast_data_202609。
const ForecastDataTablePrefix = "forecast_data"

// ForecastDataTableFormat 月度分表的表名格式化模板。
const ForecastDataTableFormat = "forecast_data_%s"

// ForecastDataSubTableMonthLayout 用于解析月度分表名后缀 YYYYMM。
const ForecastDataSubTableMonthLayout = "200601"

const (
	ColId              = "id"
	ColModelName       = "model_name"
	ColMrid            = "mrid"
	ColModelType       = "model_type"
	ColAlgorithmType   = "algorithm_type"
	ColCreateTime      = "create_time"
	ColCreateTimeStamp = "create_time_stamp"
	ColValue           = "value"
)

// ForecastData 预测数据实体。
// 表名根据 CreateTimeStamp 自动路由到对应月份子表（forecast_data_YYYYMM）。
type ForecastData struct {
	// 主键
	ID string `gorm:"column:id;primaryKey;autoIncrement:false;size:255;type:varchar(255);comment:主键" json:"id"`
	// 模型名称
	ModelName string `gorm:"column:model_name;not null;size:128;type:varchar(128);comment:模型名称" json:"modelName"`
	// 台区mrid
	RadioAreaMrid string `gorm:"column:radio_area_mrid;size:255;type:varchar(255);comment:台区mrid" json:"radioAreaMrid"`
	// 台账mrid
	Mrid string `gorm:"column:mrid;not null;size:255;type:varchar(255);comment:台账mrid" json:"mrid"`
	// 模型类型
	ModelType string `gorm:"column:model_type;not null;size:32;type:varchar(32);comment:模型类型" json:"modelType"`
	// 算法类型
	AlgorithmType string `gorm:"column:algorithm_type;not null;size:32;type:varchar(32);comment:算法类型" json:"algorithmType"`
	// 创建时间
	CreateTime string `gorm:"column:create_time;not null;size:32;type:varchar(32);comment:创建时间" json:"createTime"`
	// 创建时间戳
	CreateTimeStamp int64 `gorm:"column:create_time_stamp;not null;type:BIGINT;comment:创建时间戳" json:"createTimeStamp"`
	// 预测值
	Value float64 `gorm:"column:value;type:DOUBLE;comment:预测值" json:"value"`
}

// TableName 根据 CreateTimeStamp 返回对应月份的子表名；
// 若 CreateTimeStamp 为 0，则回退到当前时间，避免出现非法表名。
func (f *ForecastData) TableName() string {
	ts := f.CreateTimeStamp
	if ts <= 0 {
		ts = time.Now().Unix()
	}
	return TableNameByTimestamp(ts)
}

// TableNameByTimestamp 给定秒级时间戳，返回对应的 forecast_data_YYYYMM 子表名。
func TableNameByTimestamp(ts int64) string {
	return fmt.Sprintf(ForecastDataTableFormat, time.Unix(ts, 0).UTC().Format(ForecastDataSubTableMonthLayout))
}

// TableNameByMonth 给定 YYYYMM（如 202609），返回对应的 forecast_data_YYYYMM 子表名。
func TableNameByMonth(yyyymm string) string {
	return fmt.Sprintf(ForecastDataTableFormat, yyyymm)
}

// IsValidMonthSuffix 验证 month 是否符合 YYYYMM。
func IsValidMonthSuffix(month string) bool {
	if len(month) != 6 {
		return false
	}
	if _, err := time.Parse(ForecastDataSubTableMonthLayout, month); err != nil {
		return false
	}
	return true
}

// EnsureTableName 用于在仓储层对未赋值 CreateTimeStamp 的对象补一个表名，
// 配合 GORM session.Table() 使用：db.Table(data.EnsureTableName()).
func (f *ForecastData) EnsureTableName() string {
	return f.TableName()
}
