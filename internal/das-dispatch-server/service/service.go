// @File service.go
// @Description 定义服务层接口
// @Author  wuhanqin
// @Create  2023/2/11 18:15

package service

import (
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"

	energyService "git.utapp.cn/das-go/internal/das-dispatch-server/energy/service"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store"
	"git.utapp.cn/das-go/internal/das-dispatch-server/store/database"

	"git.utapp.cn/das-go/internal/pkg/httpclient/dasclient"
	yfkclient "git.utapp.cn/das-go/internal/pkg/httpclient/yfkclient"
	genericoptions "git.utapp.cn/das-go/internal/pkg/options"
)

var globalRedisClient *redis.Redis

// SetGlobalRedisClient 设置全局Redis客户端（由app.go的initRedis调用）
func SetGlobalRedisClient(cli *redis.Redis) {
	globalRedisClient = cli
}

// GetGlobalRedisClient 获取全局Redis客户端
func GetGlobalRedisClient() *redis.Redis {
	return globalRedisClient
}

var simulationIsDB bool

// SetSimulationIsDB 设置模拟数据来源（由app.go调用）
func SetSimulationIsDB(v bool) {
	simulationIsDB = v
}

// GetSimulationIsDB 获取模拟数据来源配置
func GetSimulationIsDB() bool {
	return simulationIsDB
}

var onlyStorageEnable bool

// SetOnlyStorageEnable 设置是否仅启用储能
func SetOnlyStorageEnable(v bool) {
	onlyStorageEnable = v
}

// GetOnlyStorageEnable 获取是否仅启用储能配置
func GetOnlyStorageEnable() bool {
	return onlyStorageEnable
}

var calcUrl string

// SetCalcUrl 设置潮流计算服务地址
func SetCalcUrl(v string) {
	calcUrl = v
}

// GetCalcUrl 获取潮流计算服务地址
func GetCalcUrl() string {
	return calcUrl
}

var queryVoltageProp string

// SetQueryVoltageProp 设置电压查询表达式
func SetQueryVoltageProp(v string) {
	queryVoltageProp = v
}

// GetQueryVoltageProp 获取电压查询表达式
func GetQueryVoltageProp() string {
	return queryVoltageProp
}

var queryElectricityProp string

// SetQueryElectricityProp 设置电流查询表达式
func SetQueryElectricityProp(v string) {
	queryElectricityProp = v
}

// GetQueryElectricityProp 获取电流查询表达式
func GetQueryElectricityProp() string {
	return queryElectricityProp
}

var calcOverLoadedMinutes int

// SetCalcOverLoadedMinutes 设置过载计算时间范围（分钟）
func SetCalcOverLoadedMinutes(v int) {
	calcOverLoadedMinutes = v
}

// GetCalcOverLoadedMinutes 获取过载计算时间范围（分钟）
func GetCalcOverLoadedMinutes() int {
	return calcOverLoadedMinutes
}

var lineAutoSendYk bool

// SetLineAutoSendYk 设置线路（馈线）是否自动发送遥控指令
// 作用范围：线路平衡定时任务的自动下发，以及馈线手动下发（SendLbYkCmd）
// 与台区开关 courtsAutoSendYk 相互独立，避免"只想开台区"时被迫连带开线路下发
func SetLineAutoSendYk(v bool) {
	lineAutoSendYk = v
}

// GetLineAutoSendYk 获取线路（馈线）是否自动发送遥控指令
func GetLineAutoSendYk() bool {
	return lineAutoSendYk
}

var courtsAutoSendYk bool

// SetCourtsAutoSendYk 设置台区是否自动发送遥控指令
// 作用范围：仅台区平衡定时任务的自动下发（sendCourtsControlCmd），SCU/设备级模式均受控
// 台区人工下发不受本开关控制，由 manualSendYk 把关
func SetCourtsAutoSendYk(v bool) {
	courtsAutoSendYk = v
}

// GetCourtsAutoSendYk 获取台区是否自动发送遥控指令
func GetCourtsAutoSendYk() bool {
	return courtsAutoSendYk
}

var manualSendYk bool

// SetManualSendYk 设置是否允许台区手动下发遥控指令
// 与自动下发开关相互独立：courtsAutoSendYk 管台区自动平衡流程的下发，
// lineAutoSendYk 管线路平衡自动下发与馈线手动下发（SendLbYkCmd），
// manualSendYk 只管台区人工触发的下发（SendManualControl）。
func SetManualSendYk(v bool) {
	manualSendYk = v
}

// GetManualSendYk 获取是否允许台区手动下发遥控指令
func GetManualSendYk() bool {
	return manualSendYk
}

var balanceNodeNum int

// SetBalanceNodeNum 设置需要几个台区进行馈线平衡
func SetBalanceNodeNum(v int) {
	balanceNodeNum = v
}

// GetBalanceNodeNum 获取需要几个台区进行馈线平衡
func GetBalanceNodeNum() int {
	return balanceNodeNum
}

var toCloseStorageTag bool

// SetToCloseStorageTag 设置是否关闭储能标志
func SetToCloseStorageTag(v bool) {
	toCloseStorageTag = v
}

// GetToCloseStorageTag 获取是否关闭储能标志
func GetToCloseStorageTag() bool {
	return toCloseStorageTag
}

var queryToCloseStorageManagerMinutes int

// SetQueryToCloseStorageManagerMinutes 设置查询关闭储能管理器的时间范围（分钟）
func SetQueryToCloseStorageManagerMinutes(v int) {
	queryToCloseStorageManagerMinutes = v
}

// GetQueryToCloseStorageManagerMinutes 获取查询关闭储能管理器的时间范围（分钟）
func GetQueryToCloseStorageManagerMinutes() int {
	return queryToCloseStorageManagerMinutes
}

var toCloseStorageAfterMinutes int

// SetToCloseStorageAfterMinutes 设置关闭储能的延迟时间（分钟）
func SetToCloseStorageAfterMinutes(v int) {
	toCloseStorageAfterMinutes = v
}

// GetToCloseStorageAfterMinutes 获取关闭储能的延迟时间（分钟）
func GetToCloseStorageAfterMinutes() int {
	return toCloseStorageAfterMinutes
}

type Service struct {
	store       store.Factory
	redisClient *redis.Redis // Redis客户端
	// 需要的依赖可以继续添加
	// ...
}

func NewService(redisOpts ...*genericoptions.RedisOptions) *Service {
	storeIns, _ := database.GetRDSFactory()
	var redisCli *redis.Redis
	if globalRedisClient != nil {
		redisCli = globalRedisClient
	} else if len(redisOpts) > 0 && redisOpts[0] != nil && redisOpts[0].Enable {
		redisCli, _ = redis.GetClient(&redis.Option{
			Host:     redisOpts[0].Host,
			Port:     redisOpts[0].Port,
			Username: redisOpts[0].Username,
			Password: redisOpts[0].Password,
			Database: redisOpts[0].Database,
		})
	}

	return &Service{
		store:       storeIns,
		redisClient: redisCli,
	}
}

// BalanceConfigService Service工厂的方法，用于创建并返回 BalanceConfigService 实例
func (s *Service) BalanceConfigService() BalanceConfigService {
	return newBalanceConfigService(
		s.store.BalanceConfigRepository(),
		s.store.BalanceInputRepository(),
		s.store.BalanceOutputRepository(),
		s.store.BalanceManagerRepository(),
		yfkclient.NewYfkHttpClient().BaseFeederService(),
		yfkclient.NewYfkHttpClient().BaseRadioAreaService(),
		s.CourtsBalanceService(),
	)
}

func (s *Service) ControlAssessService() ControlAssessService {
	return newControlAssessService(s.store.BalanceControlLogRepository())
}

// BalanceControlLogService 创建平衡控制日志服务
func (s *Service) BalanceControlLogService() BalanceControlLogService {
	return newBalanceControlLogService(s.store.BalanceControlLogRepository())
}

// SimulationLogService 创建仿真日志服务
func (s *Service) SimulationLogService() SimulationLogService {
	return newSimulationLogService(
		s.store.SimulationLogRepository(),
		NewYfkAdapterService(),
		NewCalculationService(s.store.FeederImpedanceRepository(), dasclient.NewDasGraphHttpClient().TopoAnalysisService()),
		s.store.FeederImpedanceRepository(),
	)
}

// ReactivePowerControlService 创建无功控制服务
func (s *Service) ReactivePowerControlService() ReactivePowerControlService {
	return newReactivePowerControlService()
}

// RunSchemeService 创建线路运行方案服务
func (s *Service) RunSchemeService() RunSchemeService {
	return newRunSchemeService()
}

// LineBalanceService 创建馈线主动平衡服务
func (s *Service) LineBalanceService() LineBalanceService {
	return newLineBalanceService(
		s.store.BalanceManagerRepository(),
		s.store.BalanceConfigRepository(),
		s.store.BalanceInputRepository(),
		s.SensitivityLineBalanceTask(),
		NewYfkAdapterService(),
		s.redisClient,
		s.store.BalanceOutputRepository(),
		s.store.BalanceControlLogRepository(),
		s.store.SwitchEquipmentStatusRepository(),
		s.store.DeductionDataRepository(),
		s.store.SimulationLogRepository(),
		NewCalculationService(s.store.FeederImpedanceRepository(), dasclient.NewDasGraphHttpClient().TopoAnalysisService()),
		yfkclient.NewYfkHttpClient().BaseFeederService(),
	)
}

// LineBalanceHelper 创建线路平衡辅助器
func (s *Service) LineBalanceHelper() LineBalanceHelper {
	return newLineBalanceHelper(
		s.BalanceConfigService(),
		NewYfkAdapterService(),
		s.store.BalanceManagerRepository(),
	)
}

// SensitivityLineBalanceTask 创建敏感线路平衡任务
func (s *Service) SensitivityLineBalanceTask() LineBalanceTask {
	return NewSensitivityLineBalanceTask(
		s.store.BalanceInputRepository(),
		s.store.BalanceOutputRepository(),
		s.store.BalanceManagerRepository(),
		s.store.BalanceControlLogRepository(),
		s.BalanceConfigService(),
		s.LineBalanceHelper(),
		NewYfkAdapterService(),
		s.CurrentLbStatusService(), // 修复：传入 CurrentLbStatusService
		s.SwitchEquipmentStatusService(),
		s.SensitivityService(),
		dasclient.NewDasGraphHttpClient().TopoAnalysisService(),
		s.redisClient,
		yfkclient.NewYfkHttpClient().BaseFeederService(),
		GetQueryVoltageProp(),
		GetQueryElectricityProp(),
		GetCalcOverLoadedMinutes(),
		GetLineAutoSendYk(),
		GetBalanceNodeNum(),
		GetToCloseStorageTag(),
		GetQueryToCloseStorageManagerMinutes(),
		GetToCloseStorageAfterMinutes(),
	)
}

// CurrentLbStatusService 创建当前线路平衡状态服务
func (s *Service) CurrentLbStatusService() CurrentLbStatusService {
	return NewCurrentLbStatusService(s.store.CurrentLbStatusRepository())
}

// SensitivityService 创建灵敏度服务
func (s *Service) SensitivityService() SensitivityService {
	return NewSensitivityServiceImpl(
		dasclient.NewDasGraphHttpClient().TopoAnalysisService(),
		s.store.FeederImpedanceRepository(),
		nil, // deductionDataService 需要实现
	)
}

// CourtsBalanceService 创建台区平衡服务
func (s *Service) CourtsBalanceService() CourtsBalanceService {
	return newCourtsBalanceService(
		s.store.BalanceManagerRepository(),
		s.store.BalanceConfigRepository(),
		s.store.BalanceInputRepository(),
		s.store.BalanceOutputRepository(),
		s.store.BalanceControlLogRepository(),
		s.store.CourtsPvLimitRepository(),
		NewActiveBalanceService(),
	)
}

// SwitchEquipmentStatusService 创建开关设备状态服务
func (s *Service) SwitchEquipmentStatusService() SwitchEquipmentStatusService {
	return NewSwitchEquipmentStatusService(
		s.store.SwitchEquipmentStatusRepository(),
		s.store.LineBalanceLogRepository(),
		s.store.BalanceManagerRepository(),
	)
}

// RegulationService 创建能源调控服务
func (s *Service) RegulationService() energyService.RegulationService {
	return energyService.NewRegulationService(
		s.store.BalanceManagerRepository(),
		s.store.BalanceConfigRepository(),
		s.store.BalanceInputRepository(),
		s.store.BalanceOutputRepository(),
		s.store.BalanceControlLogRepository(),
		NewYfkAdapterService(),
		yfkclient.NewYfkHttpClient().BasePowerAreaService(),
	)
}
