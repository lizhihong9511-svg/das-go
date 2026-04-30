package api

// BaseEquipmentTypeDto 基础设备类型DTO
type BaseEquipmentTypeDto struct {
	Id                   int         `json:"id"`
	Name                 string      `json:"name"`
	AliasName            string      `json:"aliasName"`
	Description          string      `json:"description"`
	PathName             string      `json:"pathName"`
	PathAliasName        string      `json:"pathAliasName"`
	AttributeModel       string      `json:"attributeModel"`
	PsrtypeId            string      `json:"psrtypeId"`
	EquipmentClass       int         `json:"equipmentClass"`
	ObjectModelDigital   []*ModelXML `json:"objectModelDigital"`
	ObjectModelAnalog    []*ModelXML `json:"objectModelAnalog"`
	ObjectModelCalculate []*ModelXML `json:"objectModelCalculate"`
	ObjectModelControl   []*ModelXML `json:"objectModelControl"`
	ObjectModelStatics   []*ModelXML `json:"objectModelStatics"`
}

// ModelXML 模型XML
type ModelXML struct {
	Name     string `json:"name"`
	Desc     string `json:"desc"`
	Unit     string `json:"unit"`
	Symbol   string `json:"symbol"`
	MeasType int    `json:"measType"`
	Display  *bool  `json:"display"`
}

// BindSecondFeederDTO 绑定二次设备馈线DTO
type BindSecondFeederDTO struct {
	FeederMrids []string `json:"feederMrids"`
}

// BindSecondEquipment 已绑定二次设备的设备信息
type BindSecondEquipment struct {
	Mrid                 string      `json:"mrid"`
	Name                 string      `json:"name"`
	EquipmentType        int         `json:"equipmentType"`
	EquipmentSmalltype   int         `json:"equipmentSmalltype"`
	SecondEquipmentMrid  string      `json:"secondEquipmentMrid"`
	ObjectModelDigital   []*ModelXML `json:"objectModelDigital"`
	ObjectModelAnalog    []*ModelXML `json:"objectModelAnalog"`
	ObjectModelCalculate []*ModelXML `json:"objectModelCalculate"`
	ObjectModelControl   []*ModelXML `json:"objectModelControl"`
	ObjectModelStatics   []*ModelXML `json:"objectModelStatics"`
}

// PowerTransformerDTO 变压器DTO
type PowerTransformerDTO struct {
	PowerTransformerId   string `json:"powerTransformerId"`
	PowerTransformerName string `json:"powerTransformerName"`
	RadioAreaMrid        string `json:"radioAreaMrid"`
}

// ElectricityUserGroupDTO 电力用户组DTO
type ElectricityUserGroupDTO struct {
	Mrid         string `json:"mrid"`
	Name         string `json:"name"`
	PowerAddress string `json:"powerAddress"`
	Box          string `json:"box"`
	Grade        int    `json:"grade"`
	Type         int    `json:"type"`
	TypeName     string `json:"typeName"`
	PureEnergy   string `json:"pureEnergy"`
	PsrId        string `json:"psrId"`
	PsrName      string `json:"psrName"`
	PsrType      int    `json:"psrType"`
}

// Setting 系统配置对象
type Setting struct {
	Code   string `json:"code"`
	Name   string `json:"name"`
	Value  string `json:"value"`
	Groups string `json:"groups"`
	Extend string `json:"extend"`
	Sort   int    `json:"sort"`
}

// NewEnergyInfoConfigs 新能源信息配置
type NewEnergyInfoConfigs struct {
	Mrid         string  `json:"mrid"`
	Name         string  `json:"name"`
	Type         int     `json:"type"`
	TypeName     string  `json:"typeName"`
	PowerAddress string  `json:"powerAddress"`
	RatedPower   float64 `json:"ratedPower"`
	RatedVoltage float64 `json:"ratedVoltage"`
	RatedCurrent float64 `json:"ratedCurrent"`
}

// YcPageVo 遥测数据响应结构
type YcPageVo struct {
	Mrid          string `json:"mrid"`
	Name          string `json:"name"`
	StationMrid   string `json:"stationMrid"`
	BayMrid       string `json:"bayMrid"`
	EquipmentMrid string `json:"equipmentMrid"`
	Type          int    `json:"type"`
	Unit          string `json:"unit"`
	DtValue       string `json:"dtValue"`
	DtQuality     string `json:"dtQuality"`
	UpdateTime    string `json:"updateTime"`
}

// DeviceObject 设备对象（用于GetDeviceById响应解析）
type DeviceObject struct {
	Mrid         string               `json:"mrid"`
	Analogs      []DeviceObjectPoint  `json:"analogs"`
	Calculations []DeviceObjectPoint  `json:"calculations"`
	Digitals     []DeviceObjectPoint  `json:"digitals"`
	Ledger       []DeviceObjectLedger `json:"ledger"`
	Statics      []DeviceObjectPoint  `json:"statics"`
}

// DeviceObjectPoint 设备对象点
type DeviceObjectPoint struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// DeviceObjectLedger 设备台账
type DeviceObjectLedger struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// BaseFeeder 基础馈线信息（对应Java的BaseFeeder）
type BaseFeeder struct {
	Mrid                      string `json:"mrid"`
	Name                      string `json:"name"`
	StationMrid               string `json:"stationMrid"`
	SubregionMrid             string `json:"subregionMrid"`
	MonitorGraph              string `json:"monitorGraph"`
	ActiveBalanceGraph        string `json:"activeBalanceGraph"`
	ReactivePowerControlGraph string `json:"reactivePowerControlGraph"`
}

// LineInfo 线路信息（对应Java的LineInfo）
type LineInfo struct {
	Mrid                      string `json:"mrid"`
	Name                      string `json:"name"`
	StationMrid               string `json:"stationMrid"`
	SubregionMrid             string `json:"subregionMrid"`
	MonitorGraph              string `json:"monitorGraph"`
	ActiveBalanceGraph        string `json:"activeBalanceGraph"`
	ReactivePowerControlGraph string `json:"reactivePowerControlGraph"`
}

// StatisticsDataVO 统计数据VO（对应Java的StatisticsDataVO）
type StatisticsDataVO struct {
	TransformerPac  float64 `json:"transformerPac"`
	StoragePac      float64 `json:"storagePac"`
	PhotovoltaicPac float64 `json:"photovoltaicPac"`
	LoadPac         float64 `json:"loadPac"`
}

// Equipment 设备信息（对应Java的Equipment）
type Equipment struct {
	Mrid          string `json:"mrid"`
	Name          string `json:"name"`
	RadioAreaMrid string `json:"radioAreaMrid"`
	EquipmentType int    `json:"equipmentType"`
}

// BaseRadioArea 基础台区信息（对应Java的BaseRadioArea）
type BaseRadioArea struct {
	Mrid          string `json:"mrid"`
	Name          string `json:"name"`
	FeederMrid    string `json:"feederMrid"`
	StationMrid   string `json:"stationMrid"`
	SubregionMrid string `json:"subregionMrid"`
}

// NodeDTO 节点DTO（对应Java的NodeDTO，SwitchDTO的父类）
type NodeDTO struct {
	Mrid          string `json:"mrid"`
	Name          string `json:"name"`
	FeederMrid    string `json:"feederMrid"`
	StationMrid   string `json:"stationMrid"`
	EquipmentType int    `json:"equipmentType"`
	Voltage       string `json:"voltage"`
	Current       string `json:"current"`
	Status        string `json:"status"`
}

// SwitchDTO 开关DTO（对应Java的SwitchDTO，继承NodeDTO）
type SwitchDTO struct {
	NodeDTO
	// 是否断开
	IsOpen *bool `json:"isOpen"`
	// 设备子类型ID
	PsrTypeId string `json:"psrTypeId"`
	// 父容器ID
	EquipmentContainerId string `json:"equipmentContainerId"`
	// 点位ID
	PointId string `json:"pointId"`
	// 点位类型ID
	PointTypeId *int `json:"pointTypeId"`
	// 是否常开
	IsNormalOpen *bool `json:"isNormalOpen"`
	// 所属馈线Id
	EquipmentBelongtoFeederId string `json:"equipmentBelongtoFeederId"`
}

// TreeNodeDTO 树节点DTO（对应Java的TreeNodeDTO）
type TreeNodeDTO struct {
	ID         string            `json:"id"`
	ParentID   string            `json:"parentId"`
	Attributes map[string]string `json:"attributes"`
	Children   []*TreeNodeDTO    `json:"children"`
}

// FeederImpedance 馈线阻抗实体（对应数据库表t_feeder_impedance）
type FeederImpedance struct {
	// FeederType 馈线型号
	FeederType string `json:"feederType" gorm:"column:feeder_type"`
	// Resistance 单位长度电阻Ω/km
	Resistance float64 `json:"resistance" gorm:"column:resistance"`
	// Reactance 单位长度电抗Ω/km
	Reactance float64 `json:"reactance" gorm:"column:reactance"`
	// Source 来源
	Source string `json:"source" gorm:"column:source"`
	// Name 名称
	Name string `json:"name" gorm:"column:name"`
	// CrossArea 横截面积
	CrossArea float64 `json:"crossArea" gorm:"column:cross_area"`
	// Capacitance 电容
	Capacitance float64 `json:"capacitance" gorm:"column:capacitance"`
	// MaxCurrent 最大电流
	MaxCurrent float64 `json:"maxCurrent" gorm:"column:max_current"`
}
