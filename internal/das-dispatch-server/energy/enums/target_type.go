package enums

// TargetType 调控目标类型枚举
type TargetType struct {
	Description string // 描述（英文标识）
	Value       string // 中文描述
	Compare     string // 比较方式
}

var (
	// StorageTarget 储能目标：储能功率<0
	StorageTarget = TargetType{
		Description: "STORAGE_TARGET",
		Value:       "储能功率<0",
		Compare:     "LE",
	}
	// SwitchTarget 交换功率目标：交换功率≤0
	SwitchTarget = TargetType{
		Description: "SWITCH_TARGET",
		Value:       "交换功率≤0",
		Compare:     "LE_EQ",
	}
)

// GetDescription 获取英文标识
func (t TargetType) GetDescription() string {
	return t.Description
}
