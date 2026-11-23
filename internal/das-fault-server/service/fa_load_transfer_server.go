package service

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/das-go/internal/das-fault-server/constant"
	"git.utapp.cn/das-go/internal/das-fault-server/enums"
	"git.utapp.cn/das-go/internal/das-fault-server/service/load_transfer/dto"
	"git.utapp.cn/das-go/internal/das-fault-server/store"
	"git.utapp.cn/das-go/internal/das-fault-server/utils"
	graphapi "git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

/**
 * @author wangshuo1
 * @time 2026/6/9 14:36
 * @desc FA负荷转供服务（包含 开始编制故障隔离操作票）
 * @version 1.0
 */

// FaLoadTransferService FA负荷转供服务（包含 开始编制故障隔离操作票）
type FaLoadTransferService interface {
	MainLoadTransfer(ctx context.Context, faLoadTransferDTO *api.FaLoadTransferDTO) error
}

type faLoadTransferService struct {
	faultLineConfigService    FaultLineConfigService
	loadStatisticsService     LoadStatisticsService
	faultAreaLoadSideSearcher *FaultAreaLoadSideSearcher
	faBasicFunction           *FaBasicFunction
	faultRecoveryRecordRepo   store.FaultRecoveryRecordRepository
	operationRepo             store.OperationRepository
	transferLinePriorityRepo  store.TransferLinePriorityRepository
	topoService               httpclient.TopoAnalysisService
	yfkHttpClient             httpclient.YfkHttpClient
	redisClientDB1            *redis.Client
	redisClientDB0            *redis.Client
	allFeederSwitchDTOMap     map[string]*graphapi.SwitchDTO
	graphFaDataAll            *graphapi.GraphFaData
	graphFaData               *graphapi.GraphFaData
	controlFailDevIds         []string
	transferLinePriorityMap   map[string]*api.TransferLinePriority
	lockedFeedFaultMap        map[string]string
	allFeedSwitchDTOMap       map[string]*graphapi.SwitchDTO
	isDelayRetry              bool
	faultAreaAllDevIds        map[string]struct{}
}

func newFaLoadTransferService(
	faultLineConfigService FaultLineConfigService,
	loadStatisticsService LoadStatisticsService,
	faultRecoveryRecordRepo store.FaultRecoveryRecordRepository,
	operationRepo store.OperationRepository,
	transferLinePriorityRepo store.TransferLinePriorityRepository,
	topoService httpclient.TopoAnalysisService,
	yfkHttpClient httpclient.YfkHttpClient,
) (*faLoadTransferService, error) {

	redisDB1, err := utils.RedisDB("DB1")
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "init redis db1 failed: %v", err)
	}
	redisDB0, err := utils.RedisDB("DB0")
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "init redis db0 failed: %v", err)
	}

	allFeederSwitchDTOMap := make(map[string]*graphapi.SwitchDTO)
	allFeedSwitchDTOMap := make(map[string]*graphapi.SwitchDTO)
	transferLinePriorityMap := make(map[string]*api.TransferLinePriority)
	lockedFeedFaultMap := make(map[string]string)
	controlFailDevIds := make([]string, 0)
	graphFaDataAll := &graphapi.GraphFaData{}
	graphFaData := &graphapi.GraphFaData{}
	isDelayRetry := false

	// 创建FaultAreaLoadSideSearcher
	criticalSwitchIDs := make(map[string]struct{})
	allLineDevIDs := make(map[string]struct{})
	controlFailDevIDs := make(map[string]struct{})

	faBasicFunction := NewFaBasicFunction(nil, yfkHttpClient, topoService)

	faultAreaLoadSideSearcher := NewFaultAreaLoadSideSearcher(
		graphFaData,
		criticalSwitchIDs,
		allLineDevIDs,
		controlFailDevIDs,
		redisDB0,
		yfkHttpClient.EquipmentService(),
		faBasicFunction,
	)

	return &faLoadTransferService{
		faultLineConfigService:    faultLineConfigService,
		loadStatisticsService:     loadStatisticsService,
		faultAreaLoadSideSearcher: faultAreaLoadSideSearcher,
		faBasicFunction:           faBasicFunction,
		faultRecoveryRecordRepo:   faultRecoveryRecordRepo,
		operationRepo:             operationRepo,
		transferLinePriorityRepo:  transferLinePriorityRepo,
		topoService:               topoService,
		yfkHttpClient:             yfkHttpClient,
		redisClientDB1:            redisDB1,
		redisClientDB0:            redisDB0,
		allFeederSwitchDTOMap:     allFeederSwitchDTOMap,
		graphFaDataAll:            graphFaDataAll,
		graphFaData:               graphFaData,
		controlFailDevIds:         controlFailDevIds,
		transferLinePriorityMap:   transferLinePriorityMap,
		lockedFeedFaultMap:        lockedFeedFaultMap,
		allFeedSwitchDTOMap:       allFeedSwitchDTOMap,
		isDelayRetry:              isDelayRetry,
	}, nil
}

func (s *faLoadTransferService) MainLoadTransfer(ctx context.Context, faLoadTransferDTO *api.FaLoadTransferDTO) error {
	log.Info("开始执行Fa负荷转供", zap.Any("参数", faLoadTransferDTO))
	s.isDelayRetry = false
	transferLinePriorities, err := s.transferLinePriorityRepo.List()
	if transferLinePriorities == nil || err != nil {
		log.Error("获取转供线路优先级失败", zap.Error(err), zap.Any("transferLinePriorities", transferLinePriorities))
		return errors.WithCode(code.ErrBusinessCode, "获取转供线路优先级失败: %v", err)
	}
	for _, priority := range transferLinePriorities {
		s.transferLinePriorityMap[priority.Id] = priority
	}

	faultId := faLoadTransferDTO.FaultId
	feederId := faLoadTransferDTO.FeederID
	graphId := faLoadTransferDTO.GraphID
	redisClient1 := s.redisClientDB1
	redisClient0 := s.redisClientDB0
	//dasGraphHttpClient := dasclient.NewDasGraphHttpClient()
	//topoAnalysisService := dasGraphHttpClient.TopoAnalysisService()
	topoAnalysisService := s.topoService
	outputSwitch, err := topoAnalysisService.QueryOutputSwitchByFeederId(ctx, feederId)
	if err != nil {
		log.Error("调用拓扑服务查询出线开关失败", zap.Error(err))
		return errors.WithCode(code.ErrBusinessCode, "调用拓扑服务查询出线开关失败: %v", err)
	}
	s.graphFaData, err = topoAnalysisService.QueryOneFeedRelatedBySwitchId(ctx, feederId, outputSwitch.ID)
	if err != nil {
		log.Error("调用拓扑服务查询馈线关系数据失败", zap.Error(err))
		return errors.WithCode(code.ErrBusinessCode, "调用拓扑服务查询馈线关系数据失败: %v", err)
	}
	s.graphFaDataAll, err = topoAnalysisService.QueryAllFeedRelatedBySwitchId(ctx, feederId, outputSwitch.ID)
	if err != nil {
		log.Error("调用拓扑服务查询所有馈线关系数据失败", zap.Error(err))
		return errors.WithCode(code.ErrBusinessCode, "调用拓扑服务查询所有馈线关系数据失败: %v", err)
	}

	//faultRecordTable, _ := s.faBasicFunction.GetSingleFaultRecordTable(faultId)
	//if faultRecordTable != nil {
	//	s.tripEquipId = faultRecordTable.TripEquipID
	//}

	// 获取线路配置
	faultConfigParamDTO := &api.FaultConfigParamDTO{
		LineID: feederId,
	}
	lineCfg, err := s.faultLineConfigService.GetLineCfg(ctx, faultConfigParamDTO)
	if lineCfg == nil || err != nil {
		log.Error("获取线路配置失败", zap.Error(err), zap.Any("线路配置", lineCfg))
		return errors.WithCode(code.ErrBusinessCode, "获取线路配置失败: %v", err)
	}

	allSwitchNodes := s.graphFaData.Nodes
	allLineDevIds := make(map[string]struct{}, len(allSwitchNodes))
	for _, sw := range allSwitchNodes {
		allLineDevIds[sw.ID] = struct{}{}
	}

	log.Info("拓扑图设备数量", zap.Int("switchCount", len(allSwitchNodes)))

	// ID -> 设备 的映射
	s.allFeederSwitchDTOMap = s.graphFaDataAll.Nodes
	log.Info("所有馈线拓扑图设备数量", zap.Int("数量", len(s.graphFaDataAll.Nodes)))

	faultAreaInfo, err := s.faBasicFunction.GetFaultAreaInfo(ctx, faLoadTransferDTO.FaultId)
	if err != nil {
		log.Error("获取故障区域信息失败", zap.Error(err), zap.String("faultId", faLoadTransferDTO.FaultId))
		return errors.WithCode(code.ErrBusinessCode, "获取故障区域信息失败: %v", err)
	}

	faultAreaAllDEV := faultAreaInfo[FaultAreaAllDev]
	faultAreaCriticalDevSet := faultAreaInfo[CriticalDev]
	firstDevSet := faultAreaInfo[FstDev]
	log.Infof("firstDevSet:%v, criticalDevSet:%v, faultAreaAllDEV:%v", firstDevSet, faultAreaCriticalDevSet, faultAreaAllDEV)

	var faultAreaAllDevIds map[string]struct{}
	faultAreaAllDevIds = make(map[string]struct{}, len(faultAreaAllDEV))
	for _, sw := range faultAreaAllDEV {
		faultAreaAllDevIds[sw.ID] = struct{}{}
	}
	var faultAreaCriticalDevIds map[string]struct{}
	faultAreaCriticalDevIds = make(map[string]struct{}, len(faultAreaCriticalDevSet))
	for _, sw := range faultAreaCriticalDevSet {
		faultAreaCriticalDevIds[sw.ID] = struct{}{}
	}

	for devId := range faultAreaCriticalDevIds {
		faultAreaAllDevIds[devId] = struct{}{}
	}

	for _, sw := range faultAreaInfo[FstDev] {
		delete(faultAreaCriticalDevIds, sw.ID)
	}

	// 查找遥控失败的设备
	s.controlFailDevIds, err = redisClient1.SMembers(ctx, constant.FA_CONTROL_FAILDEV+faultId).Result()
	if s.controlFailDevIds == nil || len(s.controlFailDevIds) == 0 || err != nil {
		log.Warn("获取遥控失败设备集合失败",
			zap.Error(err),
			zap.String("faultId", faultId),
			zap.Any("controlFailDevIds", s.controlFailDevIds))
	}
	controlFailDevIdSet := make(map[string]struct{})
	for _, id := range s.controlFailDevIds {
		controlFailDevIdSet[id] = struct{}{}
	}

	// 创建搜索器1
	faultAreaLoadSideSearcher1 := NewFaultAreaLoadSideSearcher(
		s.graphFaData,
		faultAreaCriticalDevIds,
		allLineDevIds,
		controlFailDevIdSet,
		redisClient0,
		s.yfkHttpClient.EquipmentService(),
		s.faBasicFunction,
	)
	// 父设备台账查询失败时中止流程（对齐Java NPE异常上抛语义）
	if err := faultAreaLoadSideSearcher1.ExecuteSearch(); err != nil {
		return err
	}
	allSearchedDevices := faultAreaLoadSideSearcher1.GetAllSearchedDevIds()
	log.Info("搜索到的设备数量",
		zap.Int("searchedDeviceCount", len(allSearchedDevices)),
		zap.Any("allSearchedDevices", allSearchedDevices))

	// 线路所有设备
	realOneFeedDevId := make(map[string]struct{}, len(allLineDevIds))
	for devID := range allLineDevIds {
		realOneFeedDevId[devID] = struct{}{}
	}
	// 不可转供设备集合 = 故障区间设备 + 已搜索设备
	cannotTransferDevIds := make(map[string]struct{}, len(faultAreaAllDevIds)+len(allSearchedDevices))
	// 添加故障区间所有设备
	for devID := range faultAreaAllDevIds {
		cannotTransferDevIds[devID] = struct{}{}
	}
	// 添加所有搜索到的设备
	for devID := range allSearchedDevices {
		cannotTransferDevIds[devID] = struct{}{}
	}

	// 获取跳闸设备ID
	tripDevId := faLoadTransferDTO.TripDevID
	faultTripDevid := map[string]struct{}{
		tripDevId: {},
	}

	// 创建搜索器2
	faultAreaLoadSideSearcher2 := NewFaultAreaLoadSideSearcher(
		s.graphFaData,
		faultTripDevid,
		allLineDevIds,
		controlFailDevIdSet,
		redisClient0,
		s.yfkHttpClient.EquipmentService(),
		s.faBasicFunction,
	)
	faultAreaLoadSideSearcher2.ExecuteSearch2()
	outageEquipmentIds := faultAreaLoadSideSearcher2.GetAllSearchedDevIds()
	log.Info("停电设备数量", zap.Int("outageEquipmentCount", len(outageEquipmentIds)))
	for devID := range outageEquipmentIds {
		realOneFeedDevId[devID] = struct{}{}
	}
	// 从停电设备中去掉所有不能转供的设备
	for devID := range cannotTransferDevIds {
		delete(outageEquipmentIds, devID)
	}
	log.Infof("去掉不能转供设备后，剩余停电设备数量：%d，设备：%v", len(outageEquipmentIds), outageEquipmentIds)

	// 过滤：在停电设备中 + 类型是 LS/BS 的开关
	lsAndBsSwitchDTOs := make(map[string]*graphapi.SwitchDTO)
	for _, sw := range allSwitchNodes {
		if sw.ID == "" {
			continue
		}
		if _, exists := outageEquipmentIds[sw.ID]; !exists {
			continue
		}
		devType := sw.Type
		if devType != constant.EQUIPMENT_LS && devType != constant.EQUIPMENT_BS {
			continue
		}
		lsAndBsSwitchDTOs[sw.ID] = sw
	}
	//  提取 ID 集合
	lsAndBsDevIds := make(map[string]struct{})
	for _, sw := range lsAndBsSwitchDTOs {
		lsAndBsDevIds[sw.ID] = struct{}{}
	}
	log.Info("转供设备中类型为 EQUIPMENT_LS 和 EQUIPMENT_BS 的设备：",
		zap.Int("数量", len(lsAndBsDevIds)),
		zap.Any("lsAndBsDevIds", lsAndBsDevIds))

	// 定义 LS、BS、PT 设备集合
	lsbsptDevices := make(map[string]struct{})
	// 遍历所有设备ID，筛选出 LS、BS、PT 类型的设备
	for devId := range realOneFeedDevId {
		// 从设备映射中获取 SwitchDTO
		switchDTO, exists := s.allFeederSwitchDTOMap[devId]
		if !exists || switchDTO == nil {
			continue
		}
		devType := switchDTO.Type
		// 检查设备类型是否为 LS、BS 或 PT
		if devType == constant.EQUIPMENT_LS || devType == constant.EQUIPMENT_BS || devType == constant.EQUIPMENT_PT {
			lsbsptDevices[devId] = struct{}{}
		}
	}
	realOneFeedBlockfuk := s.CalculateBlockLoadFromRedis(ctx, lsbsptDevices)

	transferDevIds := lsAndBsDevIds
	blockDevIds := extractAllDeviceIds(s.graphFaData)
	connectedEquipIds := extractAllDeviceIds(s.graphFaDataAll) //已连接设备集合
	processedEquipIds := make(map[string]struct{})

	// 遍历所有转供设备，执行拓扑搜索
	mapRouteBlock := make(map[int]*dto.RouteAndBlock)
	blockCount := 0

	removeEquipIds := make(map[string]struct{})
	// 跳闸设备作为故障边界
	removeEquipIds[tripDevId] = struct{}{}
	// 遍历转供设备 ID
	for devId := range transferDevIds {
		// 跳过已处理设备 或 要移除的设备
		if _, ok := processedEquipIds[devId]; ok {
			continue
		}
		if _, ok := removeEquipIds[devId]; ok {
			continue
		}

		// 只处理馈线段和母线设备
		//if !isLineSegmentOrBus(devId) {
		//	continue
		//}

		// 创建 TopTransferBlockAndRoute 实例
		topoTransfer := NewTopoTransferBlockAndRoute(
			s.graphFaData,
			graphId,
			devId,
			blockDevIds,
			transferDevIds,
			cannotTransferDevIds,
			connectedEquipIds,
			processedEquipIds,
			nil,
			topoAnalysisService,
			s.yfkHttpClient.EquipmentService(),
		)

		// 设置搜索参数
		topoTransfer.SearchKind = 1      // 1=BFS广度优先
		topoTransfer.SearchDirection = 3 // 3=两侧方向
		topoTransfer.SearchState = 2     // 2=实时态

		// 执行拓扑搜索
		topoTransfer.Swknsrh(devId)

		// 获取结果
		routeAndBlock := topoTransfer.RouteAndBlock

		// 如果不为空，处理负荷并保存
		if !routeAndBlock.IsEmpty() {
			blockCount++
			// 筛选 LS / BS / PT 设备
			lsbsptDevicesBlock := make(map[string]struct{})
			for blockDevId := range routeAndBlock.BlockEquipIds {
				sw, exists := s.allFeederSwitchDTOMap[blockDevId]
				if !exists || sw == nil {
					continue
				}

				devType := sw.Type
				if devType == constant.EQUIPMENT_LS || devType == constant.EQUIPMENT_BS || devType == constant.EQUIPMENT_PT {
					lsbsptDevicesBlock[blockDevId] = struct{}{}
				}
			}

			// 计算负荷
			fblockfuk := s.CalculateBlockLoadFromRedis(ctx, lsbsptDevicesBlock)
			routeAndBlock.RealOneFeedBlockfuk = realOneFeedBlockfuk
			routeAndBlock.Fblockfuk = fblockfuk

			// 放入结果 map
			mapRouteBlock[blockCount] = routeAndBlock

			// 日志
			log.Infof("发现转供块 %d：设备数=%d, 路径数=%d, 隔离开关数=%d",
				blockCount,
				len(routeAndBlock.BlockEquipIds),
				len(routeAndBlock.RouteEquipIds),
				len(routeAndBlock.InsEquipIds),
			)
		}
	}
	if err := s.ProcessRouteAndBlocks(ctx, mapRouteBlock, faLoadTransferDTO, outputSwitch); err != nil {
		return err
	}
	mapRouteBlock = s.AdjustBlockNumbers(mapRouteBlock)

	s.faultAreaAllDevIds = faultAreaAllDevIds

	// 获取FA自动隔离参数配置
	faIsolateDTO := lineCfg.FaIsolateDTO
	// 判断是否等于MANUAL（手动模式）
	if faIsolateDTO != nil && faIsolateDTO.ExecuteMethod == enums.ExecuteMethodManual {
		// 手动模式处理逻辑
		log.Info("FA自动隔离配置为手动模式")
	} else {
		// 自动模式处理逻辑
		log.Info("FA自动隔离配置为自动模式")
	}

	if faLoadTransferDTO.NReqKind == 1 {
		log.Info("请求类型为1，执行隔离操作票编制")
		if err := s.MakeFaultInsulate(ctx, faLoadTransferDTO, mapRouteBlock, s.graphFaData, faultAreaAllDevIds, s.allFeederSwitchDTOMap); err != nil {
			log.Error("编制隔离操作票失败", zap.String("faultId", faultId), zap.Error(err))
			return err
		}
		// 编制完隔离操作票，退出当前流程
		log.Info("隔离操作票编制完成，退出负荷转供流程")
		return nil
	}
	if err := s.ExecuteLoadTransferCalc(ctx, faLoadTransferDTO, mapRouteBlock, s.allFeederSwitchDTOMap); err != nil {
		return err
	}
	log.Infof("Fa负荷转供执行完成，共发现%d个转供块", len(mapRouteBlock))
	return nil
}

// AdjustBlockNumbers 调整转供块编号顺序
// 将有电源侧转供路径的 routeAndBlock 编号设为0，其他随意编号
func (s *faLoadTransferService) AdjustBlockNumbers(mapRouteBlock map[int]*dto.RouteAndBlock) map[int]*dto.RouteAndBlock {
	if len(mapRouteBlock) == 0 {
		return mapRouteBlock
	}

	newMapRouteBlock := make(map[int]*dto.RouteAndBlock)
	var powerSideBlock *dto.RouteAndBlock // 电源侧转供块

	// 遍历查找有电源侧转供路径的转供块
	for _, routeAndBlock := range mapRouteBlock {
		mapRouteInfo := routeAndBlock.MapRouteInfo
		if len(mapRouteInfo) > 0 {
			// 检查是否存在电源侧转供路径（NDgFlag=1）
			for _, routeInfo := range mapRouteInfo {
				if routeInfo != nil && routeInfo.NDgFlag == 1 {
					powerSideBlock = routeAndBlock
					break
				}
			}
		}
	}

	// 重新编号：电源侧编号为0，其他从1开始
	if powerSideBlock != nil {
		powerSideBlock.BlockNo = 0
		newMapRouteBlock[0] = powerSideBlock
	}

	newBlockNo := 1
	for _, routeAndBlock := range mapRouteBlock {
		// 跳过已设为0的电源侧转供块
		if routeAndBlock != powerSideBlock {
			routeAndBlock.BlockNo = newBlockNo
			newMapRouteBlock[newBlockNo] = routeAndBlock
			newBlockNo++
		}
	}

	log.Infof("转供块编号调整完成，电源侧转供块编号=0, count=%d", len(newMapRouteBlock))
	return newMapRouteBlock
}

// extractAllDeviceIds 从拓扑图中提取所有设备ID
func extractAllDeviceIds(graphFaData *graphapi.GraphFaData) map[string]struct{} {
	deviceIds := make(map[string]struct{})
	// 1. 遍历AdjacencyMap所有key
	for sw := range graphFaData.AdjacencyMap {
		if sw != "" {
			deviceIds[sw] = struct{}{}
		}
	}
	// 2. 遍历AdjacencyMap所有value子集合
	for _, childSet := range graphFaData.AdjacencyMap {
		// map[*SwitchDTO]struct{} range 只取key为子设备
		for childSw := range childSet {
			if childSw != "" {
				deviceIds[childSw] = struct{}{}
			}
		}
	}
	return deviceIds
}

func (s *faLoadTransferService) CalculateBlockLoadFromRedis(ctx context.Context, setBlockEquip map[string]struct{}) float64 {
	var fblockfuk float64 = 0.0
	// 异常捕获
	defer func() {
		if err := recover(); err != nil {
			log.Errorf("计算转供块负荷时发生异常: %v", err)
			fblockfuk = 0.0
		}
	}()

	// 将集合转为切片
	equipIdList := make([]string, 0, len(setBlockEquip))
	for equipId := range setBlockEquip {
		equipIdList = append(equipIdList, equipId)
	}

	// 获取当前时间负荷统计数据
	now := time.Now()
	loadStats, err := s.loadStatisticsService.GetLatestSectionDataFromRedis(ctx, now, equipIdList)
	if err != nil {
		log.Errorf("获取Redis负荷数据失败: %v", err)
		return 0.0
	}

	// 转成 Map：mrid -> LoadStatisticsVO（去重，保留第一个）
	allFLoadStatisticsVOMap := make(map[string]*api.LoadStatisticsVO)
	for _, stat := range loadStats {
		if stat == nil || stat.Mrid == "" {
			continue
		}
		// 不存在才存，保留第一个（等价 (existing, replacement) -> existing）
		if _, exists := allFLoadStatisticsVOMap[stat.Mrid]; !exists {
			allFLoadStatisticsVOMap[stat.Mrid] = stat
		}
	}

	// 遍历累加负荷
	for equipId := range setBlockEquip {
		stat, exists := allFLoadStatisticsVOMap[equipId]
		if !exists || stat == nil {
			continue
		}
		fblockfuk += stat.Value
	}

	return fblockfuk
}

func (s *faLoadTransferService) ProcessRouteAndBlocks(ctx context.Context, mapRouteBlock map[int]*dto.RouteAndBlock,
	faLoadTransferDto *api.FaLoadTransferDTO, fcbDevBef *graphapi.NodeDTO) error {
	redisClient := s.redisClientDB1
	// 空map判断
	if mapRouteBlock == nil || len(mapRouteBlock) == 0 {
		hashKey := FA_RECORD + faLoadTransferDto.FaultId
		// redis string客户端 删除hash中指定field
		err := redisClient.HDel(ctx, hashKey, "delayRetryCount").Err()
		if err != nil {
			log.Error("删除hash字段delayRetryCount失败", zap.Error(err), zap.String("hashKey", hashKey))
		}
		log.Info("无转供块需要处理")
		return nil
	}

	// 提取基础故障信息

	faultId := faLoadTransferDto.FaultId
	feederId := faLoadTransferDto.FeederID

	// 遍历所有转供块
	for blockNum, routeAndBlock := range mapRouteBlock {
		// 取出集合
		setRouteEquip := routeAndBlock.RouteEquipIds
		setBlockEquip := routeAndBlock.BlockEquipIds
		pathPowerSourceMap := routeAndBlock.PathPowerSourceMap

		log.Infof("处理转供块 %d：", blockNum)
		log.Infof("转供块设备数：%d，转供路径数：%d", len(setBlockEquip), len(setRouteEquip))

		// 转供块总负荷
		fblockfuk := routeAndBlock.Fblockfuk
		log.Infof("转供块总负荷：%.2f A", fblockfuk)

		// 存储当前转供块所有有效路径信息
		mapRouteInfo := make(map[string]*dto.RouteInfo)

		// 遍历每条转供路径联络开关
		for strTieSwitch := range setRouteEquip {
			strPowerSourceId, exist := pathPowerSourceMap[strTieSwitch]
			// 判断电源id非空
			if !exist || strPowerSourceId == "" {
				continue
			}
			// 构建转供路径信息
			routeInfo := s.BuildRouteInfo(strTieSwitch,
				strPowerSourceId,
				fblockfuk,
				feederId,
				fcbDevBef,
				faultId,
				faLoadTransferDto)
			if routeInfo == nil {
				continue
			}

			mapRouteInfo[strTieSwitch] = routeInfo
			log.Infof("  - 路径 %s：预备力=%.2fA，负荷=%.2fA,配电线允许最大电流=%.2fA",
				strTieSwitch, routeInfo.Ffdryb, routeInfo.Fblockfuk, routeInfo.FfdrMaxCur)
		}

		// 回写路径信息至转供块
		if len(mapRouteInfo) > 0 {
			routeAndBlock.MapRouteInfo = mapRouteInfo
		} else {
			log.Infof("转供块 %d 未找到有效转供路径", blockNum)
			faultRecordTable, tblErr := s.faBasicFunction.GetSingleFaultRecordTable(faLoadTransferDto.FaultId)
			if tblErr != nil {
				faultRecordTable = nil
			}
			if faultRecordTable == nil {
				log.Error("无故障记录，中断转供路径处理", zap.String("faultId", faLoadTransferDto.FaultId))
				return errors.WithCode(code.ErrBusinessCode, "故障记录[%s]不存在", faLoadTransferDto.FaultId)
			}
			success := faultRecordTable.ZiyuSuccess != 1
			if success {
				// 当前毫秒 +30秒
				nextRetryTime := time.Now().UnixMilli() + 30000
				redisClient.ZAdd(ctx, constant.FA_LOAD_TRANSFER_DELAY_RETRY, redis.Z{
					Score:  float64(nextRetryTime),
					Member: faultId,
				})
				log.Info("进行转供设备延迟重试")

			} else {
				hashKey := FA_RECORD + faultId
				redisClient.HDel(ctx, hashKey, "delayRetryCount")
				redisClient.ZRem(ctx, constant.FA_LOAD_TRANSFER_DELAY_RETRY, faultId)
				log.Info("转供设备延迟重试次数达到上限，进行故障记录")
			}

		}
	}
	return nil
}

// BuildRouteInfo 构建单条转供路径信息
func (s *faLoadTransferService) BuildRouteInfo(strTieSwitch string, strPowerSourceId string,
	fblockfuk float64, feederId string, fcbDevbef *graphapi.NodeDTO,
	faultId string, faLoadTransferDto *api.FaLoadTransferDTO) *dto.RouteInfo {

	routeInfo := &dto.RouteInfo{}
	tripEquipId := faLoadTransferDto.TripDevID
	// 1. 获取故障前段开关ID、电源侧馈线ID
	fcbid := fcbDevbef.ID
	yfkHttpClient := s.yfkHttpClient
	powerSource, err := yfkHttpClient.EquipmentService().ListVo(context.TODO(), strPowerSourceId)
	if err != nil {
		log.Errorf("设备信息查询失败，设备ID:%s, %v", strPowerSourceId, err)
		return nil
	}
	strSourceFeederId := powerSource.FeederMrid
	routeInfo.StrFeederId = feederId

	baseFeeder, err := yfkHttpClient.BaseFeederService().GetFeeder(context.TODO(), strSourceFeederId)
	if err != nil {
		log.Errorf("馈线信息查询失败，设备ID:%s, %v", strSourceFeederId, err)
		return nil
	}
	if baseFeeder == nil {
		log.Warnf("线路信息查询为空，电源设备ID:%s", strPowerSourceId)
		return nil
	}

	// 3. 判断电源侧/负荷侧转供标记 NDgFlag
	// 0=负荷侧转供（联络开关在故障区间边界开关下游），1=电源侧转供
	tieIsDownstream := false
	judged := false
	criticalDevs := s.getCriticalDevFromAreaInfo(faultId)
	if len(criticalDevs) > 0 && s.graphFaData != nil && len(s.graphFaData.AdjacencyMap) > 0 {
		// 用故障区间边界开关替代跳闸开关逐个进行下游判定，任一边界开关的下游含联络开关即为负荷侧转供
		for _, criticalDev := range criticalDevs {
			if criticalDev == nil || criticalDev.ID == "" {
				continue
			}
			if s.isDownstreamOfTieSwitch(strTieSwitch, criticalDev.ID) {
				tieIsDownstream = true
				break
			}
		}
		judged = true
		log.Infof("转供路径方向判定(拓扑下游)：联络开关[%s]，结果：%s", strTieSwitch,
			map[bool]string{true: "负荷侧转供", false: "电源侧转供"}[tieIsDownstream])
	}
	if !judged {
		// 故障区间边界开关缺失或拓扑图不可用时，回退跳闸开关判断逻辑
		log.Warnf("转供路径方向判定数据缺失(故障区间边界开关或拓扑图)，回退跳闸开关判断逻辑：联络开关[%s]，跳闸开关[%s]",
			strTieSwitch, tripEquipId)
		tieIsDownstream = !(fcbid == strTieSwitch || strTieSwitch == tripEquipId)
	}
	if tieIsDownstream {
		routeInfo.NDgFlag = 0 // 负荷侧转供
	} else {
		routeInfo.NDgFlag = 1 // 电源侧转供
	}

	// 4. 获取线路最大允许电流
	fMaxVal := s.GetFeederMaxCurrent(strPowerSourceId)
	routeInfo.FfdrMaxCur = fMaxVal

	// 5. 获取线路实时负荷电流
	fCurVal := s.GetFeederCurrentFromRedis(baseFeeder.Name, strPowerSourceId)
	routeInfo.Fcurfuk = fCurVal

	// 6. 计算预备力 = 最大电流 - 当前电流
	routeInfo.Ffdryb = fMaxVal - fCurVal

	// 7. 赋值转供块负荷
	routeInfo.Fblockfuk = fblockfuk

	// 8. 设备ID赋值
	routeInfo.StrRutDevId = strTieSwitch
	routeInfo.StrRutDgDevId = strPowerSourceId
	routeInfo.StrSourceFeederId = strSourceFeederId
	routeInfo.StrFeederName = baseFeeder.Name

	return routeInfo
}

// getCriticalDevFromAreaInfo 从故障区间信息(AREAINFO)读取故障区间边界开关列表
func (s *faLoadTransferService) getCriticalDevFromAreaInfo(faultId string) []*graphapi.SwitchDTO {
	if faultId == "" {
		return nil
	}
	criticalDevJSON, err := s.redisClientDB1.HGet(context.TODO(), FA_AREA_AREAINFO+faultId, "CriticalDev").Result()
	if err != nil {
		return nil
	}
	if criticalDevJSON == "" {
		return nil
	}
	var criticalDevs []*graphapi.SwitchDTO
	if err := json.Unmarshal([]byte(criticalDevJSON), &criticalDevs); err != nil {
		log.Errorf("解析故障区间边界开关失败，faultId:%s, %v", faultId, err)
		return nil
	}
	return criticalDevs
}

// isDownstreamOfTieSwitch BFS判断联络开关是否在故障区间边界开关的拓扑下游
func (s *faLoadTransferService) isDownstreamOfTieSwitch(tieSwitchId string, faultCriticalDevID string) bool {
	if s.graphFaData == nil {
		return false
	}
	adjacencyMap := s.graphFaData.AdjacencyMap
	children, ok := adjacencyMap[faultCriticalDevID]
	if !ok {
		log.Warnf("拓扑图中未找到故障区间边界开关[%s]，视为联络开关[%s]不在其下游", faultCriticalDevID, tieSwitchId)
		return false
	}
	visited := make(map[string]struct{})
	visited[faultCriticalDevID] = struct{}{}
	queue := make([]string, 0, len(children))
	for childID := range children {
		queue = append(queue, childID)
	}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		if _, ok := visited[current]; ok {
			continue
		}
		visited[current] = struct{}{}
		if current == tieSwitchId {
			return true
		}
		nextChildren, ok := adjacencyMap[current]
		if !ok {
			continue
		}
		for childID := range nextChildren {
			queue = append(queue, childID)
		}
	}
	return false
}

// GetFeederMaxCurrent 获取线路最大允许电流，兜底默认630A
func (s *faLoadTransferService) GetFeederMaxCurrent(strPowerSourceId string) float64 {
	const defaultMaxCur float64 = 630.0
	// 查询设备额定电流
	equipmentRatedCurrents, err := s.yfkHttpClient.EquipmentService().QueryEquipmentRatedCurrent(context.TODO(), []string{strPowerSourceId})
	if err != nil {
		log.Errorf("查询设备电流信息失败，设备ID:%s, err:%v", strPowerSourceId, err)
		return defaultMaxCur
	}
	if equipmentRatedCurrents == nil || len(equipmentRatedCurrents) == 0 {
		log.Errorf("设备电流信息返回空切片，设备ID:%s", strPowerSourceId)
		return defaultMaxCur
	}

	maxCur := defaultMaxCur
	strRatedCurr := equipmentRatedCurrents[0].RatedCurrent
	if strRatedCurr != "" {
		f64, err := strconv.ParseFloat(strRatedCurr, 64)
		if err == nil {
			if f64 > 0 {
				maxCur = f64
			}
		} else {
			log.Errorf("解析额定电流字符串失败，原值：%s，err：%v", strRatedCurr, err)
		}
	}
	return maxCur
}

// GetFeederCurrentFromRedis 从Redis获取馈线当前电流
func (s *faLoadTransferService) GetFeederCurrentFromRedis(lineName string, powerSourceDevId string) float64 {
	_ = lineName

	var fblockfuk = 0.0
	feederIds := []string{powerSourceDevId}

	strDateTime := time.Now().Format("2006-01-02 15:04:05")
	// 获取当前时间的负荷统计数据
	loadStats, err := s.loadStatisticsService.GetLatestLoadStatisticsByEquipmentMrids(feederIds, strDateTime)
	if err != nil {
		log.Warnf("计算转供块负荷时发生异常%v", err)
		return fblockfuk
	}
	if len(loadStats) == 0 {
		log.Warn("转供块负荷时为空", zap.Any("loadStats", loadStats))
		return fblockfuk
	}

	fblockfuk = loadStats[0].Value
	return fblockfuk
}

//
//// canRemoteIsolate 判断开关是否具备遥控隔离条件。
//// 校验口径对齐 FaultAreaLoadSideSearcher.checkStopCondition：
//// 遥控失败 / 挂牌闭锁 / 非自动化(无终端) / 终端不在线 / 退运，任一命中即不可出票。
//// 台账查询失败时保守返回 false，避免为不可控设备生成无法执行的分闸票。
//func (s *faLoadTransferService) canRemoteIsolate(ctx context.Context, devId, devName string) bool {
//	// 1. 遥控失败设备
//	for _, failId := range s.controlFailDevIds {
//		if failId == devId {
//			log.Info("补充隔离跳过：开关为遥控失败设备", zap.String("devId", devId), zap.String("deviceName", devName))
//			return false
//		}
//	}
//
//	if s.yfkHttpClient == nil || s.yfkHttpClient.EquipmentService() == nil {
//		log.Warn("补充隔离跳过：设备服务未注入，无法确认可遥控性", zap.String("devId", devId))
//		return false
//	}
//	device, err := s.yfkHttpClient.EquipmentService().ListVo(ctx, devId)
//	if err != nil || device == nil {
//		log.Warn("补充隔离跳过：设备台账查询失败", zap.String("devId", devId), zap.Error(err))
//		return false
//	}
//
//	// 2. 挂牌闭锁（闭锁遥控/禁止分/禁止合，或牌类型在禁止隔离列表中）
//	if s.faBasicFunction != nil {
//		tagsMap := s.faBasicFunction.GetDeviceTagsByDeviceIds(ctx, []string{devId}, constant.REAL_TIME_STATE)
//		for _, tag := range tagsMap[devId] {
//			if tag == nil {
//				continue
//			}
//			if tag.LockRemoteControl == 1 || tag.LockOpening == 1 || tag.LockClosing == 1 {
//				log.Info("补充隔离跳过：挂牌具有闭锁属性",
//					zap.String("devId", devId), zap.String("deviceName", devName), zap.String("牌类型", tag.TypeName))
//				return false
//			}
//			if containsString(faTagList, tag.TypeName) {
//				log.Info("补充隔离跳过：挂牌在禁止隔离列表中",
//					zap.String("devId", devId), zap.String("deviceName", devName), zap.String("牌类型", tag.TypeName))
//				return false
//			}
//		}
//	}
//
//	// 3. 是否自动化开关（有上级终端 ParentMrid）
//	parentID := device.ParentMrid
//	if parentID == "" {
//		log.Info("补充隔离跳过：开关非自动化设备", zap.String("devId", devId), zap.String("deviceName", devName))
//		return false
//	}
//
//	// 4. 终端（二次设备）是否在线
//	if s.redisClientDB0 != nil {
//		val, rErr := s.redisClientDB0.Get(ctx, constant.FA_TERMINAL_ACTIVE+parentID).Result()
//		if rErr != nil || val == "0" {
//			log.Info("补充隔离跳过：开关终端不在线",
//				zap.String("devId", devId), zap.String("deviceName", devName), zap.String("终端", parentID))
//			return false
//		}
//	}
//
//	// 5. 退投运状态：OperationStatus!=1 时，本体与终端需至少一个已投运(DEBUGGED)
//	if device.OperationStatus != 1 {
//		parentDev, pErr := s.yfkHttpClient.EquipmentService().ListVo(ctx, parentID)
//		if pErr != nil || parentDev == nil {
//			log.Warn("补充隔离跳过：父设备台账查询失败",
//				zap.String("devId", devId), zap.String("父设备", parentID), zap.Error(pErr))
//			return false
//		}
//		if device.DebugState != putdevstatus && parentDev.DebugState != putdevstatus {
//			log.Info("补充隔离跳过：开关设备已退运",
//				zap.String("devId", devId), zap.String("deviceName", devName))
//			return false
//		}
//	}
//
//	return true
//}

func (s *faLoadTransferService) MakeFaultInsulate(ctx context.Context, faLoadTransferDto *api.FaLoadTransferDTO,
	mapRouteBlock map[int]*dto.RouteAndBlock, graphFaData *graphapi.GraphFaData,
	faultAreaAllDevIds map[string]struct{}, allFeedSwitchDTOMap map[string]*graphapi.SwitchDTO) error {

	faultId := faLoadTransferDto.FaultId
	tripDevId := faLoadTransferDto.TripDevID
	feederId := faLoadTransferDto.FeederID
	_ = faLoadTransferDto.GraphID

	log.Infof("开始编制故障隔离操作票,faultId:%s,tripDevId:%s", faultId, tripDevId)

	// 1. 获取操作版本号
	maxIsolationVersion, err := s.faBasicFunction.GetNextOperationVersion(ctx, faultId, enums.ProcessTypeFaultIsolation, s.operationRepo)
	if err != nil {
		log.Error("获取隔离操作版本号失败", zap.Error(err))
		return errors.WithCode(code.ErrBusinessCode, "获取隔离操作版本号失败: %v", err)
	}

	// 2. 遍历转供块，区分电源侧和负荷侧隔离设备
	powerSideInsulate := make(map[string]struct{}) // 电源侧隔离设备
	loadSideInsulate := make(map[string]struct{})  // 负荷侧隔离设备

	for blockNo, routeAndBlock := range mapRouteBlock {
		//setRouteEquip := routeAndBlock.RouteEquipIds
		//_ = routeAndBlock.BlockEquipIds // 原Java中提取但未使用
		mapRouteInfo := routeAndBlock.MapRouteInfo
		setInsEquip := routeAndBlock.InsEquipIds

		//if len(setRouteEquip) == 0 {
		//	continue
		//}

		// 判断是否存在电源侧转供路径
		hasPowerSideRoute := false
		for _, routeInfo := range mapRouteInfo {
			if routeInfo != nil && routeInfo.NDgFlag == 1 {
				// NDgFlag=1 表示电源侧转供路径
				hasPowerSideRoute = true
				break
			}
		}

		if hasPowerSideRoute {
			// 电源侧转供块，隔离设备加入电源侧集合
			for id := range setInsEquip {
				powerSideInsulate[id] = struct{}{}
			}
			log.Info("转供块为电源侧转供", zap.Int("blockNo", blockNo), zap.Any("insEquip", setInsEquip))
		} else {
			// 负荷侧转供块，隔离设备加入负荷侧集合
			for id := range setInsEquip {
				loadSideInsulate[id] = struct{}{}
			}
			log.Info("转供块为负荷侧转供", zap.Int("blockNo", blockNo), zap.Any("insEquip", setInsEquip))
		}
	}

	// 2.1 故障隔离(NReqKind=1)：补充未被拓扑搜索覆盖的故障区间临界开关。
	// 拓扑搜索从外侧负荷区出发，撞到外层边界(如7405/7406)即停，夹在其间的临界开关(如DL10)
	// 不会进入任何块的 InsEquipIds，导致故障区间边界隔离不完整。此处按临界开关集合补齐。
	// 仅对故障隔离生效，负荷转供的隔离范围仍由转供块决定。
	//if faLoadTransferDto.NReqKind == 1 {
	//	for devId := range s.faultAreaCriticalDevIds {
	//		if devId == "" || devId == tripDevId {
	//			continue
	//		}
	//		// 已在电源侧/负荷侧集合中的不重复添加
	//		if _, ok := powerSideInsulate[devId]; ok {
	//			continue
	//		}
	//		if _, ok := loadSideInsulate[devId]; ok {
	//			continue
	//		}
	//		// 仅补充可操作的开关类设备（断路器/负荷开关），与 conchk 记录隔离开关的类型口径一致
	//		switchDTO := s.graphFaData.Nodes[devId]
	//		if switchDTO == nil {
	//			continue
	//		}
	//		if switchDTO.Type != constant.EQUIPMENT_BK && switchDTO.Type != constant.EQUIPMENT_SW {
	//			continue
	//		}
	//		// 可遥控性校验：非自动化/终端离线/退运/挂牌闭锁/遥控失败的开关不得出票，
	//		// 否则会生成无法执行的分闸票。校验口径与 FaultAreaLoadSideSearcher.checkStopCondition 一致。
	//		if !s.canRemoteIsolate(ctx, devId, switchDTO.Name) {
	//			continue
	//		}
	//		loadSideInsulate[devId] = struct{}{}
	//		log.Info("补充故障区间临界开关至隔离集合",
	//			zap.String("devId", devId), zap.String("deviceName", switchDTO.Name))
	//	}
	//}

	// 3. 生成隔离操作票列表
	var allOperations []*api.Operation
	groupId := 1

	// 3.1 生成电源侧隔离操作票
	for devId := range powerSideInsulate {
		// 检查设备当前状态，如果已分闸则跳过；设备不在映射中时中断
		feedSwitch, ok := allFeedSwitchDTOMap[devId]
		if !ok || feedSwitch == nil {
			log.Error("设备不在馈线开关映射中，中断隔离操作票编制", zap.String("devId", devId))
			return errors.WithCode(code.ErrBusinessCode, "设备[%s]不在馈线开关映射中", devId)
		}
		if feedSwitch.IsOpen {
			log.Info("设备已处于分闸状态，跳过", zap.String("devId", devId))
			continue
		}

		groupId++
		switchDTO := s.graphFaData.Nodes[devId]
		if switchDTO == nil {
			log.Warn("设备未找到，跳过", zap.String("devId", devId))
			continue
		}

		// 判断是否在初始排除设备中（相关逻辑已注释）
		//_ = isInitialRemoveEquip(devId, faultAreaAllDevIds)

		// 构建操作票
		operation := &api.Operation{
			OperationID:       strings.ReplaceAll(uuid.NewString(), "-", ""),
			FaultID:           faultId,
			DeviceID:          devId,
			DeviceName:        switchDTO.Name,
			MainType:          switchDTO.Type,
			SubType:           switchDTO.PsrTypeID,
			OperateContent:    enums.OperateContentOpen, // 分闸操作
			OperateArea:       enums.OperateAreaFaultUpIsolation,
			IntervalType:      enums.IntervalTypePowerSide, // 电源侧
			FeederID:          feederId,
			ProcessType:       enums.ProcessTypeFaultIsolation,
			OperationVersion:  maxIsolationVersion,
			OperateResult:     enums.OperateResultUnExecute,            // 未执行
			TransferBlockNo:   getBlockNoByDevId(devId, mapRouteBlock), // 转供块编号
			BlockOperationSeq: groupId,                                 // 转供块内操作序号
		}

		// 设置操作票属性（主隔离/最大隔离）
		// if isInInitialRemove {
		//     operation.TicketProp = TicketPropOperMainIns
		// } else {
		//     operation.TicketProp = TicketPropOperMainMaxIns
		// }

		allOperations = append(allOperations, operation)
		log.Info("电源侧隔离操作票", zap.Int("groupId", groupId), zap.String("devId", devId), zap.String("deviceName", switchDTO.Name))
	}

	// 3.2 生成负荷侧隔离操作票
	for devId := range loadSideInsulate {
		// 检查设备当前状态，如果已分闸则跳过；设备不在映射中时中断
		feedSwitch, ok := allFeedSwitchDTOMap[devId]
		if !ok || feedSwitch == nil {
			log.Error("设备不在馈线开关映射中，中断隔离操作票编制", zap.String("devId", devId))
			return errors.WithCode(code.ErrBusinessCode, "设备[%s]不在馈线开关映射中", devId)
		}
		if feedSwitch.IsOpen {
			log.Info("设备已处于分闸状态，跳过", zap.String("devId", devId))
			continue
		}

		groupId++
		switchDTO := s.graphFaData.Nodes[devId]
		if switchDTO == nil {
			log.Warn("设备未找到，跳过", zap.String("devId", devId))
			continue
		}

		// 判断是否在初始排除设备中
		//_ = isInitialRemoveEquip(devId, faultAreaAllDevIds)

		// 构建操作票
		operation := &api.Operation{
			OperationID:         strings.ReplaceAll(uuid.NewString(), "-", ""),
			FaultID:             faultId,
			DeviceID:            devId,
			DeviceName:          switchDTO.Name,
			MainType:            switchDTO.Type,
			SubType:             switchDTO.PsrTypeID,
			OperateContent:      enums.OperateContentOpen, // 分闸操作
			OperateArea:         enums.OperateAreaFaultDownIsolation,
			IntervalType:        enums.IntervalTypeLoadSide, // 负荷侧
			FeederID:            feederId,
			ProcessType:         enums.ProcessTypeFaultIsolation,
			OperationVersion:    maxIsolationVersion,
			OperateResult:       enums.OperateResultUnExecute,            // 未执行
			TransferBlockNo:     getBlockNoByDevId(devId, mapRouteBlock), // 转供块编号
			BlockOperationSeq:   groupId,                                 // 转供块内操作序号
			BlockSchemeSelected: 1,
		}

		// 设置操作票属性
		// if isInInitialRemove {
		//     operation.TicketProp = TicketPropEnumOperLoadIns  // 负荷侧隔离
		// } else {
		//     operation.TicketProp = TicketPropEnumOperLoadMaxIns  // 负荷侧最大隔离
		// }

		allOperations = append(allOperations, operation)
		log.Info("负荷侧隔离操作票", zap.Int("groupId", groupId), zap.String("devId", devId), zap.String("deviceName", switchDTO.Name))
	}

	// 4. 批量保存操作票到数据库
	if len(allOperations) > 0 {
		if err := s.operationRepo.SaveBatch(ctx, allOperations); err != nil {
			log.Error("批量保存操作票失败", zap.Int("count", len(allOperations)), zap.Error(err))
			return errors.WithCode(code.ErrBusinessCode, "批量保存隔离操作票失败: %v", err)
		}
		log.Infof("批量保存操作票成功,共:%d条", len(allOperations))
	} else {
		log.Warnf("无需要隔离的设备，操作票为空")
	}
	return nil
}

// getBlockNoByDevId 根据设备ID获取所在转供块编号
func getBlockNoByDevId(devId string, mapRouteBlock map[int]*dto.RouteAndBlock) int {
	for blockNo, routeAndBlock := range mapRouteBlock {
		if _, ok := routeAndBlock.InsEquipIds[devId]; ok {
			v := blockNo
			return v
		}
	}
	return 0
}

func (s *faLoadTransferService) ExecuteLoadTransferCalc(ctx context.Context, faLoadTransferDto *api.FaLoadTransferDTO,
	mapRouteBlock map[int]*dto.RouteAndBlock,
	allFeedSwitchDTOMap map[string]*graphapi.SwitchDTO) error {

	log.Info("开始执行负荷转供计算")

	nReqKind := faLoadTransferDto.NReqKind
	transBlockNo := 0 // 负荷侧转供块计数器

	for blockNo, routeAndBlock := range mapRouteBlock {
		setRouteEquip := routeAndBlock.RouteEquipIds
		mapRouteInfo := routeAndBlock.MapRouteInfo

		if len(setRouteEquip) == 0 {
			log.Warn("转供块无转供路径，跳过", zap.Any("blockNo", blockNo))
			continue
		}

		hasPowerSideRoute := false
		if len(mapRouteInfo) > 0 {
			for _, routeInfo := range mapRouteInfo {
				if routeInfo != nil && routeInfo.NDgFlag == 1 {
					hasPowerSideRoute = true
					break
				}
			}
		}

		// 根据请求类型判断是否执行该转供块
		shouldExecute := false
		if nReqKind == 2 && hasPowerSideRoute {
			// 请求类型2：只执行电源侧转供
			shouldExecute = true
			log.Info("转供块为电源侧转供，执行转供计算", zap.Any("blockNo", blockNo))
		} else if nReqKind == 3 {
			// 请求类型3：执行所有转供块
			shouldExecute = true
			log.Info("转供块执行转供计算（请求类型3）", zap.Any("blockNo", blockNo))
		} else if nReqKind == 4 || nReqKind == 5 {
			// 请求类型4/5：执行所有转供块
			shouldExecute = true
			log.Info("转供块执行转供计算", zap.Any("blockNo", blockNo), zap.Any("nReqKind", nReqKind))
		}

		if shouldExecute {
			if _, err := s.SingleAreaTransferCalc(ctx, faLoadTransferDto, routeAndBlock, allFeedSwitchDTOMap, transBlockNo); err != nil {
				return err
			}
			transBlockNo++
		}
	}

	log.Info("负荷转供计算完成", zap.Int("count", len(mapRouteBlock)))
	return nil
}

func (s *faLoadTransferService) SingleAreaTransferCalc(ctx context.Context, faLoadTransferDto *api.FaLoadTransferDTO,
	routeAndBlock *dto.RouteAndBlock,
	allFeedSwitchDTOMap map[string]*graphapi.SwitchDTO, transBlockNo int) (bool, error) {

	mapMinBlockInfo := make(map[int]*dto.BlockInfo)
	mapDevIdBlockCon := make(map[string]int)
	setBlockEquip := routeAndBlock.BlockEquipIds
	mapRouteInfo := routeAndBlock.MapRouteInfo
	faultId := faLoadTransferDto.FaultId
	tripDevId := faLoadTransferDto.TripDevID

	redisClient := s.redisClientDB1
	areaMinBlockInfo(setBlockEquip, mapMinBlockInfo, mapDevIdBlockCon, routeAndBlock)

	if len(mapMinBlockInfo) > 0 {
		majorUserCount := 0
		userCount := 0
		publicPtNums := 0
		privatePtNums := 0
		// 转供块重要用户信息做成 / 转供块用户数据统计
		for _, blockInfo := range mapMinBlockInfo {
			blockEquipIds := blockInfo.MinBlockEquipIds
			for strDevId := range blockEquipIds {
				switchDTO := allFeedSwitchDTOMap[strDevId]
				if switchDTO != nil && switchDTO.Type == constant.EQUIPMENT_PT {
					userCount++
					// 用户级别<=1时认为是重要用户（简化处理，实际应从设备属性获取）
					majorUserCount++
					// 转供下游专变和公变数量统计
					if strings.Contains(switchDTO.Name, "公变") {
						publicPtNums++
					} else if strings.Contains(switchDTO.Name, "专变") {
						privatePtNums++
					}
				}
			}
			blockInfo.UserCount = userCount
			blockInfo.MajorUserCount = majorUserCount
			blockInfo.PublicPtNums = publicPtNums
			blockInfo.PrivatePtNums = privatePtNums
		}

		strRouteDevId := ""
		fmaxfdryb := 0.0
		strRoutedevid := make(map[string]struct{})

		priority := -1
		isTripEqpId := false
		strTripEqpId := ""

		routelinkTransferAreaPlanNoMap := make(map[string]string)
		routelinkNamePlanNoMap := make(map[string]string)
		schemeSetKey := fmt.Sprintf("FA_LOAD_TRANSFER_SCHEME:%s", faultId)
		loadTransferAnalysisDTOMap := make(map[string]*api.LoadTransferAnalysisDTO)

		for strRutDevId, routeInfo := range mapRouteInfo {
			ffdryb := routeInfo.Ffdryb
			fblkfuk := routeInfo.Fblockfuk
			ndgflg := routeInfo.NDgFlag

			// 将转供方案写入Redis，key格式：FA_LOAD_TRANSFER_SCHEME:planNo
			redisKey := fmt.Sprintf("FA_LOAD_TRANSFER_SCHEME:%s", uuid.New().String())
			loadTransferAnalysisDTO := &api.LoadTransferAnalysisDTO{}

			// 序号
			loadTransferAnalysisDTO.SeqNo = redisKey
			loadTransferAnalysisDTO.FaultId = faultId

			// 转出负荷
			loadTransferAnalysisDTO.TransferLoad = fblkfuk

			// 联络开关
			tieSwitch := allFeedSwitchDTOMap[strRutDevId]
			if tieSwitch != nil {
				loadTransferAnalysisDTO.TieSwitch = tieSwitch.Name
				routelinkNamePlanNoMap[loadTransferAnalysisDTO.SeqNo] = tieSwitch.ID
			}

			// 配电线（转代线路）
			loadTransferAnalysisDTO.FeederName = faLoadTransferDto.FeederName

			// 当前负载率 = 当前电流 / 最大允许电流 * 100
			fcurfuk := routeInfo.Fcurfuk       // 当前电流
			ffdrMaxCur := routeInfo.FfdrMaxCur // 最大允许电流
			if ffdrMaxCur > 0 {
				loadTransferAnalysisDTO.CurrentLoadRate = math.Round((fcurfuk/ffdrMaxCur)*100*100) / 100
			}

			// 转供后负载率 = (当前电流 + 转供块负荷) / 最大允许电流 * 100
			afterLoad := fcurfuk + fblkfuk // 转供后负荷
			if ffdrMaxCur > 0 {
				loadTransferAnalysisDTO.AfterTransferLoadRate = math.Round((afterLoad/ffdrMaxCur)*100*100) / 100
			}

			// 是否允许环网（根据 NDgFlag 判断：1=电源侧不允许环网，0=负荷侧可能允许）
			loadTransferAnalysisDTO.AllowLoopNetwork = routeInfo.NDgFlag == 0
			loadTransferAnalysisDTO.IsLoadSplitter = false
			// 转供用户数（从块设备中统计配变数量）
			loadTransferAnalysisDTO.TransferUserCount = userCount
			// 转供公变/专变数量
			loadTransferAnalysisDTO.PublicPtNums = publicPtNums
			loadTransferAnalysisDTO.PrivatePtNums = privatePtNums

			loadTransferAnalysisDTO.ReplacementFeeder = routeInfo.StrFeederName
			// 设置方案编号
			loadTransferAnalysisDTO.TransferAreaNo = routeAndBlock.BlockNo // 转供区域编号

			loadTransferAnalysisDTO.IsSelected = false // 默认未选择
			// 变电站名称
			loadTransferAnalysisDTO.SubstationName = faLoadTransferDto.StationName
			loadTransferAnalysisDTOMap[redisKey] = loadTransferAnalysisDTO

			if ffdryb > fblkfuk && (ffdryb > fmaxfdryb || ndgflg == 1) {
				myPRIORITY := 1
				if obj, ok := s.transferLinePriorityMap[routeInfo.StrFeederId]; ok && obj != nil {
					myPRIORITY = obj.Priority
				}

				boolFaCheck := s.FaCheck(strRutDevId, routeInfo.StrSourceFeederId, routeInfo.StrRutDgDevId, faLoadTransferDto)

				if myPRIORITY != 0 && boolFaCheck {
					routelinkTransferAreaPlanNoMap[strRutDevId] = loadTransferAnalysisDTO.SeqNo
					strRoutedevid[strRutDevId] = struct{}{}
					if myPRIORITY >= priority {
						strRouteDevId = strRutDevId
						priority = myPRIORITY
						loadTransferAnalysisDTO.TransferAreaPlanNo = uuid.New().String()
					}
				}

				if strRutDevId == tripDevId && boolFaCheck {
					isTripEqpId = true
					strTripEqpId = strRutDevId
				}
			}
		}

		if isTripEqpId {
			strRouteDevId = strTripEqpId
		}

		transferAreaEquipIds := make(map[string]struct{})
		for id := range routeAndBlock.InsEquipIds {
			transferAreaEquipIds[id] = struct{}{}
		}
		equipNames := make(map[string]struct{})
		for id := range strRoutedevid {
			transferAreaEquipIds[id] = struct{}{}
		}
		for equipId := range transferAreaEquipIds {
			switchDTO := allFeedSwitchDTOMap[equipId]
			if switchDTO != nil {
				if switchDTO.Name == "" {
					equipmentInfo, err := s.yfkHttpClient.EquipmentService().ListVo(ctx, equipId)
					if err != nil || equipmentInfo == nil {
						log.Error("设备信息获取失败，中断转供计算", zap.String("equipId", equipId), zap.Error(err))
						return false, errors.WithCode(code.ErrBusinessCode, "获取设备[%s]信息失败", equipId)
					}
					equipNames[equipmentInfo.Name] = struct{}{}
				} else {
					equipNames[switchDTO.Name] = struct{}{}
				}
			} else {
				// 如果找不到设备信息，使用设备ID作为名称
				equipNames[equipId] = struct{}{}
			}
		}
		equipNamesSlice := make([]string, 0, len(equipNames))
		for name := range equipNames {
			equipNamesSlice = append(equipNamesSlice, name)
		}
		equipNamesStr := strings.Join(equipNamesSlice, ",") + "之间"
		routeAndBlock.PendingTransferAreaDesc = equipNamesStr
		// 转供区域描述
		// 为Map中的所有LoadTransferAnalysisDTO设置转供区域描述
		for _, loadTransferAnalysisDTO := range loadTransferAnalysisDTOMap {
			loadTransferAnalysisDTO.TransferArea = equipNamesStr
			loadTransferAnalysisDTO.PendingTransferArea = equipNamesStr

			if strRouteDevId != "" {
				if seqDevId, ok := routelinkNamePlanNoMap[loadTransferAnalysisDTO.SeqNo]; ok && seqDevId == strRouteDevId {
					loadTransferAnalysisDTO.IsSelected = true
				}
			}
		}

		if strRouteDevId == "" {
			log.Info("无满足条件的单条转供设备")
			s.isDelayRetry = true
			if s.isDelayRetry {
				singleBlockMap := map[int]*dto.RouteAndBlock{routeAndBlock.BlockNo: routeAndBlock}
				if insulateErr := s.MakeFaultInsulate(ctx, faLoadTransferDto, singleBlockMap, s.graphFaData, s.faultAreaAllDevIds, s.allFeederSwitchDTOMap); insulateErr != nil {
					log.Error("延迟重试编制故障隔离操作票失败", zap.String("faultId", faultId), zap.Error(insulateErr))
				}
				faultRecordTable, tblErr := s.faBasicFunction.GetSingleFaultRecordTable(faultId)
				if tblErr != nil {
					faultRecordTable = nil
				}
				if faultRecordTable == nil {
					log.Error("无故障记录", zap.String("faultId", faultId))
					return false, errors.WithCode(code.ErrBusinessCode, "故障记录[%s]不存在", faultId)
				}
				success := faultRecordTable.ZiyuSuccess != 1
				if success {
					// 当前毫秒 +30秒
					nextRetryTime := time.Now().UnixMilli() + 30000
					redisClient.ZAdd(ctx, constant.FA_LOAD_TRANSFER_DELAY_RETRY, redis.Z{
						Score:  float64(nextRetryTime),
						Member: faultId,
					})
					log.Info("进行转供设备延迟重试")
				} else {
					redisClient.ZRem(ctx, constant.FA_LOAD_TRANSFER_DELAY_RETRY, faultId)
					log.Info("转供设备延迟重试次数达到上限，进行故障记录")
				}
				return true, nil
			}
			if len(mapRouteInfo) >= 2 {
				powerSourceIds := make(map[string]struct{})
				distinctPowerSourceMap := make(map[string]*dto.RouteInfo)
				totalFfdryb := 0.0
				for strRutDevId, routeInfo := range mapRouteInfo {
					if routeInfo == nil || routeInfo.StrRutDgDevId == "" {
						continue
					}
					boolFaCheck := s.FaCheck(strRutDevId, routeInfo.StrSourceFeederId, routeInfo.StrRutDgDevId, faLoadTransferDto)
					if !boolFaCheck {
						continue
					}
					powerSourceId := routeInfo.StrRutDgDevId
					if _, ok := powerSourceIds[powerSourceId]; !ok {
						powerSourceIds[powerSourceId] = struct{}{}
						distinctPowerSourceMap[powerSourceId] = routeInfo
						// 累加预备力
						totalFfdryb += routeInfo.Ffdryb
					}
				}
				if len(powerSourceIds) >= 2 {
					insEquipId := ""
					for id := range routeAndBlock.InsEquipIds {
						insEquipId = id
						break
					}
					log.Info("转供路径数量、去重后电源点数量、总预备力满足拆分条件，开始执行最小转供块拆分",
						zap.Int("转供路径数量", len(mapRouteInfo)),
						zap.Int("电源点数量", len(powerSourceIds)),
						zap.Float64("总预备力", totalFfdryb))

					allSwitches := make(map[*graphapi.SwitchDTO]struct{})
					for _, sw := range allFeedSwitchDTOMap {
						if sw != nil {
							allSwitches[sw] = struct{}{}
						}
					}
					rutBlockArls := s.RutBlockArl(ctx, routeAndBlock, s.graphFaData, allSwitches, insEquipId)
					log.Info("最小转供块拆分完成", zap.Int("最小转供块数量", len(rutBlockArls)))

					if len(rutBlockArls) > 0 {
						setTransferPathIdsForBlocks(distinctPowerSourceMap, rutBlockArls)
						s.MultiPathLoadDistribution(ctx, rutBlockArls, distinctPowerSourceMap, routeAndBlock,
							allFeedSwitchDTOMap, faLoadTransferDto, transBlockNo)
					}
				} else {
					log.Info("电源点数量不足，不满足拆分条件", zap.Int("电源点数量", len(powerSourceIds)))
				}
			} else {
				log.Info("转供路径数量不足，不满足拆分条件", zap.Int("转供路径数量", len(mapRouteInfo)))
			}
			return true, nil
		}

		// 遍历Map并写入Redis
		for key, loadTransferAnalysisDTO := range loadTransferAnalysisDTOMap {
			dtoBytes, err := json.Marshal(loadTransferAnalysisDTO)
			if err != nil {
				log.Error("转供方案序列化失败", zap.String("key", key), zap.Error(err))
				continue
			}
			if err := redisClient.Set(ctx, key, dtoBytes, 0).Err(); err != nil {
				log.Error("转供方案写入Redis失败", zap.String("key", key), zap.Error(err))
				continue
			}
			redisClient.SAdd(ctx, schemeSetKey, key)
			log.Info("转供方案已写入Redis", zap.String("key", key))
		}
		log.Info("可转供设备可进行负荷转供", zap.Any("devices", strRoutedevid))

		var operations []*api.Operation
		for routeDevId := range strRoutedevid {
			isSelect := 0
			if routeDevId == strRouteDevId {
				isSelect = 1
			}

			ops, err := s.MakeOperateTicket(ctx, faLoadTransferDto, routeAndBlock, allFeedSwitchDTOMap, isSelect,
				routelinkTransferAreaPlanNoMap[routeDevId], routeDevId)
			if err != nil {
				return false, err
			}
			operations = append(operations, ops...)
		}
		if err := s.SendOperateTicket(ctx, faLoadTransferDto, routeAndBlock, allFeedSwitchDTOMap, operations); err != nil {
			return false, err
		}
	}
	return true, nil
}

func areaMinBlockInfo(setBlockEquip map[string]struct{},
	mapMinBlockInfo map[int]*dto.BlockInfo,
	mapDevIdBlockCon map[string]int,
	routeAndBlock *dto.RouteAndBlock) {

	blockInfo := dto.NewBlockInfo()
	blockInfo.BlockNo = 1
	blockInfo.TransferFlag = 1 // 未计算状态
	for id := range setBlockEquip {
		blockInfo.MinBlockEquipIds[id] = struct{}{}
	}
	blockInfo.FinalTransferRouteDevId = "" // 初始为空，后续分配时填充
	for id := range routeAndBlock.RouteEquipIds {
		blockInfo.MinRouteEquipIds[id] = struct{}{}
	} // 联络开关
	blockInfo.UserCount = 0                                         // 用户数，需要从设备信息中获取
	blockInfo.MajorUserCount = 0                                    // 重要用户数，需要从设备信息中获取
	blockInfo.MinBlockLoad = routeAndBlock.Fblockfuk                // 块负荷
	blockInfo.TransferRouteCount = len(routeAndBlock.RouteEquipIds) // 转供的路径数
	for id := range routeAndBlock.RouteEquipIds {
		blockInfo.TransferRouteDevIds[id] = struct{}{}
	} // 转供的路径key
	// 排除的路径key，初始为空（NewBlockInfo 已初始化）

	mapMinBlockInfo[1] = blockInfo

	// 建立设备到块的映射
	for devId := range setBlockEquip {
		mapDevIdBlockCon[devId] = 1
	}
}

func (s *faLoadTransferService) FaCheck(routeDevId, StrSourceFeederId, strRutDgDevId string, faLoadTransferDto *api.FaLoadTransferDTO) bool {
	//if lockedFaultId, ok := s.lockedFeedFaultMap[StrSourceFeederId]; ok && lockedFaultId != faLoadTransferDto.FaultId {
	//	s.isDelayRetry = true
	//	return false
	//}
	//switchDTO := s.allFeedSwitchDTOMap[strRutDgDevId]
	//if switchDTO != nil && switchDTO.IsOpen && routeDevId != strRutDgDevId {
	//	slog.Info("设备为分闸不作为转供电源点，该方向停止搜索", "devId", strRutDgDevId, "isOpen", switchDTO.IsOpen)
	//	return false
	//}
	return true
}

func (s *faLoadTransferService) RutBlockArl(ctx context.Context, routeAndBlock *dto.RouteAndBlock,
	graphFaData *graphapi.GraphFaData,
	allSwitches map[*graphapi.SwitchDTO]struct{},
	startIsolateDevId string) []*dto.MinTransferBlock {

	var blocks []*dto.MinTransferBlock

	// 参数校验
	if routeAndBlock == nil || graphFaData == nil || allSwitches == nil || startIsolateDevId == "" {
		log.Warn("转供块分配参数不完整，跳过拆分")
		return blocks
	}

	blockEquipIds := routeAndBlock.BlockEquipIds
	if len(blockEquipIds) == 0 {
		log.Warn("转供块设备为空，跳过拆分")
		return blocks
	}

	// 检查起始设备是否在转供块内
	if _, ok := blockEquipIds[startIsolateDevId]; !ok {
		log.Warn("起始设备不在转供块设备集合中", zap.String("startIsolateDevId", startIsolateDevId))
		return blocks
	}

	// 构建设备ID -> SwitchDTO 映射
	switchMap := make(map[string]*graphapi.SwitchDTO)
	for sw := range allSwitches {
		if sw != nil && sw.ID != "" {
			if _, exists := switchMap[sw.ID]; !exists {
				switchMap[sw.ID] = sw
			}
		}
	}

	rawAdj := graphFaData.AdjacencyMap

	// 联络开关集合
	tieSwitchIds := routeAndBlock.RouteEquipIds
	if tieSwitchIds == nil {
		tieSwitchIds = make(map[string]struct{})
	}

	processedSources := make(map[string]struct{})

	queue := []string{startIsolateDevId}

	blockNo := 1

	for len(queue) > 0 {
		powerSourceId := queue[0]
		queue = queue[1:]

		if _, ok := processedSources[powerSourceId]; ok {
			continue
		}
		if _, ok := blockEquipIds[powerSourceId]; !ok {
			continue
		}
		processedSources[powerSourceId] = struct{}{}

		result := collectBlockDevicesDownstream(
			powerSourceId, blockEquipIds, rawAdj, switchMap)

		if len(result.Devices) == 0 {
			log.Debug("电源侧未收集到任何设备，跳过", zap.String("powerSourceId", powerSourceId))
			continue
		}

		hasLoadDevice := false
		for devId := range result.Devices {
			sw := switchMap[devId]
			if sw != nil && (sw.Type == constant.EQUIPMENT_LS || sw.Type == constant.EQUIPMENT_BS || sw.Type == constant.EQUIPMENT_PT) {
				hasLoadDevice = true
				break
			}
		}

		if !hasLoadDevice {
			log.Debug("电源侧收集的设备中没有负荷设备（LS/BS/PT），跳过", zap.String("powerSourceId", powerSourceId))
			continue
		}

		block := &dto.MinTransferBlock{}
		block.BlockNo = blockNo
		blockNo++
		block.PowerSourceDevice = powerSourceId
		block.Devices = result.Devices
		block.LoadSideDevices = result.BoundarySwitches

		boundary := make(map[string]struct{})
		boundary[powerSourceId] = struct{}{}
		for devId := range result.BoundarySwitches {
			boundary[devId] = struct{}{}
		}
		block.BoundaryDevices = boundary

		hasTie := false
		for devId := range result.BoundarySwitches {
			if _, ok := tieSwitchIds[devId]; ok {
				hasTie = true
				break
			}
		}
		block.HasTieSwitch = hasTie
		if hasTie {
			tieId := ""
			for devId := range result.BoundarySwitches {
				if _, ok := tieSwitchIds[devId]; ok {
					tieId = devId
					break
				}
			}
			block.TieSwitchId = tieId
		}

		// 计算块负荷
		blockLoad := s.CalculateBlockLoad(ctx, result.Devices, switchMap)
		block.BlockLoad = blockLoad

		blocks = append(blocks, block)
		log.Info("拆分出最小转供块",
			zap.Int("块编号", block.BlockNo),
			zap.String("电源侧", powerSourceId),
			zap.Int("设备数", len(result.Devices)),
			zap.Float64("负荷kW", float64(blockLoad)),
			zap.Any("负荷侧边界", result.BoundarySwitches))

		// 将边界开关加入队列，作为下一块的电源侧
		for nextSource := range result.BoundarySwitches {
			if _, ok := processedSources[nextSource]; !ok {
				if _, ok := blockEquipIds[nextSource]; ok {
					queue = append(queue, nextSource)
				}
			}
		}
	}

	powerSourceToBlockMap := make(map[string]*dto.MinTransferBlock)
	for _, block := range blocks {
		psId := block.PowerSourceDevice
		if psId != "" {
			powerSourceToBlockMap[psId] = block
		}
	}

	devParentMap := make(map[string]string)
	for key, value := range graphFaData.ParentMap {
		if key != "" && value != "" {
			devParentMap[key] = value
		}
	}

	for _, block := range blocks {
		powerSourceId := block.PowerSourceDevice
		if powerSourceId == "" {
			continue
		}

		parentDevId := devParentMap[powerSourceId]
		if parentDevId == "" {
			continue
		}

		parentBlock := powerSourceToBlockMap[parentDevId]
		if parentBlock != nil && parentBlock != block {
			block.ParentBlock = parentBlock
			block.PrevBlock = parentBlock
			parentBlock.ChildrenBlocks = append(parentBlock.ChildrenBlocks, block)
			log.Debug("块的父块设置完成",
				zap.Int("块编号", block.BlockNo),
				zap.Int("父块编号", parentBlock.BlockNo))
		}
	}

	log.Info("最小转供块拆分完成", zap.Int("块数量", len(blocks)))
	return blocks
}

func collectBlockDevicesDownstream(
	startSwitchId string,
	blockEquipIds map[string]struct{},
	rawAdj map[string]map[string]struct{},
	switchMap map[string]*graphapi.SwitchDTO) *dto.BlockCollectResult {

	devices := make(map[string]struct{})
	boundarySwitches := make(map[string]struct{})
	visited := make(map[string]struct{})

	bfsQueue := []string{startSwitchId}

	for len(bfsQueue) > 0 {
		current := bfsQueue[0]
		bfsQueue = bfsQueue[1:]

		if _, ok := visited[current]; ok {
			continue
		}
		if _, ok := blockEquipIds[current]; !ok {
			continue
		}
		visited[current] = struct{}{}

		isSwitch := isSwitchDevice(current, switchMap)
		isStart := current == startSwitchId

		childIDs, hasChildren := rawAdj[current]
		hasValidDownstream := false
		if hasChildren {
			for childID := range childIDs {
				// 判断下游设备是否在闭锁集合内
				if _, ok := blockEquipIds[childID]; ok {
					hasValidDownstream = true
					break
				}
			}
		}

		if (isSwitch && !isStart) || !hasValidDownstream {
			devices[current] = struct{}{}
			if isSwitch {
				boundarySwitches[current] = struct{}{}
			}
			continue
		}

		devices[current] = struct{}{}
		// 遍历下游ID，符合条件加入队列
		for childID := range childIDs {
			_, visitedOk := visited[childID]
			_, blockOk := blockEquipIds[childID]
			if !visitedOk && blockOk {
				bfsQueue = append(bfsQueue, childID)
			}
		}
	}

	return &dto.BlockCollectResult{
		Devices:          devices,
		BoundarySwitches: boundarySwitches,
	}
}

func isSwitchDevice(devId string, switchMap map[string]*graphapi.SwitchDTO) bool {
	sw := switchMap[devId]
	return sw != nil && (sw.Type == constant.EQUIPMENT_BK || sw.Type == constant.EQUIPMENT_SW)
}

func setTransferPathIdsForBlocks(mapRouteInfo map[string]*dto.RouteInfo,
	rutBlockArls []*dto.MinTransferBlock) {

	if len(mapRouteInfo) == 0 || len(rutBlockArls) == 0 {
		return
	}

	log.Info("开始为最小转供块设置转供路径ID", zap.Int("联络开关数量", len(mapRouteInfo)))

	for _, block := range rutBlockArls {
		loadSideDevices := block.LoadSideDevices
		if len(loadSideDevices) == 0 {
			continue
		}
		for tieSwitchId := range mapRouteInfo {
			if _, ok := loadSideDevices[tieSwitchId]; ok {
				block.TransferPathId = tieSwitchId
				log.Info("为块设置转供路径ID",
					zap.Int("块编号", block.BlockNo),
					zap.String("tieSwitchId", tieSwitchId))
				break
			}
		}
	}
}

func (s *faLoadTransferService) MultiPathLoadDistribution(ctx context.Context, minTransferBlocks []*dto.MinTransferBlock,
	distinctPowerSourceMap map[string]*dto.RouteInfo,
	routeAndBlock *dto.RouteAndBlock,
	allFeedSwitchDTOMap map[string]*graphapi.SwitchDTO,
	faLoadTransferDto *api.FaLoadTransferDTO,
	transBlockNo int) {

	if len(minTransferBlocks) == 0 || len(distinctPowerSourceMap) == 0 {
		log.Warn("多路径负荷分配参数为空，跳过处理")
		return
	}

	pathCount := len(distinctPowerSourceMap)

	log.Info("开始多路径负荷分配",
		zap.Int("路径数", pathCount),
		zap.Int("最小转供块数", len(minTransferBlocks)))

	log.Info("多路径模式，执行三阶段负荷分配算法", zap.Int("pathCount", pathCount))
	s.ThreeStageLoadDistribution(ctx, minTransferBlocks, distinctPowerSourceMap,
		routeAndBlock, allFeedSwitchDTOMap, faLoadTransferDto, transBlockNo)
}

func (s *faLoadTransferService) ThreeStageLoadDistribution(ctx context.Context, minTransferBlocks []*dto.MinTransferBlock,
	distinctPowerSourceMap map[string]*dto.RouteInfo,
	routeAndBlock *dto.RouteAndBlock,
	allFeedSwitchDTOMap map[string]*graphapi.SwitchDTO,
	faLoadTransferDto *api.FaLoadTransferDTO,
	transBlockNo int) {

	if len(minTransferBlocks) == 0 || len(distinctPowerSourceMap) == 0 {
		log.Warn("三阶段负荷分配参数为空，跳过处理")
		return
	}

	log.Info("开始执行三阶段负荷分配算法",
		zap.Int("路径数", len(distinctPowerSourceMap)),
		zap.Int("最小转供块数", len(minTransferBlocks)))

	// 创建三阶段负荷分配适配器
	adapter := NewThreeStageLoadSplitterAdapter()

	// 执行负荷分配
	adapter.ExecuteLoadTransfer(
		minTransferBlocks,
		distinctPowerSourceMap,
		allFeedSwitchDTOMap,
		routeAndBlock,
		faLoadTransferDto,
		transBlockNo,
	)

	// 检查未分配块
	unallocatedBlocks := adapter.GetUnallocatedBlocks()
	if len(unallocatedBlocks) > 0 {
		unallocatedBlockNos := make([]int, 0, len(unallocatedBlocks))
		for _, b := range unallocatedBlocks {
			unallocatedBlockNos = append(unallocatedBlockNos, b.BlockNo)
		}
		log.Warn("三阶段负荷分配完成，仍有块未分配",
			zap.Int("未分配块数量", len(unallocatedBlocks)),
			zap.Ints("未分配块编号", unallocatedBlockNos))
	}

	distinctRutDevIdSourceMap := make(map[string]*dto.RouteInfo)
	for _, value := range distinctPowerSourceMap {
		distinctRutDevIdSourceMap[value.StrRutDevId] = value
	}

	s.GenerateAggregatedTransferSchemes(ctx, adapter, distinctRutDevIdSourceMap, routeAndBlock,
		allFeedSwitchDTOMap, faLoadTransferDto, transBlockNo)
}

func (s *faLoadTransferService) MakeOperateTicket(ctx context.Context, faLoadTransferDto *api.FaLoadTransferDTO,
	routeAndBlock *dto.RouteAndBlock,
	allFeedSwitchDTOMap map[string]*graphapi.SwitchDTO,
	isSelect int,
	blockSchemeNo string,
	routeDevId string) ([]*api.Operation, error) {

	var operations []*api.Operation
	faultId := faLoadTransferDto.FaultId
	feederId := faLoadTransferDto.FeederID
	transferBlockNo := routeAndBlock.BlockNo
	mapRouteInfo := routeAndBlock.MapRouteInfo
	setInsEquip := routeAndBlock.InsEquipIds

	routeInfo := mapRouteInfo[routeDevId]
	if routeInfo == nil {
		return operations, nil
	}

	nDgFlg := routeInfo.NDgFlag
	blockOperationSeq := 0 // 块内操作序号

	// 获取线路配置
	faultConfigParamDTO := &api.FaultConfigParamDTO{
		LineID: feederId,
	}
	lineCfg, err := s.faultLineConfigService.GetLineCfg(ctx, faultConfigParamDTO)
	// 对齐Java：线路配置缺失时中断编票
	if err != nil || lineCfg == nil {
		log.Error("获取线路配置失败，中断操作票编制", zap.Error(err), zap.Any("线路配置", lineCfg))
		return nil, errors.WithCode(code.ErrBusinessCode, "获取线路配置失败: %v", err)
	}

	// 1. 生成分闸操作票（隔离设备）- 先分闸
	for devId := range setInsEquip {
		if devId == "" {
			continue
		}

		switchDTO := allFeedSwitchDTOMap[devId]
		if switchDTO == nil {
			continue
		}

		// 检查设备当前状态，如果已分闸则跳过
		if switchDTO.IsOpen {
			log.Info("设备已处于分闸状态，跳过", zap.String("devId", devId))
			continue
		}

		// 判断操作票属性
		var operateArea enums.OperateAreaEnum
		var intervalType enums.IntervalTypeEnum
		if nDgFlg == 1 {
			// 电源侧转供
			intervalType = enums.IntervalTypePowerSide
			operateArea = enums.OperateAreaFaultUpIsolation
		} else {
			// 负荷侧转供
			intervalType = enums.IntervalTypeLoadSide
			operateArea = enums.OperateAreaFaultDownIsolation
		}

		blockOperationSeq++
		operation := &api.Operation{
			OperationID:         utils.NewUUID(),
			FaultID:             faultId,
			DeviceID:            devId,
			DeviceName:          switchDTO.Name,
			MainType:            switchDTO.Type,
			SubType:             switchDTO.PsrTypeID,
			OperateContent:      enums.OperateContentOpen,
			OperateArea:         operateArea,
			IntervalType:        intervalType,
			FeederID:            feederId,
			ProcessType:         enums.ProcessTypeFaultIsolation,
			OperationVersion:    0,
			ControlResults:      0,
			OperateResult:       enums.OperateResultUnExecute,
			TransferBlockNo:     transferBlockNo,
			BlockOperationSeq:   blockOperationSeq,
			BlockSchemeNo:       blockSchemeNo,
			BlockSchemeSelected: isSelect,
		}

		if lineCfg.FaStage == enums.FaultStageIsolateUpRecovery {
			if nDgFlg == 1 && transferBlockNo == 0 {
				operations = append(operations, operation)
			}
		}
		if lineCfg.FaStage == enums.FaultStageIsolateDownRecovery {
			if nDgFlg != 1 && transferBlockNo != 0 {
				operations = append(operations, operation)
			}
		}
		if lineCfg.FaStage == enums.FaultStageIsolateUpDownRecovery {
			operations = append(operations, operation)
		}

		log.Info("隔离操作票",
			zap.String("devId", devId),
			zap.String("deviceName", switchDTO.Name))
	}

	// 2. 生成合闸操作票（转供路径联络开关）- 后合闸
	tieSwitch := allFeedSwitchDTOMap[routeDevId]
	if tieSwitch != nil {
		// 检查设备当前状态，如果已合闸则跳过
		if !tieSwitch.IsOpen {
			log.Info("联络开关已处于合闸状态，跳过", zap.String("routeDevId", routeDevId))
		} else {
			var operateArea enums.OperateAreaEnum
			var intervalType enums.IntervalTypeEnum
			if nDgFlg == 1 {
				// 电源侧转供
				intervalType = enums.IntervalTypePowerSide
				operateArea = enums.OperateAreaFaultUpstream
			} else {
				// 负荷侧转供
				intervalType = enums.IntervalTypeLoadSide
				operateArea = enums.OperateAreaFaultDownstream
			}

			blockOperationSeq++
			operation := &api.Operation{
				OperationID:         utils.NewUUID(),
				FaultID:             faultId,
				DeviceID:            routeDevId,
				ControlResults:      0,
				DeviceName:          tieSwitch.Name,
				MainType:            tieSwitch.Type,
				SubType:             tieSwitch.PsrTypeID,
				OperateContent:      enums.OperateContentClose,
				OperateArea:         operateArea,
				IntervalType:        intervalType,
				FeederID:            feederId,
				ProcessType:         enums.ProcessTypeLoadShift,
				OperationVersion:    0,
				OperateResult:       enums.OperateResultUnExecute,
				TransferBlockNo:     transferBlockNo,
				BlockOperationSeq:   blockOperationSeq,
				BlockSchemeNo:       blockSchemeNo,
				BlockSchemeSelected: isSelect,
			}

			if lineCfg.FaStage == enums.FaultStageIsolateUpRecovery {
				if nDgFlg == 1 && transferBlockNo == 0 {
					operations = append(operations, operation)
				}
			} else if lineCfg.FaStage == enums.FaultStageIsolateDownRecovery {
				if nDgFlg != 1 && transferBlockNo != 0 {
					operations = append(operations, operation)
				}
			} else if lineCfg.FaStage == enums.FaultStageIsolateUpDownRecovery {
				operations = append(operations, operation)
			}

			if len(operations) > 0 && operations[len(operations)-1].DeviceID == routeDevId {
				log.Info("转供合闸操作票",
					zap.String("routeDevId", routeDevId),
					zap.String("deviceName", tieSwitch.Name))
			}
		}
	}

	return operations, nil
}

func (s *faLoadTransferService) SendOperateTicket(ctx context.Context, faLoadTransferDto *api.FaLoadTransferDTO,
	routeAndBlock *dto.RouteAndBlock,
	allFeedSwitchDTOMap map[string]*graphapi.SwitchDTO,
	operations []*api.Operation) error {

	faultId := faLoadTransferDto.FaultId

	if len(operations) > 0 {
		log.Info("开始批量保存操作记录", zap.Int("数量", len(operations)))

		operationSet := make(map[*api.Operation]struct{})
		for _, op := range operations {
			operationSet[op] = struct{}{}
		}
		var uniqueOps []*api.Operation
		for op := range operationSet {
			uniqueOps = append(uniqueOps, op)
		}

		if err := s.operationRepo.SaveBatch(ctx, uniqueOps); err != nil {
			log.Error("批量保存操作记录失败",
				zap.Int("count", len(operations)),
				zap.Error(err))
			return errors.WithCode(code.ErrBusinessCode, "批量保存转供操作票失败: %v", err)
		}

		log.Info("批量保存操作记录成功", zap.Int("数量", len(operations)))
		log.Info("发送操作票通知，故障ID：{}，操作项数：{}", zap.String("faultId", faultId), zap.Int("count", len(operations)))
	} else {
		log.Info("无需要隔离的设备，操作票为空")
	}
	return nil
}

func (s *faLoadTransferService) CalculateBlockLoad(ctx context.Context, devices map[string]struct{}, switchMap map[string]*graphapi.SwitchDTO) float64 {
	loadDevices := make(map[string]struct{})
	for id := range devices {
		sw := switchMap[id]
		if sw != nil && (sw.Type == constant.EQUIPMENT_LS || sw.Type == constant.EQUIPMENT_BS || sw.Type == constant.EQUIPMENT_PT) {
			loadDevices[id] = struct{}{}
		}
	}
	return s.CalculateBlockLoadFromRedis(ctx, loadDevices)
}

func (s *faLoadTransferService) GenerateAggregatedTransferSchemes(ctx context.Context, adapter *ThreeStageLoadSplitterAdapter,
	distinctPowerSourceMap map[string]*dto.RouteInfo,
	routeAndBlock *dto.RouteAndBlock,
	allFeedSwitchDTOMap map[string]*graphapi.SwitchDTO,
	faLoadTransferDto *api.FaLoadTransferDTO,
	transBlockNo int) {

	redisClient := s.redisClientDB1
	faultId := faLoadTransferDto.FaultId
	schemeSetKey := fmt.Sprintf("FA_LOAD_TRANSFER_SCHEME:%s", faultId)

	log.Info("开始生成聚合转供方案", zap.Int("路径数", len(distinctPowerSourceMap)))

	topoContext := adapter.GetTopoContext()
	if topoContext == nil {
		log.Warn("拓扑上下文为空，无法生成聚合方案")
		return
	}

	planNo := uuid.New().String()

	var allAggBlocks []*dto.AggregatedTransferBlock
	loadTransferAnalysisDTOMap := make(map[string]*api.LoadTransferAnalysisDTO)
	transferAreaEquipIds := make(map[string]struct{})

	for _, tiePath := range topoContext.TiePathList {
		if len(tiePath.AllocatedBlocks) == 0 {
			log.Info("路径未分配任何块，跳过", zap.String("tieId", tiePath.TieId))
			continue
		}

		pathId := tiePath.TieId
		transferAreaEquipIds[pathId] = struct{}{}
		routeInfo := distinctPowerSourceMap[pathId]
		if routeInfo == nil {
			log.Warn("路径在distinctPowerSourceMap中不存在，跳过", zap.String("pathId", pathId))
			continue
		}

		aggBlock := s.AggregateBlocksForPath(tiePath, allFeedSwitchDTOMap)
		allAggBlocks = append(allAggBlocks, aggBlock)

		redisKey := fmt.Sprintf("FA_LOAD_TRANSFER_SCHEME:%s", uuid.New().String())
		loadTransferAnalysisDto := s.BuildLoadTransferAnalysisDTO(
			ctx, aggBlock, routeInfo, faLoadTransferDto, redisKey, planNo, routeAndBlock, allFeedSwitchDTOMap,
		)
		loadTransferAnalysisDTOMap[redisKey] = loadTransferAnalysisDto

		s.GenerateOperationsForAggregatedBlock(ctx, aggBlock, routeInfo, routeAndBlock,
			allFeedSwitchDTOMap, faLoadTransferDto, transBlockNo, redisKey)
	}

	equipNames := make(map[string]struct{})
	for id := range routeAndBlock.InsEquipIds {
		transferAreaEquipIds[id] = struct{}{}
	}
	for equipId := range transferAreaEquipIds {
		switchDTO := allFeedSwitchDTOMap[equipId]
		if switchDTO != nil {
			if switchDTO.Name == "" {
				equipmentInfo, err := s.yfkHttpClient.EquipmentService().ListVo(ctx, equipId)
				if err != nil {
					log.Error("获取设备信息失败", zap.Error(err))
				}
				equipNames[equipmentInfo.Name] = struct{}{}
			} else {
				equipNames[switchDTO.Name] = struct{}{}
			}
		} else {
			equipNames[equipId] = struct{}{}
		}
	}
	equipNamesSlice := make([]string, 0, len(equipNames))
	for name := range equipNames {
		equipNamesSlice = append(equipNamesSlice, name)
	}
	equipNamesStr := strings.Join(equipNamesSlice, ",") + "之间"
	routeAndBlock.PendingTransferAreaDesc = equipNamesStr

	for _, loadTransferAnalysisDTO := range loadTransferAnalysisDTOMap {
		loadTransferAnalysisDTO.PendingTransferArea = equipNamesStr
	}

	for key, loadTransferAnalysisDTO := range loadTransferAnalysisDTOMap {
		dtoBytes, err := json.Marshal(loadTransferAnalysisDTO)
		if err != nil {
			log.Error("转供方案序列化失败", zap.String("key", key), zap.Error(err))
			continue
		}
		if err := redisClient.Set(ctx, key, dtoBytes, 0).Err(); err != nil {
			log.Error("转供方案写入Redis失败", zap.String("key", key), zap.Error(err))
			continue
		}
		redisClient.SAdd(ctx, schemeSetKey, key)
		log.Info("转供方案已写入Redis", zap.String("key", key))
	}

	log.Info("聚合转供方案生成完成", zap.Int("方案数", len(allAggBlocks)))
}

func (s *faLoadTransferService) AggregateBlocksForPath(tiePath *dto.TieSwitchPath,
	allFeedSwitchDTOMap map[string]*graphapi.SwitchDTO) *dto.AggregatedTransferBlock {

	aggBlock := dto.NewAggregatedTransferBlock()
	pathId := tiePath.TieId
	aggBlock.PathId = pathId
	aggBlock.SourceBlocks = make([]*dto.MinTransferBlock, len(tiePath.AllocatedBlocks))
	copy(aggBlock.SourceBlocks, tiePath.AllocatedBlocks)

	allDevices := make(map[string]struct{})
	allLoadSideDevices := make(map[string]struct{})
	totalLoad := 0.0
	userCount := 0
	majorUserCount := 0
	publicPtNums := 0
	privatePtNums := 0

	// 用于记录操作标记：key=deviceId, value=该设备的所有操作标记集合
	operationMap := make(map[string]map[string]struct{})

	for _, block := range tiePath.AllocatedBlocks {
		// 收集设备
		for id := range block.Devices {
			allDevices[id] = struct{}{}
		}
		for id := range block.LoadSideDevices {
			allLoadSideDevices[id] = struct{}{}
		}
		totalLoad += block.BlockLoad

		// 1. 电源侧设备标记为分闸（OPEN）
		powerSource := block.PowerSourceDevice
		if powerSource != "" {
			if _, ok := operationMap[powerSource]; !ok {
				operationMap[powerSource] = make(map[string]struct{})
			}
			operationMap[powerSource]["OPEN"] = struct{}{}
		}

		// 2. 负荷侧设备标记为合闸（CLOSE）
		for loadSide := range block.LoadSideDevices {
			if _, ok := operationMap[loadSide]; !ok {
				operationMap[loadSide] = make(map[string]struct{})
			}
			operationMap[loadSide]["CLOSE"] = struct{}{}
		}
	}

	// 联络开关本身是合闸点
	if _, ok := operationMap[pathId]; !ok {
		operationMap[pathId] = make(map[string]struct{})
	}
	operationMap[pathId]["CLOSE"] = struct{}{}

	finalOpenDevices := make(map[string]struct{})
	finalCloseDevices := make(map[string]struct{})

	for devId, ops := range operationMap {
		_, hasOpen := ops["OPEN"]
		_, hasClose := ops["CLOSE"]

		if hasOpen && hasClose {
			// 同时有OPEN和CLOSE，不加入任何集合
		} else if hasOpen {
			// 只有 OPEN：加入分闸设备
			finalOpenDevices[devId] = struct{}{}
		} else if hasClose {
			// 只有 CLOSE：加入合闸设备
			finalCloseDevices[devId] = struct{}{}
		}
	}

	powerSideDeviceId := ""
	for id := range finalOpenDevices {
		powerSideDeviceId = id
		break
	}

	// 统计用户数（从设备中筛选配变PT），并按名称区分公变/专变
	for devId := range allDevices {
		sw := allFeedSwitchDTOMap[devId]
		if sw != nil && sw.Type == constant.EQUIPMENT_PT {
			userCount++
			majorUserCount++
			if strings.Contains(sw.Name, "公变") {
				publicPtNums++
			} else if strings.Contains(sw.Name, "专变") {
				privatePtNums++
			}
		}
	}

	aggBlock.Devices = allDevices
	aggBlock.LoadSideDevices = allLoadSideDevices
	aggBlock.TotalLoad = totalLoad
	aggBlock.UserCount = userCount
	aggBlock.MajorUserCount = majorUserCount
	aggBlock.PublicPtNums = publicPtNums
	aggBlock.PrivatePtNums = privatePtNums
	aggBlock.PowerSideDeviceId = powerSideDeviceId
	aggBlock.InsEquipIds = finalOpenDevices
	aggBlock.CloseDevices = finalCloseDevices

	log.Debug("路径聚合完成",
		zap.String("pathId", pathId),
		zap.Int("分闸设备数", len(finalOpenDevices)),
		zap.Int("合闸设备数", len(finalCloseDevices)),
		zap.Float64("总负荷", totalLoad))

	return aggBlock
}

func (s *faLoadTransferService) BuildLoadTransferAnalysisDTO(ctx context.Context, aggBlock *dto.AggregatedTransferBlock,
	routeInfo *dto.RouteInfo,
	faLoadTransferDto *api.FaLoadTransferDTO,
	redisKey string,
	transBlockNo string,
	routeAndBlock *dto.RouteAndBlock,
	allFeedSwitchDTOMap map[string]*graphapi.SwitchDTO) *api.LoadTransferAnalysisDTO {

	loadTransferAnalysisDto := &api.LoadTransferAnalysisDTO{}
	loadTransferAnalysisDto.TransferAreaPlanNo = transBlockNo
	loadTransferAnalysisDto.SeqNo = redisKey
	loadTransferAnalysisDto.FaultId = faLoadTransferDto.FaultId
	loadTransferAnalysisDto.TransferLoad = aggBlock.TotalLoad
	loadTransferAnalysisDto.TransferUserCount = aggBlock.UserCount
	loadTransferAnalysisDto.PublicPtNums = aggBlock.PublicPtNums
	loadTransferAnalysisDto.PrivatePtNums = aggBlock.PrivatePtNums

	// 联络开关名称
	tieSwitch := allFeedSwitchDTOMap[aggBlock.PathId]
	if tieSwitch != nil {
		loadTransferAnalysisDto.TieSwitch = tieSwitch.Name
	}

	// 配电线信息
	loadTransferAnalysisDto.FeederName = faLoadTransferDto.FeederName
	loadTransferAnalysisDto.ReplacementFeeder = routeInfo.StrFeederName

	// 负载率计算
	fcurfuk := float64(routeInfo.Fcurfuk)
	ffdrMaxCur := float64(routeInfo.FfdrMaxCur)
	if ffdrMaxCur > 0 {
		loadTransferAnalysisDto.CurrentLoadRate = math.Round((fcurfuk/ffdrMaxCur)*100*100) / 100
		afterLoad := fcurfuk + aggBlock.TotalLoad
		loadTransferAnalysisDto.AfterTransferLoadRate = math.Round((afterLoad/ffdrMaxCur)*100*100) / 100
	}

	loadTransferAnalysisDto.AllowLoopNetwork = routeInfo.NDgFlag == 0
	loadTransferAnalysisDto.TransferAreaNo = routeAndBlock.BlockNo
	loadTransferAnalysisDto.IsSelected = true
	loadTransferAnalysisDto.IsLoadSplitter = true
	loadTransferAnalysisDto.SubstationName = faLoadTransferDto.StationName

	// 生成区域描述
	areaDesc := s.BuildTransferAreaDesc(ctx, aggBlock, routeAndBlock, allFeedSwitchDTOMap)
	loadTransferAnalysisDto.TransferArea = areaDesc
	loadTransferAnalysisDto.PendingTransferArea = routeAndBlock.PendingTransferAreaDesc

	return loadTransferAnalysisDto
}

func (s *faLoadTransferService) BuildTransferAreaDesc(ctx context.Context, aggBlock *dto.AggregatedTransferBlock,
	originalBlock *dto.RouteAndBlock,
	allFeedSwitchDTOMap map[string]*graphapi.SwitchDTO) string {

	transferAreaEquipIds := make(map[string]struct{})
	for id := range aggBlock.InsEquipIds {
		transferAreaEquipIds[id] = struct{}{}
	}
	for id := range aggBlock.CloseDevices {
		transferAreaEquipIds[id] = struct{}{}
	}

	equipNames := make(map[string]struct{})
	for equipId := range transferAreaEquipIds {
		switchDTO := allFeedSwitchDTOMap[equipId]
		if switchDTO != nil {
			if switchDTO.Name == "" {
				equipmentInfo, err := s.yfkHttpClient.EquipmentService().ListVo(ctx, equipId)
				if err != nil {
					log.Error("获取设备信息失败", zap.Error(err))
				}
				if equipmentInfo != nil && equipmentInfo.Name != "" {
					equipNames[equipmentInfo.Name] = struct{}{}
				} else {
					equipNames[equipId] = struct{}{}
				}
			} else {
				equipNames[switchDTO.Name] = struct{}{}
			}
		} else {
			equipNames[equipId] = struct{}{}
		}
	}

	equipNamesSlice := make([]string, 0, len(equipNames))
	for name := range equipNames {
		equipNamesSlice = append(equipNamesSlice, name)
	}
	return strings.Join(equipNamesSlice, ",") + "之间"
}

func (s *faLoadTransferService) GenerateOperationsForAggregatedBlock(ctx context.Context, aggBlock *dto.AggregatedTransferBlock,
	routeInfo *dto.RouteInfo,
	routeAndBlock *dto.RouteAndBlock,
	allFeedSwitchDTOMap map[string]*graphapi.SwitchDTO,
	faLoadTransferDto *api.FaLoadTransferDTO,
	transBlockNo int,
	redisKey string) {

	_ = transBlockNo // 原Java中声明但未使用

	tempBlock := &dto.RouteAndBlock{
		BlockNo:       routeAndBlock.BlockNo,
		RouteEquipIds: make(map[string]struct{}),
		BlockEquipIds: make(map[string]struct{}),
		InsEquipIds:   make(map[string]struct{}),
		MapRouteInfo:  make(map[string]*dto.RouteInfo),
	}

	// 复制设备集合
	for id := range aggBlock.InsEquipIds {
		tempBlock.InsEquipIds[id] = struct{}{}
	}
	tempBlock.RouteEquipIds[aggBlock.PathId] = struct{}{}
	for id := range aggBlock.Devices {
		tempBlock.BlockEquipIds[id] = struct{}{}
	}

	singlePathMap := make(map[string]*dto.RouteInfo)
	singlePathMap[aggBlock.PathId] = routeInfo
	tempBlock.MapRouteInfo = singlePathMap

	operations, err := s.MakeOperateTicket(
		ctx,
		faLoadTransferDto,
		tempBlock,
		allFeedSwitchDTOMap,
		1,
		redisKey,
		aggBlock.PathId,
	)
	if err != nil {
		log.Error("路径操作票生成失败", zap.String("pathId", aggBlock.PathId), zap.Error(err))
		return
	}

	if len(operations) > 0 {
		if err := s.SendOperateTicket(ctx, faLoadTransferDto, tempBlock, allFeedSwitchDTOMap, operations); err != nil {
			log.Error("路径操作票保存失败", zap.String("pathId", aggBlock.PathId), zap.Error(err))
			return
		}
		log.Info("路径操作票生成完成",
			zap.String("pathId", aggBlock.PathId),
			zap.Int("操作项数", len(operations)),
			zap.Int("隔离设备数", len(aggBlock.InsEquipIds)),
			zap.String("合闸设备", aggBlock.PathId))
	}
}
