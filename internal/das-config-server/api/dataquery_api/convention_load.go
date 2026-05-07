package dataquery_api

// RadioAreaLoadDTO 台区负荷DTO
type RadioAreaLoadDTO struct {
	// RadioAreaMrid 台区MRID
	RadioAreaMrid string `json:"radioAreaMrid"`

	// RadioAreaName 台区名称
	RadioAreaName string `json:"radioAreaName"`

	// RadioTotalLoad 台区总负荷
	RadioTotalLoad float64 `json:"radioTotalLoad"`

	// RadioConventionLoad 台区常规负荷
	RadioConventionLoad float64 `json:"radioConventionLoad"`

	// RadioMaxLoadOfYear 台区年最大负荷
	RadioMaxLoadOfYear float64 `json:"radioMaxLoadOfYear"`

	// RadioGreenEnergyCapacity 台区绿电装机容量
	RadioGreenEnergyCapacity float64 `json:"radioGreenEnergyCapacity"`

	// RadioGreenEnergyPower 台区绿电功率
	RadioGreenEnergyPower float64 `json:"radioGreenEnergyPower"`

	// RadioGreenEnergyRatio 今日绿电占比
	RadioGreenEnergyRatio float64 `json:"radioGreenEnergyRatio"`

	// RadioGreenEnergyRatioSum 台区累计绿电占比
	RadioGreenEnergyRatioSum float64 `json:"radioGreenEnergyRatioSum"`

	// RadioTodayTotalElectricity 台区今日总用电量
	RadioTodayTotalElectricity float64 `json:"radioTodayTotalElectricity"`

	// RadioTodayTotalPower 台区今日总发电量
	RadioTodayTotalPower float64 `json:"radioTodayTotalPower"`

	// RadioLoadTotalElectricity 台区总用电量
	RadioLoadTotalElectricity float64 `json:"radioLoadTotalElectricity"`

	// RadioGreenEnergyPowerSum 台区绿电累计发电量
	RadioGreenEnergyPowerSum float64 `json:"radioGreenEnergyPowerSum"`
}

// ConventionLoadDTO 常规负荷统计数据DTO
type ConventionLoadDTO struct {
	// AllTotalLoad 总负荷
	AllTotalLoad float64 `json:"allTotalLoad"`

	// AllConventionLoad 常规负荷
	AllConventionLoad float64 `json:"allConventionLoad"`

	// DayMaxLoad 日最大负荷
	DayMaxLoad float64 `json:"dayMaxLoad"`

	// HistoryMaxLoad 历史最大负荷
	HistoryMaxLoad float64 `json:"historyMaxLoad"`

	// TodayElectricity 今日用电量
	TodayElectricity float64 `json:"todayElectricity"`

	// TodayGreenElectricity 今日发电量
	TodayGreenElectricity float64 `json:"todayGreenElectricity"`

	// TodayGreenElectricityRatio 今日绿电占比
	TodayGreenElectricityRatio float64 `json:"todayGreenElectricityRatio"`

	// RadioAreaLoads 台区列表
	RadioAreaLoads []*RadioAreaLoadDTO `json:"radioAreaLoads"`
}

// GreenPowerBarDTO 绿电供应占比柱状图DTO
type GreenPowerBarDTO struct {
	// Date 日期
	Date string `json:"date"`

	// GreenPower 总绿电占比
	GreenPower float64 `json:"greenPower"`
}

// TotalPowerDTO 总用电量占比DTO
type TotalPowerDTO struct {
	// TotalPower 总用电量
	TotalPower float64 `json:"totalPower"`

	// NewEnergyPower 新能源发电量
	NewEnergyPower float64 `json:"newEnergyPower"`

	// StorageUpPower 储能放电量
	StorageUpPower float64 `json:"storageUpPower"`

	// RadioDownPower 下网量
	RadioDownPower float64 `json:"radioDownPower"`
}

// UserLoadInfoDTO 台区用户负荷详情DTO
type UserLoadInfoDTO struct {
	// UserMrid 用户MRID
	UserMrid string `json:"userMrid"`

	// UserName 用户名称
	UserName string `json:"userName"`

	// UserType 用户类型
	UserType string `json:"userType"`

	// UserLoad 用户用电负荷
	UserLoad float64 `json:"userLoad"`

	// UserMaxLoad 用户最大负荷
	UserMaxLoad float64 `json:"userMaxLoad"`

	// UserControlLoad 用户可控负荷容量
	UserControlLoad float64 `json:"userControlLoad"`

	// UserSolarLoad 用户光伏容量
	UserSolarLoad float64 `json:"userSolarLoad"`

	// UserStorageLoad 用户储能容量
	UserStorageLoad float64 `json:"userStorageLoad"`
}
