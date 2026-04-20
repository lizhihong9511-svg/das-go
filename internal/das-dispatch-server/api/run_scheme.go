package api

// RunSchemeDto 线路运行方案 DTO
type RunSchemeDto struct {
	// 图上设备
	TopoDevices []*RunSchemeDevice `json:"topoDevices"`

	// 运行线路列表信息
	Lines []*RunSchemeLine `json:"lines"`
}

// RunSchemeLine 运行线路信息
type RunSchemeLine struct {
	// 线路id
	LineID string `json:"lineId"`

	// 线路名称
	LineName string `json:"lineName"`

	// 主电源id
	MainPowerSupplyID string `json:"mainPowerSupplyId"`

	// 主电源名称
	MainPowerSupplyName string `json:"mainPowerSupplyName"`

	// 投入情况
	Invest InvestEnum `json:"invest"`

	// 运行方式
	RunMode RunModeEnum `json:"runMode"`

	// 运行设备列表信息
	Devices []*RunSchemeDevice `json:"devices"`
}

// RunSchemeDevice 运行设备信息
type RunSchemeDevice struct {
	// 设备id
	DevID string `json:"devId"`

	// 设备名称
	DevName string `json:"devName"`

	// 设备状态：0为断开，1为闭合
	Status int `json:"status"`
}

// InvestEnum 投入情况枚举
type InvestEnum string

const (
	InvestInput InvestEnum = "投入"
	InvestQuit  InvestEnum = "退出"
)

// RunModeEnum 运行方式枚举
type RunModeEnum string

const (
	RunModeACNetwork   RunModeEnum = "交流联网"
	RunModeIndependent RunModeEnum = "独立运行"
)

type YxChangeItem struct {
	Mrid          string `json:"mrid"`
	Quality       int    `json:"quality"`
	Value         int    `json:"value"`
	StationMrid   string `json:"stationMrid,omitempty"`
	EquipmentMrid string `json:"equipmentMrid,omitempty"`
	Type          int    `json:"type,omitempty"`
	LastTime      int64  `json:"lastTime,omitempty"`
}

type YxChangeMessage struct {
	Code string         `json:"code"`
	Time int64          `json:"time"`
	Data []YxChangeItem `json:"data"`
}
