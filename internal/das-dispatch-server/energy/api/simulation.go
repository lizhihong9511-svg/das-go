package api

// PowerValueDTO 功率值DTO
type PowerValueDTO struct {
	Time  string  `json:"time"`  // 时间
	Value float64 `json:"value"` // 值
}

// SimulationReqDTO 模拟请求DTO
type SimulationReqDTO struct {
	AreaId        string           `json:"areaId"`        // 区域ID
	LoadList      []*PowerValueDTO `json:"loadList"`      // 负荷数据列表
	PvList        []*PowerValueDTO `json:"pvList"`        // 光伏数据列表
	StorageRate   float64          `json:"storageRate"`   // 储能额定功率
	LoadUpLimit   float64          `json:"loadUpLimit"`   // 负荷上限
	LoadDownLimit float64          `json:"loadDownLimit"` // 负荷下限
	BiogasRate    float64          `json:"biogasRate"`    // 沼气额定功率
	PvRate        *float64         `json:"pvRate"`        // 光伏额定功率
}

// SimulationRspDTO 模拟响应DTO
type SimulationRspDTO struct {
	PowerGeneration       float64          `json:"powerGeneration"`       // 日发电量
	PowerGenerationValue  float64          `json:"powerGenerationValue"`  // 日发电价值
	PowerSale             float64          `json:"powerSale"`             // 日售电量
	PowerSaleValue        float64          `json:"powerSaleValue"`        // 日售电价值
	PowerPurchase         float64          `json:"powerPurchase"`         // 日购电量
	PowerPurchaseValue    float64          `json:"powerPurchaseValue"`    // 日购电价值
	PowerConsumption      float64          `json:"powerConsumption"`      // 日用电量
	PowerConsumptionValue float64          `json:"powerConsumptionValue"` // 日用电成本
	MeanValue             float64          `json:"meanValue"`             // 平均用电价格
	PvGenerationDay       float64          `json:"pvGenerationDay"`       // 当日光伏发电量
	PvCarbonDay           float64          `json:"pvCarbonDay"`           // 当日光伏减碳量
	BiogasGenerationDay   float64          `json:"biogasGenerationDay"`   // 当日沼气发电量
	BiogasCarbonDay       float64          `json:"biogasCarbonDay"`       // 当日沼气减碳量
	PvGenerationSum       float64          `json:"pvGenerationSum"`       // 累计光伏发电量
	PvCarbonDaySum        float64          `json:"pvCarbonDaySum"`        // 累计光伏减碳量
	BiogasGenerationSum   float64          `json:"biogasGenerationSum"`   // 累计沼气发电量
	BiogasCarbonDaySum    float64          `json:"biogasCarbonDaySum"`    // 累计沼气减碳量
	StorageList           []*PowerValueDTO `json:"storageList"`           // 储能功率曲线
	BiogasList            []*PowerValueDTO `json:"biogasList"`            // 沼气功率曲线
	ControlList           []*PowerValueDTO `json:"controlList"`           // 可控负荷曲线
	ElectricList          []*PowerValueDTO `json:"electricList"`          // 电网功率曲线
	StoragePriceList      []*PowerValueDTO `json:"storagePriceList"`      // 储能价格曲线
	BiogasPriceList       []*PowerValueDTO `json:"biogasPriceList"`       // 沼气价格曲线
	ControlPriceList      []*PowerValueDTO `json:"controlPriceList"`      // 可控负荷价格曲线
	ElectricPriceList     []*PowerValueDTO `json:"electricPriceList"`     // 电网价格曲线
	PvPriceList           []*PowerValueDTO `json:"pvPriceList"`           // 光伏价格曲线
	LoadPriceList         []*PowerValueDTO `json:"loadPriceList"`         // 负荷价格曲线
	MeanPriceList         []*PowerValueDTO `json:"meanPriceList"`         // 均价曲线
	SumPriceList          []*PowerValueDTO `json:"sumPriceList"`          // 总价格曲线
}
