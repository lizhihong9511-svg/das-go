package service

import (
	"context"
	"sync"

	dasbasicapi "git.utapp.cn/das-go/internal/das-basic-server/api"
	"git.utapp.cn/das-go/internal/das-fault-server/constant"
	graphapi "git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// faTagList 禁止隔离的挂牌类型名称列表（对齐Java FaConstants.taglist）
var faTagList = []string{"检修牌", "接地牌", "禁止操作牌", "试验牌", "故障牌", "警告牌", "危险牌"}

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
	equipmentService  httpclient.EquipmentService
	faBasicFunction   *FaBasicFunction
	allDeviceTagsMap  map[string][]*dasbasicapi.TagDTO

	// 搜索结果
	searchResults     map[string]*SearchPathResult
	allSearchedDevIDs map[string]struct{}
	stopPointDevIDs   map[string]struct{}
	// 内部状态
	visitedDevs  map[string]struct{}
	devParentMap map[string]string

	// 并发安全
	mu sync.Mutex
}

// NewFaultAreaLoadSideSearcher 构造函数

func NewFaultAreaLoadSideSearcher(
	graphFaData *graphapi.GraphFaData,
	criticalSwitchIDs map[string]struct{},
	allLineDevIDs map[string]struct{},
	controlFailDevIDs map[string]struct{},
	redisClient *redis.Client,
	equipmentService httpclient.EquipmentService,
	faBasicFunction *FaBasicFunction,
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
		equipmentService:  equipmentService,
		faBasicFunction:   faBasicFunction,
		allDeviceTagsMap:  make(map[string][]*dasbasicapi.TagDTO),
		searchResults:     make(map[string]*SearchPathResult),
		allSearchedDevIDs: make(map[string]struct{}),
		stopPointDevIDs:   make(map[string]struct{}),
		visitedDevs:       make(map[string]struct{}),
		devParentMap:      make(map[string]string),
	}

	// 预加载设备挂牌信息
	searcher.preloadDeviceTags()
	return searcher
}

func (s *FaultAreaLoadSideSearcher) preloadDeviceTags() {
	if len(s.allLineDevIDs) == 0 {
		return
	}
	if s.faBasicFunction == nil {
		log.Warn("FaultAreaLoadSideSearcher: faBasicFunction未注入，跳过预加载挂牌信息")
		return
	}

	deviceIdList := make([]string, 0, len(s.allLineDevIDs))
	for devID := range s.allLineDevIDs {
		deviceIdList = append(deviceIdList, devID)
	}

	s.allDeviceTagsMap = s.faBasicFunction.GetDeviceTagsByDeviceIds(context.Background(), deviceIdList, constant.REAL_TIME_STATE)
	log.Info("FaultAreaLoadSideSearcher: 预加载设备挂牌信息完成", zap.Int("设备数", len(s.allDeviceTagsMap)))
}

// ExecuteSearch 执行搜索（入口方法，原逻辑）
func (s *FaultAreaLoadSideSearcher) ExecuteSearch() error {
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
		if _, err := s.dfsSearch(swID, 0, pathResult); err != nil {
			return err
		}

		// 保存结果
		s.searchResults[swID] = pathResult
		for _, devID := range pathResult.PathDevIDs {
			s.allSearchedDevIDs[devID] = struct{}{}
		}
	}
	return nil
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
	sw := s.graphFaData.Nodes[devID]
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
func (s *FaultAreaLoadSideSearcher) dfsSearch(devID string, level int, pathResult *SearchPathResult) (bool, error) {
	sw := s.graphFaData.Nodes[devID]
	if sw == nil {
		return false, nil
	}

	isSwitchDevice := sw.Type == EQUIPMENT_BK || sw.Type == EQUIPMENT_SW
	stopReason, err := s.checkStopCondition(devID)
	if err != nil {
		return false, err
	}

	if stopReason.Type == StopTypeNormalDevice && isSwitchDevice {
		s.stopPointDevIDs[devID] = struct{}{}
		pathResult.StopDevID = devID
		pathResult.StopReason = stopReason
		pathResult.PathDevIDs = append(pathResult.PathDevIDs, devID)
		s.visitedDevs[devID] = struct{}{}
		return false, nil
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
		if _, err := s.dfsSearch(childID, level+1, pathResult); err != nil {
			return false, err
		}
	}

	return true, nil
}

func (s *FaultAreaLoadSideSearcher) checkStopCondition(devID string) (*StopReason, error) {
	if s.equipmentService == nil {
		log.Warn("FaultAreaLoadSideSearcher: 设备服务(equipmentService)未注入，视为正常设备", zap.String("devId", devID))
		return &StopReason{Type: StopTypeNormalDevice, Reason: "正常设备"}, nil
	}
	device, err := s.equipmentService.ListVo(context.Background(), devID)
	if err != nil || device == nil {
		return &StopReason{
			Type:   StopTypeDeviceNotFound,
			Reason: "查询设备失败",
		}, nil
	}

	// 1. 检查是否是遥控失败设备
	if _, ok := s.controlFailDevIDs[devID]; ok {
		log.Info("开关设备遥控失败设备，不进行隔离", zap.String("设备名", device.Name))
		return &StopReason{
			Type:   StopTypeControlFail,
			Reason: "遥控失败设备",
		}, nil
	}

	// 2. 检查设备是否不在本线路
	if _, ok := s.allLineDevIDs[devID]; !ok {
		return &StopReason{
			Type:   StopTypeOutOfLine,
			Reason: "非本线路设备",
		}, nil
	}

	// 3. 设备不存在
	sw := s.graphFaData.Nodes[devID]
	if sw == nil {
		return &StopReason{
			Type:   StopTypeDeviceNotFound,
			Reason: "设备不存在",
		}, nil
	}

	// 4. 检查是否是断路器或负荷开关（开合设备）
	isSwitchDevice := sw.Type == constant.EQUIPMENT_BK || sw.Type == constant.EQUIPMENT_SW
	if isSwitchDevice {
		// 4.1 检查是否挂牌 - 从缓存中获取设备挂牌信息
		devTagList := s.allDeviceTagsMap[devID]
		for _, devTagInfo := range devTagList {
			if devTagInfo == nil {
				continue
			}
			log.Info("设备挂牌信息", zap.String("devId", devID), zap.String("牌类型", devTagInfo.TypeName))
			// 判断牌的属性是否阻止隔离操作
			// lockRemoteControl=1: 闭锁遥控; lockClosing=1: 禁止合; lockOpening=1: 禁止分
			if devTagInfo.LockRemoteControl == 1 || devTagInfo.LockOpening == 1 || devTagInfo.LockClosing == 1 {
				log.Info("开关设备挂牌具有闭锁属性，不进行隔离",
					zap.String("设备名", device.Name),
					zap.String("牌类型", devTagInfo.TypeName))
				return &StopReason{
					Type:   StopTypeTagged,
					Reason: "挂牌设备:" + devTagInfo.TypeName,
				}, nil
			}
			if isolationBlockingTag(devTagInfo.TypeCode, devTagInfo.TypeName) {
				log.Info("设备挂牌在禁止列表中，不启动故障",
					zap.String("devId", devID), zap.String("牌类型", devTagInfo.TypeName))
				return &StopReason{
					Type:   StopTypeTagged,
					Reason: "挂牌设备:" + devTagInfo.TypeName,
				}, nil
			}
		}

		// 4.2 判断设备是否自动化
		parentID := device.ParentMrid
		if parentID == "" {
			log.Info("开关设备非自动化，不进行隔离", zap.String("设备名", device.Name))
			return &StopReason{
				Type:   StopTypeNotAuto,
				Reason: "非自动化设备",
			}, nil
		}

		// 4.3 终端是否在线（Redis key: iot:device:active:{parentMrid}）
		termMrid := FA_Terminal_ACTIVE + parentID
		val, err := s.redisClient.Get(context.Background(), termMrid).Result()
		if err != nil || val == "0" {
			log.Info("开关设备终端不在线，不进行隔离",
				zap.String("设备名", device.Name), zap.String("终端", parentID))
			return &StopReason{
				Type:   StopTypeTerminalOffline,
				Reason: "终端不在线",
			}, nil
		}

		// 4.4 判断设备退投运状态
		baseFaEquipment2, err2 := s.equipmentService.ListVo(context.Background(), parentID)
		if err2 != nil || baseFaEquipment2 == nil {
			log.Error("父设备台账查询失败，中止隔离搜索",
				zap.String("devId", devID), zap.String("父设备", parentID), zap.Error(err2))
			return nil, errors.WithCode(code.ErrBusinessCode, "设备[%s]父设备[%s]台账查询失败", devID, parentID)
		}
		activeStatus := device.DebugState
		activeStatus2 := baseFaEquipment2.DebugState
		if device.OperationStatus != 1 {
			if activeStatus != putdevstatus && activeStatus2 != putdevstatus {
				log.Info("开关设备设备退运，不进行区间判定", zap.String("devId", devID))
				return &StopReason{
					Type:   StopTypeDeviceNotFound,
					Reason: "二次设备不存在",
				}, nil
			}
		}
	}

	// 正常设备
	return &StopReason{
		Type:   StopTypeNormalDevice,
		Reason: "正常设备",
	}, nil
}

// getLoadSideNeighbors 获取负荷侧邻居节点
func (s *FaultAreaLoadSideSearcher) getLoadSideNeighbors(devID string) map[string]struct{} {
	result := make(map[string]struct{})
	current := s.graphFaData.Nodes[devID]
	if current == nil {
		return result
	}

	children, ok := s.graphFaData.AdjacencyMap[devID]
	if !ok {
		return result
	}

	for child := range children {
		result[child] = struct{}{}
	}
	return result
}

// GetAllStopPointDevIds 获取所有停止点
func (s *FaultAreaLoadSideSearcher) GetAllStopPointDevIds() map[string]struct{} {
	s.mu.Lock()
	defer s.mu.Unlock()
	res := make(map[string]struct{}, len(s.stopPointDevIDs))
	for id := range s.stopPointDevIDs {
		res[id] = struct{}{}
	}
	return res
}

func (s *FaultAreaLoadSideSearcher) GetAllSearchedDevIds() map[string]struct{} {
	s.mu.Lock()
	defer s.mu.Unlock()
	res := make(map[string]struct{}, len(s.allSearchedDevIDs))
	for id := range s.allSearchedDevIDs {
		res[id] = struct{}{}
	}
	return res
}

// 工具函数：清空map
func clearMap[T any](m map[string]T) {
	for k := range m {
		delete(m, k)
	}
}
