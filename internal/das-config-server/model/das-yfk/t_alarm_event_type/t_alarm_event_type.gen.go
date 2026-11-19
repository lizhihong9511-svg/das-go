package t_alarm_event_type

const TableNameTAlarmEventType = "t_alarm_event_type"

const (
	ColEventType      = "event_type"
	ColEventTypeName  = "event_type_name"
	ColEventClass     = "event_class"
	ColEventClassName = "event_class_name"
	ColEventLevelId   = "event_level_id"
	ColEventLevel     = "event_level"
	ColEventLevelMode = "event_level_mode"
	ColEnabled        = "enabled"
)

// TAlarmEventType mapped from table <t_alarm_event_type>
type TAlarmEventType struct {
	// 事件类型
	// Required: true
	EventType string `gorm:"column:event_type;primaryKey;type:varchar(255);not null;comment:事件类型" json:"eventType" valid:"eventType"`
	// 事件类型
	EventTypeName string `gorm:"column:event_type_name;type:varchar(255);comment:事件类型" json:"eventTypeName" valid:"eventTypeName"`
	// 事件分类
	EventClass string `gorm:"column:event_class;type:varchar(64);comment:事件分类" json:"eventClass" valid:"eventClass"`
	// 事件分类
	EventClassName string `gorm:"column:event_class_name;type:varchar(255);comment:事件分类" json:"eventClassName" valid:"eventClassName"`
	// 事件等级id
	EventLevelId string `gorm:"column:event_level_id;type:varchar(255);comment:事件等级id" json:"eventLevelId" valid:"eventLevelId"`
	// 事件等级
	EventLevel string `gorm:"column:event_level;type:varchar(64);comment:事件等级" json:"eventLevel" valid:"eventLevel"`
	// 事件等级方式
	EventLevelMode int `gorm:"column:event_level_mode;comment:事件等级方式" json:"eventLevelMode" valid:"eventLevelMode"`
	// 是否启用
	Enabled int `gorm:"column:enabled;comment:是否启用" json:"enabled" valid:"enabled"`
}

// TableName TAlarmEventType's table name
func (*TAlarmEventType) TableName() string {
	return TableNameTAlarmEventType
}
