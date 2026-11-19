package t_history_alarm

const TableNameTHistoryAlarm = "t_history_alarm"

const (
	ColId                  = "id"
	ColType                = "type"
	ColMridType            = "mrid_type"
	ColMeasureType         = "measure_type"
	ColMrid                = "mrid"
	ColTime                = "time"
	ColContent             = "content"
	ColAckFlag             = "ack_flag"
	ColAckUser             = "ack_user"
	ColAckTime             = "ack_time"
	ColLevel               = "level"
	ColStationMrid         = "station_mrid"
	ColValue               = "value"
	ColState               = "state"
	ColExtend              = "extend"
	ColEquipmentMrid       = "equipment_mrid"
	ColSecondEquipmentMrid = "second_equipment_mrid"
	ColProfessionType      = "profession_type"
	ColDetailType          = "detail_type"
	ColDetailContent       = "detail_content"
	ColAreaMrid            = "area_mrid"
	ColRegionMrid          = "region_mrid"
	ColSubregionMrid       = "subregion_mrid"
	ColFeederMrid          = "feeder_mrid"
	ColRadioAreaMrid       = "radio_area_mrid"
	ColEquipmentName       = "equipment_name"
	ColAlarmCategory       = "alarm_category"
	ColStatus              = "status"
	ColEquipmentType       = "equipment_type"
)

// THistoryAlarm mapped from table <t_history_alarm>
type THistoryAlarm struct {
	// 记录编号
	// Required: true
	Id int64 `gorm:"column:id;primaryKey;autoIncrement:false;comment:记录编号;type:BIGINT" json:"id" valid:"id"`
	// 告警类型
	Type int `gorm:"column:type;comment:告警类型;type:INTEGER" json:"type" valid:"type"`
	// 点类型
	MridType int `gorm:"column:mrid_type;comment:点类型;type:INTEGER" json:"mridType" valid:"mridType"`
	// 测量类型
	MeasureType int `gorm:"column:measure_type;comment:测量类型;type:INTEGER" json:"measureType" valid:"measureType"`
	// 点标识
	Mrid string `gorm:"column:mrid;comment:点标识;size:191;type:varchar(191)" json:"mrid" valid:"mrid"`
	// 告警时间
	Time int64 `gorm:"column:time;comment:告警时间;type:BIGINT" json:"time" valid:"time"`
	// 告警内容
	Content string `gorm:"column:content;comment:告警内容;size:1024;type:varchar(1024)" json:"content" valid:"content"`
	// 告警确认标识
	AckFlag int `gorm:"column:ack_flag;comment:告警确认标识;type:INTEGER" json:"ackFlag" valid:"ackFlag"`
	// 告警确认人
	AckUser string `gorm:"column:ack_user;comment:告警确认人;size:64;type:varchar(64)" json:"ackUser" valid:"ackUser"`
	// 告警确认时间
	AckTime int64 `gorm:"column:ack_time;comment:告警确认时间;type:BIGINT" json:"ackTime" valid:"ackTime"`
	// 告警级别
	Level int `gorm:"column:level;comment:告警级别;type:INTEGER" json:"level" valid:"level"`
	// 告警点所属厂站
	StationMrid string `gorm:"column:station_mrid;comment:告警点所属厂站;size:191;type:varchar(191)" json:"stationMrid" valid:"stationMrid"`
	// 告警值：遥测允许小数，遥信使用 0/1。
	Value float64 `gorm:"column:value;comment:告警值;type:DOUBLE" json:"value" valid:"value"`
	// 告警状态
	State int `gorm:"column:state;comment:告警状态;type:INTEGER" json:"state" valid:"state"`
	// 拓展字段
	Extend string `gorm:"column:extend;comment:拓展字段" json:"extend" valid:"extend"`
	// 设备ID
	EquipmentMrid string `gorm:"column:equipment_mrid;comment:设备ID;size:191;type:varchar(191)" json:"equipmentMrid" valid:"equipmentMrid"`
	// 二次设备ID
	SecondEquipmentMrid string `gorm:"column:second_equipment_mrid;comment:二次设备ID;size:191;type:varchar(191)" json:"secondEquipmentMrid" valid:"secondEquipmentMrid"`
	// 业务类型
	ProfessionType int `gorm:"column:profession_type;comment:业务类型;type:INTEGER" json:"professionType" valid:"professionType"`
	// 详情类型,0无,1图形文件svg,2照片
	// Required: true
	DetailType int `gorm:"column:detail_type;not null;default:0;comment:详情类型,0无,1图形文件svg,2照片;type:INTEGER" json:"detailType" valid:"detailType"`
	// 详情参数,svg时为图形文件名,无为空,照片为空
	// Required: true
	DetailContent string `gorm:"column:detail_content;not null;default:'';comment:详情参数,svg时为图形文件名,无为空,照片为空;size:255;type:varchar(255)" json:"detailContent" valid:"detailContent"`
	// 责任区
	AreaMrid string `gorm:"column:area_mrid;comment:责任区;size:191;type:varchar(191)" json:"areaMrid" valid:"areaMrid"`
	// 所属区域
	RegionMrid string `gorm:"column:region_mrid;comment:所属区域;size:191;type:varchar(191)" json:"regionMrid" valid:"regionMrid"`
	// 所属子区域
	SubregionMrid string `gorm:"column:subregion_mrid;comment:所属子区域;size:191;type:varchar(191)" json:"subregionMrid" valid:"subregionMrid"`
	// 馈线
	FeederMrid string `gorm:"column:feeder_mrid;comment:馈线;size:191;type:varchar(191)" json:"feederMrid" valid:"feederMrid"`
	// 台区
	RadioAreaMrid string `gorm:"column:radio_area_mrid;comment:台区;size:191;type:varchar(191)" json:"radioAreaMrid" valid:"radioAreaMrid"`
	// 设备名称
	// Required: true
	EquipmentName string `gorm:"column:equipment_name;not null;default:'';comment:设备名称;size:255;type:varchar(255)" json:"equipmentName" valid:"equipmentName"`
	// 告警类别
	AlarmCategory string `gorm:"column:alarm_category;comment:告警类别;size:64;type:varchar(64)" json:"alarmCategory" valid:"alarmCategory"`
	// 状态：实时、调试、未来
	//Status string `gorm:"column:status;comment:状态：实时、调试、未来" json:"status" valid:"status"`
	// 设备类型:关联设备类型id
	//EquipmentType int `gorm:"column:equipment_type;comment:设备类型:关联设备类型id" json:"equipmentType" valid:"equipmentType"`
}

// TableName THistoryAlarm's table name
func (*THistoryAlarm) TableName() string {
	return TableNameTHistoryAlarm
}
