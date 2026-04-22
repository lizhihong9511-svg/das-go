package subregion

import "git.utapp.cn/das-go/internal/das-config-server/common"

type SubregionQueryDTO struct {
	Page       *int64   `json:"page" form:"page"`             // 页码
	Rows       *int64   `json:"rows" form:"rows"`             // 每页行数
	RegionMrid string   `json:"regionMrid" form:"regionMrid"` // 区域Mrid
	Name       string   `json:"name" form:"name"`             // 区域名称
	AliasName  string   `json:"aliasName" form:"aliasName"`   // 区域别名
	Keyword    string   `json:"keyword" form:"keyword"`       // 关键字
	MridSet    []string `json:"mridSet" form:"mridSet"`       // mrid集合
}

type SubregionTypeDTO struct {
	Id            int32  `json:"id" form:"id"`                       // ID
	Name          string `json:"name" form:"name"`                   // 名称
	AliasName     string `json:"aliasName" form:"aliasName"`         // 别名
	Description   string `json:"description" form:"description"`     // 描述
	PathName      string `json:"pathName" form:"pathName"`           // 路径名称
	PathAliasName string `json:"pathAliasName" form:"pathAliasName"` // 路径别名
	common.XmlTypeDto
}
