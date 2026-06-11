package service

import (
	"sync"

	"git.utapp.cn/das-go/internal/das-fault-server/constant"
	graphapi "git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/pkg/httpclient/yfkclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// StopType 停止类型枚举
type StopType string

const (
	StopTypeControlFail     StopType = "CONTROL_FAIL"
	StopTypeOutOfLine       StopType = "OUT_OF_LINE"
	StopTypeDeviceNotFound  StopType = "DEVICE_NOT_FOUND"
	StopTypeNotAuto         StopType = "NOT_AUTO"
	StopTypeLinkSwitch      StopType = "LINK_SWITCH"
	StopTypeYXForbidden     StopType = "YX_FORBIDDEN"
	StopTypeTagged          StopType = "TAGGED"
	StopTypeTerminalOffline StopType = "TERMINAL_OFFLINE"
	StopTypeSwitchOpen      StopType = "SWITCH_OPEN"
	StopTypeNormalDevice    StopType = "NORMAL_DEVICE"
)

// StopReason 停止原因
type StopReason struct {
	Type   StopType
	Reason string
}

// SearchPathResult 搜索路径结果
type SearchPathResult struct {
	StartDevID string      // 起始设备ID
	PathDevIDs []string    // 路径设备ID（保持顺序）
	StopDevID  string      // 停止设备ID
	StopReason *StopReason // 停止原因
}

// FaultAreaLoadSideSearcher 故障区间负荷侧临界开关向下深度搜索类
type FaultAreaLoadSideSearcher struct {
	// 输入参数
	graphFaData       *graphapi.GraphFaData
	criticalSwitchIDs map[string]struct{}
	allLineDevIDs     map[string]struct{}
	controlFailDevIDs map[string]struct{}
	redisClient       *redis.Client
	// 搜索结果
	searchResults     map[string]*SearchPathResult
	allSearchedDevIDs map[string]struct{}
	stopPointDevIDs   map[string]struct{}
	// 内部状态
	visitedDevs  map[string]struct{}
	devParentMap map[string]string

	// 缓存
	//allDeviceTagsMap map[string][]*api.BaseTagDTO

	// 并发安全
	mu sync.Mutex

	// 禁止挂牌类型列表
	tagList []string
}

// NewFaultAreaLoadSideSearcher 构造函数
func NewFaultAreaLoadSideSearcher(
	graphFaData *graphapi.GraphFaData,
	criticalSwitchIDs map[string]struct{},
	allLineDevIDs map[string]struct{},
	controlFailDevIDs map[string]struct{},
	redisClient *redis.Client,
) *FaultAreaLoadSideSearcher {

	// 初始化空集合
	if criticalSwitchIDs == nil {
		criticalSwitchIDs = make(map[string]struct{})
	}
	if allLineDevIDs == nil {
		allLineDevIDs = make(map[string]struct{})
	}
	if controlFailDevIDs == nil {
		controlFailDevIDs = make(map[string]struct{})
	}

	searcher := &FaultAreaLoadSideSearcher{
		graphFaData:       graphFaData,
		criticalSwitchIDs: criticalSwitchIDs,
		allLineDevIDs:     allLineDevIDs,
		controlFailDevIDs: controlFailDevIDs,
		redisClient:       redisClient,
		searchResults:     make(map[string]*SearchPathResult),
		allSearchedDevIDs: make(map[string]struct{}),
		stopPointDevIDs:   make(map[string]struct{}),
		visitedDevs:       make(map[string]struct{}),
		devParentMap:      make(map[string]string),
		tagList:           []string{}, // 根据业务填充禁止挂牌列表
	}

	// 预加载设备挂牌信息
	//searcher.preloadDeviceTags()
	return searcher
}

// preloadDeviceTags 预加载所有线路设备的挂牌信息
//func (s *FaultAreaLoadSideSearcher) preloadDeviceTags() {
//	if len(s.allLineDevIDs) == 0 {
//		s.allDeviceTagsMap = make(map[string][]*api.BaseTagDTO)
//		return
//	}
//
//	deviceIDList := make([]string, 0, len(s.allLineDevIDs))
//	for devID := range s.allLineDevIDs {
//		deviceIDList = append(deviceIDList, devID)
//	}
//
//	defer func() {
//		if err := recover(); err != nil {
//			// 异常处理
//		}
//	}()
//
//	s.allDeviceTagsMap = s.faBasicFunction.GetDeviceTagsByDeviceIds(deviceIDList, REAL_TIME_STATE)
//}

// ExecuteSearch 执行搜索（入口方法，原逻辑）
func (s *FaultAreaLoadSideSearcher) ExecuteSearch() {
	s.mu.Lock()
	defer s.mu.Unlock()

	// 清空结果
	clearMap(s.searchResults)
	clearMap(s.allSearchedDevIDs)
	clearMap(s.stopPointDevIDs)

	for swID := range s.criticalSwitchIDs {
		// 初始化路径结果
		pathResult := &SearchPathResult{
			StartDevID: swID,
			PathDevIDs: make([]string, 0),
		}

		// 清空本次搜索状态
		clearMap(s.visitedDevs)
		clearMap(s.devParentMap)

		// DFS搜索
		s.dfsSearch(swID, 0, pathResult)

		// 保存结果
		s.searchResults[swID] = pathResult
		for _, devID := range pathResult.PathDevIDs {
			s.allSearchedDevIDs[devID] = struct{}{}
		}
	}
}

// ExecuteSearch2 执行搜索（入口方法，简化逻辑）
func (s *FaultAreaLoadSideSearcher) ExecuteSearch2() {
	s.mu.Lock()
	defer s.mu.Unlock()

	clearMap(s.searchResults)
	clearMap(s.allSearchedDevIDs)
	clearMap(s.stopPointDevIDs)

	for swID := range s.criticalSwitchIDs {
		pathResult := &SearchPathResult{
			StartDevID: swID,
			PathDevIDs: make([]string, 0),
		}

		clearMap(s.visitedDevs)
		clearMap(s.devParentMap)

		s.dfsSearch2(swID, 0, pathResult)

		s.searchResults[swID] = pathResult
		for _, devID := range pathResult.PathDevIDs {
			s.allSearchedDevIDs[devID] = struct{}{}
		}
	}
}

// dfsSearch2 简化版深度优先搜索
func (s *FaultAreaLoadSideSearcher) dfsSearch2(devID string, level int, pathResult *SearchPathResult) bool {
	sw := s.findSwitchByID(devID)
	if sw == nil {
		return false
	}

	isSwitchDevice := sw.Type == constant.EQUIPMENT_BK || sw.Type == constant.EQUIPMENT_SW

	// 分闸开关停止
	if isSwitchDevice && sw.IsOpen && level != 0 {
		return false
	}

	// 加入路径
	pathResult.PathDevIDs = append(pathResult.PathDevIDs, devID)
	s.visitedDevs[devID] = struct{}{}

	// 获取子节点
	children := s.getLoadSideNeighbors(devID)
	for childID := range children {
		if _, ok := s.visitedDevs[childID]; ok {
			continue
		}

		s.devParentMap[childID] = devID
		s.dfsSearch2(childID, level+1, pathResult)
	}

	return true
}

// dfsSearch 完整逻辑深度优先搜索
func (s *FaultAreaLoadSideSearcher) dfsSearch(devID string, level int, pathResult *SearchPathResult) bool {
	sw := s.findSwitchByID(devID)
	if sw == nil {
		return false
	}

	isSwitchDevice := sw.Type == EQUIPMENT_BK || sw.Type == EQUIPMENT_SW
	stopReason := s.checkStopCondition(devID)

	if stopReason.Type == StopTypeNormalDevice && isSwitchDevice {
		s.stopPointDevIDs[devID] = struct{}{}
		pathResult.StopDevID = devID
		pathResult.StopReason = stopReason
		pathResult.PathDevIDs = append(pathResult.PathDevIDs, devID)
		s.visitedDevs[devID] = struct{}{}
		return false
	}

	// 加入路径
	pathResult.PathDevIDs = append(pathResult.PathDevIDs, devID)
	s.visitedDevs[devID] = struct{}{}

	// 遍历子节点
	children := s.getLoadSideNeighbors(devID)
	for childID := range children {
		if _, ok := s.visitedDevs[childID]; ok {
			continue
		}

		s.devParentMap[childID] = devID
		s.dfsSearch(childID, level+1, pathResult)
	}

	return true
}

// checkStopCondition 检查停止条件
func (s *FaultAreaLoadSideSearcher) checkStopCondition(devID string) *StopReason {
	device, err := yfkclient.NewYfkHttpClient().EquipmentService().ListVo(devID)
	if err != nil {
		return &StopReason{
			Type:   StopTypeControlFail,
			Reason: "查询设备失败",
		}

	}

	// 1. 遥控失败
	if _, ok := s.controlFailDevIDs[devID]; ok {
		log.Info("开关设备遥控失败，不进行隔离", zap.String("设备名", device.Name))
		return &StopReason{
			Type:   StopTypeControlFail,
			Reason: "遥控失败设备",
		}
	}

	// 2. 非本线路设备
	if _, ok := s.allLineDevIDs[devID]; !ok {
		return &StopReason{
			Type:   StopTypeOutOfLine,
			Reason: "非本线路设备",
		}
	}

	// 3. 设备不存在
	sw := s.findSwitchByID(devID)
	if sw == nil {
		return &StopReason{
			Type:   StopTypeDeviceNotFound,
			Reason: "设备不存在",
		}
	}

	// 4. 开关设备检查
	//isSwitchDevice := sw.Type == EQUIPMENT_BK || sw.Type == EQUIPMENT_SW
	//if isSwitchDevice {
	//	// 检查挂牌
	//	tags := s.allDeviceTagsMap[devID]
	//	for _, tag := range tags {
	//		// 闭锁条件
	//		lockRemote := tag.LockRemoteControl == 1
	//		lockOpen := tag.LockOpening == 1
	//		testMode := tag.EnableTestMode == 1
	//
	//		if lockRemote || lockOpen || testMode {
	//			return &StopReason{
	//				Type:   StopTypeTagged,
	//				Reason: "挂牌设备:" + tag.TypeName,
	//			}
	//		}
	//
	//		// 禁止挂牌列表
	//		for _, t := range s.tagList {
	//			if tag.TypeName == t {
	//				return &StopReason{
	//					Type:   StopTypeTagged,
	//					Reason: "挂牌设备:" + tag.TypeName,
	//				}
	//			}
	//		}
	//	}
	//}

	// 正常设备
	return &StopReason{
		Type:   StopTypeNormalDevice,
		Reason: "正常设备",
	}
}

// getLoadSideNeighbors 获取负荷侧邻居节点
func (s *FaultAreaLoadSideSearcher) getLoadSideNeighbors(devID string) map[string]struct{} {
	result := make(map[string]struct{})
	current := s.findSwitchByID(devID)
	if current == nil {
		return result
	}

	children, ok := s.graphFaData.AdjacencyMap[current]
	if !ok {
		return result
	}

	for _, child := range children {
		result[child.ID] = struct{}{}
	}
	return result
}

// findSwitchByID 根据ID查找开关
func (s *FaultAreaLoadSideSearcher) findSwitchByID(devID string) *graphapi.SwitchDTO {
	// 查找key
	for sw := range s.graphFaData.AdjacencyMap {
		if sw.ID == devID {
			return sw
		}
	}
	// 查找value
	for _, swList := range s.graphFaData.AdjacencyMap {
		for _, sw := range swList {
			if sw.ID == devID {
				return sw
			}
		}
	}
	return nil
}

// GetSearchPath 获取指定开关的搜索路径
func (s *FaultAreaLoadSideSearcher) GetSearchPath(swID string) *SearchPathResult {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.searchResults[swID]
}

// GetAllStopPointDevs 获取所有停止点
func (s *FaultAreaLoadSideSearcher) GetAllStopPointDevs() map[string]struct{} {
	s.mu.Lock()
	defer s.mu.Unlock()
	res := make(map[string]struct{}, len(s.stopPointDevIDs))
	for id := range s.stopPointDevIDs {
		res[id] = struct{}{}
	}
	return res
}

// IsStopPoint 判断是否是停止点
func (s *FaultAreaLoadSideSearcher) IsStopPoint(devID string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, ok := s.stopPointDevIDs[devID]
	return ok
}

// 工具函数：清空map
func clearMap[T any](m map[string]T) {
	for k := range m {
		delete(m, k)
	}
}
