package event_enum_interFace

// EventTypeEnum 事件类型枚举
type EventTypeEnum struct {
	Name string
	Type int
}

// 预定义的事件类型枚举值
var (
	TRIP_FAULT        = EventTypeEnum{Name: "跳闸事故", Type: 1}
	GROUND_FAULT      = EventTypeEnum{Name: "接地事故", Type: 5}
	DEVICE_SHAKE      = EventTypeEnum{Name: "设备抖动异常提示", Type: 6}
	CHANNEL_BREAK     = EventTypeEnum{Name: "通道中断", Type: 8}
	TERMINAL_ABNORMAL = EventTypeEnum{Name: "终端异常告警", Type: 9}
	ACTION_SIGNAL     = EventTypeEnum{Name: "动作未复归信号", Type: 10}
	NODE_OFFLINE      = EventTypeEnum{Name: "节点离线", Type: 11}
	CLOSE_LOOP        = EventTypeEnum{Name: "合环运行", Type: 12}
	LOST_PATH         = EventTypeEnum{Name: "失去转代路径", Type: 13}
	SCU_ALARM         = EventTypeEnum{Name: "SCU告警", Type: 14}
)

// GetByType 根据类型获取枚举值
func GetByType(typeStr string) *EventTypeEnum {
	switch typeStr {
	case "TRIP_FAULT":
		return &TRIP_FAULT
	case "GROUND_FAULT":
		return &GROUND_FAULT
	case "DEVICE_SHAKE":
		return &DEVICE_SHAKE
	case "CHANNEL_BREAK":
		return &CHANNEL_BREAK
	case "TERMINAL_ABNORMAL":
		return &TERMINAL_ABNORMAL
	case "ACTION_SIGNAL":
		return &ACTION_SIGNAL
	case "NODE_OFFLINE":
		return &NODE_OFFLINE
	case "CLOSE_LOOP":
		return &CLOSE_LOOP
	case "LOST_PATH":
		return &LOST_PATH
	case "SCU_ALARM":
		return &SCU_ALARM
	default:
		return nil
	}
}

// ConditionAttributeEnum 事件条件属性类型枚举
type ConditionAttributeEnum struct {
	Name string
}

// 预定义的条件属性类型枚举值
var (
	START      = ConditionAttributeEnum{Name: "启动条件"}
	CONSTRAINT = ConditionAttributeEnum{Name: "约束条件"}
	ADDITONAL  = ConditionAttributeEnum{Name: "附属条件"}
)

// MatchModeEnum 告警状态匹配类型枚举
type MatchModeEnum struct {
	Name string
}

// 预定义的匹配模式枚举值
var (
	EQUIPMENT = MatchModeEnum{Name: "设备"}
	LINE      = MatchModeEnum{Name: "线路"}
	TIME      = MatchModeEnum{Name: "时间"}
)

// EventStatusEnum 事件处理状态枚举
type EventStatusEnum struct {
	Name string
}

// 预定义的事件状态枚举值
var (
	HANDLED   = EventStatusEnum{Name: "已处理"}
	UNHANDLED = EventStatusEnum{Name: "未处理"}
)

// EventLevelModeEnum 事件等级配置方式枚举
type EventLevelModeEnum struct {
	Name string
}

// 预定义的事件等级配置方式枚举值
var (
	AUTO   = EventLevelModeEnum{Name: "自动配置"}
	MANUAL = EventLevelModeEnum{Name: "人工微调"}
)

// LevelAlarmModeEnum 事件等级告警方式枚举
type LevelAlarmModeEnum struct {
	Name string
}

// 预定义的等级告警方式枚举值
var (
	VOICE             = LevelAlarmModeEnum{Name: "语音"}
	ON_ALARM_WINDOW   = LevelAlarmModeEnum{Name: "上告警窗"}
	MANUAL_CONFIRM    = LevelAlarmModeEnum{Name: "需要人工确认"}
	PRINT             = LevelAlarmModeEnum{Name: "打印"}
	PUSH_SCREEN       = LevelAlarmModeEnum{Name: "推画面"}
	PUSH_SMS          = LevelAlarmModeEnum{Name: "推短信"}
	PUSH_ALARM_WINDOW = LevelAlarmModeEnum{Name: "推告警窗"}
)

// EventEnum 事件常量枚举
type EventEnum struct {
	Name string
}

// 预定义的事件常量枚举值
var (
	EVENT_CLASS = EventEnum{Name: "事件分类"}
	EVENT_TYPE  = EventEnum{Name: "事件类型"}
)

// AlarmInfoClassEnum 告警类别枚举
type AlarmInfoClassEnum struct {
	Name string
	Type int
}

// 预定义的告警类别枚举值
var (
	RUNNING_EXCEPTION_ALARM        = AlarmInfoClassEnum{Name: "电力系统运行异常告警", Type: 1}
	SECONDARY_EQUIPMENT_ALARM      = AlarmInfoClassEnum{Name: "二次设备异常告警", Type: 2}
	NETWORK_ANALYSIS_EARLY_WARNING = AlarmInfoClassEnum{Name: "网络分析预警", Type: 3}
)
