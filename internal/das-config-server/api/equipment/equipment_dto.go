package equipment

import (
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
)

type EquipmentQueryOneDTO struct {
	StationMrid            string  `json:"stationMrid" form:"stationMrid"`                       //所属厂站
	BayMrid                string  `json:"bayMrid" form:"bayMrid"`                               //所属间隔
	Equclassid             *int64  `json:"equclassid" form:"equclassid"`                         //电气类型
	EquipmentType          int64   `json:"equipmentType" form:"equipmentType"`                   //设备类型
	EquipmentSmallType     *int64  `json:"equipmentSmallType" form:"equipmentSmallType"`         //设备小类型
	VoltageBaseMrid        string  `json:"voltageBaseMrid" form:"voltageBaseMrid"`               //所属基准电压
	ProfessionType         *int64  `json:"professionType" form:"professionType"`                 //所属业务类型
	Keyword                string  `json:"keyword" form:"keyword"`                               //关键字(模糊查询)
	RegionMrid             string  `json:"regionMrid" form:"regionMrid"`                         //所属区域
	SubregionMrid          string  `json:"subregionMrid" form:"subregionMrid"`                   //所属子区域
	FeederMrid             string  `json:"feederMrid" form:"feederMrid"`                         //所属馈线
	AreaMrid               string  `json:"areaMrid" form:"areaMrid"`                             //所属供区
	GridMrid               string  `json:"gridMrid" form:"gridMrid"`                             //所属网格
	GridUnitMrid           string  `json:"gridUnitMrid" form:"gridUnitMrid"`                     //所属网格单元
	RadioAreaMrid          string  `json:"radioAreaMrid" form:"radioAreaMrid"`                   //所属台区
	ElectricityUserMrid    string  `json:"electricityUserMrid" form:"electricityUserMrid"`       //所属用户
	Ip                     string  `json:"ip" form:"ip"`                                         //终端ip地址
	EquipmentTypeList      []int64 `json:"equipmentTypeList" form:"equipmentTypeList"`           //设备类型列表
	EquipmentSmallTypeList []int64 `json:"equipmentSmallTypeList" form:"equipmentSmallTypeList"` //设备小类型列表
}

type EquipmentQueryNewDTO struct {
	Page                *int64 `json:"page" form:"page"`                               // 页码
	Rows                *int64 `json:"rows" form:"rows"`                               // 每页行数
	SubregionMrid       string `json:"subregionMrid" form:"subregionMrid"`             // 所属子区域
	StationMrid         string `json:"stationMrid" form:"stationMrid"`                 // 所属厂站
	FeederMrid          string `json:"feederMrid" form:"feederMrid"`                   // 所属馈线
	RadioAreaMrid       string `json:"radioAreaMrid" form:"radioAreaMrid"`             // 所属台区
	ParentMrid          string `json:"parentMrid" form:"parentMrid"`                   // 所属父设备
	RtuMrid             string `json:"rtuMrid" form:"rtuMrid"`                         // 所属rtu
	EquipmentType       *int64 `json:"equipmentType" form:"equipmentType"`             // 设备类型
	SnId                string `json:"snId" form:"snId"`                               // 设备SN码
	EquipmentSmallType  *int64 `json:"equipmentSmallType" form:"equipmentSmallType"`   // 设备小类型
	ElectricityUserMrid string `json:"electricityUserMrid" form:"electricityUserMrid"` // 所属用户
	Keyword             string `json:"keyword" form:"keyword"`                         // 关键字
}

type BaseEquipmentTypeDTO struct {
	Id             int64  `json:"id" form:"id"`                         //设备类型ID
	Name           string `json:"name" form:"name"`                     //设备类型名称
	AliasName      string `json:"aliasName" form:"aliasName"`           //设备类型别名
	Description    string `json:"description" form:"description"`       //设备类型描述
	PathName       string `json:"pathName" form:"pathName"`             //设备类型路径名称
	PathAliasName  string `json:"pathAliasName" form:"pathAliasName"`   //设备类型路径别名
	AttributeModel string `json:"attributeModel" form:"attributeModel"` //设备扩展属性模型
	PsrtypeId      string `json:"psrtypeId" form:"psrtypeId"`           //同源类型编号
	EquipmentClass int64  `json:"equipmentClass" form:"equipmentClass"` //设备类型
	ShapeType      int64  `json:"shapeType" form:"shapeType"`           //设备类型形状
}

type EquipmentTypeModelDTO struct {
	Id                int64  `json:"id" form:"id"`                         //设备类型ID
	Name              string `json:"name" form:"name"`                     //设备类型名称
	AliasName         string `json:"aliasName" form:"aliasName"`           //设备类型别名
	Description       string `json:"description" form:"description"`       //设备类型描述
	PathName          string `json:"pathName" form:"pathName"`             //设备类型路径名称
	PathAliasName     string `json:"pathAliasName" form:"pathAliasName"`   //设备类型路径别名
	AttributeModel    string `json:"attributeModel" form:"attributeModel"` //设备扩展属性模型
	PsrtypeId         string `json:"psrtypeId" form:"psrtypeId"`           //同源类型编号
	EquipmentClass    int64  `json:"equipmentClass" form:"equipmentClass"` //设备类型
	common.XmlTypeDto        // XML类型DTO
}

type BaseEquipmentSmalltypeDTO struct {
	Id                int64  `json:"id" form:"id"`                         //设备小类型ID
	Name              string `json:"name" form:"name"`                     //设备小类型名称
	AliasName         string `json:"aliasName" form:"aliasName"`           //设备小类型别名
	Description       string `json:"description" form:"description"`       //设备小类型描述
	PathName          string `json:"pathName" form:"pathName"`             //设备小类型路径名称
	PathAliasName     string `json:"pathAliasName" form:"pathAliasName"`   //设备小类型路径别名
	AttributeModel    string `json:"attributeModel" form:"attributeModel"` //设备小类型扩展属性模型
	PsrtypeId         string `json:"psrtypeId" form:"psrtypeId"`           //同源类型编号
	EquipmentType     int64  `json:"equipmentType" form:"equipmentType"`   //设备大类类型
	ShapeType         int64  `json:"shapeType" form:"shapeType"`           //设备类型形状
	common.XmlTypeDto        // XML类型DTO
}

type EquipmentSmallTypeQueryDTO struct {
	Page           *int64  `json:"page" form:"page"`                     // 页码
	Rows           *int64  `json:"rows" form:"rows"`                     // 每页行数
	Keyword        *string `json:"keyword" form:"keyword"`               // 关键字
	EquipmentClass *int64  `json:"equipmentClass" form:"equipmentClass"` // 设备类型
	EquipmentType  *int64  `json:"equipmentType" form:"equipmentType"`   // 设备大类类型
}

type BaseEquipmentCaseDTO struct {
	Mrid                      string                    `json:"mrid" form:"mrid"`                                           // 唯一标识
	BaseEquipmentSmalltypeDto BaseEquipmentSmalltypeDTO `json:"baseEquipmentSmalltypeDTO" form:"baseEquipmentSmalltypeDTO"` //设备实例
}

type AddEquipmentRpcDTO struct {
	Mrid               string `json:"mrid" form:"mrid" example:"1234567890"`                               // 唯一标识
	Name               string `json:"name" form:"name" example:"设备名称"`                                     // 设备名称
	Description        string `json:"description" form:"description" example:"设备描述"`                       // 设备描述
	SnId               string `json:"snId,omitempty" form:"snId" example:"ABC123"`                         // 设备SN码
	EquipmentType      *int64 `json:"equipmentType,omitempty" form:"equipmentType" example:"1"`            // 设备类型:关联设备类型id
	EquipmentClass     *int   `json:"equipmentClass,omitempty" form:"equipmentClass" example:"1"`          // 设备大类
	EquipmentSmallType *int64 `json:"equipmentSmallType,omitempty" form:"equipmentSmallType" example:"1"`  // 设备小类类型:关联设备小类类型id
	SubregionMrid      string `json:"subregionMrid,omitempty" form:"subregionMrid" example:"subregion123"` // 所属子区域
	StationMrid        string `json:"stationMrid" form:"stationMrid" example:"station123"`                 // 所属变电站
	FeederMrid         string `json:"feederMrid,omitempty" form:"feederMrid" example:"feeder123"`          // 所属馈线
	RadioAreaMrid      string `json:"radioAreaMrid,omitempty" form:"radioAreaMrid" example:"radioArea123"` // 所属台区
	ParentNode         string `json:"parentNode,omitempty" form:"parentNode" example:"parentNode123"`      // 父节点（终端）
	Model              string `json:"model,omitempty" form:"model" example:"ModelXYZ"`                     // 设备型号
	DebugState         string `json:"debugState,omitempty" form:"debugState" example:"调试状态"`               // 更新时间
	RtuMrid            string `json:"rtuMrid,omitempty" form:"rtuMrid" example:"rtu123"`                   // RTUMrid
	AddPointFlag       *bool  `json:"addPointFlag,omitempty" form:"addPointFlag" example:"true"`
}

type AddEquipmentAndCase struct {
	BaseEquipmentSmalltypeDto BaseEquipmentSmalltypeDTO     `json:"baseEquipmentSmalltypeDto" form:"baseEquipmentSmalltypeDto"`
	Equipment                 tbaseequipment.TBaseEquipment `json:"equipment" form:"equipment"`
	AddPointFlag              *bool                         `json:"addPointFlag,omitempty" form:"addPointFlag" example:"true"`
}

type AddScadaPointDTO struct {
	Mrid            string   `json:"mrid" form:"mrid"`
	Prefix          string   `json:"prefix" form:"prefix"`
	ModelIndex      *int64   `json:"modelIndex" form:"modelIndex"`
	Name            string   `json:"name" form:"name"`
	ProAttr         string   `json:"proAttr" form:"proAttr"`
	ProAttrName     string   `json:"proAttrName" form:"proAttrName"`
	Description     string   `json:"description" form:"description"`
	StationMrid     string   `json:"stationMrid" form:"stationMrid"`
	EquipmentMrid   string   `json:"equipmentMrid" form:"equipmentMrid"`
	Type            *int64   `json:"type" form:"type"`
	FwFlag          int      `json:"fwFlag" form:"fwFlag"`
	AlarmFlag       *bool    `json:"alarmFlag" form:"alarmFlag"`
	UnitText        string   `json:"unitText" form:"unitText"`
	Accuracy        int32    `json:"accuracy" form:"accuracy"`
	FirstTag        string   `json:"firstTag" form:"firstTag"`
	SecondTag       string   `json:"secondTag" form:"secondTag"`
	MaxEnginerrunit *float64 `json:"maxEnginerrunit" form:"maxEnginerrunit"`
	MinEngineerunit *float64 `json:"minEngineerunit" form:"minEngineerunit"`
	Symbol          string   `json:"symbol" form:"symbol"`
	Modulus         *float64 `json:"modulus" form:"modulus"`
	SavePeriod      int32    `json:"savePeriod" form:"savePeriod"`
	PointNo         *int     `json:"pointNo" form:"pointNo"`
}

type EquipmentSimpleQueryDTO struct {
	// 子区域mrid
	SubregionMrid string `json:"subregionMrid" form:"subregionMrid"`
	// 所属变电站
	StationMrid string `json:"stationMrid" form:"stationMrid"`
	// 所属馈线
	FeederMrid string `json:"feederMrid" form:"feederMrid"`
	// 所属台区
	RadioAreaMrid string `json:"radioAreaMrid" form:"radioAreaMrid"`
	// 设备名称
	EquipmentName string `json:"equipmentName" form:"equipmentName"`
	// 设备类型
	EquipmentType *int64 `json:"equipmentType" form:"equipmentType"`
	// 设备小类
	EquipmentSmallType *int64 `json:"equipmentSmallType" form:"equipmentSmallType"`
	// 设备大类
	EquipmentClass *int64 `json:"equipmentClass" form:"equipmentClass"`
	// 是否返回最大数量
	ReturnMaxCount int64 `json:"returnMaxCount" form:"returnMaxCount"`
}

type UpdateEquipmentAndStationDTO struct {
	// 是否更新所属变电站
	NeedUpdateStation bool `json:"needUpdateStation" form:"needUpdateStation"`
	// 所属变电站
	StationMrid string `json:"stationMrid" form:"stationMrid"`
	//设备对象
	Equipment tbaseequipment.TBaseEquipment `json:"equipment" form:"equipment"`
	//批量跟新设备配置时,字段更新标志的对象
	UpdateMarkEquipmentAndStationDto UpdateMarkEquipmentAndStationDTO `json:"updateMarkEquipmentAndStationDto" form:"updateMarkEquipmentAndStationDto"`
	//对象对应的MridList
	BatchUpdateMridListDTO BatchUpdateMridListDTO `json:"batchUpdateMridListDTO" form:"batchUpdateMridListDTO"`
	// 是否生成采集点
	AddPointFlag bool `json:"addPointFlag,omitempty" form:"addPointFlag" example:"true"`
}
type BatchUpdateMridListDTO struct {
	MridList []string `json:"mridList" form:"mridList"`
}
type UpdateMarkEquipmentAndStationDTO struct {
	// 勾选框--前缀
	MarkPrefix bool `json:"markPrefix" form:"markPrefix"`
	// 勾选框--设备类型
	MarkEquipmentType bool `json:"markEquipmentType" form:"markEquipmentType"`
	// 勾选框--所属业务类型id
	MarkProfessionType bool `json:"markProfessionType" form:"markProfessionType"`
	// 勾选框--所属厂站
	MarkStationMrid bool `json:"markStationMrid" form:"markStationMrid"`
	// 勾选框--所属间隔
	MarkBayMrid bool `json:"markBayMrid" form:"markBayMrid"`
	// 勾选框--所属基准电压
	NeedUpdateVoltageBaseMrid bool `json:"needUpdateVoltageBaseMrid" form:"needUpdateVoltageBaseMrid"`
	// 勾选框--聚合
	MarkAggregate bool `json:"markAggregate" form:"markAggregate"`
	// 勾选框--正常运行标志
	MarkNormallyServiceFlag bool `json:"markNormallyServiceFlag" form:"markNormallyServiceFlag"`
	// 勾选框--设备小类
	MarkEquipmentSmallType bool `json:"markEquipmentSmallType" form:"markEquipmentSmallType"`
	// 勾选框--RTU
	MarkRtuMrid bool `json:"markRtuMrid" form:"markRtuMrid"`
	// 勾选框--父节点
	MarkRarentMrid bool `json:"markRarentMrid" form:"markRarentMrid"`
	// 勾选框--所属责任区
	MarkAreaMrid bool `json:"markAreaMrid" form:"markAreaMrid"`
	// 勾选框--所属馈线
	MarkFeederMrid bool `json:"markFeederMrid" form:"markFeederMrid"`
	// 勾选框--所属供电区域
	MarkPowerAreaMrid bool `json:"markPowerAreaMrid" form:"markPowerAreaMrid"`
	// 勾选框--所属网格
	MarkPowerGridMrid bool `json:"markPowerGridMrid" form:"markPowerGridMrid"`
	// 勾选框--所属网格单元
	MarkPowerGridUnitMrid bool `json:"markPowerGridUnitMrid" form:"markPowerGridUnitMrid"`
	// 勾选框--所属台区
	MarkRadioAreaMrid bool `json:"markRadioAreaMrid" form:"markRadioAreaMrid"`
	// 勾选框--所属用电用户
	MarkElectricityUserMrid bool `json:"markElectricityUserMrid" form:"markElectricityUserMrid"`
}

type UpdataEquipmentAndCase struct {
	//更新设备对象与更新的设备下采集点的所属厂站对象
	EquipmentAndUpdateStation UpdateEquipmentAndStationDTO `json:"equipmentAndUpdateStation" form:"equipmentAndUpdateStation"`
	//设备实例对象
	BaseEquipmentSmalltypeDto BaseEquipmentSmalltypeDTO `json:"baseEquipmentSmalltypeDto" form:"baseEquipmentSmalltypeDto"`
	//是否生成采集点
	AddPointFlag bool `json:"addPointFlag,omitempty" form:"addPointFlag" example:"true"`
	//是否删除采集点
	RemovePointFlag bool `json:"removePointFlag,omitempty" form:"removePointFlag" example:"true"`
}

type UpdateEquipmentDTO struct {
	// 设备对象
	Equipment tbaseequipment.TBaseEquipment `json:"equipment" form:"equipment"`
	// 设备台账对象
	ObjectModelLedger []*common.ModelXML `json:"objectModelLedger" form:"objectModelLedger"`
	//是否生成采集点
	AddPointFlag bool `json:"addPointFlag,omitempty" form:"addPointFlag" example:"true"`
	//是否删除采集点
	RemovePointFlag bool `json:"removePointFlag,omitempty" form:"removePointFlag" example:"true"`
}

type EquipmentQueryDTO struct {
	Page               *int64 `json:"page" form:"page"`                             // 页码
	Rows               *int64 `json:"rows" form:"rows"`                             // 每页行数
	SubregionMrid      string `json:"subregionMrid" form:"subregionMrid"`           // 所属子区域
	StationMrid        string `json:"stationMrid" form:"stationMrid"`               // 所属厂站
	FeederMrid         string `json:"feederMrid" form:"feederMrid"`                 // 所属馈线
	RadioAreaMrid      string `json:"radioAreaMrid" form:"radioAreaMrid"`           // 所属台区
	ParentMrid         string `json:"parentMrid" form:"parentMrid"`                 // 所属父设备
	RtuMrid            string `json:"rtuMrid" form:"rtuMrid"`                       // 所属rtu
	EquipmentType      *int64 `json:"equipmentType" form:"equipmentType"`           // 设备类型
	SnId               string `json:"snId" form:"snId"`                             // 设备SN码
	EquipmentSmallType *int64 `json:"equipmentSmallType" form:"equipmentSmallType"` // 设备小类型
	Keyword            string `json:"keyword" form:"keyword"`                       // 关键字
	// 用于修改设备信息的字段
	BayMrid               string   `json:"bayMrid" form:"bayMrid"`                             // 所属间隔
	Equclassid            *int64   `json:"equclassid" form:"equclassid"`                       // 电气类型
	EquipmentTypeNew      *int     `json:"equipmentTypeNew" form:"equipmentTypeNew"`           // 设备类型（新增字段）
	EquipmentSmallTypeNew *int     `json:"equipmentSmallTypeNew" form:"equipmentSmallTypeNew"` // 设备小类型（新增字段）
	VoltageBaseMrid       string   `json:"voltageBaseMrid" form:"voltageBaseMrid"`             // 所属基准电压
	ProfessionType        *int64   `json:"professionType" form:"professionType"`               // 所属业务类型
	RegionMrid            string   `json:"regionMrid" form:"regionMrid"`                       // 所属区域
	GridMrid              string   `json:"gridMrid" form:"gridMrid"`                           // 所属网格
	GridUnitMrid          string   `json:"gridUnitMrid" form:"gridUnitMrid"`                   // 所属网格单元
	ElectricityUserMrid   string   `json:"electricityUserMrid" form:"electricityUserMrid"`     // 所属用户
	Ip                    string   `json:"ip" form:"ip"`                                       // 终端ip地址
	AreaMrid              string   `json:"areaMrid" form:"areaMrid"`
	MridSet               []string `json:"mridSet" form:"mridSet"`
	Name                  string   `json:"name" form:"name"`
	AliasName             string   `json:"aliasName" form:"aliasName"`
}

type ImportEquipmentDTO struct {
	GraphId      string                       `json:"graphId" form:"graphId"`           // 图形id
	SubregionId  string                       `json:"subregionId" form:"subregionId"`   // 子区域id
	EquipmentMap map[string]map[string]string `json:"equipmentMap" form:"equipmentMap"` // 设备数据
}

type RadioAreaAsset struct {
	Index                        string   `json:"index" form:"index"`                                                   // 序号
	ParentIndex                  string   `json:"parentIndex" form:"parentIndex"`                                       // 拓扑上级序列号
	PowerTransformMrid           string   `json:"powerTransformMrid" form:"powerTransformMrid"`                         // 主站系统变压器MRID
	PowerTransformName           string   `json:"powerTransformName" form:"powerTransformName"`                         // 主站系统变压器名称
	EquipmentMrid                string   `json:"equipmentMrid" form:"equipmentMrid"`                                   // 主站系统设备MRID
	Name                         string   `json:"name" form:"name"`                                                     // 主站系统设备名称
	ElectricityUserType          string   `json:"electricityUserType" form:"electricityUserType"`                       // 用户类型
	ElectricityUserMRID          string   `json:"electricityUserMRID" form:"electricityUserMRID"`                       // 用电用户MRID
	ElectricityUserName          string   `json:"electricityUserName" form:"electricityUserName"`                       // 用电用户名称
	ElectricityUserTypeAliasName string   `json:"electricityUserTypeAliasName" form:"electricityUserTypeAliasName"`     // 用户类型别名
	EquipmentType                string   `json:"equipmentType" form:"equipmentType"`                                   // 设备类型
	EquipmentTypeAliasName       string   `json:"equipmentTypeAliasName" form:"equipmentTypeAliasName"`                 // 设备类型别名
	Sn                           string   `json:"sn" form:"sn"`                                                         // SN号
	SolarPowerInstallCapacity    *float64 `json:"solarPowerInstallCapacity,omitempty" form:"solarPowerInstallCapacity"` // 光伏装机容量(kW)
	SolarPowerRunCapacity        *float64 `json:"solarPowerRunCapacity,omitempty" form:"solarPowerRunCapacity"`         // 光伏运行容量(kW)
	Manufacturer                 string   `json:"manufacturer" form:"manufacturer"`                                     // 厂家
	DeviceModel                  string   `json:"deviceModel" form:"deviceModel"`                                       // 型号
	ChargingGunType              *int     `json:"chargingGunType,omitempty" form:"chargingGunType"`                     // 充电枪类型
	CommissioningTime            string   `json:"commissioningTime" form:"commissioningTime"`                           // 投运时间
	RatedPower                   *float64 `json:"ratedPower,omitempty" form:"ratedPower"`                               // 设备额定功率
}

type PowerTransformerAsset struct {
	Index                    string   `json:"index" form:"index"`                                                 // 序号
	SubregionMrid            string   `json:"subregionMrid" form:"subregionMrid"`                                 // 所属子区域
	SubregionName            string   `json:"subregionName" form:"subregionName"`                                 // 所属子区域名称
	StationMrid              string   `json:"stationMrid" form:"stationMrid"`                                     // 所属厂站
	StationName              string   `json:"stationName" form:"stationName"`                                     // 所属厂站名称
	FeederMrid               string   `json:"feederMrid" form:"feederMrid"`                                       // 所属馈线
	FeederName               string   `json:"feederName" form:"feederName"`                                       // 所属馈线名称
	SuperiorUnitEquipId      string   `json:"superiorUnitEquipId" form:"superiorUnitEquipId"`                     // 上级单元设备ID
	SuperiorUnitEquipName    string   `json:"superiorUnitEquipName" form:"superiorUnitEquipName"`                 // 上级单元设备名称
	PowerTransformerMrid     string   `json:"powerTransformerMrid" form:"powerTransformerMrid"`                   // 变压器MRID
	PowerTransformerName     string   `json:"powerTransformerName" form:"powerTransformerName"`                   // 变压器名称
	EquipmentType            string   `json:"equipmentType" form:"equipmentType"`                                 // 设备类型
	EquipmentTypeAliasName   string   `json:"equipmentTypeAliasName" form:"equipmentTypeAliasName"`               // 设备类型别名
	PowerTransformerCapacity *float64 `json:"powerTransformerCapacity,omitempty" form:"powerTransformerCapacity"` // 变压器容量
}
