package t_ring_alarm

const TableNameTRingAlarm = "t_ring_alarm"

const (
	ColStationOneMrid = "station_one_mrid"
	ColStationOneName = "station_one_name"
	ColFeederOneMrid  = "feeder_one_mrid"
	ColFeederOneName  = "feeder_one_name"
	ColFeederTwoMrid  = "feeder_two_mrid"
	ColFeederTwoName  = "feeder_two_name"
	ColStationTwoMrid = "station_two_mrid"
	ColStationTwoName = "station_two_name"
	ColEquipmentMrid  = "equipment_mrid"
	ColEquipmentName  = "equipment_name"
	ColDateTime       = "date_time"
	ColDateTimeStamp  = "date_time_stamp"
	ColGraphId        = "graph_id"
	ColMessage        = "message"
)

// TRingAlarm 合环告警实体 mapped from table <t_ring_alarm>
type TRingAlarm struct {
	// 站点一唯一标识
	StationOneMrid string `gorm:"column:station_one_mrid;comment:站点一唯一标识" json:"stationOneMrid" valid:"stationOneMrid" example:"station001"`
	// 站点一名称
	StationOneName string `gorm:"column:station_one_name;comment:站点一名称" json:"stationOneName" valid:"stationOneName" example:"站点一"`
	// 馈线一唯一标识
	FeederOneMrid string `gorm:"column:feeder_one_mrid;comment:馈线一唯一标识" json:"feederOneMrid" valid:"feederOneMrid" example:"feeder001"`
	// 馈线一名称
	FeederOneName string `gorm:"column:feeder_one_name;comment:馈线一名称" json:"feederOneName" valid:"feederOneName" example:"馈线一"`
	// 馈线二唯一标识
	FeederTwoMrid string `gorm:"column:feeder_two_mrid;comment:馈线二唯一标识" json:"feederTwoMrid" valid:"feederTwoMrid" example:"feeder002"`
	// 馈线二名称
	FeederTwoName string `gorm:"column:feeder_two_name;comment:馈线二名称" json:"feederTwoName" valid:"feederTwoName" example:"馈线二"`
	// 站点二唯一标识
	StationTwoMrid string `gorm:"column:station_two_mrid;comment:站点二唯一标识" json:"stationTwoMrid" valid:"stationTwoMrid" example:"station002"`
	// 站点二名称
	StationTwoName string `gorm:"column:station_two_name;comment:站点二名称" json:"stationTwoName" valid:"stationTwoName" example:"站点二"`
	// 合环开关唯一标识
	EquipmentMrid string `gorm:"column:equipment_mrid;comment:合环开关唯一标识" json:"equipmentMrid" valid:"equipmentMrid" example:"equip001"`
	// 合环开关名
	EquipmentName string `gorm:"column:equipment_name;comment:合环开关名" json:"equipmentName" valid:"equipmentName" example:"合环开关"`
	// 告警发送时间
	DateTime string `gorm:"column:date_time;comment:告警发送时间" json:"dateTime" valid:"dateTime" example:"2024-01-01 12:00:00"`
	// 发送时间时间戳（毫秒）
	DateTimeStamp int64 `gorm:"column:date_time_stamp;comment:发送时间时间戳" json:"dateTimeStamp" valid:"dateTimeStamp" example:"1704081600000"`
	// 图形id
	GraphId string `gorm:"column:graph_id;comment:图形id" json:"graphId" valid:"graphId" example:"graph001"`
	// MQTT消息体
	Message string `gorm:"column:message;comment:MQTT消息体" json:"message" valid:"message" example:"{}"`
}

// TableName TRingAlarm's table name
func (*TRingAlarm) TableName() string {
	return TableNameTRingAlarm
}
