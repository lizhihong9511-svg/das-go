package equipment_info

// StationQuery 厂站查询请求参数
type StationQuery struct {
	// 变电站ID集合
	StationIds []string `json:"stationIds"`
	// 是否可以加载全部
	CanLoadAll bool `json:"canLoadAll"`
}

// NewStationQuery 创建厂站查询对象
func NewStationQuery(stationIds []string) *StationQuery {
	return &StationQuery{
		StationIds: stationIds,
	}
}
