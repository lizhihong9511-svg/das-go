package service

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/das-graph-server/config"
	"git.utapp.cn/das-go/internal/das-graph-server/enums"
	"git.utapp.cn/das-go/internal/das-graph-server/model"
	"git.utapp.cn/das-go/internal/das-graph-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	dasmiddleware "git.utapp.cn/das-go/internal/pkg/middleware"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/FalkorDB/falkordb-go/v2"
	"github.com/google/uuid"
)

// SnapService 拓扑快照（断面）服务接口。
//
// 对应 Java 侧 ut.das.module.topo.api.dubbo.SnapService，供 das-fault-server
// 等下游通过 HTTP 契约 /snap/* 调用（见 internal/pkg/httpclient/dasclient/snap.go）。
//
// 断面存储说明（迁移自 Java SnapServiceImpl）：
// 断面不落图数据库，而是以 gzip 压缩的 JSON 文件存放在本地目录，
// 文件名 {snapName}.bat，目录由 graph.snap-directory 配置（默认 /data/snap）。
type SnapService interface {
	// ExportSnapGraphToFile 保存断面到文件中去。
	//
	// graphId: 图ID
	// status:  断面状态
	// 返回:    断面名称（快照名，形如 GRAPH_{uuid}），下游据此在故障记录中落库 snapName
	ExportSnapGraphToFile(ctx context.Context, graphId string, status string) (string, error)

	// GetSnapGraphFromFile 从断面文件中读取图形。
	//
	// snapName: 断面名称
	// 返回:     断面图形（含节点id → 开关合闸状态映射）
	GetSnapGraphFromFile(ctx context.Context, snapName string) (*api.SnapGraphDTO, error)

	// GetSwitchIdsFromSnap 获取断面下的开关id列表。
	//
	// snapName: 断面名称
	// 返回:     该断面包含的开关设备id列表（已剔除小推车开关）
	GetSwitchIdsFromSnap(ctx context.Context, snapName string) ([]string, error)

	// GetSwitchesFromSnap 获取断面下的开关节点。
	//
	// 与 GetSwitchIdsFromSnap 过滤规则一致（同为 hasLabel("Switch") 且剔除小推车开关），
	// 区别在于返回完整节点信息而非仅 id。
	//
	// snapName: 断面名称
	// 返回:     该断面包含的开关节点列表
	GetSwitchesFromSnap(ctx context.Context, snapName string) ([]*api.SnapSwitchDTO, error)

	// SnapIslandColor 断面电气岛着色。
	//
	// 复用 TopoAnalysisService.IslandColor 的电气岛划分与着色算法，
	// 差异仅在于数据源：断面态从断面文件 + 遥信数据构造图，而非查实时图数据库。
	//
	// snapName: 断面名称
	// yxData:   设备遥信数据（用于覆盖断面文件中的开关开合状态）
	// 返回:     断面内各电气岛的着色结果
	SnapIslandColor(ctx context.Context, snapName string, yxData map[string]*api.DeviceYxData) ([]*api.IslandDTO, error)
}

func newSnapService(s *Service) SnapService {
	return &snapService{
		srv:      s,
		store:    s.store,
		graphdb:  s.graphdb,
		graphCfg: s.graphCfg,
	}
}

type snapService struct {
	// srv 保留对 DI 容器的引用，供断面着色复用 TopoAnalysisService 的算法
	srv      *Service
	store    store.Factory
	graphdb  *falkordb.FalkorDB
	graphCfg *config.GraphConfig
}

// snapNamePrefix 断面名前缀（对应 Java "GRAPH_" + UUID）。
const snapNamePrefix = "GRAPH_"

// smallCartSwitchPrefix / smallCartSwitchSuffix 小推车开关过滤规则。
// 对应 Java：id.startsWith("PD_30600000") && id.endsWith("@2")，系统无该类开关信息。
const (
	smallCartSwitchPrefix = "PD_30600000"
	smallCartSwitchSuffix = "@2"
)

// snapFilePropsToTrim 落盘前需剔除的无用属性（对应 Java saveGraphToFile）。
var snapFilePropsToTrim = []string{"createTime", "createBy", "updateTime", "updateBy"}

// ExportSnapGraphToFile 保存断面到文件中去。
//
// 对应 Java SnapServiceImpl.exportSnapGraphToFile：
//  1. 查该馈线下的相关图形id（经联络开关扩展，为空则回退 graphId 自身）
//  2. 多图合并查询出完整拓扑
//  3. 剔除无用属性后，gzip 压缩 JSON 落盘
func (s *snapService) ExportSnapGraphToFile(ctx context.Context, graphId string, status string) (string, error) {
	if strings.TrimSpace(graphId) == "" {
		return "", errors.WithCode(code.ErrBusinessCode, "参数graphId必传")
	}

	// 查询该馈线下的相关图形id（仅经联络开关扩展）；LevelTwo 内部已包含
	// 「查联络开关 → 收集 graphIds → 为空回退自身」的完整逻辑，与 Java 一致。
	graph, err := s.srv.TopoToolbox().QueryGraphById(ctx, graphId, enums.LevelTwo)
	if err != nil {
		dasmiddleware.ErrorfCtx(ctx, "[断面] 导出断面查询图失败 graphId=%s err=%v", graphId, err)
		return "", errors.Wrapf(err, "查询图失败")
	}

	// 图形模型为空时无法生成断面（对应 Java 的空判断）
	if graph == nil || len(graph.GraphNodes) == 0 || len(graph.AdjacencyList) == 0 {
		return "", errors.WithCode(code.ErrBusinessCode, "当前图形模型为空，无法生成断面")
	}

	snapName := snapNamePrefix + uuid.NewString()
	if err := s.saveGraphToFile(snapName, graph); err != nil {
		return "", err
	}

	dasmiddleware.InfofCtx(ctx, "[断面] 导出断面完成 graphId=%s status=%s snapName=%s nodeCount=%d",
		graphId, status, snapName, len(graph.GraphNodes))
	return snapName, nil
}

// saveGraphToFile 将图结构序列化为 gzip 压缩的 JSON 文件。
// 对应 Java SnapServiceImpl.saveGraphToFile。
func (s *snapService) saveGraphToFile(snapName string, graph *model.Graph) error {
	dir := s.snapDirectory()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return errors.Wrapf(err, "断面目录创建失败：%s", dir)
	}

	// 节点：剔除无用属性以节省空间
	nodes := make([]*api.SnapFileNode, 0, len(graph.GraphNodes))
	for _, node := range graph.GraphNodes {
		props := make(map[string]string, len(node.Properties))
		for k, v := range node.Properties {
			props[k] = v
		}
		for _, k := range snapFilePropsToTrim {
			delete(props, k)
		}
		nodes = append(nodes, &api.SnapFileNode{
			Id:         node.ID,
			Name:       node.Name,
			Type:       node.Type,
			Labels:     node.Labels,
			Properties: props,
		})
	}

	// 关系：由双向邻接表归一化为单条记录，避免 n->m 与 m->n 重复落盘
	relations := make([]*api.SnapFileRelationship, 0)
	pairs := make(map[string]struct{})
	for from, targets := range graph.AdjacencyList {
		for to := range targets {
			key := relationKey(from, to)
			if _, ok := pairs[key]; ok {
				continue
			}
			pairs[key] = struct{}{}
			relations = append(relations, &api.SnapFileRelationship{From: from, To: to})
		}
	}

	data := &api.SnapFileData{
		GraphId:       graph.GraphID,
		Nodes:         nodes,
		Relationships: relations,
	}

	payload, err := json.Marshal(data)
	if err != nil {
		return errors.Wrapf(err, "断面序列化失败")
	}

	path := s.snapFilePath(snapName)
	file, err := os.Create(path)
	if err != nil {
		return errors.Wrapf(err, "断面文件创建失败：%s", path)
	}
	defer func() {
		_ = file.Close()
	}()

	gzWriter := gzip.NewWriter(file)
	if _, err := gzWriter.Write(payload); err != nil {
		return errors.Wrapf(err, "断面压缩写入失败：%s", path)
	}
	if err := gzWriter.Close(); err != nil {
		return errors.Wrapf(err, "断面压缩关闭失败：%s", path)
	}

	return nil
}

// GetSnapGraphFromFile 从断面文件中读取图形。
// 对应 Java SnapServiceImpl.getSnapGraphFromFile。
func (s *snapService) GetSnapGraphFromFile(ctx context.Context, snapName string) (*api.SnapGraphDTO, error) {
	if strings.TrimSpace(snapName) == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "参数snapName必传")
	}

	data, err := s.loadSnapFile(snapName)
	if err != nil {
		return nil, err
	}

	// 节点id → 节点；closed 取自断面落盘时的开关状态属性
	nodeIdMap := make(map[string]*api.SnapGraphNode, len(data.Nodes))
	for _, node := range data.Nodes {
		if node == nil {
			continue
		}
		nodeIdMap[node.Id] = &api.SnapGraphNode{
			Id: node.Id,
			// 落盘时写入的 open 属性：open=="true" 表示断开，即 closed=false
			Closed: node.Properties["open"] != "true",
		}
	}

	dasmiddleware.DebugfCtx(ctx, "[断面] 读取断面完成 snapName=%s nodeCount=%d relCount=%d",
		snapName, len(nodeIdMap), len(data.Relationships))
	return &api.SnapGraphDTO{NodeIdMap: nodeIdMap}, nil
}

// GetSwitchIdsFromSnap 获取断面下的开关id列表。
// 对应 Java SnapServiceImpl.getSwitchIdsFromSnap。
func (s *snapService) GetSwitchIdsFromSnap(ctx context.Context, snapName string) ([]string, error) {
	switches, err := s.GetSwitchesFromSnap(ctx, snapName)
	if err != nil {
		return nil, err
	}

	switchIds := make([]string, 0, len(switches))
	for _, sw := range switches {
		switchIds = append(switchIds, sw.Id)
	}
	return switchIds, nil
}

// GetSwitchesFromSnap 获取断面下的开关节点。
// 对应 Java SnapServiceImpl.getSwitchesFromSnap。
func (s *snapService) GetSwitchesFromSnap(ctx context.Context, snapName string) ([]*api.SnapSwitchDTO, error) {
	if strings.TrimSpace(snapName) == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "参数snapName必传")
	}

	data, err := s.loadSnapFile(snapName)
	if err != nil {
		return nil, err
	}

	switches := make([]*api.SnapSwitchDTO, 0)
	for _, node := range data.Nodes {
		if node == nil || !isSnapSwitchEligible(node) {
			continue
		}
		switches = append(switches, &api.SnapSwitchDTO{
			Id:         node.Id,
			Name:       node.Name,
			Type:       node.Type,
			Labels:     node.Labels,
			Properties: node.Properties,
			// open 属性语义：open=="true" 表示断开，即 closed=false
			Closed: node.Properties["open"] != "true",
		})
	}

	dasmiddleware.DebugfCtx(ctx, "[断面] 获取断面开关节点 snapName=%s switchCount=%d", snapName, len(switches))
	return switches, nil
}

// SnapIslandColor 断面电气岛着色。
//
// 复用 TopoAnalysisService.IslandColor 的算法，差异仅在数据源：
//  1. IslandColor：QueryGraphById(实时图库) → performDfsPartition → assignElectricalProperties
//  2. SnapIslandColor：断面文件 + yxData 覆盖开关状态 → 构造等价 model.Graph
//     → performDfsPartition → assignElectricalProperties
func (s *snapService) SnapIslandColor(ctx context.Context, snapName string, yxData map[string]*api.DeviceYxData) ([]*api.IslandDTO, error) {
	if strings.TrimSpace(snapName) == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "参数snapName必传")
	}

	// 1. 从断面文件还原出等价 model.Graph（节点属性 + 双向邻接表）
	graph, err := s.buildGraphFromSnap(ctx, snapName)
	if err != nil {
		return nil, err
	}

	// 2. 用实时遥信覆盖断面中的开关状态
	if len(yxData) > 0 {
		graph.UpdateSwitchNodeYxData(convertApiYxDataToModel(yxData))
	}

	// 3. 复用 TopoAnalysisService 的电气岛划分与着色
	analysis := s.srv.TopoAnalysisService().(*topoAnalysisService)
	islands := analysis.performDfsPartition(graph)
	if len(islands) == 0 {
		dasmiddleware.WarnfCtx(ctx, "[断面] SnapIslandColor 着色结果为空 snapName=%s", snapName)
	}

	result := analysis.assignElectricalProperties(islands)
	dasmiddleware.InfofCtx(ctx, "[断面] SnapIslandColor 完成 snapName=%s islandCount=%d", snapName, len(result))
	return result, nil
}

// buildGraphFromSnap 从断面文件还原 model.Graph。
//
// 与 TopoToolbox.QueryGraphById 的产物结构保持一致：
//   - GraphNodes：节点id → GraphNode（含 Labels 与 Properties）
//   - AdjacencyList：双向邻接表
func (s *snapService) buildGraphFromSnap(ctx context.Context, snapName string) (*model.Graph, error) {
	data, err := s.loadSnapFile(snapName)
	if err != nil {
		return nil, err
	}

	nodes := make(map[string]*model.GraphNode, len(data.Nodes))
	for _, item := range data.Nodes {
		if item == nil || item.Id == "" {
			continue
		}
		labels := make(map[string]bool, len(item.Labels))
		for k, v := range item.Labels {
			labels[k] = v
		}
		props := make(map[string]string, len(item.Properties))
		for k, v := range item.Properties {
			props[k] = v
		}
		nodes[item.Id] = &model.GraphNode{
			GraphBaseNode: &model.GraphBaseNode{
				ID:         item.Id,
				Name:       item.Name,
				Type:       item.Type,
				Labels:     labels,
				Properties: props,
			},
		}
	}

	adjacency := make(map[string]map[string]struct{})
	for _, rel := range data.Relationships {
		if rel == nil {
			continue
		}
		from, to := rel.From, rel.To
		if _, ok := nodes[from]; !ok {
			continue
		}
		if _, ok := nodes[to]; !ok {
			continue
		}
		if _, ok := adjacency[from]; !ok {
			adjacency[from] = make(map[string]struct{})
		}
		if _, ok := adjacency[to]; !ok {
			adjacency[to] = make(map[string]struct{})
		}
		// 双向邻接：与 QueryNodeConnectRelationshipByGraphIds 产出一致
		adjacency[from][to] = struct{}{}
		adjacency[to][from] = struct{}{}
	}

	return &model.Graph{
		GraphID:       data.GraphId,
		GraphNodes:    nodes,
		AdjacencyList: adjacency,
	}, nil
}

// loadSnapFile 读取并反序列化断面文件（gzip + JSON）。
func (s *snapService) loadSnapFile(snapName string) (*api.SnapFileData, error) {
	path := s.snapFilePath(snapName)

	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, errors.WithCode(code.ErrBusinessCode, "断面文件不存在：%s", snapName)
		}
		return nil, errors.Wrapf(err, "获取断面数据失败：%s", path)
	}
	defer func() {
		_ = file.Close()
	}()

	gzReader, err := gzip.NewReader(file)
	if err != nil {
		return nil, errors.Wrapf(err, "断面文件解压失败：%s", path)
	}
	defer func() {
		_ = gzReader.Close()
	}()

	var data api.SnapFileData
	if err := json.NewDecoder(gzReader).Decode(&data); err != nil {
		return nil, errors.Wrapf(err, "断面文件解析失败：%s", path)
	}
	return &data, nil
}

// snapDirectory 返回断面目录，缺省回退到 Java 默认值。
func (s *snapService) snapDirectory() string {
	if s.graphCfg != nil && s.graphCfg.SnapDirectory != "" {
		return s.graphCfg.SnapDirectory
	}
	return "/data/snap"
}

// snapFileSuffix 返回断面文件扩展名。
func (s *snapService) snapFileSuffix() string {
	if s.graphCfg != nil && s.graphCfg.SnapFileSuffix != "" {
		return s.graphCfg.SnapFileSuffix
	}
	return ".bat"
}

// snapFilePath 拼接断面文件完整路径。
func (s *snapService) snapFilePath(snapName string) string {
	return filepath.Join(s.snapDirectory(), snapName+s.snapFileSuffix())
}

// relationKey 生成关系归一化键，保证 [n,m] 与 [m,n] 得到同一个 key。
func relationKey(a, b string) string {
	if a > b {
		a, b = b, a
	}
	return a + "###" + b
}

// isSnapSwitchEligible 判断节点是否计入断面开关列表。
// 对应 Java：node.hasLabel("Switch") && !isSmallCartSwitch(node.getId())
func isSnapSwitchEligible(node *api.SnapFileNode) bool {
	if node.Labels["Switch"] != true {
		return false
	}
	// 小推车开关系统无信息，需剔除
	return !strings.HasPrefix(node.Id, smallCartSwitchPrefix) || !strings.HasSuffix(node.Id, smallCartSwitchSuffix)
}

// convertApiYxDataToModel 将 api 层遥信数据转为 model 层，供 Graph.UpdateSwitchNodeYxData 使用。
func convertApiYxDataToModel(src map[string]*api.DeviceYxData) map[string]*model.DeviceYxData {
	if len(src) == 0 {
		return nil
	}
	result := make(map[string]*model.DeviceYxData, len(src))
	for key, val := range src {
		if val == nil {
			continue
		}
		result[key] = &model.DeviceYxData{
			Mrid:    val.Mrid,
			Quality: val.Quality,
			Value:   val.Value,
		}
	}
	return result
}
