package system_area_type_enum

// SystemAreaTypeEnum 系统工况节点所属区域枚举
type SystemAreaTypeEnum struct {
	Value       int
	Description string
	Zone        string
}

// 预定义的系统工况节点所属区域枚举值
var (
	AREA_ONE           = SystemAreaTypeEnum{Value: 1, Description: "一区", Zone: "zone-1"}
	AREA_THREE         = SystemAreaTypeEnum{Value: 2, Description: "四区", Zone: "zone-3"} // 修改 zone-3原三区，改成四区
	SECURE_ACCESS_AREA = SystemAreaTypeEnum{Value: 3, Description: "安全接入区", Zone: "zone-secure-access"}
	UNKNOWN            = SystemAreaTypeEnum{Value: -1, Description: "区域未知", Zone: "区域未知"}
)

// GetZoneByDescription 根据描述获取区域类型
func GetZoneByDescription(description string) *SystemAreaTypeEnum {
	if description == "" {
		return &UNKNOWN
	}
	if description == "一区" {
		return &AREA_ONE
	} else if description == "四区" {
		return &AREA_THREE
	} else if description == "安全接入区" {
		return &SECURE_ACCESS_AREA
	}
	return &UNKNOWN // 未找到匹配的描述
}

// GetByZone 根据zone获取区域类型
func GetByZone(zone string) *SystemAreaTypeEnum {
	if zone == "" {
		return &UNKNOWN
	}
	if zone == "zone-1" {
		return &AREA_ONE
	} else if zone == "zone-3" {
		return &AREA_THREE
	} else if zone == "zone-secure-access" {
		return &SECURE_ACCESS_AREA
	}
	return &UNKNOWN // 未找到匹配的 zone
}
