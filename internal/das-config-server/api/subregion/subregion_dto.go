package subregion

type SubregionQueryDTO struct {
	Page       *int64   `json:"page" form:"page"`             // 页码
	Rows       *int64   `json:"rows" form:"rows"`             // 每页行数
	RegionMrid string   `json:"regionMrid" form:"regionMrid"` // 区域Mrid
	Name       string   `json:"name" form:"name"`             // 区域名称
	AliasName  string   `json:"aliasName" form:"aliasName"`   // 区域别名
	Keyword    string   `json:"keyword" form:"keyword"`       // 关键字
	MridSet    []string `json:"mridSet" form:"mridSet"`       // mrid集合
}
