package t_basic_alarm

const TableNameTBasicAlarm = "t_basic_alarm"

const (
	ColId            = "id"
	ColAlarmLevel    = "alarm_level"
	ColAlarmState    = "alarm_state"
	ColAlarmType     = "alarm_type"
	ColAlarmValue    = "alarm_value"
	ColEquipmentMrid = "equipment_mrid"
	ColEquipmentName = "equipment_name"
	ColFeederMrid    = "feeder_mrid"
	ColStationMrid   = "station_mrid"
	ColGraphId       = "graph_id"
	ColOperationType = "operation_type"
	ColOperatorName  = "operator_name"
	ColPublishFlag   = "publish_flag"
	ColRadioAreaMrid = "radio_area_mrid"
	ColSubregionMrid = "subregion_mrid"
	ColAlarmTime     = "alarm_time"
	ColAlarmEndTime  = "alarm_end_time"
	ColSource        = "source"
	ColAlarmDesc     = "alarm_desc"
)

// TBasicAlarm mapped from table <t_basic_alarm>
type TBasicAlarm struct {
	// 告警 id
	// Required: true
	Id string `gorm:"column:id;primaryKey;autoIncrement:false;type:varchar(255);comment:告警 id" json:"id" valid:"id"`
	// 告警等级
	// Required: true
	AlarmLevel int `gorm:"column:alarm_level;not null;type:INTEGER;comment:告警等级" json:"alarmLevel" valid:"alarmLevel"`
	// 告警状态
	// Required: true
	AlarmState int `gorm:"column:alarm_state;not null;type:INTEGER;comment:告警状态" json:"alarmState" valid:"alarmState"`
	// 告警类型
	// Required: true
	AlarmType int `gorm:"column:alarm_type;not null;type:INTEGER;comment:告警类型" json:"alarmType" valid:"alarmType"`
	// 告警值
	// Required: true
	AlarmValue int `gorm:"column:alarm_value;not null;type:INTEGER;comment:告警值" json:"alarmValue" valid:"alarmValue"`
	// 设备 id
	// Required: true
	EquipmentMrid string `gorm:"column:equipment_mrid;not null;type:varchar(255);comment:设备 id" json:"equipmentMrid" valid:"equipmentMrid"`
	// 设备名称
	EquipmentName string `gorm:"column:equipment_name;type:varchar(255);comment:设备名称" json:"equipmentName" valid:"equipmentName"`
	// 馈线 id
	FeederMrid string `gorm:"column:feeder_mrid;type:varchar(255);comment:馈线 id" json:"feederMrid" valid:"feederMrid"`
	// 厂站 id
	StationMrid string `gorm:"column:station_mrid;type:varchar(255);comment:厂站 id" json:"stationMrid" valid:"stationMrid"`
	// 图形 id
	GraphId string `gorm:"column:graph_id;type:varchar(255);comment:图形 id" json:"graphId" valid:"graphId"`
	// 操作告警类型
	// Required: true
	OperationType int `gorm:"column:operation_type;not null;type:INTEGER;comment:操作告警类型" json:"operationType" valid:"operationType"`
	// 操作人名字
	OperatorName string `gorm:"column:operator_name;type:varchar(255);comment:操作人名字" json:"operatorName" valid:"operatorName"`
	// 是否发布
	// Required: true
	PublishFlag int `gorm:"column:publish_flag;not null;type:INTEGER;comment:是否发布" json:"publishFlag" valid:"publishFlag"`
	// 台区 id
	RadioAreaMrid string `gorm:"column:radio_area_mrid;type:varchar(255);comment:台区 id" json:"radioAreaMrid" valid:"radioAreaMrid"`
	// 子区域 id
	SubregionMrid string `gorm:"column:subregion_mrid;type:varchar(255);comment:子区域 id" json:"subregionMrid" valid:"subregionMrid"`
	// 操作告警时间
	// Required: true
	AlarmTime string `gorm:"column:alarm_time;not null;type:varchar(255);comment:操作告警时间" json:"alarmTime" valid:"alarmTime"`
	// 操作告警复归时间
	AlarmEndTime string `gorm:"column:alarm_end_time;type:varchar(255);comment:操作告警复归时间" json:"alarmEndTime" valid:"alarmEndTime"`
	// 来源
	Source string `gorm:"column:source;type:varchar(255);comment:来源" json:"source" valid:"source"`
	// 告警描述
	// Required: true
	AlarmDesc string `gorm:"column:alarm_desc;not null;type:varchar(255);comment:告警描述" json:"alarmDesc" valid:"alarmDesc"`
}

// TableName TBasicAlarm's table name
func (*TBasicAlarm) TableName() string {
	return TableNameTBasicAlarm
}
