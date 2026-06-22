package enums

// ResourceType 资源类型枚举
type ResourceType string

const (
	ResourceTypePV               ResourceType = "PV"                // 光伏
	ResourceTypeBiogas           ResourceType = "BIOGAS"            // 沼气
	ResourceTypeEnergyStorage    ResourceType = "ENERGY_STORAGE"    // 储能
	ResourceTypeControllableLoad ResourceType = "CONTROLLABLE_LOAD" // 可控负荷
	ResourceTypeGrid             ResourceType = "GRID"              // 电网
)

// ResourceTypeDescriptionMap 资源类型到中文描述的映射
var ResourceTypeDescriptionMap = map[ResourceType]string{
	ResourceTypePV:               "光伏",
	ResourceTypeBiogas:           "沼气",
	ResourceTypeEnergyStorage:    "储能",
	ResourceTypeControllableLoad: "可控负荷",
	ResourceTypeGrid:             "电网",
}

// Description 获取资源类型的中文描述
func (r ResourceType) Description() string {
	if desc, ok := ResourceTypeDescriptionMap[r]; ok {
		return desc
	}
	return string(r)
}
