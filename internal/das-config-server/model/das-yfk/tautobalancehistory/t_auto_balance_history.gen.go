package tautobalancehistory

const TableNameTAutoBalanceHistory = "t_auto_balance_history"

const (
	ColMrid               = "mrid"
	ColMicrogridMrid      = "microgrid_mrid"
	ColCycleTime          = "cycle_time"
	ColTotalLoadPower     = "total_load_power"
	ColTotalPvPower       = "total_pv_power"
	ColTotalStoragePower  = "total_storage_power"
	ColPowerDiff          = "power_diff"
	ColRealControlPower   = "real_control_power"
	ColTargetState        = "target_state"
	ColPreviousState      = "previous_state"
	ColAvgSoc             = "avg_soc"
	ColTotalRatedCapacity = "total_rated_capacity"
	ColTargetControlPower = "total_control_power"
	ColHealthyCount       = "healthy_storage_count"
	ColTotalCount         = "total_storage_count"
	ColCommandIssued      = "command_issued"
	ColCommandResult      = "command_result"
	ColRemark             = "remark"
	ColBalanceMode        = "balance_mode"
	ColProcessMrid        = "process_mrid"
	ColSessionMrid        = "session_mrid"
	ColWindPower          = "total_wind_power"
	ColBiogasPower        = "total_biogas_power"
	ColChargingPilePower  = "total_charging_pile_power"
)

// TAutoBalanceHistory 自平衡调控历史记录表
type TAutoBalanceHistory struct {
	// 唯一标识
	Mrid string `gorm:"column:mrid;primaryKey;autoIncrement:false;size:255;type:varchar(255);comment:唯一标识" json:"mrid"`
	// 微网MRID
	MicrogridMrid string `gorm:"column:microgrid_mrid;size:255;type:varchar(255);index;comment:微网MRID" json:"microgridMrid"`
	// 调控时间
	CycleTime string `gorm:"column:cycle_time;size:64;type:varchar(64);index;comment:调控时间" json:"cycleTime"`
	// 总负荷功率(kW)
	TotalLoadPower float64 `gorm:"column:total_load_power;type:DOUBLE;comment:总负荷功率(kW)" json:"totalLoadPower"`
	// 总光伏功率(kW)
	TotalPvPower float64 `gorm:"column:total_pv_power;type:DOUBLE;comment:总光伏功率(kW)" json:"totalPvPower"`
	// 当前储能总功率(kW)，正值放电、负值充电
	TotalStoragePower float64 `gorm:"column:total_storage_power;type:DOUBLE;comment:当前储能总功率(kW)" json:"totalStoragePower"`
	// 配变总交换功率(kW),自平衡调控的核心判据，正为购电
	PowerDiff float64 `gorm:"column:power_diff;type:DOUBLE;comment:配变总交换功率(kW),正为购电" json:"powerDiff"`
	// 储能真实下发的调控功率(kW)
	RealControlPower float64 `gorm:"column:real_control_power;type:DOUBLE;comment:真实下发的调控功率(kW)" json:"realControlPower"`
	// 目标状态(free/discharge/charge/fault)
	TargetState string `gorm:"column:target_state;size:32;type:varchar(32);index;comment:目标状态(free/discharge/charge/fault)" json:"targetState"`
	// 前一状态
	PreviousState string `gorm:"column:previous_state;size:32;type:varchar(32);comment:前一状态" json:"previousState"`
	// 平均SOC(%)
	AvgSoc float64 `gorm:"column:avg_soc;type:DOUBLE;comment:平均SOC(%)" json:"avgSoc"`
	// 储能总额定容量(kWh)
	TotalRatedCapacity float64 `gorm:"column:total_rated_capacity;type:DOUBLE;comment:储能总额定容量(kWh)" json:"totalRatedCapacity"`
	// 储能需要调控的目标功率(kW)
	TotalControlPower float64 `gorm:"column:total_control_power;type:DOUBLE;comment:目标调控功率(kW)" json:"totalControlPower"`
	// 健康储能设备数
	HealthyStorageCount int `gorm:"column:healthy_storage_count;type:INT;comment:健康储能设备数" json:"healthyStorageCount"`
	// 总储能设备数
	TotalStorageCount int `gorm:"column:total_storage_count;type:INT;comment:总储能设备数" json:"totalStorageCount"`
	// 是否下发控制命令
	CommandIssued bool `gorm:"column:command_issued;comment:是否下发控制命令" json:"commandIssued"`
	// 控制结果(JSON)
	CommandResult string `gorm:"column:command_result;type:text;comment:控制结果JSON" json:"commandResult"`
	// 备注/异常信息
	Remark string `gorm:"column:remark;type:text;comment:备注/异常信息" json:"remark"`
	// 业务类型：auto_balance(离网自平衡) / grid_soc_maintenance(并网SOC维护)
	BalanceMode string `gorm:"column:balance_mode;size:256;type:varchar(256);index;default:'';comment:业务类型 auto_balance/grid_soc_maintenance" json:"balanceMode"`
	// 所属整体流程ID
	ProcessMrid string `gorm:"column:process_mrid;size:255;type:varchar(255);index;comment:所属整体流程ID" json:"processMrid"`
	// 自平衡段ID
	SessionMrid string `gorm:"column:session_mrid;size:256;type:varchar(256);index;default:'';comment:自平衡段ID" json:"sessionMrid"`
	// 预留字段:总风机功率(kW)
	WindPower float64 `gorm:"column:total_wind_power;type:DOUBLE;comment:总风机功率(kW)" json:"windPower"`
	// 预留字段:总沼气功率(kW)
	BiogasPower float64 `gorm:"column:total_biogas_power;type:DOUBLE;comment:总沼气功率(kW)" json:"biogasPower"`
	// 预留字段:总充电桩功率(kW)
	ChargingPilePower float64 `gorm:"column:total_charging_pile_power;type:DOUBLE;comment:总充电桩功率(kW)" json:"chargingPilePower"`
}

// TableName TAutoBalanceHistory's table name
func (*TAutoBalanceHistory) TableName() string {
	return TableNameTAutoBalanceHistory
}
