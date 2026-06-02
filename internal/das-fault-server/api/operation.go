package api

import "git.utapp.cn/das-go/internal/das-fault-server/enums"

/**
 * @author wangshuo1
 * @time 2026/5/21 13:50
 * @desc 操作项表
 * @version 1.0
 */

// Operation 操作项表
// @Table("操作项表")
// @TableName("t_operation")
type Operation struct {
	BaseModel

	OperationID         string                   `gorm:"column:operation_id;primaryKey;comment:操作项operationId" json:"operation_id"`
	FaultID             string                   `gorm:"column:fault_id;comment:故障Id" json:"fault_id"`
	DeviceID            string                   `gorm:"column:device_id;comment:操作设备ID" json:"device_id"`
	DeviceName          string                   `gorm:"column:device_name;comment:操作设备名称" json:"device_name"`
	MainType            string                   `gorm:"column:main_type;comment:操作设备主类型" json:"main_type"`
	SubType             string                   `gorm:"column:sub_type;comment:操作设备子类型" json:"sub_type"`
	OperateContent      enums.OperateContentEnum `gorm:"column:operate_content;comment:操作内容" json:"operate_content"`
	OperateArea         enums.OperateAreaEnum    `gorm:"column:operate_area;comment:操作区域" json:"operate_area"`
	OperateResult       enums.OperateResultEnum  `gorm:"column:operate_result;comment:操作结果" json:"operate_result"`
	IntervalType        enums.IntervalTypeEnum   `gorm:"column:interval_type;comment:区间类型" json:"interval_type"`
	FeederID            string                   `gorm:"column:feeder_id;comment:线路ID" json:"feeder_id"`
	WarnMessage         string                   `gorm:"column:warn_message;comment:告警信息" json:"warn_message"`
	ProcessType         enums.ProcessTypeEnum    `gorm:"column:process_type;comment:流程类型" json:"process_type"`
	TryTimes            int                      `gorm:"column:try_times;comment:自动遥控重试次数;default:0" json:"try_times"`
	OperationVersion    int                      `gorm:"column:operation_version;comment:操作记录版本" json:"operation_version"`
	ControlResults      int                      `gorm:"column:control_results;comment:遥控结果" json:"control_results"`
	TransferBlockNo     int                      `gorm:"column:transfer_block_no;comment:转供块编号" json:"transfer_block_no"`
	BlockOperationSeq   int                      `gorm:"column:block_operation_seq;comment:转供块内操作序号" json:"block_operation_seq"`
	BlockSchemeNo       string                   `gorm:"column:block_scheme_no;comment:转供块内方案号" json:"block_scheme_no"`
	BlockSchemeSelected int                      `gorm:"column:block_scheme_selected;comment:转供方案是否选择" json:"block_scheme_selected"`
}

// TableName 表名
func (Operation) TableName() string {
	return "t_operation"
}
