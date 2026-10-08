package tautobalancehistorylog

const TableNameTAutoBalanceHistory = "t_auto_balance_history_log"

const (
	ColMrid              = "mrid"
	ColMicrogridMrid     = "microgrid_mrid"
	ColLogTime           = "log_time"
	ColTotalLoadPower    = "total_load_power"
	ColTotalPvPower      = "total_pv_power"
	ColTotalControlPower = "total_control_power"
	ColTargetState       = "target_state"
	ColPreviousState     = "previous_state"
	ColAvgSoc            = "avg_soc"
	ColTotalStoragePower = "total_storage_power"
	ColRealControlPower  = "real_control_power"
	ColHealthyCount      = "healthy_storage_count"
	ColTotalCount        = "total_storage_count"
	ColCommandIssued     = "command_issued"
	ColCommandResult     = "command_result"
	ColRemark            = "remark"
	ColProcessMrid       = "process_mrid"
)

// TAutoBalanceHistoryLog 自平衡调控历史记录表
type TAutoBalanceHistoryLog struct {
	// 唯一标识
	Mrid string `gorm:"column:mrid;primaryKey;autoIncrement:false;comment:唯一标识" json:"mrid"`

	// 微网MRID
	MicrogridMrid string `gorm:"column:microgrid_mrid;index;comment:微网MRID" json:"microgridMrid"`

	// 记录时间
	LogTime string `gorm:"column:log_time;index;comment:记录时间" json:"logTime"`

	// 总负荷功率(kW)
	TotalLoadPower float64 `gorm:"column:total_load_power;comment:总负荷功率(kW)" json:"totalLoadPower"`

	// 总光伏功率(kW)
	TotalPvPower float64 `gorm:"column:total_pv_power;comment:总光伏功率(kW)" json:"totalPvPower"`

	// 总储能功率(kW)
	TotalStoragePower float64 `gorm:"column:total_storage_power;comment:总储能功率(kW)" json:"totalStoragePower"`

	// 总调控功率(配变交换功率)
	TotalControlPower float64 `gorm:"column:total_control_power;comment:功率差值" json:"totalControlPower"`

	// 实际调控总功率(kW)
	RealControlPower float64 `gorm:"column:real_control_power;comment:实际调控总功率(kW)" json:"realControlPower"`

	// 目标状态(free/discharge/charge/fault)
	TargetState string `gorm:"column:target_state;index;comment:目标状态" json:"targetState"`

	// 前一状态
	PreviousState string `gorm:"column:previous_state;comment:前一状态" json:"previousState"`

	// 平均SOC(%)
	AvgSoc float64 `gorm:"column:avg_soc;comment:平均SOC(%)" json:"avgSoc"`

	// 健康储能设备数
	HealthyStorageCount int `gorm:"column:healthy_storage_count;comment:健康储能设备数" json:"healthyStorageCount"`

	// 总储能设备数
	TotalStorageCount int `gorm:"column:total_storage_count;comment:总储能设备数" json:"totalStorageCount"`

	// 是否下发控制命令
	CommandIssued bool `gorm:"column:command_issued;comment:是否下发控制命令" json:"commandIssued"`

	// 控制结果(JSON)
	CommandResult string `gorm:"column:command_result;comment:控制结果JSON" json:"commandResult"`

	// 备注/异常信息
	Remark string `gorm:"column:remark;comment:备注" json:"remark"`

	// 所属整体流程ID
	ProcessMrid string `gorm:"column:process_mrid;index;comment:所属整体流程ID" json:"processMrid"`
}

// TableName TAutoBalanceHistory's table name
func (*TAutoBalanceHistoryLog) TableName() string {
	return TableNameTAutoBalanceHistory
}
