package service

import (
	"context"
	"git.utapp.cn/das-go/internal/das-config-server/api/feeder"
	"git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/das-graph-server/config"
	"git.utapp.cn/das-go/internal/das-graph-server/enums"
	"git.utapp.cn/das-go/internal/das-graph-server/model"
	"git.utapp.cn/das-go/internal/das-graph-server/store/graphdatabase"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/converter"
	"git.utapp.cn/das-go/internal/pkg/httpclient/yfkclient"
	dasmiddleware "git.utapp.cn/das-go/internal/pkg/middleware"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/dgraph-io/ristretto"
	"github.com/redis/go-redis/v9"
	"strings"
	"time"
)

// 全局缓存实例
// P0-1: 兜底为永不过期的 dummy cache，避免 init 失败或单测环境未初始化时 Get/Set 直接 panic。
var graphNodeCache = newNoopCache()

func init() {
	// P1-5: 缓存参数从 config 取，默认值与原硬编码一致（10000 / 20MB / 4）。
	cfg := config.NewGraphConfig()
	cache, err := ristretto.NewCache(&ristretto.Config{
		NumCounters: cfg.CacheNumCounters, // LRU 频率表
		MaxCost:     cfg.CacheMaxCost,     // 最多 20M
		BufferItems: cfg.CacheBufferItems,
	})
	if err != nil {
		log.Errorf("初始化缓存失败: %v", err)
		return
	}
	graphNodeCache = newRistrettoCache(cache)
}

// TopoToolbox 拓扑工具集接口。
//
// 提供图查询、节点缓存、馈线拓扑构建等基础能力供其他服务复用。
// 所有 Cypher 查询统一通过 ristretto 缓存与批量接口减少 N+1。
type TopoToolbox interface {
	// QueryGraphById 查询指定图（按层级过滤）的全部节点与连接关系。
	QueryGraphById(ctx context.Context, graphId string, level enums.GraphLevel) (*model.Graph, error)

	// QueryRelatedGraphIds 查询与指定 graphId 在图数据库中存在 FILE 关联的图形 ID 列表。
	QueryRelatedGraphIds(ctx context.Context, graphId string) []string

	// GetGraphNodeByIds 根据节点 ID 集合批量获取节点信息（先查缓存后查图库，每批 2000）。
	GetGraphNodeByIds(ctx context.Context, nodeIds []string) (map[string]*model.GraphNode, error)

	// QueryFeederConnectionTopology 查询单条馈线的连接拓扑。
	QueryFeederConnectionTopology(ctx context.Context, feederId string) (*model.Graph, error)

	// QueryAdjacentFaGraphAndFeederTopology 查询与馈线相邻的 FA 图 ID 映射。
	QueryAdjacentFaGraphAndFeederTopology(ctx context.Context, feederId string) (map[string]string, error)

	// GetDeviceElectricSides 识别设备电气方向（上下侧/左右侧）。
	GetDeviceElectricSides(ctx context.Context, graphId string, switchId string) ([]*api.DeviceElectricSide, error)

	// QueryAllFeederConnectionTopology 批量查询多条馈线的连接拓扑（已用批量接口消除 N+1）。
	QueryAllFeederConnectionTopology(ctx context.Context, feederIds []string) (*model.Graph, error)
}

type topoToolBoxSrv struct {
	srv *Service
	cfg *config.GraphConfig // P1-5: 业务配置注入；可为 nil（单测环境），需判空
}

func newTopoToolbox(srv *Service) TopoToolbox {
	var cfg *config.GraphConfig
	if srv != nil && srv.graphCfg != nil {
		cfg = srv.graphCfg
	} else {
		// 兜底：使用默认值，确保旧调用方（如直接 newTopoToolbox(nil) 或单测）仍能工作
		cfg = config.NewGraphConfig()
	}
	return &topoToolBoxSrv{srv: srv, cfg: cfg}
}

func (s *topoToolBoxSrv) QueryAllFeederConnectionTopology(ctx context.Context, feederIds []string) (*model.Graph, error) {
	start := time.Now()
	dasmiddleware.InfofCtx(ctx, "[馈线拓扑] 开始 QueryAllFeederConnectionTopology feederCount=%d", len(feederIds))
	defer func() {
		dasmiddleware.InfofCtx(ctx, "[馈线拓扑] 结束 QueryAllFeederConnectionTopology feederCount=%d elapsed=%dms", len(feederIds), time.Since(start).Milliseconds())
	}()
	graphToFeedersMap := make(map[string]string)
	// 1. 批量获取馈线信息，按图ID分组
	// S2.3 整改：消除 N+1（之前是 N 次 GetFeeder HTTP 调用）
	feeders, err := yfkclient.NewYfkHttpClient().BaseFeederService().ListByMridList(ctx, &feeder.FeederQueryDTO{MridSet: feederIds})
	if err != nil {
		log.Errorf("批量查询馈线信息失败: %v", err)
		return nil, err
	}
	for _, data := range feeders {
		graphToFeedersMap[data.MonitorGraph] = data.Mrid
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
	// P0-6: 错误透传——原代码吞掉了 GetGraphNodeByIds 的错误，
	//   导致批查失败时返回空图，下游无法察觉。
	nodeMap, err := s.GetGraphNodeByIds(ctx, nodeIds)
	if err != nil {
		log.Errorf("批量查询节点信息失败: %v", err)
		return nil, err
	}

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
	// P0-2: 参数化查询，消除 Cypher 注入。
	//   - 外部输入字段（graphId / feederIds）走 params；
	//   - 固定 Cypher 字面量保留为字符串模板。
	feederIdList := make([]string, 0, len(feederIds))
	for _, fid := range feederIds {
		feederIdList = append(feederIdList, fid)
	}

	query := "MATCH(f:FILE {id:$graphId}) WITH f as f \n" +
		"MATCH(n)-[r:Connect]->(m:GRAPH_NODE)-[:FILE_TO]->(f) \n" +
		"WHERE n.EquipmentContainer IN $feederIds \n" +
		"   OR n.EquipmentBelongtoFeeder IN $feederIds \n" +
		"   OR ((n.type = 'Breaker' OR n.type ='LoadBreakSwitch') AND n.normalOpen = 'true')\n" +
		"   OR ((n.type = 'Breaker' OR n.type ='BusbarSection')\n" +
		"        AND n.EquipmentContainer STARTS WITH $powerSourcePrefix\n" +
		"        AND n.fileName CONTAINS $graphId)\n" +
		"RETURN n.id, m.id"
	params := map[string]interface{}{
		"graphId":           graphId,
		"feederIds":         feederIdList,
		"powerSourcePrefix": s.cfg.PowerSourcePrefix,
	}

	cypherStart := time.Now()
	result, err := s.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, params, nil)
	dasmiddleware.DebugfCtx(ctx, "[图查询] Cypher 执行 QueryAllFeederConnectionTopology feederCount=%d elapsed=%dms err=%v",
		len(feederIdList), time.Since(cypherStart).Milliseconds(), err)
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
	yxData, err := s.batchQueryDeviceYxData(ctx, switchIds, ":SwitchPos")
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
	// P0-2: 参数化查询，使用 $graphId 参数。
	query := "MATCH (n:GRAPH_NODE:ConductingEquipment)-[:FILE_TO]->(:FILE {id:$graphId})\n" +
		"WITH n WHERE n.type='Breaker' AND n.normalOpen='true' WITH n as linkSwitch\n" +
		"MATCH(linkSwitch)-[:FILE_TO]->(f:FILE) \n " +
		"RETURN COLLECT(DISTINCT f.id) as graphIds"
	params := map[string]interface{}{"graphId": graphId}
	cypherStart := time.Now()
	result, err := s.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, params, nil)
	dasmiddleware.DebugfCtx(ctx, "[图查询] Cypher 执行 QueryRelatedGraphIds graphId=%s elapsed=%dms err=%v",
		graphId, time.Since(cypherStart).Milliseconds(), err)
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
	// P0-2: 参数化查询，使用 $graphIds 列表参数。
	// 如果图形ID数量为1，则添加额外的查询条件，只查询指定的图形ID连接关系
	cond := ""
	if len(graphIds) == 1 {
		cond = " AND m.fileName CONTAINS $singleGraphId "
	}
	// 首先查询总的连接关系数量
	countQuery := "MATCH (f1:FILE)<-[:FILE_TO]-(n:GRAPH_NODE)-[r:Connect]->(m:GRAPH_NODE)" +
		" WHERE  f1.id in $graphIds" + cond +
		" WITH COLLECT(DISTINCT(id(r))) as relations" +
		" RETURN SIZE(relations) as total"

	params := map[string]interface{}{"graphIds": graphIds}
	if len(graphIds) == 1 {
		params["singleGraphId"] = graphIds[0]
	}
	cypherStart := time.Now()
	countResult, err := s.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(countQuery, params, nil)
	dasmiddleware.DebugfCtx(ctx, "[图查询] Cypher 执行 QueryNodeConnectRelationshipByGraphIds count graphCount=%d elapsed=%dms err=%v",
		len(graphIds), time.Since(cypherStart).Milliseconds(), err)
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
			return nil, errors.WithCode(code.ErrInvalidJSON, "查询结果中没有找到total字段")
		}
		if total, ok := totalValue.(int64); ok {
			totalNode = total
		} else {
			log.Errorf("total字段不是期望的类型")
			return nil, errors.WithCode(code.ErrInvalidJSON, "total字段不是期望的类型")
		}
	}
	// 使用map[string]map[string]struct{}来模拟Map<String, Set<String>>
	relationMap := make(map[string]map[string]struct{})

	// 分批查询连接关系，每批最多20000条
	const batchSize = 20000
	for i := int64(0); i < totalNode; i += batchSize {
		// P0-2: 参数化查询，使用 $graphIds / $skip / $limit 参数。
		query := "MATCH (f1:FILE)<-[:FILE_TO]-(n:GRAPH_NODE)-[r:Connect]->(m:GRAPH_NODE)" +
			" WHERE f1.id in $graphIds" + cond +
			" RETURN DISTINCT n.id as nid,m.id as mid ORDER BY n.id SKIP $skip LIMIT $limit"
		params := map[string]interface{}{
			"graphIds": graphIds,
			"skip":     i,
			"limit":    batchSize,
		}
		if len(graphIds) == 1 {
			params["singleGraphId"] = graphIds[0]
		}

		cypherStart := time.Now()
		result, err := s.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, params, nil)
		dasmiddleware.DebugfCtx(ctx, "[图查询] Cypher 执行 QueryNodeConnectRelationshipByGraphIds page graphCount=%d skip=%d elapsed=%dms err=%v",
			len(graphIds), i, time.Since(cypherStart).Milliseconds(), err)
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

	dasmiddleware.DebugfCtx(ctx, "[缓存] GetGraphNodeByIds 命中数=%d 未命中数=%d 总数=%d 命中率=%.2f%%",
		len(nodeIds)-len(notFoundIds), len(notFoundIds), len(nodeIds),
		float64(len(nodeIds)-len(notFoundIds))/float64(len(nodeIds))*100)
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
			// P0-2: 参数化查询，使用 $nodeIds 列表参数。
			query := "MATCH(n:GRAPH_NODE) WHERE n.id in $nodeIds RETURN n"
			params := map[string]interface{}{"nodeIds": batchList}

			cypherStart := time.Now()
			result, err := s.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, params, nil)
			dasmiddleware.DebugfCtx(ctx, "[图查询] Cypher 执行 GetGraphNodeByIds batch batchSize=%d elapsed=%dms err=%v",
				len(batchList), time.Since(cypherStart).Milliseconds(), err)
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

				// 将节点添加到缓存，设置成本为1，过期时间由配置决定
				graphNodeCache.SetWithTTL(node.ID, node, 1, s.cfg.CacheTTL)
			}
		}
	}

	return nodeMap, nil
}
func (s *topoToolBoxSrv) QueryFeederConnectionTopology(ctx context.Context, feederId string) (*model.Graph, error) {
	start := time.Now()
	dasmiddleware.InfofCtx(ctx, "[馈线拓扑] 开始 QueryFeederConnectionTopology feederId=%s", feederId)
	defer func() {
		dasmiddleware.InfofCtx(ctx, "[馈线拓扑] 结束 QueryFeederConnectionTopology feederId=%s elapsed=%dms", feederId, time.Since(start).Milliseconds())
	}()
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
		dasmiddleware.WarnfCtx(ctx, "[馈线拓扑] 未找到馈线对应的图ID feederId=%s", feederId)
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
		"   AND n.EquipmentContainer STARTS WITH $powerSourcePrefix)\n" +
		"RETURN n.id,m.id"
	params = map[string]interface{}{
		"feederId":          feederId,
		"graphId":           graphId,
		"powerSourcePrefix": s.cfg.PowerSourcePrefix,
	}
	cypherStart := time.Now()
	result, err = s.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, params, nil)
	dasmiddleware.DebugfCtx(ctx, "[图查询] Cypher 执行 QueryFeederConnectionTopology feederId=%s elapsed=%dms err=%v",
		feederId, time.Since(cypherStart).Milliseconds(), err)
	if err != nil {
		log.Errorf("查询馈线连接拓扑失败: %v", err)
		return nil, err
	}

	adjacencyMap := make(map[string]map[string]struct{})
	for result.Next() {
		record := result.Record()
		// P0-3: 不安全类型断言 ——
		//   原代码：id1, _ := id1Value.(string) 在断言失败时 id1=""，
		//   仍会写入 adjacencyMap，导致空字符串 key 污染下游。
		//   现改为显式 ok 检查 + 失败时记日志并跳过。
		id1Value, ok1 := record.Get("n.id")
		if !ok1 {
			log.Warnf("QueryFeederConnectionTopology 记录缺少 n.id 字段，跳过该行")
			continue
		}
		id2Value, ok2 := record.Get("m.id")
		if !ok2 {
			log.Warnf("QueryFeederConnectionTopology 记录缺少 m.id 字段，跳过该行")
			continue
		}

		id1, ok1Str := id1Value.(string)
		id2, ok2Str := id2Value.(string)
		if !ok1Str || !ok2Str {
			log.Warnf("QueryFeederConnectionTopology 节点 ID 类型非 string，got id1=%T id2=%T，跳过该行", id1Value, id2Value)
			continue
		}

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
	// P0-5: 错误透传——原代码吞掉了 batchQueryDeviceYxData 的错误，
	//   导致 Redis 故障时仍返回了"无遥信"的图，下游误以为成功。
	yxData, err := s.batchQueryDeviceYxData(ctx, switchIds, ":SwitchPos")
	if err != nil {
		log.Errorf("批量查询设备遥信失败: %v", err)
		return nil, err
	}
	graph := &model.Graph{
		GraphID:       graphId,
		GraphNodes:    nodeMap,
		AdjacencyList: adjacencyMap,
	}
	graph.UpdateSwitchNodeYxData(yxData)
	return graph, nil
}
func (s *topoToolBoxSrv) QueryAdjacentFaGraphAndFeederTopology(ctx context.Context, feederId string) (map[string]string, error) {
	feeder, err := yfkclient.NewYfkHttpClient().BaseFeederService().GetFeeder(ctx, feederId)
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
		dasmiddleware.WarnfCtx(ctx, "[拓扑分析] GetDeviceElectricSides 模型中不存在设备 graphId=%s switchId=%s", graphId, switchId)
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
		return nil, errors.WithCode(code.ErrBusinessCode, "连接模型异常，开关[%s]有多侧连接方向:[%d]", switchId, len(neighbors))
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
	// P0-2: 参数化查询，使用 $graphIds 列表参数。
	// 这里需要先走FILE索引查询到f节点，然后通过f节点查询相关的n节点
	query := "MATCH(f:FILE) WHERE f.id in $graphIds WITH f as f\n" +
		"MATCH(n:GRAPH_NODE)-[:FILE_TO]->(f:FILE) \n" +
		"WHERE (n:PowerSystemResource OR n:ConnectivityNode OR n:PoleCode) \n" +
		"AND NOT n:Analog AND NOT n:Discrete\n" +
		"RETURN COLLECT(DISTINCT(n.id)) as ids"
	params := map[string]interface{}{"graphIds": graphIds}

	cypherStart := time.Now()
	result, err := s.srv.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, params, nil)
	dasmiddleware.DebugfCtx(ctx, "[图查询] Cypher 执行 QueryConductingEquipmentNodeIds graphCount=%d elapsed=%dms err=%v",
		len(graphIds), time.Since(cypherStart).Milliseconds(), err)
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
			return nil, errors.WithCode(code.ErrInvalidJSON, "查询结果中没有找到ids字段")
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
// P0-4: 增加 ctx 参数透传至 Redis pipeline，与上层请求生命周期对齐。
func (s *topoToolBoxSrv) batchQueryDeviceYxData(ctx context.Context, deviceIds map[string]struct{}, yxKey string) (map[string]*model.DeviceYxData, error) {
	start := time.Now()
	dasmiddleware.DebugfCtx(ctx, "[Redis] 开始 batchQueryDeviceYxData deviceCount=%d yxKey=%s", len(deviceIds), yxKey)
	defer func() {
		dasmiddleware.DebugfCtx(ctx, "[Redis] 结束 batchQueryDeviceYxData deviceCount=%d elapsed=%dms", len(deviceIds), time.Since(start).Milliseconds())
	}()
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

	data, err := s.batchGetRedisHashFields(ctx, redisKeys, fields)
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
// P0-4: 增加 ctx 参数，使 Redis 查询能感知上层取消/超时，避免请求取消后仍继续 IO。
func (s *topoToolBoxSrv) batchGetRedisHashFields(ctx context.Context, redisKeys []string, fields []string) (map[string]map[string]string, error) {
	start := time.Now()
	dasmiddleware.DebugfCtx(ctx, "[Redis] 开始 batchGetRedisHashFields keyCount=%d fieldCount=%d", len(redisKeys), len(fields))
	defer func() {
		dasmiddleware.DebugfCtx(ctx, "[Redis] 结束 batchGetRedisHashFields keyCount=%d elapsed=%dms", len(redisKeys), time.Since(start).Milliseconds())
	}()
	result := make(map[string]map[string]string)

	// 使用pipeline方式批量查询
	pipe := s.srv.redisIns.Client.Pipeline()

	// 为每个key创建HMGET命令
	cmds := make([]*redis.SliceCmd, len(redisKeys))
	for i, key := range redisKeys {
		cmds[i] = pipe.HMGet(ctx, key, fields...)
	}

	// 执行pipeline
	_, err := pipe.Exec(ctx)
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

// =============================================================================
// P0-1 修复：GraphNodeCache 抽象层
// ----------------------------------------------------------------
// 设计要点：
//   1. 对外暴露极简接口（Get / SetWithTTL），不暴露 ristretto 实现细节；
//   2. 默认实现为 noopCache（永不命中、永不存储），用于：
//      - init() 失败降级
//      - 单测环境未注入缓存
//      - 配置文件禁用缓存
//   3. 真实实现为 ristrettoCache，仅做薄包装，便于以后替换实现。
// =============================================================================

// GraphNodeCache 节点缓存抽象接口（P0-1）
type GraphNodeCache interface {
	Get(key string) (interface{}, bool)
	SetWithTTL(key string, value interface{}, cost int64, ttl time.Duration)
}

// noopCache 永不命中、永不存储的安全实现
type noopCache struct{}

func newNoopCache() GraphNodeCache                                                           { return &noopCache{} }
func (c *noopCache) Get(key string) (interface{}, bool)                                      { return nil, false }
func (c *noopCache) SetWithTTL(key string, value interface{}, cost int64, ttl time.Duration) {}

// ristrettoCache 基于 dgraph-io/ristretto 的实现
type ristrettoCache struct {
	c *ristretto.Cache
}

func newRistrettoCache(c *ristretto.Cache) GraphNodeCache {
	return &ristrettoCache{c: c}
}
func (c *ristrettoCache) Get(key string) (interface{}, bool) {
	if c == nil || c.c == nil {
		return nil, false
	}
	return c.c.Get(key)
}
func (c *ristrettoCache) SetWithTTL(key string, value interface{}, cost int64, ttl time.Duration) {
	if c == nil || c.c == nil {
		return
	}
	c.c.SetWithTTL(key, value, cost, ttl)
}
