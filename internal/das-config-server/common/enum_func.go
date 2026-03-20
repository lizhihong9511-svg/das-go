package common

// EnumFuncUtil 枚举工具类
type EnumFuncUtil struct{}

// NewEnumFuncUtil 创建新的 EnumFuncUtil 实例
func NewEnumFuncUtil() *EnumFuncUtil {
	return &EnumFuncUtil{}
}

func (u *EnumFuncUtil) GetElectricityUserTypeName(typeValue int64) string {
	switch typeValue {
	case 1:
		return "普通用户"
	case 2:
		return "光伏用户"
	case 3:
		return "储能用户"
	case 4:
		return "充电桩用户"
	case 43:
		return "负荷用户"
	default:
		return "未知类型"
	}
}
