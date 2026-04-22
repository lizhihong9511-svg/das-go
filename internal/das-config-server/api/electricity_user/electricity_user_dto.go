package electricity_user

import (
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseelectricityuser"
)

type BaseElectricityUserDTO struct {
	tbaseelectricityuser.TBaseElectricityUser
	AddPointFlag     int                `json:"addPointFlag" form:"addPointFlag"`         // 是否生成点
	ObjectCaseObject *common.XmlTypeDto `json:"objectCaseObject" form:"objectCaseObject"` // 模型实例
}

type BaseElectricityUserQueryDTO struct {
	RegionMrid    string    `json:"regionMrid" form:"regionMrid"`       // 所属区域
	SubregionMrid string    `json:"subregionMrid" form:"subregionMrid"` // 所属子区域
	StationMrid   string    `json:"stationMrid" form:"stationMrid"`     // 所属站
	FeederMrid    string    `json:"feederMrid" form:"feederMrid"`       // 所属馈线
	AreaMrid      string    `json:"areaMrid" form:"areaMrid"`           // 所属供区
	GridMrid      string    `json:"gridMrid" form:"gridMrid"`           // 所属网格
	GridUnitMrid  string    `json:"gridUnitMrid" form:"gridUnitMrid"`   // 所属网格单元
	RadioAreaMrid string    `json:"radioAreaMrid" form:"radioAreaMrid"` // 所属无线电区
	Type          *int64    `json:"type" form:"type"`                   // 类型
	Keyword       string    `json:"keyword" form:"keyword"`             // 关键字
	MridSet       *[]string `json:"mridSet" form:"mridSet"`             // mrid集合
	TypeList      *[]int64  `json:"typeList" form:"typeList"`           // 类型集合
}

type BaseElectricityUserPageDTO struct {
	BaseElectricityUserQueryDTO
	Page *int64 `json:"page" form:"page"`
	Rows *int64 `json:"rows" form:"rows"`
}

type BaseElectricityUserExportDTO struct {
	RegionMrid    string `json:"regionMrid" form:"regionMrid"`       // 所属区域
	SubregionMrid string `json:"subregionMrid" form:"subregionMrid"` // 所属子区域
	StationMrid   string `json:"stationMrid" form:"stationMrid"`     // 所属站
	FeederMrid    string `json:"feederMrid" form:"feederMrid"`       // 所属馈线
	RadioAreaMrid string `json:"radioAreaMrid" form:"radioAreaMrid"` // 所属无线电区
	FileName      string `json:"fileName" form:"fileName"`           // 文件名
	FileType      string `json:"fileType" form:"fileType"`           // 文件类型
}

type BaseElectricityUserTypeDTO struct {
	Id            int64  `json:"id" form:"id"`
	Name          string `json:"name" form:"name"`
	Description   string `json:"description" form:"description"`
	AliasName     string `json:"aliasName" form:"aliasName"`
	PathName      string `json:"pathName" form:"pathName"`
	PathAliasName string `json:"pathAliasName" form:"pathAliasName"`
	common.XmlTypeDto
}
