package feeder

type FeederQueryDTO struct {
	RegionMrid         string   `json:"regionMrid" form:"regionMrid"`                 // 区域Mrid
	SubRegionMrid      string   `json:"subRegionMrid" form:"subRegionMrid"`           // 子区域Mrid
	StationMrid        string   `json:"stationMrid" form:"stationMrid"`               // 站点Mrid
	SubregionChildMrid string   `json:"subregionChildMrid" form:"subregionChildMrid"` // 所属供区
	BusMrid            string   `json:"busMrid" form:"busMrid"`                       // 母线Mrid
	Keyword            string   `json:"keyword" form:"keyword"`                       // 关键字(模糊查询名称,描述,别名)
	Type               int      `json:"type" form:"type"`                             // 类型
	VoltageBaseMrid    string   `json:"VoltageBaseMrid" form:"VoltageBaseMrid"`       // 电压等级
	MridSet            []string `json:"mridSet" form:"mridSet"`                       // Mrid集合
	Page               *int64   `json:"page" form:"page"`                             // 页码
	Rows               *int64   `json:"rows" form:"rows"`                             // 每页数量
}

type FeederExportDTO struct {
	FileName        string `json:"fileName" form:"fileName"`               // 文件名
	FileType        string `json:"fileType" form:"fileType"`               // 文件类型
	StationMrid     string `json:"stationMrid" form:"stationMrid"`         // 站点Mrid
	VoltageBaseMrid string `json:"voltageBaseMrid" form:"voltageBaseMrid"` // 电压等级
	BusMrid         string `json:"busMrid" form:"busMrid"`                 // 母线Mrid
}
