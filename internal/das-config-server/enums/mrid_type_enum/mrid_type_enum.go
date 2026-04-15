package mrid_type_enum

// MridTypeEnum mridType的枚举类
type MridTypeEnum struct {
	Type    int
	Message string
}

// 预定义的mridType枚举值
var (
	SYS             = MridTypeEnum{Type: 0, Message: "系统事件"}
	YX              = MridTypeEnum{Type: 1, Message: "遥信"}
	YC              = MridTypeEnum{Type: 2, Message: "遥测"}
	YK              = MridTypeEnum{Type: 3, Message: "遥控"}
	DD              = MridTypeEnum{Type: 4, Message: "电度"}
	SETTINGS        = MridTypeEnum{Type: 5, Message: "设置"}
	LOGICAL_COMPUTE = MridTypeEnum{Type: 6, Message: "逻辑计算"}
	TJ              = MridTypeEnum{Type: 7, Message: "统计"}
)

// GetMridTypeEnumByType 通过类型获取对应的枚举类
func GetMridTypeEnumByType(typeVal int) *MridTypeEnum {
	enumValues := []MridTypeEnum{SYS, YX, YC, YK, DD, SETTINGS, LOGICAL_COMPUTE, TJ}
	for _, e := range enumValues {
		if e.Type == typeVal {
			return &e
		}
	}
	return nil
}

// GetType 获取类型
func (e *MridTypeEnum) GetType() int {
	return e.Type
}

// GetMessage 获取消息
func (e *MridTypeEnum) GetMessage() string {
	return e.Message
}
