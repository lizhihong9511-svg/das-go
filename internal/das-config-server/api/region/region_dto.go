package region

type RegionPageQueryDTO struct {
	Page       *int64   `json:"page"` //当前页
	Rows       *int64   `json:"rows"` //每页行数
	MridSet    []string `json:"mridSet"`
	RegionMrid string   `json:"regionMrid"`
	Name       string   `json:"name"`      //名称(模糊查询)
	AliasName  string   `json:"aliasName"` //别名(模糊查询)
}
