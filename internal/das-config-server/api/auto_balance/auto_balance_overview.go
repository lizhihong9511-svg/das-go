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

	// BalanceState 自平衡状态：free/discharge/charge/fault
	BalanceState string `json:"balanceState"`

	// StorageSOC 储能平均SOC(%)
	StorageSOC float64 `json:"storageSoc"`

	// IsRunning 该微网自平衡服务是否运行中
	IsRunning bool `json:"isRunning"`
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
	TotalLoadPower float64 `json:"totalLoadPower"`

	// 总光伏功率(kW)
	TotalPvPower float64 `json:"totalPvPower"`

	// 功率差值(负荷-光伏)
	PowerDiff float64 `json:"powerDiff"`

	// 目标状态(free/discharge/charge/fault)
	TargetState string `json:"targetState"`

	// 前一状态
	PreviousState string `json:"previousState"`

	// 平均SOC(%)
	AvgSoc float64 `json:"avgSoc"`

	// 储能总额定容量(kWh)
	TotalRatedCapacity float64 `json:"totalRatedCapacity"`

	// 调控总功率(kW)
	TotalControlPower float64 `json:"totalControlPower"`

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
)

// StorageItemVO 单台储能设备实时状态
type StorageItemVO struct {
	// 设备MRID
	Mrid string `json:"mrid"`

	// 设备名称
	Name string `json:"name"`

	// 当前SOC(%)
	SOC float64 `json:"soc"`

	// 当前功率(kW)，正值放电、负值充电、0空闲
	CurrentPower float64 `json:"currentPower"`

	// 运行状态：charging/discharging/idle
	State StorageItemState `json:"state"`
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
