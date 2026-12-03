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
	SumUp *float64 `json:"sumUp"`

	// SumDown 总下调能力
	SumDown *float64 `json:"sumDown"`

	// PhotovoltaicUp 光伏上调能力
	PhotovoltaicUp *float64 `json:"photovoltaicUp"`

	// PhotovoltaicDown 光伏下调能力
	PhotovoltaicDown *float64 `json:"photovoltaicDown"`

	// Photovoltaic 光伏功率
	Photovoltaic *float64 `json:"photovoltaic"`

	// PhotovoltaicRated 光伏额定功率
	PhotovoltaicRated *float64 `json:"photovoltaicRated"`

	// StorageUp 储能上调能力
	StorageUp *float64 `json:"storageUp"`

	// StorageDown 储能下调能力
	StorageDown *float64 `json:"storageDown"`

	// Storage 储能功率
	Storage *float64 `json:"storage"`

	// StorageRated 储能额定功率
	StorageRated *float64 `json:"storageRated"`

	// Soc 储能SOC
	Soc *float64 `json:"soc"`

	// ChargingUp 充电桩上调能力
	ChargingUp *float64 `json:"chargingUp"`

	// ChargingDown 充电桩下调能力
	ChargingDown *float64 `json:"chargingDown"`

	// Charging 充电桩功率
	Charging *float64 `json:"charging"`

	// DieselUp 油机上调能力
	DieselUp *float64 `json:"dieselUp"`

	// DieselDown 油机下调能力
	DieselDown *float64 `json:"dieselDown"`

	// Diesel 油机功率
	Diesel *float64 `json:"diesel"`

	// DieselRated 油机额定容量
	DieselRated *float64 `json:"dieselRated"`

	// WindUp 风电上调能力
	WindUp *float64 `json:"windUp"`

	// WindDown 风电下调能力
	WindDown *float64 `json:"windDown"`

	// BiogasUp 沼气上调能力
	BiogasUp *float64 `json:"biogasUp"`

	// BiogasDown 沼气下调能力
	BiogasDown *float64 `json:"biogasDown"`

	// LoadUp 可控负荷上调能力
	LoadUp *float64 `json:"loadUp"`

	// LoadDown 可控负荷下调能力
	LoadDown *float64 `json:"loadDown"`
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
	Page int `json:"page" form:"page"`
	// Rows 每页记录数
	Rows int `json:"rows" form:"rows"`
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

// YxPageStatusQueryDTO 多态遥信分页查询请求参数
// 对应 Java: getDtYxPageStatus 的查询参数
type YxPageStatusQueryDTO struct {
	// Page 当前页
	Page int `json:"page" form:"page"`
	// Rows 每页记录数
	Rows int `json:"rows" form:"rows"`
	// Keyword 关键字(名称或mrid模糊查询)
	Keyword string `json:"keyword" form:"keyword"`
	// EquipmentMrid 关联设备
	EquipmentMrid string `json:"equipmentMrid" form:"equipmentMrid"`
	// SectionId 断面ID(研究态下需要)；当前 Go 侧未接入断面服务，仅保留参数占位
	SectionId string `json:"sectionId" form:"sectionId"`
	// Status 多态状态，取值 RealTimeState/FutureState/ResearchState，为空表示实时态
	Status string `json:"status" form:"status"`
}

// YxPageStatusVo 多态遥信分页查询结果对象
// 对应 Java: YxPageVo(包含实时值、质量码、术语、封锁、告警抑制)
type YxPageStatusVo struct {
	// Mrid 点ID
	Mrid string `json:"mrid"`
	// Name 点名
	Name string `json:"name"`
	// DtValue 实时值(研究态为断面值)
	DtValue string `json:"dtValue"`
	// DtQuality 实时质量码(研究态为断面质量码)
	DtQuality string `json:"dtQuality"`
	// GlossaryName 术语名称
	GlossaryName string `json:"glossaryName"`
	// Lock 是否遥信封锁
	Lock bool `json:"lock"`
	// Suppress 是否抑制告警
	Suppress bool `json:"suppress"`
	// Type 遥信类型
	Type int `json:"type"`
	// UpdateTime 更新时间。时间戳字符串格式
	UpdateTime string `json:"updateTime"`
}

// YcPageStatusQueryDTO 多态遥测分页查询请求参数
// 对应 Java: getDtYcPageStatus 的查询参数
type YcPageStatusQueryDTO struct {
	// Page 当前页
	Page int `json:"page" form:"page"`
	// Rows 每页记录数
	Rows int `json:"rows" form:"rows"`
	// Keyword 关键字(名称或mrid模糊查询)
	Keyword string `json:"keyword" form:"keyword"`
	// EquipmentMrid 关联设备
	EquipmentMrid string `json:"equipmentMrid" form:"equipmentMrid"`
	// SectionId 断面ID(研究态下需要)；当前 Go 侧未接入断面服务，仅保留参数占位
	SectionId string `json:"sectionId" form:"sectionId"`
	// Status 多态状态，取值 RealTimeState/FutureState/ResearchState，为空表示实时态
	Status string `json:"status" form:"status"`
}

// YcPageStatusVo 多态遥测分页查询结果对象
// 对应 Java: YcPageVo(包含实时值、质量码、单位、封锁)
type YcPageStatusVo struct {
	// Mrid 点ID
	Mrid string `json:"mrid"`
	// Name 点名
	Name string `json:"name"`
	// Type 遥测类型
	Type int `json:"type"`
	// Unit 单位
	Unit string `json:"unit"`
	// DtValue 实时值(研究态为断面值)
	DtValue string `json:"dtValue"`
	// DtQuality 实时质量码(研究态为断面质量码)
	DtQuality string `json:"dtQuality"`
	// UpdateTime 更新时间。时间戳字符串格式
	UpdateTime string `json:"updateTime"`
	// Lock 是否遥测封锁
	Lock bool `json:"lock"`
}

// YkPageStatusQueryDTO 多态遥控分页查询请求参数
// 对应 Java: getDtYkPageStatus 的查询参数
type YkPageStatusQueryDTO struct {
	// Page 当前页
	Page int `json:"page" form:"page"`
	// Rows 每页记录数
	Rows int `json:"rows" form:"rows"`
	// Keyword 关键字(名称或mrid模糊查询)
	Keyword string `json:"keyword" form:"keyword"`
	// EquipmentMrid 关联设备
	EquipmentMrid string `json:"equipmentMrid" form:"equipmentMrid"`
	// SectionId 断面ID(研究态下需要)；当前 Go 侧未接入断面服务，仅保留参数占位
	SectionId string `json:"sectionId" form:"sectionId"`
	// Status 多态状态，取值 RealTimeState/FutureState/ResearchState，为空表示实时态
	Status string `json:"status" form:"status"`
}

// YkPageStatusVo 多态遥控分页查询结果对象
// 对应 Java: YkPageVO(包含实时值、质量码、遥控闭锁)
type YkPageStatusVo struct {
	// Mrid 点ID
	Mrid string `json:"mrid"`
	// Name 点名
	Name string `json:"name"`
	// DtValue 实时值(研究态为断面值)
	DtValue string `json:"dtValue"`
	// DtQuality 实时质量码(研究态为断面质量码)
	DtQuality string `json:"dtQuality"`
	// UpdateTime 更新时间。时间戳字符串格式
	UpdateTime string `json:"updateTime"`
	// Lock 是否遥控闭锁
	Lock bool `json:"lock"`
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

// StatisticsPageVO 统计配置分页查询结果对象
type StatisticsPageVO struct {
	// Mrid 唯一id
	Mrid string `json:"mrid"`
	// Type 统计类型1：厂站个数，2设备个数 3:实时告警点个数,4:逻辑计算数字量点个数,5:遥信个数,6:历史告警个数,默认2
	Type int `json:"type"`
	// Subtype 主类型为3时:告警级别（0-5），可根据主类型扩展
	Subtype int `json:"subtype"`
	// RegionMrid 所属区域t_base_region(mrid)
	RegionMrid string `json:"regionMrid"`
	// SubregionMrid 子区域t_base_subregion(mrid)
	SubregionMrid string `json:"subregionMrid"`
	// StationMrid 所属厂站t_base_station (mrid)
	StationMrid string `json:"stationMrid"`
	// ProfessionType 业务类型t_base_profession_type(id)
	ProfessionType int `json:"professionType"`
	// EquipmentMrid 设备t_base_equipment(mrid)
	EquipmentMrid string `json:"equipmentMrid"`
	// Period 计算周期,单位为秒
	Period int `json:"period"`
	// Description 描述
	Description string `json:"description"`
	// Enable 是否启用
	Enable int `json:"enable"`
	// VoltageLevelMrid 母线电压t_base_voltage_level（mrid）
	VoltageLevelMrid string `json:"voltageLevelMrid"`
	// VoltageBaseMrid 基准电压t_base_voltage_base（mrid）
	VoltageBaseMrid string `json:"voltageBaseMrid"`
	// EquipmentType 设备小类t_base_equipment_type(id)
	EquipmentType int `json:"equipmentType"`
	// EquipmentClass 设备大类t_base_equipment_class(id)
	EquipmentClass int `json:"equipmentClass"`
	// Name 名称
	Name string `json:"name"`
	// AlarmCategory 告警分类(点类型_告警类型_量测类型)三种类型可以独立
	AlarmCategory string `json:"alarmCategory"`
	// HistroyPeriod 统计周期(1:月;2:年)
	HistroyPeriod int `json:"histroyPeriod"`
	// PointValue 点值,全部(null)、0、1或其他(2)
	PointValue string `json:"pointValue"`
	// MeasureType 量测类型,遥信个数使用
	MeasureType int `json:"measureType"`
	// BayMrid 间隔t_base_bay(mrid)
	BayMrid string `json:"bayMrid"`
	// SystemType 系统类型,1:SCADA配置;2:配网配置
	SystemType int `json:"systemType"`
	// FeederMrid 馈线t_base_feeder(mrid)
	FeederMrid string `json:"feederMrid"`
	// PowerAreaMrid 供电区t_base_power_area(mrid)
	PowerAreaMrid string `json:"powerAreaMrid"`
	// PowerGridMrid 供电网格t_base_power_grid(mrid)
	PowerGridMrid string `json:"powerGridMrid"`
	// PowerGridUnitMrid 供电网格单元t_base_power_grid_unit(mrid)
	PowerGridUnitMrid string `json:"powerGridUnitMrid"`
	// RadioAreaMrid 供电台区表t_base_radio_area(mrid)
	RadioAreaMrid string `json:"radioAreaMrid"`
	// ElectricityUserMrid 供电用户表t_base_electricity_user(mrid)
	ElectricityUserMrid string `json:"electricityUserMrid"`
	// EquipmentSmallType 设备小类表t_base_equipment_smalltype(mrid)
	EquipmentSmallType string `json:"equipmentSmallType"`
	// DtValue 实时值
	DtValue string `json:"dtValue"`
	// DtQuality 实时质量码
	DtQuality string `json:"dtQuality"`
}

// YcPageVO 遥测配置分页查询结果对象
type YcPageVO struct {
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

	// EquipmentMrid 关联设备
	EquipmentMrid string `json:"equipmentMrid"`

	// EquipmentPrefix 关联设备前缀
	EquipmentPrefix string `json:"equipmentPrefix"`

	// EquipmentName 所属设备名称
	EquipmentName string `json:"equipmentName"`

	// EquipmentDescription 所属设备描述
	EquipmentDescription string `json:"equipmentDescription"`

	// Type 遥测类型,默认为0
	Type int `json:"type"`

	// Unit 量程单位编号,默认为0
	Unit string `json:"unit"`

	// UnitText 单位
	UnitText string `json:"unitText"`

	// Modulus 工程值转换系数,默认为1
	Modulus float64 `json:"modulus"`

	// Offset 工程值偏移量,默认为0
	Offset int `json:"offset"`

	// AbsoluteFlag 绝对值标识;是否取绝对值,0表示不取,1表示取,默认0
	AbsoluteFlag int `json:"absoluteFlag"`

	// Accuracy 小数位数,默认为2
	Accuracy int `json:"accuracy"`

	// ManualFlag 人工置数标志,默认为1
	ManualFlag int `json:"manualFlag"`

	// ControlFlag 是否控制点标志,默认为0
	ControlFlag int `json:"controlFlag"`

	// MaxEnginerrunit 最大工程值
	MaxEnginerrunit float64 `json:"maxEnginerrunit"`

	// MinEngineerunit 最小工程值
	MinEngineerunit float64 `json:"minEngineerunit"`

	// DataSource 点值来源
	DataSource string `json:"dataSource"`

	// DacDband 模拟量死区
	DacDband float64 `json:"dacDband"`

	// SavePeriod 存盘间隔,间隔为0,表示不存盘,单位为分钟,默认0
	SavePeriod int `json:"savePeriod"`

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

	// UpdateTime 更新时间。时间戳字符串格式
	UpdateTime string `json:"updateTime"`
}

// DtYmVO 遥脉数据分页查询结果对象
type DtYmVO struct {
	// NameEn 属性标识（从mrid最后一个冒号后提取）
	NameEn string `json:"nameEn"`

	// NameCn 属性名称
	NameCn string `json:"nameCn"`

	// LatestValue 最新值（从Redis获取）
	LatestValue string `json:"latestValue"`

	// UpdateTime 更新时间（从Redis获取）
	UpdateTime string `json:"updateTime"`

	// Units 单位中文名称（从遥测类型表获取）
	Units string `json:"units"`

	// Unit 单位数值（从遥测类型表获取）
	Unit int `json:"unit"`

	// UnitText 单位
	UnitText string `json:"unitText"`

	// Type 类型
	Type int `json:"type"`

	// Mrid 点的id
	Mrid string `json:"mrid"`

	// DtQuality 实时质量码（从Redis获取）
	DtQuality string `json:"dtQuality"`
}

// ScDtYxPageVO 数采遥信实际上送值配置分页查询结果对象
type ScDtYxPageVO struct {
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

	// DtValue 实时值
	DtValue int `json:"dtValue"`

	// DtQuality 实时质量码
	DtQuality int `json:"dtQuality"`

	// UpdateTime 更新时间。时间戳字符串格式
	UpdateTime string `json:"updateTime"`

	// PointNo 点序号
	PointNo string `json:"pointNo"`
}
type FiveValueDateDTO struct {
	EquipmentMrid string `json:"equipmentMrid" form:"equipmentMrid"` //设备ID
	Type          string `json:"type" form:"type"`                   //类型YX、YC、YK、SET、DD
	Keyword       string `json:"keyword" form:"keyword"`             //关键字
	Page          *int64 `json:"page" form:"page"`                   //页码
	Rows          *int64 `json:"rows" form:"rows"`                   //每页行数
}
type FiveValueDate struct {
	Mrid     string `json:"mrid"`     //点值
	Name     string `json:"name"`     //点名称
	Value    string `json:"value"`    //最新上报数据
	LastTime string `json:"lastTime"` //最新上报时间
	Quality  string `json:"quality"`  //质量码
	Type     string `json:"type"`     //量测类型
}
