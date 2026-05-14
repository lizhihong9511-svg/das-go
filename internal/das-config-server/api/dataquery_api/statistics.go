package dataquery_api

// ConvergeData 聚合数据
type ConvergeData struct {
	// 台区id
	Mrid string `json:"mrid"`

	// 光伏
	Photovoltaic float64 `json:"photovoltaic"`

	// 储能
	Storage float64 `json:"storage"`

	// 充电枪
	Charging float64 `json:"charging"`

	// 沼气
	Biogas float64 `json:"biogas"`

	// 风力
	Wind float64 `json:"wind"`

	// 配变
	Transformer float64 `json:"transformer"`

	// 常规负荷
	NormalLoad float64 `json:"normalLoad"`
}

// PhotovoltaicVO 光伏监视VO对象
type PhotovoltaicVO struct {
	// 用户数
	UserNums int `json:"userNums"`

	// 装机容量
	Capacity float64 `json:"capacity"`

	// 出力
	Output float64 `json:"output"`

	// 今日消纳量
	TodayConsumption float64 `json:"todayConsumption"`

	// 累计消纳量
	SumConsumption float64 `json:"sumConsumption"`

	// 今日外送量
	TodayDelivery float64 `json:"todayDelivery"`

	// 累计外送量
	SumDelivery float64 `json:"sumDelivery"`

	// 用户列表
	UserList []*PhotovoltaicUserVO `json:"userList"`
}

// PhotovoltaicUserVO 光伏用户VO对象
type PhotovoltaicUserVO struct {
	// 台区mrid
	RadioAreaMrid string `json:"radioAreaMrid"`

	// 台区名
	RadioAreaName string `json:"radioAreaName"`

	// 用户mrid
	UserMrid string `json:"userMrid"`

	// 用户名
	UserName string `json:"userName"`

	// 装机容量
	InstalledCapacity float64 `json:"installedCapacity"`

	// 运行容量
	OperatingCapacity float64 `json:"operatingCapacity"`

	// 有功出力
	ActiveOutput float64 `json:"activeOutput"`

	// 无功出力
	ReactiveOutput float64 `json:"reactiveOutput"`

	// 上调节能力
	UpAdjustment *float64 `json:"upAdjustment"`

	// 下调节能力
	DownAdjustment *float64 `json:"downAdjustment"`

	// 今日发电量
	TodayPower float64 `json:"todayPower"`

	// 累计发电量
	SumPower float64 `json:"sumPower"`

	// 通讯状态,1:正常，0:异常
	Status int `json:"status"`
}

// PhotovoltaicStationVO 光伏电站运行信息VO对象
type PhotovoltaicStationVO struct {
	// 运行状态,1:正常，0:异常
	Status int `json:"status"`

	// 有功功率
	ActivePower float64 `json:"activePower"`

	// 日发电量
	TodayPower float64 `json:"todayPower"`

	// 日消纳电量
	TodayConsumption float64 `json:"todayConsumption"`

	// 日消纳率
	TodayConsumptionRate float64 `json:"todayConsumptionRate"`

	// 日外送量
	TodayOutput float64 `json:"todayOutput"`

	// 周发电量
	WeekPower float64 `json:"weekPower"`

	// 周外送量
	WeekOutput float64 `json:"weekOutput"`

	// 周消纳电量
	WeekConsumption float64 `json:"weekConsumption"`

	// 周消纳率
	WeekConsumptionRate float64 `json:"weekConsumptionRate"`

	// 月发电量
	MonthPower float64 `json:"monthPower"`

	// 月外送量
	MontOutput float64 `json:"montOutput"`

	// 月消纳电量
	MonthConsumption float64 `json:"monthConsumption"`

	// 月消纳率
	MonthConsumptionRate float64 `json:"monthConsumptionRate"`

	// 累计发电量
	SumPower float64 `json:"sumPower"`

	// 累计外送量
	SumOutput float64 `json:"sumOutput"`

	// 累计消纳电量
	SumConsumption float64 `json:"sumConsumption"`

	// 累计消纳率
	SumConsumptionRate float64 `json:"sumConsumptionRate"`
}

// EnergyStorageVO 储能监视VO对象
type EnergyStorageVO struct {
	// 用户数
	UserNums int `json:"userNums"`

	// 装机容量
	InstalledCapacity float64 `json:"installedCapacity"`

	// 充电功率
	ChargePower float64 `json:"chargePower"`

	// 放电功率
	DischargePower float64 `json:"dischargePower"`

	// 上调节能力
	UpAdjustment *float64 `json:"upAdjustment"`

	// 下调节能力
	DownAdjustment *float64 `json:"downAdjustment"`

	// 今日充电量
	TodayCharge float64 `json:"todayCharge"`

	// 今日放电量
	TodayDischarge float64 `json:"todayDischarge"`

	// 储能用户列表
	UserList []*EnergyStorageUserVO `json:"userList"`
}

// EnergyStorageUserVO 储能用户VO对象
type EnergyStorageUserVO struct {
	// 台区mrid
	RadioAreaMrid string `json:"radioAreaMrid"`

	// 台区名
	RadioAreaName string `json:"radioAreaName"`

	// 用户mrid
	UserMrid string `json:"userMrid"`

	// 用户名
	UserName string `json:"userName"`

	// 装机容量
	InstalledCapacity float64 `json:"installedCapacity"`

	// 实时出力
	RealOutput float64 `json:"realOutput"`

	// 日充电量
	TodayCharge float64 `json:"todayCharge"`

	// 周充电量
	WeekCharge float64 `json:"weekCharge"`

	// 月充电量
	MonthCharge float64 `json:"monthCharge"`

	// 日放电量
	TodayDischarge float64 `json:"todayDischarge"`

	// 周放电量
	WeekDischarge float64 `json:"weekDischarge"`

	// 月放电量
	MonthDischarge float64 `json:"monthDischarge"`

	// 上调节能力
	UpAdjustment *float64 `json:"upAdjustment"`

	// 下调节能力
	DownAdjustment *float64 `json:"downAdjustment"`

	// 剩余容量SOC
	Soc float64 `json:"soc"`

	// 累计充电次数
	ChargeTimes int `json:"chargeTimes"`

	// 日充电次数
	TodayChargeTimes int `json:"todayChargeTimes"`

	// 周充电次数
	WeekChargeTimes int `json:"weekChargeTimes"`

	// 月充电次数
	MonthChargeTimes int `json:"monthChargeTimes"`

	// 累计放电次数
	DischargeTimes int `json:"dischargeTimes"`

	// 日放电次数
	TodayDischargeTimes int `json:"todayDischargeTimes"`

	// 周放电次数
	WeekDischargeTimes int `json:"weekDischargeTimes"`

	// 月放电次数
	MonthDischargeTimes int `json:"monthDischargeTimes"`

	// 累计充电电量
	ChargePowerTotal float64 `json:"chargePowerTotal"`

	// 累计放电电量
	DischargePowerTotal float64 `json:"dischargePowerTotal"`

	// 厂家名称
	ManufacturerName string `json:"manufacturerName"`

	// 设备型号
	DeviceModel string `json:"deviceModel"`

	// 投运时间
	CommissioningTime string `json:"commissioningTime"`

	// 通讯状态,1:正常，0:异常
	Status int `json:"status"`
}

// ChargingVO 充电桩监视VO对象
type ChargingVO struct {
	// 总数
	Sum int `json:"sum"`

	// 空闲
	Free int `json:"free"`

	// 充电
	Charging int `json:"charging"`

	// 故障
	Fault int `json:"fault"`

	// 总功率
	Power float64 `json:"power"`

	// 充电量
	Electricity float64 `json:"electricity"`

	// 充电时长
	Hours float64 `json:"hours"`

	// 充电枪列表
	UserList []*ChargingUserVO `json:"userList"`
}

// ChargingUserVO 充电枪用户VO对象
type ChargingUserVO struct {
	// mrid
	Mrid string `json:"mrid"`

	// 名称
	Name string `json:"name"`

	// 状态
	Status int `json:"status"`

	// 功率
	Power float64 `json:"power"`

	// 电流
	Current float64 `json:"current"`

	// 日充电量
	Electricity float64 `json:"electricity"`

	// 日充电时长
	Hours float64 `json:"hours"`
}

// StorageAdjustmentVO 储能调节能力VO
type StorageAdjustmentVO struct {
	// 台区MRID
	RadioAreaMrid string `json:"radioAreaMrid"`

	// 台区名
	RadioAreaName string `json:"radioAreaName"`

	// 台区储能总容量
	RadioAreaCapacity float64 `json:"radioAreaCapacity"`

	// 台区储能总功率
	RadioAreaPower float64 `json:"radioAreaPower"`

	// 台区储能上调节能力
	UpAdjustCapacity *float64 `json:"upAdjustCapacity"`

	// 台区储能下调节能力
	DownAdjustCapacity *float64 `json:"downAdjustCapacity"`
}

// PhotoRadioLineVo 台区光伏曲线VO
type PhotoRadioLineVo struct {
	// 历史数据列表
	HistoryRecordDataList []*HistoryRecordData `json:"historyRecordDataList"`

	// 台区MRID
	RadioAreaMrid string `json:"radioAreaMrid"`

	// 台区名称
	RadioAreaName string `json:"radioAreaName"`
}

// HistoryPowerLineVO 历史功率曲线VO
type HistoryPowerLineVO struct {
	// 配变功率曲线
	TransformerLine []*HistoryRecordData `json:"transformerLine"`

	// 光伏功率曲线
	PhotovoltaicLine []*HistoryRecordData `json:"photovoltaicLine"`

	// 储能功率曲线
	StorageLine []*HistoryRecordData `json:"storageLine"`

	// 充电桩功率曲线
	ChargingLine []*HistoryRecordData `json:"chargingLine"`

	// 沼气功率曲线
	BiogasLine []*HistoryRecordData `json:"biogasLine"`

	// 负荷功率曲线
	LoadLine []*HistoryRecordData `json:"loadLine"`
}

// ConsumeRateVO 剩余电量和时间VO对象
type ConsumeRateVO struct {
	// 台区MRID
	RadioAreaMrid string `json:"radioAreaMrid"`

	// 剩余时间（小时）
	Consume *float64 `json:"consume"`
}

// HomeParamsVO 系统首页新能源参数VO
type HomeParamsVO struct {
	// 当日新能源发电量（kWh）
	DayPower *float64 `json:"dayPower"`

	// 累计新能源发电量（kWh）
	TotalPower *float64 `json:"totalPower"`

	// 新能源本地消纳率（%）
	ConsumeRate *float64 `json:"consumeRate"`

	// 绿电供应占比（%）
	GreenSupplyRate *float64 `json:"greenSupplyRate"`
}

// ChargeTimeVO 剩余电量和时间VO对象
type ChargeTimeVO struct {
	// 剩余电量（kWh）
	ChargeState *float64 `json:"chargeState"`

	// 剩余时间（小时）
	TimeState *float64 `json:"timeState"`
}

// RadioAreaVO 查询返回的台区信息VO对象
type RadioAreaVO struct {
	// 台区MRID
	RadioAreaMrid string `json:"radioAreaMrid"`

	// 台区名称
	RadioAreaName string `json:"radioAreaName"`

	// 台区总负荷（kW）
	SumLoad *float64 `json:"sumLoad"`

	// 台区电压（V）
	LowVoltage *float64 `json:"lowVoltage"`

	// 台区负载率（%）
	LoadRate *float64 `json:"loadRate"`

	// 台区电流不平衡率（%）
	ImbNgA *float64 `json:"imbNgA"`

	// 台区月停电数
	MonthPowerOffNumber *int `json:"monthPowerOffNumber"`
}
