package equipment_type_enum

// EquipmentTypeEnum 设备类型枚举
type EquipmentTypeEnum string

const (
	// TRANSFORMER 变压器
	TRANSFORMER EquipmentTypeEnum = "TRANSFORMER"

	// NORMAL_LOAD 负荷
	NORMAL_LOAD EquipmentTypeEnum = "NORMAL_LOAD"

	// BREAKER 断路器
	BREAKER EquipmentTypeEnum = "BREAKER"

	// PHOTOVOLTAIC 光伏
	PHOTOVOLTAIC EquipmentTypeEnum = "PHOTOVOLTAIC"

	// BIOGAS 沼气
	BIOGAS EquipmentTypeEnum = "BIOGAS"

	// STORAGE 储能
	STORAGE EquipmentTypeEnum = "STORAGE"

	// CHARGING 充电枪
	CHARGING EquipmentTypeEnum = "CHARGING"

	// DIESEL 油机（柴油发电机）
	// TODO 台账模板尚未上线，10019 为临时编码，正式编码确认后仅需修改 allTypes 中的取值
	DIESEL EquipmentTypeEnum = "DIESEL"

	// QYCOMMBOARD 柔直装置
	QYCOMMBOARD EquipmentTypeEnum = "QYCOMMBOARD"

	// WIND 风机
	WIND EquipmentTypeEnum = "WIND"

	// SCU_APP SCU可视化APP
	SCU_APP EquipmentTypeEnum = "SCU_APP"

	// HVDC_FLEXANA 柔直APP
	HVDC_FLEXANA EquipmentTypeEnum = "HVDC_FLEXANA"
)

var allTypes = map[EquipmentTypeEnum]int{
	TRANSFORMER:  10001,
	NORMAL_LOAD:  10006,
	BREAKER:      10007,
	PHOTOVOLTAIC: 10012,
	BIOGAS:       10013,
	STORAGE:      10014,
	CHARGING:     10017,
	DIESEL:       10019,
	QYCOMMBOARD:  100002,
	WIND:         10011,
	SCU_APP:      100090,
	HVDC_FLEXANA: 100118,
}

// GetEquipmentTypeLabel 获取设备类型枚举对应的数据库标签值
func (e EquipmentTypeEnum) GetEquipmentTypeLabel() int {

	if label, ok := allTypes[e]; ok {
		return label
	}
	return 0
}

// GetAllEquipmentTypeLabels 获取所有设备类型枚举的标签值列表
func GetAllEquipmentTypeLabels() []int {
	labels := make([]int, 0, len(allTypes))
	for _, t := range allTypes { // 相当于 stream()
		labels = append(labels, t) // 相当于 map(getLabel)
	}
	return labels
}
