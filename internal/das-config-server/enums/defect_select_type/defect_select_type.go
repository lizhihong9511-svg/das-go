package defect_select_type

// DefectSelectType 缺陷统计分组类型枚举
type DefectSelectType struct {
	Code int
}

// 预定义的缺陷统计分组类型枚举值
var (
	DEFECT_CLASS   = DefectSelectType{Code: 1} // 按缺陷类别
	EQUIPMENT_TYPE = DefectSelectType{Code: 2} // 按设备类型
	MANUFACTURER   = DefectSelectType{Code: 3} // 按厂家
	DEFECT_LEVEL   = DefectSelectType{Code: 4} // 按缺陷等级
	DEFECT_STATUS  = DefectSelectType{Code: 5} // 按缺陷状态
)
