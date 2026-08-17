package service

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/api/auto_balance"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/enums/equipment_type_enum"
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
)

// 储能自平衡状态枚举
type AutoBalanceState string

const (
	Free        AutoBalanceState = "free"        // 空闲
	Discharging AutoBalanceState = "discharging" // 放电
	Charging    AutoBalanceState = "charging"    // 充电
	Fault       AutoBalanceState = "fault"       // 故障
)

// 储能自平衡相关常量
const (
	// AutoBalanceCycle 自平衡调控周期（5分钟）
	AutoBalanceCycle = 5 * time.Minute

	// MinSOCThreshold SOC下限阈值（50%），防止过放
	MinSOCThreshold = 50.0

	// MaxSOCThreshold SOC上限阈值（90%），防止过充
	MaxSOCThreshold = 90.0

	// PowerDeadband 功率差值
	PowerDeadband = 0.0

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

	// LoadPowerYC 负荷功率遥测点号
	LoadPowerYC = "TotW"

	// StoragePowerCmd 储能充放电控制参数名
	StoragePowerCmd = "PhW_Set"
)

// ControlResult 控制命令结果
type ControlResult struct {
	Status       string  `json:"status"`
	CurrentPower float64 `json:"currentPower"`
	TargetPower  float64 `json:"targetPower"`
	DeltaPower   float64 `json:"deltaPower"`
	State        string  `json:"state,omitempty"`
	Reason       string  `json:"reason,omitempty"`
	Error        string  `json:"error,omitempty"`
	Success      bool    `json:"success"`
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
	// rootContext 保存根上下文用于传递给需要context的方法
	rootContext context.Context
	// executing 记录正在执行调控的微网,防止并发执行
	executing map[string]bool
	execMutex sync.Mutex
}

// newAutoBalanceService 创建自平衡服务实例
func newAutoBalanceService(srv srv_interface.Service) srv_interface.AutoBalanceService {
	redisCli, err := datasource.GetRedisManager().GetClient("DB0")
	if err != nil {
		log.Errorf("自平衡服务获取Redis客户端失败: %v", err)
	}
	return &autoBalanceService{
		srv:               srv,
		controllerService: controlService.GetControlService(),
		redisCli:          redisCli,
		cancelFuncs:       make(map[string]context.CancelFunc),
		states:            make(map[string]AutoBalanceState),
		executing:         make(map[string]bool),
	}
}

// Start 启动指定微网的自平衡服务
func (s *autoBalanceService) Start(ctx context.Context, microgridMrid string) error {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	// 保存根上下文
	if s.rootContext == nil {
		s.rootContext = ctx
	}

	// 检查该微网是否已在运行
	if _, exists := s.cancelFuncs[microgridMrid]; exists {
		log.Warnf("微网%s的自平衡服务已在运行中", microgridMrid)
		return nil
	}

	// 为该微网创建独立的context
	microCtx, cancel := context.WithCancel(ctx)
	s.cancelFuncs[microgridMrid] = cancel

	// 启动该微网的调控周期
	go s.runCycle(microCtx, microgridMrid)

	log.Infof("微网%s的自平衡服务已启动,调控周期: %v", microgridMrid, AutoBalanceCycle)
	return nil
}

// Stop 停止指定微网的自平衡服务
func (s *autoBalanceService) Stop(microgridMrid string) {
	s.mutex.Lock()
	defer s.mutex.Unlock()

	cancel, exists := s.cancelFuncs[microgridMrid]
	if !exists {
		log.Warnf("微网%s的自平衡服务未在运行", microgridMrid)
		return
	}

	// 取消该微网的调控周期
	cancel()
	delete(s.cancelFuncs, microgridMrid)

	log.Infof("微网%s的自平衡服务已停止", microgridMrid)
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

// TriggerCycle 手动触发一次调控周期
func (s *autoBalanceService) TriggerCycle(microgridMrid string) {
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
			log.Infof("微网%s的自平衡定时任务已通过上下文停止", microgridMrid)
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
		s.execMutex.Lock()
		delete(s.executing, microgridMrid)
		s.execMutex.Unlock()
	}()

	s.executeBalanceCycle(microgridMrid)
}

// executeBalanceCycle 自平衡调控主流程
func (s *autoBalanceService) executeBalanceCycle(microgridMrid string) {
	log.Infof("微网%s的储能自平衡服务正在执行调控周期(简化版本)...", microgridMrid)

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
		s.setStateWithPrevious(microgridMrid, Fault)
		history.TargetState = string(Fault)
		history.Remark = fmt.Sprintf("获取储能设备失败: %v", err)
		s.saveHistory(history)
		return
	}
	history.TotalStorageCount = len(storages)

	if len(storages) == 0 {
		log.Warnf("微网%s的储能自平衡服务未找到储能设备", microgridMrid)
		s.setStateWithPrevious(microgridMrid, Free)
		history.TargetState = string(Free)
		history.Remark = "未找到储能设备"
		s.saveHistory(history)
		return
	}

	// 2. 计算总负荷功率和光伏功率
	totalLoadPower, totalPVPower, err := s.calculateTotalPower(microgridMrid)
	if err != nil {
		log.Errorf("微网%s的储能自平衡服务计算总功率失败: %v", microgridMrid, err)
		s.setStateWithPrevious(microgridMrid, Fault)
		history.TargetState = string(Fault)
		history.Remark = fmt.Sprintf("计算总功率失败: %v", err)
		s.saveHistory(history)
		return
	}
	history.TotalLoadPower = totalLoadPower
	history.TotalPvPower = totalPVPower

	log.Infof("微网%s的储能自平衡服务 总负荷功率=%.2f kW, 总光伏功率=%.2f kW", microgridMrid, totalLoadPower, totalPVPower)

	// 3. 过滤出健康的储能设备(非故障状态)
	healthyStorages := s.filterHealthyStorages(storages)
	if len(healthyStorages) == 0 {
		log.Warnf("储能自平衡服务未找到健康的储能设备")
		s.setStateWithPrevious(microgridMrid, Fault)
		history.TargetState = string(Fault)
		history.Remark = "未找到健康的储能设备"
		s.saveHistory(history)
		return
	}
	history.HealthyStorageCount = len(healthyStorages)

	// 4. 计算储能总可用容量(用于功率分配)
	totalRatedCapacity, err := s.getTotalRatedCapacity(healthyStorages)
	if err != nil {
		log.Errorf("储能自平衡服务获取总额定容量失败: %v", err)
		s.setStateWithPrevious(microgridMrid, Fault)
		history.TargetState = string(Fault)
		history.Remark = fmt.Sprintf("获取总额定容量失败: %v", err)
		s.saveHistory(history)
		return
	}
	history.TotalRatedCapacity = totalRatedCapacity

	// 5. 计算平均SOC
	avgSOC := s.calculateAverageSOC(healthyStorages)
	history.AvgSoc = avgSOC

	// 6. 计算调控值
	powerDiff := totalLoadPower - totalPVPower // 负荷-光伏
	history.PowerDiff = powerDiff

	// 7. 状态判断
	var targetState AutoBalanceState
	var controlPower float64
	if powerDiff > PowerDeadband && avgSOC > MinSOCThreshold {
		// 负荷明显大于光伏,且SOC充足 → 放电
		targetState = Discharging
		controlPower = powerDiff
		log.Infof("微网%s的储能自平衡 放电模式: 功率差值=%.2f kW, 平均SOC=%.2f%%", microgridMrid, powerDiff, avgSOC)
	} else if powerDiff < -PowerDeadband && avgSOC < MaxSOCThreshold {
		// 光伏明显大于负荷,且SOC未满 → 充电
		targetState = Charging
		controlPower = -powerDiff
		log.Infof("微网%s的储能自平衡 充电模式: 功率差值=%.2f kW, 平均SOC=%.2f%%", microgridMrid, powerDiff, avgSOC)
	} else {
		// 其他所有情况 → 空闲
		targetState = Free
		controlPower = 0
		log.Infof("微网%s的储能自平衡 空闲模式: 平均SOC=%.2f%%", microgridMrid, avgSOC)
	}
	// 更新状态(原子操作:记录旧状态并设置新状态)
	history.PreviousState = s.setStateWithPrevious(microgridMrid, targetState)
	history.TargetState = string(targetState)
	history.TotalControlPower = controlPower
	// 8. 下发控制命令
	commandResults := s.dispatchControlCommands(healthyStorages, totalRatedCapacity, controlPower, targetState)
	history.CommandIssued = true
	// 9. 记录控制结果
	if resultJSON, err := json.Marshal(commandResults); err == nil {
		history.CommandResult = string(resultJSON)
	}
	s.saveHistory(history)
	log.Infof("微网%s的储能自平衡服务调控周期执行完成,当前状态=%s", microgridMrid, targetState)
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

// calculateTotalPower 计算指定微网的总负荷功率和总光伏功率
func (s *autoBalanceService) calculateTotalPower(microgridMridMrid string) (totalLoad, totalPV float64, err error) {
	var loads []*tbaseequipment.TBaseEquipment
	loadType := equipment_type_enum.NORMAL_LOAD.GetEquipmentTypeLabel()
	err = s.srv.Store().GetGORMDB().
		Where("equipment_type = ?", loadType).
		Where("power_area_mrid = ?", microgridMridMrid).
		Find(&loads).Error
	if err != nil {
		return 0, 0, fmt.Errorf("query load equipments failed: %w", err)
	}

	var pvs []*tbaseequipment.TBaseEquipment
	pvType := equipment_type_enum.PHOTOVOLTAIC.GetEquipmentTypeLabel()
	err = s.srv.Store().GetGORMDB().
		Where("equipment_type = ?", pvType).
		Where("power_area_mrid = ?", microgridMridMrid).
		Find(&pvs).Error
	if err != nil {
		return 0, 0, fmt.Errorf("query PV equipments failed: %w", err)
	}

	// 批量获取遥测数据
	loadMrids := make([]string, 0, len(loads))
	for _, load := range loads {
		loadMrids = append(loadMrids, load.Mrid)
	}
	loadDataMap := s.getYCDataBatch(loadMrids, LoadPowerYC)
	for _, power := range loadDataMap {
		totalLoad += power
	}

	pvMrids := make([]string, 0, len(pvs))
	for _, pv := range pvs {
		pvMrids = append(pvMrids, pv.Mrid)
	}
	pvDataMap := s.getYCDataBatch(pvMrids, PVPowerYC)
	for _, power := range pvDataMap {
		totalPV += power
	}

	return totalLoad, totalPV, nil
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

	validDataCount := 0 // 有效数据点数量
	faultDataCount := 0 // 故障数据点数量

	for _, modTag := range errStopModTags {
		// 构建遥信Key: t_dt_yx:{mrid}:{tag}
		yxKey := fmt.Sprintf("%s%s:%s", common_config.T_DT_YX, storage.Mrid, modTag)

		// 从Redis读取遥信数据
		yxData, err := utils.HPipGetData2Map(s.getContext(), s.redisCli.Client, []string{yxKey})
		if err != nil || yxData == nil {
			log.Warnf("储能自平衡服务:读取储能设备%s的遥信%s失败: %v", storage.Mrid, modTag, err)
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

// getTotalRatedCapacity 获取储能总额定容量
func (s *autoBalanceService) getTotalRatedCapacity(storages []*tbaseequipment.TBaseEquipment) (float64, error) {
	total := 0.0

	for _, storage := range storages {
		capacity := s.parseRatedCapacity(storage)
		if capacity > 0 {
			total += capacity
		}
	}

	if total <= 0 {
		return 0, fmt.Errorf("total rated capacity is invalid: %.2f", total)
	}

	return total, nil
}

// parseRatedCapacity 从台账解析额定容量
func (s *autoBalanceService) parseRatedCapacity(storage *tbaseequipment.TBaseEquipment) float64 {
	if storage == nil {
		log.Warn("储能自平衡服务:储能设备指针为nil")
		return 0
	}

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
				return val
			}
		}
	}

	log.Warnf("储能自平衡服务:未在储能设备%s的台账中找到RatedCapacity字段", storage.Mrid)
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

	// 优先读取SOC点
	socKey := fmt.Sprintf("%s%s:%s", common_config.T_DT_YC, storage.Mrid, StorageSOCYC)
	socValue, err := utils.HPipGetData2Map(s.getContext(), s.redisCli.Client, []string{socKey})
	if err == nil && socValue != nil {
		// 检查通信质量(quality=1表示数据有效)
		if quality, ok := socValue["quality"]; ok {
			if cast.ToInt(quality) == 1 {
				// 数据有效，读取SOC值
				if val, ok := socValue["value"]; ok {
					soc := cast.ToFloat64(val)
					if soc > 0 {
						return soc
					}
				}
			} else {
				log.Debugf("储能自平衡服务:储能设备%s的SOC数据无效,quality=%s,尝试备用方案",
					storage.Mrid, quality)
			}
		}
	}

	// 备用：读取BMS1-BMS5取平均
	totalSOC := 0.0
	validCount := 0
	bmsTags := strings.Split(StorageSOCBMS, ",")
	for _, bmsTag := range bmsTags {
		bmsKey := fmt.Sprintf("%s%s:%s", common_config.T_DT_YC, storage.Mrid, bmsTag)
		bmsData, err := utils.HPipGetData2Map(s.getContext(), s.redisCli.Client, []string{bmsKey})
		if err == nil && bmsData != nil {
			// 检查通信质量(quality=1表示数据有效)
			if quality, ok := bmsData["quality"]; ok {
				if cast.ToInt(quality) != 1 {
					log.Debugf("储能自平衡服务:储能设备%s的BMS%s数据无效,quality=%s,跳过",
						storage.Mrid, bmsTag, quality)
					continue // 数据无效,跳过
				}
			} else {
				log.Warnf("储能自平衡服务:储能设备%s的BMS%s缺少quality字段,跳过",
					storage.Mrid, bmsTag)
				continue // 缺少quality字段,跳过
			}

			// 检查SOC值(仅当数据有效时)
			if val, ok := bmsData["value"]; ok {
				soc := cast.ToFloat64(val)
				if soc > 0 {
					totalSOC += soc
					validCount++
				}
			}
		}
	}

	if validCount > 0 {
		return totalSOC / float64(validCount)
	}

	return -1 // 表示获取失败
}

// dispatchControlCommands 下发控制命令到各个储能设备
func (s *autoBalanceService) dispatchControlCommands(
	storages []*tbaseequipment.TBaseEquipment,
	totalRatedCapacity float64,
	totalControlPower float64,
	state AutoBalanceState,
) map[string]ControlResult {
	commandResults := make(map[string]ControlResult)

	for _, storage := range storages {
		// 按额定容量比例分配调控功率
		ratedCapacity := s.parseRatedCapacity(storage)
		if ratedCapacity <= 0 {
			log.Warnf("储能自平衡服务 储能设备%s额定容量无效，跳过", storage.Mrid)
			commandResults[storage.Mrid] = ControlResult{
				Status:  "skipped",
				Reason:  "额定容量无效",
				Success: false,
			}
			continue
		}

		// 按比例分配调控功率
		ratio := ratedCapacity / totalRatedCapacity
		deltaPower := totalControlPower * ratio

		// 读取储能当前实际功率(TotW_SE)
		currentPower := s.getCurrentStoragePower(storage)

		// 目标功率 = 当前功率 + 调控功率
		targetPower := currentPower + deltaPower

		// 限制功率在设备额定范围内
		maxPower := ratedCapacity
		targetPower = math.Min(math.Abs(targetPower), maxPower)
		if totalControlPower < 0 {
			targetPower = -targetPower
		}

		// 下发控制命令
		err := s.sendStorageControlCommand(storage, targetPower, state)
		if err != nil {
			log.Errorf("储能自平衡服务向储能设备%s发送控制命令失败: %v", storage.Mrid, err)
			commandResults[storage.Mrid] = ControlResult{
				Status:       "failed",
				CurrentPower: currentPower,
				TargetPower:  targetPower,
				DeltaPower:   deltaPower,
				Error:        err.Error(),
				Success:      false,
			}
		} else {
			log.Infof("储能自平衡服务已向储能设备%s发送控制命令: 当前功率=%.2f kW, 调控功率=%.2f kW, 目标功率=%.2f kW, 状态=%s",
				storage.Mrid, currentPower, deltaPower, targetPower, state)
			commandResults[storage.Mrid] = ControlResult{
				Status:       "success",
				CurrentPower: currentPower,
				TargetPower:  targetPower,
				DeltaPower:   deltaPower,
				State:        string(state),
				Success:      true,
			}
		}
	}

	return commandResults
}

// sendStorageControlCommand 发送储能控制命令
func (s *autoBalanceService) sendStorageControlCommand(
	storage *tbaseequipment.TBaseEquipment,
	power float64,
	state AutoBalanceState,
) error {
	if storage == nil {
		return fmt.Errorf("储能设备指针为nil")
	}

	// 构建控制命令
	reqInfo := model.ReqInfo{}

	reqData := model.PWParamReqData{
		Type: 1, // 1=设置
	}
	reqData.DeviceId = storage.Mrid

	paras := make(map[string]string)

	switch state {
	case Discharging:
		// 放电控制
		paras[StoragePowerCmd] = fmt.Sprintf("%.2f", power)
	case Charging:
		// 充电控制
		paras[StoragePowerCmd] = fmt.Sprintf("%.2f", power)
	case Free:
		// 空闲：停止充放电
		paras[StoragePowerCmd] = "0"
	default:
		return fmt.Errorf("未知状态: %s", state)
	}

	reqData.Paras = paras

	req := model.PWParamReqInfo{
		ReqInfo: reqInfo,
		Data:    reqData,
	}

	// 通过控制器服务发送命令
	_, err := s.controllerService.SendPWParamCmd(req)
	if err != nil {
		return fmt.Errorf("发送控制（参数设置）命令失败: %w", err)
	}

	return nil
}

// stopAllStorages 停止所有储能设备的充放电
func (s *autoBalanceService) stopAllStorages(storages []*tbaseequipment.TBaseEquipment) {
	for _, storage := range storages {
		err := s.sendStorageControlCommand(storage, 0, Free)
		if err != nil {
			log.Errorf("储能自平衡服务停止储能设备%s失败: %v", storage.Mrid, err)
		}
	}
}

// getCurrentStoragePower 读取储能设备当前实际功率(TotW_SE)
func (s *autoBalanceService) getCurrentStoragePower(storage *tbaseequipment.TBaseEquipment) float64 {
	if storage == nil {
		log.Warn("储能自平衡服务:储能设备指针为nil,无法获取功率")
		return 0
	}

	ycKey := fmt.Sprintf("%s%s:%s", common_config.T_DT_YC, storage.Mrid, StoragePowerYC)

	ycData, err := utils.HPipGetData2Map(s.getContext(), s.redisCli.Client, []string{ycKey})
	if err != nil || ycData == nil {
		log.Warnf("储能自平衡服务 读取储能设备%s的当前功率%s失败: %v", storage.Mrid, StoragePowerYC, err)
		return 0
	}

	// 检查通信质量(quality=1表示数据有效)
	if quality, ok := ycData["quality"]; ok {
		if cast.ToInt(quality) != 1 {
			log.Warnf("储能自平衡服务 储能设备%s的当前功率数据无效,quality=%s,使用0", storage.Mrid, quality)
			return 0
		}
	} else {
		log.Warnf("储能自平衡服务 储能设备%s的当前功率缺少quality字段,使用0", storage.Mrid)
		return 0
	}

	// 读取功率值
	if val, ok := ycData["value"]; ok {
		power := cast.ToFloat64(val)
		log.Debugf("储能自平衡服务 储能设备%s的当前功率=%.2f kW", storage.Mrid, power)
		return power
	}

	log.Warnf("储能自平衡服务 储能设备%s的当前功率缺少value字段,使用0", storage.Mrid)
	return 0
}

// getYCDataBatch 批量获取遥测数据
func (s *autoBalanceService) getYCDataBatch(mrids []string, ycTag string) map[string]float64 {
	result := make(map[string]float64)

	for _, mrid := range mrids {
		key := fmt.Sprintf("%s%s:%s", common_config.T_DT_YC, mrid, ycTag)
		data, err := utils.HPipGetData2Map(s.getContext(), s.redisCli.Client, []string{key})
		if err == nil && data != nil {
			// 检查通信质量(quality=1表示数据有效)
			if quality, ok := data["quality"]; ok {
				if cast.ToInt(quality) != 1 {
					log.Debugf("储能自平衡服务:设备%s的遥测%s数据无效,quality=%s,跳过",
						mrid, ycTag, quality)
					continue // 数据无效,跳过
				}
			} else {
				log.Warnf("储能自平衡服务:设备%s的遥测%s缺少quality字段,跳过",
					mrid, ycTag)
				continue // 缺少quality字段,跳过
			}

			// 检查遥测值(仅当数据有效时)
			if val, ok := data["value"]; ok {
				power := cast.ToFloat64(val)
				if power > 0 {
					result[mrid] = power
				}
			}
		}
	}

	return result
}

// getContext 获取可用的context,优先使用rootContext
func (s *autoBalanceService) getContext() context.Context {
	if s.rootContext != nil {
		return s.rootContext
	}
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

// calculateTotalStoragePower 计算指定微网所有储能设备的总出力(kW)
// 正值表示放电，负值表示充电
func (s *autoBalanceService) calculateTotalStoragePower(storages []*tbaseequipment.TBaseEquipment) float64 {
	totalPower := 0.0
	for _, storage := range storages {
		power := s.getCurrentStoragePower(storage)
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

	// 2. 计算总负荷功率和光伏功率
	totalLoadPower, totalPVPower, err := s.calculateTotalPower(microgridMrid)
	if err != nil {
		return nil, fmt.Errorf("计算功率失败: %w", err)
	}

	// 3. 计算储能总出力
	storagePower := s.calculateTotalStoragePower(storages)

	// 4. 计算储能剩余电量
	storageRemaining := s.calculateStorageRemainingEnergy(storages)

	// 5. 计算储能平均SOC
	avgSOC := s.calculateAverageSOC(storages)

	// 6. 获取自平衡状态
	state := s.GetState(microgridMrid)

	// 7. 检查服务是否运行
	isRunning := s.isRunning(microgridMrid)

	// 8. 可控负荷（目前系统中未单独区分，暂等于总负荷）
	controllableLoad := totalLoadPower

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
	// 1. 构建查询
	query := s.srv.Store().GetGORMDB().Model(&tautobalancehistory.TAutoBalanceHistory{})

	// 2. 添加查询条件
	if dto.MicrogridMrid != "" {
		query = query.Where("microgrid_mrid = ?", dto.MicrogridMrid)
	}

	if dto.StartTime != "" {
		query = query.Where("cycle_time >= ?", dto.StartTime)
	}

	if dto.EndTime != "" {
		query = query.Where("cycle_time <= ?", dto.EndTime)
	}

	if dto.TargetState != "" {
		query = query.Where("target_state = ?", dto.TargetState)
	}

	// 3. 查询总数
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, fmt.Errorf("查询总数失败: %w", err)
	}

	// 4. 分页查询
	offset := (dto.Page - 1) * dto.Size
	var records []tautobalancehistory.TAutoBalanceHistory
	if err := query.
		Order("cycle_time DESC").
		Limit(int(dto.Size)).
		Offset(int(offset)).
		Find(&records).Error; err != nil {
		return nil, fmt.Errorf("查询数据失败: %w", err)
	}

	// 5. 转换为 VO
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

	// 6. 计算总页数
	pages := (total + dto.Size - 1) / dto.Size

	// 7. 返回分页结果
	return &auto_balance.AutoBalanceHistoryPageVO{
		Page:    dto.Page,
		Size:    dto.Size,
		Total:   total,
		Pages:   pages,
		Records: vos,
	}, nil
}
