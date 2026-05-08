package region

type RegionPageQueryDTO struct {
	Page       *int64   `json:"page" form:"page"` //当前页
	Rows       *int64   `json:"rows" form:"rows"` //每页行数
	MridSet    []string `json:"mridSet" form:"mridSet"`
	RegionMrid string   `json:"regionMrid" form:"regionMrid"`
	Name       string   `json:"name" form:"name"`           //名称(模糊查询)
	AliasName  string   `json:"aliasName" form:"aliasName"` //别名(模糊查询)
}
