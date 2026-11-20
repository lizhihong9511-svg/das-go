package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"runtime/debug"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/api/alarm_mq"
	"git.utapp.cn/das-go/internal/das-config-server/api/auto_balance"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/enums/equipment_type_enum"
	conf "git.utapp.cn/das-go/internal/das-config-server/go-control/config"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/model"
	controlService "git.utapp.cn/das-go/internal/das-config-server/go-control/service"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tautobalancehistory"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/service/common_config"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/das-go/internal/pkg/message"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/spf13/cast"
	"github.com/spf13/viper"
	"gorm.io/gorm"
)

// 储能自平衡状态枚举
type AutoBalanceState string

const (
	Free               AutoBalanceState = "free"                 // 空闲
	Discharging        AutoBalanceState = "discharging"          // 放电
	Charging           AutoBalanceState = "charging"             // 充电
	Fault              AutoBalanceState = "fault"                // 故障
	GridSOCMaintenance AutoBalanceState = "grid_soc_maintenance" // 并网SOC维护
)

// autoBalanceStateCN 自平衡状态枚举的中文映射。专用于面向运维/前端的告警/日志文案,
// 避免英文 discharging/charging 直接出现在告警信息中。未知值原样返回,便于排错。
func autoBalanceStateCN(s AutoBalanceState) string {
	switch s {
	case Discharging:
		return "放电"
	case Charging:
		return "充电"
	case Free:
		return "自由"
	case Fault:
		return "故障"
	case GridSOCMaintenance:
		return "并网SOC维护"
	default:
		return string(s)
	}
}

// 运行模式枚举
type AutoBalanceMode string

const (
	ModeAutoBalance        AutoBalanceMode = "auto_balance"         // 离网自平衡模式
	ModeGridSOCMaintenance AutoBalanceMode = "grid_soc_maintenance" // 并网SOC维护模式
)

// 储能自平衡相关常量
const (
	// AutoBalanceCycle 自平衡调控周期（1分钟）
	// Deprecated: 调控周期已改为配置项 auto-balance.control.cycle-interval-sec（默认 60s），
	// 该常量仅作为历史默认值的说明保留，运行逻辑不再引用。
	AutoBalanceCycle = 1 * time.Minute

	// MinSOCThreshold SOC下限阈值（50%），并网SOC维护路径"SOC过低需充电"触发阈值
	// （自平衡储能调控路径已由SOC软边界滞环替代：见 SocSoftLowEntry/SocSoftLowExit）
	MinSOCThreshold = 50.0

	// MaxSOCThreshold SOC上限阈值（90%），防止过充（并网SOC维护路径使用）
	MaxSOCThreshold = 90.0

	// SocSoftHighEntry 储能SOC软边界高限进入阈值(%)：SOC≥90% 进入高限状态(禁止充电)
	SocSoftHighEntry = 90.0

	// SocSoftHighExit 储能SOC软边界高限退出阈值(%)：高限状态下SOC≤82% 才恢复(允许充电)，构成滞环
	SocSoftHighExit = 82.0

	// SocSoftLowEntry 储能SOC软边界低限进入阈值(%)：SOC≤20% 进入低限状态(禁止放电)
	SocSoftLowEntry = 20.0

	// SocSoftLowExit 储能SOC软边界低限退出阈值(%)：低限状态下SOC≥28% 才恢复(允许放电)，构成滞环
	SocSoftLowExit = 28.0

	// 储能SOC软边界状态取值（滞环状态机）：进入90/20、退出82/28
	storageSocSoftNormal = "normal" // 正常状态：允许充电与放电
	storageSocSoftHigh   = "high"   // 高限状态：禁止充电，允许放电
	storageSocSoftLow    = "low"    // 低限状态：禁止放电，允许充电

	// SOCValidMin SOC遥测有效值下限（0%）
	SOCValidMin = 0.0

	// SOCValidMax SOC遥测有效值上限（100%）
	SOCValidMax = 100.0

	// BalanceDeadband 离网自平衡功率死区(kW)：以配变交换功率为判据，-3~+3 kW 闭区间内不调节，避免储能频繁启停
	BalanceDeadband = 3.0

	// PowerDeadband 并网SOC维护单台"接近停止(0功率)"判断死区(kW)：-0.1~+0.1 视为储能已停机
	PowerDeadband = 0.1

	// StorageMaxPowerRatio 储能最大出力比例(90%)
	StorageMaxPowerRatio = 0.9

	// StorageKeepPowerRatio 储能维护出力设定比例(10%)
	StorageKeepPowerRatio = 0.1

	// StoragePowerYC 储能功率遥测点号
	StoragePowerYC = "TotW_SE"

	// StorageSOCYC 储能SOC遥测点号（主）
	StorageSOCYC = "SOC"

	// StorageSOCBMS 储能BMS模块SOC遥测点号列表（备用，主SOC不可用时才用）
	// 与 ErrStopMod 按“同一位置”成对解释：第 i 个 SOC_BMS(i+1) 对应第 i 个故障遥信点。
	// 两条配置项数必须一致，不一致时按较短的取齐并打错误日志。
	StorageSOCBMS = "SOC_BMS1,SOC_BMS2,SOC_BMS3,SOC_BMS4,SOC_BMS5"

	// ErrStopMod 储能模块故障遥信点号列表（按模块顺序排列，与 StorageSOCBMS 逐位配对）
	// 点表固定 5 个点，装置可能只上送其中若干个，甚至一个都不上送：
	//   - 未上送的模块（redis 无该点）视为设备没有该模块，既不算故障也不进 SOC 分母；
	//   - 上送了但质量码/值不可用的模块，故障判定上"不计为故障"，SOC 上"不进分母"。
	// 故障遥信只决定整台是否可调度，不参与 SOC 分母计算（故障模块若仍上报有效 SOC 就照常计入）。
	ErrStopMod = "Abnor1_Center,Abnor2_Center,Abnor3_Center,Abnor4_Center,Abnor5_Center"

	// StorageCommFailure 储能设备通讯状态遥信点号（0=正常, 1=通讯失败）
	// 设备级(整台一个)，与 ErrStopMod 的 AbnorN_Center(模块级)区分。
	// 质量码有效且=1 时直接判整台故障（不看模块遥信），同时 SOC 置不可用。
	StorageCommFailure = "Comm_Failure"

	// PVPowerYC 光伏功率遥测点号
	PVPowerYC = "TotW"

	// TransformerPowerYC 配变功率遥测点号
	TransformerPowerYC = "TotW"

	// ChargeGunPowerYC 可控负荷功率遥测点号
	ChargeGunPowerYC = "ChaW"

	// StoragePowerCmd 储能充放电控制参数名
	StoragePowerCmd = "PhW_Set"

	// StorageRestartYK 储能复位(重启)遥控点号
	StorageRestartYK = "Restart"

	// StorageSynEnableYK 储能同步使能遥控点号（0=关同步使能，1=开同步使能）
	// 与 constant.StorageSynEnableCmd 为同一物理点：该文件未引入 constant 包，
	// 故在此重复声明，值必须保持一致。
	StorageSynEnableYK = "BlackStart_Syn_Enable"

	// AutoBalanceOperator 自平衡服务遥控操作人标识
	AutoBalanceOperator = "@@AUTO_BALANCE@@"

	// CacheTTL 台账缓存有效期（10分钟）
	CacheTTL = 10 * time.Minute

	// GridSwitchEquipmentType 并网开关设备类型
	GridSwitchEquipmentType = 10007

	// GridSwitchPosTag 并网开关位置遥信点号
	GridSwitchPosTag = "SwitchPos"

	// PVLimSwitchCtl 光伏限功率开关参数名/遥控点号
	PVLimSwitchCtl = "SE_LimCtl"

	// PVLimPowerValue 光伏限制功率百分比参数名
	PVLimPowerValue = "P_LimVal"

	// PVLimEnabledValue 光伏限功率开启值
	PVLimEnabledValue = 1

	// PVNormalLimitPercentage 光伏限功率非全限档位(%)：系统加权SOC未达全限阈值时的目标限值(80%)
	PVNormalLimitPercentage = 80

	// PVFullLimitPercentage 光伏限功率全限档位(%)：系统加权SOC触顶时的目标限值(0%，光伏不出力)
	PVFullLimitPercentage = 0

	// SysSocEnterPVFullRatio 系统加权SOC进入"光伏全限"档阈值(%)：≥85% 时全限光伏
	SysSocEnterPVFullRatio = 85.0

	// SysSocExitPVFullRatio 系统加权SOC退出"光伏全限"档阈值(%)：全限档下≤80% 才恢复非全限档(滞环)
	SysSocExitPVFullRatio = 80.0

	// PVLimRestoreValue 光伏限功率恢复值(100%)，取消限功率时下发
	PVLimRestoreValue = 100

	// GridYxLostStopThreshold 并网遥信连续丢失多少次后停止服务
	GridYxLostStopThreshold = 3

	// SkipThreshold 调控周期被并发守卫连续跳过多少次后触发告警日志
	SkipThreshold = 3

	// RedisOpTimeout Redis 操作的超时上限，避免连接池满时无限阻塞
	RedisOpTimeout = 3 * time.Second

	// DbOpTimeout 数据库操作的超时上限（如调控历史异步落库）
	DbOpTimeout = 3 * time.Second

	// ServiceStopWaitTimeout Stop/模式切换等待 run goroutine 退出的最长时限，
	// 超出后放行以防异常卡死导致调用方无限阻塞（见 waitGoroutineExit）
	ServiceStopWaitTimeout = 5 * time.Second

	// PVCancelShutdownWaitTimeout 关停时等待在途"取消光伏限功率"任务收尾的上限。
	// 取消恢复满发属于安全动作，尽量发完；超时放行退出，残留记录由下次启动的 Redis 恢复兜底
	PVCancelShutdownWaitTimeout = 30 * time.Second

	// ZNYFKAlarmMessageRev 告警推送 NATS 主题
	ZNYFKAlarmMessageRev = "ZNYFK_ALARMMESSAGE_REV.ALARM"

	// PVLimitedHashKeyPrefix Redis key 前缀，用于持久化已限功率的光伏设备（第一步开关+第二步功率值均成功）
	// Hash 结构：key=auto_balance:pv_limited:{microgridMrid}, field=pvMrid, value="1"
	PVLimitedHashKeyPrefix = "auto_balance:pv_limited:"

	// PVSwitchEnabledHashKeyPrefix Redis key 前缀，用于持久化"第一步开关已启用、第二步功率值未成功"的光伏设备
	// 该中间态用于下一轮调控跳过第一步（开关已开），只补发第二步功率限制值
	// Hash 结构：key=auto_balance:pv_switch_enabled:{microgridMrid}, field=pvMrid, value="1"
	PVSwitchEnabledHashKeyPrefix = "auto_balance:pv_switch_enabled:"

	// BSStateKeyPrefix 黑启动状态机稳态记录前缀
	// 由 mqtthandler/subscribers.go 中黑启动消息处理逻辑写入/清空，
	// 用于服务重启时按"状态机记录的稳态"自动恢复微网的自平衡/SOC维护服务。
	// Key:  autobalance:bs_state:{microgridMrid}
	// Value:
	//   "auto_balance"          - 稳态:OffGrid+Finish 或 OnGrid+Failure 触发的自平衡在跑
	//   "grid_soc_maintenance"  - 稳态:OnGrid+Finish 触发的 SOC 维护在跑
	//   "" (空)                  - 过渡态:OffGrid+Start / OnGrid+Start, 不应被恢复
	//   key 不存在               - 从未黑启动过, 不应被恢复
	BSStateKeyPrefix = "autobalance:bs_state:"

	// (L2 Redis 已删除: pm/sm 持久化仅依赖 L1 内存 + L3 DB 两层)
)

// getPVLimSwitchIsYK 获取光伏限功率开关是否为遥控点（支持通过 yaml 配置覆盖）
// 配置项：auto-balance.pv-lim-switch-is-yk
func getPVLimSwitchIsYK() bool {
	return viper.GetBool("auto-balance.pv-lim-switch-is-yk")
}

// getPVLimSwitchSkip 获取是否跳过光伏限功率开关(SE_LimCtl)控制。
// 配置项：auto-balance.pv-lim-switch-skip
// true：限功率与取消限功率都只下发 P_LimVal，完全不下发 SE_LimCtl，
// 适用于装置侧"限功率总使能常开、P_LimVal 可独立写入"的现场；
// 此时"开关已启用"中间态不再使用，也不参与 Redis 恢复。
func getPVLimSwitchSkip() bool {
	return viper.GetBool("auto-balance.pv-lim-switch-skip")
}

// getPVLimitEnabled 获取自平衡调控是否对光伏下发限功率。
// 配置项：auto-balance.pv-limit-enabled，未配置时默认 true（保持原有行为）。
// false：自平衡不再判档/下发限功率；若仍存在该微网的限功率记录（内存或启动时从 Redis 恢复的
// 待确认台），会执行一次恢复满发并清理记录，避免关闭配置后光伏被永久限制。
func getPVLimitEnabled() bool {
	if !viper.IsSet("auto-balance.pv-limit-enabled") {
		return true
	}
	return viper.GetBool("auto-balance.pv-limit-enabled")
}

// getPVStageBudget 获取光伏阶段最长执行时长。
// 配置项：auto-balance.control.pv-stage-budget-sec，默认 25s。
// 从进入光伏阶段开始计时，每台发送前检查；超时即截止，剩余光伏留待下一轮补发
// （状态机按"已应用档位"判定，未完成的台本轮不写完成标记，下轮自然重发）。
func getPVStageBudget() time.Duration {
	sec := viper.GetInt("auto-balance.control.pv-stage-budget-sec")
	if sec <= 0 {
		sec = pvStageBudgetDefaultSec
	}
	if sec < pvStageBudgetMinSec {
		log.Warnf("配置 auto-balance.control.pv-stage-budget-sec=%d 小于最小值%d，已按最小值生效", sec, pvStageBudgetMinSec)
		sec = pvStageBudgetMinSec
	}
	if sec > pvStageBudgetMaxSec {
		log.Warnf("配置 auto-balance.control.pv-stage-budget-sec=%d 大于最大值%d，已按最大值生效", sec, pvStageBudgetMaxSec)
		sec = pvStageBudgetMaxSec
	}
	return time.Duration(sec) * time.Second
}

// getCycleInterval 获取目标调控周期。
// 配置项：auto-balance.control.cycle-interval-sec，默认 60s。
// 调控循环采用"执行后补偿等待"：本轮耗时不超过该值时严格按此周期执行；
// 超过时实际周期被拉长（并打告警），不会丢轮。
func getCycleInterval() time.Duration {
	sec := viper.GetInt("auto-balance.control.cycle-interval-sec")
	if sec <= 0 {
		sec = cycleIntervalDefaultSec
	}
	if sec < cycleIntervalMinSec {
		log.Warnf("配置 auto-balance.control.cycle-interval-sec=%d 小于最小值%d，已按最小值生效", sec, cycleIntervalMinSec)
		sec = cycleIntervalMinSec
	}
	if sec > cycleIntervalMaxSec {
		log.Warnf("配置 auto-balance.control.cycle-interval-sec=%d 大于最大值%d，已按最大值生效", sec, cycleIntervalMaxSec)
		sec = cycleIntervalMaxSec
	}
	return time.Duration(sec) * time.Second
}

// getPVCmdInterval 获取光伏逐台下发时两台命令之间的等待间隔。
// 配置项：auto-balance.control.pv-cmd-interval-sec，默认 2s，取值 [0,10]；
// 配置为 0 表示不等待（保持连续下发行为）。
// 限功率与取消限功率（恢复满发）两条逐台下发流程共用该间隔；
// 限功率流程仅在"确有命令下发成功"后等待，跳过/失败不额外等待（失败本身已吃满单点超时）。
// 限功率路径的等待计入 pv-stage-budget，台数多时需同步调大 pv-stage-budget-sec，
// 否则会出现"预算在倒数几台处截止、留待下一轮补发"。
func getPVCmdInterval() time.Duration {
	sec := pvCmdIntervalDefaultSec
	if viper.IsSet("auto-balance.control.pv-cmd-interval-sec") {
		sec = viper.GetInt("auto-balance.control.pv-cmd-interval-sec")
	}
	if sec <= 0 {
		return 0
	}
	if sec > pvCmdIntervalMaxSec {
		log.Warnf("配置 auto-balance.control.pv-cmd-interval-sec=%d 大于最大值%d，已按最大值生效", sec, pvCmdIntervalMaxSec)
		sec = pvCmdIntervalMaxSec
	}
	return time.Duration(sec) * time.Second
}

// 光伏下发时间参数默认值与取值范围
const (
	// pvStageBudgetDefaultSec 光伏阶段预算默认值(秒)
	pvStageBudgetDefaultSec = 25
	// pvStageBudgetMinSec 光伏阶段预算最小值(秒)：至少能发出 1 台(pvPointWaitTimeoutSec)
	pvStageBudgetMinSec = 10
	// pvStageBudgetMaxSec 光伏阶段预算最大值(秒)
	pvStageBudgetMaxSec = 600
	// pvCmdIntervalDefaultSec 光伏逐台下发时，两台命令之间的默认间隔(秒)
	pvCmdIntervalDefaultSec = 2
	// pvCmdIntervalMaxSec 光伏命令间隔最大值(秒)：配置更大值按该值生效
	pvCmdIntervalMaxSec = 10
	// cycleIntervalDefaultSec 目标调控周期默认值(秒)
	cycleIntervalDefaultSec = 60
	// cycleIntervalMinSec 目标调控周期最小值(秒)
	cycleIntervalMinSec = 30
	// cycleIntervalMaxSec 目标调控周期最大值(秒)
	cycleIntervalMaxSec = 600
	// pvPointWaitTimeoutSec 光伏单点等待结果超时(秒)
	// 逐台下发后单点超时直接决定"一台最多占用多久"；
	// 必须小于遥控点锁 TTL(23s)，取 5s 给正常数采留足余量
	pvPointWaitTimeoutSec = 5
	// pvCancelWaitTimeoutSec 取消限功率(恢复满发)的单点等待超时(秒)
	// 取消限功率是安全操作：命令发出即认为设备会执行，不依赖应答做后续动作，
	// 故取比 pvPointWaitTimeoutSec 更短的值。N 台两步下发的最坏耗时从 N*2*5s 压到 N*2*2s，
	// 直接缩短并网切换时"自平衡已停、SOC 维护未起"的储能无人监管空窗。
	pvCancelWaitTimeoutSec = 2
	// minCycleGap 本轮耗时超过调控周期时，下一轮开始前的最小空档
	minCycleGap = 5 * time.Second
)

// getIgnoreGridStatusInAutoBalance 获取自平衡调控期间是否忽略并网点状态
// 配置项：auto-balance.ignore-grid-status-in-auto-balance
// 用于现场并网开关无法实际动作、长期合位的场景：开启后调控周期不再读取并网点遥信，
// 不因"合闸"切换 SOC 维护，也不因"遥信不可用"停止自平衡。
func getIgnoreGridStatusInAutoBalance() bool {
	return viper.GetBool("auto-balance.ignore-grid-status-in-auto-balance")
}

// getAutoRecoverOnRestart 获取服务启动时是否按并网点状态自动恢复微网服务
// 配置项：auto-balance.auto-recover-on-restart
func getAutoRecoverOnRestart() bool {
	return viper.GetBool("auto-balance.auto-recover-on-restart")
}

// getRecoverStartupDelay 获取启动恢复延迟,用于等待 SCADA/并网点服务就绪
// 配置项：auto-balance.recover-startup-delay，默认 5s
func getRecoverStartupDelay() time.Duration {
	v := viper.GetDuration("auto-balance.recover-startup-delay")
	if v <= 0 {
		return 5 * time.Second
	}
	return v
}

// ControlResult 控制命令结果
type ControlResult struct {
	Status         string  `json:"status"`
	CurrentPower   float64 `json:"currentPower"`
	TargetPower    float64 `json:"targetPower"`
	AllocatedPower float64 `json:"allocatedPower"`
	State          string  `json:"state,omitempty"`
	Reason         string  `json:"reason,omitempty"`
	Error          string  `json:"error,omitempty"`
	Success        bool    `json:"success"`
}

type autoBalanceService struct {
	srv               srv_interface.Service
	controllerService *controlService.ControlService
	redisCli          *redis.Redis
	// ctx/cancel 服务级生命周期控制：Shutdown() 时触发，用于优雅退出缓存清理等后台 goroutine
	ctx    context.Context
	cancel context.CancelFunc
	// 支持多个微网实例的并发控制
	// cancelFuncs/doneFuncs 同由 s.mutex 保护，且 cancel 与对应 run goroutine 的 done 一一对应：
	// cancel() 触发 run goroutine 退出，run goroutine 退出时关闭 done，供 Stop/模式切换等待旧任务真正结束
	cancelFuncs map[string]context.CancelFunc // key: microgridMrid, value: cancel function
	doneFuncs   map[string]chan struct{}      // key: microgridMrid, value: run goroutine 结束信号（close 后即退出）
	mutex       sync.RWMutex
	// states 按微网管理自平衡状态
	states     map[string]AutoBalanceState // key: microgridMrid
	stateMutex sync.RWMutex
	// executing 记录正在执行调控的微网,防止并发执行
	executing map[string]bool
	execMutex sync.Mutex
	// 台账字段缓存（key=mrid:fieldName，如 RatedCapacity/RatedPower）
	ledgerCache     map[string]float64
	ledgerCacheTime map[string]time.Time
	ledgerMutex     sync.RWMutex
	// 配变额定功率缓存（key=radioAreaMrid, value=ratedPowerkW）
	// 同一台区多个储能共享一个配变，按台区缓存命中率更高
	transformerPowerCache     map[string]float64
	transformerPowerCacheTime map[string]time.Time
	transformerPowerMutex     sync.RWMutex
	// modes 按微网管理当前运行模式
	// 与 cancelFuncs 同由 s.mutex 保护：保证"服务是否运行"与"当前模式"两个视图原子一致，
	// 避免出现 cancelFuncs 已删除而 mode 仍残留（或反之）的瞬时不一致
	modes map[string]AutoBalanceMode
	// ignoreGridStatusInAutoBalance 自平衡调控期间是否忽略并网点状态
	// 现场并网开关无法实际动作（长期合位）时开启：调控周期不再读取并网点遥信，
	// 不因"合闸/遥信不可用"停止自平衡或切换 SOC 维护
	ignoreGridStatusInAutoBalance bool
	// autoRecoverOnRestart 是否在服务启动时按并网点状态自动恢复微网服务（从配置读取，运维显式开启）
	autoRecoverOnRestart bool
	// recoverStartupDelay 启动恢复延迟，等待 SCADA/并网点服务就绪（避免服务未就绪时查询失败）
	recoverStartupDelay time.Duration
	// gridYxLostCount 记录并网遥信连续丢失次数
	gridYxLostCount map[string]int
	gridYxMutex     sync.RWMutex
	// skipCount 记录调控周期被并发守卫连续跳过的次数（执行成功后清零）
	skipCount map[string]int
	skipMutex sync.Mutex
	// pvLimitedDevices 记录各微网下每台光伏是否已成功限功率（第一步开关+第二步功率值均成功）
	// key1=microgridMrid, key2=pvMrid, value=是否成功
	pvLimitedDevices map[string]map[string]bool
	// pvSwitchEnabledDevices 记录各微网下每台光伏"限功率开关已启用、功率限制值尚未下发成功"的中间态
	// 下一轮调控时这类设备跳过第一步（开关已开），只补发第二步功率限制值
	// key1=microgridMrid, key2=pvMrid, value=开关是否已启用
	pvSwitchEnabledDevices map[string]map[string]bool
	// pvReConfirmDevices 记录各微网下"重启恢复后待重新确认"的光伏设备
	// 服务启动时从 Redis 恢复出来的限功率记录不直接当作"已成功"(否则会被跳过、不再下发)，
	// 而是标记为待确认；下一轮 limitPVPowerForBalanceCycle 会对其强制幂等重发限功率命令，
	// 以设备实际状态为准重新对齐，避免 Redis 残留记录与设备真实状态不一致
	// key1=microgridMrid, key2=pvMrid, value=是否待确认
	pvReConfirmDevices map[string]map[string]bool
	// pvLimitedLevels 记录各微网每台光伏"已成功下发"的限功率档位(百分比:PVNormalLimitPercentage/PVFullLimitPercentage)
	// 用于档位切换判定：已限功率但已应用档位与目标档位不一致的光伏需重发功率限制值；
	// 微网各台档位一致，取众数即微网当前已应用档位，作为SOC滞环切换的上一轮状态输入
	// key1=microgridMrid, key2=pvMrid, value=已成功下发档位
	pvLimitedLevels map[string]map[string]int
	// pvFailCounts 记录各微网每台光伏"连续下发失败次数"（成功下发即清零）
	// 仅用于本轮遍历排序：连续失败多的台排到队尾，避免通信异常台占住队首、
	// 把有限的光伏阶段预算耗光后让后面的正常台永远轮不到（挨饿）。
	// 不参与跳过/档位判定，不持久化到 Redis
	// key1=microgridMrid, key2=pvMrid, value=连续失败次数
	pvFailCounts map[string]map[string]int
	pvLimMutex   sync.RWMutex // 保护 pvLimitedDevices/pvSwitchEnabledDevices/pvReConfirmDevices/pvLimitedLevels/pvFailCounts 内存映射
	// pvCmdMutexes 各微网的光伏命令时序锁：同微网内 limit/cancel 命令互斥，跨微网互不阻塞。
	// 取消限功率逐台串行可能持续数十秒，若用全局单锁会把其它微网的限功率阶段一并堵住。
	pvCmdMutexes    map[string]*sync.Mutex
	pvCmdMutexGuard sync.Mutex // 保护 pvCmdMutexes 的懒创建
	// pvCancelWg 在途的"取消光伏限功率"任务（可能运行在模式切换的新任务 goroutine 内），
	// Shutdown 需等其收尾，避免进程退出时恢复满发命令只发了一半
	pvCancelWg sync.WaitGroup
	// pvEquipmentCache 光伏设备列表缓存（key=microgridMrid）
	pvEquipmentCache     map[string][]*tbaseequipment.TBaseEquipment
	pvEquipmentCacheTime map[string]time.Time
	pvEquipmentMutex     sync.RWMutex
	// pvLimSwitchIsYK 光伏限功率开关是否为遥控点（从配置文件读取，缓存避免重复读viper）
	pvLimSwitchIsYK bool
	// pvLimSwitchSkip 是否跳过光伏限功率开关(SE_LimCtl)控制（从配置文件读取）
	// true 时限功率/取消限功率都只下发 P_LimVal，不写开关，也不使用"开关已启用"中间态
	pvLimSwitchSkip bool
	// pvLimitEnabled 自平衡调控是否下发光伏限功率（配置 auto-balance.pv-limit-enabled，默认 true）
	// false 时自平衡完全不参与光伏限功率：不做档位判定、不下发限功率命令；
	// 若检测到本微网仍存在限功率记录（含重启从 Redis 恢复的待确认台），会先恢复满发并清除记录，
	// 避免关闭配置后光伏被永久压制在上一次的档位
	pvLimitEnabled bool
	// pvStageBudget 光伏阶段最长执行时长，从进入光伏阶段开始计时，超时即截止留待下轮
	pvStageBudget time.Duration
	// pvCmdInterval 光伏逐台下发时两台命令之间的等待间隔（0 表示不等待）
	pvCmdInterval time.Duration
	// cycleInterval 目标调控周期：本轮耗时不超过该值时严格按此周期执行，超过时实际周期被拉长
	cycleInterval time.Duration
	// storageSocSoftStates 各储能SOC软边界滞环状态机（仅自平衡储能调控路径使用）
	// 状态依赖上一周期结果实现滞环（进入90/20、退出82/28），避免SOC在临界点抖动反复闭锁
	// key=storageMrid, value=storageSocSoftNormal/storageSocSoftHigh/storageSocSoftLow
	storageSocSoftStates map[string]string
	socSoftMutex         sync.RWMutex
	// historyCh/historyWg 调控历史异步落库队列与单 worker（见 runHistoryWriter/saveHistory）
	historyCh chan *tautobalancehistory.TAutoBalanceHistory
	historyWg sync.WaitGroup
	natsCli   *message.NATSClient
	// processMrid 各微网当前关联的整体流程ID（黑启动等场景填入）
	processMrid      map[string]string
	processMridMutex sync.RWMutex
	// sessionMrid 各微网当前的自平衡段ID。StartWithProcess 时生成,Stop 时清空。
	// 用途:区分同一 processMrid 下多次自平衡段(重试场景:自平衡→并网失败→再自平衡)。
	sessionMrid      map[string]string
	sessionMridMutex sync.RWMutex
}

// newAutoBalanceService 创建自平衡服务实例
func newAutoBalanceService(srv srv_interface.Service) (srv_interface.AutoBalanceService, error) {
	redisCli, err := datasource.GetRedisManager().GetClient("DB0")
	if err != nil {
		return nil, fmt.Errorf("自平衡服务获取Redis客户端失败: %w", err)
	}
	ctrlSvc := controlService.GetControlService()
	if ctrlSvc == nil {
		return nil, fmt.Errorf("自平衡服务获取ControlService失败: 请先调用InitControlService完成初始化")
	}
	svcCtx, svcCancel := context.WithCancel(context.Background())
	client, err := message.GetNATSClient()
	if err != nil {
		log.Warnf("自平衡服务获取NATS客户端失败: %v，告警推送功能将不可用", err)
	}
	svc := &autoBalanceService{
		srv:                           srv,
		controllerService:             ctrlSvc,
		redisCli:                      redisCli,
		ctx:                           svcCtx,
		cancel:                        svcCancel,
		cancelFuncs:                   make(map[string]context.CancelFunc),
		doneFuncs:                     make(map[string]chan struct{}),
		states:                        make(map[string]AutoBalanceState),
		executing:                     make(map[string]bool),
		ledgerCache:                   make(map[string]float64),
		ledgerCacheTime:               make(map[string]time.Time),
		transformerPowerCache:         make(map[string]float64),
		transformerPowerCacheTime:     make(map[string]time.Time),
		modes:                         make(map[string]AutoBalanceMode),
		gridYxLostCount:               make(map[string]int),
		skipCount:                     make(map[string]int),
		pvLimitedDevices:              make(map[string]map[string]bool),
		pvSwitchEnabledDevices:        make(map[string]map[string]bool),
		pvReConfirmDevices:            make(map[string]map[string]bool),
		pvLimitedLevels:               make(map[string]map[string]int),
		pvFailCounts:                  make(map[string]map[string]int),
		pvCmdMutexes:                  make(map[string]*sync.Mutex),
		pvEquipmentCache:              make(map[string][]*tbaseequipment.TBaseEquipment),
		pvEquipmentCacheTime:          make(map[string]time.Time),
		pvLimSwitchIsYK:               getPVLimSwitchIsYK(),
		pvLimSwitchSkip:               getPVLimSwitchSkip(),
		pvLimitEnabled:                getPVLimitEnabled(),
		pvStageBudget:                 getPVStageBudget(),
		pvCmdInterval:                 getPVCmdInterval(),
		cycleInterval:                 getCycleInterval(),
		autoRecoverOnRestart:          getAutoRecoverOnRestart(),
		ignoreGridStatusInAutoBalance: getIgnoreGridStatusInAutoBalance(),
		recoverStartupDelay:           getRecoverStartupDelay(),
		storageSocSoftStates:          make(map[string]string),
		natsCli:                       client,
		historyCh:                     make(chan *tautobalancehistory.TAutoBalanceHistory, 64),
		processMrid:                   make(map[string]string),
		sessionMrid:                   make(map[string]string),
	}

	// 打印实际生效的下发时间参数，便于现场核对（配置项较多且互相约束）
	svc.logControlConfig()

	// 启动定时清理缓存的 goroutine，防止已下线设备的缓存永久残留
	go svc.startCacheCleaner()
	// 启动调控历史单 worker 异步落库（Shutdown 时统一 flush）
	svc.historyWg.Add(1)
	go svc.runHistoryWriter()

	// 从 Redis 恢复上次运行残留的光伏限功率记录（进程重启后继续跟踪）
	go svc.recoverPanicSafe(func() { svc.restorePVLimitedDevices() })
	// 从 Redis 恢复"开关已启用"中间态（进程重启后避免重复下发第一步开关命令）
	// 跳过开关控制时不使用该中间态，不恢复，避免残留中间态干扰本轮分类
	if !svc.pvLimSwitchSkip {
		go svc.recoverPanicSafe(func() { svc.restorePVSwitchEnabledDevices() })
	}

	// 服务启动时按并网点状态自动恢复各微网的自平衡/SOC维护服务（需配置 AutoRecoverOnRestart=true）
	go svc.recoverPanicSafe(func() { svc.recoverMicrogridsOnStartup(svc.ctx) })

	return svc, nil
}

// logControlConfig 打印实际生效的下发时间参数与互相约束，便于现场核对。
// 只做告警不做拒绝启动：调控周期允许被本轮耗时拉长，属于设计内行为。
func (s *autoBalanceService) logControlConfig() {
	mode := "sequential(逐台单点下发)"
	if s.pvLimSwitchSkip {
		log.Infof("自平衡下发配置: 光伏跳过开关控制=是(仅下发P_LimVal), 模式=%s, 单点等待=%v, 光伏阶段预算=%v, 调控周期=%v",
			mode, pvPointWaitTimeoutSec*time.Second, s.pvStageBudget, s.cycleInterval)
	} else {
		log.Infof("自平衡下发配置: 光伏跳过开关控制=否(开关+功率两步, 开关为%s), 模式=%s, 单点等待=%v, 光伏阶段预算=%v, 调控周期=%v",
			map[bool]string{true: "遥控点", false: "设点点"}[s.pvLimSwitchIsYK],
			mode, pvPointWaitTimeoutSec*time.Second, s.pvStageBudget, s.cycleInterval)
	}
	log.Infof("调控周期语义: 本轮耗时<=%v 时严格按该周期执行; 超过时实际周期=本轮耗时+%v(不丢轮)", s.cycleInterval, minCycleGap)

	log.Infof("光伏逐台下发间隔: %v(0 表示不等待; 限功率与取消限功率共用; 限功率路径的间隔计入阶段预算, 台数多时需同步调大 pv-stage-budget-sec)", s.pvCmdInterval)

	// 预算与周期的可行性提示：储能阶段不受预算约束，需额外留出储能耗时与决策耗时
	if s.pvStageBudget > s.cycleInterval {
		log.Warnf("光伏阶段预算(%v)大于调控周期(%v)：本轮必然超周期，实际周期将被拉长；"+
			"如需保持周期稳定，请调小 auto-balance.control.pv-stage-budget-sec", s.pvStageBudget, s.cycleInterval)
	}
}

// Shutdown 释放服务后台资源（停止缓存清理定时器等），供上层优雅关停时调用
// cancel 触发 runHistoryWriter 排空队列，等待历史记录全部落库后再返回
func (s *autoBalanceService) Shutdown() {
	if s.cancel != nil {
		s.cancel()
	}

	// 等待全部微网 run goroutine 退出（带超时兜底）
	s.mutex.Lock()
	var dones []chan struct{}
	for _, done := range s.doneFuncs {
		dones = append(dones, done)
	}
	// 清理状态，避免 Shutdown 后外部还能查到旧状态
	s.cancelFuncs = make(map[string]context.CancelFunc)
	s.doneFuncs = make(map[string]chan struct{})
	s.modes = make(map[string]AutoBalanceMode)
	s.states = make(map[string]AutoBalanceState)
	s.mutex.Unlock()

	for _, done := range dones {
		s.waitGoroutineExit(done, "shutdown")
	}

	// 等待在途的"取消光伏限功率"任务收尾：它可能跑在模式切换的新任务 goroutine 里，
	// 上面等 done 只有 5s 上限，而逐台恢复满发可能持续更久。恢复满发是安全动作，
	// 停机时尽量发完；取消不可中断，超时后放行，残留记录由下次启动的 Redis 恢复兜底。
	cancelDone := make(chan struct{})
	go func() {
		s.pvCancelWg.Wait()
		close(cancelDone)
	}()
	select {
	case <-cancelDone:
	case <-time.After(PVCancelShutdownWaitTimeout):
		log.Warnf("自平衡服务关停: 取消光伏限功率任务在%v内未完成,放行退出(残留记录将由下次启动恢复)",
			PVCancelShutdownWaitTimeout)
	}

	s.historyWg.Wait()
}

// publishAutoBalanceAlarm 推送自平衡服务告警消息到 NATS
func (s *autoBalanceService) publishAutoBalanceAlarm(microgridMrid, desc string, switchEntity *tbaseequipment.TBaseEquipment) {
	if s.natsCli == nil {
		return
	}
	if switchEntity == nil {
		log.Warnf("自平衡服务告警推送:微网%s未查询到并网开关设备,跳过告警推送", microgridMrid)
		return
	}
	alarmMsg := alarm_mq.NewAlarmMessagePushInfo()
	alarmMsg.Source = "autoBalance"
	alarmMsg.Code = "alarmEvent"
	alarmMsg.Time = time.Now().UnixMilli()
	data := &alarm_mq.AlarmData{
		StationMrid:   switchEntity.StationMrid,
		MridType:      1, // 遥信
		Mrid:          switchEntity.Mrid + ":autoBalance",
		AlarmType:     1, // 一般告警
		AlarmValue:    1, // 告警激活
		AlarmLevel:    1, // 高级别
		EquipmentMrid: switchEntity.Mrid,
		EquipmentName: switchEntity.Name,
		MeasureType:   10007, // 异常信号
		Desc:          desc,
		AlarmSaveFlag: 1,
		PublishFlag:   1,
		Time:          time.Now().UnixMilli(),
	}
	if switchEntity.SubregionMrid != nil {
		data.SubregionMrid = *switchEntity.SubregionMrid
	}
	if switchEntity.FeederMrid != nil {
		data.FeederMrid = *switchEntity.FeederMrid
	}
	if switchEntity.RadioAreaMrid != nil {
		data.RadioAreaMrid = *switchEntity.RadioAreaMrid
	}
	if switchEntity.EquipmentType != nil {
		data.EquipmentType = int(*switchEntity.EquipmentType)
	}
	if switchEntity.EquipmentSmalltype != nil {
		data.EquipmentSmalltype = int(*switchEntity.EquipmentSmalltype)
	}
	alarmMsg.Data = data
	if !utils.NatsPublishJSON(s.natsCli, ZNYFKAlarmMessageRev, alarmMsg) {
		log.Errorf("自平衡服务告警推送失败: microgrid=%s, desc=%s", microgridMrid, desc)
	}
}

// recoverPanicSafe 兜底捕获后台任务 panic，避免单个 goroutine 异常影响整个服务
func (s *autoBalanceService) recoverPanicSafe(fn func()) {
	defer func() {
		if r := recover(); r != nil {
			log.Errorf("自平衡服务后台任务panic: %v", r)
		}
	}()
	fn()
}

// MarkBSState 持久化黑启动状态机当前稳态，用于服务重启时按此恢复各微网服务。
// 由 mqtthandler/subscribers.go 的 5 个状态机转移调用:
//   - 稳态(OffGrid+Finish / OnGrid+Finish / OnGrid+Failure) 调 Start/StartGridSOCMaintenance 成功后传入对应 mode
//   - 过渡态(OffGrid+Start / OnGrid+Start) 传入 "" 清空记录
//
// 参数 mode 为 string(而非 AutoBalanceMode 类型)是因 srv_interface 不能依赖 service 包,见接口处说明。
// 同步实现 + 1s 超时：保证"调用方确认模式切换后立即可被读到"，宁可慢 1ms 也不丢记录。
// Redis 不可用时静默跳过（不影响主流程，恢复逻辑见 auto_balance_recovery.go）。
func (s *autoBalanceService) MarkBSState(microgridMrid string, mode string) {
	if s.redisCli == nil || s.redisCli.Client == nil {
		log.Warnf("自平衡服务: Redis 客户端为空，跳过 MarkBSState (mg=%s, mode=%s)", microgridMrid, mode)
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 1*time.Second)
	defer cancel()

	key := BSStateKeyPrefix + microgridMrid
	if mode == "" {
		// 过渡态: 清空记录
		if err := s.redisCli.Client.Del(ctx, key).Err(); err != nil {
			log.Warnf("自平衡服务: 清空黑启动稳态失败 (mg=%s, err=%v)", microgridMrid, err)
			return
		}
		log.Infof("[自平衡-黑启动协同] 微网%s黑启动稳态已清空(过渡态)", microgridMrid)
		return
	}

	// 仅接受已知稳态值，防止外部误传导致恢复时无法识别
	if mode != string(ModeAutoBalance) && mode != string(ModeGridSOCMaintenance) {
		log.Warnf("自平衡服务: MarkBSState 收到非稳态模式 (mg=%s, mode=%s), 忽略", microgridMrid, mode)
		return
	}

	if err := s.redisCli.Client.Set(ctx, key, mode, 0).Err(); err != nil {
		log.Warnf("自平衡服务: 持久化黑启动稳态失败 (mg=%s, mode=%s, err=%v)", microgridMrid, mode, err)
		return
	}
	log.Infof("[自平衡-黑启动协同] 微网%s黑启动稳态已记录: mode=%s", microgridMrid, mode)
}

// startCacheCleaner 定时清理过期缓存项（每天一次），ctx 取消时优雅退出
func (s *autoBalanceService) startCacheCleaner() {
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()
	for {
		select {
		case <-s.ctx.Done():
			log.Info("自平衡服务缓存清理定时任务已退出")
			return
		case <-ticker.C:
			s.cleanExpiredCache()
		}
	}
}

// cleanExpiredCache 扫描并删除所有过期的 capacityCache、powerCache 和 pvEquipmentCache 条目
func (s *autoBalanceService) cleanExpiredCache() {
	now := time.Now()

	s.ledgerMutex.Lock()
	var ledgerCleaned int
	for key, expire := range s.ledgerCacheTime {
		if now.After(expire) {
			delete(s.ledgerCache, key)
			delete(s.ledgerCacheTime, key)
			ledgerCleaned++
		}
	}
	s.ledgerMutex.Unlock()

	s.pvEquipmentMutex.Lock()
	var pvEquipmentCleaned int
	for mrid, expire := range s.pvEquipmentCacheTime {
		if now.After(expire) {
			delete(s.pvEquipmentCache, mrid)
			delete(s.pvEquipmentCacheTime, mrid)
			pvEquipmentCleaned++
		}
	}
	s.pvEquipmentMutex.Unlock()

	s.transformerPowerMutex.Lock()
	var transformerPowerCleaned int
	for mrid, expire := range s.transformerPowerCacheTime {
		if now.After(expire) {
			delete(s.transformerPowerCache, mrid)
			delete(s.transformerPowerCacheTime, mrid)
			transformerPowerCleaned++
		}
	}
	s.transformerPowerMutex.Unlock()

	if ledgerCleaned > 0 || pvEquipmentCleaned > 0 || transformerPowerCleaned > 0 {
		log.Debugf("储能自平衡服务:缓存清理完成, 清理台账字段缓存%d条, 光伏设备缓存%d条, 配变功率缓存%d条",
			ledgerCleaned, pvEquipmentCleaned, transformerPowerCleaned)
	}
}

// Start 启动指定微网的自平衡服务
func (s *autoBalanceService) Start(ctx context.Context, microgridMrid string) error {
	return s.startMicrogridService(ctx, microgridMrid, ModeAutoBalance, s.runCycle, "自平衡服务", nil)
}

// StartWithProcess 启动自平衡并登记所属整体流程（如黑启动）。
// processMrid 非空时，所有 saveHistory 落库的历史记录会自动带上该 ID，
// 便于后续按 process_mrid 查询这轮流程下的全部自平衡周期；
// processMrid 为空时与普通 Start 等价（人工触发/服务重启恢复等场景）。
//
// L3 状态持久化:sessionMrid 不再每次新生成,而是先查 t_auto_balance_history
//
//	按 process_mrid 维度查 t_auto_balance_history,GROUP BY session_mrid
//	取段维度最新一段(MAX(cycle_time) DESC);命中复用(续接同段),
//	未命中再 GenerateSnowflakeIDStr 生成新段。这样 service 异常重启后
//	任何 StartWithProcess 调用方(包括 autoRecoverOnRestart=false 时的手动 Start)
//	都能从 DB 续上 sessionMrid,前端按 sessionMrid 聚合的历史保持连续。
//
// 如需"显式控制 sessionMrid"(如重试场景主动开新段),调 StartWithProcessAndSession。
func (s *autoBalanceService) StartWithProcess(ctx context.Context, microgridMrid, processMrid string) error {
	s.setProcessMrid(microgridMrid, processMrid)
	s.setSessionMrid(microgridMrid, s.resolveSessionMrid(ctx, microgridMrid, processMrid))
	return s.Start(ctx, microgridMrid)
}

// StartWithProcessFreshSession 业务段切换场景专用:同 processMrid 主动切到新段(并网失败/离网成功/并网成功等),
//
//	强制 GenerateSnowflakeIDStr 生成新 sessionMrid,完全跳过 L3 续接。
//
// 与 StartWithProcess 的关键区别:
//
//   - StartWithProcess: 用于 service 异常重启恢复(auto_balance_recovery.go),业务段没变,
//     应续接老 sm 让前端按 sm 聚合的历史保持连续。
//   - StartWithProcessFreshSession: 用于业务主动段切换(订阅黑启动状态机步骤回调),业务段变了,
//     必须新 sm 让前端按 sm 聚合时看到"断点"——并网前自平衡 vs 并网失败后自平衡是不同段。
//
// sm 由方法内部统一生成,不接受外部传入,避免业务方误用。
func (s *autoBalanceService) StartWithProcessFreshSession(ctx context.Context, microgridMrid, processMrid string) error {
	s.setProcessMrid(microgridMrid, processMrid)
	sm := utils.GenerateSnowflakeIDStr()
	s.setSessionMrid(microgridMrid, sm)
	log.Infof("微网%s 业务段切换,强制新 sm=%s (同 pm 主动切段)", microgridMrid, sm)
	return s.Start(ctx, microgridMrid)
}

// StartWithProcessAndSession 显式控制 sessionMrid 的变体,跳过 L3 恢复。
// 用途:业务上需要"我指定一个新段 ID"时(如同 processMrid 下重试,
//
//	主动切到新段,旧段落库历史已结束),调本方法,sessionMrid 完全由调用方控制。
//
// sessionMrid 必须显式传入非空值(本方法不做 L3 兜底,避免业务意图被隐式覆盖)。
func (s *autoBalanceService) StartWithProcessAndSession(ctx context.Context, microgridMrid, processMrid, sessionMrid string) error {
	s.setProcessMrid(microgridMrid, processMrid)
	s.setSessionMrid(microgridMrid, sessionMrid)
	return s.Start(ctx, microgridMrid)
}

// resolveSessionMrid 解析 sessionMrid 来源:两层兜底命中复用 / 全未命中生成新 ID。
//
// 两层兜底链 (L1 → L3):
//
//	L1 本地内存: 此函数被 StartWithProcess/StartGridSOCMaintenanceWithProcess 首次登记 sm 时调用,
//	             此时 L1 一定为空,跳过(留给运行时调用的快速路径)。
//	L3 DB:       L1 未命中时查 t_auto_balance_history 同 pm 按 sm 分组的最新一段。
//	全无:        GenerateSnowflakeIDStr() 生成全新 sm,语义清晰。
//
// processMrid 用于过滤 L3 DB 查询(同 processMrid 续接,跨 processMrid 视为新流程新段)。
func (s *autoBalanceService) resolveSessionMrid(ctx context.Context, microgridMrid, processMrid string) string {
	// L1: 本地内存(本函数调用场景 L1 必空,跳过;保留以应对运行期罕见调用)
	if sm := s.getSessionMrid(microgridMrid); sm != "" {
		log.Infof("L1 命中: 微网%s 从内存续接 sm=%s", microgridMrid, sm)
		return sm
	}

	// L3: DB 查 t_auto_balance_history 同 pm 按 sm 分组的最新一段(restoreSessionMridFromDB 内部已做 pm 空短路)
	// 注:不带时间窗, pm 维度天然限制"该 pm 活跃期间"的数据;按 sm 分组避免"多段穿插"时命中非活跃段尾部
	if sm, found := s.restoreSessionMridFromDB(ctx, microgridMrid, processMrid); found {
		log.Infof("L3 命中: 微网%s 从 DB 续接 sm=%s", microgridMrid, sm)
		return sm
	}

	// 全未命中:生成新 sm
	sm := utils.GenerateSnowflakeIDStr()
	log.Infof("微网%s L1/L3 均未命中 sm,生成新 sm=%s", microgridMrid, sm)
	autoBalanceMridMiss.WithLabelValues("sm").Inc()
	return sm
}

// startMicrogridService 启动微网服务的公共逻辑，分三个阶段执行：
//  1. 持锁：幂等检查 + 取消旧任务 + 登记新任务（cancelFuncs/modes 原子更新）
//  2. 锁外：二次检查是否已被并发 Stop/StopGridSOCMaintenance 抢先
//  3. 启动新任务 goroutine，模式切换清理回调 onSwitch（如取消光伏限功率）作为该
//     goroutine 的第 0 步执行、位于 runFunc 之前：既保住"先清理、后调控"的命令时序，
//     又把数十秒的批量下发移出调用方线程（MQTT 按微网串行锁 / s.mutex / 对外 Start·Stop）
//
// onSwitch 仅在模式切换（检测到旧任务且模式不同）时执行，可为 nil。
// onSwitch 收到的 ctx 为该微网任务的 ctx：期间被 Stop 取消时应尽快收尾，
// 避免把"流程进行中必须保持"的光伏限功率又恢复成满发。
func (s *autoBalanceService) startMicrogridService(
	_ context.Context,
	microgridMrid string,
	mode AutoBalanceMode,
	runFunc func(context.Context, string),
	serviceName string,
	onSwitch func(context.Context),
) error {
	// 第一阶段：持锁内幂等检查、取消旧任务并登记新任务
	needOnSwitch := false
	var oldDone chan struct{}
	s.mutex.Lock()
	if cancel, exists := s.cancelFuncs[microgridMrid]; exists {
		if s.getModeLocked(microgridMrid) == mode {
			log.Warnf("微网%s的%s已在运行中", microgridMrid, serviceName)
			s.mutex.Unlock()
			return nil
		}
		log.Warnf("微网%s当前运行模式为%s，先停止再启动%s",
			microgridMrid, s.getModeLocked(microgridMrid), serviceName)
		cancel()
		oldDone = s.doneFuncs[microgridMrid]
		delete(s.cancelFuncs, microgridMrid)
		delete(s.doneFuncs, microgridMrid)
		s.clearModeLocked(microgridMrid)
		needOnSwitch = onSwitch != nil
	}
	// 父 ctx 统一使用服务级 s.ctx：微网服务只由 Shutdown() 决定生命周期，
	// 不再受上层传入 ctx（HTTP/MQTT 请求级）取消的连带影响。
	microCtx, cancel := context.WithCancel(s.ctx)
	done := make(chan struct{})
	s.cancelFuncs[microgridMrid] = cancel
	s.doneFuncs[microgridMrid] = done
	s.setModeLocked(microgridMrid, mode)
	s.mutex.Unlock()

	// 模式切换时先等待旧 goroutine 真正退出（done 关闭），再执行回调与启动新任务，
	// 消除"旧 goroutine 尚未结束即启动新任务"的隐式时序依赖。
	// 说明：此处在锁外等待，调用方（对外 Start/StartGridSOCMaintenance）不属于旧 run goroutine，
	// 旧 goroutine 仅需在退出路径上拿锁做清理（见 stopInternal），不会被本次等待阻塞，故不会死锁。
	if oldDone != nil {
		s.waitGoroutineExit(oldDone, microgridMrid)
	}

	// 第二阶段：二次检查，登记之后可能被并发 Stop/StopGridSOCMaintenance 抢先
	s.mutex.RLock()
	_, stillRegistered := s.cancelFuncs[microgridMrid]
	s.mutex.RUnlock()
	if !stillRegistered {
		// 已被并发停止：清除本方法登记的 done，避免通道残留（未启动 goroutine，无人 close）
		s.mutex.Lock()
		if cur, ok := s.doneFuncs[microgridMrid]; ok && cur == done {
			delete(s.doneFuncs, microgridMrid)
			close(done)
		}
		s.mutex.Unlock()
		log.Warnf("微网%s的%s在启动过程中被并发停止,本次启动已取消", microgridMrid, serviceName)
		return nil
	}

	// 第三阶段：启动新任务 goroutine —— onSwitch 作为第 0 步、runFunc 之前执行。
	// 位置关键：先于本轮任何限功率下发，因此"取消限功率"与"新任务限功率"的先后
	// 顺序与原同步版本一致（不会出现异步取消把新任务刚下发的限功率又撤销）；
	// 同时把数十秒的批量下发移出调用方线程，不再占住 MQTT 微网串行锁。
	go func() {
		defer close(done)
		if needOnSwitch {
			s.runModeSwitchCleanup(microCtx, microgridMrid, serviceName, onSwitch)
		}
		// 清理期间可能被 Stop：此时不应再启动新任务（原二次检查的窗口已覆盖到此处）
		if microCtx.Err() != nil {
			log.Warnf("微网%s的%s在模式切换清理期间被停止,本次启动已取消", microgridMrid, serviceName)
			return
		}
		runFunc(microCtx, microgridMrid)
	}()

	log.Infof("微网%s的%s已启动,调控周期: %v", microgridMrid, serviceName, s.cycleInterval)
	return nil
}

// runModeSwitchCleanup 执行模式切换清理回调（如取消光伏限功率）。
// 运行在新任务 goroutine 的第 0 步，故：
//   - 必须自带 panic 兜底，否则 panic 会直接终止整个进程；
//   - 计入 pvCancelWg，Shutdown 时等待其在途任务收尾（恢复满发是安全动作）；
//   - ctx 为该微网任务 ctx，被 Stop 取消后 cancelAllPVLimPower 会中止逐台下发，
//     避免延迟到"流程进行中要求保持受限"的阶段才把光伏恢复成满发。
func (s *autoBalanceService) runModeSwitchCleanup(ctx context.Context, microgridMrid, serviceName string, onSwitch func(context.Context)) {
	s.pvCancelWg.Add(1)
	defer s.pvCancelWg.Done()
	defer func() {
		if r := recover(); r != nil {
			log.Errorf("微网%s的%s模式切换清理回调异常退出(panic): %v\n堆栈:\n%s",
				microgridMrid, serviceName, r, string(debug.Stack()))
		}
	}()
	onSwitch(ctx)
}

// Stop 停止指定微网的自平衡服务（外部调用入口，等待 run goroutine 真正退出）
// 只停止调控，不取消光伏限功率：并网/离网流程进行中需保持光伏受限，
// 待流程成功（如并网成功）后由调用方显式调用 CancelPVLimPower 恢复光伏满发
func (s *autoBalanceService) Stop(microgridMrid string) {
	// 外部调用（MQTT 协同 / HTTP）不在 run goroutine 栈内，可安全等待其退出，
	// 确保调用返回后该微网不再有自平衡 goroutine 在运行。
	s.stopInternal(microgridMrid, "", false, true)
}

// stopNoWait 停止指定微网的自平衡服务，但不等待 run goroutine 退出。
// 仅供 run goroutine 内部（并网自检等主动停止场景）调用，避免等待自身造成死锁。
func (s *autoBalanceService) stopNoWait(microgridMrid string) {
	s.stopInternal(microgridMrid, "", false, false)
}

// StopGridSOCMaintenance 停止指定微网的并网SOC维护服务（外部调用入口，等待 run goroutine 真正退出）
// 仅当该微网当前运行模式为并网SOC维护时才会执行停止操作
func (s *autoBalanceService) StopGridSOCMaintenance(microgridMrid string) {
	// 外部调用不在 run goroutine 栈内，可安全等待其退出
	s.stopInternal(microgridMrid, ModeGridSOCMaintenance, true, true)
}

// stopGridSOCMaintenanceNoWait 停止并网SOC维护，但不等待 run goroutine 退出。
// 仅供并网SOC维护 run goroutine 内部（离网自检等主动停止场景）调用，避免等待自身死锁。
func (s *autoBalanceService) stopGridSOCMaintenanceNoWait(microgridMrid string) {
	s.stopInternal(microgridMrid, ModeGridSOCMaintenance, true, false)
}

// stopInternal 停止指定微网服务的核心逻辑。
// checkMode 为 true 时仅当当前模式等于 wantMode 才执行停止（StopGridSOCMaintenance 语义）；
// 为 false 表示任意模式都停止（Stop 语义），此时 wantMode 无意义。
// waitDone 为 true 时在锁外等待对应 run goroutine 关闭 done 后返回（超时兜底防无限阻塞）。
// 调用方必须确保：waitDone=true 时自身不属于该微网的 run goroutine，否则会等待自己而死锁。
func (s *autoBalanceService) stopInternal(microgridMrid string, wantMode AutoBalanceMode, checkMode, waitDone bool) {
	s.mutex.Lock()
	cancel, exists := s.cancelFuncs[microgridMrid]
	if !exists {
		// 兜底：无论是否存在都清除模式，防止状态不一致
		s.clearModeLocked(microgridMrid)
		s.mutex.Unlock()
		// 清理残留瞬态状态，避免 Stop/Start 后以上一轮状态起步
		s.clearMicrogridTransientState(microgridMrid)
		if checkMode {
			log.Warnf("微网%s的并网SOC维护未在运行", microgridMrid)
		} else {
			log.Warnf("微网%s的自平衡服务未在运行", microgridMrid)
		}
		// 注意：此处不再清理光伏限功率记录。流程进行中（如并网开始后、并网成功前）
		// 光伏仍处于限功率状态，清除记录会导致状态与实际不符；
		// 记录由 CancelPVLimPower 在流程成功后统一清理
		return
	}

	if checkMode && s.getModeLocked(microgridMrid) != wantMode {
		log.Warnf("微网%s当前运行模式为%s，不是并网SOC维护，不进行停止操作",
			microgridMrid, s.getModeLocked(microgridMrid))
		s.mutex.Unlock()
		return
	}

	// 记录停止前的模式，用于日志
	mode := s.getModeLocked(microgridMrid)

	// 取消该微网的调控周期，取走并删除其 done 通道（close 由 run goroutine 负责）
	done := s.doneFuncs[microgridMrid]
	cancel()
	delete(s.cancelFuncs, microgridMrid)
	delete(s.doneFuncs, microgridMrid)
	s.clearModeLocked(microgridMrid)
	// 重置状态为 Free，避免 GetState 返回旧状态
	s.setState(microgridMrid, Free)
	s.mutex.Unlock()

	if waitDone {
		s.waitGoroutineExit(done, microgridMrid)
	}

	// 清理 processMrid 登记：避免旧的流程ID漏到下一次人工触发（无 processMrid 的 Start）
	s.clearProcessMrid(microgridMrid)
	// 清理 sessionMrid 登记：避免旧的段ID漏到下一段自平衡
	s.clearSessionMrid(microgridMrid)

	// 清理残留瞬态状态，避免 Stop/Start 后以上一轮状态起步
	s.clearMicrogridTransientState(microgridMrid)

	// 注意：此处不再自动取消光伏限功率，光伏保持当前受限状态
	// 需要恢复光伏满发时，由调用方显式调用 CancelPVLimPower
	if checkMode {
		log.Infof("微网%s的并网SOC维护已停止", microgridMrid)
	} else {
		log.Infof("微网%s的自平衡服务已停止,停止前模式=%s,光伏限功率状态保持不变", microgridMrid, mode)
	}
}

// clearMicrogridTransientState 清理微网级别的瞬态计数与储能滞环状态，
// 在 Stop 后调用，避免重启后以上一轮残留状态起步。
func (s *autoBalanceService) clearMicrogridTransientState(microgridMrid string) {
	// 1. 清理并网遥信连续丢失计数
	s.gridYxMutex.Lock()
	delete(s.gridYxLostCount, microgridMrid)
	s.gridYxMutex.Unlock()

	// 2. 清理该微网下全部储能的SOC软边界滞环状态
	storages, err := s.getStorageEquipments(microgridMrid)
	if err != nil {
		log.Warnf("清理微网%s储能SOC软边界状态时查询储能设备失败: %v", microgridMrid, err)
		return
	}
	s.socSoftMutex.Lock()
	for _, st := range storages {
		if st != nil {
			delete(s.storageSocSoftStates, st.Mrid)
		}
	}
	s.socSoftMutex.Unlock()
}

// waitGoroutineExit 等待指定微网的 run goroutine 关闭 done 后返回。
// 加超时兜底：若 goroutine 异常卡死，也保证调用方不被无限阻塞（仍能继续后续流程）。
func (s *autoBalanceService) waitGoroutineExit(done chan struct{}, microgridMrid string) {
	if done == nil {
		return
	}
	select {
	case <-done:
		return
	case <-time.After(ServiceStopWaitTimeout):
		log.Warnf("微网%s的run goroutine在%v内未退出,停止操作已超时放行(可能残留短暂执行)",
			microgridMrid, ServiceStopWaitTimeout)
	}
}

// CancelPVLimPower 取消指定微网的光伏限功率（恢复光伏满发）
// 与 Stop 解耦：并网/离网流程进行中需保持光伏受限，流程成功后才调用本方法
func (s *autoBalanceService) CancelPVLimPower(microgridMrid string) {
	// 外部显式调用是安全动作（流程成功后恢复满发），不受任何任务 ctx 影响，必须跑完
	s.cancelAllPVLimPower(context.Background(), microgridMrid)
}

// GetState 获取指定微网的自平衡状态
func (s *autoBalanceService) GetState(microgridMrid string) string {
	s.stateMutex.RLock()
	defer s.stateMutex.RUnlock()
	if state, exists := s.states[microgridMrid]; exists {
		return string(state)
	}
	return string(Free)
}

// setState 设置指定微网的状态(内部方法)
func (s *autoBalanceService) setState(microgridMrid string, state AutoBalanceState) {
	s.stateMutex.Lock()
	defer s.stateMutex.Unlock()
	s.states[microgridMrid] = state
}

// setStateWithPrevious 原子性地获取旧状态并设置新状态,避免竞态条件
func (s *autoBalanceService) setStateWithPrevious(microgridMrid string, state AutoBalanceState) string {
	s.stateMutex.Lock()
	defer s.stateMutex.Unlock()
	oldState := string(Free)
	if old, exists := s.states[microgridMrid]; exists {
		oldState = string(old)
	}
	s.states[microgridMrid] = state
	return oldState
}

// TriggerCycle 手动触发一次调控周期，仅测试使用，不对外提供
func (s *autoBalanceService) TriggerCycle(microgridMrid string) {
	if !s.isRunning(microgridMrid) {
		log.Warnf("手动触发微网%s的调控周期失败:服务未运行", microgridMrid)
		return
	}
	log.Infof("手动触发微网%s的调控周期", microgridMrid)
	s.executeBalanceCycleWithGuard(microgridMrid)
}

// runCycle 定时循环执行自平衡调控
func (s *autoBalanceService) runCycle(ctx context.Context, microgridMrid string) {
	// L1 健康检查:pm/sm 必须非空,否则拒绝运行防止脏数据落库;失败则自动 Stop 释放资源
	if !s.checkSchedulerL1Health(microgridMrid) {
		log.Errorf("微网%s自平衡调度循环 L1 健康检查失败,自动停止", microgridMrid)
		s.Stop(microgridMrid)
		return
	}

	log.Infof("微网%s的自平衡定时任务已启动,目标调控周期%v(本轮耗时超过该值时实际周期被拉长)", microgridMrid, s.cycleInterval)

	// 立即执行一次调控；模式切换瞬间旧任务可能仍在执行而被守卫跳过，短时重试避免首个周期空窗
	start := time.Now()
	s.executeOnceWithRetry(ctx, microgridMrid)

	// 采用"执行后补偿等待"：以本轮开始时刻为基准补足到周期整点，
	// 保证本轮耗时不超过周期时，相邻两轮开始时刻的间隔严格等于 cycleInterval。
	for {
		if !s.waitNextCycle(ctx, start, microgridMrid) {
			log.Infof("微网%s的自平衡服务已完全停止(goroutine退出)", microgridMrid)
			return
		}
		start = time.Now()
		// 使用守卫机制确保同一微网不会并发执行调控周期
		s.executeBalanceCycleWithGuard(microgridMrid)
	}
}

// waitNextCycle 补偿等待到下一轮开始时刻，使调控周期在耗时未超限时严格成立。
// 本轮耗时 T <= cycleInterval 时等待 cycleInterval-T（相邻轮次开始时刻间隔恰为周期）；
// T > cycleInterval 时只保留 minCycleGap，实际周期被拉长但不会丢轮，并打印告警便于定位。
// 返回 false 表示 ctx 已取消，调用方应退出循环。
func (s *autoBalanceService) waitNextCycle(ctx context.Context, cycleStart time.Time, microgridMrid string) bool {
	elapsed := time.Since(cycleStart)
	wait := s.cycleInterval - elapsed
	if wait < minCycleGap {
		log.Warnf("微网%s本轮调控耗时%v已达到或超过目标周期%v,实际周期被拉长到约%v(如需保持周期稳定请调小光伏阶段预算)",
			microgridMrid, elapsed, s.cycleInterval, elapsed+minCycleGap)
		wait = minCycleGap
	}
	select {
	case <-ctx.Done():
		return false
	case <-time.After(wait):
		return true
	}
}

// executeBalanceCycleWithGuard 确保同一微网的调控周期不会并发执行。
// 返回是否实际执行了调控周期；被并发守卫跳过时返回 false，供启动后首次执行的重试判断（C1）。
// 跳过计数机制：当周期被跳过时累加 skipCount，仅用于告警定位（调控循环采用执行后补偿等待，
// 不会因单轮耗时超过周期而丢轮，因此不再依据 skipCount 延长触发间隔）。
func (s *autoBalanceService) executeBalanceCycleWithGuard(microgridMrid string) (executed bool) {
	s.execMutex.Lock()
	if s.executing[microgridMrid] {
		s.execMutex.Unlock()
		s.skipMutex.Lock()
		s.skipCount[microgridMrid]++
		cnt := s.skipCount[microgridMrid]
		s.skipMutex.Unlock()
		log.Warnf("微网%s的调控周期正在执行中,跳过本次触发(连续跳过%d次)", microgridMrid, cnt)
		if cnt >= SkipThreshold {
			log.Errorf("微网%s的调控周期连续跳过%d次,可能存在通信阻塞或异常", microgridMrid, cnt)
		}
		return false
	}
	s.executing[microgridMrid] = true
	s.execMutex.Unlock()

	defer func() {
		if r := recover(); r != nil {
			log.Errorf("微网%s调控周期发生panic: %v", microgridMrid, r)
		}
		s.execMutex.Lock()
		delete(s.executing, microgridMrid)
		s.execMutex.Unlock()

		// 把周期内可能已写入的运行态收敛回 Free，确保停止后状态不会残留为 Discharging/Charging/
		// GridSOCMaintenance/Fault 等运行态，保证 GetState 与停止态一致。
		if !s.isRunning(microgridMrid) {
			if cur := s.GetState(microgridMrid); cur != string(Free) {
				log.Warnf("微网%s调控周期执行期间服务已停止,将残留状态[%s]收敛回Free", microgridMrid, cur)
				s.setState(microgridMrid, Free)
			}
		}
	}()

	// 根据当前运行模式执行对应的调控逻辑。
	// 注意：模式切换时旧 goroutine 可能仍在执行，此处实时读取 mode 确保旧 goroutine
	// 在退出前若抢到一次执行，也会按新 mode 分派，配合 executing 守卫避免并发。
	mode := s.getMode(microgridMrid)
	log.Infof("微网%s当前运行模式:%s", microgridMrid, mode)
	switch mode {
	case ModeGridSOCMaintenance:
		s.executeGridSOCMaintenance(microgridMrid)
	default:
		s.executeBalanceCycle(microgridMrid)
	}
	// 周期执行成功，清零跳过计数
	s.skipMutex.Lock()
	delete(s.skipCount, microgridMrid)
	s.skipMutex.Unlock()
	return true
}

// executeOnceWithRetry 服务启动后的首次调控执行（C1）。
// 模式切换瞬间旧任务可能仍在执行（executing 置位中）而被并发守卫跳过，
// 这里最多重试3次（间隔1秒），避免新模式下首个调控周期空窗一个完整调控周期。
func (s *autoBalanceService) executeOnceWithRetry(ctx context.Context, microgridMrid string) {
	if s.executeBalanceCycleWithGuard(microgridMrid) {
		return
	}
	log.Warnf("微网%s的启动后首次调控被并发守卫跳过(旧任务可能仍在执行),开始短时重试", microgridMrid)
	for attempt := 1; attempt <= 3; attempt++ {
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Second):
		}
		if s.executeBalanceCycleWithGuard(microgridMrid) {
			return
		}
		log.Warnf("微网%s的启动后首次调控第%d次重试仍被跳过", microgridMrid, attempt)
	}
	log.Warnf("微网%s的启动后首次调控重试3次后仍被跳过,等待下个调度周期", microgridMrid)
}

// executeBalanceCycle 自平衡调控主流程
// 1. 对微网下全部光伏下发限功率档位（按系统加权SOC动态切换 80%非全限/0%全限，含滞环，见 storage-new-add.md）
// 2. 计算 TotalPower = Pt + Ps（配变总交换功率 + 储能总出力）
// 3. 死区控制：-3kW < TotalPower < +3kW 不调节
// 4. SOC软边界滞环预检查（进入90/20、退出82/28）+ 90%出力限制后下发储能控制命令
func (s *autoBalanceService) executeBalanceCycle(microgridMrid string) (stopReason string) {
	log.Infof("微网%s的储能自平衡服务正在执行调控周期...", microgridMrid)

	defer func() {
		if r := recover(); r != nil {
			log.Errorf("微网%s储能自平衡调控周期异常退出(panic): %v\n堆栈:\n%s", microgridMrid, r, string(debug.Stack()))
			return
		}
		if stopReason != "" {
			log.Infof("微网%s储能自平衡调控周期结束,原因:%s", microgridMrid, stopReason)
		}
	}()

	// 阶段1：并网遥信自检。若本轮需提前结束（遥信不可用/检测到已并网），
	// 停止/切换等处理在子函数内完成，主流程不再关心细节。
	if stopReason, exit := s.checkGridConnectionAndHandleExit(microgridMrid); exit {
		return stopReason
	}

	// 记录调控历史
	history := &tautobalancehistory.TAutoBalanceHistory{
		Mrid:          utils.GenerateSnowflakeIDStr(),
		MicrogridMrid: microgridMrid,
		CycleTime:     time.Now().Format("2006-01-02 15:04:05"),
		BalanceMode:   string(ModeAutoBalance),
	}

	// 1. 加载储能设备并过滤出健康设备（含额定容量统计；
	//    获取失败/无设备/无健康设备时已更新状态、写历史并返回结束原因）
	healthyStorages, stopReason, exit := s.loadHealthyStorages(microgridMrid, history)
	if exit {
		return stopReason
	}

	// 1.5 周期内只读一次健康储能SOC，供 SOC 守卫 / 光伏限功率 / eligible 筛选 / 控制下发 共用，
	// 保证同一周期内 4 个阶段看到的是同一份 SOC 数据（避免档位、闭锁、命令分别读到的 SOC 不一致
	// 误判），并节省 3 次 Redis 批量读取往返。
	socMap := s.getStorageSOCBatch(healthyStorages)

	// SOC 有效性守卫：光伏限功率档位由"系统加权SOC"决定，若任一健康储能SOC遥测无效，
	// 系统SOC即不可信（缺测台可能带偏整网SOC，导致光伏档位误判）。此时跳过本轮整个
	// 自平衡调控（光伏限功率与储能充放电均不执行），并推送告警点名无效储能。
	// 告警采用"每轮都发"，便于运维及时发现是哪个储能SOC异常。
	if invalidStorages := s.findInvalidSOCStorages(healthyStorages, socMap); len(invalidStorages) > 0 {
		history.PreviousState = s.setStateWithPrevious(microgridMrid, Free)
		history.TargetState = string(Free)
		var names []string
		for _, st := range invalidStorages {
			if st.Name != "" {
				names = append(names, fmt.Sprintf("%s(%s)", st.Name, st.Mrid))
			} else {
				names = append(names, st.Mrid)
			}
		}
		history.Remark = fmt.Sprintf("健康储能SOC无效,本轮跳过调控: %s", strings.Join(names, ","))
		s.saveHistory(history)
		log.Errorf("微网%s健康储能SOC无效,跳过本轮自平衡调控: %s", microgridMrid, strings.Join(names, ","))
		for _, st := range invalidStorages {
			s.publishAutoBalanceAlarm(microgridMrid,
				fmt.Sprintf("微网下储能%s SOC无效,本轮自平衡调控跳过", st.Name),
				st)
		}
		return fmt.Sprintf("健康储能SOC无效,跳过本轮调控: %s", strings.Join(names, ","))
	}

	// 2. 对微网下全部光伏按"系统加权SOC"下发限功率档位（先确认有健康储能才限功率）
	//    档位：80%非全限 / 0%全限；进入全限 SOC≥85%，全限下需 SOC≤80% 才恢复（滞环）；
	//    已按目标档位限功率的光伏跳过，档位切换时对该类光伏重发功率限制值；
	//    逐台单点串行下发，并受 auto-balance.control.pv-stage-budget-sec 约束，
	//    超预算即截止，剩余台留待下一轮补发（储能阶段不受该预算约束，会完整执行）
	if s.pvLimitEnabled {
		log.Infof("微网%s触发光伏限功率: 自平衡调控", microgridMrid)
	}
	s.limitPVPowerForBalanceCycle(microgridMrid, healthyStorages, socMap)

	// 3. 批量读取健康储能SOC并筛选可参与设备（SOC无效台自动挂网），同时得到平均SOC
	eligibleStorages, avgSOC := s.collectEligibleStorages(microgridMrid, healthyStorages, socMap)
	if len(eligibleStorages) == 0 {
		log.Warnf("微网%s无健康储能可参与调控,本轮全部挂网", microgridMrid)
		history.PreviousState = s.setStateWithPrevious(microgridMrid, Free)
		history.TargetState = string(Free)
		history.Remark = "无健康储能"
		s.saveHistory(history)
		stopReason = "无健康储能可参与调控"
		return
	}
	history.AvgSoc = avgSOC

	// 4. 批量读取储能/配变/光伏功率快照
	// TotalPower = Pt + Ps（配变总交换功率 + 储能总出力，正为放电，负为充电）
	totalStoragePower, transformerPower, totalPVPower, totalPower := s.collectBalancePowerSnapshot(microgridMrid, healthyStorages)
	history.TotalStoragePower = totalStoragePower
	// PowerDiff 配变总交换功率 Pt(自平衡核心判据)
	history.PowerDiff = transformerPower
	history.TotalPvPower = totalPVPower
	history.TotalLoadPower = transformerPower + totalStoragePower + totalPVPower

	// 5. 以配变交换功率 transformerPower 做死区/方向判定（避免把储能当前出力混入误差导致方向误判），
	// 死区内不调节（保持现状并写历史）并结束本轮；否则更新运行状态并返回目标控制功率
	targetState, controlPower, stopReason, exit := s.computeControl(microgridMrid, transformerPower, totalPower, avgSOC, history)
	if exit {
		return stopReason
	}

	// 6. 下发控制命令（逐台SOC软边界滞环检查 + 90%出力限制）
	// 并把 computeControl 可能已置位的运行态收敛回 Free，避免旧周期覆盖停止态
	if !s.isRunning(microgridMrid) {
		log.Warnf("微网%s储能自平衡调控期间服务已被停止,本轮中止命令下发与历史记录", microgridMrid)
		s.setState(microgridMrid, Free)
		return
	}
	commandResults := s.dispatchControlCommands(microgridMrid, eligibleStorages, controlPower, targetState, socMap)
	// 只有至少一台设备成功下发命令才记为已下发
	for _, result := range commandResults {
		if result.Success {
			history.CommandIssued = true
			break
		}
	}
	// 累加"真实下发的调控功率": 限额压缩 + SOC 闭锁后真正写到 PCS 的总功率
	var realControlPower float64
	for _, result := range commandResults {
		if result.Success {
			realControlPower += result.AllocatedPower
		}
	}
	history.RealControlPower = realControlPower

	// 7. 记录控制结果
	if resultJSON, err := json.Marshal(commandResults); err == nil {
		history.CommandResult = string(resultJSON)
	}
	// 下发完成后再次校验活性，避免检查后、落库前出现 Stop 空窗而追加过期历史
	if !s.isRunning(microgridMrid) {
		log.Warnf("微网%s储能自平衡调控期间服务已被停止,本轮历史不落库", microgridMrid)
		s.setState(microgridMrid, Free)
		return
	}
	s.saveHistory(history)
	stopReason = fmt.Sprintf("执行完成,当前状态=%s", targetState)
	return
}

// computeControl 储能自平衡的方向与目标功率计算：
// 死区判定（[-BalanceDeadband, +BalanceDeadband] 闭区间内不调节，保持现状并结束本轮）
// 方向判定（直接根据 Pt 符号决定放电/充电/空闲）+ 目标功率计算 + 原子更新运行状态。
// 返回 (目标状态, 目标控制功率, 停止原因, exit)；exit=true 表示本轮在死区内提前结束，无需下发命令。
func (s *autoBalanceService) computeControl(microgridMrid string, transformerPower, totalPower, avgSOC float64, history *tautobalancehistory.TAutoBalanceHistory) (targetState AutoBalanceState, controlPower float64, stopReason string, exit bool) {
	// 死区控制：-BalanceDeadband kW <= 配变交换功率 <= +BalanceDeadband kW 不调节
	// 不调节 = 保持现状，不下发任何控制命令，让储能维持当前出力
	// 边界(±BalanceDeadband)必须归入死区：若用开区间，Pt 恰好等于阈值时会落到下方
	// 方向判定，得到 Free 且 exit=false，进而在下发环节把全部合格储能的调控值写成 0，
	// 与"保持现状"的语义相反（整数遥测下恰好为 3.00 kW 是常见取值）。
	if transformerPower >= -BalanceDeadband && transformerPower <= BalanceDeadband {
		log.Infof("微网%s的储能自平衡 配变交换功率=%.2f kW在死区[%.0f,%.0f]内，不调节，保持现状", microgridMrid, transformerPower, -BalanceDeadband, BalanceDeadband)
		history.PreviousState = s.setStateWithPrevious(microgridMrid, Free)
		history.TargetState = string(Free)
		history.Remark = fmt.Sprintf("死区不调节: 配变交换功率=%.2f", transformerPower)
		s.saveHistory(history)
		return Free, 0, fmt.Sprintf("死区不调节:配变交换功率=%.2f", transformerPower), true
	}

	// 方向判定：以配变交换功率符号决定调控方向
	// 配变功率>上死区 → 微网下网/缺电偏多，储能放电补缺口；<下死区 → 微网倒送/富余偏多，储能充电消纳
	// 单台SOC兼容性由 dispatchControlCommands 逐台处理
	if transformerPower > BalanceDeadband {
		targetState = Discharging
		controlPower = totalPower
		log.Infof("微网%s的储能自平衡 放电模式: 配变交换功率=%.2f kW, 储能目标出力=%.2f kW, 平均SOC=%.2f%%", microgridMrid, transformerPower, totalPower, avgSOC)
	} else if transformerPower < -BalanceDeadband {
		targetState = Charging
		controlPower = totalPower
		log.Infof("微网%s的储能自平衡 充电模式: 配变交换功率=%.2f kW, 储能目标出力=%.2f kW, 平均SOC=%.2f%%", microgridMrid, transformerPower, totalPower, avgSOC)
	} else {
		// 死区改为闭区间后，正常数值不可能进入本分支；仅用于收口 NaN 等非数值异常
		// （NaN 与任何数比较都为 false，会一路漏到这里）。绝不能让异常 Pt 以
		// "空闲模式 + exit=false" 继续下发，否则储能的调控值会被强制写成 0。
		log.Warnf("微网%s的储能自平衡 配变交换功率=%.2f kW 非法(非数值)，本轮不调节", microgridMrid, transformerPower)
		history.PreviousState = s.setStateWithPrevious(microgridMrid, Free)
		history.TargetState = string(Free)
		history.Remark = fmt.Sprintf("配变交换功率非法:%.2f", transformerPower)
		s.saveHistory(history)
		return Free, 0, fmt.Sprintf("配变交换功率非法:%.2f", transformerPower), true
	}

	// 更新状态(原子操作:记录旧状态并设置新状态)
	history.PreviousState = s.setStateWithPrevious(microgridMrid, targetState)
	history.TargetState = string(targetState)
	history.TotalControlPower = controlPower
	return targetState, controlPower, "", false
}

// collectEligibleStorages 批量读取健康储能SOC，筛选本轮可参与调控的设备：
// 单台SOC数据无效时挂网并跳过；返回可参与设备列表与平均SOC（供历史记录与日志）。
// SOC无效台统一收集后走一次 sendStorageControlCommandBatch 批量下发，避免每台一次下发请求。
func (s *autoBalanceService) collectEligibleStorages(microgridMrid string, healthyStorages []*tbaseequipment.TBaseEquipment, socMap map[string]float64) (eligibleStorages []*tbaseequipment.TBaseEquipment, avgSOC float64) {
	var hangupStorages []*tbaseequipment.TBaseEquipment
	validCount := 0
	for _, storage := range healthyStorages {
		if storage == nil {
			continue
		}
		soc := socMap[storage.Mrid]
		if soc < 0 {
			log.Warnf("微网%s储能%s SOC数据无效,本轮挂网", microgridMrid, storage.Mrid)
			hangupStorages = append(hangupStorages, storage)
			continue
		}
		eligibleStorages = append(eligibleStorages, storage)
		avgSOC += soc
		validCount++
	}
	if validCount > 0 {
		avgSOC /= float64(validCount)
	}

	// SOC无效台统一批量挂网（单请求一次下发），失败逐台记录但不影响正常台调控
	if len(hangupStorages) > 0 {
		items := make([]storageCmdItem, 0, len(hangupStorages))
		for _, st := range hangupStorages {
			if st == nil {
				continue
			}
			items = append(items, storageCmdItem{MRID: st.Mrid + ":" + StoragePowerCmd, power: 0, state: Free})
		}
		batchResults := s.sendStorageControlCommandBatch(items)
		for _, st := range hangupStorages {
			if st == nil {
				continue
			}
			if batchResults[st.Mrid+":"+StoragePowerCmd] {
				log.Infof("微网%s储能%s SOC无效,已设0挂网成功", microgridMrid, st.Mrid)
			} else {
				log.Errorf("微网%s储能%s SOC无效挂网失败,继续处理其余设备", microgridMrid, st.Mrid)
			}
		}
	}
	return eligibleStorages, avgSOC
}

// collectBalancePowerSnapshot 批量读取储能/配变/光伏功率快照。
// 返回 (储能总出力Ps, 配变总交换功率Pt, 总光伏功率Pv, TotalPower=Pt+Ps)。
func (s *autoBalanceService) collectBalancePowerSnapshot(microgridMrid string, healthyStorages []*tbaseequipment.TBaseEquipment) (totalStoragePower, transformerPower, totalPVPower, totalPower float64) {
	powerMap := s.getStoragePowerBatch(healthyStorages)
	for _, st := range healthyStorages {
		if st != nil {
			totalStoragePower += powerMap[st.Mrid]
		}
	}
	transformerPower = s.calculateTotalTransformerPower(microgridMrid)
	totalPVPower, _ = s.calculateTotalPVPower(microgridMrid)
	totalPower = transformerPower + totalStoragePower
	log.Infof("微网%s自平衡功率采集: 储能总出力=%.2f kW, 配变总交换功率=%.2f kW, 总光伏=%.2f kW, TotalPower=%.2f kW",
		microgridMrid, totalStoragePower, transformerPower, totalPVPower, totalPower)
	return totalStoragePower, transformerPower, totalPVPower, totalPower
}

// checkGridConnectionAndHandleExit 阶段1：并网遥信自检，自平衡任务停止并切换为并网SOC维护
// 防止状态不一致（如现场从离网切到并网但未收到停止自平衡指令）
// 返回 (stopReason, exit)：exit=true 表示本轮调控应立即结束，主流程无需继续
// 注意：检测到已并网时，本方法会同时完成两件事：
//  1. 停止当前自平衡任务（stopNoWait + 恢复光伏满发）；
//  2. 自动启动并网SOC维护（StartGridSOCMaintenance），确保并网后储能SOC有人维护
//
// StartGridSOCMaintenance 幂等：模式相同时直接返回，不会与正常并网流程重复启动。
func (s *autoBalanceService) checkGridConnectionAndHandleExit(microgridMrid string) (stopReason string, exit bool) {
	// 配置开启：现场并网开关无法实际动作（长期合位），调控期间忽略并网点状态。
	// 直接放行本轮调控，避免"检测到合闸"切换 SOC 维护、"遥信不可用"停止自平衡。
	// 仅作用于自平衡自身运行期，并网SOC维护自检与黑启动判断不受影响。
	if s.ignoreGridStatusInAutoBalance {
		s.gridYxMutex.Lock()
		delete(s.gridYxLostCount, microgridMrid)
		s.gridYxMutex.Unlock()
		log.Debugf("微网%s已配置忽略并网点状态(ignore-grid-status-in-auto-balance=true),本轮调控跳过并网点自检", microgridMrid)
		return "", false
	}
	connected, reliable, switchEntity := s.checkGridConnection(microgridMrid)
	if !reliable {
		s.gridYxMutex.Lock()
		s.gridYxLostCount[microgridMrid]++
		cnt := s.gridYxLostCount[microgridMrid]
		s.gridYxMutex.Unlock()
		log.Errorf("微网%s并网开关遥信不可用(连续%d次),本轮不调控", microgridMrid, cnt)
		if cnt >= GridYxLostStopThreshold {
			// PreviousState 须在 Stop() 重置状态为 Free 前读取
			prevState := s.GetState(microgridMrid)
			// SessionMrid 必须在 stopNoWait 之前先取：stopInternal 内部 line 776 clearSessionMrid
			// 会清掉登记,导致 saveHistory 自动推断 (line 2329 getSessionMrid) 拿不到,DB 写空。
			sessionMrid := s.getSessionMrid(microgridMrid)
			// 本函数运行在 run goroutine 栈内，必须用 NoWait 变体避免等待自身退出而死锁
			s.stopNoWait(microgridMrid)
			// 遥信不可用无法判断运行状态，按安全侧恢复光伏满发，避免光伏长期受限
			log.Infof("微网%s触发取消光伏限功率: 并网遥信连续%d次不可用, 无法判断运行状态, 按安全侧恢复光伏满发", microgridMrid, cnt)
			s.CancelPVLimPower(microgridMrid)
			// 记录自动停止事件，保证运维追溯连续
			s.saveHistory(&tautobalancehistory.TAutoBalanceHistory{
				Mrid:          utils.GenerateSnowflakeIDStr(),
				MicrogridMrid: microgridMrid,
				CycleTime:     time.Now().Format("2006-01-02 15:04:05"),
				PreviousState: prevState,
				TargetState:   string(Free),
				BalanceMode:   string(ModeAutoBalance),
				SessionMrid:   sessionMrid,
				Remark:        fmt.Sprintf("并网遥信连续%d次不可用,自平衡服务自动停止并恢复光伏满发", cnt),
			})
			switchName := ""
			if switchEntity != nil {
				switchName = switchEntity.Name
			}
			s.publishAutoBalanceAlarm(microgridMrid, fmt.Sprintf("%s并网遥信连续%d次不可用,自平衡服务自动停止并恢复光伏满发", switchName, cnt), switchEntity)
		}
		return fmt.Sprintf("并网遥信不可用(连续%d次)", cnt), true
	}
	s.gridYxMutex.Lock()
	delete(s.gridYxLostCount, microgridMrid)
	s.gridYxMutex.Unlock()
	if connected {
		log.Warnf("微网%s检测到已并网,自平衡服务已停止,切换为并网SOC维护", microgridMrid)
		// PreviousState 须在 Stop() 重置状态为 Free 前读取
		prevState := s.GetState(microgridMrid)
		// SessionMrid 必须在 stopNoWait 之前先取：stopInternal 内部 line 776 clearSessionMrid
		// 会清掉登记,导致 saveHistory 自动推断 (line 2329 getSessionMrid) 拿不到,DB 写空。
		sessionMrid := s.getSessionMrid(microgridMrid)
		// ProcessMrid 同理须在 stopNoWait 之前先取：stopInternal 的 clearProcessMrid 会清空登记，
		// 而拉起 SOC 维护必须走 WithProcess 入口（runGridSOCMaintenance 的 L1 健康检查要求 pm/sm 非空），
		// 用普通 Start 会被 L1 检查拒绝——一启动即自杀。
		processMrid := s.getProcessMrid(microgridMrid)
		// 本函数运行在 run goroutine 栈内，必须用 NoWait 变体避免等待自身退出而死锁
		s.stopNoWait(microgridMrid)
		// 已并网说明大电网可支撑，恢复光伏满发
		log.Infof("微网%s触发取消光伏限功率: 检测到已并网, 恢复光伏满发", microgridMrid)
		s.CancelPVLimPower(microgridMrid)
		// 兜底：若"并网成功"消息丢失(MQTT丢包等)，本自检是唯一的并网感知途径。
		// 此时仅停止自平衡会导致储能SOC长期无人维护，故在此主动切换为并网SOC维护。
		// FreshSession：检测到并网 = 进入新业务段（与黑启动消息路径 bqs_on_grid_finish 一致），
		// 强制新 sm，前端按 sm 聚合时不会把"离网自平衡段"和"并网SOC维护段"混为一段。
		// 注意：WithProcess 变体内部父 ctx 统一取自服务级 s.ctx，不再依赖此处传入的 ctx；
		// stopNoWait 已 cancel 并移除当前自平衡任务，故 startMicrogridService 不会再等待旧任务，
		// 在此（run goroutine 栈内）直接切换模式是安全的，不会等待自身退出。
		if processMrid != "" {
			if err := s.StartGridSOCMaintenanceWithProcessFreshSession(context.Background(), microgridMrid, processMrid); err != nil {
				log.Errorf("微网%s检测到已并网后启动并网SOC维护失败: %v", microgridMrid, err)
			} else {
				// 同步黑启动稳态记录: 与黑启动消息路径(bqs_on_grid_finish)保持一致, 保证服务重启时按此恢复
				s.MarkBSState(microgridMrid, string(ModeGridSOCMaintenance))
			}
		} else {
			// pm 为空说明当前自平衡不是经 StartWithProcess 入口启动的(理论被 L1 检查拦截,防御性分支)
			log.Errorf("微网%s检测到已并网,但 processMrid 为空,无法以 WithProcess 入口切换并网SOC维护,"+
				"仅停止自平衡;请人工触发或检查启动入口", microgridMrid)
		}
		// 记录自动停止/切换事件，保证运维追溯连续
		s.saveHistory(&tautobalancehistory.TAutoBalanceHistory{
			Mrid:          utils.GenerateSnowflakeIDStr(),
			MicrogridMrid: microgridMrid,
			CycleTime:     time.Now().Format("2006-01-02 15:04:05"),
			PreviousState: prevState,
			TargetState:   string(Free),
			BalanceMode:   string(ModeAutoBalance),
			SessionMrid:   sessionMrid,
			Remark:        "检测到已并网,自平衡服务自动停止并切换为并网SOC维护",
		})
		// connected=true ⇒ reliable=true ⇒ switchEntity 必不为 nil（checkGridConnection 仅在查询到设备且遥信完整时返回 reliable=true）
		s.publishAutoBalanceAlarm(microgridMrid, fmt.Sprintf("检测到%s状态已并网,自平衡服务自动停止并切换为并网SOC维护", switchEntity.Name), switchEntity)
		return "检测到已并网", true
	}
	return "", false
}

// checkGridConnection 检查微网并网状态
// 返回 (是否并网, 遥信是否可信)
// 开关查不到/遥信无数据/quality无效 → connected=false, reliable=false
// value==1 → connected=true, reliable=true（并网）
// 其余 → connected=false, reliable=true（离网）
func (s *autoBalanceService) checkGridConnection(microgridMrid string) (connected, reliable bool, switchEntity *tbaseequipment.TBaseEquipment) {
	err := s.srv.Store().GetGORMDB().
		Where("power_area_mrid = ?", microgridMrid).
		Where("equipment_type = ?", GridSwitchEquipmentType).
		Where("aggregate = ?", 1).
		First(&switchEntity).Error
	if err != nil || switchEntity == nil || switchEntity.Mrid == "" {
		log.Warnf("储能自平衡服务:未查询到微网%s的并网开关设备", microgridMrid)
		return false, false, nil
	}

	yxKey := fmt.Sprintf("%s%s:%s", common_config.T_DT_YX, switchEntity.Mrid, GridSwitchPosTag)
	yxData, err := s.pipGetData([]string{yxKey})
	if err != nil || yxData == nil {
		log.Warnf("储能自平衡服务:读取微网%s并网开关遥信失败", microgridMrid)
		return false, false, switchEntity
	}

	data, ok := yxData[yxKey]
	if !ok || data == nil {
		log.Warnf("储能自平衡服务:微网%s并网开关遥信无数据", microgridMrid)
		return false, false, switchEntity
	}

	// 检查通信质量(quality=1表示数据有效)
	if quality, ok := data["quality"]; ok {
		if cast.ToInt(quality) != 1 {
			log.Warnf("储能自平衡服务:微网%s并网开关遥信数据无效,quality=%s",
				microgridMrid, quality)
			return false, false, switchEntity
		}
	} else {
		log.Warnf("储能自平衡服务:微网%s并网开关遥信缺少quality字段", microgridMrid)
		return false, false, switchEntity
	}

	// 读取遥信值: 1=合闸(并网),其他=分闸(离网)
	val, ok := data["value"]
	if !ok {
		log.Warnf("储能自平衡服务:微网%s并网开关遥信缺少value字段,数据不完整", microgridMrid)
		return false, false, switchEntity
	}

	if cast.ToInt(val) == 1 {
		log.Warnf("储能自平衡服务:微网%s并网开关%s处于合闸状态(并网)", microgridMrid, switchEntity.Name)
		return true, true, switchEntity
	}

	log.Warnf("储能自平衡服务:微网%s并网开关%s处于分闸状态(离网)", microgridMrid, switchEntity.Name)
	return false, true, switchEntity
}

// getStorageEquipments 获取所有储能设备
func (s *autoBalanceService) getStorageEquipments(microgridMrid string) ([]*tbaseequipment.TBaseEquipment, error) {
	var storages []*tbaseequipment.TBaseEquipment
	storageType := equipment_type_enum.STORAGE.GetEquipmentTypeLabel()

	err := s.srv.Store().GetGORMDB().
		Where("equipment_type = ?", storageType).
		Where("power_area_mrid = ?", microgridMrid).
		Find(&storages).Error
	if err != nil {
		return nil, fmt.Errorf("query storage equipments failed: %w", err)
	}

	return storages, nil
}

// filterHealthyStorages 过滤出健康的储能设备
// 全部储能故障遥信一次批量读取（单次 Redis 往返），不再逐台各读一次。
func (s *autoBalanceService) filterHealthyStorages(storages []*tbaseequipment.TBaseEquipment) []*tbaseequipment.TBaseEquipment {
	faultSet := s.collectStorageFaultSet(storages)

	healthy := make([]*tbaseequipment.TBaseEquipment, 0, len(storages))
	for _, storage := range storages {
		if storage == nil {
			log.Warn("储能自平衡服务:储能设备指针为nil,跳过")
			continue
		}
		// 通过故障遥信判定设备是否故障
		if faultSet[storage.Mrid] {
			log.Warnf("储能自平衡服务 储能设备%s处于故障状态，跳过", storage.Mrid)
			continue
		}
		healthy = append(healthy, storage)
	}

	return healthy
}

// loadHealthyStorages 储能设备加载与健康过滤的统一入口（供储能自平衡与并网SOC维护共用）：
// 获取全部储能 → 统计总额定容量/总数 → 批量过滤健康设备（故障遥信单次批量读取）。
// 获取失败/未找到设备/无健康设备时按既有策略更新状态、写历史，并返回结束原因供上层结束本轮。
// 返回 (健康设备列表, 结束原因, 是否提前结束)；exit=false 时 healthyStorages 长度>0。
func (s *autoBalanceService) loadHealthyStorages(microgridMrid string, history *tautobalancehistory.TAutoBalanceHistory) (healthyStorages []*tbaseequipment.TBaseEquipment, stopReason string, exit bool) {
	storages, err := s.getStorageEquipments(microgridMrid)
	if err != nil {
		log.Errorf("微网%s加载储能设备列表失败: %v", microgridMrid, err)
		history.PreviousState = s.setStateWithPrevious(microgridMrid, Fault)
		history.TargetState = string(Fault)
		history.Remark = fmt.Sprintf("获取储能设备失败: %v", err)
		s.saveHistory(history)
		return nil, fmt.Sprintf("获取储能设备失败:%v", err), true
	}

	// 计算储能总额定容量
	var totalRatedCapacity float64
	for _, st := range storages {
		if st != nil {
			totalRatedCapacity += s.parseLedgerFloat(st, "RatedCapacity")
		}
	}
	history.TotalRatedCapacity = totalRatedCapacity
	history.TotalStorageCount = len(storages)

	if len(storages) == 0 {
		log.Warnf("微网%s未找到储能设备", microgridMrid)
		history.PreviousState = s.setStateWithPrevious(microgridMrid, Free)
		history.TargetState = string(Free)
		history.Remark = "未找到储能设备"
		s.saveHistory(history)
		return nil, "未找到储能设备", true
	}

	healthyStorages = s.filterHealthyStorages(storages)
	if len(healthyStorages) == 0 {
		log.Warnf("微网%s未找到健康的储能设备", microgridMrid)
		history.PreviousState = s.setStateWithPrevious(microgridMrid, Fault)
		history.TargetState = string(Fault)
		history.Remark = "未找到健康的储能设备"
		s.saveHistory(history)
		return nil, "未找到健康的储能设备", true
	}
	history.HealthyStorageCount = len(healthyStorages)
	return healthyStorages, "", false
}

// collectStorageFaultSet 一次批量读取全部储能的故障遥信（单次 Redis 往返），
// 返回故障设备集合 map[mrid]bool（含 storage==nil 之外的全部输入设备）。
// 判据（详见 probeStorageData）：设备级通讯失败(Comm_Failure=1)立即判故障；
// 模块级 Abnor1_Center~Abnor5_Center 全无正常态判故障。
// 整体读取失败视为通信异常，全部按故障处理（与“单台读取失败按故障处理”语义一致）。
func (s *autoBalanceService) collectStorageFaultSet(storages []*tbaseequipment.TBaseEquipment) map[string]bool {
	faultSet := make(map[string]bool, len(storages))
	if len(storages) == 0 {
		return faultSet
	}

	// 一次性拼接全部 key，单次 Redis 往返读回
	keys := make([]string, 0, len(storages)*storageKeysPerStorage())
	type item struct {
		storage *tbaseequipment.TBaseEquipment
		keys    storageProbeKeys
	}
	items := make([]item, 0, len(storages))
	for _, storage := range storages {
		if storage == nil {
			continue
		}
		subKeys := buildStorageProbeKeys(storage)
		items = append(items, item{storage: storage, keys: subKeys})
		keys = append(keys, subKeys.allKeys()...)
	}
	if len(items) == 0 {
		return faultSet
	}

	allData, err := s.pipGetData(keys)
	if err != nil || allData == nil {
		log.Warnf("储能自平衡服务:批量读取%d台储能故障遥信失败: %v,全部按故障处理", len(items), err)
		for _, it := range items {
			faultSet[it.storage.Mrid] = true
		}
		return faultSet
	}

	for _, it := range items {
		faultSet[it.storage.Mrid] = probeStorageData(it.storage, it.keys, allData).fault
	}
	return faultSet
}

// ============================================================================
// 储能模块点号：SOC 遥测与模块故障遥信成对定义
//
// 点表固定给出 5 组模块点，但装置可能只上送其中若干个（甚至一个都不上送）。
// 因此不再用两条独立切片靠下标对齐，而是先合并成一张模块点表，后续解析只依赖它，
// 避免两条配置项数不一致时 SOC 点与故障点错位配对。
// ============================================================================

// storageModulePoint 单个 BMS 模块的两个点号
type storageModulePoint struct {
	socTag   string // SOC 遥测点号，如 SOC_BMS1
	faultTag string // 故障遥信点号，如 ErrStop_Mod1
}

var (
	storageModulePointsOnce sync.Once
	storageModulePointsVal  []storageModulePoint
)

// storageModulePoints 返回模块点表，切片下标即模块序号（第 i 个模块 = Mod(i+1)）
func storageModulePoints() []storageModulePoint {
	storageModulePointsOnce.Do(func() {
		socTags := strings.Split(StorageSOCBMS, ",")
		faultTags := strings.Split(ErrStopMod, ",")
		n := len(socTags)
		if len(faultTags) < n {
			n = len(faultTags)
		}
		if len(socTags) != len(faultTags) {
			log.Errorf("储能自平衡服务:StorageSOCBMS共%d个点,ErrStopMod共%d个点,数量不一致,按较短的%d个模块取齐",
				len(socTags), len(faultTags), n)
		}
		points := make([]storageModulePoint, 0, n)
		for i := 0; i < n; i++ {
			points = append(points, storageModulePoint{
				socTag:   strings.TrimSpace(socTags[i]),
				faultTag: strings.TrimSpace(faultTags[i]),
			})
		}
		storageModulePointsVal = points
	})
	return storageModulePointsVal
}

// storageKeysPerStorage 单台储能探测所需 key 个数（主SOC + 通讯状态 + 各模块SOC + 各模块故障遥信）
func storageKeysPerStorage() int { return 2 + 2*len(storageModulePoints()) }

// storageProbeKeys 单台储能一次批量探测需要的全部 redis key
type storageProbeKeys struct {
	socKey    string   // 主 SOC 遥测
	commKey   string   // 设备级通讯状态遥信
	socKeys   []string // 各模块 SOC 遥测，与 storageModulePoints 同序
	faultKeys []string // 各模块故障遥信，与 storageModulePoints 同序
}

// allKeys 返回本次需要批量读取的全部 key
func (k storageProbeKeys) allKeys() []string {
	keys := make([]string, 0, 2+len(k.socKeys)+len(k.faultKeys))
	keys = append(keys, k.socKey, k.commKey)
	keys = append(keys, k.socKeys...)
	keys = append(keys, k.faultKeys...)
	return keys
}

// buildStorageProbeKeys 构建单台储能的探测 key 集合
func buildStorageProbeKeys(storage *tbaseequipment.TBaseEquipment) storageProbeKeys {
	points := storageModulePoints()
	k := storageProbeKeys{
		socKey:    fmt.Sprintf("%s%s:%s", common_config.T_DT_YC, storage.Mrid, StorageSOCYC),
		commKey:   fmt.Sprintf("%s%s:%s", common_config.T_DT_YX, storage.Mrid, StorageCommFailure),
		socKeys:   make([]string, 0, len(points)),
		faultKeys: make([]string, 0, len(points)),
	}
	for _, point := range points {
		k.socKeys = append(k.socKeys, fmt.Sprintf("%s%s:%s", common_config.T_DT_YC, storage.Mrid, point.socTag))
		k.faultKeys = append(k.faultKeys, fmt.Sprintf("%s%s:%s", common_config.T_DT_YX, storage.Mrid, point.faultTag))
	}
	return k
}

// storageModuleState 单个 BMS 模块的探测状态。
// 关键用途：区分“装置没上送这个模块”与“有模块但本次数据不可用/故障”，
// 使只上送部分模块点的储能（如只上送 1 个或 3 个）不会因为末位模块点缺失而被误判为整台故障。
type storageModuleState int

const (
	// storageModuleAbsent redis 中无该模块遥信点 → 设备没有这个模块，跳过（不计入分母、不计为故障）
	storageModuleAbsent storageModuleState = iota
	// storageModuleInvalid 点存在但 quality!=1 或缺 value → 数据异常，本次不参与判定
	storageModuleInvalid
	// storageModuleFault quality==1 且 value==1 → 模块真故障
	storageModuleFault
	// storageModuleNormal quality==1 且 value==0 → 模块正常
	storageModuleNormal
)

func (s storageModuleState) String() string {
	switch s {
	case storageModuleAbsent:
		return "absent"
	case storageModuleInvalid:
		return "invalid"
	case storageModuleFault:
		return "fault"
	case storageModuleNormal:
		return "normal"
	}
	return "unknown"
}

// probeStorageModules 依据已批量读回的遥信数据，逐模块给出状态（纯内存解析，不访问Redis）。
// 返回切片下标与 storageModulePoints 顺序一致，长度等于模块点表长度。
// 注意：HPipGetData2Map 对“redis 中不存在的 key”会返回空 map，因此用 len(data)==0 判定“无此模块”。
func probeStorageModules(keys storageProbeKeys, allData map[string]map[string]string) []storageModuleState {
	states := make([]storageModuleState, len(keys.faultKeys))
	for i, yxKey := range keys.faultKeys {
		yxData, ok := allData[yxKey]
		if !ok || len(yxData) == 0 {
			states[i] = storageModuleAbsent
			continue
		}
		quality, hasQuality := yxData["quality"]
		if !hasQuality || cast.ToInt(quality) != 1 {
			states[i] = storageModuleInvalid
			continue
		}
		val, hasVal := yxData["value"]
		if !hasVal {
			states[i] = storageModuleInvalid
			continue
		}
		if cast.ToInt(val) == 1 {
			states[i] = storageModuleFault
		} else {
			states[i] = storageModuleNormal
		}
	}
	return states
}

// storageCommState 设备级通讯状态（基于 Comm_Failure 遥信）
type storageCommState int

const (
	// storageCommUnknown 通讯点未上送或质量码无效 → 未采集到可信通讯状态，不作为判据
	storageCommUnknown storageCommState = iota
	// storageCommNormal quality==1 且 value==0
	storageCommNormal
	// storageCommFailed quality==1 且 value==1
	storageCommFailed
)

func (s storageCommState) String() string {
	switch s {
	case storageCommUnknown:
		return "unknown"
	case storageCommNormal:
		return "normal"
	case storageCommFailed:
		return "failed"
	}
	return "unknown"
}

// probeStorageComm 解析设备通讯状态遥信（0=正常, 1=通讯失败）
//   - 点不存在        → unknown：点表没配这个点，不能仅凭缺失把整台判死，
//     后续由 SOC 缺失兜底（SOC 不可用即挂网，不会误下发命令）
//   - quality!=1/缺值 → unknown：该点自身不可信，同样不作判据
//   - quality==1      → value==1 为失败，否则为正常
func probeStorageComm(storage *tbaseequipment.TBaseEquipment, commKey string, allData map[string]map[string]string) storageCommState {
	yxData, ok := allData[commKey]
	if !ok || len(yxData) == 0 {
		log.Debugf("储能自平衡服务:储能设备%s的%s遥信未上送,通讯状态按未知处理",
			storage.Mrid, StorageCommFailure)
		return storageCommUnknown
	}
	if q, hasQuality := yxData["quality"]; !hasQuality || cast.ToInt(q) != 1 {
		log.Warnf("储能自平衡服务:储能设备%s的%s质量码无效,quality=%v,通讯状态按未知处理",
			storage.Mrid, StorageCommFailure, yxData["quality"])
		return storageCommUnknown
	}
	if cast.ToInt(yxData["value"]) == 1 {
		log.Warnf("储能自平衡服务:储能设备%s的%s=1,通讯失败", storage.Mrid, StorageCommFailure)
		return storageCommFailed
	}
	return storageCommNormal
}

// storageProbe 单台储能一次探测的结果。
// SOC 与故障判定共用同一份解析结果，保证两个口径不会各自解析出不同结论。
type storageProbe struct {
	comm    storageCommState     // 设备级通讯状态
	modules []storageModuleState // 各模块状态，与 storageModulePoints 同序
	soc     float64              // 最终 SOC，-1 表示不可用
	fault   bool                 // 整台是否故障（不可调度）

	presentModules    int // 实际存在的模块数（absent 不计）
	normalModules     int // 正常模块数
	faultModules      int // 故障模块数
	validSOCModules   int // SOC 有效并计入平均的模块数（平均分母）
	faultedSOCModules int // 其中带故障标志但仍计入平均的模块数（仅日志）
	badSOCModules     int // 有该点但质量码/取值不可用的模块数（仅日志）
}

// probeStorageData 依据一次批量读回的数据，同时给出单台储能的 SOC 与故障判定（纯内存解析，不访问 Redis）。
//
// SOC 规则（三层）：
//
//	① 通讯明确失败                → -1
//	② 主 SOC({YC}mrid:SOC) 有效    → 主 SOC
//	③ 否则回退模块平均：Σ(有效模块 SOC) / 有效模块数
//
// 模块平均的分母只数“本次确实上送了有效 SOC 值”的模块；未上送、质量码无效、值越界的模块
// 既不进分子也不进分母。故障遥信与分母解耦：故障模块若仍上报有效 SOC 就照常计入
// （该模块电量仍属于整台储能，剔除会让 SOC 虚高）。例：5 个点里上送 3 个、其中 1 个故障 → Σ(3 个值)/3。
//
// 故障规则：
//
//	通讯明确失败（{YX}mrid:Comm_Failure=1 且质量码有效）→ 整台故障，与模块遥信无关，立即生效
//	absent  → 设备没有该模块，不算故障也不算正常
//	invalid → 计入"存在"，但不计为故障
//	value=1 → 模块故障
//	存在的模块全部无正常状态（全故障/全数据异常）→ 整台故障
//	一个模块点都没上送且通讯状态未知（点缺失/质量无效）→ 不判死，交由 SOC 不可用兜底
func probeStorageData(storage *tbaseequipment.TBaseEquipment, keys storageProbeKeys, allData map[string]map[string]string) storageProbe {
	points := storageModulePoints()
	probe := storageProbe{
		comm:    probeStorageComm(storage, keys.commKey, allData),
		modules: probeStorageModules(keys, allData),
		soc:     -1,
	}

	// ① 逐模块统计：absent 不进任何分母
	for i, state := range probe.modules {
		switch state {
		case storageModuleAbsent:
			log.Debugf("储能自平衡服务:储能设备%s无模块%s遥信,视为该设备无此模块",
				storage.Mrid, points[i].faultTag)
		case storageModuleInvalid:
			probe.presentModules++
			log.Warnf("储能自平衡服务:储能设备%s的%s数据异常(quality无效或缺value),本次不计为故障",
				storage.Mrid, points[i].faultTag)
		case storageModuleFault:
			probe.presentModules++
			probe.faultModules++
			log.Warnf("储能自平衡服务:储能设备%s的%s故障,遥信值=1",
				storage.Mrid, points[i].faultTag)
		case storageModuleNormal:
			probe.presentModules++
			probe.normalModules++
		}
	}

	// ② 整台故障判定
	switch {
	case probe.comm == storageCommFailed:
		// 通讯明确失败即判整台故障，不再看模块遥信（设备已失联，模块状态不可信）
		log.Errorf("储能自平衡服务:储能设备%s通讯失败(%s=1),判定为故障",
			storage.Mrid, StorageCommFailure)
		probe.fault = true
	case probe.presentModules == 0:
		// 一个模块故障点都没上送，且通讯状态未知（点缺失/质量无效）：不判死，由 SOC 不可用兜底
		log.Debugf("储能自平衡服务:储能设备%s无模块故障遥信,通讯状态=%s,不判定为故障",
			storage.Mrid, probe.comm)
	case probe.normalModules == 0:
		log.Errorf("储能自平衡服务:储能设备%s存在的%d个模块均无正常状态(故障%d个),判定为故障",
			storage.Mrid, probe.presentModules, probe.faultModules)
		probe.fault = true
	}

	// ③ 通讯明确失败 → SOC 不可用（点缺失/质量无效已按 unknown 处理，走到这里说明通讯确实坏了）
	if probe.comm == storageCommFailed {
		log.Warnf("储能自平衡服务:储能设备%s通讯失败,跳过SOC计算", storage.Mrid)
		return probe
	}

	// ④ 主 SOC 优先
	if soc, ok := probeMainSOC(storage, keys.socKey, allData); ok {
		probe.soc = soc
		return probe
	}

	// ⑤ 回退模块平均
	var totalSOC float64
	for i, socKey := range keys.socKeys {
		socData := allData[socKey]
		if len(socData) == 0 {
			// 装置没上送这个模块的 SOC：没有值可加，不参与分母
			continue
		}
		if q, hasQuality := socData["quality"]; !hasQuality || cast.ToInt(q) != 1 {
			probe.badSOCModules++
			log.Debugf("储能自平衡服务:储能设备%s的%s质量码无效,quality=%v,不计入SOC平均",
				storage.Mrid, points[i].socTag, socData["quality"])
			continue
		}
		val, hasVal := socData["value"]
		if !hasVal {
			probe.badSOCModules++
			continue
		}
		soc := cast.ToFloat64(val)
		if soc < SOCValidMin || soc > SOCValidMax {
			probe.badSOCModules++
			log.Warnf("储能自平衡服务:储能设备%s的%s SOC值异常,soc=%.2f,有效范围%.0f-%.0f",
				storage.Mrid, points[i].socTag, soc, SOCValidMin, SOCValidMax)
			continue
		}
		totalSOC += soc
		probe.validSOCModules++
		if i < len(probe.modules) && probe.modules[i] == storageModuleFault {
			probe.faultedSOCModules++
			log.Debugf("储能自平衡服务:储能设备%s模块%s故障,其SOC仍计入平均",
				storage.Mrid, points[i].faultTag)
		}
	}

	if probe.validSOCModules > 0 {
		probe.soc = totalSOC / float64(probe.validSOCModules)
		log.Debugf("储能自平衡服务:储能设备%s回退BMS平均,有效模块=%d,其中故障计入=%d,数据不可用=%d",
			storage.Mrid, probe.validSOCModules, probe.faultedSOCModules, probe.badSOCModules)
		return probe
	}

	log.Warnf("储能自平衡服务:储能设备%s无任何有效SOC数据(主SOC与模块SOC均不可用)", storage.Mrid)
	return probe
}

// probeMainSOC 解析主 SOC 遥测；点不存在/质量码无效/缺值/越界时返回 false，交由模块平均兜底
func probeMainSOC(storage *tbaseequipment.TBaseEquipment, socKey string, allData map[string]map[string]string) (float64, bool) {
	socData, ok := allData[socKey]
	if !ok || len(socData) == 0 {
		return 0, false
	}
	if q, hasQuality := socData["quality"]; !hasQuality || cast.ToInt(q) != 1 {
		log.Debugf("储能自平衡服务:储能设备%s的主SOC质量码无效,quality=%v,尝试备用方案",
			storage.Mrid, socData["quality"])
		return 0, false
	}
	val, hasVal := socData["value"]
	if !hasVal {
		return 0, false
	}
	soc := cast.ToFloat64(val)
	if soc < SOCValidMin || soc > SOCValidMax {
		log.Warnf("储能自平衡服务:储能设备%s的主SOC值异常,soc=%.2f,有效范围%.0f-%.0f",
			storage.Mrid, soc, SOCValidMin, SOCValidMax)
		return 0, false
	}
	return soc, true
}

// parseLedgerFloat 从台账 XML 解析指定字段的浮点值，带缓存（含失败缓存）
// fieldName 如 "RatedCapacity"、"RatedPower"
func (s *autoBalanceService) parseLedgerFloat(storage *tbaseequipment.TBaseEquipment, fieldName string) float64 {
	if storage == nil {
		log.Warnf("储能自平衡服务:设备指针为nil,字段=%s", fieldName)
		return 0
	}

	cacheKey := storage.Mrid + ":" + fieldName

	// 缓存命中检查（一次 RLock；hot path：90% 命中此分支直接返回，避免反复加锁）
	s.ledgerMutex.RLock()
	if val, ok := s.ledgerCache[cacheKey]; ok {
		if expire, ok2 := s.ledgerCacheTime[cacheKey]; ok2 && time.Now().Before(expire) {
			s.ledgerMutex.RUnlock()
			return val
		}
	}
	s.ledgerMutex.RUnlock()

	// 缓存过期或不存在时，合并"清理过期项"+"二次确认未命中"为一次 Lock
	s.ledgerMutex.Lock()
	if expire, ok := s.ledgerCacheTime[cacheKey]; ok && time.Now().After(expire) {
		delete(s.ledgerCache, cacheKey)
		delete(s.ledgerCacheTime, cacheKey)
	}
	if val, ok := s.ledgerCache[cacheKey]; ok {
		s.ledgerMutex.Unlock()
		return val
	}
	s.ledgerMutex.Unlock()

	if storage.LedgerCase == nil || *storage.LedgerCase == "" {
		log.Warnf("储能自平衡服务:设备%s的台账为空,字段=%s", storage.Mrid, fieldName)
		s.setLedgerCache(cacheKey, 0)
		return 0
	}

	// 使用XmlModelUtil解析XML台账
	xmlUtil := common.NewXmlModelUtil()
	var xmlTypeDto common.XmlTypeDto

	if err := xmlUtil.ParseXMLToModel(*storage.LedgerCase, &xmlTypeDto); err != nil {
		log.Errorf("储能自平衡服务:解析设备%s的台账失败: %v,字段=%s", storage.Mrid, err, fieldName)
		s.setLedgerCache(cacheKey, 0)
		return 0
	}

	if xmlTypeDto.ObjectModelLedger == nil {
		log.Warnf("储能自平衡服务:设备%s的台账模型为空,字段=%s", storage.Mrid, fieldName)
		s.setLedgerCache(cacheKey, 0)
		return 0
	}

	for _, modelXML := range xmlTypeDto.ObjectModelLedger {
		if modelXML.Name == fieldName && modelXML.Mrid != "" {
			if val, err := strconv.ParseFloat(modelXML.Mrid, 64); err == nil {
				log.Debugf("储能自平衡服务:解析设备%s的%s=%.2f", storage.Mrid, fieldName, val)
				s.ledgerMutex.Lock()
				s.ledgerCache[cacheKey] = val
				s.ledgerCacheTime[cacheKey] = time.Now().Add(CacheTTL)
				s.ledgerMutex.Unlock()
				return val
			}
		}
	}

	log.Warnf("储能自平衡服务:未在设备%s的台账中找到%s字段", storage.Mrid, fieldName)
	s.setLedgerCache(cacheKey, 0)
	return 0
}

// setLedgerCache 原子写入台账字段缓存（含失败值 0）
func (s *autoBalanceService) setLedgerCache(cacheKey string, val float64) {
	s.ledgerMutex.Lock()
	s.ledgerCache[cacheKey] = val
	s.ledgerCacheTime[cacheKey] = time.Now().Add(CacheTTL)
	s.ledgerMutex.Unlock()
}

// getStorageSOCBatch 批量读取多台储能设备的SOC（主点 + BMS 备用点一次 Redis 往返）
// 返回 map[mrid]soc；读取失败或SOC无效的台返回 -1。
// 调用热路径（executeBalanceCycle/executeGridSOCMaintenance/dispatchControlCommands）
// 应优先使用本方法，避免逐台各发起一次 Redis 往返。
func (s *autoBalanceService) getStorageSOCBatch(storages []*tbaseequipment.TBaseEquipment) map[string]float64 {
	result := make(map[string]float64, len(storages))
	if len(storages) == 0 {
		return result
	}

	// 一次性构造全部 key，单次 Redis 往返读回
	// 每台 key 数 = 主SOC + 通讯状态 + 各模块SOC + 各模块故障遥信，随点号配置变化
	keys := make([]string, 0, len(storages)*storageKeysPerStorage())
	type item struct {
		storage *tbaseequipment.TBaseEquipment
		keys    storageProbeKeys
	}
	items := make([]item, 0, len(storages))
	for _, storage := range storages {
		if storage == nil {
			continue
		}
		subKeys := buildStorageProbeKeys(storage)
		items = append(items, item{storage: storage, keys: subKeys})
		keys = append(keys, subKeys.allKeys()...)
	}
	if len(items) == 0 {
		return result
	}

	allData, err := s.pipGetData(keys)
	if err != nil || allData == nil {
		log.Warnf("储能自平衡服务:批量读取%d台储能SOC数据失败: %v", len(items), err)
		for _, it := range items {
			result[it.storage.Mrid] = -1
		}
		return result
	}
	for _, it := range items {
		result[it.storage.Mrid] = probeStorageData(it.storage, it.keys, allData).soc
	}
	return result
}

// updateStorageSocSoftState 更新单台储能SOC软边界状态（滞环）并返回新状态。
// 进入：SOC≤SocSoftLowEntry(20%) 置低限(禁放、允充)；SOC≥SocSoftHighEntry(90%) 置高限(禁充、允放)。
// 退出：低限下需 SOC≥SocSoftLowExit(28%) 才恢复正常；高限下需 SOC≤SocSoftHighExit(82%) 才恢复。
// 滞环带 (20,28)/(82,90) 内保持原闭锁方向，避免SOC临界点抖动反复闭锁/恢复。
// 读-算-写在单次持锁内完成，保证多微网并发处理同一台储能时状态不丢失。
// 状态仅存内存，进程重启后自动回到正常态重新判定（SOC漂移缓慢，可接受）。
func (s *autoBalanceService) updateStorageSocSoftState(mrid string, soc float64) string {
	s.socSoftMutex.Lock()
	defer s.socSoftMutex.Unlock()
	cur := storageSocSoftNormal
	if st, ok := s.storageSocSoftStates[mrid]; ok {
		cur = st
	}
	next := cur
	switch {
	// 【进入低限】SOC ≤ 20%：强制进入低限滞环，禁止放电、允许充电
	case soc <= SocSoftLowEntry:
		next = storageSocSoftLow

	// 【进入高限】SOC ≥ 90%：强制进入高限滞环，禁止充电、允许放电
	case soc >= SocSoftHighEntry:
		next = storageSocSoftHigh

	// 【保持低限】已在低限且 SOC < 28%：继续保持在低限滞环带(20,28)，避免临界点抖动
	// 必须 SOC ≥ 28% 才能退出，防止 SOC 在 20% 附近波动时反复闭锁/恢复
	case cur == storageSocSoftLow && soc < SocSoftLowExit:
		next = storageSocSoftLow

	// 【保持高限】已在高限且 SOC > 82%：继续保持在高限滞环带(82,90)，避免临界点抖动
	// 必须 SOC ≤ 82% 才能退出，防止 SOC 在 90% 附近波动时反复闭锁/恢复
	case cur == storageSocSoftHigh && soc > SocSoftHighExit:
		next = storageSocSoftHigh

	// 【退出滞环】不在正常态，且不满足上述保持条件（即低限下 SOC≥28% 或高限下 SOC≤82%）
	// 说明 SOC 已回到安全区间，恢复正常态
	case cur != storageSocSoftNormal:
		next = storageSocSoftNormal
	}

	// 状态变化时更新内存缓存
	if next == storageSocSoftNormal {
		delete(s.storageSocSoftStates, mrid)
	} else if next != cur {
		s.storageSocSoftStates[mrid] = next
	}
	return next
}

// dispatchControlCommands 新版功率分配：逐台独立方向 + SOC软边界滞环检查 + 90%出力限制
//  1. 根据 totalControlPower 符号确定微网整体调控方向
//  2. 逐台更新SOC软边界滞环状态并检查是否允许参与该方向：被闭锁(禁充/禁放)的设备挂网，
//     其功率份额自动转由其他合格台承担；无任何合格台时全部置0并告警
//  3. 允许参与的设备按额定功率比例分配
//  4. 总需求超过参与者总额定功率90%时等比例压缩
//  5. 单台限制在额定功率90%以内
func (s *autoBalanceService) dispatchControlCommands(
	microgridMrid string,
	storages []*tbaseequipment.TBaseEquipment,
	totalControlPower float64,
	requiredState AutoBalanceState,
	socMap map[string]float64,
) map[string]ControlResult {
	commandResults := make(map[string]ControlResult)

	type qualifiedStorage struct {
		storage    *tbaseequipment.TBaseEquipment
		ratedPower float64
	}
	var qualified []qualifiedStorage
	var totalQualifiedRatedPower float64
	// 收集需要挂网的储能（SOC软边界方向闭锁的），最后与主功率命令一起统一批量下发
	var hangupStorages []*tbaseequipment.TBaseEquipment
	hangupReasons := make(map[string]string)

	for _, storage := range storages {
		if storage == nil {
			continue
		}
		soc := socMap[storage.Mrid]
		ratedPower := s.parseLedgerFloat(storage, "RatedPower")
		if ratedPower <= 0 {
			commandResults[storage.Mrid] = ControlResult{Status: "skipped", Reason: "额定功率无效", Success: false}
			continue
		}

		// SOC 读失败：跳过该台，不分配功率也不挂网，保持上一周期指令，下轮再判断
		if soc < 0 {
			commandResults[storage.Mrid] = ControlResult{Status: "skipped", Reason: "SOC读取失败", Success: false}
			continue
		}

		// 更新该台SOC软边界滞环状态并据此判断方向闭锁（替换原50/90单边硬阈值）：
		//   storageSocSoftHigh - 高限(进入≥90%、退出≤82%)：禁止充电，允许放电
		//   storageSocSoftLow  - 低限(进入≤20%、退出≥28%)：禁止放电，允许充电
		// 状态依赖上一周期结果形成滞环，SOC在(82,90)/(20,28)滞环带内保持原闭锁方向，
		// 避免临界点抖动反复闭锁/恢复；单台被闭锁后其功率份额自动转由其他合格台承担
		socSoftState := s.updateStorageSocSoftState(storage.Mrid, soc)
		needHangup := false
		var hangupReason string
		if requiredState == Discharging {
			if socSoftState == storageSocSoftLow {
				needHangup = true
				hangupReason = fmt.Sprintf("放电模式:储能设备%s SOC=%.1f%%,处于SOC低限滞环状态(进入≤%.0f%%,退出≥%.0f%%),不能放电,需挂网",
					storage.Mrid, soc, SocSoftLowEntry, SocSoftLowExit)
			}
		} else {
			if socSoftState == storageSocSoftHigh {
				needHangup = true
				hangupReason = fmt.Sprintf("充电模式:储能设备%s SOC=%.1f%%,处于SOC高限滞环状态(进入≥%.0f%%,退出≤%.0f%%),不能充电,需挂网",
					storage.Mrid, soc, SocSoftHighEntry, SocSoftHighExit)
			}
		}

		if needHangup {
			hangupStorages = append(hangupStorages, storage)
			hangupReasons[storage.Mrid] = hangupReason
			continue
		}

		qualified = append(qualified, qualifiedStorage{
			storage:    storage,
			ratedPower: ratedPower,
		})
		totalQualifiedRatedPower += ratedPower
	}

	// 第二步：总额定功率90%压缩
	var allocatedMap map[string]float64
	if len(qualified) > 0 {
		maxTotalPower := totalQualifiedRatedPower * StorageMaxPowerRatio
		actualTotalPower := totalControlPower
		if actualTotalPower > maxTotalPower {
			actualTotalPower = maxTotalPower
		}
		if actualTotalPower < -maxTotalPower {
			actualTotalPower = -maxTotalPower
		}

		// 按额定功率比例分配，计算每台储能的目标功率
		allocatedMap = make(map[string]float64, len(qualified))
		for _, item := range qualified {
			storage := item.storage
			ratedPower := item.ratedPower
			ratio := ratedPower / totalQualifiedRatedPower
			allocatedPower := actualTotalPower * ratio

			// 单台90%限制
			singleMax := ratedPower * StorageMaxPowerRatio
			if allocatedPower > singleMax {
				allocatedPower = singleMax
			}
			if allocatedPower < -singleMax {
				allocatedPower = -singleMax
			}

			allocatedMap[storage.Mrid] = allocatedPower
		}
	} else {
		// 详细输出每台储能的排除原因，便于排查SOC阈值问题
		var detailParts []string
		// 按排除原因分类计数,用于微网级汇总告警精确指出"高限/低限/混合",避免模糊措辞
		var lowCount, highCount, otherCount int
		for _, st := range storages {
			if st == nil {
				continue
			}
			soc := socMap[st.Mrid]
			ratedPower := s.parseLedgerFloat(st, "RatedPower")
			if ratedPower <= 0 {
				detailParts = append(detailParts, fmt.Sprintf("%s:额定功率无效(%.2f)", st.Mrid, ratedPower))
				otherCount++
				continue
			}
			if soc < 0 {
				detailParts = append(detailParts, fmt.Sprintf("%s:SOC读取失败(soc=%.1f)", st.Mrid, soc))
				otherCount++
				continue
			}
			socSoftState := s.updateStorageSocSoftState(st.Mrid, soc)
			if requiredState == Discharging && socSoftState == storageSocSoftLow {
				detailParts = append(detailParts, fmt.Sprintf("%s:SOC=%.1f%%,低于放电低限(进入≤%.0f%%,退出≥%.0f%%)", st.Mrid, soc, SocSoftLowEntry, SocSoftLowExit))
				lowCount++
			} else if requiredState != Discharging && socSoftState == storageSocSoftHigh {
				detailParts = append(detailParts, fmt.Sprintf("%s:SOC=%.1f%%,高于充电高限(进入≥%.0f%%,退出≤%.0f%%)", st.Mrid, soc, SocSoftHighEntry, SocSoftHighExit))
				highCount++
			} else {
				detailParts = append(detailParts, fmt.Sprintf("%s:SOC=%.1f%%(状态未知,socSoftState=%s)", st.Mrid, soc, socSoftState))
				otherCount++
			}
		}
		log.Warnf("储能自平衡服务:没有SOC合格的储能设备可参与%s,详情:%s", requiredState, strings.Join(detailParts, "; "))
		// 按 lowCount/highCount/otherCount 分布精确生成"高限/低限/混合"措辞,避免模糊。
		// requiredState 同步转中文,告警文案无英文残留。
		var limitType string
		switch {
		case lowCount > 0 && highCount == 0 && otherCount == 0:
			limitType = "低限"
		case highCount > 0 && lowCount == 0 && otherCount == 0:
			limitType = "高限"
		case otherCount == 0:
			// 同时存在高限+低限(如部分高+部分低),不丢信息
			limitType = "高/低限"
		default:
			// 存在非高/低限原因(额定功率无效/SOC读取失败/状态未知等),保持模糊兜底
			limitType = "极限状态(高限/低限)"
		}
		requiredStateCN := autoBalanceStateCN(requiredState)
		// 无任何合格台时推送微网级汇总告警，避免逐台重复告警
		for _, st := range storages {
			if st != nil {
				s.publishAutoBalanceAlarm(microgridMrid,
					fmt.Sprintf("微网下全部储能处于SOC%s状态,本轮%s无设备参与调控", limitType, requiredStateCN),
					st)
				break
			}
		}
	}

	// 第三步前：批量读取参与调控台的调节前实时功率，作为本轮历史记录的基线（仅用于日志与结果展示）。
	// 必须在下发命令前读取：CurrentPower 的语义是"调节前功率"。放在下发之后之所以通常仍能取到
	// 旧值，只是依赖 Redis 遥测缓存尚未被装置回传刷新，一旦该存储台刚好在窗口内上报，就会把
	// 新目标值记录成"调节前功率"，历史数据无法反映调节效果。批量读取避免逐台 Redis 往返。
	qualifiedStorages := make([]*tbaseequipment.TBaseEquipment, 0, len(qualified))
	for _, item := range qualified {
		qualifiedStorages = append(qualifiedStorages, item.storage)
	}
	currentPowerMap := s.getStoragePowerBatch(qualifiedStorages)

	// 第三步：统一组装全部储能命令（挂网台 + 参与调控台），单请求一次下发
	cmdItems := make([]storageCmdItem, 0, len(hangupStorages)+len(qualified))
	// 挂网台：设 0 挂网
	for _, st := range hangupStorages {
		cmdItems = append(cmdItems, storageCmdItem{
			MRID:  st.Mrid + ":" + StoragePowerCmd,
			power: 0,
			state: Free,
		})
	}
	// 参与调控台：按分配功率下发
	for _, item := range qualified {
		cmdItems = append(cmdItems, storageCmdItem{
			MRID:  item.storage.Mrid + ":" + StoragePowerCmd,
			power: allocatedMap[item.storage.Mrid],
			state: requiredState,
		})
	}
	batchResults := s.sendStorageControlCommandBatch(cmdItems)

	// 第四步：逐台填充结果（挂网台 + 参与调控台）
	for _, st := range hangupStorages {
		mrid := st.Mrid + ":" + StoragePowerCmd
		if batchResults[mrid] {
			log.Infof("%s,已设0挂网成功", hangupReasons[st.Mrid])
			commandResults[st.Mrid] = ControlResult{Status: "soc_excluded", State: "free", Success: true}
		} else {
			log.Errorf("%s,但设0挂网失败", hangupReasons[st.Mrid])
			commandResults[st.Mrid] = ControlResult{Status: "failed", Reason: "挂网失败", Success: false}
		}
	}
	for _, item := range qualified {
		storage := item.storage
		allocatedPower := allocatedMap[storage.Mrid]
		currentPower := currentPowerMap[storage.Mrid]
		mrid := storage.Mrid + ":" + StoragePowerCmd
		if batchResults[mrid] {
			log.Infof("储能自平衡服务已向储能设备%s发送控制命令: 当前功率=%.2f, 目标功率=%.2f, 状态=%s",
				storage.Mrid, currentPower, allocatedPower, requiredState)
			commandResults[storage.Mrid] = ControlResult{
				Status: "success", CurrentPower: currentPower, TargetPower: allocatedPower,
				AllocatedPower: allocatedPower, State: string(requiredState), Success: true,
			}
		} else {
			log.Errorf("储能自平衡服务向储能设备%s发送控制命令失败: 当前功率=%.2f, 目标功率=%.2f",
				storage.Mrid, currentPower, allocatedPower)
			commandResults[storage.Mrid] = ControlResult{
				Status: "failed", CurrentPower: currentPower, TargetPower: allocatedPower,
				AllocatedPower: allocatedPower, Error: "设点命令下发失败", Success: false,
			}
		}
	}

	return commandResults
}

// storageCmdItem 单台储能的控制命令项
type storageCmdItem struct {
	MRID  string           // 完整 MRID（含 PhW_Set 后缀）
	power float64          // 目标功率（Free 状态时为 0）
	state AutoBalanceState // 目标状态
}

// sendStorageControlCommandBatch 批量下发多台储能控制命令（单请求含多个点）
// 将所有储能命令组装到一个 SetpointReqInfo 中一次下发，与光伏批量设点保持一致。
// 返回逐点结果：key 为完整 MRID，value 为是否成功。
func (s *autoBalanceService) sendStorageControlCommandBatch(items []storageCmdItem) map[string]bool {
	result := make(map[string]bool, len(items))
	if len(items) == 0 {
		return result
	}

	batchGroupID := utils.GenerateSnowflakeIDStr()
	data := make([]model.SetpointReqData, 0, len(items))
	for _, it := range items {
		if it.MRID == "" {
			continue
		}
		// 计算下发值：Free 状态为 0，否则为功率值
		value := it.power
		if it.state == Free {
			value = 0
		}
		data = append(data, model.SetpointReqData{
			BaseData: model.BaseData{
				MRID: it.MRID,
				Type: 2,
			},
			FloatValue:   float32(value),
			BatchGroupID: batchGroupID,
		})
	}
	if len(data) == 0 {
		return result
	}

	req := model.SetpointReqInfo{
		ReqInfo: model.ReqInfo{
			Operator: AutoBalanceOperator,
			UUID:     utils.GenerateSnowflakeIDStr(),
			Time:     time.Now().UnixMilli(),
		},
		Data: data,
	}

	results, err := s.controllerService.SendSetCmdSynDetail(req)
	if err != nil {
		log.Errorf("储能控制命令批量下发失败: %v", err)
		for _, it := range items {
			if it.MRID != "" {
				result[it.MRID] = false
			}
		}
		return result
	}

	// 逐点统计结果
	for _, r := range results {
		result[r.Mrid] = r.Result == conf.YKRspResultSuccess
	}
	// 未返回结果的 mrid 视为失败（采集未应答）
	for _, it := range items {
		if it.MRID == "" {
			continue
		}
		if _, ok := result[it.MRID]; !ok {
			result[it.MRID] = false
		}
	}
	return result
}

// storageRestartItem 单台储能复位遥控命令项
type storageRestartItem struct {
	MRID string // 完整 MRID（含 :StorageRestartYK 后缀）
}

// sendStorageRestartBatch 批量下发多台储能复位遥控（单请求一次）
// 并网SOC维护在下发功率设置之前调用,数采端在收到复位脉冲后才接受功率指令。
// SOC 维护每周期最多针对"本轮需要下发功率"的储能下发一次 Restart,避免无谓复位。
// 返回逐点结果：key 为完整 MRID(含点号后缀),value 为是否成功。
func (s *autoBalanceService) sendStorageRestartBatch(items []storageRestartItem) map[string]bool {
	return s.sendStorageYkValueBatch(items, 1, "储能复位")
}

// sendStorageSynDisableBatch 批量下发多台储能"关同步使能"遥控（单请求一次,Value=0）。
// 并网SOC维护下发顺序要求：先关同步使能 → 再复位 → 最后下发调控值(PhW_Set)。
// 返回逐点结果：key 为完整 MRID(含点号后缀),value 为是否成功。
func (s *autoBalanceService) sendStorageSynDisableBatch(items []storageRestartItem) map[string]bool {
	return s.sendStorageYkValueBatch(items, CtrlValueClose, "储能关同步使能")
}

// sendStorageYkValueBatch 批量下发同一种遥控点（所有点同一 Value），单请求一次。
// value 语义由调用方决定：复位脉冲=1(CtrlValueOpen)，关同步使能=0(CtrlValueClose)。
// 返回逐点结果：key 为完整 MRID(含点号后缀),value 为是否成功。
func (s *autoBalanceService) sendStorageYkValueBatch(items []storageRestartItem, value float64, desc string) map[string]bool {
	result := make(map[string]bool, len(items))
	if len(items) == 0 {
		return result
	}
	batchGroupID := utils.GenerateSnowflakeIDStr()
	data := make([]model.CtrlReqData, 0, len(items))
	for _, it := range items {
		if it.MRID == "" {
			continue
		}
		data = append(data, model.CtrlReqData{
			MRID:         it.MRID,
			Value:        value,
			Type:         3, // 直接控制(预置+执行一次完成)
			BatchGroupID: batchGroupID,
		})
	}
	if len(data) == 0 {
		return result
	}
	req := model.CtrlReqInfo{
		ReqInfo: model.ReqInfo{
			Operator: AutoBalanceOperator,
			UUID:     utils.GenerateSnowflakeIDStr(),
			Time:     time.Now().UnixMilli(),
		},
		Data: data,
	}
	results, err := s.controllerService.SendYkCmdSynDetail(req)
	if err != nil {
		log.Errorf("%s遥控命令批量下发失败: %v", desc, err)
		for _, it := range items {
			if it.MRID != "" {
				result[it.MRID] = false
			}
		}
		return result
	}
	// 逐点统计结果
	for _, r := range results {
		result[r.Mrid] = r.Result == conf.YKRspResultSuccess
	}
	// 未返回结果的 mrid 视为失败（采集未应答）
	for _, it := range items {
		if it.MRID == "" {
			continue
		}
		if _, ok := result[it.MRID]; !ok {
			result[it.MRID] = false
		}
	}
	return result
}

// redisCtx 创建本次 Redis 操作的上下文：父 ctx 复用服务级 s.ctx（Shutdown 时统一取消），
// 超时统一为 RedisOpTimeout，避免连接池满时无限阻塞。
// cancel 必须由调用方以 defer 释放，否则会累积未到期的 context timer。
func (s *autoBalanceService) redisCtx() (context.Context, context.CancelFunc) {
	return context.WithTimeout(s.ctx, RedisOpTimeout)
}

// pipGetData 封装一次 Redis 批量读取，内部负责创建/释放带超时的上下文，
// 调用方无需处理 cancel，避免"丢弃 cancel"反模式造成 timer 泄漏。
func (s *autoBalanceService) pipGetData(keys []string) (map[string]map[string]string, error) {
	ctx, cancel := s.redisCtx()
	defer cancel()
	return utils.HPipGetData2Map(ctx, s.redisCli.Client, keys)
}

// runHistoryWriter 调控历史单 worker 异步落库：固定一个 goroutine 串行消费 historyCh，
// 避免每次保存都临时起 goroutine（无界启动/进程退出时未等待）。
// s.ctx 被取消（Shutdown）后先排空队列再退出，保证退出前不丢已入队记录。
func (s *autoBalanceService) runHistoryWriter() {
	defer s.historyWg.Done()
	for {
		select {
		case history := <-s.historyCh:
			s.writeHistory(history)
		case <-s.ctx.Done():
			// 排空剩余记录，确保 Shutdown 后历史记录全部落库
			for {
				select {
				case history := <-s.historyCh:
					s.writeHistory(history)
				default:
					return
				}
			}
		}
	}
}

// writeHistory 将单条调控历史写入数据库（带超时 + panic 兜底）
func (s *autoBalanceService) writeHistory(history *tautobalancehistory.TAutoBalanceHistory) {
	defer func() {
		if r := recover(); r != nil {
			log.Errorf("微网%s的自平衡调控历史记录保存panic: %v\n%s", history.MicrogridMrid, r, string(debug.Stack()))
		}
	}()
	ctx, cancel := context.WithTimeout(context.Background(), DbOpTimeout)
	defer cancel()
	if err := s.srv.Store().GetGORMDB().WithContext(ctx).Create(history).Error; err != nil {
		log.Errorf("微网%s的自平衡调控历史记录保存失败: %v", history.MicrogridMrid, err)
	} else {
		log.Infof("微网%s的自平衡调控历史记录已保存: 状态=%s, 配变交换功率=%.2f kW",
			history.MicrogridMrid, history.TargetState, history.PowerDiff)
	}
}

// saveHistory 保存调控历史记录：入队异步写库，避免 GORM Create 阻塞调度周期。
// 入队前对 history 做一次独立拷贝再投递：写库由单 worker 异步执行，
// 调用方在 saveHistory 返回后仍可安全复用/丢弃原 history 对象，不会出现异步读到错位值。
// （TAutoBalanceHistory 全为标量字段，一次结构体拷贝即可完全脱离原对象生命周期。）
// 队列已满（写库暂时跟不上）或服务已关闭时降级为同步写，保证不丢历史。
func (s *autoBalanceService) saveHistory(history *tautobalancehistory.TAutoBalanceHistory) {
	if history == nil {
		return
	}
	// 若调用方未显式指定 processMrid，则自动填入该微网当前关联的整体流程ID
	// （StartWithProcess/StartGridSOCMaintenanceWithProcess 已登记），
	// 使人工调用 saveHistory 的代码路径（runCycle/runGridSOCMaintenance）也自动获得串联。
	// 已显式填入则尊重调用方赋值（极少，如需覆盖默认行为可手动设置）。
	if history.ProcessMrid == "" && history.MicrogridMrid != "" {
		if pm := s.getProcessMrid(history.MicrogridMrid); pm != "" {
			history.ProcessMrid = pm
		}
	}
	// 若调用方未显式指定 sessionMrid,则自动填入该微网当前的自平衡段ID
	// (StartWithProcess/StartGridSOCMaintenanceWithProcess 已登记),
	// 便于前端按段聚合展示同一 processMrid 下的多次自平衡段。
	if history.SessionMrid == "" && history.MicrogridMrid != "" {
		if sm := s.getSessionMrid(history.MicrogridMrid); sm != "" {
			history.SessionMrid = sm
		}
	}
	// 独立拷贝，脱离调用方对象生命周期（worker 异步读取，避免读共享/复用中的指针）
	snapshot := *history
	if s.ctx.Err() != nil {
		s.writeHistory(&snapshot)
		return
	}
	select {
	case s.historyCh <- &snapshot:
	default:
		log.Warnf("微网%s的调控历史队列已满, 降级为同步写入", history.MicrogridMrid)
		s.writeHistory(&snapshot)
	}
}

// isRunning 检查指定微网的自平衡服务是否运行中
func (s *autoBalanceService) isRunning(microgridMrid string) bool {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	_, exists := s.cancelFuncs[microgridMrid]
	return exists
}

// GetMode 获取指定微网的当前运行模式（公开方法）
// 与 getMode 相同语义：s.mutex.RLock 下读取，保证模式与运行状态视图一致
func (s *autoBalanceService) GetMode(microgridMrid string) string {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	if mode, exists := s.modes[microgridMrid]; exists {
		return string(mode)
	}
	return ""
}

// setModeLocked 设置指定微网的运行模式（调用方必须已持有 s.mutex 写锁）
func (s *autoBalanceService) setModeLocked(microgridMrid string, mode AutoBalanceMode) {
	s.modes[microgridMrid] = mode
}

// getMode 获取指定微网的运行模式（内部方法，未持有 s.mutex 时调用）
func (s *autoBalanceService) getMode(microgridMrid string) AutoBalanceMode {
	s.mutex.RLock()
	defer s.mutex.RUnlock()
	if mode, exists := s.modes[microgridMrid]; exists {
		return mode
	}
	return ""
}

// getModeLocked 获取指定微网的运行模式（调用方必须已持有 s.mutex 锁）
func (s *autoBalanceService) getModeLocked(microgridMrid string) AutoBalanceMode {
	if mode, exists := s.modes[microgridMrid]; exists {
		return mode
	}
	return ""
}

// clearModeLocked 清除指定微网的运行模式（调用方必须已持有 s.mutex 写锁）
func (s *autoBalanceService) clearModeLocked(microgridMrid string) {
	delete(s.modes, microgridMrid)
}

// setProcessMrid 登记微网所属的整体流程ID（StartWithProcess 调用）。
// 用于让 saveHistory 在历史落库时自动带上 process_mrid。
// processMrid 为空时等价于清空。
func (s *autoBalanceService) setProcessMrid(microgridMrid, processMrid string) {
	s.processMridMutex.Lock()
	if processMrid == "" {
		delete(s.processMrid, microgridMrid)
	} else {
		s.processMrid[microgridMrid] = processMrid
	}
	s.processMridMutex.Unlock()
}

// getProcessMrid 获取微网当前登记的整体流程ID，未登记返回空串。
func (s *autoBalanceService) getProcessMrid(microgridMrid string) string {
	s.processMridMutex.RLock()
	defer s.processMridMutex.RUnlock()
	return s.processMrid[microgridMrid]
}

// clearProcessMrid 清除微网登记的整体流程ID（Stop 时清空，避免脏数据）。
func (s *autoBalanceService) clearProcessMrid(microgridMrid string) {
	s.processMridMutex.Lock()
	delete(s.processMrid, microgridMrid)
	s.processMridMutex.Unlock()
}

// setSessionMrid 登记微网当前的自平衡段ID（StartWithProcess/StartGridSOCMaintenanceWithProcess 调用）。
// 用于让 saveHistory 在历史落库时自动带上 session_mrid。
// sessionMrid 为空时等价于清空。
func (s *autoBalanceService) setSessionMrid(microgridMrid, sessionMrid string) {
	s.sessionMridMutex.Lock()
	if sessionMrid == "" {
		delete(s.sessionMrid, microgridMrid)
	} else {
		s.sessionMrid[microgridMrid] = sessionMrid
	}
	s.sessionMridMutex.Unlock()
}

// getSessionMrid 获取微网当前的自平衡段ID，未登记返回空串。
func (s *autoBalanceService) getSessionMrid(microgridMrid string) string {
	s.sessionMridMutex.RLock()
	defer s.sessionMridMutex.RUnlock()
	return s.sessionMrid[microgridMrid]
}

// clearSessionMrid 清除微网登记的自平衡段ID（Stop 时清空，避免脏数据漏到下一段）。
func (s *autoBalanceService) clearSessionMrid(microgridMrid string) {
	s.sessionMridMutex.Lock()
	delete(s.sessionMrid, microgridMrid)
	s.sessionMridMutex.Unlock()
}

// ===== Prometheus 监控 =====
//
// auto_balance_mrid_miss_total{type=pm|sm}  L1 + L3 全 miss 次数(告警指标,业务异常唯一信号)

var autoBalanceMridMiss = promauto.NewCounterVec(prometheus.CounterOpts{
	Name: "auto_balance_mrid_miss_total",
	Help: "pm/sm miss count after L1 + L3 both exhausted (alert metric)",
}, []string{"type"})

// checkSchedulerL1Health 调度循环 L1 健康检查:pm/sm 必须都已登记,
// 否则拒绝运行,防止产生"pm=空,sm=空"的历史脏数据。
//
// 防御场景:StartWithProcess/StartGridSOCMaintenanceWithProcess 路径上 pm/sm 必然非空;
// 外部若绕过 WithProcess 变体直接调 Start/StartGridSOCMaintenance,pm/sm 不会被登记——
// 此检查拦截此类误用,让脏数据无法落库,而不是出现后再人工清理。
func (s *autoBalanceService) checkSchedulerL1Health(microgridMrid string) bool {
	if s.getProcessMrid(microgridMrid) == "" {
		log.Errorf("微网%s L1 processMrid 为空,调度循环拒绝启动(必须用 StartWithProcess/StartGridSOCMaintenanceWithProcess 入口)", microgridMrid)
		return false
	}
	if s.getSessionMrid(microgridMrid) == "" {
		log.Errorf("微网%s L1 sessionMrid 为空,调度循环拒绝启动", microgridMrid)
		return false
	}
	return true
}

// StartGridSOCMaintenance 启动指定微网的并网SOC维护服务
func (s *autoBalanceService) StartGridSOCMaintenance(ctx context.Context, microgridMrid string) error {
	return s.startMicrogridService(ctx, microgridMrid, ModeGridSOCMaintenance, s.runGridSOCMaintenance, "并网SOC维护", func(taskCtx context.Context) {
		// 模式切换时取消光伏限功率（并网SOC维护不需要限功率）。
		// 在新任务 goroutine 内执行：传 taskCtx 以便期间被 Stop 时中止下发（流程中要求光伏受限）
		log.Infof("微网%s触发取消光伏限功率: 模式切换为并网SOC维护, 不需要限功率", microgridMrid)
		s.cancelAllPVLimPower(taskCtx, microgridMrid)
	})
}

// StartGridSOCMaintenanceWithProcess 启动并网SOC维护并登记所属整体流程。
// 语义同 StartWithProcess:processMrid 非空时落库历史自动串联;
//
//	sessionMrid 通过 L3 恢复(同 processMrid GROUP BY sm 取最新一段 / 未命中新生成)。
//
// 如需显式控制 sessionMrid 调 StartGridSOCMaintenanceWithProcessAndSession。
func (s *autoBalanceService) StartGridSOCMaintenanceWithProcess(ctx context.Context, microgridMrid, processMrid string) error {
	s.setProcessMrid(microgridMrid, processMrid)
	s.setSessionMrid(microgridMrid, s.resolveSessionMrid(ctx, microgridMrid, processMrid))
	return s.StartGridSOCMaintenance(ctx, microgridMrid)
}

// StartGridSOCMaintenanceWithProcessFreshSession 业务段切换场景专用(并网SOC维护版):同 processMrid
//
//	主动切到新段(并网成功),强制生成新 sessionMrid,完全跳过 L3 续接。
//
// 语义同 StartWithProcessFreshSession,详见该方法注释。
func (s *autoBalanceService) StartGridSOCMaintenanceWithProcessFreshSession(ctx context.Context, microgridMrid, processMrid string) error {
	s.setProcessMrid(microgridMrid, processMrid)
	sm := utils.GenerateSnowflakeIDStr()
	s.setSessionMrid(microgridMrid, sm)
	log.Infof("微网%s 业务段切换,强制新 sm=%s (同 pm 主动切段,SOC维护)", microgridMrid, sm)
	return s.StartGridSOCMaintenance(ctx, microgridMrid)
}

// StartGridSOCMaintenanceWithProcessAndSession 显式控制 sessionMrid 的变体(并网SOC维护版),
//
//	跳过 L3 恢复。sessionMrid 必须由调用方显式传入非空值。
func (s *autoBalanceService) StartGridSOCMaintenanceWithProcessAndSession(ctx context.Context, microgridMrid, processMrid, sessionMrid string) error {
	s.setProcessMrid(microgridMrid, processMrid)
	s.setSessionMrid(microgridMrid, sessionMrid)
	return s.StartGridSOCMaintenance(ctx, microgridMrid)
}

// runGridSOCMaintenance 并网SOC维护定时循环
func (s *autoBalanceService) runGridSOCMaintenance(ctx context.Context, microgridMrid string) {
	// L1 健康检查:pm/sm 必须非空,否则拒绝运行防止脏数据落库
	if !s.checkSchedulerL1Health(microgridMrid) {
		log.Errorf("微网%s并网SOC维护调度循环 L1 健康检查失败,自动停止", microgridMrid)
		s.StopGridSOCMaintenance(microgridMrid)
		return
	}

	log.Infof("微网%s的并网SOC维护定时任务已启动,目标调控周期%v(本轮耗时超过该值时实际周期被拉长)", microgridMrid, s.cycleInterval)

	// 立即执行一次；模式切换瞬间旧任务可能仍在执行而被守卫跳过，短时重试避免首个周期空窗
	start := time.Now()
	s.executeOnceWithRetry(ctx, microgridMrid)

	// 与自平衡调控保持一致：执行后补偿等待，耗时未超限时周期严格成立
	for {
		if !s.waitNextCycle(ctx, start, microgridMrid) {
			log.Infof("微网%s的并网SOC维护服务已完全停止(goroutine退出)", microgridMrid)
			return
		}
		start = time.Now()
		s.executeBalanceCycleWithGuard(microgridMrid)
	}
}

// executeGridSOCMaintenance 并网SOC维护执行逻辑
// 逐台设备独立判断SOC：
//
//	SOC < 50%  → 该设备单独充电（功率 = 额定功率 × StorageKeepPowerRatio）
//	50% ≤ SOC < 90% → 不动作（不下发命令）
//	SOC ≥ 90%  → 该设备单独停止（Free）
//
// checkGridConnectionAndHandleSOCExit 并网SOC维护专用自检：
// 只在并网状态下运行，遥信不可用或已离网时停止维护并记录历史。
// 返回 exit=true 表示本轮维护应立即结束。
func (s *autoBalanceService) checkGridConnectionAndHandleSOCExit(microgridMrid string) (exit bool) {
	connected, reliable, switchEntity := s.checkGridConnection(microgridMrid)
	if !reliable {
		s.gridYxMutex.Lock()
		s.gridYxLostCount[microgridMrid]++
		cnt := s.gridYxLostCount[microgridMrid]
		s.gridYxMutex.Unlock()
		log.Errorf("微网%s并网开关遥信不可用(连续%d次),并网SOC维护本轮不执行", microgridMrid, cnt)
		if cnt >= GridYxLostStopThreshold {
			prevState := s.GetState(microgridMrid)
			// SessionMrid 必须在 stopGridSOCMaintenanceNoWait 之前先取：stopInternal 内部 line 776
			// clearSessionMrid 会清掉登记,导致 saveHistory 自动推断拿不到,DB 写空。
			sessionMrid := s.getSessionMrid(microgridMrid)
			// 本函数运行在 run goroutine 栈内，必须用 NoWait 变体避免等待自身退出而死锁
			s.stopGridSOCMaintenanceNoWait(microgridMrid)
			s.saveHistory(&tautobalancehistory.TAutoBalanceHistory{
				Mrid:          utils.GenerateSnowflakeIDStr(),
				MicrogridMrid: microgridMrid,
				CycleTime:     time.Now().Format("2006-01-02 15:04:05"),
				PreviousState: prevState,
				TargetState:   string(Free),
				BalanceMode:   string(ModeGridSOCMaintenance),
				SessionMrid:   sessionMrid,
				Remark:        fmt.Sprintf("并网遥信连续%d次不可用,并网SOC维护自动停止", cnt),
			})
			switchName := ""
			if switchEntity != nil {
				switchName = switchEntity.Name
			}
			s.publishAutoBalanceAlarm(microgridMrid, fmt.Sprintf("%s并网遥信连续%d次不可用,并网SOC维护自动停止", switchName, cnt), switchEntity)
		}
		return true
	}
	s.gridYxMutex.Lock()
	delete(s.gridYxLostCount, microgridMrid)
	s.gridYxMutex.Unlock()
	if !connected {
		// 只停不切：SOC 维护仅在并网态运行，它检测到"已离网"意味着一次新的离网事件刚发生，
		// 此刻 PCS 仍处于并网跟随模式，本轮构网尚未执行。自平衡的物理前置是"储能已构网(VSG)"，
		// 该凭证只有黑启动构网序列完成(OffGrid+StepFinish 消息, subscribers.go)能提供；
		// DB 流程状态(status=AutoBalance)是上一轮离网事件的记录，证明不了本轮构网已完成。
		// 若在此切入自平衡，充放电指令会下发给未构网的储能，并与随后的构网控制争抢
		// (这正是 OffGrid+StepStart 要先停自平衡的原因)。故仅停止 SOC 维护，控制权交还
		// 黑启动链路：开关跳闸遥信 → uiot_yx_consumer 触发 OfflineProcess → 构网 →
		// 恢复负荷 → OffGrid+StepFinish → subscribers.go 启动自平衡(自平衡唯一合法入口)。
		log.Warnf("微网%s检测到已离网,并网SOC维护停止(只停不切,等待黑启动构网完成后由黑启动链路接管)", microgridMrid)
		prevState := s.GetState(microgridMrid)
		// SessionMrid 必须在 stop 之前先取：stopInternal 的 clearSessionMrid 会清空登记，
		// 之后 saveHistory 自动推断拿到空串，DB 写空 sm，前端按 sm 聚合时该段历史成孤儿。
		sessionMrid := s.getSessionMrid(microgridMrid)
		// 本函数运行在 run goroutine 栈内，必须用 NoWait 变体避免等待自身退出而死锁
		s.stopGridSOCMaintenanceNoWait(microgridMrid)
		s.saveHistory(&tautobalancehistory.TAutoBalanceHistory{
			Mrid:          utils.GenerateSnowflakeIDStr(),
			MicrogridMrid: microgridMrid,
			CycleTime:     time.Now().Format("2006-01-02 15:04:05"),
			PreviousState: prevState,
			TargetState:   string(Free),
			BalanceMode:   string(ModeGridSOCMaintenance),
			SessionMrid:   sessionMrid,
			Remark:        "检测到已离网,并网SOC维护自动停止(只停不切,等待黑启动构网完成后接管)",
		})
		// bs_state 清空为过渡态：当前既非 SOC 维护稳态也未进自平衡稳态，清空可防止
		// 服务重启时按过期的 grid_soc_maintenance 再拉起 SOC 维护空转；
		// 自平衡恢复只认 bs_state=auto_balance(仅由黑启动成功/并网失败两个合法入口写入)。
		s.MarkBSState(microgridMrid, "")
		// 此分支 reliable=true，switchEntity 不为 nil（checkGridConnection 仅在查询到设备且遥信完整时返回 reliable=true）
		s.publishAutoBalanceAlarm(microgridMrid, fmt.Sprintf("检测到%s状态已离网,并网SOC维护已自动停止,等待黑启动构网完成后接管调控", switchEntity.Name), switchEntity)
		return true
	}
	return false
}

// executeGridSOCMaintenance 并网SOC维护执行逻辑：
// 并网自检 → 设备加载与健康过滤 → 批量预读SOC/功率后逐台判断下发 → 汇总历史落库。
func (s *autoBalanceService) executeGridSOCMaintenance(microgridMrid string) {
	log.Infof("微网%s的并网SOC维护正在执行...", microgridMrid)

	// 阶段1：并网遥信自检。并网SOC维护只在并网状态下运行，
	// 若遥信不可用或实际已离网，由子函数负责停止维护并记录停止历史。
	if s.checkGridConnectionAndHandleSOCExit(microgridMrid) {
		return
	}

	history := &tautobalancehistory.TAutoBalanceHistory{
		Mrid:          utils.GenerateSnowflakeIDStr(),
		MicrogridMrid: microgridMrid,
		CycleTime:     time.Now().Format("2006-01-02 15:04:05"),
		BalanceMode:   string(ModeGridSOCMaintenance),
	}

	// 阶段2：设备加载与健康过滤（与储能自平衡调控周期共用 loadHealthyStorages）
	// 获取失败/无设备/无健康设备时已更新状态、写历史并返回结束原因（本轮提前结束）
	healthyStorages, _, exit := s.loadHealthyStorages(microgridMrid, history)
	if exit {
		return
	}

	// 当前储能总功率(SOC 维护模式下储能"现在在跑多少")——
	// 与自平衡周期共用同一条 Redis 批量读路径,数值在调 computeGridSOCActions
	// 内部 powerMap 的同源批次中可重算,但为保证 history 落库时序与读时刻一致,
	// 此处在调用前单独算一次,避免依赖 compute 内部局部变量。
	totalStoragePower := s.calculateTotalStoragePower(healthyStorages)

	// 阶段3：SOC/功率已批量预读，逐台设备独立判断并下发（循环内不再访问Redis）
	actions, totalControlPower, realControlPower, avgSOC, commandIssued := s.computeGridSOCActions(context.Background(), healthyStorages)

	// 阶段4：更新运行状态、汇总控制结果并写历史
	s.finalizeGridSOCMaintenance(microgridMrid, history, actions, totalControlPower, realControlPower, totalStoragePower, avgSOC, commandIssued)

	log.Infof("微网%s的并网SOC维护执行完成", microgridMrid)
}

// GridSOCAction 并网SOC维护单台设备动作枚举
type GridSOCAction string

const (
	GridSOCActionIdle     GridSOCAction = "idle"
	GridSOCActionSkipped  GridSOCAction = "skipped"
	GridSOCActionCharging GridSOCAction = "charging"
	GridSOCActionStop     GridSOCAction = "stop"
	GridSOCActionFailed   GridSOCAction = "failed"
)

// storageSOCAction 并网SOC维护单台设备动作记录（用于历史CommandResult与日志）
type storageSOCAction struct {
	Mrid        string        `json:"mrid"`
	SOC         float64       `json:"soc"`
	Action      GridSOCAction `json:"action"`
	TargetPower float64       `json:"targetPower,omitempty"`
	Error       string        `json:"error,omitempty"`
}

// computeGridSOCActions 批量预读健康储能SOC与实时功率，逐台设备独立判断：
// SOC<MinSOCThreshold 充电、区间内保持现状(idle)、>=MaxSOCThreshold 停止。
// 所有需下发的充电/停止命令统一收集后，一次 sendStorageControlCommandBatch 批量下发
// （单请求含多台），再按批量结果回填 actions，避免每台一次下发请求。
// 返回 (动作明细, 目标总控制功率, 真实下发的总控制功率, 平均SOC, 是否已下发命令)。
//   - totalControlPower  = 所有 GridSOCActionCharging 的 TargetPower 之和(算法"想让储能跑多少")
//   - realControlPower   = 仅 sendOK=true 的充电动作 TargetPower 之和(实际"下发了多少")
func (s *autoBalanceService) computeGridSOCActions(ctx context.Context, healthyStorages []*tbaseequipment.TBaseEquipment) (actions []storageSOCAction, totalControlPower float64, realControlPower float64, avgSOC float64, commandIssued bool) {
	// 先批量读取全部健康储能的SOC与实时功率，供平均SOC与逐台判断复用，
	// 避免循环内每台各发多次 Redis 往返
	socMap := s.getStorageSOCBatch(healthyStorages)
	powerMap := s.getStoragePowerBatch(healthyStorages)
	validCount := 0
	for _, storage := range healthyStorages {
		if storage == nil {
			continue
		}
		if soc := socMap[storage.Mrid]; soc >= 0 {
			avgSOC += soc
			validCount++
		}
	}
	if validCount > 0 {
		avgSOC /= float64(validCount)
	}

	// 逐台决策：无需下发的（idle/skipped/已充电跳过/已停止跳过）直接定案；
	// 需充电/需停止的收集进 cmdItems，最后统一批量下发
	type socDecision struct {
		storage   *tbaseequipment.TBaseEquipment
		soc       float64
		action    GridSOCAction // idle/skipped/charging/stop/failed
		errMsg    string
		power     float64          // 充电目标功率(负值)，停止为0
		sendState AutoBalanceState // 需要下发时的目标状态；空表示无需下发（去重跳过等）
		sendOK    bool             // 需下发且批量结果成功
	}
	decisions := make([]socDecision, 0, len(healthyStorages))
	cmdItems := make([]storageCmdItem, 0, len(healthyStorages))
	for _, storage := range healthyStorages {
		if storage == nil {
			continue
		}
		soc := socMap[storage.Mrid]
		d := socDecision{storage: storage, soc: soc}
		if soc < 0 {
			log.Warnf("并网SOC维护:储能设备%s SOC读取失败，保持上一周期指令（ PCS 本地保护兜底）", storage.Mrid)
			d.action = GridSOCActionSkipped
			d.errMsg = "SOC读取失败"
			decisions = append(decisions, d)
			continue
		}

		ratedPower := s.parseLedgerFloat(storage, "RatedPower")
		if ratedPower <= 0 {
			d.action = GridSOCActionSkipped
			d.errMsg = "额定功率无效"
			decisions = append(decisions, d)
			continue
		}

		currentPower := powerMap[storage.Mrid]

		if soc < MinSOCThreshold {
			controlPower := -ratedPower * StorageKeepPowerRatio
			// 若已处于充电状态，跳过重复下发
			if currentPower < -PowerDeadband {
				log.Debugf("并网SOC维护:储能设备%s已在充电中(currentPower=%.2f),跳过重复下发", storage.Mrid, currentPower)
				d.action = GridSOCActionCharging
				d.power = controlPower
				decisions = append(decisions, d)
				continue
			}
			d.action = GridSOCActionCharging
			d.power = controlPower
			d.sendState = Charging
			cmdItems = append(cmdItems, storageCmdItem{MRID: storage.Mrid + ":" + StoragePowerCmd, power: controlPower, state: Charging})
		} else if soc >= MaxSOCThreshold {
			// 若已接近停止，跳过重复下发
			if currentPower > -PowerDeadband && currentPower < PowerDeadband {
				log.Debugf("并网SOC维护:储能设备%s已接近停止(currentPower=%.2f),跳过重复下发", storage.Mrid, currentPower)
				d.action = GridSOCActionStop
				decisions = append(decisions, d)
				continue
			}
			d.action = GridSOCActionStop
			d.sendState = Free
			cmdItems = append(cmdItems, storageCmdItem{MRID: storage.Mrid + ":" + StoragePowerCmd, power: 0, state: Free})
		} else {
			d.action = GridSOCActionIdle
		}
		decisions = append(decisions, d)
	}

	// 按台区对充电功率进行上限约束：总充电功率不超过配变额定功率的50%
	if len(cmdItems) > 0 {
		// 1. 按台区分组汇总充电功率绝对值
		radioAreaPower := make(map[string]float64)
		radioAreaStorage := make(map[string]*tbaseequipment.TBaseEquipment)
		for i := range decisions {
			d := &decisions[i]
			if d.action == GridSOCActionCharging && d.sendState == Charging {
				// 台区字段为 *string：台账未关联台区时不可解引用（原实现会 panic，
				// 且 getTransformerRatedPowerByStorage 的判空防御在其之后，永远走不到）。
				// 此台无法归入任何台区统计，跳过限幅计算，仍按原目标功率下发。
				if d.storage.RadioAreaMrid == nil || *d.storage.RadioAreaMrid == "" {
					log.Warnf("并网SOC维护:储能设备%s未关联台区,跳过台区充电功率限幅统计", d.storage.Mrid)
					continue
				}
				ra := *d.storage.RadioAreaMrid
				radioAreaPower[ra] += -d.power // power为负值，取绝对值累加
				if radioAreaStorage[ra] == nil {
					radioAreaStorage[ra] = d.storage
				}
			}
		}

		// 2. 逐台区检查并限幅
		for ra, totalChargingPower := range radioAreaPower {
			storage := radioAreaStorage[ra]
			tfRatedPower, err := s.getTransformerRatedPowerByStorage(ctx, storage)
			if err != nil {
				log.Warnf("并网SOC维护:查询台区%s配变额定功率失败: %v, 跳过功率限幅", ra, err)
				continue
			}
			maxChargingPower := tfRatedPower * 0.5
			if totalChargingPower > maxChargingPower {
				ratio := maxChargingPower / totalChargingPower
				log.Warnf("并网SOC维护:台区%s充电功率%.2f kW超过配变额定功率50%%(%.2f kW), 等比例压缩为%.2f",
					ra, totalChargingPower, maxChargingPower, ratio)
				for i := range decisions {
					d := &decisions[i]
					// 未关联台区的充电台不参与任何台区压缩，也须跳过比较，避免解引用 nil 指针
					if d.action == GridSOCActionCharging && d.sendState == Charging &&
						d.storage.RadioAreaMrid != nil && *d.storage.RadioAreaMrid == ra {
						d.power *= ratio
					}
				}
			}
		}

		// 3. 基于限幅后的 decisions 重新组装 cmdItems
		cmdItems = cmdItems[:0]
		for i := range decisions {
			d := &decisions[i]
			if d.sendState != "" {
				cmdItems = append(cmdItems, storageCmdItem{
					MRID:  d.storage.Mrid + ":" + StoragePowerCmd,
					power: d.power,
					state: d.sendState,
				})
			}
		}

		// 3.4 SOC 维护前置：先批量下发"关同步使能"遥控(Value=0),仅针对本轮需要下发功率的储能。
		// 下发顺序要求：关同步使能 → 复位(Restart) → 调控值(PhW_Set)。
		// 关同步使能失败的设备从 cmdItems 中剔除,不再复位、不下发功率,标记为 Failed 便于汇总上报。
		if len(cmdItems) > 0 {
			suffix := ":" + StoragePowerCmd
			synItems := make([]storageRestartItem, 0, len(cmdItems))
			for _, it := range cmdItems {
				baseMRID := strings.TrimSuffix(it.MRID, suffix)
				synItems = append(synItems, storageRestartItem{
					MRID: baseMRID + ":" + StorageSynEnableYK,
				})
			}
			synResults := s.sendStorageSynDisableBatch(synItems)
			filtered := cmdItems[:0]
			for _, it := range cmdItems {
				baseMRID := strings.TrimSuffix(it.MRID, suffix)
				synMRID := baseMRID + ":" + StorageSynEnableYK
				if ok := synResults[synMRID]; ok {
					filtered = append(filtered, it)
				} else {
					log.Errorf("并网SOC维护:储能设备%s 关同步使能遥控失败, 本轮不复位且不下发功率", baseMRID)
					for i := range decisions {
						if decisions[i].storage != nil && decisions[i].storage.Mrid == baseMRID {
							decisions[i].action = GridSOCActionFailed
							decisions[i].errMsg = "syn_disable_failed, power skipped"
							decisions[i].sendState = "" // 防止后续功率失败处理逻辑再次覆盖 errMsg
							break
						}
					}
				}
			}
			cmdItems = filtered
		}

		// 3.5 SOC 维护前置：再批量下发复位遥控,仅针对本轮需要下发功率的储能。
		// 复位失败的设备从 cmdItems 中剔除,本轮不下发功率,标记为 Failed 便于汇总上报。
		if len(cmdItems) > 0 {
			suffix := ":" + StoragePowerCmd
			restartItems := make([]storageRestartItem, 0, len(cmdItems))
			for _, it := range cmdItems {
				baseMRID := strings.TrimSuffix(it.MRID, suffix)
				restartItems = append(restartItems, storageRestartItem{
					MRID: baseMRID + ":" + StorageRestartYK,
				})
			}
			restartResults := s.sendStorageRestartBatch(restartItems)
			// 过滤失败的设备:从 cmdItems 中剔除,并更新 decisions 中相应设备的动作状态
			filtered := cmdItems[:0]
			for _, it := range cmdItems {
				baseMRID := strings.TrimSuffix(it.MRID, suffix)
				restartMRID := baseMRID + ":" + StorageRestartYK
				if ok := restartResults[restartMRID]; ok {
					filtered = append(filtered, it)
				} else {
					log.Errorf("并网SOC维护:储能设备%s 复位遥控失败, 本轮不下发功率", baseMRID)
					for i := range decisions {
						if decisions[i].storage != nil && decisions[i].storage.Mrid == baseMRID {
							decisions[i].action = GridSOCActionFailed
							decisions[i].errMsg = "restart_failed, power skipped"
							decisions[i].sendState = "" // 防止后续功率失败处理逻辑再次覆盖 errMsg
							break
						}
					}
				}
			}
			cmdItems = filtered
		}
	}

	// 需下发命令统一批量下发（单请求一次），避免每台一次请求
	var batchResults map[string]bool
	if len(cmdItems) > 0 {
		batchResults = s.sendStorageControlCommandBatch(cmdItems)
	}

	// 按批量结果回填动作明细与总控制功率（逐台按原设备顺序输出）
	for i := range decisions {
		d := &decisions[i]
		storage := d.storage
		if d.sendState != "" {
			if batchResults != nil && batchResults[storage.Mrid+":"+StoragePowerCmd] {
				d.sendOK = true
			} else {
				d.action = GridSOCActionFailed
				d.errMsg = "命令批量下发失败"
				if d.sendState == Charging {
					log.Errorf("并网SOC维护:储能设备%s充电命令批量下发失败", storage.Mrid)
				} else {
					log.Errorf("并网SOC维护:储能设备%s停止命令批量下发失败", storage.Mrid)
				}
			}
		}

		switch d.action {
		case GridSOCActionCharging:
			if d.sendOK {
				log.Infof("并网SOC维护:储能设备%s SOC=%.2f%% < %.0f%%，开始充电 %.2f kW",
					storage.Mrid, d.soc, MinSOCThreshold, d.power)
				commandIssued = true
				// 真实下发的调控功率:仅累加 sendOK 的充电功率
				realControlPower += d.power
			}
			actions = append(actions, storageSOCAction{Mrid: storage.Mrid, SOC: d.soc, Action: GridSOCActionCharging, TargetPower: d.power})
			totalControlPower += d.power
		case GridSOCActionStop:
			if d.sendOK {
				log.Infof("并网SOC维护:储能设备%s SOC=%.2f%% >= %.0f%%，停止充电",
					storage.Mrid, d.soc, MaxSOCThreshold)
				commandIssued = true
			}
			actions = append(actions, storageSOCAction{Mrid: storage.Mrid, SOC: d.soc, Action: GridSOCActionStop})
		case GridSOCActionSkipped:
			actions = append(actions, storageSOCAction{Mrid: storage.Mrid, SOC: d.soc, Action: GridSOCActionSkipped, Error: d.errMsg})
		case GridSOCActionFailed:
			actions = append(actions, storageSOCAction{Mrid: storage.Mrid, SOC: d.soc, Action: GridSOCActionFailed, Error: d.errMsg})
		default: // idle
			actions = append(actions, storageSOCAction{Mrid: storage.Mrid, SOC: d.soc, Action: GridSOCActionIdle})
		}
	}
	return actions, totalControlPower, realControlPower, avgSOC, commandIssued
}

// finalizeGridSOCMaintenance 更新运行状态并汇总并网SOC维护历史：
// 设置 PreviousState/TargetState/平均SOC/三组功率字段/动作明细/执行结果并落库。
// 三组功率语义:
//   - totalStoragePower  当前储能总功率(储能"现在在跑多少")
//   - totalControlPower  目标调控功率(算法"想让储能跑多少")
//   - realControlPower   真实下发的调控功率(实际"下发了多少")
func (s *autoBalanceService) finalizeGridSOCMaintenance(microgridMrid string, history *tautobalancehistory.TAutoBalanceHistory,
	actions []storageSOCAction, totalControlPower, realControlPower, totalStoragePower, avgSOC float64, commandIssued bool) {
	// 避免停止后残留 GridSOCMaintenance 状态与过期历史（状态由守卫收尾兜底收敛为Free）。
	if !s.isRunning(microgridMrid) {
		log.Warnf("微网%s并网SOC维护执行期间服务已被停止,本轮状态与历史不更新", microgridMrid)
		return
	}
	history.PreviousState = s.setStateWithPrevious(microgridMrid, GridSOCMaintenance)
	history.TargetState = string(GridSOCMaintenance)
	history.AvgSoc = avgSOC
	history.TotalStoragePower = totalStoragePower
	history.TotalControlPower = totalControlPower
	history.RealControlPower = realControlPower
	history.CommandIssued = commandIssued
	if resultJSON, err := json.Marshal(actions); err == nil {
		history.CommandResult = string(resultJSON)
	}
	history.Remark = fmt.Sprintf("并网SOC维护: %d台设备参与,总充电功率=%.2f kW", len(actions), totalControlPower)
	s.saveHistory(history)
}

// parseEquipmentPowerFromTelemetry 从已读回的 Redis 遥测数据中解析单台设备的功率值
// 质量无效/缺字段/数据缺失时返回 0 并打印警告
func parseEquipmentPowerFromTelemetry(mrid, ycField, key string, data map[string]map[string]string) float64 {
	if data == nil {
		log.Warnf("获取设备功率失败: 设备=%s, 属性=%s, Redis返回数据为nil", mrid, ycField)
		return 0
	}
	d, ok := data[key]
	if !ok || d == nil {
		log.Warnf("获取设备功率失败: 设备=%s, 属性=%s, 未找到key=%s的遥测数据", mrid, ycField, key)
		return 0
	}
	quality, ok := d["quality"]
	if !ok {
		log.Warnf("获取设备功率失败: 设备=%s, 属性=%s, 遥测数据缺少quality字段", mrid, ycField)
		return 0
	}
	if cast.ToInt(quality) != 1 {
		log.Warnf("获取设备功率失败: 设备=%s, 属性=%s, 数据质量无效, quality=%s", mrid, ycField, quality)
		return 0
	}
	val, ok := d["value"]
	if !ok {
		log.Warnf("获取设备功率失败: 设备=%s, 属性=%s, 遥测数据缺少value字段", mrid, ycField)
		return 0
	}
	return cast.ToFloat64(val)
}

// getEquipmentPowerBatch 批量读取多台设备同一功率属性的实时值（单次 Redis 往返）
// 返回 map[mrid]功率；读取失败/质量无效的台返回 0。
// 热路径（executeBalanceCycle/executeGridSOCMaintenance）应优先使用本方法避免逐台往返。
func (s *autoBalanceService) getEquipmentPowerBatch(equipments []*tbaseequipment.TBaseEquipment, ycField string) map[string]float64 {
	result := make(map[string]float64, len(equipments))
	if len(equipments) == 0 {
		return result
	}

	type item struct {
		mrid string
		key  string
	}
	keys := make([]string, 0, len(equipments))
	items := make([]item, 0, len(equipments))
	for _, equipment := range equipments {
		if equipment == nil {
			continue
		}
		key := fmt.Sprintf("%s%s:%s", common_config.T_DT_YC, equipment.Mrid, ycField)
		items = append(items, item{mrid: equipment.Mrid, key: key})
		keys = append(keys, key)
	}
	if len(items) == 0 {
		return result
	}

	data, err := s.pipGetData(keys)
	if err != nil {
		log.Warnf("批量获取%d台设备功率失败, 属性=%s, Redis查询出错: %v", len(items), ycField, err)
		return result
	}
	for _, it := range items {
		result[it.mrid] = parseEquipmentPowerFromTelemetry(it.mrid, ycField, it.key, data)
	}
	return result
}

// getStoragePowerBatch 批量读取多台储能设备实时功率（见 getEquipmentPowerBatch）
func (s *autoBalanceService) getStoragePowerBatch(storages []*tbaseequipment.TBaseEquipment) map[string]float64 {
	return s.getEquipmentPowerBatch(storages, StoragePowerYC)
}

// calculateTotalPVPower 计算指定微网所有光伏设备的总功率
func (s *autoBalanceService) calculateTotalPVPower(microgridMrid string) (float64, error) {
	var pvs []*tbaseequipment.TBaseEquipment
	pvType := equipment_type_enum.PHOTOVOLTAIC.GetEquipmentTypeLabel()
	err := s.srv.Store().GetGORMDB().
		Where("equipment_type = ?", pvType).
		Where("power_area_mrid = ?", microgridMrid).
		Find(&pvs).Error
	if err != nil {
		return 0, fmt.Errorf("query PV equipments failed: %w", err)
	}

	total := 0.0
	powerMap := s.getEquipmentPowerBatch(pvs, PVPowerYC)
	for _, pv := range pvs {
		if pv == nil {
			continue
		}
		total += powerMap[pv.Mrid]
	}
	return total, nil
}

// calculateTotalTransformerPower 计算指定微网所有配变设备的总交换功率
func (s *autoBalanceService) calculateTotalTransformerPower(microgridMrid string) float64 {
	var transformers []*tbaseequipment.TBaseEquipment
	transformerType := equipment_type_enum.TRANSFORMER.GetEquipmentTypeLabel()
	err := s.srv.Store().GetGORMDB().
		Where("equipment_type = ?", transformerType).
		Where("power_area_mrid = ?", microgridMrid).
		Find(&transformers).Error
	if err != nil {
		log.Warnf("储能自平衡服务:查询微网%s配变设备失败: %v", microgridMrid, err)
		return 0
	}

	total := 0.0
	powerMap := s.getEquipmentPowerBatch(transformers, TransformerPowerYC)
	for _, t := range transformers {
		if t == nil {
			continue
		}
		total += powerMap[t.Mrid]
	}
	return total
}

// calculateChargingPower 计算指定微网所有充电枪设备的总功率
func (s *autoBalanceService) calculateChargingPower(microgridMrid string) float64 {
	var chargers []*tbaseequipment.TBaseEquipment
	chargerType := equipment_type_enum.CHARGING.GetEquipmentTypeLabel()
	err := s.srv.Store().GetGORMDB().
		Where("equipment_type = ?", chargerType).
		Where("power_area_mrid = ?", microgridMrid).
		Find(&chargers).Error
	if err != nil {
		log.Warnf("储能自平衡服务:查询微网%s充电枪设备失败: %v", microgridMrid, err)
		return 0
	}

	total := 0.0
	powerMap := s.getEquipmentPowerBatch(chargers, ChargeGunPowerYC)
	for _, c := range chargers {
		if c == nil {
			continue
		}
		total += powerMap[c.Mrid]
	}
	return total
}

// calculateTotalStoragePower 计算指定微网所有储能设备的总出力(kW)
// 正值表示放电，负值表示充电
func (s *autoBalanceService) calculateTotalStoragePower(storages []*tbaseequipment.TBaseEquipment) float64 {
	totalPower := 0.0
	powerMap := s.getStoragePowerBatch(storages)
	for _, storage := range storages {
		if storage == nil {
			continue
		}
		totalPower += powerMap[storage.Mrid]
	}
	return totalPower
}

// getTransformerRatedPowerByStorage 通过储能设备查询其所属台区的配变额定功率(kW)
// 查询链路: 储能设备.RadioAreaMrid → 配变( equipment_type=10001 ) → 台账 RatedPower
func (s *autoBalanceService) getTransformerRatedPowerByStorage(ctx context.Context, storage *tbaseequipment.TBaseEquipment) (float64, error) {
	if storage == nil {
		return 0, fmt.Errorf("储能设备指针为nil")
	}
	if storage.RadioAreaMrid == nil || *storage.RadioAreaMrid == "" {
		return 0, fmt.Errorf("储能设备%s未关联台区", storage.Mrid)
	}
	radioAreaMrid := *storage.RadioAreaMrid

	// 查缓存（按台区缓存，同一台区多储能共享）
	s.transformerPowerMutex.RLock()
	if val, ok := s.transformerPowerCache[radioAreaMrid]; ok {
		if expire, ok2 := s.transformerPowerCacheTime[radioAreaMrid]; ok2 && time.Now().Before(expire) {
			s.transformerPowerMutex.RUnlock()
			return val, nil
		}
	}
	s.transformerPowerMutex.RUnlock()

	// 缓存过期或不存在，清理可能存在的过期项
	s.transformerPowerMutex.Lock()
	if expire, ok := s.transformerPowerCacheTime[radioAreaMrid]; ok && time.Now().After(expire) {
		delete(s.transformerPowerCache, radioAreaMrid)
		delete(s.transformerPowerCacheTime, radioAreaMrid)
	}
	if val, ok := s.transformerPowerCache[radioAreaMrid]; ok {
		s.transformerPowerMutex.Unlock()
		return val, nil
	}
	s.transformerPowerMutex.Unlock()

	// 查询台区下的配变（一个台区只有一个配变）
	var transformer tbaseequipment.TBaseEquipment
	err := s.srv.Store().GetGORMDB().WithContext(ctx).
		Model(&tbaseequipment.TBaseEquipment{}).
		Where("equipment_type = ?", equipment_type_enum.TRANSFORMER.GetEquipmentTypeLabel()).
		Where("radio_area_mrid = ?", radioAreaMrid).
		First(&transformer).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return 0, fmt.Errorf("台区%s下未查询到配变", radioAreaMrid)
		}
		return 0, fmt.Errorf("查询台区%s配变失败: %w", radioAreaMrid, err)
	}

	// 解析配变台账中的额定功率
	ratedPower := s.parseLedgerFloat(&transformer, "RatedPower")
	if ratedPower <= 0 {
		return 0, fmt.Errorf("配变%s台账中额定功率无效或缺失", transformer.Mrid)
	}

	// 写入缓存
	s.transformerPowerMutex.Lock()
	s.transformerPowerCache[radioAreaMrid] = ratedPower
	s.transformerPowerCacheTime[radioAreaMrid] = time.Now().Add(CacheTTL)
	s.transformerPowerMutex.Unlock()

	return ratedPower, nil
}

// calculateStorageRemainingEnergy 计算储能剩余电量(kWh)与加权平均SOC(%)
// 公式：剩余电量 = Σ(SOC_i(%) * 额定容量_i)；加权SOC = Σ(SOC_i * 容量_i) / Σ(容量_i)
// SOC无效(<0)时按0%纳入计算：容量计入分母，剩余电量按0累加，保守估计避免误判高SOC。
// socMap 由调用方通过 getStorageSOCBatch 预读传入，避免本方法内部重复发起 Redis 往返。
func (s *autoBalanceService) calculateStorageRemainingEnergy(storages []*tbaseequipment.TBaseEquipment, socMap map[string]float64) (remainingEnergy, weightedSOC float64) {
	var totalValidCapacity float64
	for _, storage := range storages {
		if storage == nil {
			continue
		}
		soc := socMap[storage.Mrid]
		capacity := s.parseLedgerFloat(storage, "RatedCapacity")
		if capacity <= 0 {
			continue
		}
		totalValidCapacity += capacity
		if soc < 0 {
			// SOC无效时按0%纳入：remainingEnergy不增加，但容量已计入分母
			continue
		}
		// SOC是百分比，转换为小数后乘以额定容量
		remainingEnergy += soc / 100.0 * capacity
	}
	if totalValidCapacity > 0 {
		weightedSOC = remainingEnergy / totalValidCapacity * 100.0
	}
	return
}

// GetOverview 获取指定微网的自平衡实时总览数据
func (s *autoBalanceService) GetOverview(microgridMrid string) (*auto_balance.OverviewVO, error) {
	// 1. 获取该微网的所有储能设备
	storages, err := s.getStorageEquipments(microgridMrid)
	if err != nil {
		return nil, fmt.Errorf("获取储能设备失败: %w", err)
	}

	// 2. 计算总光伏功率
	totalPVPower, err := s.calculateTotalPVPower(microgridMrid)
	if err != nil {
		return nil, fmt.Errorf("计算光伏功率失败: %w", err)
	}

	// 3. 计算储能总出力
	storagePower := s.calculateTotalStoragePower(storages)

	// 4-5. 批量读取 SOC 后同时计算剩余电量和加权平均 SOC（避免 2 次 Redis 往返）
	socMap := s.getStorageSOCBatch(storages)
	storageRemaining, avgSOC := s.calculateStorageRemainingEnergy(storages, socMap)

	// 6. 获取储能实时状态：充电/放电/故障/空闲
	// 全部故障遥信一次批量读取（单次 Redis 往返）后统一判定
	state := string(Free)
	faultSet := s.collectStorageFaultSet(storages)
	for _, storage := range storages {
		if storage != nil && faultSet[storage.Mrid] {
			state = string(Fault)
			break
		}
	}
	if state != string(Fault) {
		if storagePower > PowerDeadband {
			state = string(Discharging)
		} else if storagePower < -PowerDeadband {
			state = string(Charging)
		} else {
			state = string(Free)
		}
	}

	// 6.5 组装每台储能明细列表 复用本函数内已读好的 socMap 和 faultSet,仅多发一次功率批量读取。
	powerMap := s.getStoragePowerBatch(storages)
	storageItems := make([]auto_balance.StorageItemVO, 0, len(storages))
	for _, storage := range storages {
		if storage == nil {
			continue
		}
		soc := socMap[storage.Mrid]
		power := powerMap[storage.Mrid]
		ratedCapacity := s.parseLedgerFloat(storage, "RatedCapacity")

		// 单台状态:故障优先,否则按功率符号 + 死区判定(与整体状态逻辑保持一致)
		var itemState auto_balance.StorageItemState
		switch {
		case faultSet[storage.Mrid]:
			itemState = auto_balance.StorageItemStateFault
		case power > PowerDeadband:
			itemState = auto_balance.StorageItemStateDischarging
		case power < -PowerDeadband:
			itemState = auto_balance.StorageItemStateCharging
		default:
			itemState = auto_balance.StorageItemStateIdle
		}

		// 剩余电量 = SOC/100 × 额定容量;SOC 或额定容量无效时记 0,
		// 前端可据此显示"—"或"未知",避免误以为有数据。
		var remainingEnergy float64
		if soc >= 0 && ratedCapacity > 0 {
			remainingEnergy = soc / 100.0 * ratedCapacity
		}

		storageItems = append(storageItems, auto_balance.StorageItemVO{
			Mrid:            storage.Mrid,
			Name:            storage.Name,
			SOC:             soc,
			CurrentPower:    power,
			State:           itemState,
			RemainingEnergy: remainingEnergy,
		})
	}

	// 7. 自平衡/并网SOC维护服务是否运行中（bool）。
	isRunning := s.getMode(microgridMrid) == ModeAutoBalance

	// 8. 配变交换功率
	transformerPower := s.calculateTotalTransformerPower(microgridMrid)

	// 9. 可控负荷 = 充电枪实时功率之和
	controllableLoad := s.calculateChargingPower(microgridMrid)

	// 10. 总负荷 = 配变 + 储能 + 光伏 = 不可采集负荷 + 充电枪
	totalLoadPower := transformerPower + storagePower + totalPVPower

	return &auto_balance.OverviewVO{
		CurrentTime:      time.Now().Format("2006-01-02 15:04:05"),
		TotalLoadPower:   totalLoadPower,
		ControllableLoad: controllableLoad,
		NewEnergyPower:   totalPVPower,
		StoragePower:     storagePower,
		StorageRemaining: storageRemaining,
		BalanceState:     state,
		StorageSOC:       avgSOC,
		IsRunning:        isRunning,
		Storages:         storageItems,
	}, nil
}

// microgridConfig 微网设备配置快照(用于 QueryHistory 装配 VO 时的"配置感知")。
// 设计动机:前端按"配了什么资源展示什么"——无负荷设备就展示"无负荷",有负荷但本周期为 0
// (空载)就展示"0 kW"。装配时根据本结构决定字段为 nil(未配)或具体值(已配,可能为 0)。
type microgridConfig struct {
	// 是否有负荷设备(NORMAL_LOAD)
	HasLoad bool
	// 是否有光伏设备(PHOTOVOLTAIC)
	HasPV bool
	// 是否有储能设备(STORAGE)
	// 同时管控 RealControlPower / TotalControlPower 的配置感知(目标都是储能)。
	HasStorage bool
	// 是否有风机设备(WIND)
	HasWind bool
	// 是否有沼气设备(BIOGAS)
	HasBiogas bool
	// 是否有充电桩设备(CHARGING)
	HasChargingPile bool
}

// loadMicrogridConfigs 批量预取微网的设备配置快照,按 radio_area_mrid 索引。
// 包级函数(非方法)以便 blackStartService.QueryProcessPage 等其他 service 复用同一份"配置感知"逻辑。
// SQL 命中 equipment_type ∈ {NORMAL_LOAD, PHOTOVOLTAIC, STORAGE, WIND, BIOGAS, CHARGING}
// 的行(其它设备类型如 BREAKER/QYCOMMBOARD 不影响 power 字段展示,无需查询)。
// 在线状态:用 active=1 过滤(设备离线视为"无数据")。
func loadMicrogridConfigs(ctx *gin.Context, db *gorm.DB, microgridMrids []string) (map[string]*microgridConfig, error) {
	configs := make(map[string]*microgridConfig, len(microgridMrids))
	for _, mrid := range microgridMrids {
		if mrid != "" {
			configs[mrid] = &microgridConfig{}
		}
	}
	if len(configs) == 0 {
		return configs, nil
	}

	// 转 []string 给 IN 查询
	mrids := make([]string, 0, len(configs))
	for k := range configs {
		mrids = append(mrids, k)
	}
	// 设备类型 label(数据库存的是 int id)
	loadLabel := equipment_type_enum.NORMAL_LOAD.GetEquipmentTypeLabel()
	pvLabel := equipment_type_enum.PHOTOVOLTAIC.GetEquipmentTypeLabel()
	storageLabel := equipment_type_enum.STORAGE.GetEquipmentTypeLabel()
	windLabel := equipment_type_enum.WIND.GetEquipmentTypeLabel()
	biogasLabel := equipment_type_enum.BIOGAS.GetEquipmentTypeLabel()
	chargingLabel := equipment_type_enum.CHARGING.GetEquipmentTypeLabel()

	type equipRow struct {
		RadioAreaMrid string
		EquipmentType int
	}
	var rows []equipRow
	if err := db.WithContext(ctx).
		Table(tbaseequipment.TableNameTBaseEquipment).
		Select("radio_area_mrid, equipment_type").
		Where("radio_area_mrid IN ?", mrids).
		Where("equipment_type IN ?", []int{loadLabel, pvLabel, storageLabel, windLabel, biogasLabel, chargingLabel}).
		Where("active = 1").
		Find(&rows).Error; err != nil {
		return nil, fmt.Errorf("查询微网设备配置失败: %w", err)
	}

	for _, r := range rows {
		cfg, ok := configs[r.RadioAreaMrid]
		if !ok || cfg == nil {
			continue
		}
		switch r.EquipmentType {
		case loadLabel:
			cfg.HasLoad = true
		case pvLabel:
			cfg.HasPV = true
		case storageLabel:
			cfg.HasStorage = true
		case windLabel:
			cfg.HasWind = true
		case biogasLabel:
			cfg.HasBiogas = true
		case chargingLabel:
			cfg.HasChargingPile = true
		}
	}
	return configs, nil
}

// setPtrFloat64 配置感知赋值 helper(包级,跨 service 共享):
//
//	has=true 且 src 非 nil → dst 指向 *src(可能为 0);否则 dst = nil
//	必填字段传 &record.X(float64 地址);预留字段 Model 端是 *float64,同样传地址,
//	内部 nil-safe 处理。
//
// 用于 QueryHistory / QueryProcessPage 装配 VO/TimelineCycle 时的"未配设备字段置 nil"逻辑。
func setPtrFloat64(has bool, src *float64, dst **float64) {
	if has && src != nil {
		v := *src
		*dst = &v
	} else {
		*dst = nil
	}
}

// QueryHistory 分页查询自平衡调控记录
func (s *autoBalanceService) QueryHistory(ctx *gin.Context, dto *auto_balance.AutoBalanceHistoryQueryDTO) (*auto_balance.AutoBalanceHistoryPageVO, error) {
	if dto == nil {
		return nil, fmt.Errorf("查询参数不能为空")
	}

	// 入参防御：避免除零和负偏移
	page := dto.Page
	size := dto.Size
	if page <= 0 {
		page = 1
	}
	if size <= 0 {
		size = 10
	}

	// 1. 构建基础查询
	buildQuery := func(db *gorm.DB) *gorm.DB {
		if dto.MicrogridMrid != "" {
			db = db.Where("microgrid_mrid = ?", dto.MicrogridMrid)
		}
		if dto.StartTime != "" {
			db = db.Where("cycle_time >= ?", dto.StartTime)
		}
		if dto.EndTime != "" {
			db = db.Where("cycle_time <= ?", dto.EndTime)
		}
		if dto.TargetState != "" {
			db = db.Where("target_state = ?", dto.TargetState)
		}
		if dto.BalanceMode != "" {
			db = db.Where("balance_mode = ?", dto.BalanceMode)
		}
		return db
	}

	db := s.srv.Store().GetGORMDB().Model(&tautobalancehistory.TAutoBalanceHistory{})

	// 2. 查询总数（使用 Session 隔离，避免 Count 污染 query 状态）
	var total int64
	if err := buildQuery(db).Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, fmt.Errorf("查询总数失败: %w", err)
	}

	// 3. 分页查询（重新构建查询链，不依赖 Count 后的状态）
	offset := (page - 1) * size
	var records []tautobalancehistory.TAutoBalanceHistory
	if err := buildQuery(db).
		Order("cycle_time DESC").
		Limit(int(size)).
		Offset(int(offset)).
		Find(&records).Error; err != nil {
		return nil, fmt.Errorf("查询数据失败: %w", err)
	}

	// 4. 预取微网设备配置快照(配置感知:无负荷/无光伏等设备时,对应功率字段装配为 nil)
	// 复用同一份 IN 查询,避免 N+1。
	microgridMrids := make([]string, 0, len(records))
	for _, r := range records {
		if r.MicrogridMrid != "" {
			microgridMrids = append(microgridMrids, r.MicrogridMrid)
		}
	}
	configs, err := loadMicrogridConfigs(ctx, s.srv.Store().GetGORMDB(), microgridMrids)
	if err != nil {
		// 配置查询失败不阻塞主流程,降级为"全部按未配置"处理(所有 power 字段 nil),
		// 避免一个辅助查询的失败导致历史查询不可用。记 warn 便于后续排查。
		log.Warnf("loadMicrogridConfigs 失败,降级为全部 nil: %v", err)
		configs = make(map[string]*microgridConfig, len(microgridMrids))
		for _, mrid := range microgridMrids {
			configs[mrid] = &microgridConfig{}
		}
	}

	// 配置感知赋值 helper:has=true 且 src 非 nil → dst 指向 *src;否则 nil
	//   必填字段:src 是 &record.TotalLoadPower(float64 地址)
	//   预留字段:src 本身是 *float64,内部已 nil-safe
	setPtr := setPtrFloat64

	// 5. 转换为 VO
	vos := make([]auto_balance.AutoBalanceHistoryVO, 0, len(records))
	for _, record := range records {
		cfg := configs[record.MicrogridMrid]
		if cfg == nil {
			cfg = &microgridConfig{} // 兜底:微网没查到配置(没设备)→ 全部 nil
		}
		vo := auto_balance.AutoBalanceHistoryVO{
			Mrid:                record.Mrid,
			MicrogridMrid:       record.MicrogridMrid,
			CycleTime:           record.CycleTime,
			TargetState:         record.TargetState,
			PreviousState:       record.PreviousState,
			AvgSoc:              record.AvgSoc,
			TotalRatedCapacity:  record.TotalRatedCapacity,
			HealthyStorageCount: record.HealthyStorageCount,
			TotalStorageCount:   record.TotalStorageCount,
			CommandIssued:       record.CommandIssued,
			CommandResult:       record.CommandResult,
			Remark:              record.Remark,
			BalanceMode:         record.BalanceMode,
			// PowerDiff 已废弃,不做配置感知,保持 float64
			PowerDiff: record.PowerDiff,
		}
		// 配置感知字段:未配设备 → nil;已配 → 字段值(可能为 0)
		setPtr(cfg.HasLoad, &record.TotalLoadPower, &vo.TotalLoadPower)
		setPtr(cfg.HasPV, &record.TotalPvPower, &vo.TotalPvPower)
		setPtr(cfg.HasStorage, &record.TotalStoragePower, &vo.TotalStoragePower)
		setPtr(cfg.HasStorage, &record.RealControlPower, &vo.RealControlPower) // 调控目标=储能
		setPtr(cfg.HasStorage, &record.TotalControlPower, &vo.TotalControlPower)
		// 预留字段 Model 端是 float64,此处加 & 取址(与必填字段保持一致的 setPtr 调用形式)
		setPtr(cfg.HasWind, &record.WindPower, &vo.WindPower)
		setPtr(cfg.HasBiogas, &record.BiogasPower, &vo.BiogasPower)
		setPtr(cfg.HasChargingPile, &record.ChargingPilePower, &vo.ChargingPilePower)
		vos = append(vos, vo)
	}

	// 5. 计算总页数
	pages := (total + size - 1) / size

	// 6. 返回分页结果
	return &auto_balance.AutoBalanceHistoryPageVO{
		Page:    page,
		Size:    size,
		Total:   total,
		Pages:   pages,
		Records: vos,
	}, nil
}

// GetStorageStatus 获取指定微网下全部储能设备的实时状态
func (s *autoBalanceService) GetStorageStatus(microgridMrid string) (*auto_balance.StorageStatusVO, error) {
	// 1. 获取该微网的所有储能设备
	storages, err := s.getStorageEquipments(microgridMrid)
	if err != nil {
		return nil, fmt.Errorf("获取储能设备失败: %w", err)
	}

	// 2. 批量读取实时SOC与功率，避免逐台各发多次 Redis 往返
	socMap := s.getStorageSOCBatch(storages)
	powerMap := s.getStoragePowerBatch(storages)
	items := make([]auto_balance.StorageItemVO, 0, len(storages))
	for _, storage := range storages {
		if storage == nil {
			continue
		}

		soc := socMap[storage.Mrid]
		power := powerMap[storage.Mrid]

		var state auto_balance.StorageItemState
		switch {
		case power > 0:
			state = auto_balance.StorageItemStateDischarging
		case power < 0:
			state = auto_balance.StorageItemStateCharging
		default:
			state = auto_balance.StorageItemStateIdle
		}

		items = append(items, auto_balance.StorageItemVO{
			Mrid:         storage.Mrid,
			Name:         storage.Name,
			SOC:          soc,
			CurrentPower: power,
			State:        state,
		})
	}

	return &auto_balance.StorageStatusVO{
		MicrogridMrid:        microgridMrid,
		IsGridSOCMaintaining: s.getMode(microgridMrid) == ModeGridSOCMaintenance,
		Storages:             items,
	}, nil
}

// pvParamItem 单台光伏的设点参数项
type pvParamItem struct {
	MRID       string // 完整 MRID（含参数名后缀）
	paramValue any    // 参数值
}

// sendPVParamOne 单点下发一台光伏的设点命令（单请求仅含一个点）。
// 逐台下发的原因：单台通信异常只影响该台，不会让整批一起等超时；
// 同时使光伏阶段预算可以按"台"粒度截断。等待超时取 pvPointWaitTimeoutSec。
func (s *autoBalanceService) sendPVParamOne(it pvParamItem) bool {
	return s.sendPVParamOneWithWait(it, pvPointWaitTimeoutSec)
}

// sendPVParamOneWithWait 同 sendPVParamOne，但可指定等待超时(秒)。
// 供取消限功率路径使用更短超时（见 pvCancelWaitTimeoutSec）。
func (s *autoBalanceService) sendPVParamOneWithWait(it pvParamItem, waitSec int) bool {
	if it.MRID == "" {
		return false
	}
	req := model.SetpointReqInfo{
		ReqInfo: model.ReqInfo{
			Operator: AutoBalanceOperator,
			UUID:     utils.GenerateSnowflakeIDStr(),
			Time:     time.Now().UnixMilli(),
		},
		Data: []model.SetpointReqData{{
			BaseData: model.BaseData{
				MRID: it.MRID,
				Type: 2,
			},
			FloatValue:   float32(cast.ToFloat64(it.paramValue)),
			BatchGroupID: utils.GenerateSnowflakeIDStr(),
		}},
	}
	results, err := s.controllerService.SendSetCmdSynDetailWithTimeout(req, waitSec)
	if err != nil {
		log.Errorf("设点命令单点下发失败(mrid=%s): %v", it.MRID, err)
		return false
	}
	for _, r := range results {
		if r.Mrid == it.MRID {
			return r.Result == conf.YKRspResultSuccess
		}
	}
	// 未返回结果视为失败（采集未应答）
	return false
}

// sendPVYkOne 单点下发一台光伏的遥控命令，语义与 sendPVParamOne 一致。
func (s *autoBalanceService) sendPVYkOne(it pvParamItem) bool {
	return s.sendPVYkOneWithWait(it, pvPointWaitTimeoutSec)
}

// sendPVYkOneWithWait 同 sendPVYkOne，但可指定等待超时(秒)。
func (s *autoBalanceService) sendPVYkOneWithWait(it pvParamItem, waitSec int) bool {
	if it.MRID == "" {
		return false
	}
	req := model.CtrlReqInfo{
		ReqInfo: model.ReqInfo{
			Operator: AutoBalanceOperator,
			UUID:     utils.GenerateSnowflakeIDStr(),
			Time:     time.Now().UnixMilli(),
		},
		Data: []model.CtrlReqData{{
			MRID:         it.MRID,
			Value:        cast.ToFloat64(it.paramValue),
			Type:         3, // Directctrl: 直接控制
			BatchGroupID: utils.GenerateSnowflakeIDStr(),
		}},
	}
	results, err := s.controllerService.SendYkCmdSynDetailWithTimeout(req, waitSec)
	if err != nil {
		log.Errorf("遥控命令单点下发失败(mrid=%s): %v", it.MRID, err)
		return false
	}
	for _, r := range results {
		if r.Mrid == it.MRID {
			return r.Result == conf.YKRspResultSuccess
		}
	}
	return false
}

// sendPVSwitchOne 单台下发"限功率开关启用"命令（遥控点/设点点按配置选择通道）
func (s *autoBalanceService) sendPVSwitchOne(pvMrid string) bool {
	it := pvParamItem{MRID: pvMrid + ":" + PVLimSwitchCtl, paramValue: PVLimEnabledValue}
	if s.pvLimSwitchIsYK {
		return s.sendPVYkOne(it)
	}
	return s.sendPVParamOne(it)
}

// sendPVPowerOne 单台下发限功率档位值（P_LimVal）
func (s *autoBalanceService) sendPVPowerOne(pvMrid string, level int) bool {
	return s.sendPVPowerOneWithWait(pvMrid, level, pvPointWaitTimeoutSec)
}

// sendPVPowerOneWithWait 同 sendPVPowerOne，但可指定等待超时(秒)。
func (s *autoBalanceService) sendPVPowerOneWithWait(pvMrid string, level, waitSec int) bool {
	return s.sendPVParamOneWithWait(pvParamItem{MRID: pvMrid + ":" + PVLimPowerValue, paramValue: level}, waitSec)
}

// clearPVReConfirm 清除单台光伏的"待确认"标记。
// 逐台清除而非整表删除：阶段预算截断时，本轮未处理到的台必须保留该标记，
// 否则它们会带着旧记录被误判为"已按目标档位"而永久跳过。
func (s *autoBalanceService) clearPVReConfirm(microgridMrid, pvMrid string) {
	s.pvLimMutex.Lock()
	if m := s.pvReConfirmDevices[microgridMrid]; m != nil {
		delete(m, pvMrid)
	}
	s.pvLimMutex.Unlock()
}

// pvFailCountSnapshot 复制某微网全部光伏的"连续下发失败次数"副本。
// 一次读锁内完成拷贝，避免排序比较时反复加锁；副本用于本轮遍历前的排序。
func (s *autoBalanceService) pvFailCountSnapshot(microgridMrid string) map[string]int {
	s.pvLimMutex.RLock()
	defer s.pvLimMutex.RUnlock()
	src := s.pvFailCounts[microgridMrid]
	snapshot := make(map[string]int, len(src))
	for pvMrid, cnt := range src {
		snapshot[pvMrid] = cnt
	}
	return snapshot
}

// pvCmdLockOf 取指定微网的光伏命令时序锁（懒创建）。
// 同一微网内 limitPVPowerForBalanceCycle 与 cancelAllPVLimPower 通过它互斥，保证命令时序确定；
// 不同微网使用各自的锁，避免一个微网长达数十秒的取消过程阻塞其它微网的限功率下发。
func (s *autoBalanceService) pvCmdLockOf(microgridMrid string) *sync.Mutex {
	s.pvCmdMutexGuard.Lock()
	defer s.pvCmdMutexGuard.Unlock()
	if s.pvCmdMutexes == nil {
		s.pvCmdMutexes = make(map[string]*sync.Mutex)
	}
	if m, ok := s.pvCmdMutexes[microgridMrid]; ok {
		return m
	}
	m := &sync.Mutex{}
	s.pvCmdMutexes[microgridMrid] = m
	return m
}

// markPVFail 累加某台光伏的连续下发失败次数并返回最新值。
// 连续失败次数只影响本轮遍历顺序（越大越靠后），不参与跳过/档位判定，故无需持久化。
func (s *autoBalanceService) markPVFail(microgridMrid, pvMrid string) int {
	s.pvLimMutex.Lock()
	defer s.pvLimMutex.Unlock()
	if s.pvFailCounts[microgridMrid] == nil {
		s.pvFailCounts[microgridMrid] = make(map[string]int)
	}
	s.pvFailCounts[microgridMrid][pvMrid]++
	return s.pvFailCounts[microgridMrid][pvMrid]
}

// clearPVFail 清零某台光伏的连续失败次数（该台已成功下发目标档位）。
// 整表清空时删除该微网条目，避免长期运行后按微网维度残留空 map。
func (s *autoBalanceService) clearPVFail(microgridMrid, pvMrid string) {
	s.pvLimMutex.Lock()
	defer s.pvLimMutex.Unlock()
	if m := s.pvFailCounts[microgridMrid]; m != nil {
		delete(m, pvMrid)
		if len(m) == 0 {
			delete(s.pvFailCounts, microgridMrid)
		}
	}
}

// markPVLimited 标记某台光伏为"已限功率"状态（仅更新内存映射；Redis 持久化由周期末统一批量完成）
func (s *autoBalanceService) markPVLimited(microgridMrid, pvMrid string) {
	s.pvLimMutex.Lock()
	if s.pvLimitedDevices[microgridMrid] == nil {
		s.pvLimitedDevices[microgridMrid] = make(map[string]bool)
	}
	s.pvLimitedDevices[microgridMrid][pvMrid] = true
	s.pvLimMutex.Unlock()
	// 限功率状态由本轮调控结束后统一批量持久化，避免单台设备启动独立 goroutine。
}

// markPVSwitchEnabled 标记某台光伏"限功率开关已启用"（第一步成功，第二步待执行）
// 下一轮调控据此跳过第一步，直接补发功率限制值，避免重复下发开关命令
func (s *autoBalanceService) markPVSwitchEnabled(microgridMrid, pvMrid string) {
	s.pvLimMutex.Lock()
	if s.pvSwitchEnabledDevices[microgridMrid] == nil {
		s.pvSwitchEnabledDevices[microgridMrid] = make(map[string]bool)
	}
	s.pvSwitchEnabledDevices[microgridMrid][pvMrid] = true
	s.pvLimMutex.Unlock()
	// 开关状态由本轮调控结束后统一批量持久化，避免单台设备启动独立 goroutine。
}

// unmarkPVSwitchEnabled 清除某台光伏的"限功率开关已启用"中间态
// 在两步均成功（已标记 pvLimitedDevices）后调用，避免中间态残留
func (s *autoBalanceService) unmarkPVSwitchEnabled(microgridMrid, pvMrid string) {
	s.pvLimMutex.Lock()
	if m, ok := s.pvSwitchEnabledDevices[microgridMrid]; ok {
		delete(m, pvMrid)
		if len(m) == 0 {
			delete(s.pvSwitchEnabledDevices, microgridMrid)
		}
	}
	s.pvLimMutex.Unlock()
	// 开关状态由本轮调控结束后统一批量持久化，避免单台设备启动独立 goroutine。
}

// unmarkPVLimited 摘除某台光伏的"已限功率"标记。
// 仅在重启恢复(re-confirm)台第一步（开关启用）重发失败后调用：此时该台残留
// pvLimitedDevices 标记却无开关中间态/档位记录，若 target=全限(0) 会被下一轮误判为
// "已按目标档位0限功率"而永久跳过；摘除标记后下一轮回到默认分支重新执行两步流程，
// 直到开关真正启用、按目标档位下发成功为止，保证与设备真实状态收敛一致。
func (s *autoBalanceService) unmarkPVLimited(microgridMrid, pvMrid string) {
	s.pvLimMutex.Lock()
	if m, ok := s.pvLimitedDevices[microgridMrid]; ok {
		delete(m, pvMrid)
		if len(m) == 0 {
			delete(s.pvLimitedDevices, microgridMrid)
		}
	}
	s.pvLimMutex.Unlock()
	// 状态由本轮调控结束后统一批量持久化，避免单台设备启动独立 goroutine。
}

// getPVEquipments 获取指定微网的光伏设备列表（带缓存，TTL=CacheTTL）
func (s *autoBalanceService) getPVEquipments(microgridMrid string) ([]*tbaseequipment.TBaseEquipment, error) {
	// 先查缓存（含TTL检查）
	s.pvEquipmentMutex.RLock()
	if val, ok := s.pvEquipmentCache[microgridMrid]; ok {
		if expire, ok2 := s.pvEquipmentCacheTime[microgridMrid]; ok2 && time.Now().Before(expire) {
			s.pvEquipmentMutex.RUnlock()
			return val, nil
		}
	}
	s.pvEquipmentMutex.RUnlock()

	// 缓存过期或不存在，清理可能存在的过期项
	s.pvEquipmentMutex.Lock()
	if expire, ok := s.pvEquipmentCacheTime[microgridMrid]; ok && time.Now().After(expire) {
		delete(s.pvEquipmentCache, microgridMrid)
		delete(s.pvEquipmentCacheTime, microgridMrid)
	}
	if val, ok := s.pvEquipmentCache[microgridMrid]; ok {
		s.pvEquipmentMutex.Unlock()
		return val, nil
	}
	s.pvEquipmentMutex.Unlock()

	// 查询数据库
	var pvs []*tbaseequipment.TBaseEquipment
	pvType := equipment_type_enum.PHOTOVOLTAIC.GetEquipmentTypeLabel()
	err := s.srv.Store().GetGORMDB().
		Where("equipment_type = ?", pvType).
		Where("power_area_mrid = ?", microgridMrid).
		Find(&pvs).Error
	if err != nil {
		return nil, fmt.Errorf("query PV equipments failed: %w", err)
	}

	// 写入缓存
	s.pvEquipmentMutex.Lock()
	s.pvEquipmentCache[microgridMrid] = pvs
	s.pvEquipmentCacheTime[microgridMrid] = time.Now().Add(CacheTTL)
	s.pvEquipmentMutex.Unlock()

	return pvs, nil
}

// restorePVIfLimitDisabled 在"自平衡不限制光伏"配置下清理历史限功率状态（恢复光伏满发）。
// 只有确实存在记录时才下发恢复命令，记录清空后后续每轮在 limitPVPowerForBalanceCycle
// 入口直接返回，不产生任何命令与查询开销。
// 记录来源：本轮内存状态 + 进程启动时从 Redis 恢复出来的待确认台（restorePVLimitedDevices）。
// 这里用 Background 而非微网任务 ctx：配置已明确要求不限光伏，若因 Stop 中途截断，
// 会留下"部分台仍受限"的中间态，反而更难恢复。
func (s *autoBalanceService) restorePVIfLimitDisabled(microgridMrid string) {
	s.pvLimMutex.RLock()
	hasRecord := len(s.pvLimitedDevices[microgridMrid]) > 0 ||
		len(s.pvSwitchEnabledDevices[microgridMrid]) > 0 ||
		len(s.pvReConfirmDevices[microgridMrid]) > 0 ||
		len(s.pvLimitedLevels[microgridMrid]) > 0 ||
		len(s.pvFailCounts[microgridMrid]) > 0
	s.pvLimMutex.RUnlock()
	if !hasRecord {
		log.Debugf("微网%s自平衡已配置不限制光伏(auto-balance.pv-limit-enabled=false),无限功率记录,跳过光伏阶段", microgridMrid)
		return
	}
	log.Warnf("微网%s自平衡已配置不限制光伏(auto-balance.pv-limit-enabled=false),但存在残留限功率记录,先恢复光伏满发并清除记录", microgridMrid)
	s.cancelAllPVLimPower(context.Background(), microgridMrid)
}

// limitPVPowerForBalanceCycle 对微网下全部光伏下发限功率
// 逐台单点串行下发：已按目标档位完成的跳过，失败或档位变化的按需补发；
// 整体受 pvStageBudget 约束，超时即截止，剩余台不写完成标记，由下一轮自动补发。
// 按微网的命令时序锁保证与 cancelAllPVLimPower 命令时序互斥，消除并发命令交错竞态
func (s *autoBalanceService) limitPVPowerForBalanceCycle(microgridMrid string, healthyStorages []*tbaseequipment.TBaseEquipment, socMap map[string]float64) {
	// 配置关闭时自平衡不参与光伏限功率。不能简单 return：上一次运行可能已把光伏限到 0%，
	// 记录还会在重启时从 Redis 恢复，若只跳过下发，光伏会被永久压制在旧档位。
	// 因此存在记录时先恢复满发（幂等），记录清空后后续每轮直接返回。
	if !s.pvLimitEnabled {
		s.restorePVIfLimitDisabled(microgridMrid)
		return
	}

	pvs, err := s.getPVEquipments(microgridMrid)
	if err != nil {
		log.Errorf("微网%s获取光伏设备列表失败: %v", microgridMrid, err)
		return
	}

	if len(pvs) == 0 {
		log.Debugf("微网%s无光伏设备，跳过限功率", microgridMrid)
		return
	}
	if len(healthyStorages) == 0 {
		log.Warnf("微网%s无健康储能，跳过光伏限功率", microgridMrid)
		return
	}
	log.Infof("微网%s光伏限功率开始，共%d台光伏，逐台单点下发，阶段预算%v", microgridMrid, len(pvs), s.pvStageBudget)
	// 预算计时起点必须在加锁之前：本微网的命令时序锁可能被 cancelAllPVLimPower（逐台串行恢复满发）
	// 长时间占用，若等锁后才开始计时，等锁时间不计入预算，会出现"预算未超但整轮早已超周期"的假象
	stageStart := time.Now()
	// 命令时序锁（按微网）：保证与本微网 cancelAllPVLimPower 互斥，消除并发命令交错竞态；
	// 不同微网各持一把锁，取消过程再长也不会阻塞其它微网的限功率阶段
	pvCmdLock := s.pvCmdLockOf(microgridMrid)
	pvCmdLock.Lock()
	defer pvCmdLock.Unlock()

	// 目标档位决策：由"系统加权SOC(按储能额定容量加权)"结合上一轮已应用档位，用滞环确定本轮档位
	// （80%非全限 / 0%全限）。进入全限档需加权SOC≥85%；全限档下需加权SOC≤80% 才退出，
	// 避免SOC临界点抖动反复切档。
	// 注：当前档位切换为阶跃下发，ramp斜坡限速留待后续版本完善（见 docs/storage-new-add.md）。
	sysSoc, socValid := s.calcSystemWeightedSOC(healthyStorages, socMap)
	if !socValid {
		log.Errorf("微网%s无法获取健康储能SOC遥测,系统加权SOC不可用,本轮保持现有光伏限功率档位", microgridMrid)
		return
	}
	appliedLevel, hasApplied := s.appliedPVLimitLevel(microgridMrid)
	targetLevel := judgePVLimitLevel(sysSoc, hasApplied, appliedLevel)
	// 每轮打印判档输入与命中分支：现场排查"SOC 已低于 85% 为何仍按 0% 限功率"时，
	// 可直接看到"上一轮已应用档位"这一滞环状态，无需再翻历史日志推断
	appliedDesc := "无记录(按首次建限处理)"
	if hasApplied {
		appliedDesc = fmt.Sprintf("%d%%", appliedLevel)
	}
	levelReason := "非全限档"
	switch {
	case sysSoc >= SysSocEnterPVFullRatio:
		levelReason = "系统加权SOC达到全限进入阈值"
	case hasApplied && appliedLevel == PVFullLimitPercentage && sysSoc > SysSocExitPVFullRatio:
		levelReason = "全限档滞环保持(SOC未降至退出阈值)"
	case hasApplied && appliedLevel == PVFullLimitPercentage:
		levelReason = "SOC已降至退出阈值,退出全限"
	}
	log.Infof("微网%s光伏限功率判档: 系统加权SOC=%.2f%%, 上一轮已应用档位=%s, 目标档位=%d%%(滞环: ≥%.0f%%进入全限, 全限下≤%.0f%%退出), 判定依据=%s",
		microgridMrid, sysSoc, appliedDesc, targetLevel, SysSocEnterPVFullRatio, SysSocExitPVFullRatio, levelReason)

	// 快速初始化内存映射（短时持锁写）
	s.pvLimMutex.Lock()
	if s.pvLimitedDevices[microgridMrid] == nil {
		s.pvLimitedDevices[microgridMrid] = make(map[string]bool)
	}
	if s.pvLimitedLevels[microgridMrid] == nil {
		s.pvLimitedLevels[microgridMrid] = make(map[string]int)
	}
	// 跳过开关控制时不使用"开关已启用"中间态，也不再维护该映射
	if !s.pvLimSwitchSkip && s.pvSwitchEnabledDevices[microgridMrid] == nil {
		s.pvSwitchEnabledDevices[microgridMrid] = make(map[string]bool)
	}
	s.pvLimMutex.Unlock()

	// 逐台单点下发（串行），并受光伏阶段预算约束：
	//   - 单点而非批量：单台通信异常只影响该台，不会让整批一起等超时；
	//   - 预算：每台发送前检查，超时即截止剩余台，改为下一轮补发；
	//   - 已按目标档位完成的台直接跳过，因此截断后下一轮能快速推进到未完成的台。
	successCount, failCount, skipCount, reconfirmCount, deferredCount := 0, 0, 0, 0, 0

	// 连续失败多的台排到队尾：通信异常台单次下发要等满单点超时，若排在前面的位置连续吃预算，
	// 后面的正常台会永远轮不到（本轮截断→下一轮仍排在其后），形成饿死。
	// 只影响本轮遍历顺序，不改变跳过/档位判定；同失败次数内保持原顺序（Stable）。
	// 先复制再排序：getPVEquipments 可能返回缓存底层数组，原地排序会改写缓存顺序并与并发读竞争。
	pvs = append([]*tbaseequipment.TBaseEquipment(nil), pvs...)
	devFailCounts := s.pvFailCountSnapshot(microgridMrid)
	sort.SliceStable(pvs, func(i, j int) bool {
		return devFailCounts[pvs[i].Mrid] < devFailCounts[pvs[j].Mrid]
	})

	for i, pv := range pvs {
		if pv == nil {
			continue
		}
		// 停止/模式切换守卫：Stop 或切到并网SOC维护后本轮必须尽快收尾，否则旧线程会把整段预算跑完，
		// 继续对已不该限功率的设备下发命令。此处不能用 isRunning(microgridMrid)：
		// 模式切换会先删除旧登记再登记新服务，旧线程看到的 isRunning 仍为 true，检查会失效；
		// 而 mode 是随切换真实变化的。
		if curMode := s.getMode(microgridMrid); curMode != ModeAutoBalance {
			log.Warnf("微网%s运行模式已变为%s，光伏阶段提前中止，剩余%d台留待后续处理",
				microgridMrid, curMode, len(pvs)-i)
			break
		}
		// 已在途的那一台不中断（中断无法确认结果），故单轮最长约为 预算+单点等待
		if time.Since(stageStart) >= s.pvStageBudget {
			deferredCount = len(pvs) - i
			log.Warnf("微网%s光伏阶段耗时已达预算%v，本轮截止，%d台留待下一轮补发",
				microgridMrid, s.pvStageBudget, deferredCount)
			break
		}

		s.pvLimMutex.RLock()
		needReconfirm := s.pvReConfirmDevices[microgridMrid][pv.Mrid]
		alreadyLimited := s.pvLimitedDevices[microgridMrid][pv.Mrid]
		switchEnabled := s.pvSwitchEnabledDevices[microgridMrid][pv.Mrid]
		appliedDevLevel := s.pvLimitedLevels[microgridMrid][pv.Mrid]
		s.pvLimMutex.RUnlock()

		// 已完成且已按目标档位下发，且非重启恢复台：本轮无需重复下发
		if !needReconfirm && alreadyLimited && appliedDevLevel == targetLevel {
			skipCount++
			continue
		}
		if needReconfirm {
			// 重启恢复出来的待确认设备：不信任旧记录，强制按目标档位重发
			//（限功率命令幂等，重复下发无副作用）
			reconfirmCount++
		}

		// 是否需要先下发开关：跳过开关控制时恒不需要；
		// 否则"待确认"台强制重开开关，开关尚未启用过的台从第一步开始
		needSwitchCmd := !s.pvLimSwitchSkip && (needReconfirm || (!switchEnabled && !alreadyLimited))
		if needSwitchCmd {
			if !s.sendPVSwitchOne(pv.Mrid) {
				// 开关未启用时功率值无效，本轮不下发功率；摘除残留"已限"标记与待确认标记，
				// 使下一轮回到默认分支重试，避免被误判为"已按目标档位"而永久跳过
				s.unmarkPVLimited(microgridMrid, pv.Mrid)
				s.clearPVReConfirm(microgridMrid, pv.Mrid)
				consecFail := s.markPVFail(microgridMrid, pv.Mrid)
				log.Errorf("微网%s光伏%s限功率开关启用失败(连续失败%d次)，本轮不下发功率限制值",
					microgridMrid, pv.Mrid, consecFail)
				failCount++
				continue
			}
			// 记录第一步成功：下一轮跳过开关下发
			s.markPVSwitchEnabled(microgridMrid, pv.Mrid)
		}

		if s.sendPVPowerOne(pv.Mrid, targetLevel) {
			// 全部成功：标记已限功率并记录已应用档位，清除第一步中间态从而下轮直接跳过
			s.markPVLimited(microgridMrid, pv.Mrid)
			s.setPVLimitedLevel(microgridMrid, pv.Mrid, targetLevel)
			if !s.pvLimSwitchSkip {
				s.unmarkPVSwitchEnabled(microgridMrid, pv.Mrid)
			}
			s.clearPVReConfirm(microgridMrid, pv.Mrid)
			s.clearPVFail(microgridMrid, pv.Mrid)
			successCount++
			// 成功一台后按配置间隔等待再发下一台（失败台已吃满单点超时，不再额外等待）
			s.waitPVCmdIntervalBeforeNext(s.ctx, microgridMrid, i+1, len(pvs))
			continue
		}

		// 功率下发失败：摘除"已限"标记（否则重启恢复台可能带着旧档位被误判为完成），
		// 非跳过模式下保留"开关已启用"中间态，下一轮跳过开关直接补发功率值
		s.unmarkPVLimited(microgridMrid, pv.Mrid)
		s.clearPVReConfirm(microgridMrid, pv.Mrid)
		consecFail := s.markPVFail(microgridMrid, pv.Mrid)
		if s.pvLimSwitchSkip {
			log.Errorf("微网%s光伏%s功率限制值%d%%下发失败(连续失败%d次)，下一轮重发",
				microgridMrid, pv.Mrid, targetLevel, consecFail)
		} else {
			log.Errorf("微网%s光伏%s功率限制值%d%%下发失败(连续失败%d次)，保留开关启用状态待下轮补发",
				microgridMrid, pv.Mrid, targetLevel, consecFail)
		}
		failCount++
	}

	// 本轮命令完成后，按微网统一将最终内存状态批量持久化到 Redis。
	// 跳过开关模式不维护"开关已启用"映射，但传入空集以清掉历史残留 key。
	persistCtx, persistCancel := context.WithTimeout(context.Background(), 3*time.Second)
	limitedForRedis := make(map[string]map[string]bool)
	switchEnabledForRedis := make(map[string]map[string]bool)
	s.pvLimMutex.RLock()
	limitedForRedis[microgridMrid] = make(map[string]bool)
	for pvMrid := range s.pvLimitedDevices[microgridMrid] {
		limitedForRedis[microgridMrid][pvMrid] = true
	}
	switchEnabledForRedis[microgridMrid] = make(map[string]bool)
	if !s.pvLimSwitchSkip {
		for pvMrid := range s.pvSwitchEnabledDevices[microgridMrid] {
			switchEnabledForRedis[microgridMrid][pvMrid] = true
		}
	}
	s.pvLimMutex.RUnlock()
	if err := s.persistPVRedisStateBatch(persistCtx, limitedForRedis, switchEnabledForRedis); err != nil {
		log.Errorf("微网%s批量持久化光伏限功率状态到Redis失败: %v", microgridMrid, err)
	}
	persistCancel()

	log.Infof("微网%s光伏限功率结果: 成功%d台, 失败%d台, 跳过%d台, 待确认重发%d台, 预算截止留待下轮%d台, 阶段耗时%v, 总计%d台",
		microgridMrid, successCount, failCount, skipCount, reconfirmCount, deferredCount, time.Since(stageStart), len(pvs))
}

// waitPVCmdIntervalBeforeNext 在"本台命令下发完成"后等待配置的固定间隔，再下发下一台。
// 目的：逐台串行下发时给装置侧留出处理与通讯恢复时间，避免连续命令挤占同一通道。
// 限功率与取消限功率（恢复满发）两条流程共用本方法。
// 约束：
//   - 仅在两台之间等待（最后一台不再等）；
//   - 限功率流程只在成功分支调用（失败台本就要吃满单点超时，无需再等）；
//     取消流程对每台处理完都等待（含未确认台，其命令已下发）；
//   - 等待计入光伏阶段预算：循环顶部的预算检查会据此截止，剩余台留待下一轮补发；
//   - ctx 取消（服务关停/模式切换中断）时提前返回，避免拖长收尾时间。
func (s *autoBalanceService) waitPVCmdIntervalBeforeNext(ctx context.Context, microgridMrid string, done, total int) {
	if s.pvCmdInterval <= 0 || done >= total {
		return
	}
	timer := time.NewTimer(s.pvCmdInterval)
	defer timer.Stop()
	select {
	case <-timer.C:
	case <-ctx.Done():
		return
	}
	log.Debugf("微网%s光伏命令间隔等待%s(已完成%d/%d台)", microgridMrid, s.pvCmdInterval, done, total)
}

// judgePVLimitLevel 由系统加权SOC结合上一轮已应用档位，用滞环确定本轮光伏限功率目标档位。
// 进入全限档：加权SOC≥SysSocEnterPVFullRatio(85%)；
// 全限档下需加权SOC≤SysSocExitPVFullRatio(80%) 才退出至非全限档(80%)，避免临界点抖动反复切档。
func judgePVLimitLevel(sysSoc float64, hasApplied bool, appliedLevel int) int {
	switch {
	case sysSoc >= SysSocEnterPVFullRatio:
		return PVFullLimitPercentage
	case hasApplied && appliedLevel == PVFullLimitPercentage && sysSoc > SysSocExitPVFullRatio:
		return PVFullLimitPercentage
	default:
		return PVNormalLimitPercentage
	}
}

// findInvalidSOCStorages 批量读取健康储能SOC，返回所有SOC无效(<0)的储能实体列表。
// SOC为百分比(0-100)，读取失败/质量无效返回-1。用于 executeBalanceCycle 的
// "SOC有效性守卫"：只要存在任一健康储能SOC无效，即整周期跳过调控并逐台告警点名，
// 避免缺测台带偏系统加权SOC导致光伏档位误判。
func (s *autoBalanceService) findInvalidSOCStorages(storages []*tbaseequipment.TBaseEquipment, socMap map[string]float64) []*tbaseequipment.TBaseEquipment {
	var invalid []*tbaseequipment.TBaseEquipment
	if len(storages) == 0 {
		return invalid
	}
	for _, st := range storages {
		if st == nil {
			continue
		}
		if socMap[st.Mrid] < 0 {
			invalid = append(invalid, st)
		}
	}
	return invalid
}

// calcSystemWeightedSOC 计算微网储能"系统加权SOC" = Σ(Ci×SOCi)/ΣCi（按储能额定容量Ci加权）。
// 额定容量未知(≤0)时该台以权重1参与，避免整网加权失效。
// 说明：调用方(executeBalanceCycle)须先经 SOC有效性守卫 确保无 SOC无效(<0) 的储能，
// 故此处不再对 soc<0 分支做业务处理；若仍有无效值进入（防御性兜底），该台跳过不参与加权。
func (s *autoBalanceService) calcSystemWeightedSOC(storages []*tbaseequipment.TBaseEquipment, socMap map[string]float64) (float64, bool) {
	var weighted, weightSum float64
	valid := false
	for _, st := range storages {
		if st == nil {
			continue
		}
		soc := socMap[st.Mrid]
		if soc < 0 {
			continue
		}
		capacity := s.parseLedgerFloat(st, "RatedCapacity")
		if capacity <= 0 {
			capacity = 1 // 额定容量缺失时以权重1参与
		}
		weighted += soc * capacity
		weightSum += capacity
		valid = true
	}
	if !valid || weightSum <= 0 {
		return 0, false
	}
	return weighted / weightSum, true
}

// appliedPVLimitLevel 读取某微网当前"已成功下发"的光伏限功率档位（滞环上一轮状态输入）。
// 正常稳态下微网各台档位一致；档位切换过渡期存在混档时取出现次数最多的档位，
// 同频时取较小值（偏全限方向，滞环输入更保守）。
func (s *autoBalanceService) appliedPVLimitLevel(microgridMrid string) (int, bool) {
	s.pvLimMutex.RLock()
	defer s.pvLimMutex.RUnlock()
	levels := s.pvLimitedLevels[microgridMrid]
	if len(levels) == 0 {
		return 0, false
	}
	counts := make(map[int]int)
	for _, level := range levels {
		counts[level]++
	}
	best, bestCount := -1, 0
	for level, count := range counts {
		if best < 0 || count > bestCount || (count == bestCount && level < best) {
			best, bestCount = level, count
		}
	}
	return best, true
}

// setPVLimitedLevel 记录某台光伏"已成功下发"的限功率档位（内存态；
// 服务重启后由 pvReConfirmDevices 待确认重发机制按目标档位重新对齐，无需持久化）
func (s *autoBalanceService) setPVLimitedLevel(microgridMrid, pvMrid string, level int) {
	s.pvLimMutex.Lock()
	defer s.pvLimMutex.Unlock()
	if s.pvLimitedLevels[microgridMrid] == nil {
		s.pvLimitedLevels[microgridMrid] = make(map[string]int)
	}
	s.pvLimitedLevels[microgridMrid][pvMrid] = level
}

// cancelAllPVLimPower 取消微网下全部光伏的限功率。
//
// ctx 用于中止逐台下发：模式切换清理已改为在新任务 goroutine 内异步执行，
// 若期间该微网被 Stop（进入并网/离网流程，要求光伏保持受限），必须尽快收尾、停止继续下发恢复命令。
// 中断时不会留下"记录说受限、硬件已满发"的错配，见函数末尾的中断分支。
func (s *autoBalanceService) cancelAllPVLimPower(ctx context.Context, microgridMrid string) {
	var pvs []*tbaseequipment.TBaseEquipment
	pvType := equipment_type_enum.PHOTOVOLTAIC.GetEquipmentTypeLabel()
	err := s.srv.Store().GetGORMDB().
		Where("equipment_type = ?", pvType).
		Where("power_area_mrid = ?", microgridMrid).
		Find(&pvs).Error
	if err != nil {
		log.Errorf("微网%s取消光伏限功率时查询光伏设备失败: %v", microgridMrid, err)
		return
	}
	log.Infof("微网%s取消光伏限功率开始，共%d台光伏", microgridMrid, len(pvs))
	// 命令时序锁（按微网）：保证与本微网 limitPVPowerForBalanceCycle 互斥
	pvCmdLock := s.pvCmdLockOf(microgridMrid)
	pvCmdLock.Lock()
	defer pvCmdLock.Unlock()

	// 只恢复"确实被限过功率"的台：
	//   - 两步下发都成功的台记录在 pvLimitedDevices；
	//   - 第一步成功、第二步失败的台记录在 pvSwitchEnabledDevices（skip 模式无此中间态）。
	// 这两个集合之外的设备从未收到过限功率命令，无需下发恢复命令。
	// 取消流程是并网切换链路上的同步阻塞点（期间自平衡已停、SOC 维护未起），
	// 把台数压到实际受限台数可直接缩短储能无人监管的空窗。
	// 锁序 pvCmdLockOf(microgridMrid) -> pvLimMutex，与 limitPVPowerForBalanceCycle 内保持一致。
	s.pvLimMutex.RLock()
	needRestore := make(map[string]bool,
		len(s.pvLimitedDevices[microgridMrid])+len(s.pvSwitchEnabledDevices[microgridMrid])+
			len(s.pvFailCounts[microgridMrid])+len(s.pvReConfirmDevices[microgridMrid]))
	for pvMrid := range s.pvLimitedDevices[microgridMrid] {
		needRestore[pvMrid] = true
	}
	for pvMrid := range s.pvSwitchEnabledDevices[microgridMrid] {
		needRestore[pvMrid] = true
	}
	// 待确认台同样并入：上一次"取消被中断"或重启恢复出来的台，硬件可能仍保持限功率，
	// 记录已从 pvLimitedDevices 摘除，只按原集合过滤会漏掉恢复命令
	for pvMrid := range s.pvReConfirmDevices[microgridMrid] {
		needRestore[pvMrid] = true
	}
	// 必须并入"连续下发失败"的台：功率下发失败时会 unmarkPVLimited，
	// 这类设备可能仍保持上一轮已生效的限功率档位，只是记录被摘除。
	// 只按 pvLimitedDevices 过滤会把它们漏掉，导致取消后硬件仍限功率。
	for pvMrid := range s.pvFailCounts[microgridMrid] {
		needRestore[pvMrid] = true
	}
	s.pvLimMutex.RUnlock()

	// 过滤出需要恢复且仍在光伏列表中的设备
	var todo []*tbaseequipment.TBaseEquipment
	for _, pv := range pvs {
		if pv != nil && needRestore[pv.Mrid] {
			todo = append(todo, pv)
		}
	}
	if len(needRestore) == 0 {
		// 无任何限功率记录：光伏从未被限，直接进入记录清理，一条命令都不发。
		// 若此处出现"硬件实际仍限功率但记录为空"，说明内存与 Redis 记录均已丢失，需人工核查。
		log.Warnf("微网%s取消光伏限功率: 无任何限功率记录,跳过命令下发直接清理(共%d台光伏)",
			microgridMrid, len(pvs))
	} else if len(todo) < len(needRestore) {
		log.Warnf("微网%s取消光伏限功率: 记录%d台,本次可下发%d台(其余已不在光伏设备列表)",
			microgridMrid, len(needRestore), len(todo))
	}

	// 取消限功率属于恢复满发的安全操作，逐台单点下发且不设阶段预算：
	// 一旦因预算截断，未处理到的光伏会一直保持在限功率状态。
	// 单点等待取更短的 pvCancelWaitTimeoutSec：命令发出即生效，不依赖应答做后续动作，
	// 超时只影响本次"是否确认成功"的日志判定，不会漏发。
	// 每台成功后按 pv-cmd-interval-sec 等待再发下一台（与限功率路径共用同一配置），
	// 等待受 ctx 中断约束，不会拖慢模式切换/停机的收尾。
	// 中断判定：模式切换清理已异步化，执行期间该微网可能被 Stop（进入并网/离网流程，
	// 要求光伏保持受限）。此时立即停止后续下发，已下发的台在函数末尾按中断语义处理。
	interrupted := false
	processed := 0
	abortedByStop := func() bool {
		if ctx.Err() == nil {
			return false
		}
		interrupted = true
		log.Warnf("微网%s取消光伏限功率被中断(任务已停止),已处理%d/%d台,停止后续下发",
			microgridMrid, processed, len(todo))
		return true
	}

	if len(todo) > 0 {
		if s.pvLimSwitchSkip {
			// 跳过开关控制：只恢复功率值，完全不下发 SE_LimCtl
			for _, pv := range todo {
				if abortedByStop() {
					break
				}
				processed++
				if s.sendPVPowerOneWithWait(pv.Mrid, PVLimRestoreValue, pvCancelWaitTimeoutSec) {
					log.Infof("微网%s光伏%s取消限功率成功(跳过开关控制,仅恢复功率值)", microgridMrid, pv.Mrid)
					s.waitPVCmdIntervalBeforeNext(ctx, microgridMrid, processed, len(todo))
				} else {
					log.Errorf("微网%s光伏%s取消限功率未确认: 功率恢复值%d秒内未收到成功应答(命令已下发)",
						microgridMrid, pv.Mrid, pvCancelWaitTimeoutSec)
				}
			}
		} else if s.pvLimSwitchIsYK {
			// 遥控点：第一步开关分闸，第二步仅对第一步成功的台恢复功率值
			for _, pv := range todo {
				if abortedByStop() {
					break
				}
				processed++
				if !s.sendPVYkOneWithWait(pvParamItem{MRID: pv.Mrid + ":" + PVLimSwitchCtl, paramValue: 0}, pvCancelWaitTimeoutSec) {
					log.Errorf("微网%s光伏%s取消限功率未确认: 限功率开关分闸%d秒内未收到成功应答(命令已下发)",
						microgridMrid, pv.Mrid, pvCancelWaitTimeoutSec)
					continue
				}
				if s.sendPVPowerOneWithWait(pv.Mrid, PVLimRestoreValue, pvCancelWaitTimeoutSec) {
					log.Infof("微网%s光伏%s取消限功率成功", microgridMrid, pv.Mrid)
					s.waitPVCmdIntervalBeforeNext(ctx, microgridMrid, processed, len(todo))
				} else {
					log.Errorf("微网%s光伏%s取消限功率未确认: 功率恢复值%d秒内未收到成功应答(命令已下发)",
						microgridMrid, pv.Mrid, pvCancelWaitTimeoutSec)
				}
			}
		} else {
			// 设点点：第一步开关保持启用 SE_LimCtl=1，第二步恢复功率值
			for _, pv := range todo {
				if abortedByStop() {
					break
				}
				processed++
				if !s.sendPVParamOneWithWait(pvParamItem{MRID: pv.Mrid + ":" + PVLimSwitchCtl, paramValue: PVLimEnabledValue}, pvCancelWaitTimeoutSec) {
					log.Errorf("微网%s光伏%s取消限功率未确认: 限功率开关保持启用%d秒内未收到成功应答(命令已下发)",
						microgridMrid, pv.Mrid, pvCancelWaitTimeoutSec)
					continue
				}
				if s.sendPVPowerOneWithWait(pv.Mrid, PVLimRestoreValue, pvCancelWaitTimeoutSec) {
					log.Infof("微网%s光伏%s取消限功率成功", microgridMrid, pv.Mrid)
					s.waitPVCmdIntervalBeforeNext(ctx, microgridMrid, processed, len(todo))
				} else {
					log.Errorf("微网%s光伏%s取消限功率未确认: 功率恢复值%d秒内未收到成功应答(命令已下发)",
						microgridMrid, pv.Mrid, pvCancelWaitTimeoutSec)
				}
			}
		}
	}

	if interrupted {
		// 中断：已下发的台硬件已恢复满发，未下发的台仍受限，整表清空会让两者都无法被正确追踪。
		// 做法：摘掉"已限功率/已应用档位"（避免下一轮 limit 因档位相同而跳过实际已满发的台），
		// 保留"开关已启用"中间态（硬件开关确实还开着，下一轮可跳过第一步），
		// 并把全部待恢复台标记为待确认：后续 limit 会强制重发限功率、后续 cancel 也会继续处理它们。
		// Redis 记录保持不动：进程重启后按待确认对齐，不丢掉"可能仍受限"这一线索。
		s.pvLimMutex.Lock()
		delete(s.pvLimitedDevices, microgridMrid)
		delete(s.pvLimitedLevels, microgridMrid)
		if s.pvReConfirmDevices[microgridMrid] == nil {
			s.pvReConfirmDevices[microgridMrid] = make(map[string]bool)
		}
		for _, pv := range todo {
			s.pvReConfirmDevices[microgridMrid][pv.Mrid] = true
		}
		s.pvLimMutex.Unlock()
		log.Warnf("微网%s取消光伏限功率未完成: 已处理%d/%d台,剩余台保持受限记录并标记待确认",
			microgridMrid, processed, len(todo))
		return
	}

	// 统一清除该微网的所有限功率记录（含已应用档位与"重启恢复待确认"标记），Redis 使用独立超时，避免后台任务无限等待。
	s.pvLimMutex.Lock()
	delete(s.pvLimitedDevices, microgridMrid)
	delete(s.pvSwitchEnabledDevices, microgridMrid)
	delete(s.pvLimitedLevels, microgridMrid)
	// 取消限功率后设备已恢复满发、状态明确，必须一并清除 pvReConfirmDevices 遗留的"待确认"标记，
	// 否则后续 limitPVPowerForBalanceCycle 会走 needReconfirm 分支对已取消的设备强制重发限功率命令
	delete(s.pvReConfirmDevices, microgridMrid)
	// 同理清除连续失败计数：本轮取消说明命令通道已可用，重建限功率时应按正常优先级排队
	delete(s.pvFailCounts, microgridMrid)
	s.pvLimMutex.Unlock()

	redisCtx, redisCancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer redisCancel()
	s.clearPVLimitedDevicesFromRedis(redisCtx, microgridMrid)
	s.clearPVSwitchEnabledFromRedis(redisCtx, microgridMrid)

	log.Infof("微网%s取消光伏限功率完成，共%d台光伏(实际下发%d台)", microgridMrid, len(pvs), len(todo))
}

// restorePVLimitedDevices 从 Redis 恢复 pvLimitedDevices（服务启动时调用）
func (s *autoBalanceService) restorePVLimitedDevices() {
	s.restorePVDevicesByPrefix(PVLimitedHashKeyPrefix, "光伏限功率", "进程可能异常重启,之前的自平衡任务已丢失,启动恢复后将强制重发对齐")
}

// restorePVSwitchEnabledDevices 从 Redis 恢复"第一步开关已启用"中间态（服务启动时调用）
// 恢复后这类设备在下一轮调控中只补发第二步功率限制值，不再重复下发开关命令
func (s *autoBalanceService) restorePVSwitchEnabledDevices() {
	s.restorePVDevicesByPrefix(PVSwitchEnabledHashKeyPrefix, "光伏开关启用", "进程可能异常重启,启动恢复后将强制重发对齐")
}

// restorePVDevicesByPrefix 通用恢复函数：使用 SCAN 迭代匹配前缀的 Hash key(避免 KEYS 阻塞 Redis 主线程),
// 将每条记录的字段标记为待确认,下一轮 limitPVPowerForBalanceCycle 会强制幂等重发对齐。
// 重试机制：若启动期 Redis 短暂不可用,连续重试 3 次;最终失败时记录错误日志并返回,
// 自愈机制可能失效,需运维介入。
func (s *autoBalanceService) restorePVDevicesByPrefix(prefix, label, restartHint string) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	const maxRetries = 3
	var (
		keys    []string
		scanErr error
	)
	for attempt := 1; attempt <= maxRetries; attempt++ {
		keys, scanErr = s.scanRedisKeys(ctx, prefix+"*")
		if scanErr == nil {
			break
		}
		log.Warnf("自平衡服务:第%d次扫描%sRedis记录失败: %v", attempt, label, scanErr)
		if attempt < maxRetries {
			select {
			case <-ctx.Done():
				log.Errorf("自平衡服务:扫描%sRedis记录超时,自愈机制可能失效,需运维介入", label)
				return
			case <-time.After(time.Duration(attempt) * time.Second):
			}
		}
	}
	if scanErr != nil {
		log.Errorf("自平衡服务:连续%d次扫描%sRedis记录均失败(%v),自愈机制可能失效,需运维介入", maxRetries, label, scanErr)
		return
	}

	if len(keys) > 0 {
		log.Warnf("自平衡服务:检测到上次运行残留的%s记录共%d条,%s", label, len(keys), restartHint)
	}
	for _, key := range keys {
		microgridMrid := strings.TrimPrefix(key, prefix)
		data, err := s.redisCli.Client.HGetAll(ctx, key).Result()
		if err != nil {
			log.Errorf("自平衡服务:读取%sRedis记录失败: key=%s, err=%v", label, key, err)
			continue
		}
		if len(data) == 0 {
			continue
		}
		s.pvLimMutex.Lock()
		if s.pvReConfirmDevices[microgridMrid] == nil {
			s.pvReConfirmDevices[microgridMrid] = make(map[string]bool)
		}
		for pvMrid := range data {
			s.pvReConfirmDevices[microgridMrid][pvMrid] = true
		}
		s.pvLimMutex.Unlock()
		log.Warnf("自平衡服务:从Redis恢复微网%s的%s记录%d台(标记为待确认,下轮强制重发对齐)", microgridMrid, label, len(data))
	}
}

// scanRedisKeys 使用 SCAN 迭代扫描匹配前缀的 key,避免 KEYS 命令阻塞 Redis 主线程
func (s *autoBalanceService) scanRedisKeys(ctx context.Context, match string) ([]string, error) {
	var (
		cursor  uint64
		allKeys []string
	)
	for {
		keys, nextCursor, err := s.redisCli.Client.Scan(ctx, cursor, match, 500).Result()
		if err != nil {
			return nil, err
		}
		allKeys = append(allKeys, keys...)
		if nextCursor == 0 {
			break
		}
		cursor = nextCursor
	}
	return allKeys, nil
}

// persistPVRedisStateBatch 按微网批量持久化限功率状态，避免每台设备各起一个 Redis goroutine。
func (s *autoBalanceService) persistPVRedisStateBatch(ctx context.Context, limited, switchEnabled map[string]map[string]bool) error {
	if s.redisCli == nil || s.redisCli.Client == nil {
		return fmt.Errorf("Redis客户端为空")
	}

	pipeline := s.redisCli.Client.Pipeline()
	hasCommand := false
	for microgridMrid, devices := range limited {
		key := PVLimitedHashKeyPrefix + microgridMrid
		pipeline.Del(ctx, key)
		hasCommand = true
		if len(devices) == 0 {
			continue
		}
		values := make([]interface{}, 0, len(devices)*2)
		for pvMrid := range devices {
			values = append(values, pvMrid, "1")
		}
		pipeline.HSet(ctx, key, values...)
	}
	for microgridMrid, devices := range switchEnabled {
		key := PVSwitchEnabledHashKeyPrefix + microgridMrid
		pipeline.Del(ctx, key)
		hasCommand = true
		if len(devices) == 0 {
			continue
		}
		values := make([]interface{}, 0, len(devices)*2)
		for pvMrid := range devices {
			values = append(values, pvMrid, "1")
		}
		pipeline.HSet(ctx, key, values...)
	}
	if !hasCommand {
		return nil
	}
	_, err := pipeline.Exec(ctx)
	return err
}

// clearPVLimitedDevicesFromRedis 清理整个微网的光伏限功率记录
func (s *autoBalanceService) clearPVLimitedDevicesFromRedis(ctx context.Context, microgridMrid string) {
	if s.redisCli == nil || s.redisCli.Client == nil {
		log.Error("自平衡服务清理光伏限功率Redis记录失败: Redis客户端为空")
		return
	}
	key := PVLimitedHashKeyPrefix + microgridMrid
	if err := s.redisCli.Client.Del(ctx, key).Err(); err != nil {
		log.Errorf("自平衡服务清理光伏限功率Redis记录失败: key=%s, err=%v", key, err)
	}
}

// clearPVSwitchEnabledFromRedis 清理整个微网的"开关已启用"记录。
func (s *autoBalanceService) clearPVSwitchEnabledFromRedis(ctx context.Context, microgridMrid string) {
	if s.redisCli == nil || s.redisCli.Client == nil {
		log.Error("自平衡服务清理光伏开关启用Redis记录失败: Redis客户端为空")
		return
	}
	key := PVSwitchEnabledHashKeyPrefix + microgridMrid
	if err := s.redisCli.Client.Del(ctx, key).Err(); err != nil {
		log.Errorf("自平衡服务清理光伏开关启用Redis记录失败: key=%s, err=%v", key, err)
	}
}
