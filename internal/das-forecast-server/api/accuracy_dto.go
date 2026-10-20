package api

// ForecastAccuracyRecordQueryDTO 历史预测准确率查询 DTO。
//
// 入参字段：mrid/radio_area_mrid/model_type/algorithm_type/start_time/end_time。
// 至少传一个时间范围（start_time/end_time）；其他字段非空时参与过滤。
// 时间格式：YYYY-MM-DD HH:mm:ss，按 stat_date 字符串比对。
//
// 负荷 / 光伏分流（service.List）：
//   - 光伏（model_type=Photovoltaic/PV）：传 mrid → 直查设备明细；
//     只传 radio_area_mrid → 按天聚合取各设备指标平均值（台区当天准确度）；
//   - 负荷：按 mrid/radio_area_mrid 直查明细（mrid 优先）。
type ForecastAccuracyRecordQueryDTO struct {
	Mrid          string `json:"mrid"`
	RadioAreaMrid string `json:"radioAreaMrid"`
	ModelType     string `json:"modelType"`
	AlgorithmType string `json:"algorithmType"`
	StartTime     string `json:"startTime"`
	EndTime       string `json:"endTime"`
}

// ForecastAccuracyRecordExportDTO 历史预测准确率导出 DTO。
//
// 入参与 ForecastAccuracyRecordQueryDTO 一致，便于复用 List 接口的查询逻辑；
// 另支持 file_name / file_type 自定义文件名。
type ForecastAccuracyRecordExportDTO struct {
	Mrid          string `form:"mrid"           json:"mrid"`
	RadioAreaMrid string `form:"radio_area_mrid" json:"radioAreaMrid"`
	ModelType     string `form:"model_type"     json:"modelType"`
	AlgorithmType string `form:"algorithm_type" json:"algorithmType"`
	StartTime     string `form:"start_time"     json:"startTime"`
	EndTime       string `form:"end_time"       json:"endTime"`
	FileName      string `form:"file_name"      json:"fileName"`
	FileType      string `form:"file_type"      json:"fileType"`
}
