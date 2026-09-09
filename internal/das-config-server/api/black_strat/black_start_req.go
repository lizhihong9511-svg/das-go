package black_strat

type InitialDataVO struct {
	EquipmentMrid string `json:"equipmentMrid" form:"equipmentMrid"`
	EquipmentName string `json:"equipmentName" form:"equipmentName"`
	OutTime       int    `json:"outTime" form:"outTime"`
}
type BigPowerAndPv struct {
	FeederMrid    string        `json:"feederMrid" form:"feederMrid"`       // 馈线Mrid
	MicrogridMrid string        `json:"microgridMrid" form:"microgridMrid"` // 微电网Mrid
	BigPower      []*BigPowerVO `json:"bigPower" form:"bigPower"`           // 大功率用户
	Pv            []*PvVO       `json:"pv" form:"pv"`                       // 光伏用户
}

type BigPowerVO struct {
	RadioAreaMrid   string                  `json:"radioAreaMrid" form:"radioAreaMrid"`     // 台区Mrid
	RadioAreaName   string                  `json:"radioAreaName" form:"radioAreaName"`     // 台区名称
	ElectricityUser []*BigElectricityUserVO `json:"electricityUser" form:"electricityUser"` // 用电用户
	OperateTime     string                  `json:"operateTime" form:"operateTime"`         // 操作时间
	Success         bool                    `json:"success" form:"success"`                 // 操作是否成功
	Status          string                  `json:"status" form:"status"`                   // 状态
	TotalPower      float64                 `json:"totalPower" form:"totalPower"`           // 总功率
}
type PvVO struct {
	RadioAreaMrid   string                  `json:"radioAreaMrid" form:"radioAreaMrid"`     // 台区Mrid
	RadioAreaName   string                  `json:"radioAreaName" form:"radioAreaName"`     // 台区名称
	ElectricityUser []*BigElectricityUserVO `json:"electricityUser" form:"electricityUser"` // 用电用户
	Success         bool                    `json:"success" form:"success"`                 // 操作是否成功
	Status          string                  `json:"status" default:"pending" form:"status"` // 状态
	OperateTime     string                  `json:"operateTime" form:"operateTime"`         // 操作时间
	TotalPower      float64                 `json:"totalPower" form:"totalPower"`           // 总功率
}

type BigElectricityUserVO struct {
	ElectricityUserMrid string `json:"electricityUserMrid" form:"electricityUserMrid"` // 用电用户Mrid
	ElectricityUserName string `json:"electricityUserName" form:"electricityUserName"` // 用电用户名称
	UserLevel           int    `json:"userLevel" form:"userLevel"`                     // 用户级别
	BreakerMrid         string `json:"breakerMrid" form:"breakerMrid"`                 // 断路器Mrid
	BreakerName         string `json:"breakerName" form:"breakerName"`                 // 断路器名称
	//用户级执行结果（nil 表示未执行）
	Success    *bool  `json:"success,omitempty" form:"success"`
	FailReason string `json:"failReason,omitempty" form:"failReason"`
}

// 离网发送前端主题
type OffGridMQReq struct {
	Code          string  `json:"code" form:"code"`
	MainStep      string  `json:"mainStep" form:"mainStep"`
	Step          string  `json:"step" form:"step"`
	NextStep      string  `json:"nextStep" form:"nextStep"`
	Success       bool    `json:"success" form:"success"`
	MicrogridMrid string  `json:"microgridMrid" form:"microgridMrid"`
	EquipmentMrid string  `json:"equipmentMrid" form:"equipmentMrid"`
	EquipmentName string  `json:"equipmentName" form:"equipmentName"`
	RadioAreaMrid string  `json:"radioAreaMrid" form:"radioAreaMrid"`
	RadioAreaName string  `json:"radioAreaName" form:"radioAreaName"`
	TotalPower    float64 `json:"totalPower" form:"totalPower"`
	TimeOut       int64   `json:"timeOut" form:"timeOut"`
	TimeStr       string  `json:"timeStr" form:"timeStr"`
	TimeUnix      int64   `json:"timeUnix" form:"timeUnix"`
}

type CngwReq struct {
	Code          string `json:"code" form:"code"`
	MicrogridMrid string `json:"microgridMrid" form:"microgridMrid"`
	Step          string `json:"step" form:"step"`
	ResultI       int    `json:"resultI" form:"resultI"`
	TimeStr       string `json:"timeStr" form:"timeStr"`
	TimeUnix      int64  `json:"timeUnix" form:"timeUnix"`
	Success       bool   `json:"success" form:"success"`
	Reason        string `json:"reason" form:"reason"`
}

type CntyReq struct {
	Code          string  `json:"code" form:"code"`
	MicrogridMrid string  `json:"microgridMrid" form:"microgridMrid"`
	StorageName   string  `json:"storageName" form:"storageName"`
	StorageMrid   string  `json:"storageMrid" form:"storageMrid"`
	Step          string  `json:"step" form:"step"`
	ResultI       int     `json:"resultI" form:"resultI"`
	ResultUg      float64 `json:"resultUg" form:"resultUg"`
	ResultRate    float64 `json:"resultRate" form:"resultRate"`
	TimeStr       string  `json:"timeStr" form:"timeStr"`
	TimeUnix      int64   `json:"timeUnix" form:"timeUnix"`
	Success       bool    `json:"success" form:"success"`
	Reason        string  `json:"reason" form:"reason"`
}

type OnGridMQReq struct {
	Code          string  `json:"code" form:"code"`
	MainStep      string  `json:"mainStep" form:"mainStep"`
	Step          string  `json:"step" form:"step"`
	NextStep      string  `json:"nextStep" form:"nextStep"`
	Success       bool    `json:"success" form:"success"`
	MicrogridMrid string  `json:"microgridMrid" form:"microgridMrid"`
	EquipmentMrid string  `json:"equipmentMrid" form:"equipmentMrid"`
	EquipmentName string  `json:"equipmentName" form:"equipmentName"`
	RadioAreaMrid string  `json:"radioAreaMrid" form:"radioAreaMrid"`
	RadioAreaName string  `json:"radioAreaName" form:"radioAreaName"`
	ResultI       int     `json:"resultI" form:"resultI"`
	ResultYc      float64 `json:"resultYc" form:"resultYc"`
	TimeOut       int64   `json:"timeOut" form:"timeOut"`
	TimeStr       string  `json:"timeStr" form:"timeStr"`
	TimeUnix      int64   `json:"timeUnix" form:"timeUnix"`
}

type BlackHistoryDTO struct {
	FeederMrid    string `json:"feederMrid" form:"feederMrid"`
	MicrogridMrid string `json:"microgridMrid" form:"microgridMrid"`
	TaskType      string `json:"taskType" form:"taskType"`
	BeginTime     string `json:"beginTime" form:"beginTime"`
	EndTime       string `json:"endTime" form:"endTime"`
	Page          *int64 `json:"page" form:"page"`
	Rows          *int64 `json:"rows" form:"rows"`
}
