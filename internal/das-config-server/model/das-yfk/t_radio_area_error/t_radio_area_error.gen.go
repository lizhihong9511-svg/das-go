package t_radio_area_error

const TableNameTRadioAreaError = "t_radio_area_error"

const (
	ColId            = "id"
	ColRadioAreaMrid = "radio_area_mrid"
	ColEquipmentMrid = "equipment_mrid"
	ColErrorValue    = "error_value"
	ColErrorType     = "error_type"
	ColStartTime     = "start_time"
	ColEndTime       = "end_time"
	ColSaveFlag      = "save_flag"
)

// TRadioAreaError mapped from table <t_radio_area_error>
type TRadioAreaError struct {
	// 唯一标识
	// Required: true
	Id string `gorm:"column:id;primaryKey;type:varchar(255);not null;comment:唯一标识" json:"id" valid:"id"`
	// 台区id
	RadioAreaMrid string `gorm:"column:radio_area_mrid;comment:台区id" json:"radioAreaMrid" valid:"radioAreaMrid"`
	// 设备id
	EquipmentMrid string `gorm:"column:equipment_mrid;comment:设备id" json:"equipmentMrid" valid:"equipmentMrid"`
	// 异常值
	ErrorValue int64 `gorm:"column:error_value;comment:异常值" json:"errorValue" valid:"errorValue"`
	// 异常类型
	ErrorType string `gorm:"column:error_type;comment:异常类型" json:"errorType" valid:"errorType"`
	// 开始时间
	StartTime string `gorm:"column:start_time;comment:开始时间" json:"startTime" valid:"startTime"`
	// 结束时间
	EndTime string `gorm:"column:end_time;comment:结束时间" json:"endTime" valid:"endTime"`
	// 存盘标识
	SaveFlag bool `gorm:"column:save_flag;comment:存盘标识" json:"saveFlag" valid:"saveFlag"`
}

// TableName TRadioAreaError's table name
func (*TRadioAreaError) TableName() string {
	return TableNameTRadioAreaError
}
