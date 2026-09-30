package actualweatherdata

// ActualWeatherImportVO 实测气象数据导入视图对象。
//
// 用于 controller 通过 utils.ExcelUtil.Import 反射映射到结构体，
// 再交给 weatherDataService.BatchSaveActual 落库到 actual_weather_data_YYYYMM。
//
// 字段名必须与 Excel 表头配置中 ExcelHeader.Field 一致；
// 与 forecastweatherdata.WeatherImportVO 字段同构（实测 / 预测两表物理隔离但导入形态一致），
// 因此 Excel 表头可与预测数据共用同一套模板。
type ActualWeatherImportVO struct {
	DataTimeStamp int64   `json:"dataTimeStamp"` // Excel 可留空，由 DataTime 解析生成
	DataTime      string  `json:"dataTime"`      // YYYY-MM-DD HH:mm:ss
	SubregionMrid string  `json:"subregionMrid"`
	SubregionName string  `json:"subregionName"`
	Latitude      float64 `json:"latitude"`
	Longitude     float64 `json:"longitude"`
	Radiation     float64 `json:"radiation"`
	Temp          float64 `json:"temp"`
}
