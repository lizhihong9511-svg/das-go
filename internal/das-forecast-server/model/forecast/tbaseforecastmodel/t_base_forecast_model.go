package tbaseforecastmodel

const TableNameTBaseForecastModel = "t_base_forecast_model"

const (
	ColId                  = "id"
	ColName                = "name"
	ColDescription         = "description"
	ColSubregionMrid       = "subregion_mrid"
	ColRadioAreaMrid       = "radio_area_mrid"
	ColMrid                = "mrid"
	ColModelName           = "model_name"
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
	Name                string  `gorm:"column:name;comment:模型名称" json:"name"`
	Description         string  `gorm:"column:description;comment:描述" json:"description"`
	Mrid                string  `gorm:"column:mrid;comment:台账mrid（可为台区也可为设备）" json:"mrid"`
	SubregionMrid       string  `gorm:"column:subregion_mrid;comment:子区域mrid" json:"subregionMrid"`
	RadioAreaMrid       string  `gorm:"column:radio_area_mrid;comment:台区mrid" json:"radio_areaMrid"`
	ModelName           string  `gorm:"column:model_name;comment:ONNX算法模型名称" json:"modelName"`
	ModelType           string  `gorm:"column:model_type;comment:模型类型" json:"modelType"`
	AlgorithmType       string  `gorm:"column:algorithm_type;comment:算法类型" json:"algorithmType"`
	TrainingDataSize    int     `gorm:"column:training_data_size;comment:训练数据大小" json:"trainingDataSize"`
	TrainingDataQuality float64 `gorm:"column:training_data_quality;comment:训练数据质量" json:"trainingDataQuality"`
	CreateTime          string  `gorm:"column:create_time;comment:创建时间" json:"createTime"`
	ApplyTime           string  `gorm:"column:apply_time;comment:应用时间" json:"applyTime"`
	Status              string  `gorm:"column:status;comment:状态" json:"status"`
	ExcelPath           string  `gorm:"column:excel_path;comment:excel路径" json:"excelPath"`
	ModelPath           string  `gorm:"column:model_path;comment:模型路径" json:"modelPath"`
	TaskId              string  `gorm:"column:task_id;comment:任务iD" json:"taskId"`
}

func (*TBaseForecastModel) TableName() string {
	return TableNameTBaseForecastModel
}
