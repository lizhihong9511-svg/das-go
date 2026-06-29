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

	OperationID         string                   `gorm:"column:operation_id;primaryKey;comment:操作项operationId" json:"operationId,omitempty"`
	FaultID             string                   `gorm:"column:fault_id;comment:故障Id" json:"faultId,omitempty"`
	DeviceID            string                   `gorm:"column:device_id;comment:操作设备ID" json:"deviceId,omitempty"`
	DeviceName          string                   `gorm:"column:device_name;comment:操作设备名称" json:"deviceName,omitempty"`
	MainType            string                   `gorm:"column:main_type;comment:操作设备主类型" json:"mainType,omitempty"`
	SubType             string                   `gorm:"column:sub_type;comment:操作设备子类型" json:"subType,omitempty"`
	OperateContent      enums.OperateContentEnum `gorm:"column:operate_content;comment:操作内容" json:"operateContent,omitempty"`
	OperateArea         enums.OperateAreaEnum    `gorm:"column:operate_area;comment:操作区域" json:"operateArea,omitempty"`
	OperateResult       enums.OperateResultEnum  `gorm:"column:operate_result;comment:操作结果" json:"operateResult,omitempty"`
	IntervalType        enums.IntervalTypeEnum   `gorm:"column:interval_type;comment:区间类型" json:"intervalType,omitempty"`
	FeederID            string                   `gorm:"column:feeder_id;comment:线路ID" json:"feederId,omitempty"`
	WarnMessage         string                   `gorm:"column:warn_message;comment:告警信息" json:"warnMessage,omitempty"`
	ProcessType         enums.ProcessTypeEnum    `gorm:"column:process_type;comment:流程类型" json:"processType,omitempty"`
	TryTimes            int                      `gorm:"column:try_times;comment:自动遥控重试次数;default:0" json:"tryTimes,omitempty"`
	OperationVersion    int                      `gorm:"column:operation_version;comment:操作记录版本" json:"operationVersion,omitempty"`
	ControlResults      int                      `gorm:"column:control_results;comment:遥控结果" json:"controlResults,omitempty"`
	TransferBlockNo     int                      `gorm:"column:transfer_block_no;comment:转供块编号" json:"transferBlockNo,omitempty"`
	BlockOperationSeq   int                      `gorm:"column:block_operation_seq;comment:转供块内操作序号" json:"blockOperationSeq,omitempty"`
	BlockSchemeNo       string                   `gorm:"column:block_scheme_no;comment:转供块内方案号" json:"blockSchemeNo,omitempty"`
	BlockSchemeSelected int                      `gorm:"column:block_scheme_selected;comment:转供方案是否选择" json:"blockSchemeSelected,omitempty"`
}

// TableName 表名
func (Operation) TableName() string {
	return "t_operation"
}
