package defect_level

type DefectLevel struct {
	Value int
	Desc  string
}

// 预定义的缺陷等级枚举值
var (
	CRITICAL_ERROR = DefectLevel{Value: 1, Desc: "危急缺陷"} // 危急缺陷
	SERIOUS_ERROR  = DefectLevel{Value: 2, Desc: "严重缺陷"} // 严重缺陷
	GENERAL_ERROR  = DefectLevel{Value: 3, Desc: "一般缺陷"} // 一般缺陷
)

// GetDescription 获取缺陷等级描述
func GetDescription(value int) string {
	switch value {
	case 1:
		return CRITICAL_ERROR.Desc
	case 2:
		return SERIOUS_ERROR.Desc
	case 3:
		return GENERAL_ERROR.Desc
	default:
		return "Unknown"
	}
}

// FromJson 根据JSON值获取缺陷等级
func FromJson(value string) *DefectLevel {
	if value == "" {
		return nil
	}
	switch value {
	case "CRITICAL_ERROR":
		return &CRITICAL_ERROR
	case "SERIOUS_ERROR":
		return &SERIOUS_ERROR
	case "GENERAL_ERROR":
		return &GENERAL_ERROR
	default:
		return nil
	}
}

// FromValue 根据值获取缺陷等级
func FromValue(value int) *DefectLevel {
	switch value {
	case 1:
		return &CRITICAL_ERROR
	case 2:
		return &SERIOUS_ERROR
	case 3:
		return &GENERAL_ERROR
	default:
		return nil
	}
}
