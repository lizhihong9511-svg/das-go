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

	// 可控区域类型（非数据库字段）
	ControlAreaType string `json:"controlAreaType" gorm:"-"`
}

// TableName 指定表名
func (BalanceOutput) TableName() string {
	return "t_balance_output"
}
