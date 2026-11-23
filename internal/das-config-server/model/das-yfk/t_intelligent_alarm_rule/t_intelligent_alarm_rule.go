package t_intelligent_alarm_rule

import "git.utapp.cn/das-go/internal/das-config-server/utils"

const TableNameTIntelligentAlarmRule = "t_intelligent_alarm_rule"

const (
	ColId                    = "id"
	ColAlarmName             = "alarm_name"
	ColAlarmDescription      = "alarm_description"
	ColRelatedDeviceType     = "related_device_type"
	ColRelatedDeviceTypeName = "related_device_type_name"
	ColRelatedPointAlarmType = "related_point_alarm_type"
	ColMergeIntervalTimes    = "merge_interval_times"
	ColIntervalUnit          = "interval_unit"
	ColActionCount           = "action_count"
	ColActionTimeLimit       = "action_time_limit"
	ColEventLevel            = "event_level"
	ColAlarmMethod           = "alarm_method"
	ColEnableFlag            = "enable_flag"
)

// TIntelligentAlarmRule 智能告警规则实体 mapped from table <t_intelligent_alarm_rule>
type TIntelligentAlarmRule struct {
	// ID
	Id string `gorm:"column:id;primaryKey;size:255;type:varchar(255);comment:ID" json:"id" valid:"id" example:"1234567890"`
	// 告警名称
	AlarmName string `gorm:"column:alarm_name;size:255;type:varchar(255);comment:告警名称" json:"alarmName" valid:"alarmName" example:"设备过载告警"`
	// 告警描述
	AlarmDescription string `gorm:"column:alarm_description;size:1024;type:varchar(1024);comment:告警描述" json:"alarmDescription" valid:"alarmDescription" example:"当设备负载超过阈值时触发告警"`
	// 关联设备类型(支持字符串或数字格式)
	RelatedDeviceType utils.FlexibleInt `gorm:"column:related_device_type;type:int;comment:关联设备类型" json:"relatedDeviceType" valid:"relatedDeviceType" example:"1"`
	// 关联设备类型名称
	RelatedDeviceTypeName string `gorm:"column:related_device_type_name;size:255;type:varchar(255);comment:关联设备类型名称" json:"relatedDeviceTypeName" valid:"relatedDeviceTypeName" example:"变压器"`
	// 关联点告警类型
	RelatedPointAlarmType string `gorm:"column:related_point_alarm_type;size:64;type:varchar(64);comment:关联点告警类型" json:"relatedPointAlarmType" valid:"relatedPointAlarmType" example:"FREQUENT_ALARM"`
	// 合并时间间隔(支持字符串或数字格式)
	MergeIntervalTimes utils.FlexibleInt `gorm:"column:merge_interval_times;type:int;comment:合并时间间隔" json:"mergeIntervalTimes" valid:"mergeIntervalTimes" example:"5"`
	// 合并时间间隔单位
	IntervalUnit string `gorm:"column:interval_unit;size:32;type:varchar(32);comment:合并时间间隔单位" json:"intervalUnit" valid:"intervalUnit" example:"MINUTES"`
	// 合并时间间隔单位描述(非数据库字段,仅用于返回)
	IntervalUnitDesc string `gorm:"-" json:"intervalUnitDesc,omitempty" valid:"-" example:"分钟"`
	// 动作次数(支持字符串或数字格式)
	ActionCount utils.FlexibleInt `gorm:"column:action_count;type:int;comment:动作次数" json:"actionCount" valid:"actionCount" example:"3"`
	// 动作时限(秒)(支持字符串或数字格式)
	ActionTimeLimit utils.FlexibleInt `gorm:"column:action_time_limit;type:int;comment:动作时限(秒)" json:"actionTimeLimit" valid:"actionTimeLimit" example:"60"`
	// 事件等级
	EventLevel string `gorm:"column:event_level;size:32;type:varchar(32);comment:事件等级" json:"eventLevel" valid:"eventLevel" example:"HIGH"`
	// 告警方式
	AlarmMethod string `gorm:"column:alarm_method;size:255;type:varchar(255);comment:告警方式" json:"alarmMethod" valid:"alarmMethod" example:"SMS,EMAIL"`
	// 是否启用
	EnableFlag bool `gorm:"column:enable_flag;type:tinyint(1);comment:是否启用" json:"enableFlag" valid:"enableFlag" example:"true"`
	// 关联点告警类型描述（非数据库字段，仅用于返回）
	RelatedPointAlarmTypeDesc string `gorm:"-" json:"relatedPointAlarmTypeDesc,omitempty" valid:"-" example:"跳闸故障"`
}

// TableName TIntelligentAlarmRule's table name
func (*TIntelligentAlarmRule) TableName() string {
	return TableNameTIntelligentAlarmRule
}
