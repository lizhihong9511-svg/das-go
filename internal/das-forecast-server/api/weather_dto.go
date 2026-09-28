package api

// WeatherRegionDTO 地区经纬度。
type WeatherRegionDTO struct {
	Region    string  `json:"region"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// WeatherDataQueryDTO 气象数据查询 DTO（按时间范围 + region 跨月合并）。
//
// Source 取值约定：
//   - 空 / "openmeteo" / "excel"：查询预测表 forecast_weather_data_YYYYMM（默认）；
//   - "archive"：查询实测表 actual_weather_data_YYYYMM。
//
// 留空时按"预测"处理，便于兼容已有调
// 留空时按"预测"处理，便于兼容已有调用方。
type WeatherDataQueryDTO struct {
	Region    string `json:"region"`     // 地区（精确匹配）
	StartTime string `json:"start_time"` // YYYY-MM-DD HH:mm:ss
	EndTime   string `json:"end_time"`   // YYYY-MM-DD HH:mm:ss
	Source    string `json:"source"`     // 数据来源（openmeteo/excel/archive），留空=预测
}

// WeatherDataImportRowDTO 单行 Excel 导入结构。
//
// Excel 表头（必须严格按此顺序）：
// 时间 | 地区 | 纬度 | 经度 | 辐射 | 温度
type WeatherDataImportRowDTO struct {
	DataTimeStamp int64   `json:"data_time_stamp"` // 可选：时间戳（秒），优先级最高
	DataTime      string  `json:"data_time"`       // YYYY-MM-DD HH:mm:ss
	Region        string  `json:"region"`
	Latitude      float64 `json:"latitude"`
	Longitude     float64 `json:"longitude"`
	Radiation     float64 `json:"radiation"` // W/m²
	Temp          float64 `json:"temp"`      // ℃
}

// WeatherDataExportDTO 导出 Excel 入参（参考 FeederController.ExcelExport 风格）。
//
//   - Region/StartTime/EndTime 用于过滤要导出的记录；
//   - FileName / FileType 用于自定义文件名（带默认）；
//   - Source 用于区分预测/实测（与 WeatherDataQueryDTO 语义一致）；
//   - 是否导出"模板"模式由 query 中的 isTemplate 控制（仅 controller 层使用）。
type WeatherDataExportDTO struct {
	Region    string `form:"region"     json:"region"`
	StartTime string `form:"start_time" json:"start_time"`
	EndTime   string `form:"end_time"   json:"end_time"`
	Source    string `form:"source"     json:"source"`
	FileName  string `form:"file_name"  json:"file_name"`
	FileType  string `form:"file_type"  json:"file_type"`
}

// WeatherDataImportDTO 导入 Excel 入参（参考 FeederController.ExcelExport 风格）。
//
//   - FileType：可选 xlsx/xls/csv；缺省时按文件名后缀推断；
//   - FileName：可选，仅用于日志/响应中记录，导入主流程不使用。
type WeatherDataImportDTO struct {
	FileType string `form:"file_type" json:"file_type"`
	FileName string `form:"file_name" json:"file_name"`
}
