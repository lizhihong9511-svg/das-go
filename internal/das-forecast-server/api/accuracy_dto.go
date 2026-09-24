package api

// ForecastAccuracyRecordQueryDTO 历史预测准确率查询 DTO。
//
// 入参字段：mrid/model_type/algorithm_type/start_time/end_time。
// 至少传一个时间范围（start_time/end_time）；其他字段非空时参与过滤。
// 时间格式：YYYY-MM-DD HH:mm:ss，按 stat_date 字段字符串比对。
type ForecastAccuracyRecordQueryDTO struct {
	Mrid          string `json:"mrid"`
	ModelType     string `json:"model_type"`
	AlgorithmType string `json:"algorithm_type"`
	StartTime     string `json:"start_time"`
	EndTime       string `json:"end_time"`
}

// ForecastAccuracyRecordExportDTO 历史预测准确率导出 DTO。
//
// 入参与 ForecastAccuracyRecordQueryDTO 一致，便于复用 List 接口的查询逻辑；
// 另支持 file_name / file_type 自定义文件名。
type ForecastAccuracyRecordExportDTO struct {
	Mrid          string `form:"mrid"           json:"mrid"`
	ModelType     string `form:"model_type"     json:"model_type"`
	AlgorithmType string `form:"algorithm_type" json:"algorithm_type"`
	StartTime     string `form:"start_time"     json:"start_time"`
	EndTime       string `form:"end_time"       json:"end_time"`
	FileName      string `form:"file_name"      json:"file_name"`
	FileType      string `form:"file_type"      json:"file_type"`
}
