package api

import (
	"time"

	"git.utapp.cn/das-go/internal/das-dispatch-server/enums"
)

// MockLineBalanceVO 模拟馈线主动平衡调试请求参数
// 与 Java 版本保持一致
type MockLineBalanceVO struct {
	// LineId 馈线ID
	LineId string `json:"lineId"`

	// LineName 馈线名称
	LineName string `json:"lineName"`

	// BalanceConfig 平衡配置（不用传，后端查询）
	BalanceConfig *BalanceConfig `json:"balanceConfig"`

	// IdentifyType 平衡类型（标识类型：电压合格/线路不过载/交换功率）
	// 默认：电压合格
	IdentifyType enums.IdentifyTypeEnum `json:"identifyType"`

	// MockValue 模拟值
	MockValue float32 `json:"mockValue"`

	// EquipmentStatusVOs 开关状态列表
	EquipmentStatusVOs []*SwitchEquipmentStatusVO `json:"equipmentStatusVOs"`
}

// MockLinePowerVO 模拟线路功率VO
// 与 Java 版本保持一致
type MockLinePowerVO struct {
	// RadioAreaMrid 台区id
	RadioAreaMrid string `json:"radioAreaMrid"`

	// Type 设备类型
	Type enums.EquipmentTypeEnum `json:"type"`

	// CurPower 当前功率
	CurPower float32 `json:"curPower"`

	// MockPower 模拟功率
	MockPower float32 `json:"mockPower"`
}

// MockPowerVO 模拟功率注入请求参数
// 继承 MockLineBalanceVO，与 Java 版本保持一致
type MockPowerVO struct {
	MockLineBalanceVO

	// GraphId 图形id
	GraphId string `json:"graphId"`

	// MockId 模拟id
	MockId string `json:"mockId"`

	// MockLinePowerList 模拟注入功率列表
	MockLinePowerList []*MockLinePowerVO `json:"mockLinePowerList"`
}

// CalcReqDTO 潮流计算请求DTO
// 与 Java 版本保持一致
type CalcReqDTO struct {
	// GraphId 图形ID
	GraphId string `json:"graphId"`
	// TransformerList 变压器列表
	TransformerList []*TransformerItemDTO `json:"transformerList"`
	// StorageItemDTOList 储能设备列表
	StorageItemDTOList []*StorageItemDTO `json:"storageItemDTOList"`
}

// TransformerItemDTO 变压器计算项DTO
type TransformerItemDTO struct {
	// ID 设备mrid
	ID string `json:"id"`
	// P 有功功率
	P *float64 `json:"p"`
	// Q 无功功率
	Q *float64 `json:"q"`
}

// StorageItemDTO 储能计算项DTO
type StorageItemDTO struct {
	// ID 设备mrid
	ID string `json:"id"`
	// P 有功功率
	P *float64 `json:"p"`
	// Q 无功功率
	Q *float64 `json:"q"`
	// MaxP 最大有功功率
	MaxP *float64 `json:"maxP"`
	// MaxQ 最大无功功率
	MaxQ *float64 `json:"maxQ"`
	// MinP 最小有功功率
	MinP *float64 `json:"minP"`
	// MinQ 最小无功功率
	MinQ *float64 `json:"minQ"`
}

// CalcItemRespDTO 潮流计算响应DTO
// 与 Java 版本保持一致
type CalcItemRespDTO struct {
	// Data 计算结果列表
	Data []*CalcItemDTO `json:"data"`
}

// CalcItemDTO 潮流计算单项结果DTO
type CalcItemDTO struct {
	// ID 设备mrid
	ID string `json:"id"`
	// Name 测点名称（如 i_ka / vm_to_pu / p_to_mw）
	Name string `json:"name"`
	// Type 设备类型
	Type int `json:"type"`
	// Value 计算值
	Value float64 `json:"value"`
}

// SimulationLog 仿真日志（对应Java的SimulationLog，表 t_simulation_log）
type SimulationLog struct {
	// ID 主键
	ID string `json:"id" gorm:"column:id;primaryKey"`
	// EquipmentId 设备ID
	EquipmentId string `json:"equipmentId" gorm:"column:equipment_id"`
	// EquipmentName 设备名称
	EquipmentName string `json:"equipmentName" gorm:"column:equipment_name"`
	// EquipmentProp 设备属性
	EquipmentProp string `json:"equipmentProp" gorm:"column:equipment_prop"`
	// EquipmentType 设备类型
	EquipmentType string `json:"equipmentType" gorm:"column:equipment_type"`
	// RealValue 实际值
	RealValue string `json:"realValue" gorm:"column:real_value"`
	// SimulateValue 仿真值
	SimulateValue string `json:"simulateValue" gorm:"column:simulate_value"`
	// RealStatus 实际状态
	RealStatus string `json:"realStatus" gorm:"column:real_status"`
	// SimulateStatus 仿真状态
	SimulateStatus string `json:"simulateStatus" gorm:"column:simulate_status"`
	// Target 目标
	Target string `json:"target" gorm:"column:target"`
	// RadioArea 台区id
	RadioArea string `json:"radioArea" gorm:"column:radio_area"`
	// Feeder 馈线id
	Feeder string `json:"feeder" gorm:"column:feeder"`
	// SimulateTime 时间
	SimulateTime time.Time `json:"simulateTime" gorm:"column:simulate_time"`
	// MockId 模拟id
	MockId string `json:"mockId" gorm:"column:mock_id"`
	// Type 仿真类型
	Type enums.MockTypeEnum `json:"type" gorm:"column:type"`
}

// TableName 指定表名
func (SimulationLog) TableName() string {
	return "t_simulation_log"
}

// LbYkCmdParamVO 馈线平衡调控命令下发参数
// 与 Java 版本保持一致
type LbYkCmdParamVO struct {
	// LineId 馈线ID
	LineId string `json:"lineId"`
	// ManageId 平衡管理记录ID
	ManageId string `json:"manageId"`
	// ControlList 台区控制列表
	ControlList []*ZoneYkCmdParam `json:"controlList"`
}

// ZoneYkCmdParam 台区遥控命令参数
type ZoneYkCmdParam struct {
	// ZoneId 台区ID
	ZoneId string `json:"zoneId"`
	// Value 控制值
	Value float32 `json:"value"`
}
