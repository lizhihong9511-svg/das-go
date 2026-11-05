package api

import (
	"math"
	"time"

	"git.utapp.cn/das-go/internal/das-dispatch-server/enums"
)

// NewCalculateResponse 创建默认的计算响应
// NeedToAllocateP 默认设置为 true
func NewCalculateResponse() *CalculateResponse {
	return &CalculateResponse{
		NeedToAllocateP: true,
	}
}

// CalculateResponse 计算响应结构体
type CalculateResponse struct {
	// ToNext 是否需要下一个
	ToNext bool `json:"toNext"`

	// Reason 原因
	Reason string `json:"reason"`

	// Now 当前时间
	Now time.Time `json:"now"`

	// PassFlag 当前类型是否是平衡，不需要调节标志
	PassFlag bool `json:"passFlag"`

	// Value 可以是电压合格率，负载率
	Value float64 `json:"value"`

	// Type 标识类型
	Type enums.IdentifyTypeEnum `json:"type"`

	// P 计算出来的吊塔p
	P float64 `json:"p"`

	// SwitchEquipmentStatusList 这个馈线下各个开关的状态
	SwitchEquipmentStatusList []*SwitchEquipmentStatusVO `json:"switchEquipmentStatusList"`

	// SwitchEquipmentStatuses 开关设备状态列表
	SwitchEquipmentStatuses []*SwitchEquipmentStatus `json:"switchEquipmentStatuses"`

	// ChosenSwitch 选中的开关
	ChosenSwitch *SwitchEquipmentStatusVO `json:"chosenSwitch"`

	// BalanceConfig 平衡配置
	BalanceConfig *BalanceConfig `json:"balanceConfig"`

	// LineBalanceManageReq 线路平衡管理请求
	LineBalanceManageReq *LineBalanceManageReq `json:"lineBalanceManageReq"`

	// BalanceInput 平衡输入
	BalanceInput *BalanceInput `json:"balanceInput"`

	// NeedToAllocateP 是否需要分配P
	NeedToAllocateP bool `json:"needToAllocateP"`

	// BalanceManageVO 平衡管理VO
	BalanceManageVO *BalanceManageVO `json:"balanceManageVO"`
}

// SwitchEquipmentStatusVO 开关设备状态VO
// 与 Java 版本保持一致
type SwitchEquipmentStatusVO struct {
	// FirstMrid 一次设备的标识
	FirstMrid string `json:"firstMrid"`

	// FirstEquipmentName 一次设备名称
	FirstEquipmentName string `json:"firstEquipmentName"`

	// SecondMrid 二次设备的标识
	SecondMrid string `json:"secondMrid"`

	// CourtsId 台区ID
	CourtsId string `json:"courtsId"`

	// RatedVoltage 额定电压
	RatedVoltage float64 `json:"ratedVoltage"`

	// RatedI 额定电流
	RatedI float64 `json:"ratedI"`

	// CurrentValue 当前计算值（电流比值/电压合格率）
	CurrentValue float64 `json:"currentValue"`

	// CurrentU 当前电压
	CurrentU float64 `json:"currentU"`

	// CurrentI 当前电流
	CurrentI float64 `json:"currentI"`

	// CurrentP1 当前功率
	CurrentP1 float64 `json:"currentP1"`

	// IdentifyType 模拟的平衡类型
	IdentifyType enums.IdentifyTypeEnum `json:"identifyType"`

	// SwitchEquipmentStatus 当前类型下的泛化值（如电压合格率）
	SwitchEquipmentStatus *SwitchEquipmentStatus `json:"switchEquipmentStatus"`

	// ChosenFlag 是否被选择
	ChosenFlag bool `json:"chosenFlag"`
}

// SwitchEquipmentStatusQueryVO 开关设备状态查询VO
type SwitchEquipmentStatusQueryVO struct {
	// ManageId 管理表ID
	ManageId string `json:"manageId" form:"manageId"`

	// FeederId 馈线ID
	FeederId string `json:"feederId" form:"feederId"`

	// IdentifyType 标识类型
	IdentifyType *enums.IdentifyTypeEnum `json:"identifyType" form:"identifyType"`
}

// SwitchEquipmentStatus 开关设备状态
// 对应数据库表：t_switch_equipment_status
type SwitchEquipmentStatus struct {
	// Id 唯一标识
	Id string `json:"id" gorm:"column:id;primaryKey"`

	// FirstMrid 一次设备ID
	FirstMrid string `json:"firstMrid" gorm:"column:first_mrid"`

	// FirstEquipmentName 一次设备名称
	FirstEquipmentName string `json:"firstEquipmentName" gorm:"column:first_equipment_name"`

	// SecondMrid 二次设备ID
	SecondMrid string `json:"secondMrid" gorm:"column:second_mrid"`

	// CourtsId 台区ID
	CourtsId string `json:"courtsId" gorm:"column:courts_id"`

	// CurrentValue 当前类型下的泛化值（如电压合格率）
	CurrentValue float64 `json:"currentValue" gorm:"column:current_value"`

	// IdentifyType 标识类型
	IdentifyType enums.IdentifyTypeEnum `json:"identifyType" gorm:"column:identify_type"`

	// CurrentP1 当前功率
	CurrentP1 float64 `json:"currentP1" gorm:"column:current_p1"`

	// CurrentU 当前电压
	CurrentU float64 `json:"currentU" gorm:"column:current_u"`

	// CurrentI 当前电流
	CurrentI float64 `json:"currentI" gorm:"column:current_i"`

	// RatedVoltage 额定电压
	RatedVoltage float64 `json:"ratedVoltage" gorm:"column:rated_voltage"`

	// RatedI 额定电流
	RatedI float64 `json:"ratedI" gorm:"column:rated_i"`

	// ManageId 管理表ID
	ManageId string `json:"manageId" gorm:"column:manage_id"`

	// CreateTime 创建时间
	CreateTime time.Time `json:"createTime" gorm:"column:create_time"`

	// ChosenFlag 是否被选择
	ChosenFlag bool `json:"chosenFlag" gorm:"column:chosen_flag"`

	// DataType 数据类型
	DataType enums.DataType `json:"dataType" gorm:"column:data_type"`
}

// LineBalanceLog 馈线主动平衡日志（从BalanceManager转换而来）
type LineBalanceLog struct {
	// ManageId 管理表ID
	ManageId string `json:"manageId"`

	// BalanceDispatchType 调节方向
	BalanceDispatchType *enums.BalanceDispatchType `json:"balanceDispatchType"`

	// SumCalculateBalanceValue 总的调节值
	SumCalculateBalanceValue float64 `json:"sumCalculateBalanceValue"`

	// CreateTime 创建时间
	CreateTime time.Time `json:"createTime"`
}

// LineBalanceLogQuery 馈线主动平衡日志分页查询参数
type LineBalanceLogQuery struct {
	// PageIndex 页码（对应Java的pageIndex）
	PageIndex int `json:"pageIndex" form:"pageIndex"`

	// PageSize 每页大小
	PageSize int `json:"pageSize" form:"pageSize"`

	// FeederId 馈线ID
	FeederId string `json:"feederId" form:"feederId"`

	// DataType 数据类型
	DataType *enums.DataType `json:"dataType" form:"dataType"`
}

// LineBalanceLogPageResult 馈线主动平衡日志分页结果（对应Java的ApiPageResult）
type LineBalanceLogPageResult struct {
	// Rows 记录列表
	Rows []*LineBalanceLog `json:"rows"`

	// PageSize 每页大小
	PageSize int `json:"pageSize"`

	// Total 总记录数
	Total int64 `json:"total"`

	// PageIndex 当前页码
	PageIndex int `json:"pageIndex"`

	// PageCount 总页数
	PageCount int `json:"pageCount"`
}

// TableName 指定表名
func (SwitchEquipmentStatus) TableName() string {
	return "t_switch_equipment_status"
}

// LineBalanceManageReq 线路平衡管理请求
type LineBalanceManageReq struct {
	// LineId 线路ID
	LineId string `json:"lineId"`

	// Now 当前时间
	Now time.Time `json:"now"`

	// BalanceDto 平衡DTO
	BalanceDto *BalanceDto `json:"balanceDto"`

	// LineInfo 线路信息
	LineInfo interface{} `json:"lineInfo"`

	// CalculateVoltagePassRateParam 计算电压合格率参数
	CalculateVoltagePassRateParam *CalculateVoltagePassRateParam `json:"calculateVoltagePassRateParam"`
}

// CalculateVoltagePassRateParam 计算电压合格率参数
type CalculateVoltagePassRateParam struct {
	// CalculateIntervalSeconds 计算间隔秒数
	CalculateIntervalSeconds int `json:"calculateIntervalSeconds"`

	// IsCurrentDayPoint 是否当前日点
	IsCurrentDayPoint bool `json:"isCurrentDayPoint"`

	// OverVoltageRate 过电压率
	OverVoltageRate float64 `json:"overVoltageRate"`

	// LowVoltageRate 低电压率
	LowVoltageRate float64 `json:"lowVoltageRate"`
}

// DefaultCalculateVoltagePassRateParam 返回默认的电压合格率计算参数
func DefaultCalculateVoltagePassRateParam() CalculateVoltagePassRateParam {
	return CalculateVoltagePassRateParam{
		CalculateIntervalSeconds: 0,
		IsCurrentDayPoint:        false,
		OverVoltageRate:          1.07, // 过电压阈值 107%
		LowVoltageRate:           0.93, // 低电压阈值 93%
	}
}

// CalculateLoadRateParam 负载率计算参数
type CalculateLoadRateParam struct {
	// CalculateIntervalSeconds 计算周期，单位为秒
	CalculateIntervalSeconds int64 `json:"calculateIntervalSeconds"`
}

// defaultLoadRateParam 默认负载率计算参数（单例）
var defaultLoadRateParam = CalculateLoadRateParam{
	CalculateIntervalSeconds: 10 * 60, // 默认十分钟
}

// DefaultCalculateLoadRateParam 返回默认的负载率计算参数
func DefaultCalculateLoadRateParam() CalculateLoadRateParam {
	return defaultLoadRateParam
}

// LbFirstCalculateResponse 首次计算响应
type LbFirstCalculateResponse struct {
	// CalculateResponses 计算响应列表
	CalculateResponses []*CalculateResponse `json:"calculateResponses"`

	// HasGenInputTypes 已生成输入的类型
	HasGenInputTypes map[enums.IdentifyTypeEnum]bool `json:"hasGenInputTypes"`

	// CalculateResponseToBalance 需要平衡的响应列表
	CalculateResponseToBalance []*CalculateResponse `json:"calculateResponseToBalance"`
}

// SwitchEquipmentVO 开关设备VO
type SwitchEquipmentVO struct {
	// Name 名称
	Name string `json:"name"`

	// UpperLimitU 上限电压
	UpperLimitU float64 `json:"upperLimitU"`

	// LowLimitU 下限电压
	LowLimitU float64 `json:"lowLimitU"`

	// RatedVoltage 额定电压
	RatedVoltage float32 `json:"ratedVoltage"`

	// RatedVoltageUnit 额定电压单位
	RatedVoltageUnit string `json:"ratedVoltageUnit"`

	// RatedCurrent 额定电流
	RatedCurrent float32 `json:"ratedCurrent"`

	// RatedCurrentUnit 额定电流单位
	RatedCurrentUnit string `json:"ratedCurrentUnit"`

	// FirstMrid 一次设备的标识
	FirstMrid string `json:"firstMrid"`

	// SecondMrid 二次设备的标识
	SecondMrid string `json:"secondMrid"`

	// RadioAreaMrid 所属台区
	RadioAreaMrid string `json:"radioAreaMrid"`

	// StationMrid 所属变电站
	StationMrid string `json:"stationMrid"`

	// SecondActive 普通一次设备是否在线
	SecondActive bool `json:"secondActive"`

	// IsOutputSwitch 是否是出线开关
	IsOutputSwitch bool `json:"isOutputSwitch"`

	// IsFirstActive 一次设备是否在线
	IsFirstActive bool `json:"isFirstActive"`
}

// HistoryRecordData 历史记录数据
type HistoryRecordData struct {
	// Mrid 设备ID
	Mrid string `json:"mrid"`
	// Time 时间
	Time int64 `json:"time"`
	// TimeStr 时间字符串
	TimeStr string `json:"timeStr"`
	// Value 值
	Value float64 `json:"value"`
}

// HistoryYcVo 历史遥测数据VO
type HistoryYcVo struct {
	// Mrid 设备ID（Java返回数组时，通过此字段标识所属设备）
	Mrid string `json:"mrid"`
	// Total 总记录数
	Total int `json:"total"`
	// Data 数据列表
	Data []HistoryRecordData `json:"data"`
}

// LineBalanceParamVo 线路平衡参数VO
type LineBalanceParamVo struct {
	// AreaName 区域名称，如：土店子四组5#
	AreaName string `json:"areaName"`

	// Inputs 输入参数列表
	Inputs []*BalanceInput `json:"inputs"`

	// Outputs 输出参数列表
	Outputs []*BalanceOutput `json:"outputs"`

	// Counts 调节值
	Counts float32 `json:"counts"`

	// BalanceDispatchType 平衡调度类型
	BalanceDispatchType *enums.BalanceDispatchType `json:"balanceDispatchType"`

	// ManageId 管理ID
	ManageId string `json:"manageId"`

	// Conclusion 结论
	Conclusion string `json:"conclusion"`

	// LoadValue 常规负荷
	LoadValue float32 `json:"loadValue"`

	// PhotovoltaicPower 光伏发电
	PhotovoltaicPower float32 `json:"photovoltaicPower"`
}

// ControlEquipmentDto 控制设备信息DTO
type ControlEquipmentDto struct {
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

// BalanceNode 平衡节点
type BalanceNode struct {
	// CourtsId 所属台区id
	CourtsId string `json:"courtsId"`

	// AllocatedP 分配到的功率：+代表需要提供p，-代表需要消耗p
	AllocatedP float64 `json:"allocatedP"`

	// LackToBalanceP0 剩余还得补差额的平衡的功率
	LackToBalanceP0 float64 `json:"lackToBalanceP0"`

	// CanToAllocateP 还能分配的功率（剩余可分配功率）
	CanToAllocateP float64 `json:"canToAllocateP"`

	// RangeDataVO 调节范围
	RangeDataVO *RangeDataVO `json:"rangeDataVO"`

	// RangeVO 对应该台区的通用可调能力范围
	RangeVO *RangeVO `json:"rangeVO"`
}

// RangeDataVO 调节范围数据VO
// RangeDataVO 调节范围数据VO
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

// RangeVO 可调能力范围VO
type RangeVO struct {
	// UpValue 可以给外面增加多少功率
	UpValue float64 `json:"upValue"`
	// DownValue 可以给外面减少多少功率
	DownValue float64 `json:"downValue"`
	// Type 设备类型
	Type *enums.EquipmentTypeEnum `json:"type"`
}

// RangeVOFromAll 从所有设备创建 RangeVO（光伏、储能、充电桩）
func RangeVOFromAll(rangeDataVO *RangeDataVO) *RangeVO {
	upValue := math.Abs(rangeDataVO.PhotovoltaicUp) + math.Abs(rangeDataVO.StorageUp) + math.Abs(rangeDataVO.ChargingUp)
	downValueAbs := math.Abs(rangeDataVO.PhotovoltaicDown) + math.Abs(rangeDataVO.StorageDown) + math.Abs(rangeDataVO.ChargingDown)
	return &RangeVO{
		UpValue:   upValue,
		DownValue: 0 - downValueAbs,
		Type:      nil,
	}
}

// RangeVOFromPhotovoltaic 从光伏设备创建 RangeVO
func RangeVOFromPhotovoltaic(rangeDataVO *RangeDataVO) *RangeVO {
	return &RangeVO{
		UpValue:   math.Abs(rangeDataVO.PhotovoltaicUp),
		DownValue: 0 - math.Abs(rangeDataVO.PhotovoltaicDown),
		Type:      &enums.PHOTOVOLTAIC,
	}
}

// RangeVOFromStorage 从储能设备创建 RangeVO
func RangeVOFromStorage(rangeDataVO *RangeDataVO) *RangeVO {
	// 上限额定值
	storage := rangeDataVO.StorageRated
	if storage == 0 {
		storage = 0.0
	}
	reserve := storage - storage*0.9 // LineBalanceHelper.adjustablePowFactor() 默认为 0.9
	upValue := math.Max(math.Abs(rangeDataVO.StorageUp)-math.Abs(reserve), 0)
	downValue := (0 - math.Abs(rangeDataVO.StorageDown)) + math.Abs(reserve)
	return &RangeVO{
		UpValue:   upValue,
		DownValue: math.Min(downValue, 0),
		Type:      &enums.STORAGE,
	}
}

// RangeVOFromCharging 从充电桩设备创建 RangeVO
func RangeVOFromCharging(rangeDataVO *RangeDataVO) *RangeVO {
	return &RangeVO{
		UpValue:   math.Abs(rangeDataVO.ChargingUp),
		DownValue: 0 - math.Abs(rangeDataVO.ChargingDown),
		Type:      &enums.CHARGING,
	}
}

// ZoneInfo 台区信息
type ZoneInfo struct {
	// ZoneId 台区ID
	Mrid          string `json:"mrid"`
	Name          string `json:"name"`
	FeederMrid    string `json:"feederMrid"`
	StationMrid   string `json:"stationMrid"`
	SubregionMrid string `json:"subregionMrid"`
}

// BalanceManageVO 平衡管理VO
type BalanceManageVO struct {
	// EnergyBalanceNodeList 储能的调节点
	EnergyBalanceNodeList []BalanceNode `json:"energyBalanceNodeList"`

	// PhotovoltaicBalanceNodeList 光伏调节点
	PhotovoltaicBalanceNodeList []BalanceNode `json:"photovoltaicBalanceNodeList"`

	// Type2BalanceNode 类型 -> List<BalanceNode> (储能的调节点、光伏调节点)
	Type2BalanceNode map[enums.EquipmentTypeEnum][]BalanceNode `json:"type2BalanceNode"`

	// BalanceDispatchType 平衡调度类型 (0-充电, 1-放电)
	BalanceDispatchType enums.BalanceDispatchType `json:"balanceDispatchType"`

	// SumNeedToBalanceP 总共需要调节功率p
	SumNeedToBalanceP float64 `json:"sumNeedToBalanceP"`

	// SumNeedToBalanceEffect 总共需要调节的影响（电压或者电流）
	SumNeedToBalanceEffect float64 `json:"sumNeedToBalanceEffect"`

	// WillToP 剩余的待调节p
	WillToP float64 `json:"willToP"`

	// WillToEffect 剩余的待调节的影响
	WillToEffect float64 `json:"willToEffect"`

	// CurrentP1 当前功率
	CurrentP1 float32 `json:"currentP1"`

	// CurrentI 当前电流
	CurrentI float64 `json:"currentI"`

	// CurrentU 当前电压
	CurrentU float64 `json:"currentU"`

	// OutputMap 台区id -> 输出值
	OutputMap map[string]BalanceOutput `json:"outputMap"`

	// ControlManageId 控制管理ID
	ControlManageId string `json:"controlManageId"`

	// BalanceControlLogs 平衡控制日志列表
	BalanceControlLogs []*BalanceControlLog `json:"balanceControlLogs"`

	// BalanceInput 平衡输入
	BalanceInput *BalanceInput `json:"balanceInput"`

	// BalanceManager 平衡管理器
	BalanceManager *BalanceManager `json:"balanceManager"`

	// BreakUp 是否流程中断了，可能是异常了
	BreakUp bool `json:"breakUp"`

	// Reason 原因
	Reason string `json:"reason"`

	// MeetZoneIdToZone 符合条件的台区，例如：台区必须有储能
	MeetZoneIdToZone map[string]ZoneInfo `json:"meetZoneIdToZone"`

	// Now 当前时间
	Now string `json:"now"`
}

// SensitivityOut 灵敏度输出
// 方法作用：存储灵敏度矩阵和节点映射关系
// 必要性：灵敏度算法的核心数据结构
type SensitivityOut struct {
	// Tree 树形结构
	Tree map[int][]int `json:"tree"`

	// SensitivityP 有功功率灵敏度矩阵
	SensitivityP [][]float64 `json:"sensitivityP"`

	// SensitivityQ 无功功率灵敏度矩阵
	SensitivityQ [][]float64 `json:"sensitivityQ"`

	// EdgeMap 边id与数字id的映射
	EdgeMap map[string]int `json:"edgeMap"`

	// TopologicalMatrix 拓扑矩阵
	TopologicalMatrix [][]int `json:"topologicalMatrix"`

	// IdToNumber 节点ID到编号的映射
	IdToNumber map[string]int `json:"idToNumber"`

	// Resistances 节点间的电阻
	Resistances []float64 `json:"resistances"`

	// Reactances 节点间的电抗
	Reactances []float64 `json:"reactances"`

	// Voltages 节点电压
	Voltages []float64 `json:"voltages"`
}

// SensitivityBalanceNode 灵敏度平衡节点
// 方法作用：存储台区储能设备的灵敏度信息和分配功率
// 必要性：用于功率分配的节点数据结构
type SensitivityBalanceNode struct {
	// CourtsId 台区ID
	CourtsId string `json:"courtsId"`

	// CourtsName 台区名称
	CourtsName string `json:"courtsName"`

	// EquipmentType 设备类型
	EquipmentType enums.EquipmentTypeEnum `json:"equipmentType"`

	// Sensitivity 灵敏度系数
	Sensitivity float64 `json:"sensitivity"`

	// K 灵敏度系数k
	K float64 `json:"k"`

	// GenMaxEffect 最大影响值
	GenMaxEffect float64 `json:"genMaxEffect"`

	// AllocatedP 分配的功率
	AllocatedP float64 `json:"allocatedP"`

	// RangeVO 调节范围
	RangeVO *RangeVO `json:"rangeVO"`

	// RelatedSwitchId 关联的开关ID
	RelatedSwitchId string `json:"relatedSwitchId"`

	// RangeDataVO 调节范围数据VO
	RangeDataVO *RangeDataVO `json:"rangeDataVO"`

	// AllocatedEffect 分配的效果值
	AllocatedEffect float64 `json:"allocatedEffect"`

	// CanToAllocateP 还可以分配的功率
	CanToAllocateP float64 `json:"canToAllocateP"`

	// CanToEffect 还可以分配的效果
	CanToEffect float64 `json:"canToEffect"`

	// LackToEffect 缺少的效果
	LackToEffect float64 `json:"lackToEffect"`

	// LackToBalanceP0 缺少的平衡功率
	LackToBalanceP0 float64 `json:"lackToBalanceP0"`
}

// RadioAreaDTO 查询台区参数
// 对应Java的RadioAreaDTO
type RadioAreaDTO struct {
	// FeederMrid 馈线ID
	FeederMrid string `json:"feederMrid"`

	// Types 类型列表：PHOTOVOLTAIC(光伏)、STORAGE(储能)
	Types []*enums.EquipmentTypeEnum `json:"types"`
}

// RadioAreaAndTransformerVO 台区和变电站VO
// 方法作用：存储台区与变电站的关联信息
// 必要性：用于确定可调节的设备
type RadioAreaAndTransformerVO struct {
	// RadioAreaMrid 台区MRID
	RadioAreaMrid string `json:"radioAreaMrid"`

	// TransformerIds 变压器ID列表
	TransformerIds []string `json:"transformerIds"`
}

// GetCourtsId 获取台区ID
func (n *SensitivityBalanceNode) GetCourtsId() string {
	return n.CourtsId
}

// GetAllocatedP 获取分配的功率
func (n *SensitivityBalanceNode) GetAllocatedP() float64 {
	return n.AllocatedP
}

// GetEquipmentType 获取设备类型
func (n *SensitivityBalanceNode) GetEquipmentType() enums.EquipmentTypeEnum {
	return n.EquipmentType
}

// HasControlVO 控制指令推送VO
// 对应Java的HasControlVO，用于MQTT推送控制结果
type HasControlVO struct {
	// AreaTypeEnum 区域类型
	AreaTypeEnum enums.AreaTypeEnum `json:"areaTypeEnum"`

	// FeederId 馈线ID
	FeederId string `json:"feederId"`

	// BreakUp 是否中断
	BreakUp bool `json:"breakUp"`

	// ControlManageId 控制管理ID
	ControlManageId string `json:"controlManageId"`

	// ControlValue 控制值
	ControlValue float32 `json:"controlValue"`

	// SendControlTime 控制下发时间
	SendControlTime *time.Time `json:"sendControlTime"`

	// BalanceControlLogs 平衡控制日志列表
	BalanceControlLogs []*BalanceControlLog `json:"balanceControlLogs"`

	// Reason 原因
	Reason string `json:"reason"`
}

// CourtsControlVO 台区回执结果推送VO
// 必要性：馈线的 HasControlVO 表达的是"下发时刻的指令"，而台区推送的是"回执聚合后的终态结果"，
// 两者语义不同，且台区需要 managerProcessStatus/balanceStatus 才能让前端判断调节成败，因此单独定义
type CourtsControlVO struct {
	// AreaTypeEnum 区域类型（固定为 COURTS）
	AreaTypeEnum enums.AreaTypeEnum `json:"areaTypeEnum"`

	// AreaId 台区ID
	AreaId string `json:"areaId"`

	// AreaName 台区名称
	AreaName string `json:"areaName"`

	// ControlManageId 管理器ID（本轮调节的唯一标识）
	ControlManageId string `json:"controlManageId"`

	// ManagerProcessStatus 管理器流程状态：IN_PROGRESS/COMPLETED/FAILED
	ManagerProcessStatus enums.ManagerProcessStatusEnum `json:"managerProcessStatus"`

	// BalanceStatus 平衡状态：HAS_BALANCE/NO_BALANCE_HANDLING
	BalanceStatus enums.BalanceStatus `json:"balanceStatus"`

	// ControlValue 本轮总调节值
	ControlValue float32 `json:"controlValue"`

	// SendControlTime 本轮下发时间
	SendControlTime *time.Time `json:"sendControlTime"`

	// BalanceControlLogs 逐台设备的回执明细
	BalanceControlLogs []*BalanceControlLog `json:"balanceControlLogs"`

	// Reason 聚合原因（如失败台数、超时台数）
	Reason string `json:"reason"`

	// PushType 推送类型：RECEIPT-回执聚合结果（默认）/ RESULT-遥测调控结果
	// 必要性：同一 ControlManageId 会先后推送两次（回执一次、遥测采样一次），
	// 前端必须能区分，否则会把回执报文里的 ControlValue=0 当成真实响应值
	PushType string `json:"pushType,omitempty"`
}
