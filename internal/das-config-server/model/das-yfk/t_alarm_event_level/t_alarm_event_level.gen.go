package t_alarm_event_level

import (
	"git.utapp.cn/das-go/internal/das-config-server/enums/event_enum_interFace"
)

const TableNameTAlarmEventLevel = "t_alarm_event_level"

const (
	ColId               = "id"
	ColLevelName        = "level_name"
	ColLevelMode        = "level_mode"
	ColLevelAction      = "level_action"
	ColLevelDescription = "level_description"
)

// TAlarmEventLevel 告警事件等级表
type TAlarmEventLevel struct {
	// 事件等级id
	// Required: true
	Id string `gorm:"column:id;primaryKey;type:varchar(64);comment:事件等级id" json:"id"`
	// 事件等级名称
	LevelName string `gorm:"column:level_name;type:varchar(255);comment:事件等级名称" json:"levelName"`
	// 事件等级分类
	LevelMode event_enum_interFace.EventLevelModeEnum `gorm:"column:level_mode;type:varchar(50);comment:事件等级分类" json:"levelMode"`
	// 行为
	LevelAction string `gorm:"column:level_action;type:varchar(255);comment:行为" json:"levelAction"`
	// 行为描述
	LevelDescription string `gorm:"column:level_description;type:text;comment:行为描述" json:"levelDescription"`
}

// TableName TAlarmEventLevel's table name
func (*TAlarmEventLevel) TableName() string {
	return TableNameTAlarmEventLevel
}
