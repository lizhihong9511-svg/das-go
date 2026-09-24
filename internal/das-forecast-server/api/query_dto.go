package api

// ModelQueryPageDTO 模型分页查询 DTO。
type ModelQueryPageDTO struct {
	Page          *int64 `json:"page"`
	Rows          *int64 `json:"rows"`
	ModelType     string `json:"model_type"`
	AlgorithmType string `json:"algorithm_type"`
	StartTime     string `json:"start_time"`
	EndTime       string `json:"end_time"`
	ModelName     string `json:"model_name"`
	Status        string `json:"status"`
}

// ForecastDataQueryDTO 预测数据查询 DTO（不分页，按时间范围跨月合并）。
//
// 入参字段：mrid/model_type/algorithm_type/start_time/end_time。
// 至少传一个时间范围（start_time/end_time），枚举覆盖 YYYYMM 子表并合并返回。
// 格式：YYYY-MM-DD HH:mm:ss。
type ForecastDataQueryDTO struct {
	Mrid          string `json:"mrid"`
	ModelType     string `json:"model_type"`
	AlgorithmType string `json:"algorithm_type"`
	StartTime     string `json:"start_time"`
	EndTime       string `json:"end_time"`
}

// ForecastDataStatisticsDTO 预测数据统计 DTO。
//
// 入参字段：mrid/model_type/algorithm_type/start_time/end_time。
// 至少传一个时间范围（start_time/end_time）。
type ForecastDataStatisticsDTO struct {
	Mrid          string `json:"mrid"`
	ModelType     string `json:"model_type"`
	AlgorithmType string `json:"algorithm_type"`
	StartTime     string `json:"start_time"`
	EndTime       string `json:"end_time"`
}

// ForecastDataStatisticsVO 预测数据统计返回值。
//
// 预测值统计：基于 forecast_data 子表跨月聚合；
// 模型信息：通过 Mrid/model_type/algorithm_type 在 t_base_forecast_model
// 中查出对应模型的 TrainingDataSize / TrainingDataQuality。
type ForecastDataStatisticsVO struct {
	ValueMax            float64 `json:"value_max"`             // 预测值最大值
	ValueMin            float64 `json:"value_min"`             // 预测值最小值
	ValueAvg            float64 `json:"value_avg"`             // 预测值平均值
	DataCount           int64   `json:"data_count"`            // 时间范围内命中的预测数据条数
	ModelMatched        bool    `json:"model_matched"`         // 是否在 t_base_forecast_model 命中
	TrainingDataSize    int     `json:"training_data_size"`    // 模型训练数据量
	TrainingDataQuality float64 `json:"training_data_quality"` // 模型训练数据质量
}

// ForecastDataExportDTO 预测数据导出 DTO（按 FeederController.ExcelExport 风格）。
//
// 入参与 ForecastDataQueryDTO 一致，便于复用 List 接口的查询逻辑；
// 另支持 file_name / file_type 自定义文件名。
type ForecastDataExportDTO struct {
	Mrid          string `form:"mrid"           json:"mrid"`
	ModelType     string `form:"model_type"     json:"model_type"`
	AlgorithmType string `form:"algorithm_type" json:"algorithm_type"`
	StartTime     string `form:"start_time"     json:"start_time"`
	EndTime       string `form:"end_time"       json:"end_time"`
	FileName      string `form:"file_name"      json:"file_name"`
	FileType      string `form:"file_type"      json:"file_type"`
}

// PredictLoadPoint 预测入参中的负荷点（与 forecast 接口约定形态一致）。
type PredictLoadPoint struct {
	Time  string  `json:"time"`  // "2006-01-02 15:04:05"
	Power float64 `json:"power"` // 单位：kW
}

// PredictRequest 预测接口入参。
//
// 字段：mrid + 过去 7 天历史负荷 + 未来 1 天温度序列（96 点）；
// 真实预测接口由 httpclient.PredictionClient 调用，未配置 BaseURL 时走 Mock 占位。
type PredictRequest struct {
	Mrid         string             `json:"mrid"`
	LoadData     []PredictLoadPoint `json:"load_data"`
	ForecastTemp []float64          `json:"forecast_temp"`
}
