package service

import (
	"context"
	"encoding/json"
	"fmt"
	"runtime/debug"
	"strconv"
	"strings"
	"sync"
	"time"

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
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"github.com/gin-gonic/gin"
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

// 运行模式枚举
type AutoBalanceMode string

const (
	ModeAutoBalance        AutoBalanceMode = "auto_balance"         // 离网自平衡模式
	ModeGridSOCMaintenance AutoBalanceMode = "grid_soc_maintenance" // 并网SOC维护模式
)

// 储能自平衡相关常量
const (
	// AutoBalanceCycle 自平衡调控周期（1分钟）
	AutoBalanceCycle = 1 * time.Minute

	// MinSOCThreshold SOC下限阈值（50%），防止过放
	MinSOCThreshold = 50.0

	// MaxSOCThreshold SOC上限阈值（90%），防止过充
	MaxSOCThreshold = 90.0

	// SOCValidMin SOC遥测有效值下限（0%）
	SOCValidMin = 0.0

	// SOCValidMax SOC遥测有效值上限（100%）
	SOCValidMax = 100.0

	// PowerDeadband 功率死区(kW)，-0.1~+0.1之间不调节
	PowerDeadband = 0.1

	// StorageMaxPowerRatio 储能最大出力比例(90%)
	StorageMaxPowerRatio = 0.9

	// StorageKeepPowerRatio 储能维护出力设定比例(90%)
	StorageKeepPowerRatio = 0.5

	// StoragePowerYC 储能功率遥测点号
	StoragePowerYC = "TotW_SE"

	// StorageSOCYC 储能SOC遥测点号（主）
	StorageSOCYC = "SOC"

	// StorageSOCBMS 储能BMS SOC遥测点号列表（备用）
	StorageSOCBMS = "SOC_BMS1,SOC_BMS2,SOC_BMS3,SOC_BMS4,SOC_BMS5"

	// ErrStopMod 储能模块故障
	ErrStopMod = "ErrStop_Mod1,ErrStop_Mod2,ErrStop_Mod3,ErrStop_Mod4,ErrStop_Mod5"

	// PVPowerYC 光伏功率遥测点号
	PVPowerYC = "TotW"

	// TransformerPowerYC 配变功率遥测点号
	TransformerPowerYC = "TotW"

	// ChargeGunPowerYC 可控负荷功率遥测点号
	ChargeGunPowerYC = "ChaW"

	// StoragePowerCmd 储能充放电控制参数名
	StoragePowerCmd = "PhW_Set"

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

	// PVLimPercentage 光伏限功率百分比(50%)
	PVLimPercentage = 50

	// PVLimRestoreValue 光伏限功率恢复值(100%)，取消限制时下发
	PVLimRestoreValue = 100

	// GridYxLostStopThreshold 并网遥信连续丢失多少次后停止服务
	GridYxLostStopThreshold = 3

	// PVLimitedHashKeyPrefix Redis key 前缀，用于持久化已限功率的光伏设备（第一步开关+第二步功率值均成功）
	// Hash 结构：key=auto_balance:pv_limited:{microgridMrid}, field=pvMrid, value="1"
	PVLimitedHashKeyPrefix = "auto_balance:pv_limited:"

	// PVSwitchEnabledHashKeyPrefix Redis key 前缀，用于持久化"第一步开关已启用、第二步功率值未成功"的光伏设备
	// 该中间态用于下一轮调控跳过第一步（开关已开），只补发第二步功率限制值
	// Hash 结构：key=auto_balance:pv_switch_enabled:{microgridMrid}, field=pvMrid, value="1"
	PVSwitchEnabledHashKeyPrefix = "auto_balance:pv_switch_enabled:"
)

// getPVLimSwitchIsYK 获取光伏限功率开关是否为遥控点（支持通过 yaml 配置覆盖）
// 配置项：auto-balance.pv-lim-switch-is-yk
func getPVLimSwitchIsYK() bool {
	return viper.GetBool("auto-balance.pv-lim-switch-is-yk")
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
	// 支持多个微网实例的并发控制
	cancelFuncs map[string]context.CancelFunc // key: microgridMrid, value: cancel function
	mutex       sync.RWMutex
	// states 按微网管理自平衡状态
	states     map[string]AutoBalanceState // key: microgridMrid
	stateMutex sync.RWMutex
	// executing 记录正在执行调控的微网,防止并发执行
	executing map[string]bool
	execMutex sync.Mutex
	// 台账缓存：额定容量(kWh)与额定功率(kW)
	capacityCache     map[string]float64
	capacityCacheTime map[string]time.Time
	capacityMutex     sync.RWMutex
	powerCache        map[string]float64
	powerCacheTime    map[string]time.Time
	powerMutex        sync.RWMutex
	// modes 按微网管理当前运行模式
	modes     map[string]AutoBalanceMode
	modeMutex sync.RWMutex
	// gridYxLostCount 记录并网遥信连续丢失次数
	gridYxLostCount map[string]int
	gridYxMutex     sync.RWMutex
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
	pvLimMutex         sync.RWMutex // 保护 pvLimitedDevices/pvSwitchEnabledDevices/pvReConfirmDevices 内存映射
	pvCmdMutex         sync.Mutex   // 保护 limit/cancel 命令时序互斥
	// pvEquipmentCache 光伏设备列表缓存（key=microgridMrid）
	pvEquipmentCache     map[string][]*tbaseequipment.TBaseEquipment
	pvEquipmentCacheTime map[string]time.Time
	pvEquipmentMutex     sync.RWMutex
	// pvLimSwitchIsYK 光伏限功率开关是否为遥控点（从配置文件读取，缓存避免重复读viper）
	pvLimSwitchIsYK bool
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
	svc := &autoBalanceService{
		srv:                    srv,
		controllerService:      ctrlSvc,
		redisCli:               redisCli,
		cancelFuncs:            make(map[string]context.CancelFunc),
		states:                 make(map[string]AutoBalanceState),
		executing:              make(map[string]bool),
		capacityCache:          make(map[string]float64),
		capacityCacheTime:      make(map[string]time.Time),
		powerCache:             make(map[string]float64),
		powerCacheTime:         make(map[string]time.Time),
		modes:                  make(map[string]AutoBalanceMode),
		gridYxLostCount:        make(map[string]int),
		pvLimitedDevices:       make(map[string]map[string]bool),
		pvSwitchEnabledDevices: make(map[string]map[string]bool),
		pvReConfirmDevices:     make(map[string]map[string]bool),
		pvEquipmentCache:       make(map[string][]*tbaseequipment.TBaseEquipment),
		pvEquipmentCacheTime:   make(map[string]time.Time),
		pvLimSwitchIsYK:        getPVLimSwitchIsYK(),
	}

	// 启动定时清理缓存的 goroutine，防止已下线设备的缓存永久残留
	go svc.startCacheCleaner()

	// 从 Redis 恢复上次运行残留的光伏限功率记录（进程重启后继续跟踪）
	go svc.restorePVLimitedDevices()
	// 从 Redis 恢复"开关已启用"中间态（进程重启后避免重复下发第一步开关命令）
	go svc.restorePVSwitchEnabledDevices()

	return svc, nil
}

// startCacheCleaner 定时清理过期缓存项（每天一次）
func (s *autoBalanceService) startCacheCleaner() {
	ticker := time.NewTicker(24 * time.Hour)
	defer ticker.Stop()
	for range ticker.C {
		s.cleanExpiredCache()
	}
}

// cleanExpiredCache 扫描并删除所有过期的 capacityCache、powerCache 和 pvEquipmentCache 条目
func (s *autoBalanceService) cleanExpiredCache() {
	now := time.Now()

	s.capacityMutex.Lock()
	var capacityCleaned int
	for mrid, expire := range s.capacityCacheTime {
		if now.After(expire) {
			delete(s.capacityCache, mrid)
			delete(s.capacityCacheTime, mrid)
			capacityCleaned++
		}
	}
	s.capacityMutex.Unlock()

	s.powerMutex.Lock()
	var powerCleaned int
	for mrid, expire := range s.powerCacheTime {
		if now.After(expire) {
			delete(s.powerCache, mrid)
			delete(s.powerCacheTime, mrid)
			powerCleaned++
		}
	}
	s.powerMutex.Unlock()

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

	if capacityCleaned > 0 || powerCleaned > 0 || pvEquipmentCleaned > 0 {
		log.Debugf("储能自平衡服务:缓存清理完成, 清理容量缓存%d条, 功率缓存%d条, 光伏设备缓存%d条",
			capacityCleaned, powerCleaned, pvEquipmentCleaned)
	}
}

// Start 启动指定微网的自平衡服务
func (s *autoBalanceService) Start(ctx context.Context, microgridMrid string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.startMicrogridServiceLocked(ctx, microgridMrid, ModeAutoBalance, s.runCycle, "自平衡服务", nil)
}

// startMicrogridServiceLocked 启动微网服务的公共逻辑（调用方必须已持有 s.mutex）
// onSwitch 在模式切换（停止旧任务后、启动新任务前）时执行，可为 nil
func (s *autoBalanceService) startMicrogridServiceLocked(
	ctx context.Context,
	microgridMrid string,
	mode AutoBalanceMode,
	runFunc func(context.Context, string),
	serviceName string,
	onSwitch func(),
) error {
	// 检查该微网是否已在运行
	if cancel, exists := s.cancelFuncs[microgridMrid]; exists {
		if s.getMode(microgridMrid) == mode {
			log.Warnf("微网%s的%s已在运行中", microgridMrid, serviceName)
			return nil
		}
		log.Warnf("微网%s当前运行模式为%s，先停止再启动%s",
			microgridMrid, s.getMode(microgridMrid), serviceName)
		cancel()
		delete(s.cancelFuncs, microgridMrid)
		if onSwitch != nil {
			onSwitch()
		}
	}

	// 为该微网创建独立的 context
	microCtx, cancel := context.WithCancel(ctx)
	s.cancelFuncs[microgridMrid] = cancel
	s.setMode(microgridMrid, mode)

	// 注意：旧 goroutine 被 cancel 后可能不会立即退出。
	// 若旧 goroutine 已触发 ticker 但尚未执行完，executeBalanceCycleWithGuard
	// 内部通过 s.getMode() 实时读取当前模式，因此会按新 mode 分派逻辑。
	// executing 守卫保证同一微网不会并发执行，行为上正确，但属于隐式依赖。
	go runFunc(microCtx, microgridMrid)

	log.Infof("微网%s的%s已启动,调控周期: %v", microgridMrid, serviceName, AutoBalanceCycle)
	return nil
}

// Stop 停止指定微网的自平衡服务
// 只停止调控，不取消光伏限功率：并网/离网流程进行中需保持光伏受限，
// 待流程成功（如并网成功）后由调用方显式调用 CancelPVLimPower 恢复光伏满发
func (s *autoBalanceService) Stop(microgridMrid string) {
	s.mutex.Lock()
	cancel, exists := s.cancelFuncs[microgridMrid]
	if !exists {
		s.mutex.Unlock()
		log.Warnf("微网%s的自平衡服务未在运行", microgridMrid)
		s.clearMode(microgridMrid) // 兜底：无论是否存在都清除模式，防止状态不一致
		// 注意：此处不再清理光伏限功率记录。流程进行中（如并网开始后、并网成功前）
		// 光伏仍处于限功率状态，清除记录会导致状态与实际不符；
		// 记录由 CancelPVLimPower 在流程成功后统一清理
		return
	}

	// 记录停止前的模式，用于日志
	mode := s.getMode(microgridMrid)

	// 取消该微网的调控周期
	cancel()
	delete(s.cancelFuncs, microgridMrid)
	s.clearMode(microgridMrid)

	// 重置状态为 Free，避免 GetState 返回旧状态
	s.setState(microgridMrid, Free)
	s.mutex.Unlock()

	// 注意：此处不再自动取消光伏限功率，光伏保持当前受限状态
	// 需要恢复光伏满发时，由调用方显式调用 CancelPVLimPower
	log.Infof("微网%s的自平衡服务已停止,停止前模式=%s,光伏限功率状态保持不变", microgridMrid, mode)
}

// CancelPVLimPower 取消指定微网的光伏限功率（恢复光伏满发）
// 与 Stop 解耦：并网/离网流程进行中需保持光伏受限，流程成功后才调用本方法
func (s *autoBalanceService) CancelPVLimPower(microgridMrid string) {
	s.cancelAllPVLimPower(microgridMrid)
}

// StopGridSOCMaintenance 停止指定微网的并网SOC维护服务
// 仅当该微网当前运行模式为并网SOC维护时才会执行停止操作
func (s *autoBalanceService) StopGridSOCMaintenance(microgridMrid string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	cancel, exists := s.cancelFuncs[microgridMrid]
	if !exists {
		log.Warnf("微网%s的并网SOC维护未在运行", microgridMrid)
		s.clearMode(microgridMrid)
		return
	}

	if s.getMode(microgridMrid) != ModeGridSOCMaintenance {
		log.Warnf("微网%s当前运行模式为%s，不是并网SOC维护，不进行停止操作",
			microgridMrid, s.getMode(microgridMrid))
		return
	}

	// 取消该微网的并网SOC维护周期
	cancel()
	delete(s.cancelFuncs, microgridMrid)
	s.clearMode(microgridMrid)

	// 重置状态为 Free
	s.setState(microgridMrid, Free)

	log.Infof("微网%s的并网SOC维护已停止", microgridMrid)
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
	ticker := time.NewTicker(AutoBalanceCycle)
	defer ticker.Stop()

	log.Infof("微网%s的自平衡定时任务已启动,每%v执行一次", microgridMrid, AutoBalanceCycle)

	// 立即执行一次调控
	s.executeBalanceCycleWithGuard(microgridMrid)

	for {
		select {
		case <-ctx.Done():
			log.Infof("微网%s的自平衡服务已完全停止(goroutine退出)", microgridMrid)
			return
		case <-ticker.C:
			// 使用守卫机制确保同一微网不会并发执行调控周期
			s.executeBalanceCycleWithGuard(microgridMrid)
		}
	}
}

// executeBalanceCycleWithGuard 确保同一微网的调控周期不会并发执行
func (s *autoBalanceService) executeBalanceCycleWithGuard(microgridMrid string) {
	s.execMutex.Lock()
	if s.executing[microgridMrid] {
		s.execMutex.Unlock()
		log.Warnf("微网%s的调控周期正在执行中,跳过本次触发", microgridMrid)
		return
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
}

// executeBalanceCycle 自平衡调控主流程
// 1. 对微网下全部光伏下发限功率50%
// 2. 计算 TotalPower = Pt + Ps（配变总交换功率 + 储能总出力）
// 3. 死区控制：-3kW < TotalPower < +3kW 不调节
// 4. SOC预检查 + 90%出力限制后下发储能控制命令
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

	// 自检：并网遥信状态检查  防止状态不一致，如果现场从离网切到并网，但自平衡服务未收到停机指令
	connected, reliable := s.checkGridConnection(microgridMrid)
	if !reliable {
		s.gridYxMutex.Lock()
		s.gridYxLostCount[microgridMrid]++
		cnt := s.gridYxLostCount[microgridMrid]
		s.gridYxMutex.Unlock()
		log.Errorf("微网%s并网开关遥信不可用(连续%d次),本轮不调控", microgridMrid, cnt)
		if cnt >= GridYxLostStopThreshold {
			s.Stop(microgridMrid)
			// 遥信不可用无法判断运行状态，按安全侧恢复光伏满发，避免光伏长期受限
			s.CancelPVLimPower(microgridMrid)
		}
		stopReason = fmt.Sprintf("并网遥信不可用(连续%d次)", cnt)
		return
	}
	s.gridYxMutex.Lock()
	delete(s.gridYxLostCount, microgridMrid)
	s.gridYxMutex.Unlock()
	if connected {
		log.Warnf("微网%s检测到已并网,自平衡服务已停止,切换为并网SOC维护", microgridMrid)
		s.Stop(microgridMrid)
		// 已并网说明大电网可支撑，恢复光伏满发
		s.CancelPVLimPower(microgridMrid)
		// 兜底：若"并网成功"消息丢失(MQTT丢包等)，本自检是唯一的并网感知途径。
		// 此时仅停止自平衡会导致储能SOC长期无人维护，故在此主动切换为并网SOC维护。
		// 注意：必须使用 context.Background()，因为 Stop() 已 cancel 掉当前周期的 ctx，
		// 复用被取消的 ctx 会使新建的 SOC 维护 goroutine 立即退出。
		// StartGridSOCMaintenance 幂等：模式相同时直接返回，不会与正常并网流程重复启动。
		if err := s.StartGridSOCMaintenance(context.Background(), microgridMrid); err != nil {
			log.Errorf("微网%s检测到已并网后启动并网SOC维护失败: %v", microgridMrid, err)
		}
		stopReason = "检测到已并网"
		return
	}

	// 记录调控历史
	history := &tautobalancehistory.TAutoBalanceHistory{
		Mrid:          utils.GenerateSnowflakeIDStr(),
		MicrogridMrid: microgridMrid,
		CycleTime:     time.Now().Format("2006-01-02 15:04:05"),
	}

	// 1. 获取所有储能设备
	storages, err := s.getStorageEquipments(microgridMrid)
	if err != nil {
		log.Errorf("微网%s的储能自平衡服务获取储能设备列表失败: %v", microgridMrid, err)
		history.PreviousState = s.setStateWithPrevious(microgridMrid, Fault)
		history.TargetState = string(Fault)
		history.Remark = fmt.Sprintf("获取储能设备失败: %v", err)
		s.saveHistory(history)
		stopReason = fmt.Sprintf("获取储能设备失败:%v", err)
		return
	}
	// 计算储能总额定容量
	var totalRatedCapacity float64
	for _, st := range storages {
		if st != nil {
			totalRatedCapacity += s.parseRatedCapacity(st)
		}
	}
	history.TotalRatedCapacity = totalRatedCapacity
	history.TotalStorageCount = len(storages)

	if len(storages) == 0 {
		log.Warnf("微网%s的储能自平衡服务未找到储能设备", microgridMrid)
		s.setStateWithPrevious(microgridMrid, Free)
		history.TargetState = string(Free)
		history.Remark = "未找到储能设备"
		s.saveHistory(history)
		stopReason = "未找到储能设备"
		return
	}

	// 2. 过滤出健康的储能设备(非故障状态)
	healthyStorages := s.filterHealthyStorages(storages)
	if len(healthyStorages) == 0 {
		log.Warnf("储能自平衡服务未找到健康的储能设备")
		history.PreviousState = s.setStateWithPrevious(microgridMrid, Fault)
		history.TargetState = string(Fault)
		history.Remark = "未找到健康的储能设备"
		s.saveHistory(history)
		stopReason = "未找到健康的储能设备"
		return
	}
	history.HealthyStorageCount = len(healthyStorages)

	// 3. 对微网下全部光伏下发限功率50%（先确认有健康储能才限功率；已限功率则跳过）
	s.limitPVPowerForBalanceCycle(microgridMrid)

	// 4. 收集所有健康储能（SOC数据无效才提前挂网，不再统一按SOC边界筛选）
	var eligibleStorages []*tbaseequipment.TBaseEquipment
	for _, storage := range healthyStorages {
		if storage == nil {
			continue
		}
		soc := s.getStorageSOC(storage)
		if soc < 0 {
			log.Warnf("微网%s储能%s SOC数据无效,本轮挂网", microgridMrid, storage.Mrid)
			err := s.sendStorageControlCommand(storage, 0, Free)
			if err != nil {
				log.Errorf("微网%s储能%s SOC无效挂网失败: %v,继续处理其余设备", microgridMrid, storage.Mrid, err)
				continue
			}
			continue
		}
		eligibleStorages = append(eligibleStorages, storage)
	}

	if len(eligibleStorages) == 0 {
		log.Warnf("微网%s无健康储能可参与调控,本轮全部挂网", microgridMrid)
		history.PreviousState = s.setStateWithPrevious(microgridMrid, Free)
		history.TargetState = string(Free)
		history.Remark = "无健康储能"
		s.saveHistory(history)
		stopReason = "无健康储能可参与调控"
		return
	}

	// 5. 计算自平衡调控功率及总光伏/总负荷
	// TotalPower = Pt + Ps（配变总交换功率 + 储能总出力，正为放电，负为充电）
	totalPower := s.calculateBalancePower(microgridMrid, healthyStorages)
	history.PowerDiff = totalPower

	// 计算总光伏功率和总负荷功率（供历史记录）
	totalPVPower, _ := s.calculateTotalPVPower(microgridMrid)
	history.TotalPvPower = totalPVPower
	var totalStoragePower float64
	for _, st := range healthyStorages {
		if st != nil {
			totalStoragePower += s.getStoragePower(st)
		}
	}
	transformerPower := s.calculateTotalTransformerPower(microgridMrid)
	history.TotalLoadPower = transformerPower + totalStoragePower + totalPVPower

	// 6. 死区控制：-3kW < TotalPower < +3kW 不调节
	// 不调节 = 保持现状，不下发任何控制命令，让储能维持当前出力
	if totalPower > -PowerDeadband && totalPower < PowerDeadband {
		log.Infof("微网%s的储能自平衡 TotalPower=%.2f kW在死区[%.0f,%.0f]内，不调节，保持现状", microgridMrid, totalPower, -PowerDeadband, PowerDeadband)
		history.PreviousState = s.setStateWithPrevious(microgridMrid, Free)
		history.TargetState = string(Free)
		history.Remark = fmt.Sprintf("死区不调节: TotalPower=%.2f", totalPower)
		s.saveHistory(history)
		stopReason = fmt.Sprintf("死区不调节:TotalPower=%.2f", totalPower)
		return
	}

	// 7. 方向判定：直接根据 totalPower 符号决定微网整体调控方向
	// 不再用平均SOC做统一判断，单台SOC兼容性由 dispatchControlCommandsV2 逐台处理
	avgSOC := s.calculateAverageSOC(eligibleStorages)
	history.AvgSoc = avgSOC

	var targetState AutoBalanceState
	var controlPower float64
	if totalPower > PowerDeadband {
		targetState = Discharging
		controlPower = totalPower
		log.Infof("微网%s的储能自平衡 放电模式: TotalPower=%.2f kW, 平均SOC=%.2f%%", microgridMrid, totalPower, avgSOC)
	} else if totalPower < -PowerDeadband {
		targetState = Charging
		controlPower = totalPower
		log.Infof("微网%s的储能自平衡 充电模式: TotalPower=%.2f kW, 平均SOC=%.2f%%", microgridMrid, totalPower, avgSOC)
	} else {
		targetState = Free
		controlPower = 0
		log.Infof("微网%s的储能自平衡 空闲模式: TotalPower=%.2f kW, 平均SOC=%.2f%%", microgridMrid, totalPower, avgSOC)
	}

	// 更新状态(原子操作:记录旧状态并设置新状态)
	history.PreviousState = s.setStateWithPrevious(microgridMrid, targetState)
	history.TargetState = string(targetState)
	history.TotalControlPower = controlPower

	// 8. 下发控制命令（逐台SOC检查 + 90%出力限制）
	commandResults := s.dispatchControlCommandsV2(eligibleStorages, controlPower)
	// 只有至少一台设备成功下发命令才记为已下发
	for _, result := range commandResults {
		if result.Success {
			history.CommandIssued = true
			break
		}
	}

	// 9. 记录控制结果
	if resultJSON, err := json.Marshal(commandResults); err == nil {
		history.CommandResult = string(resultJSON)
	}
	s.saveHistory(history)
	stopReason = fmt.Sprintf("执行完成,当前状态=%s", targetState)
	return
}

// checkGridConnection 检查微网并网状态
// 返回 (是否并网, 遥信是否可信)
// 开关查不到/遥信无数据/quality无效 → connected=false, reliable=false
// value==1 → connected=true, reliable=true（并网）
// 其余 → connected=false, reliable=true（离网）
func (s *autoBalanceService) checkGridConnection(microgridMrid string) (connected, reliable bool) {
	var switchEntity *tbaseequipment.TBaseEquipment
	err := s.srv.Store().GetGORMDB().
		Where("power_area_mrid = ?", microgridMrid).
		Where("equipment_type = ?", GridSwitchEquipmentType).
		Where("aggregate = ?", 1).
		First(&switchEntity).Error
	if err != nil || switchEntity == nil || switchEntity.Mrid == "" {
		log.Warnf("储能自平衡服务:未查询到微网%s的并网开关设备", microgridMrid)
		return false, false
	}

	yxKey := fmt.Sprintf("%s%s:%s", common_config.T_DT_YX, switchEntity.Mrid, GridSwitchPosTag)
	yxData, err := utils.HPipGetData2Map(s.getContext(), s.redisCli.Client, []string{yxKey})
	if err != nil || yxData == nil {
		log.Warnf("储能自平衡服务:读取微网%s并网开关遥信失败", microgridMrid)
		return false, false
	}

	data, ok := yxData[yxKey]
	if !ok || data == nil {
		log.Warnf("储能自平衡服务:微网%s并网开关遥信无数据", microgridMrid)
		return false, false
	}

	// 检查通信质量(quality=1表示数据有效)
	if quality, ok := data["quality"]; ok {
		if cast.ToInt(quality) != 1 {
			log.Warnf("储能自平衡服务:微网%s并网开关遥信数据无效,quality=%s",
				microgridMrid, quality)
			return false, false
		}
	} else {
		log.Warnf("储能自平衡服务:微网%s并网开关遥信缺少quality字段", microgridMrid)
		return false, false
	}

	// 读取遥信值: 1=合闸(并网),其他=分闸(离网)
	val, ok := data["value"]
	if !ok {
		log.Warnf("储能自平衡服务:微网%s并网开关遥信缺少value字段,数据不完整", microgridMrid)
		return false, false
	}

	if cast.ToInt(val) == 1 {
		log.Debugf("储能自平衡服务:微网%s并网开关处于合闸状态(并网)", microgridMrid)
		return true, true
	}

	log.Debugf("储能自平衡服务:微网%s并网开关处于分闸状态(离网)", microgridMrid)
	return false, true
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
func (s *autoBalanceService) filterHealthyStorages(storages []*tbaseequipment.TBaseEquipment) []*tbaseequipment.TBaseEquipment {
	healthy := make([]*tbaseequipment.TBaseEquipment, 0, len(storages))

	for _, storage := range storages {
		if storage == nil {
			log.Warn("储能自平衡服务:储能设备指针为nil,跳过")
			continue
		}
		// 检查设备是否故障（通过遥信或运行状态判断）
		if s.isStorageFault(storage) {
			log.Warnf("储能自平衡服务 储能设备%s处于故障状态，跳过", storage.Mrid)
			continue
		}
		healthy = append(healthy, storage)
	}

	return healthy
}

// isStorageFault 判断储能设备是否故障
func (s *autoBalanceService) isStorageFault(storage *tbaseequipment.TBaseEquipment) bool {
	// 从Redis读取遥信值判断模块故障状态
	// 遥信点: ErrStop_Mod1, ErrStop_Mod2, ErrStop_Mod3, ErrStop_Mod4, ErrStop_Mod5
	// 值为1表示故障,0表示正常
	errStopModTags := strings.Split(ErrStopMod, ",")

	// 批量构建所有遥信Key
	keys := make([]string, 0, len(errStopModTags))
	for _, modTag := range errStopModTags {
		yxKey := fmt.Sprintf("%s%s:%s", common_config.T_DT_YX, storage.Mrid, modTag)
		keys = append(keys, yxKey)
	}

	// 一次性批量读取
	allData, err := utils.HPipGetData2Map(s.getContext(), s.redisCli.Client, keys)
	if err != nil || allData == nil {
		log.Warnf("储能自平衡服务:批量读取储能设备%s故障遥信失败: %v", storage.Mrid, err)
		// 通信异常，判定为故障
		return true
	}

	validDataCount := 0 // 有效数据点数量
	faultDataCount := 0 // 故障数据点数量

	for _, modTag := range errStopModTags {
		yxKey := fmt.Sprintf("%s%s:%s", common_config.T_DT_YX, storage.Mrid, modTag)
		yxData, ok := allData[yxKey]
		if !ok || yxData == nil {
			log.Warnf("储能自平衡服务:读取储能设备%s的遥信%s无数据", storage.Mrid, modTag)
			continue
		}

		// 检查通信质量(quality=1表示数据有效)
		if quality, ok := yxData["quality"]; ok {
			if cast.ToInt(quality) != 1 {
				log.Warnf("储能自平衡服务:储能设备%s的%s数据无效,quality=%s",
					storage.Mrid, modTag, quality)
				continue // 数据无效,跳过该遥信点的判断
			}
		} else {
			log.Warnf("储能自平衡服务:储能设备%s的%s缺少quality字段",
				storage.Mrid, modTag)
			continue // 缺少quality字段,跳过判断
		}

		// 数据有效,计数
		validDataCount++

		// 检查遥信值(仅当数据有效时)
		if val, ok := yxData["value"]; ok {
			// 遥信值为1表示故障
			if status := cast.ToInt(val); status == 1 {
				log.Warnf("储能自平衡服务:储能设备%s的%s故障,遥信值=%d",
					storage.Mrid, modTag, status)
				faultDataCount++
			}
		} else {
			log.Warnf("储能自平衡服务:储能设备%s的%s缺少value字段",
				storage.Mrid, modTag)
			continue
		}
	}

	// 如果所有遥信点都查询不到或质量码都是0,说明通信异常,判定为故障
	if validDataCount == 0 {
		log.Errorf("储能自平衡服务:储能设备%s的所有故障遥信点均无效,判定为故障", storage.Mrid)
		return true
	}

	// 如果有任何一个模块故障,则判定为故障
	if faultDataCount > 0 {
		log.Errorf("储能自平衡服务:储能设备%s有%d个模块故障,判定为故障",
			storage.Mrid, faultDataCount)
		return true
	}

	return false
}

// parseRatedCapacity 从台账解析额定容量(kWh)，带缓存
func (s *autoBalanceService) parseRatedCapacity(storage *tbaseequipment.TBaseEquipment) float64 {
	if storage == nil {
		log.Warn("储能自平衡服务:储能设备指针为nil")
		return 0
	}

	// 先查缓存（含TTL检查）
	s.capacityMutex.RLock()
	if val, ok := s.capacityCache[storage.Mrid]; ok {
		if expire, ok2 := s.capacityCacheTime[storage.Mrid]; ok2 && time.Now().Before(expire) {
			s.capacityMutex.RUnlock()
			return val
		}
	}
	s.capacityMutex.RUnlock()

	// 缓存过期或不存在，清理可能存在的过期项
	s.capacityMutex.Lock()
	if expire, ok := s.capacityCacheTime[storage.Mrid]; ok && time.Now().After(expire) {
		delete(s.capacityCache, storage.Mrid)
		delete(s.capacityCacheTime, storage.Mrid)
	}
	s.capacityMutex.Unlock()

	if storage.LedgerCase == nil || *storage.LedgerCase == "" {
		log.Warnf("储能自平衡服务:储能设备%s的台账为空", storage.Mrid)
		return 0
	}

	// 使用XmlModelUtil解析XML台账
	xmlUtil := common.NewXmlModelUtil()
	var xmlTypeDto common.XmlTypeDto

	if err := xmlUtil.ParseXMLToModel(*storage.LedgerCase, &xmlTypeDto); err != nil {
		log.Errorf("储能自平衡服务:解析储能设备%s的台账失败: %v", storage.Mrid, err)
		return 0
	}

	// 遍历台账模型,查找RatedCapacity字段
	if xmlTypeDto.ObjectModelLedger == nil {
		log.Warnf("储能自平衡服务:储能设备%s的台账模型为空", storage.Mrid)
		return 0
	}

	for _, modelXML := range xmlTypeDto.ObjectModelLedger {
		if modelXML.Name == "RatedCapacity" && modelXML.Mrid != "" {
			if val, err := strconv.ParseFloat(modelXML.Mrid, 64); err == nil {
				log.Debugf("储能自平衡服务:解析储能设备%s的额定容量=%.2f", storage.Mrid, val)
				s.capacityMutex.Lock()
				s.capacityCache[storage.Mrid] = val
				s.capacityCacheTime[storage.Mrid] = time.Now().Add(CacheTTL)
				s.capacityMutex.Unlock()
				return val
			}
		}
	}

	log.Warnf("储能自平衡服务:未在储能设备%s的台账中找到RatedCapacity字段", storage.Mrid)
	return 0
}

// parseRatedPower 从台账解析额定功率(kW)，带缓存
func (s *autoBalanceService) parseRatedPower(storage *tbaseequipment.TBaseEquipment) float64 {
	if storage == nil {
		log.Warn("储能自平衡服务:储能设备指针为nil")
		return 0
	}

	// 先查缓存（含TTL检查）
	s.powerMutex.RLock()
	if val, ok := s.powerCache[storage.Mrid]; ok {
		if expire, ok2 := s.powerCacheTime[storage.Mrid]; ok2 && time.Now().Before(expire) {
			s.powerMutex.RUnlock()
			return val
		}
	}
	s.powerMutex.RUnlock()

	// 缓存过期或不存在，清理可能存在的过期项
	s.powerMutex.Lock()
	if expire, ok := s.powerCacheTime[storage.Mrid]; ok && time.Now().After(expire) {
		delete(s.powerCache, storage.Mrid)
		delete(s.powerCacheTime, storage.Mrid)
	}
	s.powerMutex.Unlock()

	if storage.LedgerCase == nil || *storage.LedgerCase == "" {
		log.Warnf("储能自平衡服务:储能设备%s的台账为空", storage.Mrid)
		return 0
	}

	// 使用XmlModelUtil解析XML台账
	xmlUtil := common.NewXmlModelUtil()
	var xmlTypeDto common.XmlTypeDto

	if err := xmlUtil.ParseXMLToModel(*storage.LedgerCase, &xmlTypeDto); err != nil {
		log.Errorf("储能自平衡服务:解析储能设备%s的台账失败: %v", storage.Mrid, err)
		return 0
	}

	// 遍历台账模型,查找RatedPower字段
	if xmlTypeDto.ObjectModelLedger == nil {
		log.Warnf("储能自平衡服务:储能设备%s的台账模型为空", storage.Mrid)
		return 0
	}

	for _, modelXML := range xmlTypeDto.ObjectModelLedger {
		if modelXML.Name == "RatedPower" && modelXML.Mrid != "" {
			if val, err := strconv.ParseFloat(modelXML.Mrid, 64); err == nil {
				log.Debugf("储能自平衡服务:解析储能设备%s的额定功率=%.2f", storage.Mrid, val)
				s.powerMutex.Lock()
				s.powerCache[storage.Mrid] = val
				s.powerCacheTime[storage.Mrid] = time.Now().Add(CacheTTL)
				s.powerMutex.Unlock()
				return val
			}
		}
	}

	log.Warnf("储能自平衡服务:未在储能设备%s的台账中找到RatedPower字段", storage.Mrid)
	return 0
}

// calculateAverageSOC 计算储能平均SOC
func (s *autoBalanceService) calculateAverageSOC(storages []*tbaseequipment.TBaseEquipment) float64 {
	if len(storages) == 0 {
		return 0
	}

	totalSOC := 0.0
	validCount := 0

	for _, storage := range storages {
		soc := s.getStorageSOC(storage)
		if soc >= 0 {
			totalSOC += soc
			validCount++
		}
	}

	if validCount == 0 {
		return 0
	}

	return totalSOC / float64(validCount)
}

// getStorageSOC 获取单个储能设备的SOC
func (s *autoBalanceService) getStorageSOC(storage *tbaseequipment.TBaseEquipment) float64 {
	if storage == nil {
		log.Warn("储能自平衡服务:储能设备指针为nil,无法获取SOC")
		return -1
	}

	// 批量构建主SOC + BMS备用点
	bmsTags := strings.Split(StorageSOCBMS, ",")
	keys := make([]string, 0, 1+len(bmsTags))
	socKey := fmt.Sprintf("%s%s:%s", common_config.T_DT_YC, storage.Mrid, StorageSOCYC)
	keys = append(keys, socKey)
	for _, bmsTag := range bmsTags {
		bmsKey := fmt.Sprintf("%s%s:%s", common_config.T_DT_YC, storage.Mrid, bmsTag)
		keys = append(keys, bmsKey)
	}

	// 一次性批量读取
	allData, err := utils.HPipGetData2Map(s.getContext(), s.redisCli.Client, keys)
	if err != nil || allData == nil {
		log.Warnf("储能自平衡服务:批量读取储能设备%s的SOC数据失败: %v", storage.Mrid, err)
		return -1
	}

	// 优先读取主SOC点
	if socData, ok := allData[socKey]; ok && socData != nil {
		if quality, ok := socData["quality"]; ok && cast.ToInt(quality) == 1 {
			if val, ok := socData["value"]; ok {
				soc := cast.ToFloat64(val)
				if soc >= SOCValidMin && soc <= SOCValidMax {
					return soc
				}
				log.Warnf("储能自平衡服务:储能设备%s的主SOC值异常,soc=%.2f,有效范围%.0f-%.0f", storage.Mrid, soc, SOCValidMin, SOCValidMax)
			}
		} else {
			log.Debugf("储能自平衡服务:储能设备%s的SOC数据无效,quality=%v,尝试备用方案",
				storage.Mrid, quality)
		}
	}

	// 备用：读取BMS1-BMS5取平均
	totalSOC := 0.0
	validCount := 0
	for i, bmsTag := range bmsTags {
		bmsKey := keys[i+1]
		bmsData, ok := allData[bmsKey]
		if !ok || bmsData == nil {
			continue
		}
		// 检查通信质量(quality=1表示数据有效)
		if quality, ok := bmsData["quality"]; ok {
			if cast.ToInt(quality) != 1 {
				log.Debugf("储能自平衡服务:储能设备%s的BMS%s数据无效,quality=%s,跳过",
					storage.Mrid, bmsTag, quality)
				continue
			}
		} else {
			log.Warnf("储能自平衡服务:储能设备%s的BMS%s缺少quality字段,跳过",
				storage.Mrid, bmsTag)
			continue
		}

		// 检查SOC值(仅当数据有效时)
		if val, ok := bmsData["value"]; ok {
			soc := cast.ToFloat64(val)
			if soc >= SOCValidMin && soc <= SOCValidMax {
				totalSOC += soc
				validCount++
			} else {
				log.Warnf("储能自平衡服务:储能设备%s的BMS%s SOC值异常,soc=%.2f,有效范围%.0f-%.0f", storage.Mrid, bmsTag, soc, SOCValidMin, SOCValidMax)
			}
		}
	}

	if validCount > 0 {
		return totalSOC / float64(validCount)
	}

	return -1 // 表示获取失败
}

// dispatchControlCommandsV2 新版功率分配：逐台独立方向 + SOC兼容性检查 + 90%出力限制
// 1. 根据 totalControlPower 符号确定微网整体调控方向
// 2. 逐台检查SOC是否允许参与该方向：不允许的设备挂网
// 3. 允许参与的设备按额定功率比例分配
// 4. 总需求超过参与者总额定功率90%时等比例压缩
// 5. 单台限制在额定功率90%以内
func (s *autoBalanceService) dispatchControlCommandsV2(
	storages []*tbaseequipment.TBaseEquipment,
	totalControlPower float64,
) map[string]ControlResult {
	commandResults := make(map[string]ControlResult)

	// 根据总功率符号确定目标方向（调用方已排除死区，totalControlPower 不可能为 0）
	requiredState := Discharging
	if totalControlPower < 0 {
		requiredState = Charging
	}

	// 第一步：逐台SOC检查，根据目标方向筛选参与者
	var qualified []*tbaseequipment.TBaseEquipment
	var totalQualifiedRatedPower float64
	// 收集需要挂网的储能（SOC 不达标的），最后与主功率命令一起统一批量下发
	var hangupStorages []*tbaseequipment.TBaseEquipment
	hangupReasons := make(map[string]string)

	for _, storage := range storages {
		if storage == nil {
			continue
		}
		soc := s.getStorageSOC(storage)
		ratedPower := s.parseRatedPower(storage)
		if ratedPower <= 0 {
			commandResults[storage.Mrid] = ControlResult{Status: "skipped", Reason: "额定功率无效", Success: false}
			continue
		}

		// 根据目标方向判断SOC是否允许参与
		needHangup := false
		var hangupReason string
		if requiredState == Discharging {
			if soc < MinSOCThreshold {
				needHangup = true
				hangupReason = fmt.Sprintf("放电模式:储能设备%s SOC=%.1f%%<%.0f%%，不能放电，需挂网", storage.Mrid, soc, MinSOCThreshold)
			}
		} else {
			if soc >= MaxSOCThreshold {
				needHangup = true
				hangupReason = fmt.Sprintf("充电模式:储能设备%s SOC=%.1f%%>=%.0f%%，不能充电，需挂网", storage.Mrid, soc, MaxSOCThreshold)
			}
		}

		if needHangup {
			hangupStorages = append(hangupStorages, storage)
			hangupReasons[storage.Mrid] = hangupReason
			continue
		}

		qualified = append(qualified, storage)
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
		for _, storage := range qualified {
			ratedPower := s.parseRatedPower(storage)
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

			// 限制在额定功率范围内
			if allocatedPower > ratedPower {
				allocatedPower = ratedPower
			} else if allocatedPower < -ratedPower {
				allocatedPower = -ratedPower
			}

			allocatedMap[storage.Mrid] = allocatedPower
		}
	} else {
		log.Warnf("储能自平衡服务:没有SOC合格的储能设备可参与%s", requiredState)
	}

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
	for _, storage := range qualified {
		cmdItems = append(cmdItems, storageCmdItem{
			MRID:  storage.Mrid + ":" + StoragePowerCmd,
			power: allocatedMap[storage.Mrid],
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
	for _, storage := range qualified {
		allocatedPower := allocatedMap[storage.Mrid]
		currentPower := s.getStoragePower(storage)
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

// sendStorageControlCommand 发送单台储能控制命令（设点接口）
// 内部复用 sendStorageControlCommandBatch，统一 Free→0 的语义与下发路径。
func (s *autoBalanceService) sendStorageControlCommand(
	storage *tbaseequipment.TBaseEquipment,
	power float64,
	state AutoBalanceState,
) error {
	if storage == nil {
		return fmt.Errorf("储能设备指针为nil")
	}

	results := s.sendStorageControlCommandBatch([]storageCmdItem{
		{MRID: storage.Mrid + ":" + StoragePowerCmd, power: power, state: state},
	})
	if !results[storage.Mrid+":"+StoragePowerCmd] {
		return fmt.Errorf("发送储能控制（设点）命令失败: %s", storage.Mrid)
	}
	return nil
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
				Type: 0,
			},
			DecValue: value,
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

// stopAllStorages 停止所有储能设备的充放电（批量下发，单请求含多个点）
func (s *autoBalanceService) stopAllStorages(storages []*tbaseequipment.TBaseEquipment) {
	var todo []*tbaseequipment.TBaseEquipment
	for _, storage := range storages {
		if storage != nil {
			todo = append(todo, storage)
		}
	}
	if len(todo) == 0 {
		return
	}

	items := make([]storageCmdItem, 0, len(todo))
	for _, st := range todo {
		items = append(items, storageCmdItem{
			MRID:  st.Mrid + ":" + StoragePowerCmd,
			power: 0,
			state: Free,
		})
	}
	results := s.sendStorageControlCommandBatch(items)
	for _, st := range todo {
		mrid := st.Mrid + ":" + StoragePowerCmd
		if !results[mrid] {
			log.Errorf("停止储能设备%s失败", st.Mrid)
		}
	}
}

// getContext 获取可用的context
func (s *autoBalanceService) getContext() context.Context {
	return context.Background()
}

// saveHistory 保存调控历史记录
func (s *autoBalanceService) saveHistory(history *tautobalancehistory.TAutoBalanceHistory) {
	if err := s.srv.Store().GetGORMDB().Create(history).Error; err != nil {
		log.Errorf("微网%s的自平衡调控历史记录保存失败: %v", history.MicrogridMrid, err)
	} else {
		log.Infof("微网%s的自平衡调控历史记录已保存: 状态=%s, 功率差=%.2f kW",
			history.MicrogridMrid, history.TargetState, history.PowerDiff)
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
func (s *autoBalanceService) GetMode(microgridMrid string) string {
	s.modeMutex.RLock()
	defer s.modeMutex.RUnlock()
	if mode, exists := s.modes[microgridMrid]; exists {
		return string(mode)
	}
	return ""
}

// setMode 设置指定微网的运行模式(内部方法)
func (s *autoBalanceService) setMode(microgridMrid string, mode AutoBalanceMode) {
	s.modeMutex.Lock()
	defer s.modeMutex.Unlock()
	s.modes[microgridMrid] = mode
}

// getMode 获取指定微网的运行模式(内部方法)
func (s *autoBalanceService) getMode(microgridMrid string) AutoBalanceMode {
	s.modeMutex.RLock()
	defer s.modeMutex.RUnlock()
	if mode, exists := s.modes[microgridMrid]; exists {
		return mode
	}
	return ""
}

// clearMode 清除指定微网的运行模式(内部方法)
func (s *autoBalanceService) clearMode(microgridMrid string) {
	s.modeMutex.Lock()
	defer s.modeMutex.Unlock()
	delete(s.modes, microgridMrid)
}

// StartGridSOCMaintenance 启动指定微网的并网SOC维护服务
func (s *autoBalanceService) StartGridSOCMaintenance(ctx context.Context, microgridMrid string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()
	return s.startMicrogridServiceLocked(ctx, microgridMrid, ModeGridSOCMaintenance, s.runGridSOCMaintenance, "并网SOC维护", func() {
		// 模式切换时取消光伏限功率（并网SOC维护不需要限功率）
		s.cancelAllPVLimPower(microgridMrid)
	})
}

// runGridSOCMaintenance 并网SOC维护定时循环
func (s *autoBalanceService) runGridSOCMaintenance(ctx context.Context, microgridMrid string) {
	ticker := time.NewTicker(AutoBalanceCycle)
	defer ticker.Stop()

	log.Infof("微网%s的并网SOC维护定时任务已启动,每%v执行一次", microgridMrid, AutoBalanceCycle)

	// 立即执行一次
	s.executeBalanceCycleWithGuard(microgridMrid)

	for {
		select {
		case <-ctx.Done():
			log.Infof("微网%s的并网SOC维护服务已完全停止(goroutine退出)", microgridMrid)
			return
		case <-ticker.C:
			s.executeBalanceCycleWithGuard(microgridMrid)
		}
	}
}

// executeGridSOCMaintenance 并网SOC维护执行逻辑
// 逐台设备独立判断SOC：
//
//	SOC < 50%  → 该设备单独充电（功率 = 额定功率 × 0.9）
//	50% ≤ SOC < 90% → 不动作（不下发命令）
//	SOC ≥ 90%  → 该设备单独停止（Free）
func (s *autoBalanceService) executeGridSOCMaintenance(microgridMrid string) {
	log.Infof("微网%s的并网SOC维护正在执行...", microgridMrid)

	// 自检：并网遥信状态检查。并网SOC维护只在并网状态下运行，若实际已离网则停止
	connected, reliable := s.checkGridConnection(microgridMrid)
	if !reliable {
		s.gridYxMutex.Lock()
		s.gridYxLostCount[microgridMrid]++
		cnt := s.gridYxLostCount[microgridMrid]
		s.gridYxMutex.Unlock()
		log.Errorf("微网%s并网开关遥信不可用(连续%d次),并网SOC维护本轮不执行", microgridMrid, cnt)
		if cnt >= GridYxLostStopThreshold {
			s.StopGridSOCMaintenance(microgridMrid)
		}
		return
	}
	s.gridYxMutex.Lock()
	delete(s.gridYxLostCount, microgridMrid)
	s.gridYxMutex.Unlock()
	if !connected {
		log.Warnf("微网%s检测到已离网,并网SOC维护停止", microgridMrid)
		s.StopGridSOCMaintenance(microgridMrid)
		return
	}

	history := &tautobalancehistory.TAutoBalanceHistory{
		Mrid:          utils.GenerateSnowflakeIDStr(),
		MicrogridMrid: microgridMrid,
		CycleTime:     time.Now().Format("2006-01-02 15:04:05"),
	}

	// 1. 获取所有储能设备
	storages, err := s.getStorageEquipments(microgridMrid)
	if err != nil {
		log.Errorf("微网%s的并网SOC维护获取储能设备列表失败: %v", microgridMrid, err)
		history.PreviousState = s.setStateWithPrevious(microgridMrid, Fault)
		history.TargetState = string(Fault)
		history.Remark = fmt.Sprintf("获取储能设备失败: %v", err)
		s.saveHistory(history)
		return
	}
	if len(storages) == 0 {
		log.Warnf("微网%s的并网SOC维护未找到储能设备", microgridMrid)
		history.PreviousState = s.setStateWithPrevious(microgridMrid, Free)
		history.TargetState = string(Free)
		history.Remark = "未找到储能设备"
		s.saveHistory(history)
		return
	}
	// 计算储能总额定容量
	var totalRatedCapacity float64
	for _, st := range storages {
		if st != nil {
			totalRatedCapacity += s.parseRatedCapacity(st)
		}
	}
	history.TotalRatedCapacity = totalRatedCapacity
	history.TotalStorageCount = len(storages)

	// 2. 过滤出健康的储能设备
	healthyStorages := s.filterHealthyStorages(storages)
	if len(healthyStorages) == 0 {
		log.Warnf("微网%s的并网SOC维护未找到健康的储能设备", microgridMrid)
		history.PreviousState = s.setStateWithPrevious(microgridMrid, Fault)
		history.TargetState = string(Fault)
		history.Remark = "未找到健康的储能设备"
		s.saveHistory(history)
		return
	}
	history.HealthyStorageCount = len(healthyStorages)
	history.AvgSoc = s.calculateAverageSOC(healthyStorages)

	// 3. 逐台设备独立判断SOC并下发控制
	type socAction struct {
		Mrid        string  `json:"mrid"`
		SOC         float64 `json:"soc"`
		Action      string  `json:"action"`
		TargetPower float64 `json:"targetPower,omitempty"`
		Error       string  `json:"error,omitempty"`
	}
	var actions []socAction
	var totalControlPower float64
	var commandIssued bool

	for _, storage := range healthyStorages {
		if storage == nil {
			continue
		}
		soc := s.getStorageSOC(storage)
		if soc < 0 {
			actions = append(actions, socAction{Mrid: storage.Mrid, SOC: -1, Action: "skipped", Error: "SOC读取失败"})
			continue
		}

		ratedPower := s.parseRatedPower(storage)
		if ratedPower <= 0 {
			actions = append(actions, socAction{Mrid: storage.Mrid, SOC: soc, Action: "skipped", Error: "额定功率无效"})
			continue
		}

		currentPower := s.getStoragePower(storage)

		if soc < MinSOCThreshold {
			controlPower := -ratedPower * StorageKeepPowerRatio
			// 若已处于充电状态，跳过重复下发
			if currentPower < 0 {
				log.Debugf("并网SOC维护:储能设备%s已在充电中(currentPower=%.2f),跳过重复下发", storage.Mrid, currentPower)
				actions = append(actions, socAction{Mrid: storage.Mrid, SOC: soc, Action: "charging", TargetPower: controlPower})
				totalControlPower += controlPower
				continue
			}
			if err := s.sendStorageControlCommand(storage, controlPower, Charging); err != nil {
				log.Errorf("并网SOC维护:储能设备%s充电命令下发失败: %v", storage.Mrid, err)
				actions = append(actions, socAction{Mrid: storage.Mrid, SOC: soc, Action: "failed", TargetPower: controlPower, Error: err.Error()})
			} else {
				log.Infof("并网SOC维护:储能设备%s SOC=%.2f%% < %.0f%%，开始充电 %.2f kW",
					storage.Mrid, soc, MinSOCThreshold, controlPower)
				actions = append(actions, socAction{Mrid: storage.Mrid, SOC: soc, Action: "charging", TargetPower: controlPower})
				totalControlPower += controlPower
				commandIssued = true
			}
		} else if soc >= MaxSOCThreshold {
			// 若已接近停止，跳过重复下发
			if currentPower > -PowerDeadband && currentPower < PowerDeadband {
				log.Debugf("并网SOC维护:储能设备%s已接近停止(currentPower=%.2f),跳过重复下发", storage.Mrid, currentPower)
				actions = append(actions, socAction{Mrid: storage.Mrid, SOC: soc, Action: "stop"})
				continue
			}
			if err := s.sendStorageControlCommand(storage, 0, Free); err != nil {
				log.Errorf("并网SOC维护:储能设备%s停止命令下发失败: %v", storage.Mrid, err)
				actions = append(actions, socAction{Mrid: storage.Mrid, SOC: soc, Action: "failed", Error: err.Error()})
			} else {
				log.Infof("并网SOC维护:储能设备%s SOC=%.2f%% >= %.0f%%，停止充电",
					storage.Mrid, soc, MaxSOCThreshold)
				actions = append(actions, socAction{Mrid: storage.Mrid, SOC: soc, Action: "stop"})
				commandIssued = true
			}
		} else {
			actions = append(actions, socAction{Mrid: storage.Mrid, SOC: soc, Action: "idle"})
		}
	}

	history.PreviousState = s.setStateWithPrevious(microgridMrid, GridSOCMaintenance)
	history.TargetState = string(GridSOCMaintenance)
	history.TotalControlPower = totalControlPower
	history.CommandIssued = commandIssued
	if resultJSON, err := json.Marshal(actions); err == nil {
		history.CommandResult = string(resultJSON)
	}
	history.Remark = fmt.Sprintf("并网SOC维护: %d台设备参与,总充电功率=%.2f kW", len(actions), totalControlPower)
	s.saveHistory(history)

	log.Infof("微网%s的并网SOC维护执行完成", microgridMrid)
}

// getEquipmentPower 获取单个设备的实时功率
func (s *autoBalanceService) getEquipmentPower(equipment *tbaseequipment.TBaseEquipment, ycField string) float64 {
	if equipment == nil {
		log.Warnf("获取设备功率失败: 设备指针为nil, 属性=%s", ycField)
		return 0
	}
	key := fmt.Sprintf("%s%s:%s", common_config.T_DT_YC, equipment.Mrid, ycField)
	data, err := utils.HPipGetData2Map(s.getContext(), s.redisCli.Client, []string{key})
	if err != nil {
		log.Warnf("获取设备功率失败: 设备=%s, 属性=%s, Redis查询出错: %v", equipment.Mrid, ycField, err)
		return 0
	}
	if data == nil {
		log.Warnf("获取设备功率失败: 设备=%s, 属性=%s, Redis返回数据为nil", equipment.Mrid, ycField)
		return 0
	}
	d, ok := data[key]
	if !ok || d == nil {
		log.Warnf("获取设备功率失败: 设备=%s, 属性=%s, 未找到key=%s的遥测数据", equipment.Mrid, ycField, key)
		return 0
	}
	quality, ok := d["quality"]
	if !ok {
		log.Warnf("获取设备功率失败: 设备=%s, 属性=%s, 遥测数据缺少quality字段", equipment.Mrid, ycField)
		return 0
	}
	if cast.ToInt(quality) != 1 {
		log.Warnf("获取设备功率失败: 设备=%s, 属性=%s, 数据质量无效, quality=%s", equipment.Mrid, ycField, quality)
		return 0
	}
	val, ok := d["value"]
	if !ok {
		log.Warnf("获取设备功率失败: 设备=%s, 属性=%s, 遥测数据缺少value字段", equipment.Mrid, ycField)
		return 0
	}
	return cast.ToFloat64(val)
}

// getPVPower 获取光伏设备功率（类型安全包装，避免与配变功率常量混淆）
func (s *autoBalanceService) getPVPower(equipment *tbaseequipment.TBaseEquipment) float64 {
	return s.getEquipmentPower(equipment, PVPowerYC)
}

// getTransformerPower 获取配变设备功率（类型安全包装，避免与光伏功率常量混淆）
func (s *autoBalanceService) getTransformerPower(equipment *tbaseequipment.TBaseEquipment) float64 {
	return s.getEquipmentPower(equipment, TransformerPowerYC)
}

// getStoragePower 获取储能设备功率（类型安全包装）
func (s *autoBalanceService) getStoragePower(equipment *tbaseequipment.TBaseEquipment) float64 {
	return s.getEquipmentPower(equipment, StoragePowerYC)
}

// getChargingPower 获取充电枪设备功率（类型安全包装）
func (s *autoBalanceService) getChargingPower(equipment *tbaseequipment.TBaseEquipment) float64 {
	return s.getEquipmentPower(equipment, ChargeGunPowerYC)
}

// calculateBalancePower 计算自平衡调控功率
func (s *autoBalanceService) calculateBalancePower(microgridMrid string, storages []*tbaseequipment.TBaseEquipment) float64 {
	// Pt: 整个微网所有配变的总交换功率
	pt := s.calculateTotalTransformerPower(microgridMrid)

	// Ps: 所有储能设备的总出力
	ps := s.calculateTotalStoragePower(storages)

	// TotalPower = Pt + Ps
	totalPower := pt + ps
	log.Infof("微网%s自平衡功率计算: Pt=%.2f, Ps=%.2f, TotalPower=%.2f",
		microgridMrid, pt, ps, totalPower)
	return totalPower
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
	for _, pv := range pvs {
		if pv == nil {
			continue
		}
		power := s.getPVPower(pv)
		total += power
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
	for _, t := range transformers {
		if t == nil {
			continue
		}
		power := s.getTransformerPower(t)
		total += power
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
	for _, c := range chargers {
		if c == nil {
			continue
		}
		power := s.getChargingPower(c)
		total += power
	}
	return total
}

// calculateTotalStoragePower 计算指定微网所有储能设备的总出力(kW)
// 正值表示放电，负值表示充电
func (s *autoBalanceService) calculateTotalStoragePower(storages []*tbaseequipment.TBaseEquipment) float64 {
	totalPower := 0.0
	for _, storage := range storages {
		power := s.getStoragePower(storage)
		totalPower += power
	}
	return totalPower
}

// calculateStorageRemainingEnergy 计算储能剩余电量(kWh)
// 公式：剩余电量 = SOC(%) * 额定容量
func (s *autoBalanceService) calculateStorageRemainingEnergy(storages []*tbaseequipment.TBaseEquipment) float64 {
	totalRemaining := 0.0
	for _, storage := range storages {
		soc := s.getStorageSOC(storage)
		if soc < 0 {
			continue
		}
		capacity := s.parseRatedCapacity(storage)
		if capacity <= 0 {
			continue
		}
		// SOC是百分比，转换为小数后乘以额定容量
		remaining := soc / 100.0 * capacity
		totalRemaining += remaining
	}
	return totalRemaining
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

	// 4. 计算储能剩余电量
	storageRemaining := s.calculateStorageRemainingEnergy(storages)

	// 5. 计算储能平均SOC
	avgSOC := s.calculateAverageSOC(storages)

	// 6. 获取储能实时状态：充电/放电/故障/空闲
	state := string(Free)
	for _, storage := range storages {
		if storage != nil && s.isStorageFault(storage) {
			state = string(Fault)
			break
		}
	}
	if state != string(Fault) {
		if storagePower > 0 {
			state = string(Discharging)
		} else if storagePower < 0 {
			state = string(Charging)
		} else {
			state = string(Free)
		}
	}

	// 7. 检查服务是否运行
	isRunning := s.isRunning(microgridMrid)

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
	}, nil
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

	// 4. 转换为 VO
	vos := make([]auto_balance.AutoBalanceHistoryVO, 0, len(records))
	for _, record := range records {
		vo := auto_balance.AutoBalanceHistoryVO{
			Mrid:                record.Mrid,
			MicrogridMrid:       record.MicrogridMrid,
			CycleTime:           record.CycleTime,
			TotalLoadPower:      record.TotalLoadPower,
			TotalPvPower:        record.TotalPvPower,
			PowerDiff:           record.PowerDiff,
			TargetState:         record.TargetState,
			PreviousState:       record.PreviousState,
			AvgSoc:              record.AvgSoc,
			TotalRatedCapacity:  record.TotalRatedCapacity,
			TotalControlPower:   record.TotalControlPower,
			HealthyStorageCount: record.HealthyStorageCount,
			TotalStorageCount:   record.TotalStorageCount,
			CommandIssued:       record.CommandIssued,
			CommandResult:       record.CommandResult,
			Remark:              record.Remark,
		}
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

	// 2. 逐台读取实时状态
	items := make([]auto_balance.StorageItemVO, 0, len(storages))
	for _, storage := range storages {
		if storage == nil {
			continue
		}

		soc := s.getStorageSOC(storage)
		power := s.getStoragePower(storage)

		var state string
		switch {
		case power > 0:
			state = "discharging"
		case power < 0:
			state = "charging"
		default:
			state = "idle"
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
		MicrogridMrid: microgridMrid,
		Storages:      items,
	}, nil
}

// pvParamItem 单台光伏的设点参数项
type pvParamItem struct {
	MRID       string // 完整 MRID（含参数名后缀）
	paramValue any    // 参数值
}

// sendPVParamBatch 批量下发多台光伏的设点命令（单请求含多个点）
// 将所有设点项组装到一个 SetpointReqInfo 中一次下发，降低采集服务与 Redis 压力，
// 与黑启动批量遥控保持一致的"单请求批量"模型。
// 返回逐点结果：key 为完整 MRID，value 为是否成功。
func (s *autoBalanceService) sendPVParamBatch(items []pvParamItem) map[string]bool {
	result := make(map[string]bool, len(items))
	if len(items) == 0 {
		return result
	}

	data := make([]model.SetpointReqData, 0, len(items))
	for _, it := range items {
		if it.MRID == "" {
			continue
		}
		data = append(data, model.SetpointReqData{
			BaseData: model.BaseData{
				MRID: it.MRID,
				Type: 0,
			},
			DecValue: cast.ToFloat64(it.paramValue),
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
		log.Errorf("设点命令批量下发失败: %v", err)
		// 全部标记失败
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

// sendPVYkBatch 批量下发多台光伏的遥控命令（单请求含多个点）
// 将所有遥控项组装到一个 CtrlReqInfo 中一次下发，降低采集服务与 Redis 压力。
// 返回逐点结果：key 为完整 MRID，value 为是否成功（与 sendPVParamBatch 完全一致）。
// 注意：底层使用 SendYkCmdSynDetail 而非 SendYkCmdSyn，后者在成功时会丢弃逐点结果。
func (s *autoBalanceService) sendPVYkBatch(items []pvParamItem) map[string]bool {
	result := make(map[string]bool, len(items))
	if len(items) == 0 {
		return result
	}
	data := make([]model.CtrlReqData, 0, len(items))
	for _, it := range items {
		if it.MRID == "" {
			continue
		}
		data = append(data, model.CtrlReqData{
			MRID:  it.MRID,
			Value: cast.ToFloat64(it.paramValue),
			Type:  3, // Directctrl: 直接控制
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
		log.Errorf("遥控命令批量下发失败: %v", err)
		// 全部标记失败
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

// markPVLimited 标记某台光伏为"已限功率"状态（更新内存映射 + 异步持久化 Redis）
func (s *autoBalanceService) markPVLimited(microgridMrid, pvMrid string) {
	s.pvLimMutex.Lock()
	if s.pvLimitedDevices[microgridMrid] == nil {
		s.pvLimitedDevices[microgridMrid] = make(map[string]bool)
	}
	s.pvLimitedDevices[microgridMrid][pvMrid] = true
	s.pvLimMutex.Unlock()
	// 异步写入 Redis 持久化（避免阻塞持锁路径）
	go s.savePVLimitedDeviceToRedis(microgridMrid, pvMrid)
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
	// 异步写入 Redis 持久化（避免阻塞持锁路径）
	go s.savePVSwitchEnabledToRedis(microgridMrid, pvMrid)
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
	// 异步删除 Redis 记录（避免阻塞持锁路径）
	go s.removePVSwitchEnabledFromRedis(microgridMrid, pvMrid)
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

// limitPVPowerForBalanceCycle 对微网下全部光伏下发限功率50%
// 逐台跟踪成功状态：已成功的跳过，失败的重试
// pvCmdMutex 保证与 cancelAllPVLimPower 命令时序互斥，消除并发命令交错竞态
func (s *autoBalanceService) limitPVPowerForBalanceCycle(microgridMrid string) {
	pvs, err := s.getPVEquipments(microgridMrid)
	if err != nil {
		log.Errorf("微网%s获取光伏设备列表失败: %v", microgridMrid, err)
		return
	}

	if len(pvs) == 0 {
		log.Debugf("微网%s无光伏设备，跳过限功率", microgridMrid)
		return
	}
	log.Infof("微网%s光伏限功率开始，共%d台光伏", microgridMrid, len(pvs))
	// 命令时序锁：保证与 cancelAllPVLimPower 互斥，消除并发命令交错竞态
	s.pvCmdMutex.Lock()
	defer s.pvCmdMutex.Unlock()

	// 快速初始化内存映射（短时持锁写）
	s.pvLimMutex.Lock()
	if s.pvLimitedDevices[microgridMrid] == nil {
		s.pvLimitedDevices[microgridMrid] = make(map[string]bool)
	}
	if s.pvSwitchEnabledDevices[microgridMrid] == nil {
		s.pvSwitchEnabledDevices[microgridMrid] = make(map[string]bool)
	}
	s.pvLimMutex.Unlock()

	// 限功率分两步执行，按"两步进度"把光伏分为三类，实现"成功的下轮跳过、失败的下轮重试"：
	//   needSwitch    - 第一步未完成（开关未启用），本轮需先下发开关启用
	//   needPowerOnly - 第一步已完成（上轮遗留或本轮刚成功），本轮只需补发第二步功率限制值
	//   skipCount     - 两步均已完成，本轮直接跳过，不再重复下发
	var needSwitch, needPowerOnly []*tbaseequipment.TBaseEquipment
	var skipCount int
	var reconfirmCount int
	for _, pv := range pvs {
		if pv == nil {
			continue
		}
		s.pvLimMutex.RLock()
		needReconfirm := s.pvReConfirmDevices[microgridMrid][pv.Mrid]
		alreadyLimited := s.pvLimitedDevices[microgridMrid][pv.Mrid]
		switchEnabled := s.pvSwitchEnabledDevices[microgridMrid][pv.Mrid]
		s.pvLimMutex.RUnlock()
		switch {
		case needReconfirm:
			// 重启恢复出来的待确认设备：不信任旧记录，强制从第一步重发，
			// 以设备实际状态为准重新对齐（限功率命令幂等，重复下发无副作用）
			reconfirmCount++
			needSwitch = append(needSwitch, pv)
		case alreadyLimited:
			// 两步都已完成，下一轮无需重复下发
			skipCount++
		case switchEnabled:
			// 第一步已成功并已记录，下一轮跳过第一步，只补发功率限制值
			needPowerOnly = append(needPowerOnly, pv)
		default:
			// 开关尚未启用，需从第一步开始
			needSwitch = append(needSwitch, pv)
		}
	}

	successCount, failCount := 0, 0

	// 第一步：批量下发限功率开关启用（仅针对开关尚未启用的台，已启用的台不再重复下发）
	// 遥控点与设点点均返回逐点结果，两者逻辑统一：只有成功的台才允许进入第二步
	if len(needSwitch) > 0 {
		switchItems := make([]pvParamItem, 0, len(needSwitch))
		for _, pv := range needSwitch {
			switchItems = append(switchItems, pvParamItem{
				MRID:       pv.Mrid + ":" + PVLimSwitchCtl,
				paramValue: PVLimEnabledValue,
			})
		}
		var switchResults map[string]bool
		if s.pvLimSwitchIsYK {
			switchResults = s.sendPVYkBatch(switchItems)
		} else {
			switchResults = s.sendPVParamBatch(switchItems)
		}
		for _, pv := range needSwitch {
			if switchResults[pv.Mrid+":"+PVLimSwitchCtl] {
				// 记录第一步成功：下一轮跳过开关下发
				s.markPVSwitchEnabled(microgridMrid, pv.Mrid)
				needPowerOnly = append(needPowerOnly, pv)
			} else {
				// 第一步失败：不记录，且不允许下发功率值（开关未开时功率值无效）
				log.Errorf("微网%s光伏%s限功率开关启用失败，本轮不下发功率限制值", microgridMrid, pv.Mrid)
				failCount++
			}
		}
	}

	// 第二步：仅对"开关已启用"的台批量下发功率限制值 P_LimVal=50
	if len(needPowerOnly) > 0 {
		// 等待1秒，确保开关生效后再下发功率值
		time.Sleep(1 * time.Second)

		powerItems := make([]pvParamItem, 0, len(needPowerOnly))
		for _, pv := range needPowerOnly {
			powerItems = append(powerItems, pvParamItem{
				MRID:       pv.Mrid + ":" + PVLimPowerValue,
				paramValue: PVLimPercentage,
			})
		}
		powerResults := s.sendPVParamBatch(powerItems)
		for _, pv := range needPowerOnly {
			if powerResults[pv.Mrid+":"+PVLimPowerValue] {
				// 两步均成功：标记为已限功率（下轮直接跳过），并清除第一步中间态
				s.markPVLimited(microgridMrid, pv.Mrid)
				s.unmarkPVSwitchEnabled(microgridMrid, pv.Mrid)
				successCount++
			} else {
				// 第二步失败：保留第一步中间态，下一轮跳过开关直接补发功率值
				log.Errorf("微网%s光伏%s功率限制值下发失败，保留开关启用状态待下轮补发", microgridMrid, pv.Mrid)
				failCount++
			}
		}
	}

	// 清理本微网的"待确认"标记：本轮已对恢复出来的设备强制重发，
	// 真实状态已由 markPVLimited/markPVSwitchEnabled 或失败重试逻辑接管，无需再强制重发
	s.pvLimMutex.Lock()
	delete(s.pvReConfirmDevices, microgridMrid)
	s.pvLimMutex.Unlock()

	log.Infof("微网%s光伏限功率结果: 成功%d台, 失败%d台, 跳过%d台, 仅发功率%d台, 需开开关%d台, 待确认重发%d台, 总计%d台",
		microgridMrid, successCount, failCount, skipCount, len(needPowerOnly), len(needSwitch), reconfirmCount, len(pvs))
}

// cancelAllPVLimPower 取消微网下全部光伏的限功率
// pvCmdMutex 保证与 limitPVPowerForBalanceCycle 命令时序互斥，确保命令时序确定
func (s *autoBalanceService) cancelAllPVLimPower(microgridMrid string) {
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
	// 命令时序锁：保证与 limitPVPowerForBalanceCycle 互斥
	s.pvCmdMutex.Lock()
	defer s.pvCmdMutex.Unlock()

	// 过滤出有效光伏
	var todo []*tbaseequipment.TBaseEquipment
	for _, pv := range pvs {
		if pv != nil {
			todo = append(todo, pv)
		}
	}

	if len(todo) > 0 {
		if s.pvLimSwitchIsYK {
			// 遥控点：批量下发（单请求含多个点），返回逐点结果，与设点点逻辑统一
			// 第一步：批量下发限功率开关分闸
			switchItems := make([]pvParamItem, 0, len(todo))
			for _, pv := range todo {
				switchItems = append(switchItems, pvParamItem{
					MRID:       pv.Mrid + ":" + PVLimSwitchCtl,
					paramValue: 0,
				})
			}
			switchResults := s.sendPVYkBatch(switchItems)

			// 第二步：仅对第一步成功的台下发功率恢复值
			var powerTodo []*tbaseequipment.TBaseEquipment
			for _, pv := range todo {
				if switchResults[pv.Mrid+":"+PVLimSwitchCtl] {
					powerTodo = append(powerTodo, pv)
				} else {
					log.Errorf("微网%s光伏%s取消限功率失败: 限功率开关分闸失败", microgridMrid, pv.Mrid)
				}
			}
			if len(powerTodo) > 0 {
				// 等待1秒，确保开关生效后再下发功率值
				time.Sleep(1 * time.Second)

				powerItems := make([]pvParamItem, 0, len(powerTodo))
				for _, pv := range powerTodo {
					powerItems = append(powerItems, pvParamItem{
						MRID:       pv.Mrid + ":" + PVLimPowerValue,
						paramValue: PVLimRestoreValue,
					})
				}
				powerResults := s.sendPVParamBatch(powerItems)
				for _, pv := range powerTodo {
					powerMrid := pv.Mrid + ":" + PVLimPowerValue
					if powerResults[powerMrid] {
						log.Infof("微网%s光伏%s取消限功率成功", microgridMrid, pv.Mrid)
					} else {
						log.Errorf("微网%s光伏%s取消限功率失败: 功率恢复值下发失败", microgridMrid, pv.Mrid)
					}
				}
			}
		} else {
			// 设点点：批量下发（单请求含多个点），逐点统计成功/失败
			// 第一步：批量下发限功率开关保持启用 SE_LimCtl=1
			switchItems := make([]pvParamItem, 0, len(todo))
			for _, pv := range todo {
				switchItems = append(switchItems, pvParamItem{
					MRID:       pv.Mrid + ":" + PVLimSwitchCtl,
					paramValue: PVLimEnabledValue,
				})
			}
			switchResults := s.sendPVParamBatch(switchItems)

			// 等待1秒，确保开关生效后再下发功率值
			time.Sleep(1 * time.Second)

			// 第二步：仅对第一步成功的台下发功率恢复值 P_LimVal=100
			powerItems := make([]pvParamItem, 0, len(todo))
			for _, pv := range todo {
				switchMrid := pv.Mrid + ":" + PVLimSwitchCtl
				if switchResults[switchMrid] {
					powerItems = append(powerItems, pvParamItem{
						MRID:       pv.Mrid + ":" + PVLimPowerValue,
						paramValue: PVLimRestoreValue,
					})
				}
			}
			powerResults := s.sendPVParamBatch(powerItems)

			// 逐台记录取消限功率结果
			for _, pv := range todo {
				switchMrid := pv.Mrid + ":" + PVLimSwitchCtl
				powerMrid := pv.Mrid + ":" + PVLimPowerValue
				if switchResults[switchMrid] && powerResults[powerMrid] {
					log.Infof("微网%s光伏%s取消限功率成功", microgridMrid, pv.Mrid)
				} else {
					log.Errorf("微网%s光伏%s取消限功率失败: 开关=%v, 功率恢复值=%v",
						microgridMrid, pv.Mrid, switchResults[switchMrid], powerResults[powerMrid])
				}
			}
		}
	}

	// 统一清除该微网的所有限功率记录（短时持锁写），含第一步中间态
	s.pvLimMutex.Lock()
	delete(s.pvLimitedDevices, microgridMrid)
	delete(s.pvSwitchEnabledDevices, microgridMrid)
	s.pvLimMutex.Unlock()

	// 异步清理 Redis 中的限功率记录（避免阻塞持锁路径）
	go s.clearPVLimitedDevicesFromRedis(microgridMrid)
	go s.clearPVSwitchEnabledFromRedis(microgridMrid)

	log.Infof("微网%s取消光伏限功率完成，共%d台光伏", microgridMrid, len(pvs))
}

// restorePVLimitedDevices 从 Redis 恢复 pvLimitedDevices（服务启动时调用）
func (s *autoBalanceService) restorePVLimitedDevices() {
	ctx := s.getContext()
	keys, err := s.redisCli.Client.Keys(ctx, PVLimitedHashKeyPrefix+"*").Result()
	if err != nil {
		log.Errorf("自平衡服务扫描光伏限功率Redis记录失败: %v", err)
		return
	}
	if len(keys) > 0 {
		log.Warnf("自平衡服务检测到上次运行残留的光伏限功率记录共%d条，进程可能异常重启，之前的自平衡任务已丢失", len(keys))
	}
	for _, key := range keys {
		microgridMrid := strings.TrimPrefix(key, PVLimitedHashKeyPrefix)
		data, err := s.redisCli.Client.HGetAll(ctx, key).Result()
		if err != nil {
			log.Errorf("自平衡服务读取光伏限功率Redis记录失败: key=%s, err=%v", key, err)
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
		log.Warnf("自平衡服务从Redis恢复微网%s的光伏限功率记录%d台(标记为待确认,下轮强制重发对齐)", microgridMrid, len(data))
	}
}

// restorePVSwitchEnabledDevices 从 Redis 恢复"第一步开关已启用"中间态（服务启动时调用）
// 恢复后这类设备在下一轮调控中只补发第二步功率限制值，不再重复下发开关命令
func (s *autoBalanceService) restorePVSwitchEnabledDevices() {
	ctx := s.getContext()
	keys, err := s.redisCli.Client.Keys(ctx, PVSwitchEnabledHashKeyPrefix+"*").Result()
	if err != nil {
		log.Errorf("自平衡服务扫描光伏开关启用Redis记录失败: %v", err)
		return
	}
	if len(keys) > 0 {
		log.Warnf("自平衡服务检测到上次运行残留的光伏开关启用记录共%d条，进程可能异常重启，重启后仅补发功率限制值", len(keys))
	}
	for _, key := range keys {
		microgridMrid := strings.TrimPrefix(key, PVSwitchEnabledHashKeyPrefix)
		data, err := s.redisCli.Client.HGetAll(ctx, key).Result()
		if err != nil {
			log.Errorf("自平衡服务读取光伏开关启用Redis记录失败: key=%s, err=%v", key, err)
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
		log.Warnf("自平衡服务从Redis恢复微网%s的光伏开关启用记录%d台(标记为待确认,下轮强制重发对齐)", microgridMrid, len(data))
	}
}

// savePVLimitedDeviceToRedis 异步将单台光伏限功率记录写入 Redis
func (s *autoBalanceService) savePVLimitedDeviceToRedis(microgridMrid, pvMrid string) {
	key := PVLimitedHashKeyPrefix + microgridMrid
	if err := s.redisCli.Client.HSet(s.getContext(), key, pvMrid, "1").Err(); err != nil {
		log.Errorf("自平衡服务保存光伏限功率记录到Redis失败: key=%s, field=%s, err=%v", key, pvMrid, err)
	}
}

// removePVLimitedDeviceFromRedis 异步从 Redis 删除单台光伏限功率记录
func (s *autoBalanceService) removePVLimitedDeviceFromRedis(microgridMrid, pvMrid string) {
	key := PVLimitedHashKeyPrefix + microgridMrid
	if err := s.redisCli.Client.HDel(s.getContext(), key, pvMrid).Err(); err != nil {
		log.Errorf("自平衡服务删除光伏限功率Redis记录失败: key=%s, field=%s, err=%v", key, pvMrid, err)
	}
}

// clearPVLimitedDevicesFromRedis 异步从 Redis 删除整个微网的光伏限功率记录
func (s *autoBalanceService) clearPVLimitedDevicesFromRedis(microgridMrid string) {
	key := PVLimitedHashKeyPrefix + microgridMrid
	if err := s.redisCli.Client.Del(s.getContext(), key).Err(); err != nil {
		log.Errorf("自平衡服务清理光伏限功率Redis记录失败: key=%s, err=%v", key, err)
	}
}

// savePVSwitchEnabledToRedis 异步将单台光伏"开关已启用"中间态写入 Redis
func (s *autoBalanceService) savePVSwitchEnabledToRedis(microgridMrid, pvMrid string) {
	key := PVSwitchEnabledHashKeyPrefix + microgridMrid
	if err := s.redisCli.Client.HSet(s.getContext(), key, pvMrid, "1").Err(); err != nil {
		log.Errorf("自平衡服务保存光伏开关启用记录到Redis失败: key=%s, field=%s, err=%v", key, pvMrid, err)
	}
}

// removePVSwitchEnabledFromRedis 异步从 Redis 删除单台光伏"开关已启用"记录
func (s *autoBalanceService) removePVSwitchEnabledFromRedis(microgridMrid, pvMrid string) {
	key := PVSwitchEnabledHashKeyPrefix + microgridMrid
	if err := s.redisCli.Client.HDel(s.getContext(), key, pvMrid).Err(); err != nil {
		log.Errorf("自平衡服务删除光伏开关启用Redis记录失败: key=%s, field=%s, err=%v", key, pvMrid, err)
	}
}

// clearPVSwitchEnabledFromRedis 异步从 Redis 删除整个微网的"开关已启用"记录
func (s *autoBalanceService) clearPVSwitchEnabledFromRedis(microgridMrid string) {
	key := PVSwitchEnabledHashKeyPrefix + microgridMrid
	if err := s.redisCli.Client.Del(s.getContext(), key).Err(); err != nil {
		log.Errorf("自平衡服务清理光伏开关启用Redis记录失败: key=%s, err=%v", key, err)
	}
}
