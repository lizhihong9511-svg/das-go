package defect_status

// DefectStatus 缺陷状态枚举
type DefectStatus struct {
	Value int
	Desc  string
}

// 预定义的缺陷状态枚举值
var (
	unProcessed = DefectStatus{Value: 1, Desc: "未处理"} // 未处理
	Processing  = DefectStatus{Value: 2, Desc: "处理中"} // 处理中
	Processed   = DefectStatus{Value: 3, Desc: "已消缺"} // 已消缺
)

// GetDescription 获取缺陷状态描述
func GetDescription(value int) string {
	switch value {
	case 1:
		return unProcessed.Desc
	case 2:
		return Processing.Desc
	case 3:
		return Processed.Desc
	default:
		return "Unknown"
	}
}

// FromJson 根据JSON值获取缺陷状态
func FromJson(value string) *DefectStatus {
	if value == "" {
		return nil
	}
	switch value {
	case "unProcessed":
		return &unProcessed
	case "Processing":
		return &Processing
	case "Processed":
		return &Processed
	default:
		return nil
	}
}
