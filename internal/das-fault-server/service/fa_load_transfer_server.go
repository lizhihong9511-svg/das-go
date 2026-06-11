package service

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/das-go/internal/das-fault-server/constant"
	"git.utapp.cn/das-go/internal/das-fault-server/store"
	"git.utapp.cn/das-go/internal/das-fault-server/utils"
	graphapi "git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/das-go/internal/pkg/httpclient/dasclient"
	"git.utapp.cn/das-go/internal/pkg/httpclient/yfkclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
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
	loadStatisticsService     LoadStatisticsService
	faultAreaLoadSideSearcher *FaultAreaLoadSideSearcher
	faultRecoveryRecordRepo   store.FaultRecoveryRecordRepository
	operationRepo             store.OperationRepository
	topoService               httpclient.TopoAnalysisService
	redisClientDB1            *redis.Client
}

func newFaLoadTransferService(
	loadStatisticsService LoadStatisticsService,
	faultAreaLoadSideSearcher *FaultAreaLoadSideSearcher,
	faultRecoveryRecordRepo store.FaultRecoveryRecordRepository,
	operationRepo store.OperationRepository,
	topoService httpclient.TopoAnalysisService) (*faLoadTransferService, error) {

	redisDB1, err := utils.RedisDB("DB1")
	if err != nil {
		return nil, fmt.Errorf("init redis db1 failed: %w", err)
	}

	return &faLoadTransferService{
		loadStatisticsService:     loadStatisticsService,
		faultAreaLoadSideSearcher: faultAreaLoadSideSearcher,
		faultRecoveryRecordRepo:   faultRecoveryRecordRepo,
		operationRepo:             operationRepo,
		topoService:               topoService,
		redisClientDB1:            redisDB1,
	}, nil
}

func (s *faLoadTransferService) MainLoadTransfer(ctx context.Context, dto *api.FaLoadTransferDTO) error {

	faultId := dto.FaultId
	feederId := dto.FeederID
	graphId := dto.GraphID
	redisClient := s.redisClientDB1
	dasGraphHttpClient := dasclient.NewDasGraphHttpClient()
	outputSwitch, err := dasGraphHttpClient.TopoAnalysisService().QueryOutputSwitchByFeederId(feederId)
	if err != nil {
		log.Error("调用拓扑服务查询出线开关失败", zap.Error(err))
		return fmt.Errorf("调用拓扑服务查询出线开关失败: %w", err)
	}
	graphFaData, err := dasGraphHttpClient.TopoAnalysisService().QueryOneFeedRelatedBySwitchId(feederId, outputSwitch.ID, constant.REAL_TIME_STATE)
	if err != nil {
		log.Error("调用拓扑服务查询馈线关系数据失败", zap.Error(err))
		return fmt.Errorf("调用拓扑服务查询馈线关系数据失败: %w", err)
	}

	graphFaDataAll, err := dasGraphHttpClient.TopoAnalysisService().QueryAllFeedRelatedBySwitchId(feederId, outputSwitch.ID, constant.REAL_TIME_STATE)
	if err != nil {
		log.Error("调用拓扑服务查询所有馈线关系数据失败", zap.Error(err))
		return fmt.Errorf("调用拓扑服务查询所有馈线关系数据失败: %w", err)
	}

	allSwitchDTOs := getAllSwitchDTOs(graphFaData)
	allLineDevIds := make(map[string]struct{})
	for sw := range allSwitchDTOs {
		allLineDevIds[sw.ID] = struct{}{}
	}
	log.Info("拓扑图设备数量", zap.Int("switchCount", len(allSwitchDTOs)))

	allFeederSwitchDTOs := getAllSwitchDTOs(graphFaDataAll)
	// 2. 构建 ID -> 设备 的映射
	allFeederSwitchDTOMap := make(map[string]*graphapi.SwitchDTO)
	for sw := range allFeederSwitchDTOs {
		if sw.ID == "" {
			continue
		}
		id := sw.ID
		if _, exist := allFeederSwitchDTOMap[id]; !exist {
			allFeederSwitchDTOMap[id] = sw
		}
	}
	log.Info("所有馈线拓扑图设备数量", zap.Int("数量", len(allFeederSwitchDTOs)))

	faultAreaInfo, err := utils.GetFaultAreaInfo(ctx, dto.FaultId, redisClient)
	if err != nil {
		log.Error("获取故障区域信息失败", zap.Error(err), zap.String("faultId", dto.FaultId))
		return fmt.Errorf("获取故障区域信息失败: %w", err)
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
	for _, sw := range faultAreaInfo[FstDev] {
		delete(faultAreaCriticalDevIds, sw.ID)
	}

	// 查找遥控失败的设备
	controlFailDevIds, err := redisClient.SMembers(ctx, constant.FA_CONTROL_FAILDEV+faultId).Result()
	if controlFailDevIds == nil || len(controlFailDevIds) == 0 || err != nil {
		log.Warn("获取遥控失败设备集合失败",
			zap.Error(err),
			zap.String("faultId", faultId),
			zap.Any("controlFailDevIds", controlFailDevIds))
	}
	controlFailDevIdSet := make(map[string]struct{})
	for _, id := range controlFailDevIds {
		controlFailDevIdSet[id] = struct{}{}
	}

	// 创建搜索器1
	faultAreaLoadSideSearcher1 := NewFaultAreaLoadSideSearcher(
		graphFaData,
		faultAreaCriticalDevIds,
		allLineDevIds,
		controlFailDevIdSet,
		redisClient,
	)
	faultAreaLoadSideSearcher1.ExecuteSearch()
	allSearchedDevices := faultAreaLoadSideSearcher1.GetAllStopPointDevs()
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
	tripDevId := dto.TripDevID
	faultTripDevid := map[string]struct{}{
		tripDevId: {},
	}

	// 创建搜索器2
	faultAreaLoadSideSearcher2 := NewFaultAreaLoadSideSearcher(
		graphFaData,
		faultTripDevid,
		allLineDevIds,
		controlFailDevIdSet,
		redisClient,
	)
	faultAreaLoadSideSearcher2.ExecuteSearch2()
	outageEquipmentIds := faultAreaLoadSideSearcher2.GetAllStopPointDevs()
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
	for sw := range allSwitchDTOs {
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
		switchDTO, exists := allFeederSwitchDTOMap[devId]
		if !exists || switchDTO == nil {
			continue
		}
		devType := switchDTO.Type
		// 检查设备类型是否为 LS、BS 或 PT
		if devType == constant.EQUIPMENT_LS || devType == constant.EQUIPMENT_BS || devType == constant.EQUIPMENT_PT {
			lsbsptDevices[devId] = struct{}{}
		}
	}
	realOneFeedBlockfuk := s.CalculateBlockLoadFromRedis(lsbsptDevices)

	transferDevIds := lsAndBsDevIds
	blockDevIds := ExtractAllDeviceIds(graphFaData)
	connectedEquipIds := ExtractAllDeviceIds(graphFaDataAll) //已连接设备集合
	processedEquipIds := make(map[string]struct{})

	// 遍历所有转供设备，执行拓扑搜索
	mapRouteBlock := make(map[int]*api.RouteAndBlock)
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
			graphFaData,
			graphId,
			devId,
			blockDevIds,
			transferDevIds,
			cannotTransferDevIds,
			connectedEquipIds,
			processedEquipIds,
			nil,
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
			var lsbsptDevicesBlock map[string]struct{}
			for blockDevId := range routeAndBlock.BlockEquipIds {
				sw, exists := allFeederSwitchDTOMap[blockDevId]
				if !exists || sw == nil {
					continue
				}

				devType := sw.Type
				if devType == constant.EQUIPMENT_LS || devType == constant.EQUIPMENT_BS || devType == constant.EQUIPMENT_PT {
					lsbsptDevicesBlock[blockDevId] = struct{}{}
				}
			}

			// 计算负荷
			fblockfuk := s.CalculateBlockLoadFromRedis(lsbsptDevicesBlock)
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
	return nil
}

// getAllSwitchDTOs 获取所有开关设备（合并邻接表+父设备表）
func getAllSwitchDTOs(g *graphapi.GraphFaData) map[*graphapi.SwitchDTO]struct{} {

	allSwitches := make(map[*graphapi.SwitchDTO]struct{})

	// 1. 从 adjacencyMap 的 key 中加入所有父节点
	for sw := range g.AdjacencyMap {
		allSwitches[sw] = struct{}{}
	}

	// 2. 从 adjacencyMap 的 value（子节点集合）中加入所有子节点
	for _, children := range g.AdjacencyMap {
		for _, sw := range children {
			allSwitches[sw] = struct{}{}
		}
	}

	// 3. 从 parentMap 的 value 中加入所有父节点（补漏）
	for _, sw := range g.ParentMap {
		allSwitches[sw] = struct{}{}
	}

	return allSwitches
}

// ExtractAllDeviceIds 从拓扑图中提取所有设备ID
func ExtractAllDeviceIds(graphFaData *graphapi.GraphFaData) map[string]struct{} {
	deviceIds := make(map[string]struct{})

	// 遍历所有父节点（key）
	for sw := range graphFaData.AdjacencyMap {
		if sw != nil && sw.ID != "" {
			deviceIds[sw.ID] = struct{}{}
		}
	}

	// 遍历所有子节点（value）
	for _, children := range graphFaData.AdjacencyMap {
		for _, child := range children {
			if child != nil && child.ID != "" {
				deviceIds[child.ID] = struct{}{}
			}
		}
	}

	return deviceIds
}

func (s *faLoadTransferService) CalculateBlockLoadFromRedis(setBlockEquip map[string]struct{}) float32 {
	var fblockfuk float32 = 0.0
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
	loadStats, err := s.loadStatisticsService.GetLatestSectionDataFromRedis(now, equipIdList)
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

func (s *faLoadTransferService) ProcessRouteAndBlocks(mapRouteBlock map[int]*api.RouteAndBlock,
	faLoadTransferDto *api.FaLoadTransferDTO, fcbDevbef *graphapi.SwitchDTO) {
	// 空map判断
	if mapRouteBlock == nil || len(mapRouteBlock) == 0 {
		log.Info("无转供块需要处理")
		return
	}

	// 提取基础故障信息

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
		mapRouteInfo := make(map[string]*api.RouteInfo)

		// 遍历每条转供路径联络开关
		for strTieSwitch := range setRouteEquip {
			strPowerSourceId, exist := pathPowerSourceMap[strTieSwitch]
			// 判断电源id非空
			if !exist || strPowerSourceId == "" {
				continue
			}

			// 构建转供路径信息
			routeInfo := s.buildRouteInfo(strTieSwitch, strPowerSourceId, fblockfuk, feederId, fcbDevbef)
			if routeInfo == nil {
				continue
			}

			mapRouteInfo[strTieSwitch] = routeInfo
			log.Infof("  - 路径 %s：预备力=%.2fA，负荷=%.2fA",
				strTieSwitch, routeInfo.Ffdryb, routeInfo.Fblockfuk)
		}

		// 回写路径信息至转供块
		if len(mapRouteInfo) > 0 {
			routeAndBlock.MapRouteInfo = mapRouteInfo
		} else {
			log.Infof("转供块 %d 未找到有效转供路径", blockNum)
		}
	}
}

// buildRouteInfo 构建单条转供路径信息，1:1移植Java代码逻辑
func (s *faLoadTransferService) buildRouteInfo(strTieSwitch string, strPowerSourceId string,
	fblockfuk float32, feederId string, fcbDevbef *graphapi.SwitchDTO) *api.RouteInfo {

	routeInfo := &api.RouteInfo{}
	// 1. 获取故障前段开关ID、电源侧馈线ID
	fcbid := fcbDevbef.ID
	yfkHttpClient := yfkclient.NewYfkHttpClient()
	powerSource, err := yfkHttpClient.EquipmentService().ListVo(strPowerSourceId)
	if err != nil {
		log.Errorf("设备信息查询失败，设备ID:%s, %v", strPowerSourceId, err)
		return nil
	}
	strSourceFeederId := powerSource.FeederMrid
	routeInfo.StrFeederId = feederId

	baseFeeder, err := yfkHttpClient.BaseFeederService().GetFeeder(strSourceFeederId)
	if err != nil {
		log.Errorf("馈线信息查询失败，设备ID:%s, %v", strSourceFeederId, err)
		return nil
	}
	if baseFeeder == nil {
		log.Warnf("线路信息查询为空，电源设备ID:%s", strPowerSourceId)
		return nil
	}

	// 3. 判断电源侧/负荷侧转供标记 NDgFlag
	if fcbid == strTieSwitch {
		routeInfo.NDgFlag = 1 // 电源侧转供
	} else {
		routeInfo.NDgFlag = 0 // 负荷侧转供
	}

	//// 4. 获取线路最大允许电流
	//maxCur := s.getFeederMaxCurrent(strPowerSourceId)
	//routeInfo.FfdrMaxCur = maxCur
	//
	//// 5. 获取线路实时负荷电流
	//fCurVal := s.getFeederCurrentFromRedis(baseFeeder.Name, strPowerSourceId)
	//routeInfo.Fcurfuk = fCurVal
	//
	//// 6. 计算预备力 = 最大电流 - 当前电流
	//routeInfo.Ffdryb = fMaxVal - fCurVal
	//
	//// 7. 赋值转供块负荷
	//routeInfo.Fblockfuk = fblockfuk
	//
	//// 8. 设备ID赋值
	//routeInfo.StrRutDevId = strTieSwitch
	//routeInfo.StrRutDgDevId = strPowerSourceId
	//routeInfo.StrSourceFeederId = strSourceFeederId
	//routeInfo.StrFeederName = baseFeeder.Name

	return routeInfo
}

// getFeederMaxCurrent 获取线路最大允许电流，兜底默认630A
func (s *faLoadTransferService) getFeederMaxCurrent(strPowerSourceId string) float32 {
	const defaultMaxCur float32 = 630.0
	// 查询设备额定电流
	equipmentRatedCurrents, err := yfkclient.NewYfkHttpClient().EquipmentService().QueryEquipmentRatedCurrent([]string{strPowerSourceId})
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
		f64, err := strconv.ParseFloat(strRatedCurr, 32)
		if err == nil {
			tmp := float32(f64)
			if tmp > 0 {
				maxCur = tmp
			}
		} else {
			log.Errorf("解析额定电流字符串失败，原值：%s，err：%v", strRatedCurr, err)
		}
	}
	return maxCur
}
