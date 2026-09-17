package service

import (
	"context"
	"fmt"
	"git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/das-graph-server/enums"
	"git.utapp.cn/das-go/internal/das-graph-server/model"
	"git.utapp.cn/das-go/internal/das-graph-server/store/graphdatabase"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/FalkorDB/falkordb-go/v2"
)

// BalanceService 主动平衡拓扑相关服务接口。
//
// 用于馈线/变压器平衡图分析、节点关系查询、资产类型映射等场景。
type BalanceService interface {
	// QueryRelatedSwitchByTransformerId 根据变压器ID查询相关开关。
	// 通过图数据库沿 Connect 关系向外遍历 2 跳，找到与指定变压器关联的所有 Switch 节点。
	QueryRelatedSwitchByTransformerId(ctx context.Context, transformerId string) ([]*api.NodeDTO, error)

	// OrderNearestTransformerList 查询与指定设备最近的变压器列表（按距离排序）。
	// 通过图最短路径算法计算设备到各变压器的拓扑距离。
	OrderNearestTransformerList(ctx context.Context, deviceId string, transformerIds []string) ([]*api.BalanceRespDTO, error)

	// QueryRelationShipByGraphId 查询图内节点之间的拓扑关系树。
	// 返回从指定出线开关出发的拓扑树结构。
	QueryRelationShipByGraphId(ctx context.Context, graphId string, outputBreakerId string) (*api.TreeNodeDTO, error)

	// QueryRelationShipMapByGraphId 查询图内节点关系映射（基于快照图）。
	// snapName 指定快照图名称，用于历史态查询。
	QueryRelationShipMapByGraphId(ctx context.Context, graphId string, snapName string) (map[string][]map[string]string, error)

	// QueryAssetKindMapByGraphId 查询图中资产类型映射。
	// 返回 asset → kind 的映射关系；若主查询无结果则回退到 ACLineSegment 查询。
	QueryAssetKindMapByGraphId(ctx context.Context, graphId string) (map[string]string, error)
}

func (b *balanceService) QueryRelatedSwitchByTransformerId(ctx context.Context, transformerId string) ([]*api.NodeDTO, error) {
	query := "MATCH (n:PowerTransformer{id:$transformerId})-[:Connect]->(:ConnectivityNode)-[:Connect]->(m:Switch) RETURN m"
	param := map[string]interface{}{
		"transformerId": transformerId,
	}
	queryResult, err := b.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, param, nil)
	if err != nil {
		return nil, err
	}
	var result = make([]*api.NodeDTO, 0)
	for queryResult.Next() {
		record := queryResult.Record()
		nodeVal, _ := record.Get("m")
		node, err := convertToGraphNode(nodeVal)
		if err != nil {
			continue
		}
		result = append(result, &api.NodeDTO{
			ID:   node.ID,
			Type: node.Type,
			Name: node.Name,
		})
	}
	return result, nil
}
func (b *balanceService) QueryAssetKindMapByGraphId(ctx context.Context, graphId string) (map[string]string, error) {
	query := "MATCH(f:FILE {id:$graphId}) WITH f as f \n" +
		"MATCH(f)<-[:FILE_TO]-(n{type:'ACLineSegment'})-[:Assets]->(k)\n" +
		"WHERE k.ProductAssetModel IS NOT NULL \n" +
		"RETURN DISTINCT n.Assets AS asset"

	param := map[string]interface{}{
		"graphId": graphId,
	}

	queryResult, err := b.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, param, nil)
	if err != nil {
		return nil, err
	}

	assetKindMap := make(map[string]string)
	for queryResult.Next() {
		record := queryResult.Record()
		asset, _ := record.Get("asset")
		kind, _ := record.Get("kind")
		a, _ := asset.(string)
		k, _ := kind.(string)

		// 去掉 PD_ 前缀，与 Java 实现保持一致
		if len(k) >= 3 && k[:3] == "PD_" {
			k = k[3:]
		}

		// 如果键已存在，保留第一个值（与 Java 的 (a, b) -> a 行为一致）
		if _, exists := assetKindMap[a]; !exists {
			assetKindMap[a] = k
		}
	}
	// 兼容查询,如果查询不到结果，获取ACLine中的字段即可
	if len(assetKindMap) == 0 {
		query = "MATCH(f:FILE {id:$graphId}) WITH f as f \n" +
			"MATCH(f)<-[:FILE_TO]-(n{type:'ACLineSegment'})\n" +
			"WHERE n.kind IS NOT NULL \n" +
			"RETURN DISTINCT n.kind AS kind"
		queryResult, err = b.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, param, nil)
		if err != nil {
			return nil, err
		}
		for queryResult.Next() {
			record := queryResult.Record()
			kind, _ := record.Get("kind")
			k, _ := kind.(string)
			assetKindMap[k] = k
		}
	}
	return assetKindMap, nil
}

func (b *balanceService) OrderNearestTransformerList(ctx context.Context, deviceId string, transformerIds []string) ([]*api.BalanceRespDTO, error) {
	query := "MATCH (n{id: $deviceId}),(m:PowerTransformer)\n" +
		"WHERE m.id IN $transformerIds WITH SHORTESTPATH((n)-[:Connect*1..500]->(m)) AS path,n,m\n" +
		"WHERE path IS NOT NULL WITH reduce(dist=0,k in [k1 IN nodes(path)\n" +
		"WHERE k1.type='ACLineSegment' AND k1.Length <> '' | toFloat(k1.Length)] | dist+k) as dist,n,m\n" +
		"RETURN n, m, dist ORDER BY dist ASC"
	param := map[string]interface{}{
		"deviceId":       deviceId,
		"transformerIds": transformerIds,
	}
	queryResult, err := b.graphdb.SelectGraph(graphdatabase.REAL_TIME_GRAPH).Query(query, param, nil)
	if err != nil {
		return nil, errors.WithStack(err)
	}
	var result = make([]*api.BalanceRespDTO, 0)
	for queryResult.Next() {
		record := queryResult.Record()
		nNodeVal, _ := record.Get("n")
		mNodeVal, _ := record.Get("m")
		n, _ := convertToGraphNode(nNodeVal)
		m, _ := convertToGraphNode(mNodeVal)
		distance, _ := record.Get("dist")
		distanceValue, _ := distance.(float64)
		result = append(result, &api.BalanceRespDTO{
			CurrentNodeDTO:     &api.NodeDTO{ID: n.ID, Type: n.Type, Name: n.Name},
			TransformerNodeDTO: &api.NodeDTO{ID: m.ID, Type: m.Type, Name: m.Name},
			Distance:           distanceValue,
		})
	}
	return result, nil
}

func (b *balanceService) QueryRelationShipByGraphId(ctx context.Context, graphId string, outputBreakerId string) (*api.TreeNodeDTO, error) {
	graph, err := b.srv.TopoToolbox().QueryGraphById(ctx, graphId, enums.LevelOne)
	if err != nil {
		return nil, err
	}
	var outputBreaker *model.GraphNode
	if outputBreakerId != "" {
		outputBreaker, _ = graph.GraphNodes[outputBreakerId]
	} else {
		for _, node := range graph.GraphNodes {
			if node.IsOutputSwitch() {
				outputBreaker = node
				break
			}
		}
	}
	if outputBreaker == nil {
		return nil, nil
	}
	// 获取资产类型映射
	assetKindMap, err := b.QueryAssetKindMapByGraphId(ctx, graphId)
	if err != nil {
		return nil, err
	}
	rootNode := &api.TreeNodeDTO{
		ID:         outputBreaker.ID,
		Attributes: outputBreaker.Properties,
		Children:   make([]*api.TreeNodeDTO, 0),
	}
	// 使用深度优先搜索构建树
	visited := make(map[*model.GraphNode]bool)
	var graphMap = make(map[*model.GraphNode][]*model.GraphNode)
	for key, refs := range graph.AdjacencyList {
		kNode, _ := graph.GraphNodes[key]
		if _, ok := graphMap[kNode]; !ok {
			graphMap[kNode] = make([]*model.GraphNode, 0)
		}
		for refId := range refs {
			ref, _ := graph.GraphNodes[refId]
			graphMap[kNode] = append(graphMap[kNode], ref)
		}
	}
	const maxTreeDepth = 50
	b.buildTreeDFS(outputBreaker, rootNode, graphMap, visited, assetKindMap, 1, maxTreeDepth)
	return rootNode, nil
}
func (b *balanceService) QueryRelationShipMapByGraphId(ctx context.Context, graphId string, snapName string) (map[string][]map[string]string, error) {
	if snapName == "" {
		snapName = graphdatabase.REAL_TIME_GRAPH
	}

	query := "MATCH (n)-[:Connect]->(m) WHERE n.fileName CONTAINS '%s' AND m.fileName CONTAINS '%s' RETURN n, m"
	query = fmt.Sprintf(query, graphId, graphId)

	queryResult, err := b.graphdb.SelectGraph(snapName).Query(query, nil, nil)
	if err != nil {
		return nil, err
	}

	result := make(map[string][]map[string]string)
	for queryResult.Next() {
		record := queryResult.Record()
		nValue, _ := record.Get("n")
		mValue, _ := record.Get("m")

		nNode, err := convertToGraphNode(nValue)
		if err != nil {
			continue
		}
		mNode, err := convertToGraphNode(mValue)
		if err != nil {
			continue
		}

		nMap := nNode.Properties
		mMap := mNode.Properties

		result[nMap["id"]] = append(result[nMap["id"]], mMap)
	}

	return result, nil
}

// buildTreeDFS 深度优先搜索构建树形结构
// depth: 当前深度（根节点为1）
// maxDepth: 最大允许深度，超过则截断
func (b *balanceService) buildTreeDFS(currentNode *model.GraphNode, currentTreeNode *api.TreeNodeDTO,
	graphMap map[*model.GraphNode][]*model.GraphNode, visited map[*model.GraphNode]bool,
	assetKindMap map[string]string, depth int, maxDepth int) {

	if depth > maxDepth {
		return
	}

	visited[currentNode] = true

	neighbors, exists := graphMap[currentNode]
	if !exists {
		neighbors = []*model.GraphNode{}
	}

	for _, neighbor := range neighbors {
		if visited[neighbor] {
			continue
		}

		// 判断是否是关键节点(PowerTransformer/Breaker/ACLineSegment/特殊的ConnectivityNode)
		isKeyNode := neighbor.Type == "ACLineSegment" ||
			neighbor.Type == "PowerTransformer" ||
			neighbor.HasLabel("Switch") ||
			(neighbor.Type == "ConnectivityNode" && len(graphMap[neighbor]) > 2)

		if isKeyNode {
			childNode := &api.TreeNodeDTO{ID: neighbor.ID, ParentID: currentTreeNode.ID}

			// 设置属性
			childNode.Attributes = neighbor.Properties

			// 为ACLineSegment设置kind属性
			if neighbor.Type == "ACLineSegment" && neighbor.Properties["kind"] == "" {
				assets := neighbor.Properties["Assets"]
				if assets == "" {
					assets = "null"
				}
				kind := assetKindMap[assets]
				if kind == "" {
					kind = "null"
				}
				// 如果没有值，则取自身的kind属性
				if kind == "null" {
					kind = neighbor.Properties["kind"]
				}
				childNode.Attributes["kind"] = kind
			}

			currentTreeNode.Children = append(currentTreeNode.Children, childNode)

			// 断开的联络开关不需要遍历了，该开关下游的节点由另一条馈线供电
			isSwitch := neighbor.HasLabel("Switch")
			isBreakerOrLoadBreakSwitch := neighbor.Type == "Breaker" || neighbor.Type == "LoadBreakSwitch"
			isNormalOpen := neighbor.Properties["normalOpen"] == "true"

			if isSwitch && isBreakerOrLoadBreakSwitch && isNormalOpen && !neighbor.IsClosed() {
				continue
			}

			b.buildTreeDFS(neighbor, childNode, graphMap, visited, assetKindMap, depth+1, maxDepth)
		} else {
			// 非关键节点继续遍历但不添加到树中，深度不变
			b.buildTreeDFS(neighbor, currentTreeNode, graphMap, visited, assetKindMap, depth, maxDepth)
		}
	}
}

type balanceService struct {
	graphdb *falkordb.FalkorDB
	srv     *Service
}

func newBalanceService(srv *Service) BalanceService {
	return &balanceService{
		srv:     srv,
		graphdb: srv.graphdb,
	}
}
