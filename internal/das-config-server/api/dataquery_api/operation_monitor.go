package dataquery_api

// RadioAreaTotalVO 查询返回的台区状态数VO对象
type RadioAreaTotalVO struct {
	// RadioAreaTotal 台区总数
	RadioAreaTotal int `json:"radioAreaTotal"`

	// RadioAreaOffNumber 台区停电数
	RadioAreaOffNumber int `json:"radioAreaOffNumber"`

	// RadioAreaLowNumber 台区低电压数
	RadioAreaLowNumber int `json:"radioAreaLowNumber"`

	// RadioAreaOverloadNumber 台区重载电压数
	RadioAreaOverloadNumber int `json:"radioAreaOverloadNumber"`

	// RadioAreaImbalanceNumber 台区电压不平衡数
	RadioAreaImbalanceNumber int `json:"radioAreaImbalanceNumber"`
}

// ElectricityUserVO 查询返回的用户状态数VO对象
type ElectricityUserVO struct {
	// ElectricityUserTotal 用户总数
	ElectricityUserTotal int `json:"electricityUserTotal"`

	// TopLevelUserNumber 特级用户数
	TopLevelUserNumber int `json:"topLevelUserNumber"`

	// FirstLeveUserNumber 一级重要用户数
	FirstLeveUserNumber int `json:"firstLeveUserNumber"`

	// SecondLeveUserNumber 二级重要用户数
	SecondLeveUserNumber int `json:"secondLeveUserNumber"`

	// TopLevelUserOffNumber 特级用户停电数
	TopLevelUserOffNumber int `json:"topLevelUserOffNumber"`

	// FirstLeveUserOffNumber 一级重要用户数停电数
	FirstLeveUserOffNumber int `json:"firstLeveUserOffNumber"`

	// SecondLeveUserOffNumber 二级重要用户数停电数
	SecondLeveUserOffNumber int `json:"secondLeveUserOffNumber"`
}

// LineOperatingTotalVo 查询返回的馈线运行数量信息VO对象
type LineOperatingTotalVo struct {
	// PowerLineTotal 线路总数
	PowerLineTotal int `json:"powerLineTotal"`

	// MainLineOffNumber 主线停电数
	MainLineOffNumber int `json:"mainLineOffNumber"`

	// BranchLineOffNumber 支线停电数
	BranchLineOffNumber int `json:"branchLineOffNumber"`

	// LineOverloadNumber 线路重载数
	LineOverloadNumber int `json:"lineOverloadNumber"`

	// FrequentOffNum 频繁停电数
	FrequentOffNum int `json:"frequentOffNum"`
}

// LineOperatingVO 查询返回的馈线运行信息VO对象
type LineOperatingVO struct {
	// FeederMrid 馈线mrid
	FeederMrid string `json:"feederMrid"`

	// FeederName 线路名
	FeederName string `json:"feederName"`

	// LoadPac 线路总负荷
	LoadPac float64 `json:"loadPac"`

	// LineLoadingRate 馈线负载率
	LineLoadingRate float64 `json:"lineLoadingRate"`

	// LinePowervoltage 馈线电压
	LinePowervoltage float64 `json:"linePowervoltage"`

	// PowerLineStatus 馈线状态
	PowerLineStatus string `json:"powerLineStatus"`

	// VoltageComplianceRate 馈线电压合格率
	VoltageComplianceRate float64 `json:"voltageComplianceRate"`
}

// RadioAreaInfo 台区状态数据展示
type RadioAreaInfo struct {
	// RadioAreaMrid 台区Mrid
	RadioAreaMrid string `json:"radioAreaMrid"`

	// RadioAreaName 台区名
	RadioAreaName string `json:"radioAreaName"`

	// StationMrid 变电站mrid
	StationMrid string `json:"stationMrid"`

	// StationName 变电站名
	StationName string `json:"stationName"`

	// FeederMrid 馈线mrid
	FeederMrid string `json:"feederMrid"`

	// GraphId 图形id
	GraphId string `json:"graphId"`

	// FeederName 馈线名
	FeederName string `json:"feederName"`

	// RadioAreaStatus 台区状态
	RadioAreaStatus string `json:"radioAreaStatus"`

	// RadioAreaOffTime 停电时间
	RadioAreaOffTime int64 `json:"radioAreaOffTime"`
}

// PowerLineInfo 馈线状态数据展示
type PowerLineInfo struct {
	// StationMrid 变电站mrid
	StationMrid *string `json:"stationMrid" gorm:"column:station_mrid"`

	// StationName 变电站名
	StationName *string `json:"stationName" gorm:"column:station_name"`

	// FeederMrid 馈线mrid
	FeederMrid *string `json:"feederMrid" gorm:"column:feeder_mrid"`

	// FeederName 馈线名
	FeederName *string `json:"feederName" gorm:"column:feeder_name"`

	// FeederStatus 馈线状态
	FeederStatus *string `json:"feederStatus" gorm:"column:feeder_status"`

	// SubregionName 供区名
	SubregionName *string `json:"subregionName" gorm:"column:subregion_name"`

	// SubregionMrid 供区mrid
	SubregionMrid *string `json:"subregionMrid" gorm:"column:subregion_mrid"`

	// GraphId 图形id
	GraphId *string `json:"graphId" gorm:"column:graph_id"`

	// Time 时间
	Time *int64 `json:"time" gorm:"column:time"`
}

// OffPowerUserInfo 停电用户详情数据展示
type OffPowerUserInfo struct {
	// ElectricityUserMrid 用户mrid
	ElectricityUserMrid string `json:"electricityUserMrid"`

	// ElectricityUserName 用户名
	ElectricityUserName string `json:"electricityUserName"`

	// FeederMrid 馈线mrid
	FeederMrid string `json:"feederMrid"`

	// FeederName 馈线名
	FeederName string `json:"feederName"`

	// RadioAreaMrid 台区mrid
	RadioAreaMrid string `json:"radioAreaMrid"`

	// RadioAreaName 台区名
	RadioAreaName string `json:"radioAreaName"`

	// Time 停电时间
	Time string `json:"time"`

	// OffPowerDuration 停电时长
	OffPowerDuration float64 `json:"offPowerDuration"`

	// Grade 用户类型
	Grade string `json:"grade"`
}

// UnQualifiedInfo 不合格馈线状态数据展示
type UnQualifiedInfo struct {
	// FeederMrid 馈线mrid
	FeederMrid *string `json:"feederMrid" gorm:"column:feeder_mrid"`

	// FeederName 馈线名
	FeederName *string `json:"feederName" gorm:"column:feeder_name"`

	// StationMrid 变电站mrid
	StationMrid *string `json:"stationMrid" gorm:"column:station_mrid"`

	// StationName 变电站名
	StationName *string `json:"stationName" gorm:"column:station_name"`

	// RadioAreaMrid 台区mrid
	RadioAreaMrid *string `json:"radioAreaMrid" gorm:"column:radio_area_mrid"`

	// RadioAreaName 台区名
	RadioAreaName *string `json:"radioAreaName" gorm:"column:radio_area_name"`

	// EquipmentMrid 设备mrid
	EquipmentMrid *string `json:"equipmentMrid" gorm:"column:equipment_mrid"`

	// EquipmentName 设备名
	EquipmentName *string `json:"equipmentName" gorm:"column:equipment_name"`

	// Voltage 电压
	Voltage *float64 `json:"voltage" gorm:"column:voltage"`

	// Time 时间
	Time *int64 `json:"time" gorm:"column:time"`
}

// QualifiedInfoVO 合格率以及详情数据VO对象
type QualifiedInfoVO struct {
	// VoltageQualifiedRate 电压合格率
	VoltageQualifiedRate float64 `json:"voltageQualifiedRate"`

	// Total 总数
	Total int `json:"total"`

	// UnqualifiedNum 不合格数
	UnqualifiedNum int `json:"unqualifiedNum"`

	// UnQualifiedInfoList 不合格详情
	UnQualifiedInfoList []*UnQualifiedInfo `json:"unQualifiedInfoList"`
}
