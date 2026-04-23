package equipment

import "git.utapp.cn/das-go/internal/das-config-server/common"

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
