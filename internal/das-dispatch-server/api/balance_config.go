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
	LimitValue float32 `json:"limitValue,string" gorm:"column:limit_value"`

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
	BalanceDispatchType *enums.BalanceDispatchType `json:"balanceDispatchType"`

	// 管理id
	ManageID string `json:"manageId"`

	// 分配方式（设备级下发时用于类型目标到单台设备的分配：均分/按可调能力）
	Allot enums.AllotTypeEnum `json:"allot"`

	// 实时数据是否无效：任一输入指标数据无效时为 true
	// 此时调节值为0不代表台区已平衡，定时任务必须跳过本轮判定与下发
	DataInvalid bool `json:"dataInvalid"`
}

// NetWorkBalanceParamVo 微电网主动平衡参数展示数据
type NetWorkBalanceParamVo struct {
	// 如：土店子四组5#
	AreaName string `json:"areaName"`

	// 输入参数
	Inputs []*BalanceInputVo `json:"inputs"`

	// 馈线调节值
	Counts float32 `json:"counts"`

	// 调节方向
	BalanceDispatchType *enums.BalanceDispatchType `json:"balanceDispatchType"`

	// 管理id
	ManageID string `json:"manageId"`

	// 输出参数
	Outputs []*BalanceOutput `json:"outputs"`

	// 结论
	Conclusion string `json:"conclusion"`

	// 常规负荷
	LoadValue float32 `json:"loadValue"`

	// 光伏发电
	PhotovoltaicPower float32 `json:"photovoltaicPower"`

	// 台区主动平衡
	CourtsValue float32 `json:"courtsValue"`
}

// NetworkDataVO 微电网实时数据VO对象
type NetworkDataVO struct {
	// PhotovoltaicPac 光伏功率
	PhotovoltaicPac *float64 `json:"photovoltaicPac"`
	// PhotovoltaicRatePac 光伏额定功率
	PhotovoltaicRatePac *float64 `json:"photovoltaicRatePac"`
	// StoragePac 储能功率
	StoragePac *float64 `json:"storagePac"`
	// StorageSoc 储能SOC
	StorageSoc *float64 `json:"storageSoc"`
	// StorageRatePac 储能额定功率
	StorageRatePac *float64 `json:"storageRatePac"`
	// LoadPac 可控负荷功率
	LoadPac *float64 `json:"loadPac"`
	// LoadMinPac 可控负荷最小功率
	LoadMinPac *float64 `json:"loadMinPac"`
	// LoadMaxPac 可控负荷最大功率
	LoadMaxPac *float64 `json:"loadMaxPac"`
	// BiogasPac 沼气功率
	BiogasPac *float64 `json:"biogasPac"`
	// BiogasRatePac 沼气额定功率
	BiogasRatePac *float64 `json:"biogasRatePac"`
	// TransformerPac 配变功率
	TransformerPac *float64 `json:"transformerPac"`
}

// EconomicStrategyInfoDTO 经济策略信息DTO
type EconomicStrategyInfoDTO struct {
	// Id 主键
	Id string `json:"id"`
	// StrategyId 策略ID
	StrategyId string `json:"strategyId"`
	// RegulationResource 调节资源
	RegulationResource string `json:"regulationResource"`
	// TargetStatus 目标状态
	TargetStatus string `json:"targetStatus"`
	// Priority 优先级
	Priority int `json:"priority"`
	// OperationUser 操作用户
	OperationUser string `json:"operationUser"`
}

// EconomicStrategyVo 经济策略VO
type EconomicStrategyVo struct {
	// ID 策略ID
	ID string `json:"id"`
	// AreaId 微电网ID
	AreaId string `json:"areaId"`
	// RegulationTarget 调控目标
	RegulationTarget string `json:"regulationTarget"`
	// StartTime 开始时间 HH:mm
	StartTime string `json:"startTime"`
	// EndTime 结束时间 HH:mm
	EndTime string `json:"endTime"`
	// Priority 优先级
	Priority int `json:"priority"`
	// ElectricityPrice 电价
	ElectricityPrice float64 `json:"electricityPrice"`
	// EconomicStrategyInfos 策略信息列表
	EconomicStrategyInfos []*EconomicStrategyInfoDTO `json:"economicStrategyInfos"`
}

// ControlAreaDto 控制区域DTO
type ControlAreaDto struct {
	ControlAreaId   string `json:"controlAreaId"`   // 控制区域ID
	ControlAreaName string `json:"controlAreaName"` // 控制区域名称
}

// ControlAreaVo 台区可控信息（用于前端展示）
type ControlAreaVo struct {
	// ID 可控id
	ID string `json:"id"`

	// Name 可控名称
	Name string `json:"name"`

	// CurActivePower 当前有功值
	CurActivePower *float32 `json:"curActivePower"`

	// CurReactivePower 当前无功值
	CurReactivePower *float32 `json:"curReactivePower"`

	// CtlActivePower 有功控制值
	CtlActivePower *float32 `json:"ctlActivePower"`

	// CtlReactivePower 无功控制值
	CtlReactivePower *float32 `json:"ctlReactivePower"`

	// Mrid 设备mrid
	Mrid string `json:"mrid"`

	// EquipmentType 设备类型
	EquipmentType int `json:"equipmentType"`

	// ControlAreaType 可控区域类型：StorageDevice-储能 / PhotoVoltaicDevice-光伏 / ChargingGun-充电桩
	ControlAreaType string `json:"controlAreaType"`

	// ControlAreaName 可控区域类型名称（储能/光伏/充电桩）
	ControlAreaName string `json:"controlAreaName"`

	// RatedPower 额定功率(kW)；光伏按额定容量折算限功率百分比
	RatedPower *float32 `json:"ratedPower"`

	// UpValue 可上调容量(kW)
	UpValue *float32 `json:"upValue"`

	// DownValue 可下调容量(kW，负值)
	DownValue *float32 `json:"downValue"`

	// AreaId 区域id
	AreaId string `json:"areaId"`

	// MessageId 消息标识
	MessageId string `json:"messageId"`
}

// BalanceDto 平衡计算DTO
type BalanceDto struct {
	SumU                    float64                  `json:"sumU"`                    // 需要调节的总电压值
	SumI                    float64                  `json:"sumI"`                    // 需要调节的总电流值
	IdentifyType            enums.IdentifyTypeEnum   `json:"identifyType"`            // 标识类型
	AllotType               enums.AllotTypeEnum      `json:"allotType"`               // 分配方式
	AreaType                enums.AreaTypeEnum       `json:"areaType"`                // 区域类型
	ControlEquipments       []*ControlEquipment      `json:"controlEquipments"`       // 控制元素参数信息
	CurrentP1               float32                  `json:"currentP1"`               // 当前功率
	CurrentI                float64                  `json:"currentI"`                // 当前电流
	CurrentU                float64                  `json:"currentU"`                // 当前电压
	Now                     *time.Time               `json:"now"`                     // 当前时间
	BalanceManager          *BalanceManager          `json:"balanceManager"`          // 平衡管理器
	SwitchEquipmentStatuses []*SwitchEquipmentStatus `json:"switchEquipmentStatuses"` // 开关设备状态列表
	ChosenSwitch            *SwitchEquipmentStatusVO `json:"chosenSwitch"`            // 选中的开关
}
