package enums

/**
 * @author wangshuo1
 * @time 2026/6/4 15:29
 * @desc
 * @version 1.0
 */

// ProtectionType 保护类型枚举
type ProtectionType int

// 保护类型常量定义
const (
	AccidentGeneral   ProtectionType = 10006 // 事故总
	OverCurrent       ProtectionType = 10008 // 过流
	InstantaneousTrip ProtectionType = 10009 // 速断
	ZeroSequence      ProtectionType = 10010 // 零序
	Grounding         ProtectionType = 10011 // 接地
)

// Desc 获取保护类型中文名称
func (t ProtectionType) Desc() string {
	switch t {
	case AccidentGeneral:
		return "事故总"
	case OverCurrent:
		return "过流"
	case InstantaneousTrip:
		return "速断"
	case ZeroSequence:
		return "零序"
	case Grounding:
		return "接地"
	default:
		return ""
	}
}

func (t ProtectionType) Value() int {
	return int(t)
}
