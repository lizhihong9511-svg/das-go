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

	OperationId         uint64                   `gorm:"column:operation_id;primaryKey;comment:操作项operationId"`
	FaultId             string                   `gorm:"column:fault_id;comment:故障Id"`
	DeviceId            string                   `gorm:"column:device_id;comment:操作设备ID"`
	DeviceName          string                   `gorm:"column:device_name;comment:操作设备名称"`
	MainType            string                   `gorm:"column:main_type;comment:操作设备主类型"`
	SubType             string                   `gorm:"column:sub_type;comment:操作设备子类型"`
	OperateContent      enums.OperateContentEnum `gorm:"column:operate_content;comment:操作内容"`
	OperateArea         enums.OperateAreaEnum    `gorm:"column:operate_area;comment:操作区域"`
	OperateResult       enums.OperateResultEnum  `gorm:"column:operate_result;comment:操作结果"`
	IntervalType        enums.IntervalTypeEnum   `gorm:"column:interval_type;comment:区间类型"`
	FeederId            string                   `gorm:"column:feeder_id;comment:线路ID"`
	WarnMessage         string                   `gorm:"column:warn_message;comment:告警信息"`
	ProcessType         enums.ProcessTypeEnum    `gorm:"column:process_type;comment:流程类型"`
	TryTimes            *int                     `gorm:"column:try_times;comment:自动遥控重试次数;default:0"`
	OperationVersion    *int                     `gorm:"column:operation_version;comment:操作记录版本"`
	ControlResults      *int                     `gorm:"column:control_results;comment:遥控结果"`
	TransferBlockNo     *int                     `gorm:"column:transfer_block_no;comment:转供块编号"`
	BlockOperationSeq   *int                     `gorm:"column:block_operation_seq;comment:转供块内操作序号"`
	BlockSchemeNo       string                   `gorm:"column:block_scheme_no;comment:转供块内方案号"`
	BlockSchemeSelected *int                     `gorm:"column:block_scheme_selected;comment:转供方案是否选择"`
}

// TableName 表名
func (Operation) TableName() string {
	return "t_operation"
}
