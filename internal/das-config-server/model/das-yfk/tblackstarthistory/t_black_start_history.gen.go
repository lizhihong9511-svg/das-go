package tblackstarthistory

const TableNameTBlackStartHistory = "t_black_start_history"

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

// TBlackStartHistory mapped from table <t_black_start_history>
type TBlackStartHistory struct {

	// 唯一标识
	// Required: true
	Mrid string `gorm:"column:mrid;primaryKey;autoIncrement:false;size:255;type:varchar(255);comment:唯一标识" json:"mrid" valid:"mrid"`
	// 任务类型
	// Required: true
	TaskType string `gorm:"column:task_type;not null;size:128;type:varchar(128);comment:任务类型" json:"taskType" valid:"taskType"`
	// 大步骤1
	StepOne string `gorm:"column:step_one;type:text;comment:大步骤1" json:"stepOne" valid:"stepOne"`
	// 大步骤2
	// Required: true
	StepTwo string `gorm:"column:step_two;not null;type:text;comment:大步骤2" json:"stepTwo" valid:"stepTwo"`
	// 小步骤1
	SmallStepOne string `gorm:"column:small_step_one;type:text;comment:小步骤1" json:"smallStepOne" valid:"smallStepOne"`
	// 小步骤2
	SmallStepTwo string `gorm:"column:small_step_two;type:text;comment:小步骤2" json:"smallStepTwo" valid:"smallStepTwo"`
	// 小步骤3
	// Required: true
	SmallStepThree string `gorm:"column:small_step_three;not null;type:text;comment:小步骤3" json:"smallStepThree" valid:"smallStepThree"`
	// 小步骤4
	SmallStepFour string `gorm:"column:small_step_four;type:text;comment:小步骤4" json:"smallStepFour" valid:"smallStepFour"`
	// 小步骤5
	SmallStepFive string `gorm:"column:small_step_five;type:text;comment:小步骤5" json:"smallStepFive" valid:"smallStepFive"`
	// 小步骤6
	SmallStepSix string `gorm:"column:small_step_six;type:text;comment:小步骤6" json:"smallStepSix" valid:"smallStepSix"`
	// 切除详情
	CutOffInfo string `gorm:"column:cut_off_info;type:text;comment:切除详情" json:"cutOffInfo" valid:"cutOffInfo"`
	// 构网详情
	GwInfo string `gorm:"column:gw_info;type:text;comment:构网详情" json:"gwInfo" valid:"gwInfo"`
	// 恢复详情
	RestoreInfo string `gorm:"column:restore_info;type:text;comment:恢复详情" json:"restoreInfo" valid:"restoreInfo"`
	// 记录时间Str
	RecordTime string `gorm:"column:record_time;size:64;type:varchar(64);comment:记录时间Str" json:"recordTime" valid:"recordTime"`
	// 记录时间Unix
	RecordTimeUnix int64 `gorm:"column:record_time_unix;type:BIGINT;comment:记录时间Unix" json:"recordTimeUnix" valid:"recordTimeUnix"`
	// 馈线mrid
	FeederMrid string `gorm:"column:feeder_mrid;size:255;type:varchar(255);comment:馈线mrid" json:"feederMrid" valid:"feederMrid"`
	// 微网mrid
	MicrogridMrid string `gorm:"column:microgrid_mrid;size:255;type:varchar(255);comment:微网mrid" json:"microgridMrid" valid:"microgridMrid"`
	//运行结果(success/fail)
	Result string `gorm:"column:result;size:32;type:varchar(32);comment:运行结果(success/fail)" json:"result" valid:"result"`
	// 流程mrid
	ProcessMrid string `gorm:"column:process_mrid;size:255;type:varchar(255);comment:流程mrid" json:"processMrid" valid:"processMrid"`
}

// TableName TBlackStartHistory's table name
func (*TBlackStartHistory) TableName() string {
	return TableNameTBlackStartHistory
}
