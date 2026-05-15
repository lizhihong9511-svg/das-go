package dataquery_api

// StrategyMonitorVO :
type StrategyMonitorVO struct {
	// PowerAreaMrid 微网id
	PowerAreaMrid string `json:"powerAreaMrid"`
	// StrategyId 策略id
	StrategyId string `json:"strategyId"`
	// TimePeriod 时间段
	TimePeriod string `json:"timePeriod"`
	// RegulationTarget 调控目标
	RegulationTarget string `json:"regulationTarget"`
	// RealTimeLoad 实时负荷
	RealTimeLoad *float64 `json:"realTimeLoad"`
	// TransformerPower 变压器功率
	TransformerPower *float64 `json:"transformerPower"`
	// PhotovoltaicTotal 光伏总
	PhotovoltaicTotal *float64 `json:"photovoltaicTotal"`
	// StorageTotal 储能总
	StorageTotal *float64 `json:"storageTotal"`
	// BiomassTotal 沼气总
	BiomassTotal *float64 `json:"biomassTotal"`
	// EconomicStrategyInfoVos 实时策略及详情
	EconomicStrategyInfoVos []*EconomicStrategyInfoVo `json:"economicStrategyInfoVos"`
}

// EconomicStrategyInfoVo :
type EconomicStrategyInfoVo struct {
	// Id id
	Id string `json:"id"`
	// StrategyId 经济策略id
	StrategyId string `json:"strategyId"`
	// RegulationResource 调控资源
	RegulationResource string `json:"regulationResource"`
	// TargetStatus 目标状态
	TargetStatus string `json:"targetStatus"`
	// ActualStatus 实际状态
	ActualStatus string `json:"actualStatus"`
	// ActualPower 实际功率
	ActualPower *float64 `json:"actualPower"`
	// Priority 优先级
	Priority string `json:"priority"`
}

// MicroPowerVO :
type MicroPowerVO struct {
	// DayGeneration 当日发电量
	DayGeneration *float64 `json:"dayGeneration"`
	// DayGenerationIncome 当日发电量收益
	DayGenerationIncome *float64 `json:"dayGenerationIncome"`
	// DayUpNetwork 当日上网量
	DayUpNetwork *float64 `json:"dayUpNetwork"`
	// DayUpNetworkIncome 当日上网收益
	DayUpNetworkIncome *float64 `json:"dayUpNetworkIncome"`
	// DayBuyNetwork 当日购电量/下网量
	DayBuyNetwork *float64 `json:"dayBuyNetwork"`
	// DayBuyNetworkCost 当日购电量/下网成本
	DayBuyNetworkCost *float64 `json:"dayBuyNetworkCost"`
	// DayTotalPower 当日总用电量
	DayTotalPower *float64 `json:"dayTotalPower"`
	// DayTotalPowerCost 当日总用电成本
	DayTotalPowerCost *float64 `json:"dayTotalPowerCost"`
	// DayAveragePower 用电均价
	DayAveragePower *float64 `json:"dayAveragePower"`
	// DayPhotovoltaicGeneration 当日光伏发电量
	DayPhotovoltaicGeneration *float64 `json:"dayPhotovoltaicGeneration"`
	// DayPhotovoltaicCarbonEmission 当日光伏碳减排量
	DayPhotovoltaicCarbonEmission *float64 `json:"dayPhotovoltaicCarbonEmission"`
	// DayGasGeneration 当日沼气发电量
	DayGasGeneration *float64 `json:"dayGasGeneration"`
	// DayGasCarbonEmission 当日沼气碳减排量
	DayGasCarbonEmission *float64 `json:"dayGasCarbonEmission"`
	// TotalGasGeneration 累计沼气发电量
	TotalGasGeneration *float64 `json:"totalGasGeneration"`
	// TotalGasCarbonEmission 累计沼气碳减排量
	TotalGasCarbonEmission *float64 `json:"totalGasCarbonEmission"`
	// TotalPhotovoltaicGeneration 累计光伏发电量
	TotalPhotovoltaicGeneration *float64 `json:"totalPhotovoltaicGeneration"`
	// TotalPhotovoltaicCarbonEmission 累计光伏碳减排量
	TotalPhotovoltaicCarbonEmission *float64 `json:"totalPhotovoltaicCarbonEmission"`
}

// NetworkDataVO : 微电网实时数据VO对象
type NetworkDataVO struct {
	// PhotovoltaicPac 光伏功率
	PhotovoltaicPac *float64 `json:"photovoltaicPac"`
	// PhotovoltaicRatePac 光伏额定功率
	PhotovoltaicRatePac *float64 `json:"photovoltaicRatePac"`
	// StoragePac 储能功率
	StoragePac *float64 `json:"storagePac"`
	// StorageSoc 储能SOC
	StorageSoc *float64 `json:"storageSoc"`
	// StorageRatePac 储能额定功率
	StorageRatePac *float64 `json:"storageRatePac"`
	// LoadPac 可控负荷功率
	LoadPac *float64 `json:"loadPac"`
	// LoadMinPac 可控负荷最小功率
	LoadMinPac *float64 `json:"loadMinPac"`
	// LoadMaxPac 可控负荷最大功率
	LoadMaxPac *float64 `json:"loadMaxPac"`
	// BiogasPac 沼气功率
	BiogasPac *float64 `json:"biogasPac"`
	// BiogasRatePac 沼气额定功率
	BiogasRatePac *float64 `json:"biogasRatePac"`
	// TransformerPac 配变功率
	TransformerPac *float64 `json:"transformerPac"`
}

// RealTimeDataVO : 微网实时数据VO对象
type RealTimeDataVO struct {
	// PhotovoltaicPac 光伏功率
	PhotovoltaicPac *float64 `json:"photovoltaicPac"`
	// WindPac 风电功率
	WindPac *float64 `json:"windPac"`
	// StoragePac 储能功率
	StoragePac *float64 `json:"storagePac"`
	// LoadPac 负荷功率
	LoadPac *float64 `json:"loadPac"`
	// ChargeState 剩余电量
	ChargeState *float64 `json:"chargeState"`
	// TimeState 剩余时间
	TimeState *float64 `json:"timeState"`
	// ChargingPac 充电桩功率
	ChargingPac *float64 `json:"chargingPac"`
	// BiogasPac 沼气功率
	BiogasPac *float64 `json:"biogasPac"`
	// TransformerPac 交换功率
	TransformerPac *float64 `json:"transformerPac"`
}

// YxStatusVO : 遥信状态
type YxStatusVO struct {
	// Mrid mrid
	Mrid string `json:"mrid"`
	// EquipmentId 设备id
	EquipmentId string `json:"equipmentId"`
	// Value 值
	Value string `json:"value"`
}

// MonitorDataVO : 微网监视总览VO对象
type MonitorDataVO struct {
	// PhotovoltaicActive 光伏有功功率
	PhotovoltaicActive *float64 `json:"photovoltaicActive"`
	// PhotovoltaicReactive 光伏无功功率
	PhotovoltaicReactive *float64 `json:"photovoltaicReactive"`
	// PhotovoltaicElectricity 光伏日发电量
	PhotovoltaicElectricity *float64 `json:"photovoltaicElectricity"`
	// PhotovoltaicIncome 光伏当日收益
	PhotovoltaicIncome *float64 `json:"photovoltaicIncome"`
	// BiogasActive 沼气有功功率
	BiogasActive *float64 `json:"biogasActive"`
	// BiogasReactive 沼气无功功率
	BiogasReactive *float64 `json:"biogasReactive"`
	// BiogasElectricity 沼气日发电量
	BiogasElectricity *float64 `json:"biogasElectricity"`
	// BiogasIncome 沼气当日收益
	BiogasIncome *float64 `json:"biogasIncome"`
	// WindActive 风电有功功率
	WindActive *float64 `json:"windActive"`
	// WindReactive 风电无功功率
	WindReactive *float64 `json:"windReactive"`
	// WindElectricity 风电日发电量
	WindElectricity *float64 `json:"windElectricity"`
	// StorageMode 储能工作模式
	StorageMode string `json:"storageMode"`
	// StoragePower 储能充电、放电功率
	StoragePower *float64 `json:"storagePower"`
	// StorageElectricity 储能日发电量
	StorageElectricity *float64 `json:"storageElectricity"`
	// StorageDownElectricity 储能日放电量
	StorageDownElectricity *float64 `json:"storageDownElectricity"`
	// ChargingMode 充电桩工作模式
	ChargingMode string `json:"chargingMode"`
	// ChargingPower 充电桩充电功率
	ChargingPower *float64 `json:"chargingPower"`
	// ChargingElectricity 充电桩日充电量
	ChargingElectricity *float64 `json:"chargingElectricity"`
	// LoadPower 负荷功率
	LoadPower *float64 `json:"loadPower"`
	// LoadElectricity 负荷日用电量
	LoadElectricity *float64 `json:"loadElectricity"`
	// ExchangePower 公共电网交换功率（交换功率）
	ExchangePower *float64 `json:"exchangePower"`
	// UpElectricity 公共电网网供电量（上网电量）
	UpElectricity *float64 `json:"upElectricity"`
	// DownElectricity 下网电量
	DownElectricity *float64 `json:"downElectricity"`
	// Rate 新能源占比
	Rate *float64 `json:"rate"`
	// Range 可调能力
	Range *RangeDataVO `json:"range"`
	// ChargeState 剩余电量
	ChargeState *float64 `json:"chargeState"`
	// TimeState 剩余时间
	TimeState *float64 `json:"timeState"`
	// ControlLoad 可控负荷
	ControlLoad *float64 `json:"controlLoad"`
	// ControlLoadElectricity 可控负荷日用电量
	ControlLoadElectricity *float64 `json:"controlLoadElectricity"`
}
