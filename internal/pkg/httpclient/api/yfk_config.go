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
