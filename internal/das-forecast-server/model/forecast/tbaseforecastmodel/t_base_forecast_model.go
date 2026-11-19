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
	// 主键
	ID string `gorm:"column:id;primaryKey;autoIncrement:false;size:255;type:varchar(255);comment:主键" json:"id"`
	// 模型名称
	Name string `gorm:"column:name;not null;size:128;type:varchar(128);comment:模型名称" json:"name"`
	// 描述
	Description string `gorm:"column:description;size:512;type:varchar(512);comment:描述" json:"description"`
	// 台账mrid（可为台区也可为设备）
	Mrid string `gorm:"column:mrid;not null;size:255;type:varchar(255);comment:台账mrid（可为台区也可为设备）" json:"mrid"`
	// 子区域mrid
	SubregionMrid string `gorm:"column:subregion_mrid;size:255;type:varchar(255);comment:子区域mrid" json:"subregionMrid"`
	// 台区mrid
	RadioAreaMrid string `gorm:"column:radio_area_mrid;size:255;type:varchar(255);comment:台区mrid" json:"radioAreaMrid"`
	// ONNX算法模型名称
	ModelName string `gorm:"column:model_name;size:128;type:varchar(128);comment:ONNX算法模型名称" json:"modelName"`
	// 模型类型
	ModelType string `gorm:"column:model_type;not null;size:32;type:varchar(32);comment:模型类型" json:"modelType"`
	// 算法类型
	AlgorithmType string `gorm:"column:algorithm_type;not null;size:32;type:varchar(32);comment:算法类型" json:"algorithmType"`
	// 训练数据大小
	TrainingDataSize int32 `gorm:"column:training_data_size;type:INT;comment:训练数据大小" json:"trainingDataSize"`
	// 训练数据质量
	TrainingDataQuality float64 `gorm:"column:training_data_quality;type:DOUBLE;comment:训练数据质量" json:"trainingDataQuality"`
	// 创建时间
	CreateTime string `gorm:"column:create_time;size:19;type:varchar(19);comment:创建时间" json:"createTime"`
	// 应用时间
	ApplyTime string `gorm:"column:apply_time;size:19;type:varchar(19);comment:应用时间" json:"applyTime"`
	// 状态
	Status string `gorm:"column:status;size:32;type:varchar(32);comment:状态" json:"status"`
	// excel路径
	ExcelPath string `gorm:"column:excel_path;size:512;type:varchar(512);comment:excel路径" json:"excelPath"`
	// 模型路径
	ModelPath string `gorm:"column:model_path;size:512;type:varchar(512);comment:模型路径" json:"modelPath"`
	// 任务iD
	TaskId string `gorm:"column:task_id;size:255;type:varchar(255);comment:任务ID" json:"taskId"`
}

func (*TBaseForecastModel) TableName() string {
	return TableNameTBaseForecastModel
}
