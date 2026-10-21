package api

// HistoryRealDataQueryDTO 历史实时数据查询 DTO。
//
// Page/Rows 仅 Page 接口使用（为空时按 1/20 兜底）；List 接口忽略分页参数。
type HistoryRealDataQueryDTO struct {
	Page          *int64 `json:"page"`          // 页码
	Rows          *int64 `json:"rows"`          // 每页大小
	RadioAreaMrid string `json:"radioAreaMrid"` // 台区mrid（精确匹配）
	Mrid          string `json:"mrid"`          // 设备台账mrid（精确匹配）
	ModelType     string `json:"modelType"`     //模型类型
	MonitorMrid   string `json:"monitorMrid"`   // 采集点mrid（精确匹配）
	StartTime     string `json:"startTime"`     // YYYY-MM-DD HH:mm:ss（含）
	EndTime       string `json:"endTime"`       // YYYY-MM-DD HH:mm:ss（含）
}

// HistoryRealDataExportDTO 导出 Excel 入参（GET query 绑定，参考 WeatherDataExportDTO 风格）。
//
//   - 查询字段用于过滤要导出的记录；
//   - FileName / FileType 用于自定义文件名（带默认）。
type HistoryRealDataExportDTO struct {
	RadioAreaMrid string `form:"radioAreaMrid" json:"radioAreaMrid"`
	Mrid          string `form:"mrid"          json:"mrid"`
	MonitorMrid   string `form:"monitorMrid"   json:"monitorMrid"`
	ModelType     string `json:"modelType"`
	StartTime     string `form:"startTime"     json:"startTime"`
	EndTime       string `form:"endTime"       json:"endTime"`
	FileName      string `form:"fileName"      json:"fileName"`
	FileType      string `form:"fileType"      json:"fileType"`
}
