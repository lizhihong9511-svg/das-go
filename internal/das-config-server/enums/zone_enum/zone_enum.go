package zone_enum

// 预定义的区域标识枚举值
type ZoneEnum struct {
	Label string
}

// 预定义的区域标识枚举值
var (
	one    = ZoneEnum{Label: "zone-1"}             // 一区
	three  = ZoneEnum{Label: "zone-3"}             // 三区
	secure = ZoneEnum{Label: "zone-secure-access"} // 安全接入区
)

// GetByLabel 根据 label 值查询枚举
func GetByLabel(label string) *ZoneEnum {
	if label == "" {
		return nil
	}
	if label == "zone-1" {
		return &one
	} else if label == "zone-3" {
		return &three
	} else if label == "zone-secure-access" {
		return &secure
	}
	return nil
}
