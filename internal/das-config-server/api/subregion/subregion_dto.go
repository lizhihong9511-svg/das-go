package subregion

type SubregionQueryDTO struct {
	Page       *int64   `json:"page"`       // 页码
	Rows       *int64   `json:"rows"`       // 每页行数
	RegionMrid string   `json:"regionMrid"` // 区域Mrid
	Name       string   `json:"name"`       // 区域名称
	AliasName  string   `json:"aliasName"`  // 区域别名
	Keyword    string   `json:"keyword"`    // 关键字
	MridSet    []string `json:"mridSet"`    // mrid集合
}
