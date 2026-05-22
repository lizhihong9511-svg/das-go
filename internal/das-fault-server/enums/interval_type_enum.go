package enums

/**
 * @author wangshuo1
 * @time 2026/5/21 13:53
 * @desc
 * @version 1.0
 */

// IntervalTypeEnum 区间类型枚举
type IntervalTypeEnum string

// 枚举常量
const (
	IntervalTypePowerSide IntervalTypeEnum = "POWER_SIDE" // 电源侧
	IntervalTypeLoadSide  IntervalTypeEnum = "LOAD_SIDE"  // 负荷侧
)

// String 获取中文描述
func (i IntervalTypeEnum) String() string {
	switch i {
	case IntervalTypePowerSide:
		return "电源侧"
	case IntervalTypeLoadSide:
		return "负荷侧"
	default:
		return "未知类型"
	}
}
