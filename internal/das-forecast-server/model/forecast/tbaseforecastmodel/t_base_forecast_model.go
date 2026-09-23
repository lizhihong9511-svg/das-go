package tbaseforecastmodel

const TableNameTBaseForecastModel = "t_base_forecast_model"

const (
	ColId                  = "id"
	ColModelName           = "model_name"
	ColDescription         = "description"
	ColRadioAreaMrid       = "radio_area_mrid"
	ColModelType           = "model_type"
	ColAlgorithmType       = "algorithm_type"
	ColTrainingDataSize    = "training_data_size"
	ColTrainingDataQuality = "training_data_quality"
	ColCreateTime          = "create_time"
	ColApplyTime           = "apply_time"
	ColStatus              = "status"
	ColExcelPath           = "excel_path"
	ColModelPath           = "model_path"
)

type TBaseForecastModel struct {
	ID                  string  `gorm:"column:id;primaryKey;comment:主键" json:"id"`
	ModelName           string  `gorm:"column:model_name;comment:模型名称" json:"model_name"`
	Description         string  `gorm:"column:description;comment:描述" json:"description"`
	RadioAreaMrid       string  `gorm:"column:radio_area_mrid;comment:台区MRID" json:"radio_area_mrid"`
	ModelType           string  `gorm:"column:model_type;comment:模型类型" json:"model_type"`
	AlgorithmType       string  `gorm:"column:algorithm_type;comment:算法类型" json:"algorithm_type"`
	TrainingDataSize    int     `gorm:"column:training_data_size;comment:训练数据大小" json:"training_data_size"`
	TrainingDataQuality float64 `gorm:"column:training_data_quality;comment:训练数据质量" json:"training_data_quality"`
	CreateTime          string  `gorm:"column:create_time;comment:创建时间" json:"create_time"`
	ApplyTime           string  `gorm:"column:apply_time;comment:应用时间" json:"apply_time"`
	Status              string  `gorm:"column:status;comment:状态" json:"status"`
	ExcelPath           string  `gorm:"column:excel_path;comment:excel路径" json:"excel_path"`
	ModelPath           string  `gorm:"column:model_path;comment:模型路径" json:"model_path"`
}

func (*TBaseForecastModel) TableName() string {
	return TableNameTBaseForecastModel
}
