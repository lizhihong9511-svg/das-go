package service

import (
	"container/list"
	"context"
	"log/slog"

	"git.utapp.cn/das-go/internal/das-fault-server/constant"
	"git.utapp.cn/das-go/internal/das-fault-server/service/load_transfer/dto"
	graphapi "git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/pkg/httpclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"go.uber.org/zap"
)

/**
 * @author wangshuo1
 * @time 2026/6/10 08:56
 * @desc
 * @version 1.0
 */

// TopoTransferBlockAndRoute 负荷转供拓扑块与路径搜索类
/*
1. 支持广度优先搜索(BFS)和深度优先搜索(DFS)
2. 支持可配置的搜索方向（电源侧、负荷侧、两侧）
3. 通过 conchk() 方法进行连接检查，判断设备是否属于转供块或转供路径
4. 自动排除故障边界设备

检索配置参数说明：
- searchKind: 1=深度优先检索(DFS), 2=广度优先检索(BFS)
- searchDirection: 1=电源侧方向, 2=负荷侧方向, 3=两侧方向
- searchState: 1=标准态, 2=实时态, 3=仿真态, 4=临时断面
*/
type TopoTransferBlockAndRoute struct {

	// ========== 检索配置参数 ==========
	SearchKind      int // 1-深度优先，2-广度优先（默认BFS）
	SearchDirection int // 1-电源侧，2-负荷侧，3-两侧（默认）
	SearchState     int // 1-标准态,2-实时态,3-仿真态,4-临时断面（默认实时态）

	// ========== 输入参数 ==========
	GraphFaData         *graphapi.GraphFaData
	GraphId             string
	StartDevId          string
	BlockDevIds         map[string]struct{} // 转供块设备集合（线路所有设备）
	TransferDevIds      map[string]struct{} // 转供设备集合（停电设备）
	RemoveEquipIds      map[string]struct{} // 故障边界设备集合
	ConnectedEquipIds   map[string]struct{} // 已连接设备集合
	ProcessedEquipIds   map[string]struct{} // 已处理的转供设备集合
	AllTopoSearchKey    map[string]interface{}
	TopoAnalysisService httpclient.TopoAnalysisService
	EquipmentService    httpclient.EquipmentService

	// ========== 搜索结果 ==========
	RouteAndBlock *dto.RouteAndBlock

	// ========== 内部状态 ==========
	VisitedDevs        map[string]struct{} // 已访问设备
	DevParentMap       map[string]string   // 设备->父设备
	DevLevelMap        map[string]int      // 设备层级
	InsulateEquipIds   map[string]struct{} // 隔离开关
	PathPowerSourceMap map[string]string   // 路径电源点映射
}

// NewTopoTransferBlockAndRoute 构造函数
func NewTopoTransferBlockAndRoute(
	graphFaData *graphapi.GraphFaData,
	graphId string,
	startDevId string,
	blockDevIds map[string]struct{},
	transferDevIds map[string]struct{},
	removeEquipIds map[string]struct{},
	connectedEquipIds map[string]struct{},
	processedEquipIds map[string]struct{},
	allTopoSearchKey map[string]interface{},
	topoAnalysisService httpclient.TopoAnalysisService,
	equipmentService httpclient.EquipmentService,
) *TopoTransferBlockAndRoute {
	// 空值初始化
	if blockDevIds == nil {
		blockDevIds = make(map[string]struct{})
	}
	if transferDevIds == nil {
		transferDevIds = make(map[string]struct{})
	}
	if removeEquipIds == nil {
		removeEquipIds = make(map[string]struct{})
	}
	if connectedEquipIds == nil {
		connectedEquipIds = make(map[string]struct{})
	}
	if processedEquipIds == nil {
		processedEquipIds = make(map[string]struct{})
	}

	return &TopoTransferBlockAndRoute{
		SearchKind:          2, // 默认BFS
		SearchDirection:     3, // 默认两侧
		SearchState:         2, // 默认实时态
		GraphFaData:         graphFaData,
		GraphId:             graphId,
		StartDevId:          startDevId,
		BlockDevIds:         blockDevIds,
		TransferDevIds:      transferDevIds,
		RemoveEquipIds:      removeEquipIds,
		ConnectedEquipIds:   connectedEquipIds,
		ProcessedEquipIds:   processedEquipIds,
		AllTopoSearchKey:    allTopoSearchKey,
		TopoAnalysisService: topoAnalysisService,
		EquipmentService:    equipmentService,
		RouteAndBlock:       dto.NewRouteAndBlock(),
		VisitedDevs:         make(map[string]struct{}),
		DevParentMap:        make(map[string]string),
		DevLevelMap:         make(map[string]int),
		InsulateEquipIds:    make(map[string]struct{}),
		PathPowerSourceMap:  make(map[string]string),
	}
}

// Swknsrh 执行拓扑搜索（入口方法）
func (t *TopoTransferBlockAndRoute) Swknsrh(startDevId string) {
	log.Info("TopTransferBlockAndRoute: 开始拓扑搜索",
		zap.String("startDev", startDevId),
		zap.Int("searchKind", t.SearchKind),
		zap.Int("searchDirection", t.SearchDirection))

	if !t.conchk(startDevId) {
		slog.Warn("TopTransferBlockAndRoute: 起始设备无效或已被排除", "devId", startDevId)
		return
	}

	// 选择搜索策略
	if t.SearchKind == 1 {
		t.dfsSearch(startDevId, 0)
	} else {
		t.bfsSearch(startDevId)
	}

	// 设置结果
	t.RouteAndBlock.StartDevId = startDevId
	t.RouteAndBlock.AllEquipIds = t.VisitedDevs
	t.RouteAndBlock.InsEquipIds = t.InsulateEquipIds
	t.RouteAndBlock.PathPowerSourceMap = copyMap(t.PathPowerSourceMap)

	log.Info("TopTransferBlockAndRoute: 拓扑搜索完成",
		zap.Int("设备总数", len(t.VisitedDevs)),
		zap.Int("路径设备数", len(t.RouteAndBlock.RouteEquipIds)),
		zap.Int("块设备数", len(t.RouteAndBlock.BlockEquipIds)))
}

// conchk 连接检查方法
// 判断当前设备是否属于转供块或转供路径
// return: true=继续搜索，false=停止搜索
func (t *TopoTransferBlockAndRoute) conchk(devId string) bool {
	// 不在转供块中，直接返回
	if _, ok := t.BlockDevIds[devId]; !ok {
		return false
	}

	// 已处理过，跳过
	if _, ok := t.ProcessedEquipIds[devId]; ok {
		return false
	}

	// 获取设备状态
	connectSw := t.getConnectSwitchStatus(devId, t.GraphId)
	onOff := t.getOnOffStatus(devId)
	isOkIn := t.getIsOkInStatus(devId)

	// 保存到转供块
	t.RouteAndBlock.AddBlockEquip(devId)
	t.VisitedDevs[devId] = struct{}{}
	t.ProcessedEquipIds[devId] = struct{}{}

	// 判断联络开关并记录转供路径（联络开关 且 可操作 且 处于分位）
	if connectSw == 1 && isOkIn == 0 && onOff == 0 {
		t.RouteAndBlock.AddRouteEquip(devId)
	}

	// 排除设备（故障边界），记录隔离开关
	if _, ok := t.RemoveEquipIds[devId]; ok {
		switchDTO := t.GraphFaData.Nodes[devId]
		if switchDTO != nil {
			devType := switchDTO.Type
			if devType == constant.EQUIPMENT_BK || devType == constant.EQUIPMENT_SW {
				t.InsulateEquipIds[devId] = struct{}{}
			}
		}
		return false
	}

	return true
}

// bfsSearch 广度优先搜索
func (t *TopoTransferBlockAndRoute) bfsSearch(startDevId string) {
	queue := list.New()
	queue.PushBack(startDevId)
	t.VisitedDevs[startDevId] = struct{}{}
	t.DevLevelMap[startDevId] = 0

	for queue.Len() > 0 {
		elem := queue.Front()
		queue.Remove(elem)
		currentDevId := elem.Value.(string)
		currentLevel := t.DevLevelMap[currentDevId]

		log.Debug("BFS处理设备", zap.String("devId", currentDevId), zap.Int("level", currentLevel))

		neighbors := t.getNeighbors(currentDevId)
		for _, neighborId := range neighbors {
			// 已访问跳过
			if _, ok := t.VisitedDevs[neighborId]; ok {
				continue
			}

			if !t.conchk(neighborId) {
				continue
			}

			// 记录父节点和层级
			t.DevParentMap[neighborId] = currentDevId
			t.DevLevelMap[neighborId] = currentLevel + 1
			queue.PushBack(neighborId)
		}
	}
}

// dfsSearch 深度优先搜索
func (t *TopoTransferBlockAndRoute) dfsSearch(devId string, level int) {
	log.Debug("DFS处理设备", zap.String("devId", devId), zap.Int("level", level))

	neighbors := t.getNeighbors(devId)
	for _, neighborId := range neighbors {
		if _, ok := t.VisitedDevs[neighborId]; ok {
			continue
		}

		if !t.conchk(neighborId) {
			continue
		}

		t.DevParentMap[neighborId] = devId
		t.DevLevelMap[neighborId] = level + 1
		t.dfsSearch(neighborId, level+1)
	}
}

// getNeighbors 获取设备邻居（根据搜索方向）
func (t *TopoTransferBlockAndRoute) getNeighbors(devId string) []string {
	neighbors := make([]string, 0)
	currentSwitch := t.GraphFaData.Nodes[devId]
	if currentSwitch == nil {
		return neighbors
	}

	adjacencyMap := t.GraphFaData.AdjacencyMap
	parentMap := t.GraphFaData.ParentMap

	// 负荷侧方向
	if t.SearchDirection == 2 || t.SearchDirection == 3 {
		children := adjacencyMap[currentSwitch.ID]
		for child := range children {
			neighbors = append(neighbors, child)
		}
	}

	// 电源侧方向
	if t.SearchDirection == 1 || t.SearchDirection == 3 {
		parent := parentMap[currentSwitch.ID]
		if parent != "" {
			// 父节点未访问：添加父节点+兄弟节点
			if _, visited := t.VisitedDevs[parent]; !visited {
				neighbors = append(neighbors, parent)
				parentChildren := adjacencyMap[parent]
				for sibling := range parentChildren {
					if sibling != devId {
						neighbors = append(neighbors, sibling)
					}
				}
				return neighbors
			}

			// 父节点已访问：只添加子节点
			if _, visited := t.VisitedDevs[parent]; visited {
				children := adjacencyMap[currentSwitch.ID]
				for child := range children {
					neighbors = append(neighbors, child)
				}
			}
		}
	}

	return neighbors
}

// getConnectSwitchStatus 获取设备联络开关状态
// return: 0=非联络，1=单侧联络
func (t *TopoTransferBlockAndRoute) getConnectSwitchStatus(devId, graphId string) int {
	switchDTO := t.GraphFaData.Nodes[devId]
	if switchDTO == nil {
		return 0
	}

	devType := switchDTO.Type
	if devType != constant.EQUIPMENT_BK && devType != constant.EQUIPMENT_SW {
		return 0
	}

	if t.TopoAnalysisService == nil {
		log.Warn("TopTransferBlockAndRoute: 拓扑服务未注入，视为非联络开关", zap.String("devId", devId))
		return 0
	}
	electricSides, err := t.TopoAnalysisService.GetDeviceElectricSides(context.Background(), graphId, devId)
	if err != nil {
		log.Error("TopTransferBlockAndRoute: 获取设备电气侧失败", zap.String("devId", devId), zap.Error(err))
		return 0
	}

	if electricSides == nil || len(electricSides) < 2 {
		return 0
	}

	var (
		hasPowerSide bool
		hasLoadSide  bool
		powerId      string
	)

	for _, side := range electricSides {
		if side == nil || side.Type == "" {
			continue
		}
		if side.Type == graphapi.PowerSide {
			hasPowerSide = true
			powerId = side.PowerDeviceID
		}
		if side.Type == graphapi.LoadSide {
			hasLoadSide = true
		}
	}

	if hasPowerSide && hasLoadSide {
		t.PathPowerSourceMap[devId] = powerId
		log.Debug("设备是联络开关", zap.String("devId", devId))
		return 1
	}

	return 0
}

// getOnOffStatus 获取设备合分状态
// return: 0=分位，1=合位
func (t *TopoTransferBlockAndRoute) getOnOffStatus(devId string) int {
	switchDTO := t.GraphFaData.Nodes[devId]
	if switchDTO == nil {
		return 0
	}
	// isOpen=true=分位(0)，false=合位(1)
	if switchDTO.IsOpen {
		return 0
	}
	return 1
}

// getIsOkInStatus 获取设备可操作状态
// return: 0=可操作，1=不可操作

func (t *TopoTransferBlockAndRoute) getIsOkInStatus(devId string) int {
	if t.EquipmentService == nil {
		log.Debug("TopTransferBlockAndRoute: 设备服务未注入，默认可操作", zap.String("devId", devId))
		return 0
	}
	deviceInfo, err := t.EquipmentService.ListVo(context.Background(), devId)
	if err != nil {
		log.Error("TopTransferBlockAndRoute: 查询配置服务->查询设备台账失败", zap.String("devId", devId), zap.Error(err))
		return 1
	}
	if deviceInfo == nil {
		log.Debug("TopTransferBlockAndRoute: 查询配置服务->设备台账信息为空", zap.String("devId", devId))
		return 1
	}
	if deviceInfo.ParentMrid == "" {
		// 该联络开关不是自动化开关
		log.Debug("TopTransferBlockAndRoute: 联络开关设备不是自动化开关", zap.String("devId", devId), zap.String("devName", deviceInfo.Name))
		return 1
	}
	return 0
}

// SetAllTopoSearchKey 设置拓扑搜索关键字
func (t *TopoTransferBlockAndRoute) SetAllTopoSearchKey(key map[string]interface{}) {
	t.AllTopoSearchKey = key
}

// ---------------- 工具函数 ----------------
// mapToSet map转切片
func mapToSet(m map[string]struct{}) []string {
	res := make([]string, 0, len(m))
	for k := range m {
		res = append(res, k)
	}
	return res
}

// copyMap 深拷贝string map
func copyMap(m map[string]string) map[string]string {
	res := make(map[string]string, len(m))
	for k, v := range m {
		res[k] = v
	}
	return res
}
