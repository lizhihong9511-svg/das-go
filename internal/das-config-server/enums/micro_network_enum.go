package enums

// RegulationTargetEnum 调控目标枚举
type RegulationTargetEnum struct {
	Code string
	Desc string
}

var (
	// 储能目标
	STORAGE_TARGET = RegulationTargetEnum{Code: "STORAGE_TARGET", Desc: "储能功率<0"}
	// 交换功率目标
	SWITCH_TARGET = RegulationTargetEnum{Code: "SWITCH_TARGET", Desc: "交换功率0"}
)

// GetAllRegulationTargetEnums 获取所有调控目标枚举
func GetAllRegulationTargetEnums() []RegulationTargetEnum {
	return []RegulationTargetEnum{STORAGE_TARGET, SWITCH_TARGET}
}

// GetRegulationTargetDesc 根据编码获取描述
func GetRegulationTargetDesc(code string) string {
	enumMap := map[string]string{
		STORAGE_TARGET.Code: STORAGE_TARGET.Desc,
		SWITCH_TARGET.Code:  SWITCH_TARGET.Desc,
	}

	if desc, exists := enumMap[code]; exists {
		return desc
	}

	return "未知调控目标"
}

// RegulationResourceEnum 调控资源枚举
type RegulationResourceEnum struct {
	Code string
	Desc string
}

var (
	// 光伏
	REGULATION_RESOURCE_PHOTOVOLTAIC = RegulationResourceEnum{Code: "PHOTOVOLTAIC", Desc: "光伏"}
	// 储能
	REGULATION_RESOURCE_STORAGE = RegulationResourceEnum{Code: "STORAGE", Desc: "储能"}
	// 沼气
	REGULATION_RESOURCE_BIOMASS = RegulationResourceEnum{Code: "BIOMASS", Desc: "沼气"}
	// 可调负荷
	REGULATION_RESOURCE_SWITCH = RegulationResourceEnum{Code: "SWITCH", Desc: "可调负荷"}
	// 市电
	REGULATION_RESOURCE_ELECTRICITY = RegulationResourceEnum{Code: "ELECTRICITY", Desc: "市电"}
)

// GetAllRegulationResourceEnums 获取所有调控资源枚举
func GetAllRegulationResourceEnums() []RegulationResourceEnum {
	return []RegulationResourceEnum{REGULATION_RESOURCE_PHOTOVOLTAIC, REGULATION_RESOURCE_STORAGE, REGULATION_RESOURCE_BIOMASS, REGULATION_RESOURCE_SWITCH, REGULATION_RESOURCE_ELECTRICITY}
}

// GetRegulationResourceDesc 根据编码获取描述
func GetRegulationResourceDesc(code string) string {
	enumMap := map[string]string{
		REGULATION_RESOURCE_PHOTOVOLTAIC.Code: REGULATION_RESOURCE_PHOTOVOLTAIC.Desc,
		REGULATION_RESOURCE_STORAGE.Code:      REGULATION_RESOURCE_STORAGE.Desc,
		REGULATION_RESOURCE_BIOMASS.Code:      REGULATION_RESOURCE_BIOMASS.Desc,
		REGULATION_RESOURCE_SWITCH.Code:       REGULATION_RESOURCE_SWITCH.Desc,
		REGULATION_RESOURCE_ELECTRICITY.Code:  REGULATION_RESOURCE_ELECTRICITY.Desc,
	}

	if desc, exists := enumMap[code]; exists {
		return desc
	}

	return "未知可调资源"
}

// TargetStatusEnum 目标状态枚举
type TargetStatusEnum struct {
	Code string
	Desc string
}

var (
	// 放电
	TARGET_STATUS_DISCHARGE = TargetStatusEnum{Code: "DISCHARGE", Desc: "放电"}
	// 充电
	TARGET_STATUS_CHARGE = TargetStatusEnum{Code: "CHARGE", Desc: "充电"}
	// 下调
	TARGET_STATUS_DOWN = TargetStatusEnum{Code: "DOWN", Desc: "下调"}
	// 上调
	TARGET_STATUS_UP = TargetStatusEnum{Code: "UP", Desc: "上调"}
)

// GetAllTargetStatusEnums 获取所有目标状态枚举
func GetAllTargetStatusEnums() []TargetStatusEnum {
	return []TargetStatusEnum{TARGET_STATUS_DISCHARGE, TARGET_STATUS_CHARGE, TARGET_STATUS_DOWN, TARGET_STATUS_UP}
}

// GetTargetStatusDesc 根据编码获取描述
func GetTargetStatusDesc(code string) string {
	enumMap := map[string]string{
		TARGET_STATUS_DISCHARGE.Code: TARGET_STATUS_DISCHARGE.Desc,
		TARGET_STATUS_CHARGE.Code:    TARGET_STATUS_CHARGE.Desc,
		TARGET_STATUS_DOWN.Code:      TARGET_STATUS_DOWN.Desc,
		TARGET_STATUS_UP.Code:        TARGET_STATUS_UP.Desc,
	}

	if desc, exists := enumMap[code]; exists {
		return desc
	}

	return "未知目标状态"
}

// PriorityEnum 优先级枚举
type PriorityEnum struct {
	Code  int
	Label string
}

var (
	// 优先级最高
	PRIORITY_MAX = PriorityEnum{Code: 0, Label: "最高"}
	// 优先级高
	PRIORITY_HIGH = PriorityEnum{Code: 1, Label: "高"}
	// 优先级中
	PRIORITY_MIDDLE = PriorityEnum{Code: 2, Label: "中"}
	// 优先级最低
	PRIORITY_MIN = PriorityEnum{Code: 3, Label: "低"}
)

// GetAllPriorityEnums 获取所有优先级枚举
func GetAllPriorityEnums() []PriorityEnum {
	return []PriorityEnum{PRIORITY_MAX, PRIORITY_HIGH, PRIORITY_MIDDLE, PRIORITY_MIN}
}

// GetPriorityLabel 根据编码获取标签
func GetPriorityLabel(code int) string {
	enumMap := map[int]string{
		PRIORITY_MAX.Code:    PRIORITY_MAX.Label,
		PRIORITY_HIGH.Code:   PRIORITY_HIGH.Label,
		PRIORITY_MIDDLE.Code: PRIORITY_MIDDLE.Label,
		PRIORITY_MIN.Code:    PRIORITY_MIN.Label,
	}

	if label, exists := enumMap[code]; exists {
		return label
	}

	return "未知优先级"
}

// RunTypeEnum 运行类型枚举
type RunTypeEnum struct {
	Code string
	Desc string
}

var (
	// 充电
	RunType_CHARGING = RunTypeEnum{Code: "CHARGING", Desc: "充电"}
	// 放电
	RunType_DISCHARGING = RunTypeEnum{Code: "DISCHARGING", Desc: "放电"}
	// 空闲
	RunType_FREE = RunTypeEnum{Code: "FREE", Desc: "空闲"}
)

// GetAllRunTypeEnums 获取所有运行类型枚举
func GetAllRunTypeEnums() []RunTypeEnum {
	return []RunTypeEnum{RunType_CHARGING, RunType_DISCHARGING, RunType_FREE}
}

// GetRunTypeDesc 根据编码获取描述
func GetRunTypeDesc(code string) string {
	enumMap := map[string]string{
		RunType_CHARGING.Code:    RunType_CHARGING.Desc,
		RunType_DISCHARGING.Code: RunType_DISCHARGING.Desc,
		RunType_FREE.Code:        RunType_FREE.Desc,
	}

	if desc, exists := enumMap[code]; exists {
		return desc
	}

	return "未知运行类型"
}
