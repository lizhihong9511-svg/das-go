package defect_class

// DefectClass 缺陷大类（分组）枚举
type DefectClass struct {
	Value int
	Desc  string
}

// 预定义的缺陷大类枚举值
var (
	TERMINAL_EQUIPMENT_ERROR = DefectClass{Value: 1, Desc: "终端缺陷"}   // 终端设备异常
	MAINSITE_OPERATION_ERROR = DefectClass{Value: 2, Desc: "主站操作异常"} // 主站操作异常
	MAINSITE_EQUIPMENT_ERROR = DefectClass{Value: 3, Desc: "主站设备异常"} // 主站设备异常
	COMMUNICATION_ERROR      = DefectClass{Value: 4, Desc: "通信缺陷"}   // 通信异常
	MAINSITE_ERROR           = DefectClass{Value: 5, Desc: "主站缺陷"}   // 业务枚举类型,主站缺陷: 包含2(主站操作异常)和3(主站设备异常)，仅用于查询
)

// GetDescription 获取缺陷大类描述
func GetDescription(value int) string {
	switch value {
	case 1:
		return TERMINAL_EQUIPMENT_ERROR.Desc
	case 2:
		return MAINSITE_OPERATION_ERROR.Desc
	case 3:
		return MAINSITE_EQUIPMENT_ERROR.Desc
	case 4:
		return COMMUNICATION_ERROR.Desc
	case 5:
		return MAINSITE_ERROR.Desc
	default:
		return "Unknown"
	}
}

// FromValue 根据值获取缺陷大类
func FromValue(value int) *DefectClass {
	switch value {
	case 1:
		return &TERMINAL_EQUIPMENT_ERROR
	case 2:
		return &MAINSITE_OPERATION_ERROR
	case 3:
		return &MAINSITE_EQUIPMENT_ERROR
	case 4:
		return &COMMUNICATION_ERROR
	case 5:
		return &MAINSITE_ERROR
	default:
		return nil
	}
}

// SelectEnums 查询用,如果前端枚举传递5类型,查询2和3两种类型
func SelectEnums(e *DefectClass) []*DefectClass {
	if e == nil {
		return []*DefectClass{}
	}
	if *e == MAINSITE_ERROR {
		return []*DefectClass{&MAINSITE_OPERATION_ERROR, &MAINSITE_EQUIPMENT_ERROR}
	}
	return []*DefectClass{e}
}

// FromJson 处理前端枚举传递空字符串问题，传递""视为null
func FromJson(value string) *DefectClass {
	if value == "" {
		return nil
	}
	switch value {
	case "TERMINAL_EQUIPMENT_ERROR":
		return &TERMINAL_EQUIPMENT_ERROR
	case "MAINSITE_OPERATION_ERROR":
		return &MAINSITE_OPERATION_ERROR
	case "MAINSITE_EQUIPMENT_ERROR":
		return &MAINSITE_EQUIPMENT_ERROR
	case "COMMUNICATION_ERROR":
		return &COMMUNICATION_ERROR
	case "MAINSITE_ERROR":
		return &MAINSITE_ERROR
	default:
		return nil
	}
}
