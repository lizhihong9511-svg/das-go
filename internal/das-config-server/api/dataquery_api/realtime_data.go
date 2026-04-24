package dataquery_api

import "git.utapp.cn/das-go/internal/das-config-server/enums/equipment_type_enum"

// StatisticsDataVO 聚合数据：发电功率、负荷功率...
type StatisticsDataVO struct {
	// GenPac 发电功率
	GenPac float64 `json:"genPac"`

	// PhotovoltaicPac 光伏功率
	PhotovoltaicPac float64 `json:"photovoltaicPac"`

	// WindPac 风电功率
	WindPac float64 `json:"windPac"`

	// StoragePac 储能功率
	StoragePac float64 `json:"storagePac"`

	// ChargingPac 充电桩功率
	ChargingPac float64 `json:"chargingPac"`

	// LoadPac 负荷功率
	LoadPac float64 `json:"loadPac"`

	// NormalLoadPac 塑壳采集-负荷功率: 总负荷减去塑壳
	NormalLoadPac float64 `json:"normalLoadPac"`

	// BiogasPac 沼气功率
	BiogasPac float64 `json:"biogasPac"`

	// TransformerPac 交换功率
	TransformerPac float64 `json:"transformerPac"`

	// UpValuePac 反送功率(交换功率<0)
	UpValuePac float64 `json:"upValuePac"`
}

// RangeDataVO 可调范围数据：光储充
type RangeDataVO struct {
	// RadioAreaMrid 台区id
	RadioAreaMrid string `json:"radioAreaMrid"`

	// SumUp 总上调能力
	SumUp float64 `json:"sumUp"`

	// SumDown 总下调能力
	SumDown float64 `json:"sumDown"`

	// PhotovoltaicUp 光伏上调能力
	PhotovoltaicUp float64 `json:"photovoltaicUp"`

	// PhotovoltaicDown 光伏下调能力
	PhotovoltaicDown float64 `json:"photovoltaicDown"`

	// Photovoltaic 光伏功率
	Photovoltaic float64 `json:"photovoltaic"`

	// PhotovoltaicRated 光伏额定功率
	PhotovoltaicRated float64 `json:"photovoltaicRated"`

	// StorageUp 储能上调能力
	StorageUp float64 `json:"storageUp"`

	// StorageDown 储能下调能力
	StorageDown float64 `json:"storageDown"`

	// Storage 储能功率
	Storage float64 `json:"storage"`

	// StorageRated 储能额定功率
	StorageRated float64 `json:"storageRated"`

	// Soc 储能SOC
	Soc float64 `json:"soc"`

	// ChargingUp 充电桩上调能力
	ChargingUp float64 `json:"chargingUp"`

	// ChargingDown 充电桩下调能力
	ChargingDown float64 `json:"chargingDown"`

	// Charging 充电桩功率
	Charging float64 `json:"charging"`

	// WindUp 风电上调能力
	WindUp float64 `json:"windUp"`

	// WindDown 风电下调能力
	WindDown float64 `json:"windDown"`

	// BiogasUp 沼气上调能力
	BiogasUp float64 `json:"biogasUp"`

	// BiogasDown 沼气下调能力
	BiogasDown float64 `json:"biogasDown"`

	// LoadUp 可控负荷上调能力
	LoadUp float64 `json:"loadUp"`

	// LoadDown 可控负荷下调能力
	LoadDown float64 `json:"loadDown"`
}

// RadioAreaAndTransformerVO 台区与变压器关系
type RadioAreaAndTransformerVO struct {
	// RadioAreaMrid 台区id
	RadioAreaMrid string `json:"radioAreaMrid"`

	// TransformerIds 配变，变压器id
	TransformerIds map[string]struct{} `json:"transformerIds"`
}

// RadioAreaDTO 台区查询参数
type RadioAreaDTO struct {
	// FeederMrid 馈线id
	FeederMrid string `json:"feederMrid"`

	// Types 类型：PHOTOVOLTAIC(光伏)STORAGE(储能)
	Types []equipment_type_enum.EquipmentTypeEnum `json:"types"`
}

// RealTimeData 实时数据响应结构
type RealTimeData struct {
	Code  string        `json:"code"`
	Total int           `json:"total"`
	Data  []interface{} `json:"data"`
}
