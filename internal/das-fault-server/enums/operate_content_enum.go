package enums

/**
 * @author yangdingming
 * @description 开关开合类枚举
 */

// OperateContentEnum 开关操作内容枚举
type OperateContentEnum int

const (
	OperateContentOpen     OperateContentEnum = 0 // 分闸
	OperateContentClose    OperateContentEnum = 1 // 合闸
	OperateContentShut     OperateContentEnum = 2 // 闭锁
	OperateContentFaultPro OperateContentEnum = 3 // 过流动作
)

// String 获取中文描述
func (e OperateContentEnum) String() string {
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
		return "未知操作"
	}
}

// Value 获取枚举整数值
func (e OperateContentEnum) Value() int {
	return int(e)
}

// Desc 获取中文描述（与String一致）
func (e OperateContentEnum) Desc() string {
	return e.String()
}
