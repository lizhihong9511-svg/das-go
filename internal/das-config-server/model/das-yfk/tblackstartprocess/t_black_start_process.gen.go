package tblackstartprocess

const TableNameTBlackStartProcess = "t_black_start_process"

// TBlackStartProcess mapped from table <t_black_start_process>
type TBlackStartProcess struct {

	// 唯一标识
	// Required: true
	Mrid string `gorm:"column:mrid;primaryKey;autoIncrement:false;size:255;type:varchar(255);comment:唯一标识" json:"mrid" valid:"mrid"`
	// 流程状态
	// Required: true
	ProcessStatus string `gorm:"column:process_status;not null;size:64;type:varchar(64);comment:流程状态" json:"processStatus" valid:"processStatus"`
	// 微网mrid
	MicrogridMrid string `gorm:"column:microgrid_mrid;size:255;type:varchar(255);index;comment:微网mrid" json:"microgridMrid" valid:"microgridMrid"`
	// 馈线mrid
	FeederMrid string `gorm:"column:feeder_mrid;size:255;type:varchar(255);index;comment:馈线mrid" json:"feederMrid" valid:"feederMrid"`
	// 流程开始时间Str
	RecordStartTime string `gorm:"column:record_start_time;size:64;type:varchar(64);comment:流程开始时间Str" json:"recordStartTime" valid:"recordStartTime"`
	// 流程结束时间Str
	RecordEndTime string `gorm:"column:record_end_time;size:64;type:varchar(64);comment:流程结束时间Str" json:"recordEndTime" valid:"recordEndTime"`
	// 流程关闭原因
	ProcessDownReason string `gorm:"column:process_down_reason;size:255;type:varchar(255);comment:流程关闭原因" json:"processDownReason" valid:"processDownReason"`
	//是否执行有过离网
	HadOffGrid bool `gorm:"column:had_off_grid;type:TINYINT;comment:是否有过离网" json:"hadOffGrid" valid:"hadOffGrid"`
	//是否执行过并网
	HadOnGrid bool `gorm:"column:had_on_grid;type:TINYINT;comment:是否执行过并网" json:"hadOnGrid" valid:"hadOnGrid"`
}

// TableName TBlackStartHistory's table name
func (*TBlackStartProcess) TableName() string {
	return TableNameTBlackStartProcess
}
