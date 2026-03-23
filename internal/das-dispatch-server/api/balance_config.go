package api

import (
	"time"

	"git.utapp.cn/das-go/internal/das-dispatch-server/enums"
)

/**
实体类说明
TableName() 方法 对应 @TableName
gorm:"primaryKey" 对应 @TableId
gorm:"-" 对应 @TableField(exist = false)
*/

// BalanceConfig 控制设定参数配置表
type BalanceConfig struct {
	// 唯一标识
	ID string `json:"id" gorm:"column:id;primaryKey"`

	// 标识
	Identifier enums.IdentifyTypeEnum `json:"identifier" gorm:"column:identifier"`

	// 分配方式
	Allot enums.AllotTypeEnum `json:"allot" gorm:"column:allot"`

	// 类型
	Type enums.AreaTypeEnum `json:"type" gorm:"column:type"`

	// 优先级
	PriorityLevel enums.PriorityTypeEnum `json:"priorityLevel" gorm:"column:priority_level"`

	// 边界条件
	LimitCondition enums.ConditionTypeEnum `json:"limitCondition" gorm:"column:limit_condition"`

	// 边界值
	LimitValue float32 `json:"limitValue" gorm:"column:limit_value"`

	// 边界值单位
	LimitUnit string `json:"limitUnit" gorm:"column:limit_unit"`

	// 启用状态
	RunStatus enums.StatusTypeEnum `json:"runStatus" gorm:"column:run_status"`

	// 区域id
	AreaId string `json:"areaId" gorm:"column:area_id"`

	// 区域名称
	AreaName string `json:"areaName" gorm:"column:area_name"`

	// 村id
	RegionId string `json:"regionId" gorm:"column:region_id"`

	// 备用
	OtherInfo string `json:"otherInfo" gorm:"column:other_info"`

	// 时间段（非数据库字段）
	Times string `json:"times" gorm:"-"`

	// 参数（非数据库字段）
	Parameter string `json:"parameter" gorm:"-"`
}

// TableName 指定表名
func (BalanceConfig) TableName() string {
	return "t_balance_config"
}

// BalanceParamVo 主动平衡参数展示数据
type BalanceParamVo struct {
	// 如：土店子四组5#
	AreaName string `json:"areaName"`

	// 输入参数
	Inputs []*BalanceInputVo `json:"inputs"`

	// 馈线或台区调节值
	Counts float32 `json:"counts"`

	// 常规负荷
	LoadValue float32 `json:"loadValue"`

	// 馈线主动平衡
	LineValue float32 `json:"lineValue"`

	// 台区主动平衡
	CourtsValue float32 `json:"courtsValue"`

	// 增加 光伏发电 实际功率 235.00 kW
	PhotovoltaicPower float32 `json:"photovoltaicPower"`

	// 暂时没用
	NightValue float32 `json:"nightValue"`

	// 输出参数
	Outputs []*BalanceOutput `json:"outputs"`

	// 调节方向
	BalanceDispatchType enums.BalanceDispatchType `json:"balanceDispatchType"`

	// 管理id
	ManageID string `json:"manageId"`
}

// ControlAreaDto 控制区域DTO
type ControlAreaDto struct {
	ControlAreaId   string `json:"controlAreaId"`   // 控制区域ID
	ControlAreaName string `json:"controlAreaName"` // 控制区域名称
}

// BalanceDto 平衡计算DTO
type BalanceDto struct {
	SumU                      float64                      `json:"sumU"`                      // 需要调节的总电压值
	SumI                      float64                      `json:"sumI"`                      // 需要调节的总电流值
	IdentifyType              enums.IdentifyTypeEnum       `json:"identifyType"`              // 标识类型
	AllotType                 enums.AllotTypeEnum          `json:"allotType"`                 // 分配方式
	AreaType                  enums.AreaTypeEnum           `json:"areaType"`                  // 区域类型
	ControlEquipments         []*ControlEquipment          `json:"controlEquipments"`         // 控制元素参数信息
	CurrentP1                 float32                      `json:"currentP1"`                 // 当前功率
	CurrentI                  float64                      `json:"currentI"`                  // 当前电流
	CurrentU                  float64                      `json:"currentU"`                  // 当前电压
	Now                       *time.Time                   `json:"now"`                       // 当前时间
	BalanceManager            *BalanceManager              `json:"balanceManager"`            // 平衡管理器
	SwitchEquipmentStatuses   []*SwitchEquipmentStatus     `json:"switchEquipmentStatuses"`   // 开关设备状态列表
	ChosenSwitch              *SwitchEquipmentStatusVO     `json:"chosenSwitch"`              // 选中的开关
}
