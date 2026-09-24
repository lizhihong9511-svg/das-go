package forecastweatherdata

// WeatherImportVO 气象数据导入视图对象（用于 controller 通过 utils.ExcelUtil.Import
// 反射映射到结构体，再交给 service 落库）。
//
// 字段名必须与 Excel 表头配置中 ExcelHeader.Field 一致；
// Excel 表头：时间 | 地区 | 纬度 | 经度 | 辐射 | 温度
type WeatherImportVO struct {
	DataTimeStamp int64   `json:"data_time_stamp"` // Excel 可留空，由 DataTime 解析生成
	DataTime      string  `json:"data_time"`       // YYYY-MM-DD HH:mm:ss
	Region        string  `json:"region"`
	Latitude      float64 `json:"latitude"`
	Longitude     float64 `json:"longitude"`
	Radiation     float64 `json:"radiation"`
	Temp          float64 `json:"temp"`
}