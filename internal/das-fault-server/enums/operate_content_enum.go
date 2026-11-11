package enums

/**
 * @author wangshuo1
 * @time 2026/5/21 13:51
 * @desc 开关开合类枚举
 * @version 1.0
 */

// OperateContentEnum 开关开合类枚举
type OperateContentEnum string

// 枚举定义
const (
	OperateContentOpen     OperateContentEnum = "OPEN"      // 分闸
	OperateContentClose    OperateContentEnum = "CLOSE"     // 合闸
	OperateContentShut     OperateContentEnum = "SHUT"      // 闭锁
	OperateContentFaultPro OperateContentEnum = "FAULT_PRO" // 过流动作
)

// Desc 获取描述
func (e OperateContentEnum) Desc() string {
	switch e {
	case OperateContentOpen:
		return "分闸"
	case OperateContentClose:
		return "合闸"
	case OperateContentShut:
		return "闭锁"
	case OperateContentFaultPro:
		return "过流动作"
	default:
		return "未知"
	}
}

func (e OperateContentEnum) Value() int {
	switch e {
	case OperateContentOpen:
		return 0
	case OperateContentClose:
		return 1
	case OperateContentShut:
		return 2
	case OperateContentFaultPro:
		return 3
	default:
		return -1
	}
}

func (e OperateContentEnum) Ptr() *int {
	v := e.Value()
	return &v
}

func (e OperateContentEnum) StringToValue() int {
	switch e {
	case "OPEN":
		return 0
	case "CLOSE":
		return 1
	case "SHUT":
		return 2
	case "FAULT_PRO":
		return 3
	default:
		return -1
	}
}

// String 实现 Stringer 接口，返回枚举值字符串
func (e OperateContentEnum) String() string {
	return string(e)
}
