package api

import "time"

/**
 * @author wangshuo1
 * @time 2026/6/9 14:38
 * @desc 负荷转供相关参数DTO
 * @version 1.0
 */

// FaLoadTransferDTO 负荷转供相关参数DTO
type FaLoadTransferDTO struct {
	// 业务类型 =1 事故业务
	NService int `json:"nService"`

	// 请求种别
	// =1 隔离操作票编制
	// =2 电源侧恢复供电
	// =3 负荷侧恢复供电
	// =4 负荷转供计算
	// =5 编制恢复操作票
	NReqKind int `json:"nReqKind"`

	// 故障件名id
	FaultId string `json:"FaultId"`

	// 配电线id
	FeederID string `json:"feedId"`

	// 配电线name
	FeederName string `json:"feederName"`

	// 变电站name
	StationName string `json:"stationName"`

	// 图id
	GraphID string `json:"graphId"`

	// 跳闸设备或者转供设备ID
	TripDevID string `json:"tripDevId"`

	// 排除区间id
	StrDelAreaID string `json:"strDelAreaId"`

	// 获取所有设备
	StrTransferList string `json:"strTransferList"`

	// 排除的设备id
	StrDelEquip string `json:"strDelEquip"`

	// 是否自动标识
	// =1此时为自动模式=0此时为手动模式
	IsAutos int `json:"isAutos"`
}

// TransferLinePriority 转供线路优先级表
type TransferLinePriority struct {
	Id       string `gorm:"primaryKey;column:id;comment:id" json:"id"`
	Priority int    `gorm:"column:priority;comment:优先级" json:"priority"`
	LineName string `gorm:"column:line_name;comment:线路名称" json:"lineName"`
}

// TableName 指定表名
func (TransferLinePriority) TableName() string {
	return "t_transfer_line_priority"
}

// LoadStatisticsVO 负荷信息统计VO
type LoadStatisticsVO struct {
	// 记录ID
	ID string `json:"id"`
	// 设备ID
	Mrid string `json:"mrid"`
	// 设备名称。区段名称为首设备名称_下游区段
	Name string `json:"name"`
	// 馈线ID
	FeederMrid string `json:"feederMrid"`
	// 馈线名称
	FeederName string `json:"feederName"`
	// 负荷值(A)
	Value float64 `json:"value"`
	// 设备类型
	EquipmentType int `json:"equipmentType"`
	// 设备类型名称
	EquipmentTypeName string `json:"equipmentTypeName"`
	// 所属子区域ID
	SubregionMrid string `json:"subregionMrid"`
	// 负荷时间
	Time time.Time `json:"time"`
	// 额定电流
	RatedCurrent float64 `json:"ratedCurrent"`
}

// LoadStatisticsStatus 负荷统计状态表
// 对应表：load_statistics_status
type LoadStatisticsStatus struct {
	// 主键ID
	ID string `gorm:"column:id;primaryKey;comment:主键ID" json:"id"` // 对应 @TableId(type = IdType.INPUT)

	// 数据时间点
	DataTime time.Time `gorm:"column:data_time;comment:数据时间点" json:"dataTime"`

	// 状态：0-写入中，1-写入完成
	Status int `gorm:"column:status;comment:状态：0-写入中，1-写入完成" json:"status"`

	// 应写入的图数量
	GraphCount int `gorm:"column:graph_count;comment:应写入的图数量" json:"graphCount"`

	// 已完成写入的图数量
	CompletedGraphCount int `gorm:"column:completed_graph_count;comment:已完成写入的图数量" json:"completedGraphCount"`

	// 开始写入时间
	StartTime time.Time `gorm:"column:start_time;comment:开始写入时间" json:"startTime"`

	// 完成写入时间
	EndTime time.Time `gorm:"column:end_time;comment:完成写入时间" json:"endTime"`
}

// TableName 指定表名
func (LoadStatisticsStatus) TableName() string {
	return "load_statistics_status"
}

const TableNameLoadStatistics = "load_statistics"

// LoadStatistics 负荷信息统计表（对应Java @TableName load_statistics）
type LoadStatistics struct {
	// id
	Id string `gorm:"column:id;primaryKey;comment:id" json:"id"`

	// 设备id
	Mrid string `gorm:"column:mrid;comment:设备id" json:"mrid"`

	// 设备名称。区段名称为首设备名称_下游区段
	Name string `gorm:"column:name;comment:设备名称。区段名称为首设备名称_下游区段" json:"name"`

	// 馈线id
	FeederMrid string `gorm:"column:feeder_mrid;comment:馈线id" json:"feederMrid"`

	// 馈线名称
	FeederName string `gorm:"column:feeder_name;comment:馈线名称" json:"feederName"`

	// 负荷值(A)
	Value float64 `gorm:"column:value;comment:负荷值(A)" json:"value"`

	// 设备类型
	EquipmentType int `gorm:"column:equipment_type;comment:设备类型" json:"equipmentType"`

	// 设备类型名称
	EquipmentTypeName string `gorm:"column:equipment_type_name;comment:设备类型名称" json:"equipmentTypeName"`

	// 所属子区域id
	SubregionMrid string `gorm:"column:subregion_mrid;comment:所属子区域id" json:"subregionMrid"`

	// 负荷时间
	Time time.Time `gorm:"column:time;comment:负荷时间" json:"time"`

	// 额定电流，对应Java BigDecimal
	RatedCurrent float64 `gorm:"column:rated_current;comment:额定电流，对应Java BigDecimal" json:"ratedCurrent"`

	// 创建时间
	CreateTime time.Time `gorm:"column:create_time;comment:创建时间" json:"createTime"`
}

// TableName 返回表名
func (LoadStatistics) TableName() string {
	return TableNameLoadStatistics
}

// LoadTransferAnalysisDTO 转供方案分析DTO
type LoadTransferAnalysisDTO struct {
	// 序号
	SeqNo string `json:"seqNo"`
	// 待转区域
	PendingTransferArea string `json:"pendingTransferArea"`
	// 故障id
	FaultId string `json:"faultId"`
	// 变电站
	SubstationName string `json:"substationName"`
	// 配电线
	FeederName string `json:"feederName"`
	// 实际转代区域
	TransferArea string `json:"transferArea"`
	// 转出负荷(A)
	TransferLoad float64 `json:"transferLoad"`
	// 转供用户数
	TransferUserCount int `json:"transferUserCount"`
	// 转供公变数量
	PublicPtNums int `json:"publicPtNums"`
	// 转供专变数量
	PrivatePtNums int `json:"privatePtNums"`
	// 转代线路
	ReplacementFeeder string `json:"replacementFeeder"`
	// 联络开关
	TieSwitch string `json:"tieSwitch"`
	// 当前负载(%)
	CurrentLoadRate float64 `json:"currentLoadRate"`
	// 转供后负载(%)
	AfterTransferLoadRate float64 `json:"afterTransferLoadRate"`
	// 是否允许环网
	AllowLoopNetwork bool `json:"allowLoopNetwork"`
	// 是否选择方案
	IsSelected bool `json:"isSelected"`
	// 转供区域方案号
	TransferAreaPlanNo string `json:"transferAreaPlanNo"`
	// 转供区域编号
	TransferAreaNo int `json:"transferAreaNo"`
	// 是否负荷拆分方案
	IsLoadSplitter bool `json:"isloadSplitter"`
	// 是否方案固化（固化线路）
	IsFixedLine bool `json:"isFixedLine"`
}
