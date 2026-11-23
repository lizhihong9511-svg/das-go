package api

import "time"

// ControlResultOutputVo 模拟试算时单类设备的分配结果
// 必要性：台区支持储能/光伏/充电桩多类型参与调控后，前端需要按类型展示
// 调节区间(upValue/downValue)、控制目标值(targetValue)与调节偏差(deviation)，
// 只有台区总量无法渲染设备级面板
type ControlResultOutputVo struct {
	// ControlAreaType 可控区域类型：StorageDevice-储能 / PhotoVoltaicDevice-光伏 / ChargingGun-充电桩
	ControlAreaType string `json:"controlAreaType"`
	// ControlAreaName 可控区域名称（储能/光伏/充电桩）
	ControlAreaName string `json:"controlAreaName"`
	// UpValue 可上调容量(kW)，调节区间上界
	UpValue float32 `json:"upValue"`
	// DownValue 可下调容量(kW，负值)，调节区间下界
	DownValue float32 `json:"downValue"`
	// TargetValue 本轮该类型分得的目标调节值(kW)
	TargetValue float32 `json:"targetValue"`
	// RealValue 该类型实际执行值(kW)
	// 必要性：与 /balance/getLastParam 的 outputs.realValue 保持同口径，
	// 前端用同一套字段渲染试算结果与实时结果，缺该字段会导致两处回显不一致
	RealValue float32 `json:"realValue"`
	// Deviation 该类型吸收后仍未消纳的余量(kW)，0 表示需求已被完全吸收
	Deviation float32 `json:"deviation"`
}

// ControlResultVo 控制结果VO
// 对应Java端的ControlResultVo，用于MQTT推送调节值到前端
type ControlResultVo struct {
	Counts      float32 `json:"counts"`      // 调节值
	TargetValue float32 `json:"targetValue"` // 目标值
	CourtsValue float32 `json:"courtsValue"` // 台区值
	LineValue   float32 `json:"lineValue"`   // 线路值

	// Outputs 各设备类型的分配明细（储能/光伏/充电桩）
	// 必要性：多类型设备参与后，总量无法表达"每类设备各下发多少"，
	// 前端设备面板需要按类型取 targetValue/deviation；无设备数据时为空数组
	Outputs []*ControlResultOutputVo `json:"outputs"`
}

// MqttMessageVo MQTT消息包装体
// 对应Java端推送的消息格式
type MqttMessageVo struct {
	AnnounceTime string           `json:"announceTime"`
	Entity       *ControlResultVo `json:"entity"`
	Source       string           `json:"source"`
	Title        string           `json:"title"`
	Type         string           `json:"type"`
}

// NewMqttMessageVo 创建标准MQTT消息
func NewMqttMessageVo(entity *ControlResultVo) *MqttMessageVo {
	return &MqttMessageVo{
		AnnounceTime: time.Now().Format("2006-01-02 15:04:05"),
		Entity:       entity,
		Source:       "YTPW",
		Title:        "",
		Type:         "RealEquipment",
	}
}
