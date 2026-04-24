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

	// QYCOMMBOARD 柔直装置
	QYCOMMBOARD EquipmentTypeEnum = "QYCOMMBOARD"

	// WIND 风机
	WIND EquipmentTypeEnum = "WIND"

	// SCU_APP SCU可视化APP
	SCU_APP EquipmentTypeEnum = "SCU_APP"

	// HVDC_FLEXANA 柔直APP
	HVDC_FLEXANA EquipmentTypeEnum = "HVDC_FLEXANA"
)
