package api

import (
	"git.utapp.cn/das-go/internal/das-forecast-server/model/forecast/forecastweatherdata"
)

// WeatherRegionDTO 地区经纬度。
type WeatherRegionDTO struct {
	SubregionMrid string  `json:"subregionMrid"`
	Latitude      float64 `json:"latitude"`
	Longitude     float64 `json:"longitude"`
}

// WeatherDataQueryDTO 气象数据查询 DTO（按时间范围 + region 跨月合并）。
//
// Source 取值约定：
//   - 空 / "openmeteo" / "excel"：查询预测表 forecast_weather_data_YYYYMM（默认）；
//   - "archive"：查询实测表 actual_weather_data_YYYYMM。
//
// 留空时按"预测"处理，便于兼容已有调用方。
type WeatherDataQueryDTO struct {
	Page          *int64 `json:"page"`          //页码
	Rows          *int64 `json:"rows"`          //每页大小
	SubregionMrid string `json:"subregionMrid"` // 地区（精确匹配）
	StartTime     string `json:"startTime"`     // YYYY-MM-DD HH:mm:ss
	EndTime       string `json:"endTime"`       // YYYY-MM-DD HH:mm:ss
	Source        string `json:"source"`        // 数据来源（excel/archive），留空=预测
}

// WeatherDataImportRowDTO 单行 Excel 导入结构。
//
// Excel 表头（必须严格按此顺序）：
// 时间 | 地区 | 纬度 | 经度 | 辐射 | 温度
type WeatherDataImportRowDTO struct {
	DataTimeStamp int64   `json:"dataTimeStamp"` // 可选：时间戳（秒），优先级最高
	DataTime      string  `json:"dataTime"`      // YYYY-MM-DD HH:mm:ss
	SubregionMrid string  `json:"subregionMrid"`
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
	SubregionMrid string `form:"subregionMrid"    json:"subregionMrid"`
	StartTime     string `form:"startTime" json:"startTime"`
	EndTime       string `form:"endTime"   json:"endTime"`
	Source        string `form:"source"    json:"source"`
	FileName      string `form:"fileName"  json:"fileName"`
	FileType      string `form:"fileType"  json:"fileType"`
}

// WeatherDataImportDTO 导入 Excel 入参（参考 FeederController.ExcelExport 风格）。
//
//   - FileType：可选 xlsx/xls/csv；缺省时按文件名后缀推断；
//   - FileName：可选，仅用于日志/响应中记录，导入主流程不使用。
type WeatherDataImportDTO struct {
	FileType string `form:"fileType" json:"fileType"`
	FileName string `form:"fileName" json:"fileName"`
}

// WeatherDataPageVO 气象数据分页查询结果。
//
// 设计：
//   - List 当前行集（已按 data_time_stamp asc, subregion_mrid asc 稳定排序，
//     跨月合并时与 List 接口顺序一致）；
//   - Total 满足过滤条件的全量行数（跨月求和），前端用于计算总页数；
//   - 字段命名与现有"约定式"VO（ExcelInfoVO / ForecastDataStatisticsVO）保持一致。
//
// 当前端不传 page/rows 时，service 默认按 page=1/rows=20 兜底，
// 行为与 List 兼容（不传分页时拿到第 1 页前 20 条）。
type WeatherDataPageVO struct {
	List  []*forecastweatherdata.ForecastWeatherData `json:"list"`
	Total int64                                      `json:"total"`
	Pages int64                                      `json:"page"`
}
