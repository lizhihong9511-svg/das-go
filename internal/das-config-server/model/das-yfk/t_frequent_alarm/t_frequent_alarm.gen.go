package t_frequent_alarm

import "git.utapp.cn/das-go/internal/das-config-server/enums/alarm_status"

const TableNameTFrequentAlarm = "t_frequent_alarm"

const (
	ColId                   = "id"
	ColSubstationId         = "substation_id"
	ColSubstationName       = "substation_name" // 非数据库字段，仅用于查询返回
	ColLineId               = "line_id"
	ColLineName             = "line_name" // 非数据库字段，仅用于查询返回
	ColEquipmentId          = "equipment_id"
	ColEquipmentName        = "equipment_name"
	ColRegionMrid           = "region_mrid"
	ColSubregionMrid        = "subregion_mrid"
	ColYxName               = "yx_name"
	ColScadaYxId            = "scada_yx_id"
	ColCurrentStatus        = "current_status"
	ColAlarmStatus          = "alarm_status"
	ColActionCount          = "action_count"
	ColJitterTimeLimit      = "jitter_time_limit"
	ColJitterCountLimit     = "jitter_count_limit"
	ColJitterStartTime      = "jitter_start_time"
	ColJitterLastUpdateTime = "jitter_last_update_time"
)

// TFrequentAlarm mapped from table <t_frequent_alarm>
type TFrequentAlarm struct {
	// 记录编号
	// Required: true
	Id int64 `gorm:"column:id;primaryKey;autoIncrement:false;comment:记录编号" json:"id" valid:"id"`
	// 变电站
	SubstationId string `gorm:"column:substation_id;type:varchar(255);comment:变电站" json:"substationId" valid:"substationId"`
	// 变电站名称（非数据库字段，关联查询返回）
	SubstationName string `gorm:"-" json:"substationName" valid:"substationName"`
	// 配电线
	LineId string `gorm:"column:line_id;type:varchar(255);comment:配电线" json:"lineId" valid:"lineId"`
	// 馈线名称（非数据库字段，关联查询返回）
	LineName string `gorm:"-" json:"lineName" valid:"lineName"`
	// 设备id
	EquipmentId string `gorm:"column:equipment_id;type:varchar(255);comment:设备id" json:"equipmentId" valid:"equipmentId"`
	// 设备名称
	EquipmentName string `gorm:"column:equipment_name;type:varchar(255);comment:设备名称" json:"equipmentName" valid:"equipmentName"`
	// 区域
	RegionMrid string `gorm:"column:region_mrid;type:varchar(255);comment:区域" json:"regionMrid" valid:"regionMrid"`
	// 子区域
	SubregionMrid string `gorm:"column:subregion_mrid;type:varchar(255);comment:子区域" json:"subregionMrid" valid:"subregionMrid"`
	// 遥信名称
	YxName string `gorm:"column:yx_name;type:varchar(255);comment:遥信名称" json:"yxName" valid:"yxName"`
	// 遥信配置点的id
	ScadaYxId string `gorm:"column:scada_yx_id;type:varchar(255);comment:遥信配置点的id" json:"scadaYxId" valid:"scadaYxId"`
	// 当前状态：1-合，0-分
	CurrentStatus int `gorm:"column:current_status;type:INTEGER;comment:当前状态：1-合，0-分" json:"currentStatus" valid:"currentStatus"`
	// 告警状态
	AlarmStatus alarm_status.AlarmStatus `gorm:"column:alarm_status;type:varchar(46);comment:告警状态" json:"alarmStatus" valid:"alarmStatus"`
	// 遥信动作次数（次）
	ActionCount int64 `gorm:"column:action_count;type:INTEGER;comment:遥信动作次数（次）" json:"actionCount" valid:"actionCount"`
	// 抖动时间限值（秒s）
	JitterTimeLimit int `gorm:"column:jitter_time_limit;type:INTEGER;comment:抖动时间限值（秒s）" json:"jitterTimeLimit" valid:"jitterTimeLimit"`
	// 抖动次数限制
	JitterCountLimit int `gorm:"column:jitter_count_limit;type:INTEGER;comment:抖动次数限制" json:"jitterCountLimit" valid:"jitterCountLimit"`
	// 抖动发生开始时间
	JitterStartTime string `gorm:"column:jitter_start_time;type:varchar(255);comment:抖动发生开始时间" json:"jitterStartTime" valid:"jitterStartTime"`
	// 抖动发生最近一次的时间
	JitterLastUpdateTime string `gorm:"column:jitter_last_update_time;type:varchar(255);comment:抖动发生最近一次的时间" json:"jitterLastUpdateTime" valid:"jitterLastUpdateTime"`
}

// TableName TFrequentAlarm's table name
func (*TFrequentAlarm) TableName() string {
	return TableNameTFrequentAlarm
}
