package error_type_enum

type ErrorTypeEnum struct {
	Label       string
	Description string
	Name        string
}

var (
	PTOV_ALM     = ErrorTypeEnum{Label: "PTOV_Alm", Description: "过压告警", Name: "过电压"}
	PTUV_ALM     = ErrorTypeEnum{Label: "PTUV_Alm", Description: "欠压告警", Name: "低电压"}
	IMBNGA_ALM   = ErrorTypeEnum{Label: "ImbNgA_Alm", Description: "电流不平衡", Name: "三相不平衡"}
	POWEROFF_ALM = ErrorTypeEnum{Label: "PowerOff_Alm", Description: "停电告警", Name: "停电"}
)

// GetEnumByLabel 根据标签获取错误类型枚举
func GetEnumByLabel(label string) *ErrorTypeEnum {
	switch label {
	case "PTOV_Alm":
		return &PTOV_ALM
	case "PTUV_Alm":
		return &PTUV_ALM
	case "ImbNgA_Alm":
		return &IMBNGA_ALM
	case "PowerOff_Alm":
		return &POWEROFF_ALM
	default:
		return nil
	}
}
