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

	// 注意：这里 faultId 是主键，类型为 UUID
	FaultId          string                      `gorm:"column:fault_id;primaryKey;comment:故障Id"`
	RecordNumber     string                      `gorm:"column:record_number;comment:记录编号"`
	CreateTime       time.Time                   `gorm:"column:create_time;comment:故障自愈记录创建时间"`
	FinishTime       time.Time                   `gorm:"column:finish_time;comment:故障自愈结束时间"`
	ErrorMessage     string                      `gorm:"column:error_message;comment:故障信息"`
	StartCondition   string                      `gorm:"column:start_condition;comment:故障启动条件"`
	SnapName         string                      `gorm:"column:snap_name;comment:原始断面名称"`
	GraphName        string                      `gorm:"column:graph_name;comment:图形文件名称"`
	GraphId          uint64                      `gorm:"column:graph_id;comment:图形文件Id"`
	RegionId         string                      `gorm:"column:region_id;comment:区域ID"`
	FeederId         string                      `gorm:"column:feeder_id;comment:故障线路ID"`
	OperateResult    enums.OperateResultEnum     `gorm:"column:operate_result;comment:操作结果"`
	ExecuteMethod    enums.ExecuteMethodEnum     `gorm:"column:execute_method;comment:执行方式"`
	TripGateId       string                      `gorm:"column:trip_gate_id;comment:跳闸开关ID"`
	TripGateName     string                      `gorm:"column:trip_gate_name;comment:跳闸开关名称"`
	JudgeBasisJson   string                      `gorm:"column:judge_basis_json;comment:故障判断依据JSONArray;type:varchar(1024)"`
	FaultTypeEnum    enums.FaultTypeEnum         `gorm:"column:fault_type_enum;comment:故障类型"`
	OperationVersion int                         `gorm:"column:operation_version;comment:操作记录版本号"`
	FaultType        enums.FaultRecoveryTypeEnum `gorm:"column:fault_type;comment:记录故障来源，是真实故障还是传动故障"`
	FaultAreaDesc    string                      `gorm:"column:fault_area_desc;comment:故障区间描述"`
	FeederName       string                      `gorm:"column:feeder_name;comment:线路名称"`
	StationName      string                      `gorm:"column:station_name;comment:变电站名称"`
	StationId        string                      `gorm:"column:station_id;comment:变电站id"`
	InversionStatus  string                      `gorm:"column:inversion_status;comment:反演状态"`
	AckStatus        int                         `gorm:"column:ack_status;comment:人工确认标识"`
}

// TableName 表名
func (FaultRecoveryRecord) TableName() string {
	return "t_fault_recovery_record"
}
