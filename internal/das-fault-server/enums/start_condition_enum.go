package enums

/**
 * @author lizhihong
 * @description 馈线自动化启动条件枚举
 * @date 2023-10-21
 */

// StartConditionEnum 馈线自动化启动条件枚举
type StartConditionEnum string

// 枚举常量定义
const (
	StartConditionTripProtect   StartConditionEnum = "TRIP_PROTECT"    // 跳闸+保护
	StartConditionTripCloseTrip StartConditionEnum = "TRIP_CLOSE_TRIP" // 跳闸+合+跳闸
	StartConditionTripOnly      StartConditionEnum = "TRIP_ONLY"       // 跳闸
	StartConditionTripAccident  StartConditionEnum = "TRIP_ACCIDENT"   // 跳闸+事故总
)

// String 获取中文描述
func (e StartConditionEnum) String() string {
	switch e {
	case StartConditionTripProtect:
		return "跳闸+保护"
	case StartConditionTripCloseTrip:
		return "跳闸+合+跳闸"
	case StartConditionTripOnly:
		return "跳闸"
	case StartConditionTripAccident:
		return "跳闸+事故总"
	default:
		return "未知启动条件"
	}
}
