package api

import (
	"time"

	"git.utapp.cn/das-go/internal/das-fault-server/enums"
)

/**
 * @author wangshuo1
 * @time 2026/5/21 15:08
 * @desc
 * @version 1.0
 */

// FaultRecoveryRecord 故障自愈记录表
// @TableName("t_fault_recovery_record")
type FaultRecoveryRecord struct {
	BaseModel // 继承基础实体

	FaultId          string                      `gorm:"column:fault_id;primaryKey;comment:故障Id" json:"faultId,omitempty"`
	RecordNumber     string                      `gorm:"column:record_number;comment:记录编号" json:"recordNumber,omitempty"`
	CreateTime       *time.Time                  `gorm:"column:create_time;comment:故障自愈记录创建时间" json:"createTime,omitempty"`
	FinishTime       *time.Time                  `gorm:"column:finish_time;comment:故障自愈结束时间" json:"finishTime,omitempty"`
	ErrorMessage     string                      `gorm:"column:error_message;comment:故障信息" json:"errorMessage,omitempty"`
	StartCondition   string                      `gorm:"column:start_condition;comment:故障启动条件" json:"startCondition,omitempty"`
	SnapName         string                      `gorm:"column:snap_name;comment:原始断面名称" json:"snapName,omitempty"`
	GraphName        string                      `gorm:"column:graph_name;comment:图形文件名称" json:"graphName,omitempty"`
	GraphId          uint64                      `gorm:"column:graph_id;comment:图形文件Id" json:"graphId,omitempty"`
	RegionId         string                      `gorm:"column:region_id;comment:区域ID" json:"regionId,omitempty"`
	FeederId         string                      `gorm:"column:feeder_id;comment:故障线路ID" json:"feederId,omitempty"`
	OperateResult    enums.OperateResultEnum     `gorm:"column:operate_result;comment:操作结果" json:"operateResult,omitempty"`
	ExecuteMethod    enums.ExecuteMethodEnum     `gorm:"column:execute_method;comment:执行方式" json:"executeMethod,omitempty"`
	TripGateId       string                      `gorm:"column:trip_gate_id;comment:跳闸开关ID" json:"tripGateId,omitempty"`
	TripGateName     string                      `gorm:"column:trip_gate_name;comment:跳闸开关名称" json:"tripGateName,omitempty"`
	JudgeBasisJson   string                      `gorm:"column:judge_basis_json;comment:故障判断依据JSONArray;type:varchar(1024)" json:"judgeBasisJson,omitempty"`
	FaultTypeEnum    enums.FaultTypeEnum         `gorm:"column:fault_type_enum;comment:故障类型" json:"faultTypeEnum,omitempty"`
	OperationVersion int                         `gorm:"column:operation_version;comment:操作记录版本号" json:"operationVersion,omitempty"`
	FaultType        enums.FaultRecoveryTypeEnum `gorm:"column:fault_type;comment:记录故障来源，是真实故障还是传动故障" json:"faultType,omitempty"`
	FaultAreaDesc    string                      `gorm:"column:fault_area_desc;comment:故障区间描述" json:"faultAreaDesc,omitempty"`
	FeederName       string                      `gorm:"column:feeder_name;comment:线路名称" json:"feederName,omitempty"`
	StationName      string                      `gorm:"column:station_name;comment:变电站名称" json:"stationName,omitempty"`
	StationId        string                      `gorm:"column:station_id;comment:变电站id" json:"stationId,omitempty"`
	AckStatus        int                         `gorm:"column:ack_status;comment:人工确认标识" json:"ackStatus,omitempty"`
}

// TableName 表名
func (FaultRecoveryRecord) TableName() string {
	return "t_fault_recovery_record"
}

// FaultRecoveryRecordDTO 故障自愈记录DTO
// 对应 Java: FaultRecoveryRecordDTO
type FaultRecoveryRecordDTO struct {
	FaultId         string                  `json:"faultId"`         // 故障Id
	RecordNumber    string                  `json:"recordNumber"`    // 记录编号
	CreateTime      string                  `json:"createTime"`      // 故障发生时间
	ErrorMessage    string                  `json:"errorMessage"`    // 故障信息
	StartCondition  string                  `json:"startCondition"`  // 故障启动条件
	SnapName        string                  `json:"snapName"`        // 原始断面名称
	GraphName       string                  `json:"graphName"`       // 图形文件名称
	GraphId         string                  `json:"graphId"`         // 图形文件Id
	RegionId        string                  `json:"regionId"`        // 区域ID
	FeederId        string                  `json:"feederId"`        // 故障线路名称
	OperateResult   enums.OperateResultEnum `json:"operateResult"`   // 操作结果
	ExecuteMethod   string                  `json:"executeMethod"`   // 执行方式（中文描述）
	FaultTypeEnum   enums.FaultTypeEnum     `json:"faultTypeEnum"`   // 故障类型
	FeederName      string                  `json:"feederName"`      // 线路名称
	StationName     string                  `json:"stationName"`     // 变电站名称
	StationId       string                  `json:"stationId"`       // 变电站id
	TripGateId      string                  `json:"tripGateId"`      // 跳闸开关ID
	InversionStatus string                  `json:"inversionStatus"` // 反演状态
}

// FaultRecoveryRecordPageReqDTO 故障自愈记录分页查询请求DTO
// 对应 Java: FaultRecoveryRecordPageReqDTO
type FaultRecoveryRecordPageReqDTO struct {
	PageIndex             int                         `json:"pageIndex"`             // 页码
	PageSize              int                         `json:"pageSize"`              // 每页大小
	FeederId              string                      `json:"feederId"`              // 故障线路id
	GraphId               uint64                      `json:"graphId"`               // 图形文件Id
	OperateResult         enums.OperateResultEnum     `json:"operateResult"`         // 操作结果
	ExecuteMethod         enums.ExecuteMethodEnum     `json:"executeMethod"`         // 执行方式
	FaultTypeEnum         enums.FaultTypeEnum         `json:"faultTypeEnum"`         // 故障类型
	FaultRecoveryTypeEnum enums.FaultRecoveryTypeEnum `json:"faultRecoveryTypeEnum"` // 故障来源类型
	FeederName            string                      `json:"feederName"`            // 故障线路名称
	RegionId              string                      `json:"regionId"`              // 区域id
	StationId             string                      `json:"stationId"`             // 变电站id
	StationName           string                      `json:"stationName"`           // 变电站名称
	BeginTime             string                      `json:"beginTime"`             // 开始时间
	EndTime               string                      `json:"endTime"`               // 结束时间
	FaultDevice           string                      `json:"faultDevice"`           // 设备名称（用于模糊查询跳闸开关名称）
	FaultDeviceId         string                      `json:"faultDeviceId"`         // 设备Id
}
