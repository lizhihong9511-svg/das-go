package mrid_type_enum

// MridTypeEnum mridType的枚举类
type MridTypeEnum struct {
	Type    int
	Code    string
	Message string
}

// 预定义的mridType枚举值
var (
	SYS             = MridTypeEnum{Type: 0, Code: "0", Message: "系统事件"}
	YX              = MridTypeEnum{Type: 1, Code: "1", Message: "遥信"}
	YC              = MridTypeEnum{Type: 2, Code: "2", Message: "遥测"}
	YK              = MridTypeEnum{Type: 3, Code: "3", Message: "遥控"}
	DD              = MridTypeEnum{Type: 4, Code: "4", Message: "电度"}
	SETTINGS        = MridTypeEnum{Type: 5, Code: "5", Message: "设置"}
	LOGICAL_COMPUTE = MridTypeEnum{Type: 6, Code: "6", Message: "逻辑计算"}
	TJ              = MridTypeEnum{Type: 7, Code: "7", Message: "统计"}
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

// GetCode 获取代码
func (e *MridTypeEnum) GetCode() string {
	return e.Code
}
