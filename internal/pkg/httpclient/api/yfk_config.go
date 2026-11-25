package api

// BaseEquipmentTypeDto 基础设备类型DTO
type BaseEquipmentTypeDto struct {
	// 唯一标识
	Id int `json:"id"`
	// 名称
	Name string `json:"name"`
	// 别名
	AliasName string `json:"aliasName"`
	// 描述
	Description string `json:"description"`
	// 路径名
	PathName string `json:"pathName"`
	// 路径别名
	PathAliasName string `json:"pathAliasName"`
	// 设备扩展属性模型
	AttributeModel string `json:"attributeModel"`
	// 同源类型编号
	PsrtypeId string `json:"psrtypeId"`
	// 所属设备大类
	EquipmentClass int `json:"equipmentClass"`
	// 遥信点
	ObjectModelDigital []*ModelXML `json:"objectModelDigital"`
	// 遥测点
	ObjectModelAnalog []*ModelXML `json:"objectModelAnalog"`
	// 逻辑点
	ObjectModelCalculate []*ModelXML `json:"objectModelCalculate"`
	// 遥控点
	ObjectModelControl []*ModelXML `json:"objectModelControl"`
	// 统计点
	ObjectModelStatics []*ModelXML `json:"objectModelStatics"`
}

// ModelXML 模型XML
type ModelXML struct {
	// 名称
	Name string `json:"name"`
	// 描述
	Desc string `json:"desc"`
	// 单位
	Unit string `json:"unit"`
	// 符号
	Symbol string `json:"symbol"`
	// 测量类型
	MeasType int `json:"measType"`
	// 是否显示
	Display *bool `json:"display"`
	// Mrid
	Mrid string `json:"mrid"`
}

// BaseEquipmentSmalltypeDto 基础设备小类DTO
type BaseEquipmentSmalltypeDto struct {
	ObjectModelLedger []*ModelXML `json:"objectModelLedger"`
}

// BindSecondFeederDTO 绑定二次设备馈线DTO
type BindSecondFeederDTO struct {
	// 馈线MRID列表
	FeederMrids []string `json:"feederMrids"`
}

// BindSecondEquipment 已绑定二次设备的设备信息
type BindSecondEquipment struct {
	// 设备mrid
	Mrid string `json:"mrid"`
	// 设备名称
	Name string `json:"name"`
	// 设备类型
	EquipmentType int `json:"equipmentType"`
	// 设备小类
	EquipmentSmalltype int `json:"equipmentSmalltype"`
	// 所属二次设备
	SecondEquipmentMrid string `json:"secondEquipmentMrid"`
	// 继承自 XmlTypeDto 的字段（遥信点、遥测点、逻辑点、遥控点、统计点）
	ObjectModelDigital   []*ModelXML `json:"objectModelDigital"`
	ObjectModelAnalog    []*ModelXML `json:"objectModelAnalog"`
	ObjectModelCalculate []*ModelXML `json:"objectModelCalculate"`
	ObjectModelControl   []*ModelXML `json:"objectModelControl"`
	ObjectModelStatics   []*ModelXML `json:"objectModelStatics"`
}

// PowerTransformerDTO 变压器DTO
type PowerTransformerDTO struct {
	// 变压器ID
	PowerTransformerId string `json:"powerTransformerId"`
	// 变压器名称
	PowerTransformerName string `json:"powerTransformerName"`
	// 台区MRID
	RadioAreaMrid string `json:"radioAreaMrid"`
}

// SpecificPowerTransformer 特定变压器信息
type SpecificPowerTransformer struct {
	PowerTransformerId   string `json:"powerTransformerId"`
	PowerTransformerName string `json:"powerTransformerName"`
	RadioAreaMrid        string `json:"radioAreaMrid"`
}

// ElectricityUserGroupDTO 电力用户组DTO
type ElectricityUserGroupDTO struct {
	// 用户id
	Mrid string `json:"mrid"`
	// 用户名称
	Name string `json:"name"`
	// 用户描述
	PowerAddress string `json:"powerAddress"`
	// 电能表条形码
	Box string `json:"box"`
	// 用户等级
	Grade int `json:"grade"`
	// 用户类型
	Type int `json:"type"`
	// 用户类型名称
	TypeName string `json:"typeName"`
	// 纯能源台区标识
	PureEnergy string `json:"pureEnergy"`
	// 用户上级设备
	PsrId string `json:"psrId"`
	// 用户上级设备名
	PsrName string `json:"psrName"`
	// 用户上级设备类型
	PsrType int `json:"psrType"`
}

// Setting 系统配置对象
type Setting struct {
	// 编码
	Code string `json:"code"`
	// 名称
	Name string `json:"name"`
	// 值
	Value string `json:"value"`
	// 分组
	Groups string `json:"groups"`
	// 扩展
	Extend string `json:"extend"`
	// 排序
	Sort int `json:"sort"`
}

// BreakerInfoVO 断路器信息VO
type BreakerInfoVO struct {
	// 设备ID
	Mrid string `json:"mrid"`
	// 设备名称
	PointName string `json:"pointName"`
	// 上级单元mrid
	ParentMrid string `json:"parentMrid"`
	// 设备类型名称
	ShapeName string `json:"shapeName"`
	// 电压等级
	Voltage string `json:"voltage"`
}

// ImportEquipmentDto 设备导入请求
// @Description 设备导入请求参数
type ImportEquipmentDto struct {
	// 图形id
	// @Description 图形ID
	GraphId string `json:"graphId" example:"1889974239409283073"`
	// 子区域id
	// @Description 子区域ID
	SubregionId string `json:"subregionId" example:"123456"`
	// 设备数据
	// @Description 设备数据映射（key为设备ID，value为设备属性）
	EquipmentMap map[string]map[string]string `json:"equipmentMap"`
}

// HistoryYcVo 历史遥测数据VO
type HistoryYcVo struct {
	// Mrid 设备ID（Java返回数组时，通过此字段标识所属设备）
	Mrid string `json:"mrid"`
	// Total 总记录数
	Total int `json:"total"`
	// Data 数据列表
	Data []HistoryRecordData `json:"data"`
}

// HistoryRecordVo 历史记录VO（与 HistoryYcVo 等价，用于兼容不同包命名）
type HistoryRecordVo struct {
	Mrid  string               `json:"mrid"`
	Total int                  `json:"total"`
	Data  []*HistoryRecordData `json:"data"`
}

// HistoryRecordData 历史记录数据
type HistoryRecordData struct {
	// Mrid 设备ID
	Mrid string `json:"mrid"`
	// Time 时间戳（Unix时间戳，秒）
	Time int64 `json:"time"`
	// TimeStr 时间字符串
	TimeStr string `json:"timeStr"`
	// Value 值
	Value float64 `json:"value"`
}

// RadioAreaDTO 台区查询参数
type RadioAreaDTO struct {
	FeederMrid string   `json:"feederMrid"`
	Types      []string `json:"types"`
}

// RadioAreaAndTransformerVO 台区与变压器关系
type RadioAreaAndTransformerVO struct {
	RadioAreaMrid  string   `json:"radioAreaMrid"`
	TransformerIds []string `json:"transformerIds"`
}

// EquipmentRatedCurrent 设备额定电流信息
type EquipmentRatedCurrent struct {
	EquipmentMrid    string `json:"equipmentMrid"`
	EquipmentName    string `json:"equipmentName"`
	RatedCurrent     string `json:"ratedCurrent"`
	RatedCurrentUnit string `json:"ratedCurrentUnit"`
	RatedVoltage     string `json:"ratedVoltage"`
	RatedVoltageUnit string `json:"ratedVoltageUnit"`
}

// RangeDataVO 调节范围数据VO
// 作用：定义从 yfk-dataquery-service 获取的台区调节能力数据结构
type RangeDataVO struct {
	// RadioAreaMrid 台区ID
	RadioAreaMrid string `json:"radioAreaMrid"`
	// SumUp 总上调能力
	SumUp float64 `json:"sumUp"`
	// SumDown 总下调能力
	SumDown float64 `json:"sumDown"`
	// PhotovoltaicUp 光伏上调能力
	PhotovoltaicUp float64 `json:"photovoltaicUp"`
	// PhotovoltaicDown 光伏下调能力
	PhotovoltaicDown float64 `json:"photovoltaicDown"`
	// Photovoltaic 光伏当前发电功率（kW）
	Photovoltaic float64 `json:"photovoltaic"`
	// PhotovoltaicRated 光伏额定容量（kW）
	PhotovoltaicRated float64 `json:"photovoltaicRated"`
	// StorageUp 储能上调能力
	StorageUp float64 `json:"storageUp"`
	// StorageDown 储能下调能力
	StorageDown float64 `json:"storageDown"`
	// ChargingUp 充电桩上调能力
	ChargingUp float64 `json:"chargingUp"`
	// ChargingDown 充电桩下调能力
	ChargingDown float64 `json:"chargingDown"`
	// DieselUp 油机上调能力
	DieselUp float64 `json:"dieselUp"`
	// DieselDown 油机下调能力
	DieselDown float64 `json:"dieselDown"`
	// Diesel 油机当前出力（kW）
	Diesel float64 `json:"diesel"`
	// DieselRated 油机额定容量（kW）
	DieselRated float64 `json:"dieselRated"`
	// BiogasUp 沼气上调能力
	BiogasUp float64 `json:"biogasUp"`
	// BiogasDown 沼气下调能力
	BiogasDown float64 `json:"biogasDown"`
	// LoadUp 可控负荷上调能力
	LoadUp float64 `json:"loadUp"`
	// LoadDown 可控负荷下调能力
	LoadDown float64 `json:"loadDown"`
}

// YcPageVo 遥测数据响应结构
// 作用：表示单个遥测点的实时数据
// 必要性：与 Java YcPageVo 字段对应
type YcPageVo struct {
	Mrid          string `json:"mrid"`          // 点唯一标识
	Name          string `json:"name"`          // 点名称
	StationMrid   string `json:"stationMrid"`   // 所属厂站
	BayMrid       string `json:"bayMrid"`       // 所属间隔
	EquipmentMrid string `json:"equipmentMrid"` // 关联设备
	Type          int    `json:"type"`          // 量测类型
	Unit          string `json:"unit"`          // 单位
	DtValue       string `json:"dtValue"`       // 实时值
	DtQuality     string `json:"dtQuality"`     // 质量码
	UpdateTime    string `json:"updateTime"`    // 更新时间
	// ... 其他字段根据实际需求添加
}

// DeviceDTO 设备信息DTO（对应Java的DeviceDTO）
type DeviceDTO struct {
	RatedVoltage  *float32 `json:"ratedVoltage"`  // 额定电压
	RatedCurrent  *float32 `json:"ratedCurrent"`  // 额定电流
	RatedPower    *float32 `json:"ratedPower"`    // 额定功率
	Voltage       *float32 `json:"voltage"`       // 当前电压
	Current       *float32 `json:"current"`       // 当前电流
	Cos           *float32 `json:"cos"`           // 功率因数
	LoadRate      *float32 `json:"loadRate"`      // 负载率
	ActivePower   *float32 `json:"activePower"`   // 当前有功功率
	ReactivePower *float32 `json:"reactivePower"` // 当前无功功率
	DiffValue     *float32 `json:"diffValue"`     // 电压差值
	DiffCurrent   *float32 `json:"diffCurrent"`   // 电流差值
}

// DevicesObjectDTO 设备对象查询DTO
type DevicesObjectDTO struct {
	Mrid         string   `json:"mrid"`         // 设备ID
	Digitals     []string `json:"digitals"`     // 遥信点的属性名列表
	Analogs      []string `json:"analogs"`      // 遥测点的属性名列表
	Controls     []string `json:"controls"`     // 遥控点的属性名列表
	SetPoints    []string `json:"setPoints"`    // 定值点的属性名列表
	Statics      []string `json:"statics"`      // 静态点的属性名列表
	Calculations []string `json:"calculations"` // 计算点的属性名列表
	Ledger       []string `json:"ledger"`       // 台账点的属性名列表
}

// ObjectDataDTO 对象数据DTO
type ObjectDataDTO struct {
	Type string              `json:"type"` // 对象类型
	Data []*DevicesObjectDTO `json:"data"` // 模型信息
}

// DeviceObject 设备对象
type DeviceObject struct {
	Mrid         string              `json:"mrid"`         // 设备ID
	Digitals     []DeviceObjectPoint `json:"digitals"`     // 遥信点列表
	Analogs      []DeviceObjectPoint `json:"analogs"`      // 遥测点列表
	Controls     []DeviceObjectPoint `json:"controls"`     // 遥控点列表
	SetPoints    []DeviceObjectPoint `json:"setPoints"`    // 定值点列表
	Statics      []DeviceObjectPoint `json:"statics"`      // 静态点列表
	Calculations []DeviceObjectPoint `json:"calculations"` // 计算点列表
	Ledger       []Ledger            `json:"ledger"`       // 台账列表
}

// DeviceObjectPoint 设备对象点
type DeviceObjectPoint struct {
	Mrid     string  `json:"mrid"`     // 点唯一标识
	AttrName string  `json:"attrName"` // 属性名
	Desc     string  `json:"desc"`     // 描述
	Value    float64 `json:"value"`    // 值
	Quality  int64   `json:"quality"`  // 质量
	Enabled  int64   `json:"enabled"`  // 是否启用
}

// Ledger 台账信息
type Ledger struct {
	ModelIndex int    `json:"modelIndex"`
	Name       string `json:"name"`
	Desc       string `json:"desc"`
	Value      string `json:"value"`
}

// GetListByTypesDTO 按类型查询设备列表DTO
type GetListByTypesDTO struct {
	StationMrid   string   `json:"stationMrid"`
	FeederMrid    string   `json:"feederMrid"`
	RadioAreaMrid string   `json:"radioAreaMrid"`
	Types         []string `json:"types"`
}

// BaseEquipment 基础设备信息
type BaseEquipment struct {
	Mrid               string `json:"mrid"`
	Name               string `json:"name"`
	EquipmentType      int64  `json:"equipmentType"`
	EquipmentSmallType int64  `json:"equipmentSmallType"`
	StationMrid        string `json:"stationMrid"`
	FeederMrid         string `json:"feederMrid"`
	RadioAreaMrid      string `json:"radioAreaMrid"`
}

// SwitchQueryVO 开关设备查询参数VO
type SwitchQueryVO struct {
	FeederMrid        string `json:"feederMrid"`
	FilterSecondEmpty bool   `json:"filterSecondEmpty"`
}

// SwitchEquipmentVO 开关设备信息VO
type SwitchEquipmentVO struct {
	Name             string  `json:"name"`
	UpperLimitU      float64 `json:"upperLimitU"`
	LowLimitU        float64 `json:"lowLimitU"`
	RatedVoltage     float64 `json:"ratedVoltage"`
	RatedVoltageUnit string  `json:"ratedVoltageUnit"`
	RatedCurrent     float64 `json:"ratedCurrent"`
	RatedCurrentUnit string  `json:"ratedCurrentUnit"`
	FirstMrid        string  `json:"firstMrid"`
	SecondMrid       string  `json:"secondMrid"`
	RadioAreaMrid    string  `json:"radioAreaMrid"`
	StationMrid      string  `json:"stationMrid"`
	SecondActive     bool    `json:"secondActive"`
	IsOutputSwitch   bool    `json:"isOutputSwitch"`
}

// StatisticsDataVO 统计数据VO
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
	// NormalLoadPac 塑壳采集-负荷功率
	NormalLoadPac float64 `json:"normalLoadPac"`
	// BiogasPac 沼气功率
	BiogasPac float64 `json:"biogasPac"`
	// TransformerPac 交换功率
	TransformerPac float64 `json:"transformerPac"`
	// UpValuePac 反送功率
	UpValuePac float64 `json:"upValuePac"`
}
