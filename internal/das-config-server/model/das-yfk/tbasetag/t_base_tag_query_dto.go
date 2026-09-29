package tbasetag

// TBaseTagQueryDTO 自定义标识牌分页/条件查询参数。
// 与 Java BaseTagController#page / #list 的入参对齐：
//
//	page + rows（分页） + typeCode（精确） + keyword（模糊，前后自动加 %） +
//	logicFactorCode（精确，特殊语义见 applyBaseTagFilters）+ builtIn（精确，nil 不过滤）。
type TBaseTagQueryDTO struct {

	// 分页页号（与 Java page 参数对齐）。优先使用 Page，回退到 PageNo。
	Page *int64 `json:"page" form:"page"`
	// 每页记录数（与 Java rows 参数对齐）。优先使用 Rows，回退到 PageSize。
	Rows *int64 `json:"rows" form:"rows"`
	// 标识牌类型编码（精确匹配，对齐 Java page/page 的 typeCode 参数）
	TypeCode *string `json:"typeCode" form:"typeCode"`
	// 逻辑因子编码（精确匹配，对齐 Java page/page 的 logicFactorCode 参数；具体语义见 service#applyBaseTagFilters）
	LogicFactorCode *string `json:"logicFactorCode" form:"logicFactorCode"`
	// 通用关键字模糊查询（命中 type_name / description），自动加 %
	Keyword *string `json:"keyword" form:"keyword"`
	// 仅查固有标识牌（0-自定义，1-固有），nil 表示不过滤
	BuiltIn *int32 `json:"builtIn" form:"builtIn"`
}
