package api

/**
* @author yangzhao
* @version 1.0
* Create by 2026/5/25 14:48
* @description:  故障模拟产生的故障记录表
 */

import (
	"time"

	"git.utapp.cn/das-go/internal/das-fault-server/enums"
)

type FaultSimulationRecord struct {
	FaultId               string              `gorm:"column:fault_id;primaryKey;comment:故障Id"`
	CreateTime            time.Time           `gorm:"column:create_time;comment:故障模拟时间"`
	SnapName              string              `gorm:"column:snap_name;comment:断面名称"`
	GraphId               string              `gorm:"column:graph_id;comment:图id"`
	GraphName             string              `gorm:"column:graph_name;comment:图名称"`
	FeederId              string              `gorm:"column:feeder_id;comment:馈线id"`
	RecordNumber          string              `gorm:"column:record_number;comment:记录编号"`
	TripGateId            string              `gorm:"column:trip_gate_id;comment:跳闸开关id"`
	TripGateName          string              `gorm:"column:trip_gate_name;comment:跳闸开关名称"`
	FaultUpGateId         string              `gorm:"column:fault_up_gate_id;comment:故障上游开关id"`
	FaultUpGateName       string              `gorm:"column:fault_up_gate_name;comment:故障上游开关名称"`
	FaultTypeEnum         enums.FaultTypeEnum `gorm:"column:fault_type_enum;comment:故障类型"`
	RegionId              string              `gorm:"column:region_id;comment:区域id"`
	CreateUserId          string              `gorm:"column:create_user_id;comment:创建人id"`
	CreateUserName        string              `gorm:"column:create_user_name;comment:创建人姓名"`
	FaultAreaDesc         string              `gorm:"column:fault_area_desc;comment:故障区域描述"`
	IsTest                enums.CheckEnum     `gorm:"column:is_test;comment:是否已经调试"`
	TestUserId            string              `gorm:"column:test_user_id;comment:调试人员id"`
	TestUserName          string              `gorm:"column:test_user_name;comment:调试人员姓名"`
	TestStartTime         *time.Time          `gorm:"column:test_start_time;comment:调试开始时间"`
	TestEndTime           *time.Time          `gorm:"column:test_end_time;comment:调试结束时间"`
	IsDriving             enums.CheckEnum     `gorm:"column:is_driving;comment:是否已经传动"`
	DrivingStartTime      *time.Time          `gorm:"column:driving_start_time;comment:传动开始时间"`
	DrivingEndTime        *time.Time          `gorm:"column:driving_end_time;comment:传动结束时间"`
	IndependentSupplyDesc string              `gorm:"column:independent_supply_desc;comment:独立供电描述"`
	GraphVersion          string              `gorm:"column:graph_version;comment:当前记录的图形版本"`
	ChargeUserId          string              `gorm:"column:charge_user_id;comment:责任人id"`
	ChargeUserName        string              `gorm:"column:charge_user_name;comment:责任人姓名"`
	ApproveTime           *time.Time          `gorm:"column:approve_time;comment:审批时间"`
	TestTime              *time.Time          `gorm:"column:test_time;comment:测试时间"`
}

func (FaultSimulationRecord) TableName() string {
	return "t_fault_simulation_record"
}
