package api

// ColdStartModelQueryDTO 冷启动模型参数列表 / 分页查询条件。
type ColdStartModelQueryDTO struct {
	// Page 页码，从 1 开始；为空时按 1 处理。
	Page int64 `json:"page" form:"page"`
	// Rows 每页行数；为空或非正数时按 20 处理。
	Rows int64 `json:"rows" form:"rows"`
	// Name 参数名称，模糊匹配。
	Name string `json:"name" form:"name"`
	// ModelType 模型类型：Photovoltaic / Load；为空表示不限类型。
	ModelType string `json:"modelType" form:"modelType"`
	// Mrid 预测对象台账 mrid，精确匹配。
	Mrid string `json:"mrid" form:"mrid"`
	// RadioAreaMrid 台区 mrid，精确匹配。
	RadioAreaMrid string `json:"radioAreaMrid" form:"radioAreaMrid"`
	// Available 是否可用：1 可用 / 0 不可用；为空表示不限。
	Available *int `json:"available" form:"available"`
}

// ColdStartModelSaveDTO 冷启动模型参数新增 / 修改入参。
//
// 数值字段统一使用指针，用于严格区分"未传（不更新）"与"传 0（要写 0）"。
// 光伏参数与负荷参数共用本结构体，由 modelType 决定实际生效的字段集合。
type ColdStartModelSaveDTO struct {
	// ID 修改时必填，新增时忽略。
	ID string `json:"id" form:"id"`
	// Name 参数名称，必填。
	Name string `json:"name" form:"name"`
	// ModelType 模型类型：Photovoltaic 光伏 / Load 负荷，必填。
	ModelType string `json:"modelType" form:"modelType"`
	// Mrid 预测对象台账 mrid（设备 / 电站），与 RadioAreaMrid 至少填其一。
	Mrid string `json:"mrid" form:"mrid"`
	// RadioAreaMrid 台区 mrid。
	RadioAreaMrid string `json:"radioAreaMrid" form:"radioAreaMrid"`
	// Description 描述；指针语义：nil 表示不更新（保留原值），传 "" 表示显式清空。
	Description *string `json:"description" form:"description"`
	// Available 是否可用：1 可用 / 0 不可用；为空时新增默认可用（1）、修改时保留原值。
	Available *int32 `json:"available" form:"available"`

	// ---------- 光伏（PVWatts 物理模型）参数 ----------

	// Longitude 经度（-180 ~ 180）。
	Longitude *float64 `json:"longitude" form:"longitude"`
	// Latitude 纬度（-90 ~ 90）。
	Latitude *float64 `json:"latitude" form:"latitude"`
	// InstallCapacity 装机容量（kWp），必填且 > 0。
	InstallCapacity *float64 `json:"installCapacity" form:"installCapacity"`
	// TiltAngle 组件倾角（0 ~ 90）。
	TiltAngle *float64 `json:"tiltAngle" form:"tiltAngle"`
	// AzimuthAngle 方位角（0 ~ 360）。
	AzimuthAngle *float64 `json:"azimuthAngle" form:"azimuthAngle"`
	// AtmosphericTransmittance 大气透过率（0 ~ 1）。
	AtmosphericTransmittance *float64 `json:"atmosphericTransmittance" form:"atmosphericTransmittance"`
	// PowerTempCoefficient 功率温度系数（%/℃，通常为负）。
	PowerTempCoefficient *float64 `json:"powerTempCoefficient" form:"powerTempCoefficient"`
	// SystemLossRate 系统损耗率（0 ~ 1）。
	SystemLossRate *float64 `json:"systemLossRate" form:"systemLossRate"`
	// BaselinePeakRatio 基线峰值出力比（0 ~ 1）。
	BaselinePeakRatio *float64 `json:"baselinePeakRatio" form:"baselinePeakRatio"`

	// ---------- 负荷参数 ----------

	// RatedPower 负荷总额定功率（kW），必填且 > 0。
	RatedPower *float64 `json:"ratedPower" form:"ratedPower"`
	// CoincidenceFactor 同时系数（0 ~ 1），必填。
	CoincidenceFactor *float64 `json:"coincidenceFactor" form:"coincidenceFactor"`
	// WorkdayFactor 工作日系数，必填且 > 0。
	WorkdayFactor *float64 `json:"workdayFactor" form:"workdayFactor"`
	// TempSensitivity 温度敏感系数，必填（可为负）。
	TempSensitivity *float64 `json:"tempSensitivity" form:"tempSensitivity"`
	// TempBaseline 温度基线（℃），必填。
	TempBaseline *float64 `json:"tempBaseline" form:"tempBaseline"`
}

// ColdStartModelVO 冷启动模型参数响应结构。
type ColdStartModelVO struct {
	// ID 主键。
	ID string `json:"id"`
	// Name 参数名称。
	Name string `json:"name"`
	// ModelType 模型类型：Photovoltaic / Load。
	ModelType string `json:"modelType"`
	// Mrid 预测对象台账 mrid。
	Mrid string `json:"mrid"`
	// RadioAreaMrid 台区 mrid。
	RadioAreaMrid string `json:"radioAreaMrid"`
	// Description 描述。
	Description string `json:"description"`
	// Available 是否可用：1 可用 / 0 不可用。
	Available int `json:"available"`

	// ---------- 光伏（PVWatts 物理模型）参数 ----------

	// Longitude 经度。
	Longitude *float64 `json:"longitude"`
	// Latitude 纬度。
	Latitude *float64 `json:"latitude"`
	// InstallCapacity 装机容量（kWp）。
	InstallCapacity *float64 `json:"installCapacity"`
	// TiltAngle 组件倾角（度）。
	TiltAngle *float64 `json:"tiltAngle"`
	// AzimuthAngle 方位角（度）。
	AzimuthAngle *float64 `json:"azimuthAngle"`
	// AtmosphericTransmittance 大气透过率。
	AtmosphericTransmittance *float64 `json:"atmosphericTransmittance"`
	// PowerTempCoefficient 功率温度系数（%/℃）。
	PowerTempCoefficient *float64 `json:"powerTempCoefficient"`
	// SystemLossRate 系统损耗率。
	SystemLossRate *float64 `json:"systemLossRate"`
	// BaselinePeakRatio 基线峰值出力比。
	BaselinePeakRatio *float64 `json:"baselinePeakRatio"`

	// ---------- 负荷参数 ----------

	// RatedPower 负荷总额定功率（kW）。
	RatedPower *float64 `json:"ratedPower"`
	// CoincidenceFactor 同时系数。
	CoincidenceFactor *float64 `json:"coincidenceFactor"`
	// WorkdayFactor 工作日系数。
	WorkdayFactor *float64 `json:"workdayFactor"`
	// TempSensitivity 温度敏感系数。
	TempSensitivity *float64 `json:"tempSensitivity"`
	// TempBaseline 温度基线（℃）。
	TempBaseline *float64 `json:"tempBaseline"`

	// ---------- 审计 ----------

	CreateTime      string `json:"createTime"`
	CreateTimeStamp int64  `json:"createTimeStamp"`
	UpdateTime      string `json:"updateTime"`
	UpdateTimeStamp int64  `json:"updateTimeStamp"`
}
