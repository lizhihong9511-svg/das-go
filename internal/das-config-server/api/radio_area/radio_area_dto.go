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
