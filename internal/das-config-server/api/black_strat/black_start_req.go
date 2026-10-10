package black_strat

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tautobalancehistory"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tblackstarthistory"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tblackstartprocess"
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

type HistoryProcessVO struct {
	tblackstartprocess.TBlackStartProcess
	HistoryInfo []*tblackstarthistory.TBlackStartHistory
	// AutoBalanceHistory 离网自平衡调控明细（balance_mode=auto_balance）；
	// 兼容老数据：balance_mode 为空的历史也会落在这里，保证前端展示不丢记录。
	AutoBalanceHistory []*tautobalancehistory.TAutoBalanceHistory
	// GridSOCMaintenanceHistory 并网SOC维护明细（balance_mode=grid_soc_maintenance）。
	GridSOCMaintenanceHistory []*tautobalancehistory.TAutoBalanceHistory
}
