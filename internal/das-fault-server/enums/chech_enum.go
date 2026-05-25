package enums

/**
* @author yangzhao
* @version 1.0
* Create by 2026/5/25 14:41
* @description:  策略总览页面是否校核与调试枚举
 */

type CheckEnum string

const (
	CheckEnumYes CheckEnum = "YES" // 已校核
	CheckEnumNo  CheckEnum = "NO"  // 未校核
)

func (e CheckEnum) String() string {
	switch e {
	case CheckEnumYes:
		return "已校核"
	case CheckEnumNo:
		return "未校核"
	default:
		return "未知状态"
	}
}

func (e CheckEnum) MarshalJSON() ([]byte, error) {
	return []byte(`"` + string(e) + `"`), nil
}
