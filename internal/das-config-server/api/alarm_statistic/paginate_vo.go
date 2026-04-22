package alarm_statistic

// PaginateVO 分页VO
type PaginateVO struct {
	// 当前页
	Page int `json:"page" example:"1"`
	// 每页记录数
	Rows int `json:"rows" example:"10"`
	// 总记录数
	Total int `json:"total" example:"100"`
	// 分页总数
	Pages int `json:"pages" example:"100"`
	// 数据列表
	Data []interface{} `json:"data"`
}
