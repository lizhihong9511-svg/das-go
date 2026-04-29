package dataquery_api

import "git.utapp.cn/das-go/internal/das-config-server/enums/equipment_type_enum"

// StatisticsDataVO 聚合数据：发电功率、负荷功率...
type StatisticsDataVO struct {
	// GenPac 发电功率
	GenPac float64 `json:"genPac"`

	// PhotovoltaicPac 光伏功率
	PhotovoltaicPac float64 `json:"photovoltaicPac"`

	// WindPac 风电功率
	WindPac float64 `json:"windPac"`

	// StoragePac 储能功率
	StoragePac float64 `json:"storagePac"`

	// ChargingPac 充电桩功率
	ChargingPac float64 `json:"chargingPac"`

	// LoadPac 负荷功率
	LoadPac float64 `json:"loadPac"`

	// NormalLoadPac 塑壳采集-负荷功率: 总负荷减去塑壳
	NormalLoadPac float64 `json:"normalLoadPac"`

	// BiogasPac 沼气功率
	BiogasPac float64 `json:"biogasPac"`

	// TransformerPac 交换功率
	TransformerPac float64 `json:"transformerPac"`

	// UpValuePac 反送功率(交换功率<0)
	UpValuePac float64 `json:"upValuePac"`
}

// RangeDataVO 可调范围数据：光储充
type RangeDataVO struct {
	// RadioAreaMrid 台区id
	RadioAreaMrid string `json:"radioAreaMrid"`

	// SumUp 总上调能力
	SumUp float64 `json:"sumUp"`

	// SumDown 总下调能力
	SumDown float64 `json:"sumDown"`

	// PhotovoltaicUp 光伏上调能力
	PhotovoltaicUp float64 `json:"photovoltaicUp"`

	// PhotovoltaicDown 光伏下调能力
	PhotovoltaicDown float64 `json:"photovoltaicDown"`

	// Photovoltaic 光伏功率
	Photovoltaic float64 `json:"photovoltaic"`

	// PhotovoltaicRated 光伏额定功率
	PhotovoltaicRated float64 `json:"photovoltaicRated"`

	// StorageUp 储能上调能力
	StorageUp float64 `json:"storageUp"`

	// StorageDown 储能下调能力
	StorageDown float64 `json:"storageDown"`

	// Storage 储能功率
	Storage float64 `json:"storage"`

	// StorageRated 储能额定功率
	StorageRated float64 `json:"storageRated"`

	// Soc 储能SOC
	Soc float64 `json:"soc"`

	// ChargingUp 充电桩上调能力
	ChargingUp float64 `json:"chargingUp"`

	// ChargingDown 充电桩下调能力
	ChargingDown float64 `json:"chargingDown"`

	// Charging 充电桩功率
	Charging float64 `json:"charging"`

	// WindUp 风电上调能力
	WindUp float64 `json:"windUp"`

	// WindDown 风电下调能力
	WindDown float64 `json:"windDown"`

	// BiogasUp 沼气上调能力
	BiogasUp float64 `json:"biogasUp"`

	// BiogasDown 沼气下调能力
	BiogasDown float64 `json:"biogasDown"`

	// LoadUp 可控负荷上调能力
	LoadUp float64 `json:"loadUp"`

	// LoadDown 可控负荷下调能力
	LoadDown float64 `json:"loadDown"`
}

// RadioAreaAndTransformerVO 台区与变压器关系
type RadioAreaAndTransformerVO struct {
	// RadioAreaMrid 台区id
	RadioAreaMrid string `json:"radioAreaMrid"`

	// TransformerIds 配变，变压器id
	TransformerIds []string `json:"transformerIds"`
}

// RadioAreaDTO 台区查询参数
type RadioAreaDTO struct {
	// FeederMrid 馈线id
	FeederMrid string `json:"feederMrid"`

	// Types 类型：PHOTOVOLTAIC(光伏)STORAGE(储能)
	Types []equipment_type_enum.EquipmentTypeEnum `json:"types"`
}

// RealTimeData 实时数据响应结构
type RealTimeData struct {
	Code  string        `json:"code"`
	Total int           `json:"total"`
	Data  []interface{} `json:"data"`
}

// YxPageQueryDTO 遥信分页查询请求参数
type YxPageQueryDTO struct {
	// Page 当前页
	Page int `json:"page" form:"page" binding:"required"`
	// Rows 每页记录数
	Rows int `json:"rows" form:"rows" binding:"required"`
	// StationMrid 所属厂站号
	StationMrid string `json:"stationMrid" form:"stationMrid"`
	// BayMrids 间隔(多个用逗号分隔)
	BayMrids string `json:"bayMrids" form:"bayMrids"`
	// EquipmentMrids 关联设备(多个用逗号分隔)
	EquipmentMrids string `json:"equipmentMrids" form:"equipmentMrids"`
	// Types 量测类型(多个用逗号分隔)
	Types string `json:"types" form:"types"`
	// Keyword 关键字(名称或前缀模糊查询)
	Keyword string `json:"keyword" form:"keyword"`
	// SourceType 0:采集;1:非采集
	SourceType int `json:"sourceType" form:"sourceType"`
}

// YxPageVo 遥信配置分页查询结果对象
type YxPageVo struct {
	// Mrid 点ID
	Mrid string `json:"mrid"`
	// Prefix 前缀
	Prefix string `json:"prefix"`
	// Name 点名
	Name string `json:"name"`
	// Description 点描述
	Description string `json:"description"`
	// StationMrid 所属厂站号
	StationMrid string `json:"stationMrid"`
	// StationName 所属厂站名称
	StationName string `json:"stationName"`
	// StationDescription 所属厂站描述
	StationDescription string `json:"stationDescription"`
	// EquipmentMrid 所属设备
	EquipmentMrid string `json:"equipmentMrid"`
	// EquipmentPrefix 关联设备前缀
	EquipmentPrefix string `json:"equipmentPrefix"`
	// EquipmentName 所属设备名称
	EquipmentName string `json:"equipmentName"`
	// EquipmentDescription 所属设备描述
	EquipmentDescription string `json:"equipmentDescription"`
	// Type 遥信类型,默认1
	Type int `json:"type"`
	// ManualFlag 人工置入标志,0表示不可置数,1表示可置数,默认1
	ManualFlag int `json:"manualFlag"`
	// ComplementFlag 是否取反,0表示不取反,1表示取反,默认0
	ComplementFlag int `json:"complementFlag"`
	// TwoBitsFlag 双位遥信标志,0表示单遥信,1表示双位遥信,默认0
	TwoBitsFlag int `json:"twoBitsFlag"`
	// ControlFlag 遥控标志,0表示不可控,1表示可控,默认1
	ControlFlag int `json:"controlFlag"`
	// NormalValue 初始化/正常状态值,默认0
	NormalValue int `json:"normalValue"`
	// Glossary 术语关系配置
	Glossary string `json:"glossary"`
	// SoeRecordFlag 是否记录SOE:0-不记录；1-记录；默认1
	SoeRecordFlag int `json:"soeRecordFlag"`
	// DataSource 数据来源
	DataSource string `json:"dataSource"`
	// StatisticsFlag 日统计存储标志
	StatisticsFlag int `json:"statisticsFlag"`
	// Extend 扩展
	Extend string `json:"extend"`
	// BayName 所属间隔名称
	BayName string `json:"bayName"`
	// BayDescription 所属间隔描述
	BayDescription string `json:"bayDescription"`
	// DtValue 实时值
	DtValue string `json:"dtValue"`
	// DtQuality 实时质量码
	DtQuality string `json:"dtQuality"`
	// GlossaryName 术语名称
	GlossaryName string `json:"glossaryName"`
	// SourceType 0:采集;1:非采集
	SourceType string `json:"sourceType"`
	// UpdateTime 更新时间。时间戳字符串格式
	UpdateTime string `json:"updateTime"`
}
type CalcPageVO struct {
	Mrid                 string `json:"mrid"`
	Name                 string `json:"name"`
	Description          string `json:"description"`
	Expr                 string `json:"expr"`
	MridType             int    `json:"mridType"`
	EvalType             int    `json:"evalType"`
	Type                 int    `json:"type"`
	Period               int    `json:"period"`
	StationMrid          string `json:"stationMrid"`
	StationName          string `json:"stationName"`
	EquipmentMrid        string `json:"equipmentMrid"`
	EquipmentPrefix      string `json:"equipmentPrefix"`
	EquipmentName        string `json:"equipmentName"`
	EquipmentDescription string `json:"equipmentDescription"`
	EnableFlag           bool   `json:"enableFlag"`
	BayName              string `json:"bayName"`
	BayDescription       string `json:"bayDescription"`
	DtValue              string `json:"dtValue"`
	DtQuality            string `json:"dtQuality"`
}
