package service

import (
	"context"
	"fmt"
	"git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/das-graph-server/enums"
	"git.utapp.cn/das-go/internal/das-graph-server/model"
	"git.utapp.cn/das-go/internal/das-graph-server/store/graphdatabase"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/converter"
	"git.utapp.cn/das-go/internal/pkg/httpclient/yfkclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/dgraph-io/ristretto"
	"github.com/redis/go-redis/v9"
	"strings"
	"time"
)

// 全局缓存实例
var graphNodeCache *ristretto.Cache

func init() {
	// 创建一个支持最多10000个key，1分钟过期时间的缓存
	cache, err := ristretto.NewCache(&ristretto.Config{
		NumCounters: 10000,    // number of keys to track frequency of (LRU近似).
		MaxCost:     20 << 20, // 最多20M
		BufferItems: 4,
	})
	if err != nil {
		log.Errorf("初始化缓存失败: %v", err)
	} else {
		graphNodeCache = cache
	}
}

type TopoToolbox interface {
	QueryGraphById(ctx context.Context, graphId string, level enums.GraphLevel) (*model.Graph, error)
	QueryRelatedGraphIds(ctx context.Context, graphId string) []string
	GetGraphNodeByIds(ctx context.Context, nodeIds []string) (map[string]*model.GraphNode, error)
	QueryFeederConnectionTopology(ctx context.Context, feederId string) (*model.Graph, error)
	QueryAdjacentFaGraphAndFeederTopology(ctx context.Context, feederId string) (map[string]string, error)
	GetDeviceElectricSides(ctx context.Context, graphId string, switchId string) ([]*api.DeviceElectricSide, error)
	QueryAllFeederConnectionTopology(ctx context.Context, feederIds []string) (*model.Graph, error)
}

type topoToolBoxSrv struct {
	srv *Service
}

func newTopoToolbox(srv *Service) TopoToolbox {
	return &topoToolBoxSrv{srv: srv}
}

func (s *topoToolBoxSrv) QueryAllFeederConnectionTopology(ctx context.Context, feederIds []string) (*model.Graph, error) {
	graphToFeedersMap := make(map[string]string)
	// 1. 批量获取馈线信息，按图ID分组
	for _, feederId := range feederIds {
		data, err := yfkclient.NewYfkHttpClient().BaseFeederService().GetFeeder(feederId)
		if err != nil {
			continue
		}
		graphToFeedersMap[data.MonitorGraph] = feederId
	}
	// 2. 合并所有图的拓扑数据
	mergedAdjacencyMap := make(map[string]map[string]struct{})
	allNodeIds := make(map[string]struct{})
	// 2. 对每个图查询邻接关系
	for graphId, feederId := range graphToFeedersMap {
		graphAdjacencyMap, err := s.queryFeederAdjacencyMap(ctx, graphId, []string{feederId})
		if err != nil {
			return nil, err
		}
		// 3. 合并到总邻接表
		s.mergeAdjacencyMaps(mergedAdjacencyMap, graphAdjacencyMap)
		// 4. 收集所有节点ID
		for nodeId := range graphAdjacencyMap {
			allNodeIds[nodeId] = struct{}{}
			for neighborId := range graphAdjacencyMap[nodeId] {
				allNodeIds[neighborId] = struct{}{}
			}
		}
	}
	if len(mergedAdjacencyMap) == 0 {
		return &model.Graph{
			GraphID:       feederIds[0],
			GraphNodes:    make(map[string]*model.GraphNode),
			AdjacencyList: make(map[string]map[string]struct{}),
		}, nil
	}
	nodeIds := make([]string, 0, len(allNodeIds))
	for nodeId := range allNodeIds {
		nodeIds = append(nodeIds, nodeId)
	}
	nodeMap, _ := s.GetGraphNodeByIds(ctx, nodeIds)

	return &model.Graph{
		GraphID:       feederIds[0],
		GraphNodes:    nodeMap,
		AdjacencyList: mergedAdjacencyMap,
	}, nil
}
func (s *topoToolBoxSrv) mergeAdjacencyMaps(target, source map[string]map[string]struct{}) {
	for nodeId, neighbors := range source {
		if _, exists := target[nodeId]; !exists {
			target[nodeId] = make(map[string]struct{})
		}
		for neighborId := range neighbors {
			target[nodeId][neighborId] = struct{}{}
		}
	}
}
func (s *topoToolBoxSrv) queryFeederAdjacencyMap(ctx context.Context, graphId string, feederIds []string) (map[string]map[string]struct{}, error) {
	feederIdList := make([]string, 0, len(feederIds))
	for _, fid := range feederIds {
		escapedId := strings.ReplaceAll(fid, "'", "\\'")
		feederIdList = append(feederIdList, "'"+escapedId+"'")
	}
	feederIdListStr := "[" + strings.Join(feederIdList, ",") + "]"

	escapedGraphId := strings.ReplaceAll(graphId, "'", "\\'")

	query := fmt.Sprintf(
		"MATCH(f:FILE {id:'%s'}) WITH f as f \n"+
			"MATCH(n)-[r:Connect]->(m:GRAPH_NODE)-[:FILE_TO]->(f) \n"+
			"WHERE n.EquipmentContainer IN %s \n"+
			"   OR n.EquipmentBelongtoFeeder IN %s \n"+
			"   OR ((n.type = 'Breaker' OR n.type ='LoadBreakSwitch') AND n.normalOpen = 'true')\n"+
			"   OR ((n.type = 'Breaker' OR n.type ='BusbarSection')\n"+
			"        AND n.EquipmentContainer STARTS WITH 'PD_30000000_'\n"+
			"        AND n.fileName CONTAINS '%s')\n"+
			"RETURN n.id, m.id",
		escapedGraphId,
		feederIdListStr,
		feederIdListStr,
		escapedGraphId,
	)

	result, err := s.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, nil, nil)
	if err != nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "查询馈线连接拓扑失败: %v", err)
	}

	adjacencyMap := make(map[string]map[string]struct{})
	for result.Next() {
		record := result.Record()
		id1Value, exists1 := record.Get("n.id")
		id2Value, exists2 := record.Get("m.id")

		if !exists1 || !exists2 {
			continue
		}

		id1, ok1 := id1Value.(string)
		id2, ok2 := id2Value.(string)

		if !ok1 || !ok2 {
			continue
		}

		if _, exists := adjacencyMap[id1]; !exists {
			adjacencyMap[id1] = make(map[string]struct{})
		}
		if _, exists := adjacencyMap[id2]; !exists {
			adjacencyMap[id2] = make(map[string]struct{})
		}

		adjacencyMap[id1][id2] = struct{}{}
		adjacencyMap[id2][id1] = struct{}{}
	}

	return adjacencyMap, nil
}
func (s *topoToolBoxSrv) QueryGraphById(ctx context.Context, graphId string, level enums.GraphLevel) (*model.Graph, error) {
	startTime := time.Now()
	defer func() {
		duration := time.Since(startTime)
		log.Debugf("QueryGraphById 执行时间: %v", duration)
	}()
	graphIds := make([]string, 0)
	if level == enums.LevelTwo {
		graphIds = s.QueryRelatedGraphIds(ctx, graphId)
	} else {
		graphIds = append(graphIds, graphId)
	}
	// 根据给定的图形id查询图形数据
	queryTime := time.Now()
	// 这里只会获取具有连接关系的节点，如果是孤立的节点则无法获取
	relationships, err := s.QueryNodeConnectRelationshipByGraphIds(ctx, graphIds)
	log.Debugf("QueryNodeConnectRelationshipByGraphIds 执行时间: %v", time.Since(queryTime))
	if err != nil {
		return nil, err
	}
	// 从relationships中提取所有节点ID
	nodeIds := make([]string, 0)
	existingNodeSet := make(map[string]bool)

	// 遍历relationships获取所有节点ID
	for sourceNodeId, targetNodes := range relationships {
		if !existingNodeSet[sourceNodeId] {
			nodeIds = append(nodeIds, sourceNodeId)
			existingNodeSet[sourceNodeId] = true
		}

		for targetNodeId := range targetNodes {
			if !existingNodeSet[targetNodeId] {
				nodeIds = append(nodeIds, targetNodeId)
				existingNodeSet[targetNodeId] = true
			}
		}
	}
	queryTime = time.Now()
	nodes, err := s.GetGraphNodeByIds(ctx, nodeIds)
	log.Debugf("GetGraphNodeByIds 执行时间: %v", time.Since(queryTime))
	if err != nil {
		return nil, err
	}

	filteredRelationships := make(map[string]map[string]struct{})
	for sourceNodeId, targetNodes := range relationships {
		if !existingNodeSet[sourceNodeId] {
			continue
		}
		for targetNodeId := range targetNodes {
			if !existingNodeSet[targetNodeId] {
				continue
			}

			if _, exists := filteredRelationships[sourceNodeId]; !exists {
				filteredRelationships[sourceNodeId] = make(map[string]struct{})
			}
			filteredRelationships[sourceNodeId][targetNodeId] = struct{}{}
		}
	}
	// 添加开关实时数据
	switchIds := make(map[string]struct{}, 0)
	for node := range nodes {
		if nodes[node].HasLabel("Switch") {
			switchIds[nodes[node].ID] = struct{}{}
		}
	}
	queryTime = time.Now()
	yxData, err := s.batchQueryDeviceYxData(switchIds, ":SwitchPos")
	log.Debugf("batchQueryDeviceYxData 执行时间: %v", time.Since(queryTime))
	if err != nil {
		return nil, err
	}

	graph := &model.Graph{GraphID: graphId, GraphNodes: nodes, AdjacencyList: filteredRelationships}
	graph.UpdateSwitchNodeYxData(yxData)
	return graph, nil
}

// QueryRelatedGraphIds
// 查询与给定图形ID相关的所有图形ID
// 根据联络开关去关联
func (s *topoToolBoxSrv) QueryRelatedGraphIds(ctx context.Context, graphId string) []string {
	query := fmt.Sprintf(
		"MATCH (n:GRAPH_NODE:ConductingEquipment)-[:FILE_TO]->(:FILE {id:'%s'})\n"+
			"WITH n WHERE n.type='Breaker' AND n.normalOpen='true' WITH n as linkSwitch\n"+
			"MATCH(linkSwitch)-[:FILE_TO]->(f:FILE) \n "+
			"RETURN COLLECT(DISTINCT f.id) as graphIds", graphId)
	result, err := s.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, nil, nil)
	if err != nil {
		log.Errorf("查询相关图形ID失败: %v", err)
		return []string{graphId}
	}
	var graphIds []string
	if result.Next() {
		record := result.Record()
		values, _ := record.Get("graphIds")
		// 将查询结果转换为字符串切片
		if ids, ok := values.([]interface{}); ok {
			for _, id := range ids {
				if idStr, ok := id.(string); ok {
					graphIds = append(graphIds, idStr)
				}
			}
		}
	}
	if len(graphIds) == 0 {
		graphIds = append(graphIds, graphId)
	}
	return graphIds
}

// QueryNodeConnectRelationshipByGraphIds 获取指定图形下节点的连接关系
func (s *topoToolBoxSrv) QueryNodeConnectRelationshipByGraphIds(ctx context.Context, graphIds []string) (map[string]map[string]struct{}, error) {
	// 这里有两种查询方法
	/**
	 * 方法1： 这里会全表扫描所有的节点，然后筛选过滤条件
	 * MATCH (n)-[r:Connect]->(m)
	 * WHERE ANY(id IN split(n.fileName,'###') WHERE id IN [graphArrStr])
	 * AND ANY(id IN split(m.fileName,'###') WHERE id IN [graphArrStr])
	 * RETURN n,m");
	 */

	/**
	 * 方法2： 先通过文件索引查找指定的节点，然后查询节点下的连接关系
	 * 该方式会出现重复的记录比如 A、B图都存在关系 (n1)-[:Connect]-> (n2)
	 * (A)-[:FILE_TO]<-n1-[:Connect]-> n2-[:FILE_TO]->(B)
	 * (A)-[:FILE_TO]<-n1-[:Connect]-> n2-[:FILE_TO]->(A)
	 * (B)-[:FILE_TO]<-n1-[:Connect]-> n2-[:FILE_TO]->(A)
	 * (B)-[:FILE_TO]<-n1-[:Connect]-> n2-[:FILE_TO]->(B)
	 * 如果多张图都描述着同一个连接关系，该方法2较方法1稍微耗时一点（节点数量较少的时候），但是相对于方法1全表扫描而言，该耗时可以忽略不急
	 * 节点数量达到20w以后，方式2性能远优于方式1
	 */
	// 构建图形ID查询字符串
	graphArrStr := make([]string, len(graphIds))
	for i, id := range graphIds {
		graphArrStr[i] = fmt.Sprintf("'%s'", id)
	}
	graphArrJoined := strings.Join(graphArrStr, ",")
	// 如果图形ID数量为1，则添加额外的查询条件，只查询指定的图形ID连接关系
	cond := ""
	if len(graphIds) == 1 {
		cond = " AND m.fileName CONTAINS '" + graphIds[0] + "' "
	}
	// 首先查询总的连接关系数量
	countQuery := fmt.Sprintf(
		"MATCH (f1:FILE)<-[:FILE_TO]-(n:GRAPH_NODE)-[r:Connect]->(m:GRAPH_NODE)"+
			" WHERE  f1.id in [%s]"+cond+
			" WITH COLLECT(DISTINCT(id(r))) as relations"+
			" RETURN SIZE(relations) as total", graphArrJoined)

	countResult, err := s.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(countQuery, nil, nil)
	if err != nil {
		log.Errorf("查询连接关系总数失败: %v", err)
		return nil, err
	}

	var totalNode int64
	if countResult.Next() {
		record := countResult.Record()
		totalValue, exists := record.Get("total")
		if !exists {
			log.Errorf("查询结果中没有找到total字段")
			return nil, fmt.Errorf("查询结果中没有找到total字段")
		}
		if total, ok := totalValue.(int64); ok {
			totalNode = total
		} else {
			log.Errorf("total字段不是期望的类型")
			return nil, fmt.Errorf("total字段不是期望的类型")
		}
	}
	// 使用map[string]map[string]struct{}来模拟Map<String, Set<String>>
	relationMap := make(map[string]map[string]struct{})

	// 分批查询连接关系，每批最多20000条
	const batchSize = 20000
	for i := int64(0); i < totalNode; i += batchSize {
		query := fmt.Sprintf(
			"MATCH (f1:FILE)<-[:FILE_TO]-(n:GRAPH_NODE)-[r:Connect]->(m:GRAPH_NODE)"+
				" WHERE f1.id in [%s]"+cond+
				" RETURN DISTINCT n.id as nid,m.id as mid ORDER BY n.id SKIP %d LIMIT %d",
			graphArrJoined, i, batchSize)

		result, err := s.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, nil, nil)
		if err != nil {
			log.Errorf("查询连接关系失败: %v", err)
			continue
		}

		for result.Next() {
			record := result.Record()
			nidValue, nidExists := record.Get("nid")
			midValue, midExists := record.Get("mid")

			if !nidExists || !midExists {
				continue
			}

			nid, ok1 := nidValue.(string)
			mid, ok2 := midValue.(string)

			if !ok1 || !ok2 {
				continue
			}

			// 如果nid对应的map不存在，则创建
			if _, exists := relationMap[nid]; !exists {
				relationMap[nid] = make(map[string]struct{})
			}

			// 添加mid到nid的连接关系中
			relationMap[nid][mid] = struct{}{}
		}

	}

	return relationMap, nil
}

// GetGraphNodeByIds 获取节点信息
func (s *topoToolBoxSrv) GetGraphNodeByIds(ctx context.Context, nodeIds []string) (map[string]*model.GraphNode, error) {
	nodeMap := make(map[string]*model.GraphNode)
	notFoundIds := make([]string, 0)

	// 首先从缓存中获取节点
	for _, nid := range nodeIds {
		if val, found := graphNodeCache.Get(nid); found {
			if node, ok := val.(*model.GraphNode); ok {
				// 克隆节点（不包含遥信属性）
				nodeMap[nid] = node.CloneWithoutYxData()
			}
		} else {
			notFoundIds = append(notFoundIds, nid)
		}
	}

	log.Debugf("节点查询缓存命中数量: %d/%d", len(nodeIds)-len(notFoundIds), len(nodeIds))
	// 如果有未命中的节点，则从数据库查询
	if len(notFoundIds) > 0 {
		// 批量处理，每批最多2000个节点
		const batchSize = 2000
		for i := 0; i < len(notFoundIds); i += batchSize {
			end := i + batchSize
			if end > len(notFoundIds) {
				end = len(notFoundIds)
			}
			batchList := notFoundIds[i:end]

			// 构建查询语句
			idList := make([]string, len(batchList))
			for j, id := range batchList {
				idList[j] = fmt.Sprintf("'%s'", id)
			}
			query := fmt.Sprintf("MATCH(n:GRAPH_NODE) WHERE n.id in [%s] RETURN n",
				strings.Join(idList, ","))

			result, err := s.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, nil, nil)
			if err != nil {
				log.Errorf("查询节点信息失败: %v", err)
				continue
			}

			for result.Next() {
				record := result.Record()
				nodeValue, exists := record.Get("n")
				if !exists {
					continue
				}

				// 将查询结果转换为GraphNode对象
				node, err := convertToGraphNode(nodeValue)
				if err != nil {
					log.Errorf("转换节点数据失败: %v", err)
					continue
				}

				// 克隆节点（不包含遥信属性）
				clonedNode := node.CloneWithoutYxData()
				nodeMap[node.ID] = clonedNode

				// 将节点添加到缓存，设置成本为1，过期时间为5分钟
				graphNodeCache.SetWithTTL(node.ID, node, 1, 5*time.Minute)
			}
		}
	}

	return nodeMap, nil
}
func (s *topoToolBoxSrv) QueryFeederConnectionTopology(ctx context.Context, feederId string) (*model.Graph, error) {
	// 首先查询馈线对应的主图ID
	query := "MATCH(f:Feeder) WHERE f.id = $feederId\n" +
		"RETURN f.mainFeederGraphId, f.fileName"
	params := map[string]interface{}{"feederId": feederId}
	result, err := s.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, params, nil)
	if err != nil {
		log.Errorf("当前馈线id与图模馈线id不一致: %v", err)
		return nil, err
	}
	var graphId string
	if result.Next() {
		record := result.Record()
		graphIdValue, _ := record.Get("f.mainFeederGraphId")
		fileNameValue, _ := record.Get("f.fileName")
		if id, ok := graphIdValue.(string); ok {
			graphId = id
		} else if id, ok = fileNameValue.(string); ok {
			// 没有找到 mainFeederGraphId,但是fileName只有一个图ID
			if strings.Index(id, FileNameDelimiter) == -1 {
				graphId = id
			}
		}
	}
	if graphId == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "没有找到馈线对应的图id,馈线:%s", feederId)
	}
	query = "MATCH(f:FILE {id: $graphId}) WITH f as f \n" +
		"MATCH(n)-[r:Connect]->(m:GRAPH_NODE)-[:FILE_TO]->(f) \n" +
		"WHERE n.EquipmentContainer = $feederId OR n.EquipmentBelongtoFeeder = $feederId \n" +
		// 联络开关需要保留,即使不是本馈线上的
		"OR((n.type = 'Breaker' OR n.type ='LoadBreakSwitch') AND n.normalOpen = 'true')\n" +
		// 加上出线开关、站内母线
		// 母线会与其他的馈线相交，因此与母线相连的节点可能不属于馈线下的
		"OR((n.type = 'Breaker' OR n.type ='BusbarSection')\n" +
		"   AND n.EquipmentContainer STARTS WITH 'PD_30000000_')\n" +
		"RETURN n.id,m.id"
	params = map[string]interface{}{"feederId": feederId, "graphId": graphId}
	result, err = s.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, params, nil)
	if err != nil {
		log.Errorf("查询馈线连接拓扑失败: %v", err)
		return nil, err
	}

	adjacencyMap := make(map[string]map[string]struct{})
	for result.Next() {
		record := result.Record()
		id1Value, _ := record.Get("n.id")
		id2Value, _ := record.Get("m.id")

		id1, _ := id1Value.(string)
		id2, _ := id2Value.(string)

		// 初始化map如果不存在
		if _, exists := adjacencyMap[id1]; !exists {
			adjacencyMap[id1] = make(map[string]struct{})
		}
		if _, exists := adjacencyMap[id2]; !exists {
			adjacencyMap[id2] = make(map[string]struct{})
		}

		// 添加双向连接
		adjacencyMap[id1][id2] = struct{}{}
		adjacencyMap[id2][id1] = struct{}{}
	}

	// 获取节点ID列表
	nodeIds := make([]string, 0, len(adjacencyMap))
	for nodeId := range adjacencyMap {
		nodeIds = append(nodeIds, nodeId)
	}

	// 获取节点信息
	nodeMap, err := s.GetGraphNodeByIds(ctx, nodeIds)
	if err != nil {
		log.Errorf("获取馈线节点信息失败: %v", err)
		return nil, err
	}
	// 添加开关实时数据
	switchIds := make(map[string]struct{}, 0)
	for node := range nodeMap {
		if nodeMap[node].HasLabel("Switch") {
			switchIds[nodeMap[node].ID] = struct{}{}
		}
	}
	yxData, err := s.batchQueryDeviceYxData(switchIds, ":SwitchPos")
	graph := &model.Graph{
		GraphID:       graphId,
		GraphNodes:    nodeMap,
		AdjacencyList: adjacencyMap,
	}
	graph.UpdateSwitchNodeYxData(yxData)
	return graph, nil
}
func (s *topoToolBoxSrv) QueryAdjacentFaGraphAndFeederTopology(ctx context.Context, feederId string) (map[string]string, error) {
	feeder, err := yfkclient.NewYfkHttpClient().BaseFeederService().GetFeeder(feederId)
	if err != nil {
		return nil, err
	}
	if feeder.MonitorGraph == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "当前馈线没有绑定馈线监视图")
	}
	graph, err := s.srv.TopoToolbox().QueryGraphById(ctx, feeder.MonitorGraph, enums.LevelTwo)
	if err != nil {
		return nil, err
	}
	// 找出所有的联络开关
	linkNodes := make([]*model.GraphNode, 0)
	for _, node := range graph.GraphNodes {
		if node.IsLinkedSwitch() {
			linkNodes = append(linkNodes, node)
		}
	}
	// 找出联络开关量测的连接设备节点
	var feederIds = make(map[string]struct{})
	for _, linkNode := range linkNodes {
		paths := graph.FindShortestPaths(
			linkNode.ID,
			nil,
			func(n *model.GraphNode, p []*model.GraphNode) bool {
				return len(p) == 3
			},
			converter.IntPtr(3),
			nil,
		)
		// 联络开关 -> CN节点 -> 设备节点
		for _, path := range paths {
			if len(path) != 3 {
				continue
			}
			node := path[2]
			if node.GetProperty("EquipmentBelongtoFeeder") != "" {
				feederIds[node.GetProperty("EquipmentBelongtoFeeder")] = struct{}{}
			} else if node.GetProperty("EquipmentContainer") != "" {
				feederIds[node.GetProperty("EquipmentContainer")] = struct{}{}
			}
		}
	}
	var feeders = make([]string, 0)
	for id := range feederIds {
		feeders = append(feeders, id)
	}
	feederNodes, err := s.GetGraphNodeByIds(ctx, feeders)
	if err != nil {
		return nil, err
	}
	var result = make(map[string]string)
	for _, feederNode := range feederNodes {
		if feeder.MonitorGraph == feederNode.GetProperty("mainFeederGraphId") {
			continue
		}
		if feederNode.GetProperty("mainFeederGraphId") == "" {
			continue
		}
		result[feederNode.GetProperty("mainFeederGraphId")] = feederNode.ID
	}
	return result, nil
}

func (s *topoToolBoxSrv) GetDeviceElectricSides(ctx context.Context, graphId string, switchId string) ([]*api.DeviceElectricSide, error) {
	graph, err := s.QueryGraphById(ctx, graphId, enums.LevelTwo)
	if err != nil {
		return nil, err
	}
	switchNode := graph.GraphNodes[switchId]
	if switchNode == nil {
		return nil, errors.WithCode(code.ErrBusinessCode, "模型中不存在ID为[%s]的设备", switchId)
	}
	// 获取开关相邻侧节点
	neighbors := make([]*model.GraphNode, 0)
	if neighborMap, exists := graph.AdjacencyList[switchId]; exists {
		for neighborId := range neighborMap {
			if neighborNode, exists := graph.GraphNodes[neighborId]; exists {
				neighbors = append(neighbors, neighborNode)
			}
		}
	}
	// 正常情况下开关最多只有两侧方向
	if len(neighbors) > 2 {
		return nil, errors.WithCode(code.ErrBusinessCode, fmt.Sprintf("连接模型异常，开关[%s]有多侧连接方向:[%d]", switchId, len(neighbors)))
	}

	/*
	 * 以下逻辑处理的开关有最多只有两侧连接
	 * len(neighbors) == 1,该开关是叶子节点（通常为接地刀闸）
	 * len(neighbors) == 2,该开关是正常节点
	 */
	// 查找开关两侧的电源侧和负载侧
	var result []*api.DeviceElectricSide
	for _, startNode := range neighbors {
		// 这里仅需要知道有没有电源点对该侧供电即可，并不关心有多少电源点，所以使用最短路径算法搜索电源点即可
		path := graph.FindShortestPath(
			startNode.ID,
			func(n *model.GraphNode, p []*model.GraphNode) bool {
				// 不能往开关的对侧方向去找，只能沿着本侧方向找
				if n.ID == switchId {
					return true
				}
				return !n.IsClosed()
			},
			func(n *model.GraphNode, p []*model.GraphNode) bool {
				return n.IsPowerSource()
			},
			converter.IntPtr(200),
		)

		side := &api.DeviceElectricSide{
			ID: startNode.ID,
		}

		// 从某一侧出发能找到电源点，则该侧定义为电源侧,否则该侧为负载侧
		if path == nil || len(path) == 0 {
			// 没有找到供电路径,该侧定义为负载侧，没有电源节点
			side.Type = api.LoadSide
		} else {
			side.Type = api.PowerSide
			// 出线开关节点
			if len(path) >= 3 {
				side.PowerDeviceID = path[len(path)-3].ID
			} else {
				// 节点本身就是出线开关，那路径长度少于3个
				side.PowerDeviceID = switchId
			}
		}

		result = append(result, side)
	}

	return result, nil
}

// QueryAllConductiveEquipmentNodeIds 获取所有的导电设备节点ID
// getRelationMapByGraphIds只能获取到具有连接关系的节点，无法获取所有的节点
// 如果出现孤立节点，无法查询出来,所以这里需要额外查询
func (s *topoToolBoxSrv) QueryAllConductiveEquipmentNodeIds(ctx context.Context, graphIds []string) ([]string, error) {
	// 构建图形ID查询字符串
	graphArrStr := make([]string, len(graphIds))
	for i, id := range graphIds {
		graphArrStr[i] = fmt.Sprintf("'%s'", id)
	}
	graphArrJoined := strings.Join(graphArrStr, ",")

	query := fmt.Sprintf(
		// 这里需要先走FILE索引查询到f节点，然后通过f节点查询相关的n节点
		"MATCH(f:FILE) WHERE f.id in [%s] WITH f as f\n"+
			"MATCH(n:GRAPH_NODE)-[:FILE_TO]->(f:FILE) \n"+
			"WHERE (n:PowerSystemResource OR n:ConnectivityNode OR n:PoleCode) \n"+
			"AND NOT n:Analog AND NOT n:Discrete\n"+
			"RETURN COLLECT(DISTINCT(n.id)) as ids", graphArrJoined)

	result, err := s.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, nil, nil)
	if err != nil {
		log.Errorf("查询导电设备节点ID失败: %v", err)
		return nil, err
	}

	var nodeIds []string
	if result.Next() {
		record := result.Record()
		values, exists := record.Get("ids")
		if !exists {
			log.Errorf("查询结果中没有找到ids字段")
			return nil, fmt.Errorf("查询结果中没有找到ids字段")
		}

		// 将查询结果转换为字符串切片
		if ids, ok := values.([]interface{}); ok {
			for _, id := range ids {
				if idStr, ok := id.(string); ok {
					nodeIds = append(nodeIds, idStr)
				}
			}
		}
	}
	return nodeIds, nil
}

// batchQueryDeviceYxData 批量查询设备开关位置遥信数据
func (s *topoToolBoxSrv) batchQueryDeviceYxData(deviceIds map[string]struct{}, yxKey string) (map[string]*model.DeviceYxData, error) {
	// 将设备ID集合转换为有序列表
	deviceIdsList := make([]string, 0, len(deviceIds))
	for deviceId := range deviceIds {
		deviceIdsList = append(deviceIdsList, deviceId)
	}

	// 构建Redis键列表
	redisKeys := make([]string, 0, len(deviceIdsList))
	for _, id := range deviceIdsList {
		redisKeys = append(redisKeys, "t_dt_yx:"+id+yxKey)
	}

	fields := []string{"value", "quality"}

	data, err := s.batchGetRedisHashFields(redisKeys, fields)
	if err != nil {
		return nil, err
	}
	result := make(map[string]*model.DeviceYxData)
	for key, fieldValue := range data {
		// 移除前缀 "t_dt_yx:"
		cleanKey := strings.TrimPrefix(key, "t_dt_yx:")

		deviceYxData := &model.DeviceYxData{
			Mrid:    cleanKey,
			Value:   fieldValue["value"],
			Quality: fieldValue["quality"],
		}
		result[cleanKey] = deviceYxData
	}

	return result, nil
}

// batchGetRedisHashFields 批量查询redis数据
func (s *topoToolBoxSrv) batchGetRedisHashFields(redisKeys []string, fields []string) (map[string]map[string]string, error) {
	result := make(map[string]map[string]string)

	// 使用pipeline方式批量查询
	pipe := s.srv.redisIns.Client.Pipeline()

	// 为每个key创建HMGET命令
	cmds := make([]*redis.SliceCmd, len(redisKeys))
	for i, key := range redisKeys {
		cmds[i] = pipe.HMGet(context.Background(), key, fields...)
	}

	// 执行pipeline
	_, err := pipe.Exec(context.Background())
	if err != nil {
		return nil, err
	}

	// 处理结果
	for i, key := range redisKeys {
		cmd := cmds[i]
		values, err := cmd.Result()
		if err != nil {
			return nil, err
		}

		props := make(map[string]string)
		for j, field := range fields {
			if values[j] != nil {
				if strVal, ok := values[j].(string); ok && strVal != "" {
					props[field] = strVal
				}
			}
		}

		result[key] = props
	}

	return result, nil
}
