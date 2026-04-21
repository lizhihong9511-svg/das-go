package power_area

import "git.utapp.cn/das-go/internal/das-config-server/common"

type PowerAreaQueryDTO struct {
	SubregionMrid string `json:"subregionMrid" form:"subregionMrid"` // 子区域Mrid
	FeederMrid    string `json:"feederMrid" form:"feederMrid"`       // 所属馈线
	RadioAreaMrid string `json:"radioAreaMrid" form:"radioAreaMrid"` // 所属台区
	StationMrid   string `json:"stationMrid" form:"stationMrid"`     // 所属站
	RegionMrid    string `json:"regionMrid" form:"regionMrid"`       // 所属区域
	Keyword       string `json:"keyword" form:"keyword"`             // 关键字
}

type PowerAreaPageDTO struct {
	Page       *int64 `json:"page" form:"page"`             // 页码
	Rows       *int64 `json:"rows" form:"rows"`             // 每页行数
	FeederMrid string `json:"feederMrid" form:"feederMrid"` // 所属馈线
	Keyword    string `json:"keyword" form:"keyword"`       // 关键字
}

type BasePowerAreaTypeDTO struct {
	Id            int64  `json:"id" form:"id"`
	Name          string `json:"name" form:"name"`
	AliasName     string `json:"aliasName" form:"aliasName"`
	Description   string `json:"description" form:"description"`
	PathName      string `json:"pathName" form:"pathName"`
	PathAliasName string `json:"pathAliasName" form:"pathAliasName"`
	common.XmlTypeDto
}
