package equipment_info

// FeederQuery 馈线查询请求参数
type FeederQuery struct {
	// 馈线ID集合
	FeederIds []string `json:"feederIds"`
	// 是否可以加载全部
	FeederCanLoadAll bool `json:"feederCanLoadAll"`
}

// NewFeederQuery 创建馈线查询对象
func NewFeederQuery(feederIds []string) *FeederQuery {
	return &FeederQuery{
		FeederIds: feederIds,
	}
}
