package api

import (
	"time"

	"git.utapp.cn/das-go/internal/das-dispatch-server/enums"
)

// ControlLogDto 控制日志DTO（用于分页查询）
type ControlLogDto struct {
	// 唯一标识
	ID string `json:"id"`

	// 区域id
	AreaID string `json:"areaId"`

	// 区域名字
	AreaName string `json:"areaName"`

	// 实际值
	RealValue float32 `json:"realValue"`

	// 计划值
	PlanValue float32 `json:"planValue"`

	// 控制值
	ControlValue float32 `json:"controlValue"`

	// 自动下发值
	AutoSendValue float32 `json:"autoSendValue"`

	// 人为下发值
	ManualSendValue float32 `json:"manualSendValue"`

	// 下发指令的时候配变值
	TransformerValueInSend float32 `json:"transformerValueInSend"`

	// 下发时间
	SendTime *time.Time `json:"sendTime"`

	// 接收时间
	ReceiveTime *time.Time `json:"receiveTime"`

	// 控制状态
	ControlStatus enums.ControlStatusEnum `json:"controlStatus"`

	// 控制类型
	ControlType enums.AssessTypeEnum `json:"controlType"`

	// 控制设备id
	ControlID string `json:"controlId"`

	// 控制设备名称
	ControlName string `json:"controlName"`

	// 馈线id
	FeederID string `json:"feederId"`

	// 平衡类型
	BalanceType string `json:"balanceType"`

	// 平衡控制管理id
	ControlManageID string `json:"controlManageId"`

	// 原因
	Reason string `json:"reason"`

	// 故障标识
	FaultID string `json:"faultId"`

	// 是否已经下发yk命令
	HasSendYkCmd bool `json:"hasSendYkCmd"`
}
