package auto_balance

// OverviewVO 自平衡实时总览数据VO
// 实时功率数据和自平衡状态
type OverviewVO struct {
	// CurrentTime 当前时间，格式：2006-01-02 15:04:05
	CurrentTime string `json:"currentTime"`

	// TotalLoadPower 总用电负荷(kW)
	TotalLoadPower float64 `json:"totalLoadPower"`

	// ControllableLoad 可控负荷(kW)
	ControllableLoad float64 `json:"controllableLoad"`

	// NewEnergyPower 新能源出力(kW)，包含光伏、风电、沼气等
	NewEnergyPower float64 `json:"newEnergyPower"`

	// StoragePower 储能出力(kW)，正值放电、负值充电
	StoragePower float64 `json:"storagePower"`

	// StorageRemaining 储能剩余电量(kWh)
	StorageRemaining float64 `json:"storageRemaining"`

	// BalanceState 储能状态
	BalanceState string `json:"balanceState"`

	// StorageSOC 储能平均SOC(%)
	StorageSOC float64 `json:"storageSoc"`

	// IsRunning 自平衡服务当前是否运行：
	IsRunning bool `json:"isRunning"`

	// Storages 每台储能设备的实时状态明细
	Storages []StorageItemVO `json:"storages"`
}

// AutoBalanceHistoryQueryDTO 自平衡调控记录查询请求DTO
type AutoBalanceHistoryQueryDTO struct {
	// 微网MRID
	MicrogridMrid string `json:"microgridMrid" form:"microgridMrid"`

	// 开始时间（格式：2006-01-02 15:04:05）
	StartTime string `json:"startTime" form:"startTime"`

	// 结束时间（格式：2006-01-02 15:04:05）
	EndTime string `json:"endTime" form:"endTime"`

	// 目标状态（free/discharge/charge/fault）
	TargetState string `json:"targetState" form:"targetState"`

	// BalanceMode 业务类型过滤：auto_balance(离网自平衡) / grid_soc_maintenance(并网SOC维护)；为空不过滤
	BalanceMode string `json:"balanceMode" form:"balanceMode"`

	// 页码
	Page int64 `json:"page" form:"page" binding:"required"`

	// 每页记录数
	Size int64 `json:"size" form:"size" binding:"required"`
}

// AutoBalanceHistoryVO 自平衡调控记录响应VO
type AutoBalanceHistoryVO struct {
	// 唯一标识
	Mrid string `json:"mrid"`

	// 微网MRID
	MicrogridMrid string `json:"microgridMrid"`

	// 调控时间
	CycleTime string `json:"cycleTime"`

	// 总负荷功率(kW)
	// *float64 语义:
	//   - null  → 微网未配置 NORMAL_LOAD 设备,前端不展示
	//   - 0     → 微网配了负荷设备,本周期负荷为 0(空载场景)
	//   - 数字  → 实际功率
	TotalLoadPower *float64 `json:"totalLoadPower"`

	// 总光伏功率(kW)。语义同 TotalLoadPower,设备类型 PHOTOVOLTAIC。
	TotalPvPower *float64 `json:"totalPvPower"`

	// TotalStoragePower 当前储能总功率(kW)，正值放电、负值充电。
	// 语义同 TotalLoadPower,设备类型 STORAGE。
	TotalStoragePower *float64 `json:"totalStoragePower"`

	// PowerDiff 已废弃(历史遗留字段,新数据不写,保留兼容老查询展示)。
	// 不做配置感知,保持 float64 简化。
	PowerDiff float64 `json:"powerDiff"`

	// RealControlPower 真实下发的调控功率(kW)。
	// 调控目标是储能,设备类型 STORAGE。语义同 TotalLoadPower。
	RealControlPower *float64 `json:"realControlPower"`

	// 目标状态(free/discharge/charge/fault)
	TargetState string `json:"targetState"`

	// 前一状态
	PreviousState string `json:"previousState"`

	// 平均SOC(%)
	AvgSoc float64 `json:"avgSoc"`

	// 储能总额定容量(kWh)
	TotalRatedCapacity float64 `json:"totalRatedCapacity"`

	// TotalControlPower 目标调控功率(kW)。设备类型 STORAGE。语义同 TotalLoadPower。
	TotalControlPower *float64 `json:"totalControlPower"`

	// 健康储能设备数
	HealthyStorageCount int `json:"healthyStorageCount"`

	// 总储能设备数
	TotalStorageCount int `json:"totalStorageCount"`

	// 是否下发控制命令
	CommandIssued bool `json:"commandIssued"`

	// 控制结果(JSON)
	CommandResult string `json:"commandResult"`

	// 备注/异常信息
	Remark string `json:"remark"`

	// BalanceMode 业务类型：auto_balance(离网自平衡) / grid_soc_maintenance(并网SOC维护)；旧数据为空
	BalanceMode string `json:"balanceMode"`

	// WindPower 预留字段:总风机功率(kW)。
	// 前端按以下规则展示:
	//   - value === null  → 微网未配 WIND 设备,不展示
	//   - value === 0     → 微网配了风机,本周期为 0
	//   - 数字            → 实际功率
	// nil 化由 Service 层"配置感知"完成(cfg.HasWind=false 时设为 nil)。
	WindPower *float64 `json:"windPower"`

	// BiogasPower 预留字段:总沼气功率(kW)。语义同 WindPower。
	BiogasPower *float64 `json:"biogasPower"`

	// ChargingPilePower 预留字段:总充电桩功率(kW)。语义同 WindPower。
	ChargingPilePower *float64 `json:"chargingPilePower"`
}

// StorageStatusVO 微网下各储能设备实时状态VO
type StorageStatusVO struct {
	// 微网MRID
	MicrogridMrid string `json:"microgridMrid"`

	// 是否处于并网SOC维护状态
	IsGridSOCMaintaining bool `json:"isGridSOCMaintaining"`

	// 储能设备状态列表
	Storages []StorageItemVO `json:"storages"`
}

// StorageItemState 单台储能设备运行状态枚举
type StorageItemState string

const (
	StorageItemStateCharging    StorageItemState = "charging"
	StorageItemStateDischarging StorageItemState = "discharging"
	StorageItemStateIdle        StorageItemState = "idle"
	// StorageItemStateFault 设备遥测处于故障状态（如储能内部故障、保护动作等）
	// 优先级最高：单台故障时该字段强制覆盖充放电状态，便于运维一眼可见。
	StorageItemStateFault StorageItemState = "fault"
)

// StorageItemVO 单台储能设备实时状态
type StorageItemVO struct {
	// 设备MRID
	Mrid string `json:"mrid"`

	// 设备名称
	Name string `json:"name"`

	// 当前SOC(%)，SOC无效时为 -1
	SOC float64 `json:"soc"`

	// 当前功率(kW)，正值放电、负值充电、0空闲
	CurrentPower float64 `json:"currentPower"`

	// 运行状态：charging/discharging/idle/fault，故障时优先于充放电判断
	State StorageItemState `json:"state"`

	// 剩余电量(kWh) = SOC/100 × 额定容量；SOC或额定容量无效时为 0，
	// 供前端与 SOC 联合展示（"SOC 65% / 剩余 650kWh"）。
	RemainingEnergy float64 `json:"remainingEnergy"`
}

// AutoBalanceHistoryPageVO 自平衡调控记录分页响应VO
type AutoBalanceHistoryPageVO struct {
	// 当前页
	Page int64 `json:"page"`

	// 每页记录数
	Size int64 `json:"size"`

	// 总记录数
	Total int64 `json:"total"`

	// 总页数
	Pages int64 `json:"pages"`

	// 数据列表
	Records []AutoBalanceHistoryVO `json:"records"`
}
