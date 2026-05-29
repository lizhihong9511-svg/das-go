package radio_area

import (
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseradioarea"
)

type RadioAreaQueryDTO struct {
	RegionMrid         string   `json:"regionMrid" form:"regionMrid"`                 // 区域Mrid
	SubregionMrid      string   `json:"subregionMrid" form:"subregionMrid"`           // 子区域Mrid
	StationMrid        string   `json:"stationMrid" form:"stationMrid"`               // 所属厂站
	FeederMrid         string   `json:"feederMrid" form:"feederMrid"`                 // 所属馈线
	AreaMrid           string   `json:"areaMrid" form:"areaMrid"`                     // 所属供区
	SubregionChildMrid string   `json:"subregionChildMrid" form:"subregionChildMrid"` // 所属供区
	GridMrid           string   `json:"gridMrid" form:"gridMrid"`                     // 所属网格
	GridUnitMrid       string   `json:"gridUnitMrid" form:"gridUnitMrid"`             // 所属网格单元
	Keyword            string   `json:"keyword" form:"keyword"`                       // 关键字
	TypeList           []*int64 `json:"typeList" form:"typeList"`                     // 类型列表
	StationList        []string `json:"stationList" form:"stationList"`               // 所属厂站列表
	MridSet            []string `json:"mridSet" form:"mridSet"`                       // Mrid集合
}

type RadioAreaPageDTO struct {
	RadioAreaQueryDTO
	Page *int64 `json:"page" form:"page"` // 当前页
	Rows *int64 `json:"rows" form:"rows"` // 每页行数
}

type BaseRadioAreaDTO struct {
	tbaseradioarea.TBaseRadioArea
	AddPointFlag     bool               `json:"addPointFlag" form:"addPointFlag"` // 添加点位标志
	ObjectCaseObject *common.XmlTypeDto `json:"objectCaseObject" form:"objectCaseObject"`
}
type RadioAreaTypeDto struct {
	Id            int64  `json:"id" form:"id"`
	Name          string `json:"name" form:"name"`
	AliasName     string `json:"aliasName" form:"aliasName"`
	Description   string `json:"description" form:"description"`
	PathName      string `json:"pathName" form:"pathName"`
	PathAliasName string `json:"pathAliasName" form:"pathAliasName"`
	PsrtypeId     string `json:"psrtypeId" form:"psrtypeId"`
	common.XmlTypeDto
}

type RadioAreaAsset struct {
	Index                        string   `json:"index" form:"index"`                                                         //序号
	ParentIndex                  *string  `json:"parentIndex,omitempty" form:"parentIndex"`                                   //拓扑上级序列号
	PowerTransformMrid           *string  `json:"powerTransformMrid,omitempty" form:"powerTransformMrid"`                     //主站系统变压器MRID
	PowerTransformName           *string  `json:"powerTransformName,omitempty" form:"powerTransformName"`                     //主站系统变压器名称
	EquipmentMrid                *string  `json:"equipmentMrid,omitempty" form:"equipmentMrid"`                               //主站系统设备MRID
	Name                         *string  `json:"name,omitempty" form:"name"`                                                 //主站系统设备名称
	ElectricityUserType          *string  `json:"electricityUserType,omitempty" form:"electricityUserType"`                   //用户类型
	ElectricityUserMRID          *string  `json:"electricityUserMRID,omitempty" form:"electricityUserMRID"`                   //用电用户MRID
	ElectricityUserName          *string  `json:"electricityUserName,omitempty" form:"electricityUserName"`                   //用电用户名称
	ElectricityUserTypeAliasName *string  `json:"electricityUserTypeAliasName,omitempty" form:"electricityUserTypeAliasName"` //用户类型别名
	EquipmentType                *string  `json:"equipmentType,omitempty" form:"equipmentType"`                               //设备类型
	EquipmentTypeAliasName       *string  `json:"equipmentTypeAliasName,omitempty" form:"equipmentTypeAliasName"`             //设备类型别名
	Sn                           *string  `json:"sn,omitempty" form:"sn"`                                                     //SN号
	SolarPowerInstallCapacity    *float64 `json:"solarPowerInstallCapacity,omitempty" form:"solarPowerInstallCapacity"`       //光伏装机容量(kW)
	SolarPowerRunCapacity        *float64 `json:"solarPowerRunCapacity,omitempty" form:"solarPowerRunCapacity"`               //光伏运行容量(kW)
	Manufacturer                 *string  `json:"manufacturer,omitempty" form:"manufacturer"`                                 //厂家
	DeviceModel                  *string  `json:"deviceModel,omitempty" form:"deviceModel"`                                   //型号
	ChargingGunType              *int     `json:"chargingGunType,omitempty" form:"chargingGunType"`                           //充电枪类型
	CommissioningTime            *string  `json:"commissioningTime,omitempty" form:"commissioningTime"`                       //投运时间
	RatedPower                   *float64 `json:"ratedPower,omitempty" form:"ratedPower"`                                     //设备额定功率
}
