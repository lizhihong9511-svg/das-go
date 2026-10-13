package tblackstartprocess

const TableNameTBlackStartProcess = "t_black_start_process"

const (
	ColMrid           = "mrid"
	ColTaskType       = "task_type"
	ColStepOne        = "step_one"
	ColStepTwo        = "step_two"
	ColSmallStepOne   = "small_step_one"
	ColSmallStepTwo   = "small_step_two"
	ColSmallStepThree = "small_step_three"
	ColSmallStepFour  = "small_step_four"
	ColSmallStepFive  = "small_step_five"
	ColSmallStepSix   = "small_step_six"
	ColCutOffInfo     = "cut_off_info"
	ColRestoreInfo    = "restore_info"
	ColRecordTime     = "record_time"
	ColRecordTimeUnix = "record_time_unix"
	ColFeederMrid     = "feeder_mrid"
)

// TBlackStartProcess mapped from table <t_black_start_process>
type TBlackStartProcess struct {

	// 唯一标识
	// Required: true
	Mrid string `gorm:"column:mrid;primaryKey;autoIncrement:false;comment:唯一标识" json:"mrid" valid:"mrid"`
	// 流程状态
	// Required: true
	ProcessStatus string `gorm:"column:process_status;not null;comment:任务类型" json:"processStatus" valid:"processStatus"`
	// 微网mrid
	MicrogridMrid string `gorm:"column:microgrid_mrid;comment:微网" json:"microgridMrid" valid:"microgridMrid"`
	// 馈线mrid
	FeederMrid string `gorm:"column:feeder_mrid;comment:馈线mrid" json:"feederMrid" valid:"feederMrid"`
	// 流程开始时间Str
	RecordStartTime string `gorm:"column:record_start_time;comment:流程开始时间Str" json:"recordStartTime" valid:"recordStartTime"`
	// 流程结束时间Str
	RecordEndTime string `gorm:"column:record_end_time;comment:流程结束时间Str" json:"recordEndTime" valid:"recordEndTime"`
	// 流程关闭原因
	ProcessDownReason string `gorm:"column:process_down_reason;comment:流程关闭原因" json:"processDownReason" valid:"processDownReason"`
	//是否执行有过离网
	HadOffGrid bool `gorm:"column:had_off_grid;comment:是否有过离网" json:"hadOffGrid" valid:"hadOffGrid"`
	//是否执行过并网
	HadOnGrid bool `gorm:"column:had_on_grid;comment:是否有过离网" json:"hadOnGrid" valid:"hadOnGrid"`
}

// TableName TBlackStartHistory's table name
func (*TBlackStartProcess) TableName() string {
	return TableNameTBlackStartProcess
}
