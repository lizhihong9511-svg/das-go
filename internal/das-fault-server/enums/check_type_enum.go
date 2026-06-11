package enums

/**
* @author yangzhao
* @version 1.0
* Create by 2026/5/26
* @description:  校核类型枚举
 */

type CheckTypeEnum string

const (
	CheckTypeEnumTest    CheckTypeEnum = "TEST"    // 调试
	CheckTypeEnumDriving CheckTypeEnum = "DRIVING" // 传动
)

func (e CheckTypeEnum) String() string {
	switch e {
	case CheckTypeEnumTest:
		return "调试"
	case CheckTypeEnumDriving:
		return "传动"
	default:
		return "未知类型"
	}
}

func (e CheckTypeEnum) MarshalJSON() ([]byte, error) {
	return []byte(`"` + string(e) + `"`), nil
}
