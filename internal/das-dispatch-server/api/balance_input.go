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

// BalanceInput 控制设定输入表
type BalanceInput struct {
	// 唯一标识
	ID string `json:"id" gorm:"column:id;primaryKey"`

	// 标识
	Identifier enums.IdentifyTypeEnum `json:"identifier" gorm:"column:identifier"`

	// 实际值，如负载率
	RealValue float32 `json:"realValue" gorm:"column:real_value"`

	// 调控后的实际值
	AfterBalanceValue float32 `json:"afterBalanceValue" gorm:"column:after_balance_value"`

	// 调节命令值
	ControlValue float32 `json:"controlValue" gorm:"column:control_value"`

	// 区域id
	AreaID string `json:"areaId" gorm:"column:area_id"`

	// 控制命令下发时间
	ControlTime *time.Time `json:"controlTime" gorm:"column:control_time"`

	// 平衡控制管理id
	ControlManageID string `json:"controlManageId" gorm:"column:control_manage_id"`

	// config 部分也要保存

	// 优先级
	PriorityLevel enums.PriorityTypeEnum `json:"priorityLevel" gorm:"column:priority_level"`

	// 边界条件
	LimitCondition enums.ConditionTypeEnum `json:"limitCondition" gorm:"column:limit_condition"`

	// 边界值
	LimitValue float32 `json:"limitValue" gorm:"column:limit_value"`

	// 边界值单位
	LimitUnit string `json:"limitUnit" gorm:"column:limit_unit"`
}

// TableName 指定表名
func (BalanceInput) TableName() string {
	return "t_balance_input"
}

// BalanceInputVo 主动平衡输入 VO
type BalanceInputVo struct {
	// 标识
	Identifier enums.IdentifyTypeEnum `json:"identifier"`

	// 优先级
	PriorityLevel enums.PriorityTypeEnum `json:"priorityLevel"`

	// 边界条件
	LimitCondition enums.ConditionTypeEnum `json:"limitCondition"`

	// 边界值
	LimitValue float32 `json:"limitValue"`

	// 边界值单位
	LimitUnit string `json:"limitUnit"`

	// 实际值
	RealValue string `json:"realValue"`

	// 实际值（数值类型，不序列化到JSON）
	RealNumValue float32 `json:"-"`

	// 实时数据是否无效：质量码非1、值缺失或查询失败时为 true
	// 无效时 RealValue 为 "--"、ControlValue 为 0，但 0 不代表已平衡，不能据此判定平衡
	DataInvalid bool `json:"dataInvalid"`

	// 调节命令值
	ControlValue float32 `json:"controlValue"`

	// 时间段
	Times string `json:"times"`

	// 参数
	Parameter string `json:"parameter"`
}
