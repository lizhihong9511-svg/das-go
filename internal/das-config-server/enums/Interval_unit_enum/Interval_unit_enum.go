package Interval_unit_enum

// IntervalUnitEnum 时间间隔单位枚举
type IntervalUnitEnum string

// 预定义的时间间隔单位枚举值
const (
	HOUR    IntervalUnitEnum = "HOUR"
	MINUTES IntervalUnitEnum = "MINUTES"
)

// GetAllIntervalUnits 获取所有时间间隔单位
func GetAllIntervalUnits() []IntervalUnitEnum {
	return []IntervalUnitEnum{
		HOUR,
		MINUTES,
	}
}

// GetByValue 根据值获取时间间隔单位
func GetByValue(value string) (*IntervalUnitEnum, bool) {
	for _, unit := range GetAllIntervalUnits() {
		if string(unit) == value {
			return &unit, true
		}
	}
	return nil, false
}

// IsValid 验证时间间隔单位是否有效
func IsValid(value string) bool {
	_, ok := GetByValue(value)
	return ok
}

// String 转换为字符串
func (u IntervalUnitEnum) String() string {
	return string(u)
}

// GetDesc 获取描述
func (u IntervalUnitEnum) GetDesc() string {
	switch u {
	case HOUR:
		return "小时"
	case MINUTES:
		return "分钟"
	default:
		return "未知"
	}
}
