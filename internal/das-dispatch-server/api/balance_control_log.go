package api

import (
	"git.utapp.cn/das-go/internal/das-dispatch-server/enums"
	"time"
)

/**
实体类说明
TableName() 方法 对应 @TableName
gorm:"primaryKey" 对应 @TableId
gorm:"-" 对应 @TableField(exist = false)
*/

// BalanceControlLog 平衡控制记录表
type BalanceControlLog struct {
	// 唯一标识
	ID string `json:"id" gorm:"column:id;primaryKey"`

	// 区域id
	AreaID string `json:"areaId" gorm:"column:area_id"`

	// 区域名字
	AreaName string `json:"areaName" gorm:"column:area_name"`

	// 实际值：当前值（储能的当前值）
	RealValue float32 `json:"realValue" gorm:"column:real_value"`

	// 计划值
	PlanValue float32 `json:"planValue" gorm:"column:plan_value"`

	// 控制值。机器真实反馈的控制值
	ControlValue float32 `json:"controlValue" gorm:"column:control_value"`

	// 自动下发值
	AutoSendValue float32 `json:"autoSendValue" gorm:"column:auto_send_value"`

	// 人为下发值
	ManualSendValue float32 `json:"manualSendValue" gorm:"column:manual_send_value"`

	// 下发指令的时候配变值
	TransformerValueInSend float32 `json:"transformerValueInSend" gorm:"column:transformer_value_in_send"`

	// 下发时间
	SendTime *time.Time `json:"sendTime" gorm:"column:send_time"`

	// 接收时间
	ReceiveTime *time.Time `json:"receiveTime" gorm:"column:receive_time"`

	// 控制状态
	ControlStatus enums.ControlStatusEnum `json:"controlStatus" gorm:"column:control_status"`

	// 控制类型
	ControlType enums.AssessTypeEnum `json:"controlType" gorm:"column:control_type"`

	// 控制设备id
	ControlID string `json:"controlId" gorm:"column:control_id"`

	// 控制设备名称
	ControlName string `json:"controlName" gorm:"column:control_name"`

	// 馈线id
	FeederID string `json:"feederId" gorm:"column:feeder_id"`

	// 平衡类型：馈线、台区
	BalanceType string `json:"balanceType" gorm:"column:balance_type"`

	// 平衡控制管理id
	ControlManageID string `json:"controlManageId" gorm:"column:control_manage_id"`

	// 原因
	Reason string `json:"reason" gorm:"column:reason"`

	// 故障标识
	FaultID string `json:"faultId" gorm:"column:fault_id"`

	// 是否已经下发yk命令
	HasSendYkCmd bool `json:"hasSendYkCmd" gorm:"column:has_send_yk_cmd"`

	// 设备类型（非数据库字段）
	Type enums.EquipmentTypeEnum `json:"type" gorm:"-"`
}

// TableName 指定表名
func (BalanceControlLog) TableName() string {
	return "t_balance_control_log"
}
