package adapter

import (
	"context"
	"fmt"

	dasgraphapi "git.utapp.cn/das-go/internal/das-graph-server/api"

	pkgapi "git.utapp.cn/das-go/pkg/balancecomponent/api"
)

// topoAnalysisClient 编排层调用的现状拓扑服务子集。
//
// 对应 internal/pkg/httpclient.TopoAnalysisService 的 4 个方法。
//
// 注意：httpclient 实际全部走 das-graph-server/api 的 DTO 定义，
// 不是 das-dispatch-server/api 的旧影子类型（后者字段缺失）。
// Adapter 仅消费 NodeDTO.MRID / TreeNodeDTO.* 字段。
type topoAnalysisClient interface {
	// QueryOutputSwitchByFeederId 取馈线出口开关（替代 v1 L180 QueryOutputSwitchByFeederId）。
	QueryOutputSwitchByFeederId(ctx context.Context, feederId string) (*dasgraphapi.NodeDTO, error)

	// QueryRelationShipByGraphId 取馈线拓扑子树（替代 v1 L188 QueryRelationShipByGraphId）。
	QueryRelationShipByGraphId(ctx context.Context, graphId, outputBreakerId string) (*dasgraphapi.TreeNodeDTO, error)

	// OrderNearestTransformerList 按拓扑距离排台区优先级（替代 v1 L2111 OrderNearestTransformerList）。
	OrderNearestTransformerList(ctx context.Context, deviceId string, transformerIds []string) ([]*dasgraphapi.BalanceRespDTO, error)

	// QueryRelatedSwitchByTransformerId 取台区关联开关（替代 v1 L1618 QueryRelatedSwitchByTransformerId）。
	// 注意：现状 httpclient 接口（das-graph.go:35）实际返回 []*dasgraphapi.NodeDTO，
	// Adapter 取首个元素（与 v1 L1618 取首个一致）。
	QueryRelatedSwitchByTransformerId(ctx context.Context, transformerId string) ([]*dasgraphapi.NodeDTO, error)
}

// PkgTopoAdapter pkg/balancecomponent.TopoService 的编排层实现。
//
// 实现 pkg 接口的 4 个方法（pkg.TopoService = pkg.FeederTopoService + pkg.ZoneTopoService）。
//
// 设计要点：
//   1. 4 个方法全部走现状 topoAnalysisClient（httpclient 调用 das-graph-server）
//   2. 现状 api.NodeDTO / api.TreeNodeDTO / api.BalanceRespDTO → pkg TopoSwitchRef / TreeNodeDTO / BalanceZoneOrderItem
//   3. QueryRelatedSwitchByTransformerId 现状返回 []*NodeDTO，pkg 只取首个（与 v1 L1618 取首个一致）
type PkgTopoAdapter struct {
	topo topoAnalysisClient
}

// NewPkgTopoAdapter 构造 PkgTopoAdapter。
func NewPkgTopoAdapter(topo topoAnalysisClient) *PkgTopoAdapter {
	return &PkgTopoAdapter{topo: topo}
}

// GetOutputSwitchByFeederId pkg.FeederTopoService 实现。
func (a *PkgTopoAdapter) GetOutputSwitchByFeederId(ctx context.Context, feederID string) (*pkgapi.TopoSwitchRef, error) {
	node, err := a.topo.QueryOutputSwitchByFeederId(ctx, feederID)
	if err != nil {
		return nil, fmt.Errorf("topo.QueryOutputSwitchByFeederId(feederID=%s): %w", feederID, err)
	}
	if node == nil {
		return nil, fmt.Errorf("topo.QueryOutputSwitchByFeederId(feederID=%s): nil result", feederID)
	}
	return convertNodeToTopoSwitchRef(node), nil
}

// GetRelationShipTree pkg.FeederTopoService 实现。
func (a *PkgTopoAdapter) GetRelationShipTree(ctx context.Context, graphID, rootSwitchID string) (*pkgapi.TreeNodeDTO, error) {
	tree, err := a.topo.QueryRelationShipByGraphId(ctx, graphID, rootSwitchID)
	if err != nil {
		return nil, fmt.Errorf("topo.QueryRelationShipByGraphId(graphID=%s, rootSwitchID=%s): %w",
			graphID, rootSwitchID, err)
	}
	if tree == nil {
		return nil, fmt.Errorf("topo.QueryRelationShipByGraphId(graphID=%s, rootSwitchID=%s): nil tree",
			graphID, rootSwitchID)
	}
	return convertTreeNode(tree), nil
}

// OrderTransformerListByDistance pkg.ZoneTopoService 实现。
//
// 转换规则：
//   - BalanceRespDTO.TransformerNodeDTO.Mrid 作为 TransformerMRID
//   - 距离字段由 pkg 端从拓扑树中重新计算（v1 L2126-2130 通过 dasgraph TreeNode 算 depth，
//     但现状 httpclient.BalanceRespDTO 不返回 distance——编排层需要单独再算）
//
// 注意：现状 BalanceRespDTO 没有 distance 字段，pkg 接口需要 distance，
// 此处先用 BalanceRespDTO 在 result 数组中的索引作为 distance 近似值，
// 这是与 v1 L2131 "依据数组索引排序" 等价的实现。
func (a *PkgTopoAdapter) OrderTransformerListByDistance(ctx context.Context, switchMrid string, transformerIDs []string) ([]*pkgapi.BalanceZoneOrderItem, error) {
	if len(transformerIDs) == 0 {
		return []*pkgapi.BalanceZoneOrderItem{}, nil
	}

	resp, err := a.topo.OrderNearestTransformerList(ctx, switchMrid, transformerIDs)
	if err != nil {
		return nil, fmt.Errorf("topo.OrderNearestTransformerList(switchMrid=%s, count=%d): %w",
			switchMrid, len(transformerIDs), err)
	}

	// 转 pkg BalanceZoneOrderItem
	items := make([]*pkgapi.BalanceZoneOrderItem, 0, len(resp))
	for i, dto := range resp {
		if dto == nil || dto.TransformerNodeDTO == nil {
			continue
		}
		node := dto.TransformerNodeDTO
		items = append(items, &pkgapi.BalanceZoneOrderItem{
			// 方案 B 修正：TransformerID 用 node.ID（rdf:ID，带 PD_ 前缀），
			// 与 dasgraph NodeDTO.ID 对齐。TransformerMRID 保持 node.MRID（短数字，业务标识）。
			//
			// 编排层后续用 TransformerID 当 key 时，pkg 内部 GetRelatedSwitchByTransformerID
			// 入参兼容 rdf:ID 和 MRID 两种形式（lookupEquipment 双向查）。
			TransformerID:   node.ID,
			TransformerMRID: node.MRID,
			ZoneID:          "", // 现状 BalanceRespDTO 没有 ZoneID，编排层组装 AllocateRequest 时补
			Distance:        i,  // 数组索引作为距离（v1 L2131 等价实现）
		})
	}
	return items, nil
}

// GetRelatedSwitchByTransformerID pkg.ZoneTopoService 实现。
//
// 现状接口返回 []*NodeDTO，pkg 接口取首个（与 v1 L1618 取首个一致）。
func (a *PkgTopoAdapter) GetRelatedSwitchByTransformerID(ctx context.Context, transformerID string) (*pkgapi.TopoSwitchRef, error) {
	nodes, err := a.topo.QueryRelatedSwitchByTransformerId(ctx, transformerID)
	if err != nil {
		return nil, fmt.Errorf("topo.QueryRelatedSwitchByTransformerId(transformerID=%s): %w", transformerID, err)
	}
	if len(nodes) == 0 || nodes[0] == nil {
		return nil, fmt.Errorf("topo.QueryRelatedSwitchByTransformerId(transformerID=%s): empty result", transformerID)
	}
	return convertNodeToTopoSwitchRef(nodes[0]), nil
}

// convertNodeToTopoSwitchRef dasgraphapi.NodeDTO → pkg.TopoSwitchRef。
//
// 字段映射（必须严格区分）：
//   - ID   = node.ID    (dasgraph 内部 ID，带 PD_ 前缀的 rdf:ID)
//     用于 GetRelationShipTree(ctx, graphId, rootId) 的 rootId 入参；
//     dasgraph 端点 /balance/queryRelationShipByGraphId?outputBreakerId=...
//     要的是这种带前缀的格式（不带前缀时返回 data:null）
//   - MRID = node.MRID  (设备 MRID，短数字)
//     用于 OrderTransformerListByDistance(ctx, switchMrid, transformerIds) 的 switchMrid 入参；
//     也用于编排层/调用方按设备标识回查
//
// 之前（commit 历史）误写成 ID: node.MRID，导致 cim-http-cmp 跑出来 HTTP=-1
// （rootId 不带 PD_ 前缀，dasgraph 找不到节点）。本次修正。
func convertNodeToTopoSwitchRef(node *dasgraphapi.NodeDTO) *pkgapi.TopoSwitchRef {
	if node == nil {
		return nil
	}
	return &pkgapi.TopoSwitchRef{
		ID:   node.ID,
		MRID: node.MRID,
	}
}

// convertTreeNode dasgraphapi.TreeNodeDTO → pkg.TreeNodeDTO（递归）。
func convertTreeNode(node *dasgraphapi.TreeNodeDTO) *pkgapi.TreeNodeDTO {
	if node == nil {
		return nil
	}
	pkgNode := &pkgapi.TreeNodeDTO{
		ID:         node.ID,
		ParentID:   node.ParentID,
		Attributes: node.Attributes,
		Children:   make([]*pkgapi.TreeNodeDTO, 0, len(node.Children)),
	}
	for _, child := range node.Children {
		pkgNode.Children = append(pkgNode.Children, convertTreeNode(child))
	}
	return pkgNode
}

// 编译期接口断言。
var _ pkgapi.TopoService = (*PkgTopoAdapter)(nil)
