package black_strat

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tblackstarthistory"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tblackstartprocess"
)

// Timeline.EventType 枚举值(全大写,前后端统一)。
// 响应字段 TimelineItem.EventType 取值必须为下列常量之一,
// 严禁随意小写或加后缀(如 _SESSION),避免前后端字符串错位。
const (
	EventTypeOffGrid        = "OFF_GRID"        // 黑启动离网
	EventTypeOnGrid         = "ON_GRID"         // 黑启动并网
	EventTypeAutoBalance    = "AUTO_BALANCE"    // 离网自平衡段(内含 cycles)
	EventTypeSocMaintenance = "SOC_MAINTENANCE" // 并网SOC维护段(内含 cycles)
)

type InitialDataVO struct {
	EquipmentMrid string `json:"equipmentMrid" form:"equipmentMrid"`
	EquipmentName string `json:"equipmentName" form:"equipmentName"`
	TimeOut       int    `json:"timeOut" form:"timeOut"`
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
	ProcessMrid   string  `json:"processMrid" form:"processMrid"`
	MicrogridMrid string  `json:"microgridMrid" form:"microgridMrid"`
	EquipmentMrid string  `json:"equipmentMrid" form:"equipmentMrid"`
	EquipmentName string  `json:"equipmentName" form:"equipmentName"`
	RadioAreaMrid string  `json:"radioAreaMrid" form:"radioAreaMrid"`
	RadioAreaName string  `json:"radioAreaName" form:"radioAreaName"`
	TotalPower    float64 `json:"totalPower" form:"totalPower"`
	TimeOut       int64   `json:"timeOut" form:"timeOut"`
	TimeStr       string  `json:"timeStr" form:"timeStr"`
	TimeUnix      int64   `json:"timeUnix" form:"timeUnix"`
	FailInt       int64   `json:"failInt" form:"failInt"`
}

type CngwReq struct {
	Code          string `json:"code" form:"code"`
	MicrogridMrid string `json:"microgridMrid" form:"microgridMrid"`
	ProcessMrid   string `json:"processMrid" form:"processMrid"`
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
	ProcessMrid   string  `json:"processMrid" form:"processMrid"`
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
	ProcessMrid   string  `json:"processMrid" form:"processMrid"`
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
	ProcessMrid   string `json:"processMrid" form:"processMrid"`
	TaskType      string `json:"taskType" form:"taskType"`
	BeginTime     string `json:"beginTime" form:"beginTime"`
	EndTime       string `json:"endTime" form:"endTime"`
	Page          *int64 `json:"page" form:"page"`
	Rows          *int64 `json:"rows" form:"rows"`
	ProcessStatus string `json:"processStatus" form:"processStatus"`
}

// VoltageAdjustResult 储能循环调压结果。
//
// runVoltageAdjustLoop 只负责"调压 + 判断"两件事；调压结束后是否恢复负荷、
// 是否上报主站、是否落库、是否通知自平衡等收尾动作统一交给 OnlineProcess 主方法
// 按 result.success / result.cntyType 分支处理。
//
// 字段：
//   - success     ：true 表示并网成功（开关已合闸），false 表示调压失败；
//   - iter        ：退出循环时的轮次（用于消息中的 i 字段）；
//   - voltageRate ：退出循环时的压差率（用于消息中的 rate 字段）；
//   - cntyInfos   ：调压过程累计的调压指令详情，主方法落库时写入 history.GwInfo；
//   - cntyType    ：最后一次调压控制类型（ControlSuccess / ControlTimeout / …），
//     主方法据此选择上报主站的状态码。
type VoltageAdjustResult struct {
	Success     bool      `json:"success" form:"success"`
	Iter        int       `json:"iter" form:"iter"`
	VoltageRate float64   `json:"voltageRate" form:"voltageRate"`
	CntyInfos   []CntyReq `json:"cntyInfos" form:"cntyInfos"`
	CntyType    int       `json:"cntyType" form:"cntyType"`
}

// AsyncProcessResultVO 异步流程触发结果。
//
// 黑启动/并网流程是分钟级长流程，接口改为"触发即返回"：
// 该结构体只表示"任务已被受理并在后台执行"，不代表流程已执行成功，
// 实际进度需通过 queryProcessNow / queryHistoryPage 等查询接口获取。
type AsyncProcessResultVO struct {
	MicrogridMrid string `json:"microgridMrid" form:"microgridMrid"`
	// ProcessType 流程类型：OFFGRID（黑启动/离网）、ONGRID（并网）
	ProcessType string `json:"processType" form:"processType"`
	// Accepted 是否已受理并转入后台执行
	Accepted bool `json:"accepted" form:"accepted"`
	// Message 提示信息
	Message string `json:"message" form:"message"`
}

type HistoryProcessVO struct {
	tblackstartprocess.TBlackStartProcess
	// HistoryInfo 黑启动历史明细(单流程下多条,按 record_time_unix 升序)。
	// 兼容旧前端:仍可按"大步骤/小步骤"展示。后续稳定后与 Timeline 合并。
	HistoryInfo []*tblackstarthistory.TBlackStartHistory
	// Timeline 时间线数组(按 timeUnix 升序),每个元素已是展示形态:
	//   - EventType=off_grid / on_grid: 离网/并网(单对象,顶层字段有效)
	//   - EventType=auto_balance:  离网自平衡段(嵌套 Cycles 数组)
	//   - EventType=soc_maintenance: 并网SOC维护段(嵌套 Cycles 数组)
	// 前端按 eventType 分发渲染即可,无需自行聚合。
	Timeline []*TimelineItem
}

// TimelineItem 时间线元素(扁平数组元素,见 HistoryProcessVO.Timeline 注释)。
// eventType 决定可用字段:
//   - off_grid / on_grid: 顶层字段(Mrid/Result/TaskType/StepOne/StepTwo/SmallStepOne-六/CutOffInfo/GwInfo/RestoreInfo)有值
//   - auto_balance / soc_maintenance: SessionMrid + Cycles 数组有值
type TimelineItem struct {
	EventType   string `json:"eventType"` // off_grid / on_grid / auto_balance / soc_maintenance
	Time        string `json:"time"`      // yyyy-MM-dd HH:mm:ss
	TimeUnix    int64  `json:"timeUnix"`  // Unix 毫秒(13位),与黑启动 record_time_unix 同基准
	ProcessMrid string `json:"processMrid"`

	// 黑启动单事件字段(off_grid/on_grid 时填充)。
	// 与 t_black_start_history 表一一对应,前端按 taskType 分发:
	//   - OFFGRID: StepOne=FaultBegins,SmallStepOne-三=CutOff/Construct/Recover,GwInfo=构网详情,RestoreInfo=恢复详情
	//   - ONGRID:  StepOne=并网开始,SmallStepOne-六=调压循环/恢复/报告,CutOffInfo/GwInfo=切除/调压详情,RestoreInfo=恢复详情
	// 空字段 omitempty——前端只看到有数据的 step,不会看到 13 个空字符串。
	Mrid           string `json:"mrid,omitempty"`
	Result         string `json:"result,omitempty"`
	TaskType       string `json:"taskType,omitempty"` // OFFGRID / ONGRID
	StepOne        string `json:"stepOne,omitempty"`
	StepTwo        string `json:"stepTwo,omitempty"`
	SmallStepOne   string `json:"smallStepOne,omitempty"`
	SmallStepTwo   string `json:"smallStepTwo,omitempty"`
	SmallStepThree string `json:"smallStepThree,omitempty"`
	SmallStepFour  string `json:"smallStepFour,omitempty"`
	SmallStepFive  string `json:"smallStepFive,omitempty"`
	SmallStepSix   string `json:"smallStepSix,omitempty"`
	CutOffInfo     string `json:"cutOffInfo,omitempty"`
	GwInfo         string `json:"gwInfo,omitempty"`
	RestoreInfo    string `json:"restoreInfo,omitempty"`

	// 自平衡段字段(*_session 时填充)
	SessionMrid string           `json:"sessionMrid,omitempty"`
	Cycles      []*TimelineCycle `json:"cycles,omitempty"`
}

// TimelineCycle 自平衡段内单 cycle 记录,嵌套在 TimelineItem.Cycles 中。
// 字段固定为自平衡属性,前端直接表格化展示即可。
type TimelineCycle struct {
	Mrid        string `json:"mrid"`
	Time        string `json:"time"`
	TimeUnix    int64  `json:"timeUnix"`
	BalanceMode string `json:"balanceMode"` // auto_balance / grid_soc_maintenance
	// 八类功率快照(kW),自平衡 cycle 落库时的实时采集值。
	TotalLoadPower    float64 `json:"totalLoadPower"`    // 总负荷 = 配变 + 储能 + 光伏
	TotalPvPower      float64 `json:"totalPvPower"`      // 总光伏出力
	TotalStoragePower float64 `json:"totalStoragePower"` // 储能总出力(正为放电,负为充电)
	PowerDiff         float64 `json:"powerDiff"`         // 配变总交换功率(正为购电)
	AvgSoc            float64 `json:"avgSoc"`
	RealControlPower  float64 `json:"realControlPower"`
	TotalControlPower float64 `json:"totalControlPower"`
	// 预留字段(已配才展示,未配为 null)
	WindPower         *float64 `json:"windPower"`
	BiogasPower       *float64 `json:"biogasPower"`
	ChargingPilePower *float64 `json:"chargingPilePower"`
	PreviousState     string   `json:"previousState"`
	TargetState       string   `json:"targetState"`
	Remark            string   `json:"remark"`
	CommandIssued     bool     `json:"commandIssued"`
}
