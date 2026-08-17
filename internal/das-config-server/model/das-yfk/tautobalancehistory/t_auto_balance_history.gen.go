package tautobalancehistory

const TableNameTAutoBalanceHistory = "t_auto_balance_history"

const (
	ColMrid               = "mrid"
	ColMicrogridMrid      = "microgrid_mrid"
	ColCycleTime          = "cycle_time"
	ColTotalLoadPower     = "total_load_power"
	ColTotalPvPower       = "total_pv_power"
	ColPowerDiff          = "power_diff"
	ColTargetState        = "target_state"
	ColPreviousState      = "previous_state"
	ColAvgSoc             = "avg_soc"
	ColTotalRatedCapacity = "total_rated_capacity"
	ColTotalControlPower  = "total_control_power"
	ColHealthyCount       = "healthy_storage_count"
	ColTotalCount         = "total_storage_count"
	ColCommandIssued      = "command_issued"
	ColCommandResult      = "command_result"
	ColRemark             = "remark"
)

// TAutoBalanceHistory 自平衡调控历史记录表
type TAutoBalanceHistory struct {
	// 唯一标识
	Mrid string `gorm:"column:mrid;primaryKey;autoIncrement:false;comment:唯一标识" json:"mrid"`

	// 微网MRID
	MicrogridMrid string `gorm:"column:microgrid_mrid;index;comment:微网MRID" json:"microgridMrid"`

	// 调控时间
	CycleTime string `gorm:"column:cycle_time;index;comment:调控时间" json:"cycleTime"`

	// 总负荷功率(kW)
	TotalLoadPower float64 `gorm:"column:total_load_power;comment:总负荷功率(kW)" json:"totalLoadPower"`

	// 总光伏功率(kW)
	TotalPvPower float64 `gorm:"column:total_pv_power;comment:总光伏功率(kW)" json:"totalPvPower"`

	// 功率差值(负荷-光伏)
	PowerDiff float64 `gorm:"column:power_diff;comment:功率差值(负荷-光伏)" json:"powerDiff"`

	// 目标状态(free/discharge/charge/fault)
	TargetState string `gorm:"column:target_state;index;comment:目标状态" json:"targetState"`

	// 前一状态
	PreviousState string `gorm:"column:previous_state;comment:前一状态" json:"previousState"`

	// 平均SOC(%)
	AvgSoc float64 `gorm:"column:avg_soc;comment:平均SOC(%)" json:"avgSoc"`

	// 储能总额定容量(kWh)
	TotalRatedCapacity float64 `gorm:"column:total_rated_capacity;comment:储能总额定容量(kWh)" json:"totalRatedCapacity"`

	// 调控总功率(kW)
	TotalControlPower float64 `gorm:"column:total_control_power;comment:调控总功率(kW)" json:"totalControlPower"`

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
}

// TableName TAutoBalanceHistory's table name
func (*TAutoBalanceHistory) TableName() string {
	return TableNameTAutoBalanceHistory
}
