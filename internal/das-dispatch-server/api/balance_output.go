package api

import (
	"time"
)

/**
实体类说明
TableName() 方法 对应 @TableName
gorm:"primaryKey" 对应 @TableId
gorm:"-" 对应 @TableField(exist = false)
*/

// BalanceOutput 控制设定输出表
type BalanceOutput struct {
	// 唯一标识
	ID string `json:"id" gorm:"column:id;primaryKey"`

	// 区域id
	AreaID string `json:"areaId" gorm:"column:area_id"`

	// 馈线id
	FeederID string `json:"feederId" gorm:"column:feeder_id"`

	// 平衡控制管理id
	ControlManageID string `json:"controlManageId" gorm:"column:control_manage_id"`

	// 控制命令下发时间
	ControlTime *time.Time `json:"controlTime" gorm:"column:control_time"`

	// 以下写的是台区id和台区名称

	// 可控区域id
	ControlAreaID string `json:"controlAreaId" gorm:"column:control_area_id"`

	// 可控区域名称
	ControlAreaName string `json:"controlAreaName" gorm:"column:control_area_name"`

	// 当前可控上限
	UpValue float32 `json:"upValue" gorm:"column:up_value"`

	// 当前可控下限
	DownValue float32 `json:"downValue" gorm:"column:down_value"`

	// 控制目标值
	TargetValue float32 `json:"targetValue" gorm:"column:target_value"`

	// todo 暂时没做
	// 实际执行值
	RealValue float32 `json:"realValue" gorm:"column:real_value"`

	// 偏差率
	Deviation float32 `json:"deviation" gorm:"column:deviation"`

	// 灵敏度
	Sensitivity float32 `json:"sensitivity" gorm:"column:sensitivity"`

	// 平衡方向类型
	BalanceDispatchType string `json:"balanceDispatchType" gorm:"column:balance_dispatch_type"`

	// 额定容量（kW）：光伏限功率百分比换算的分母
	RatedValue float32 `json:"ratedValue" gorm:"column:rated_value"`

	// 当前实际功率（kW）：光伏限功率百分比换算的基准
	BaseValue float32 `json:"baseValue" gorm:"column:base_value"`

	// 可控区域类型（非数据库字段）
	ControlAreaType string `json:"controlAreaType" gorm:"-"`
}

// TableName 指定表名
func (BalanceOutput) TableName() string {
	return "t_balance_output"
}

// DeviceInfo 设备信息
type DeviceInfo struct {
	Id          string  `json:"id"`          // 设备id
	Name        string  `json:"name"`        // 设备名称
	ActivePower float32 `json:"activePower"` // 有功功率
	RatedPower  float32 `json:"ratedPower"`  // 额定功率
}

type DeviceInfoDTO struct {
	RatedVoltage  float32 // 额定电压
	RatedCurrent  float32 // 额定电流
	RatedPower    float32 // 额定功率
	Voltage       float32 // 当前电压
	Current       float32 // 当前电流
	Cos           float32 // 功率因数
	LoadRate      float32 // 负载率
	ActivePower   float32 // 当前有功功率
	ReactivePower float32 // 当前无功功率
	DiffValue     float32 // 电压差值
	DiffCurrent   float32 // 电流差值
}

// RangeInfo 调节范围信息
type RangeInfo struct {
	StorageUpper         float32 `json:"storageUpper"`         // 储能上限
	StorageLower         float32 `json:"storageLower"`         // 储能下限
	PhotovoltaicUpper    float32 `json:"photovoltaicUpper"`    // 光伏上限
	PhotovoltaicLower    float32 `json:"photovoltaicLower"`    // 光伏下限
	Photovoltaic         float32 `json:"photovoltaic"`         // 光伏当前发电功率（kW）
	PhotovoltaicRated    float32 `json:"photovoltaicRated"`    // 光伏额定容量（kW）
	ChargingPileGunUpper float32 `json:"chargingPileGunUpper"` // 充电桩上限
	ChargingPileGunLower float32 `json:"chargingPileGunLower"` // 充电桩下限
	DieselUpper          float32 `json:"dieselUpper"`          // 油机上限
	DieselLower          float32 `json:"dieselLower"`          // 油机下限
	Diesel               float32 `json:"diesel"`               // 油机当前出力（kW）
	DieselRated          float32 `json:"dieselRated"`          // 油机额定容量（kW）
	BiogasUpper          float32 `json:"biogasUpper"`          // 沼气上限
	BiogasLower          float32 `json:"biogasLower"`          // 沼气下限
	LoadUpper            float32 `json:"loadUpper"`            // 负荷上限
	LoadLower            float32 `json:"loadLower"`            // 负荷下限
}

// ControlEquipment 控制设备信息（对应Java的ControlEquipmentDto）
type ControlEquipment struct {
	ControlEquipmentId   string  `json:"controlEquipmentId"`   // 控制元素id
	ControlEquipmentName string  `json:"controlEquipmentName"` // 控制元素名称
	RegionId             string  `json:"regionId"`             // 所属台区id
	U                    float64 `json:"u"`                    // 需要调节的电压值
	I                    float64 `json:"i"`                    // 需要调节的电流值
	CurrentU             float64 `json:"currentU"`             // 当前的电压值
	CurrentI             float64 `json:"currentI"`             // 当前的电流值
	CurrentP             float64 `json:"currentP"`             // 当前配变的有功功率
	MaxP                 float64 `json:"maxP"`                 // 当前配变的最大有功功率
	CurrentQ             float64 `json:"currentQ"`             // 当前配变的无功功率
	MaxQ                 float64 `json:"maxQ"`                 // 当前配变的最大无功功率
	Sensitivity          float64 `json:"sensitivity"`          // 可控元素的灵敏度系数
	NeedRegulateP        float64 `json:"needRegulateP"`        // 需要调控的有功功率
	NeedRegulateQ        float64 `json:"needRegulateQ"`        // 需要调控的无功功率
}
