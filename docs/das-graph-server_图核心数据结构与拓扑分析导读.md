# `das-graph-server` 图核心数据结构与拓扑分析导读

> 阅读对象：`internal/das-graph-server/model` 与 `internal/das-graph-server/service`（聚焦 `topo_*.go`）
> 范围：图/节点的内存数据结构、图算法、Cypher 查询模式、拓扑分析的入口与流程
> 不评价业务流程、缩进/Tab/空格、`gofmt` 格式差异

---

## 一、图的核心内存结构（`model/`）

### 1.1 `Graph` —— 内存中的电网拓扑

文件：`f:\das-go\internal\das-graph-server\model\graph.go`

```go
type Condition func(*GraphNode, []*GraphNode) bool
type FindNodeCondition func(*GraphNode) bool

type Graph struct {
    GraphID       string                                 // 图 ID
    GraphNodes    map[string]*GraphNode                  // 节点表：id → 节点
    AdjacencyList map[string]map[string]struct{}         // 邻接表：id → {邻居 id 集合}
}
```

**关键设计**：
- **稀疏邻接表**（`map[string]map[string]struct{}`）而不是边列表或邻接矩阵；
- `AdjacencyList` 中的边**不带属性**，方向无向（建图时手动 `adj[id1][id2]=struct{}{}; adj[id2][id1]=struct{}{}`，见 `topo_toolbox.go:169-170`）；
- 节点通过指针共享（同图内同一个节点实例出现在 `GraphNodes` 和 `FindShortestPaths` 的 `path` 中）。

### 1.2 `GraphBaseNode` 与 `GraphNode`

文件：`f:\das-go\internal\das-graph-server\model\graph_node.go`

```go
type GraphBaseNode struct {
    ID         string            // 设备 MRID
    Name       string            // 设备名称
    Type       string            // CIM 类型（Breaker/BusbarSection/ACLineSegment/ConnectivityNode/...）
    Labels     map[string]bool   // CIM 多标签（ConductingEquipment/Switch/...）
    Properties map[string]string // CIM 属性扁平化
}

type GraphNode struct {
    *GraphBaseNode
    yxData map[string]*DeviceYxData  // 遥信（按属性名索引，如 "SwitchPos"）
}

type DeviceYxData struct {
    Mrid    string `json:"mrid"`
    Quality string `json:"quality"`   // "1" = 有效
    Value   string `json:"value"`
}
```

**关键设计**：
- `Properties` 全部 `string` 类型，**数值字段也按字符串存储**（如 `BaseVoltage`、`PSRType`、`EquipmentContainer`）；
- 业务判定**完全基于字符串前缀/相等**（`PD_30000000_`、`PD_30500000`、`'true'`、`'false'`）；
- `yxData` 与基类数据分离，`CloneWithoutYxData` 用于"不带遥信"克隆（缓存场景）。

### 1.3 业务判定方法（在 `GraphNode` 上）

```go
// 开关是否闭合（带遥信质量码 fallback）
func (n *GraphNode) IsClosed() bool

// 出线开关（Breaker 且 EquipmentContainer 以 PD_30000000_ 开头）
func (n *GraphNode) IsOutputSwitch() bool

// 联络开关（Switch 标签 + normalOpen == "true"，排除组合开关）
func (n *GraphNode) IsLinkedSwitch() bool

// 站内电源点（BusbarSection 且 EquipmentContainer 以 PD_30000000_ 开头）
func (n *GraphNode) IsPowerSource() bool
```

> `IsClosed()` 逻辑复杂（`graph_node.go:125-148`），融合了遥信质量码、默认值（联络开关/接地刀闸默认断开）、组合开关特判。**这是整个图分析的核心开关状态语义**。

### 1.4 `GraphTreeNode`（树形 DTO）

```go
type GraphTreeNode struct {
    *GraphNode
    ParentID string
    Children []*GraphTreeNode
}
```

仅在 `BuildTreeFromStartNode`/`ToGraphTree`/`buildTreeDFS` 中使用，是平衡分析等场景的输出结构。

---

## 二、图算法（`model/graph.go`）

### 2.1 三大算法总览

| 算法 | 入口 | 复杂度 | 用途 |
| --- | --- | --- | --- |
| 孤岛检测 | `DetectIsolatedIslands()` | O(V+E) | 找无电源点的连通区域 |
| 最短路径（多条） | `FindShortestPaths()` | O(V+E) | BFS + 排除/终止条件回调 |
| 最短路径（单条） | `FindShortestPath()` | 同上 | 包装 `FindShortestPaths(..., IntPtr(1))` |
| 树构建（DFS） | `buildTreeDFS()` | O(V+E) | 电源追踪、平衡分析 |

### 2.2 `FindShortestPaths` —— **拓扑分析最核心的图算法**

签名（`graph.go:177-240`）：

```go
func (g *Graph) FindShortestPaths(
    start string,                           // 起始节点 ID
    exclusion Condition,                    // 排除条件（true → 该节点不入队）
    termination Condition,                  // 终止条件（true → 路径收集）
    maxDepth *int,                          // 最大深度（默认 200 或 viper: graph.default_depth）
    maxNum *int,                            // 最大返回路径数（nil = 无限制）
) [][]*GraphNode
```

**实现要点**：
- **BFS + 路径拷贝**：`queue` 中元素是完整路径，每次扩展复制 `currentPath`；
- **`visited` 用指针 key**（`map[*GraphNode]bool`）：保证对同一节点实例不重复访问；
- **早停**：`maxNum` 达到后立即 `break` 出 BFS 主循环；
- **默认深度**：`viper.GetInt("graph.default_depth")` 配置缺失或 `<=0` 时取 200。

**性能问题**：
1. `visited` 用指针 key，跨图或重建节点后失效（缓存场景下 `CloneWithoutYxData` 会克隆出新节点，原 BFS `visited` 失效）；
2. 路径深拷贝导致**内存与 GC 压力**在大图中显著；
3. 队列 `queue[1:]` 是 O(n) 操作，**应使用 head 索引或环形缓冲**。

**典型调用模式**（见各服务）：
```go
graph.FindShortestPath(
    startNode.ID,
    func(node *model.GraphNode, path []*model.GraphNode) bool {
        return !node.IsClosed()   // 排除：断开开关
    },
    func(node *model.GraphNode, path []*model.GraphNode) bool {
        return node.IsPowerSource()  // 终止：站内电源
    },
    converter.IntPtr(200),
)
```

### 2.3 `DetectIsolatedIslands` —— BFS 找孤岛（`graph.go:39-128`）

```
1) 收集导电设备（HasLabel("ConductingEquipment")）
2) 收集电源点（IsPowerSource()）
3) BFS：从每个未访问的导电节点开始，记录所有连通区域
4) 筛选：无电源点的区域 = 孤岛
```

**注意**：这里**不区分开关开断状态**——只要图上连通即认为物理连通。`topo_analysis_service.go:performDfsPartition` 才是"按闭合开关切分"的版本（区分"电气岛"）。

### 2.4 `UpdateSwitchNodeYxData` —— 注入遥信（`graph.go:131-153`）

```
data: { "deviceId:SwitchPos" -> {Quality, Value}, ... }
→ 解析出 deviceId 与属性名
→ 找到节点，调用 SetYxPropValue
→ 根据 IsClosed() 维护 Properties["open"] 字段
```

### 2.5 `buildTreeDFS` —— 树形构建（`graph.go:298-333`）

**关键策略**：
- `keyNodeCondition == nil || keyNodeCondition(neighbor)`：邻居是"关键节点" → 创建子树节点
- 否则：`buildTreeDFS(neighbor, currentTreeNode, ...)` —— **递归时保持当前树节点不变**，即跳过中间节点
- 邻居排序：`sort.Strings(neighborIdList)` 保证确定性遍历

---

## 三、拓扑分析核心服务（`service/topo_analysis_service.go`）

文件：`f:\das-go\internal\das-graph-server\service\topo_analysis_service.go`（约 880 行）

### 3.1 接口与结构

```go
type TopoAnalysisService interface {
    IslandColor(ctx, graphId) ([]*IslandDTO, error)
    GetPSRTypeMap(ctx) (map[string]*PSRTypeDTO, error)
    GetEquipmentContainerMap(ctx) (map[string]map[string]string, error)
    QueryNode(ctx, graphId, label) ([]map[string]string, error)
    PowerTrace(ctx, id, graphId) ([]*NodeDTO, error)
    GetSubstationList(ctx, fileName) ([]*NodeDTO, error)
    GetFeederSupplyRangeColorByDeviceId(ctx, deviceId) ([]*NodeDTO, error)
    GetPowerSupplyRangeColor(ctx, graphId, stationId) ([]*NodeDTO, error)
    QueryOutputSwitchByFeeder(ctx, feederId) (*NodeDTO, error)
    GetRunMode(ctx, graphId) (*RunModeDTO, error)
    QueryAllOutputSwitchBusbarSectionPairMap(ctx) (*OutputSwitchBusbarSectionPair, error)
    QueryAllOutputSwitchList(ctx) ([]*SwitchDTO, error)
    QueryFeederByOutputSwitchId(ctx, switchId) (*FeederDTO, error)
}

type topoAnalysisService struct {
    srv *Service   // 通过 Service 聚合根访问 graphdb/redis/topoToolbox/...
}
```

### 3.2 入口函数全景

| 函数 | 行号 | 数据源 | 输出 |
| --- | ---: | --- | --- |
| `IslandColor` | 111-119 | `TopoToolbox.QueryGraphById` → `performDfsPartition` → `assignElectricalProperties` | 电气岛着色 |
| `performDfsPartition` | 123-199 | 内存图 | `map[int][]*GraphNode` 电气岛编号 |
| `assignElectricalProperties` | 232-301 | 岛 → 电气属性 | `[]*IslandDTO` |
| `sortIslandDTOs` | 304-320 | IslandDTO | 按 NOT_ELECTRIC_GROUND→NOT_ELECTRIC→ELECTRIC→ELECTRIC_GROUND 排序 |
| `GetPSRTypeMap` | 322-344 | FalkorDB `MATCH(n:PSRType)` | 类型映射 |
| `GetEquipmentContainerMap` | 346-367 | FalkorDB `MATCH(n:EquipmentContainer)` | 容器映射 |
| `QueryNode` | 369-399 | FalkorDB 动态 label | 节点属性 |
| `PowerTrace` | 401-472 | `TopoToolbox.QueryGraphById` + `FindShortestPath` | 电源追踪路径 |
| `GetSubstationList` | 474-499 | FalkorDB `MATCH(n:Substation)` | 变电站节点 |
| `resolveFeederByDeviceId` | 502-527 | `TopoToolbox.GetGraphNodeByIds` | 馈线 ID |
| `GetFeederSupplyRangeColorByDeviceId` | 528-610 | `QueryFeederConnectionTopology` + BFS | 馈线供电范围 |
| `GetPowerSupplyRangeColor` | 612-656 | `QueryGraphById` + 多源 BFS | 变电站供电范围 |
| `QueryOutputSwitchByFeeder` | 657-689 | FalkorDB | 出线开关 |
| `QueryFeederByOutputSwitchId` | 691-735 | FalkorDB | 出线开关→馈线 |
| `GetRunMode` | 737-837 | `QueryGraphById` + 多源 `FindShortestPath` + BFS | 运行模式（电气倒闸方案） |
| `getBfsOrderedSwitches` | 840-873 | 内存 BFS | 有序开关列表 |
| `calculateLinePowerSupply` | 876-953 | 多路径分析 | 各线路独立供电时的开关状态矩阵 |

### 3.3 核心算法流程图

```
┌──────────────────────────────────────────────────────────────────┐
│  IslandColor(graphId)                                            │
│  ├─ TopoToolbox.QueryGraphById(ctx, graphId, LevelTwo)           │
│  │   └─ FalkorDB: 文件→FILE→GRAPH_NODE→Connect 关系             │
│  ├─ performDfsPartition(graph)                                  │
│  │   ├─ 构造 connectedGraph：node.IsClosed() && n.IsClosed() 才连│
│  │   ├─ 优先 BFS 遍历 Breaker                                    │
│  │   ├─ 补全：处理无 Breaker 孤岛                                │
│  │   └─ 把 Switch && !IsClosed 的节点标记为 -1（边界）          │
│  └─ assignElectricalProperties(islands)                         │
│      ├─ 收集 electricIslandNoSet（站内电源 / SynchronousMachine）│
│      ├─ 收集 groundDisconnecterIslandNoSet（接地的接地刀闸）     │
│      └─ 每个节点 → ELECTRIC / NOT_ELECTRIC / GROUND / _GROUND   │
└──────────────────────────────────────────────────────────────────┘

┌──────────────────────────────────────────────────────────────────┐
│  GetPowerSupplyRangeColor(graphId, stationId)                    │
│  ├─ TopoToolbox.QueryGraphById(...)                             │
│  ├─ 在图中找 IsPowerSource() && EquipmentContainer==stationId   │
│  ├─ 对每个母线起点 BFS：                                         │
│  │   ├─ 遇 !IsClosed 节点 skip                                   │
│  │   └─ 加入结果并继续 BFS                                       │
│  └─ 返回 []*NodeDTO                                              │
│  ⚠ 注意：对母线起点的 BFS 入队时只判断 closed，未判断 closed    │
│    之前会把该母线本身 append 到 result；母线本身 IsPowerSource() │
└──────────────────────────────────────────────────────────────────┘

┌──────────────────────────────────────────────────────────────────┐
│  GetRunMode(graphId)                                             │
│  ├─ TopoToolbox.QueryGraphById(ctx, graphId, LevelOne)          │
│  ├─ powerNodes = {SynchronousMachine | IsLinkedSwitch}           │
│  ├─ 对每个 powerNode：                                           │
│  │   FindShortestPath 到 PowerTransformer，深度 200             │
│  │   └─ filteredPath：仅保留 Breaker                             │
│  ├─ switchSet = 所有路径中 Breaker 的并集                        │
│  ├─ orderedSwitchIds = BFS 遍历 powerNodes[0] 收集的开关         │
│  ├─ dlyx：最后开关/联络开关 → 0；其余 → 1                         │
│  └─ xlgd = calculateLinePowerSupply(...)                         │
│      ├─ 对每条路径：其余路径中"第一个不在当前路径"的开关 → 断开  │
│      └─ 生成 LinePowerSupply{Line, Status[] } 矩阵              │
└──────────────────────────────────────────────────────────────────┘
```

### 3.4 关键 Cypher 查询模板

**`QueryNode`（动态 label，**存在注入风险**）**：
```cypher
MATCH(f:FILE {id: $graphId}) WITH f as f
MATCH(n:GRAPH_NODE)-[:FILE_TO]->(f)
WHERE n:<label>          ← 字符串拼接
RETURN n ORDER BY n.id DESC
```

**`QueryAllOutputSwitchList`**：
```cypher
MATCH (n:Switch{type:'Breaker',PSRType:'PD_30500000'})
WHERE n.EquipmentContainer STARTS WITH 'PD_30000000_'
RETURN n LIMIT 5000
```

**`QueryAllOutputSwitchBusbarSectionPairMap`**：
```cypher
MATCH (n:Switch{type:'Breaker',PSRType:'PD_30500000'})
      -[:Connect]->(:ConnectivityNode)-[:Connect]->(m:BusbarSection)
WHERE n.EquipmentContainer STARTS WITH 'PD_30000000_'
  AND m.EquipmentContainer STARTS WITH 'PD_30000000_'
RETURN n,m
```

**`GetSubstationList`（注意 `OR` 与 `AND` 优先级）**：
```cypher
MATCH(f:FILE {id: $fileName}) WITH f as f
MATCH(n:GRAPH_NODE)-[:FILE_TO]->(f)
WHERE n:Substation AND n.PSRType = 'PD_30000000' OR n.id STARTS WITH 'PD_30000000_'
RETURN n ORDER BY n.id DESC
```
> ⚠ **逻辑陷阱**：Cypher 中 `AND` 优先级高于 `OR`，实际等价于
> `(n:Substation AND n.PSRType='PD_30000000_') OR n.id STARTS WITH 'PD_30000000_'`
> 这与作者意图（"Substation 且 PSRType=PD_30000000 或者 id 以 PD_30000000_ 开头"）可能不一致；如要"二者同时满足"应加括号。

**`QueryOutputSwitchByFeeder`**：
```cypher
MATCH (a:ACLineSegment{EquipmentContainer:$feederId})
      -[:Connect]->(:ConnectivityNode)-[:Connect]->(b:Breaker{PSRType:'PD_30500000'})
WHERE b.EquipmentContainer STARTS WITH 'PD_30000000_'
RETURN b
```

**`QueryFeederByOutputSwitchId`**：
```cypher
MATCH (c:Feeder)<-[:EquipmentContainer]-(a:ACLineSegment)
      -[:Connect]->(:ConnectivityNode)-[:Connect]->(b:Breaker{PSRType:'PD_30500000'})
WHERE b.id = $outputSwitchId
  AND b.EquipmentContainer STARTS WITH 'PD_30000000_'
RETURN c
```

### 3.5 工具函数 `getStringValue`（`topo_analysis_service.go:100-108`）

```go
func getStringValue(val interface{}, exists bool) string {
    if !exists || val == nil { return "" }
    if str, ok := val.(string); ok { return str }
    return fmt.Sprintf("%v", val)  // 非 string 转字符串
}
```
非字符串类型走 `fmt.Sprintf("%v", ...)`——`int` 会变成 `"1"` 而不是 `"true"`，可能导致业务判定偏差。

---

## 四、拓扑工具与底座（`service/topo_toolbox.go`）

文件：`f:\das-go\internal\das-graph-server\service\topo_toolbox.go`（819 行，详见 `docs/topo_toolbox_编码规范审查报告.md`）

关键导出接口：
```go
type TopoToolbox interface {
    QueryGraphById(ctx, graphId, level) (*model.Graph, error)
    QueryRelatedGraphIds(ctx, graphId) []string
    GetGraphNodeByIds(ctx, nodeIds) (map[string]*model.GraphNode, error)
    QueryFeederConnectionTopology(ctx, feederId) (*model.Graph, error)
    QueryAdjacentFaGraphAndFeederTopology(ctx, feederId) (map[string]string, error)
    GetDeviceElectricSides(ctx, graphId, switchId) ([]*api.DeviceElectricSide, error)
    QueryAllFeederConnectionTopology(ctx, feederIds) (*model.Graph, error)
}
```

被所有 topo_* 服务依赖：`topo_analysis_service.go`、`fault_recovery.go`、`balance.go` 全部走 `t.srv.TopoToolbox()` 拿到该接口。

---

## 五、图构建与 CIM 入口（`service/topo_graph.go`）

文件：`f:\das-go\internal\das-graph-server\service\topo_graph.go`（约 1500+ 行）

### 5.1 模型生成队列（`topo_graph.go:67-130`）

```go
type modelGenQueue struct {
    queue        chan func()  // 缓冲 1000
    runningCount int32        // 原子计数
    stop         chan struct{}
}

var (
    modelGenQueueInstance *modelGenQueue
    modelGenQueueOnce     sync.Once
)

func init() { getGenQueue() }   // 包级 init 启动后台 goroutine
func getGenQueue() *modelGenQueue { ... }   // sync.Once 单例
func (q *modelGenQueue) start() { ... }     // 单线程消费
func (q *modelGenQueue) submit(task func()) { ... }
```

**设计要点**：
- **单线程顺序执行模型生成任务**——避免并发写 FalkorDB 引发的竞态；
- 缓冲 1000 任务，CIM 批量导入时排队；
- `submit` 非阻塞（select default → 丢弃并 warning）；
- `init()` 启动后台 goroutine——**包加载即启动 goroutine**，测试时难以关闭。

### 5.2 核心入口（CIM 上传）

```go
func (s *topoGraphService) UploadCIMFiles(ctx, req) (*BatchUploadResultVO, error)
func (s *topoGraphService) BatchImport(ctx, req) ([]string, error)
func (s *topoGraphService) ChangeVersionAndGenModel(ctx, id, regionId, version, generateLedger) error
func (s *topoGraphService) RebindAnalogsToUsf(ctx, graphId, subregionId, updateBy) error
```

**链路**：
```
UploadCIMFiles
├─ yfkclient/yuntuclient（云图接口：DrawBatch / AutoDrawForActiveBalance）
├─ graphdatabase：写入 FalkorDB
├─ tbaseequipment：写入 MySQL
├─ mqttclient：发布进度
└─ getGenQueue().submit(...) → 模型生成（CIM → FalkorDB 图）
    └─ graphModelService.BuildGraphFromCIM → genModel
```

### 5.3 `RebindAnalogsToUsf` 与 `RebindAnalogsToUsf` 实现

```go
func (s *topoGraphService) RebindAnalogsToUsf(
    ctx context.Context, graphId int64, subregionId string, updateBy string) error
```
通过 `yuntuclient.NewYunTuHttpClient().RebindAnalogsToUsf(...)` 调用云图，自动重绑模拟点。

---

## 六、`graph_model.go` —— 图模型构建（最大文件）

文件：`f:\das-go\internal\das-graph-server\service\graph_model.go`（约 2000 行）

只读接口（`graph_model.go:24-33`）：
```go
type GraphModelService interface {
    genModel(ctx, graphId, cimFilePath) error
    cleanModel(ctx, graphId) error
    generateLedgerAndPoint(ctx, filePath, graphId, subregionId) (*ImportEquipmentDto, error)
    BuildGraphFromCIM(ctx, graphId, cimContent) (*model.Graph, error)
}
```

CIM → FalkorDB 的转换：
- `genModel`：基于 CIM XML 解析，生成 FalkorDB 节点和边
- `generateLedgerAndPoint`：生成台账与测点（写入 MySQL + 推 MQTT）
- `BuildGraphFromCIM`：纯内存转换，返回 `*model.Graph`

### 关键 SQL 字符串模板（动态拼接）

文件内大量 `fmt.Sprintf` 拼接 Cypher 模板（详见 `docs/topo_toolbox_编码规范审查报告.md` 关于 Cypher 注入的部分），涉及 `FileNameDelimiter = "###"` 字符串拼装。

---

## 七、`fault_recovery.go` 与 `balance.go` 概览

### 7.1 `fault_recovery.go`（~1700 行）

接口（`fault_recovery.go:20-34`）：
```go
type FaultRecoveryService interface {
    QueryBreakerByGraphId(ctx, graphId) (map[string]map[string]string, error)
    QueryRelationshipOfSwitchByGraphId(ctx, graphId) (*api.TopoRelationshipDTO, error)
    SearchFaultUpstreamBreakerById(ctx, id) (*api.SwitchDTO, error)
    QueryLowVoltageSwitchByFaultAreaSwitchId(ctx, graphId, switchId) ([]*api.SwitchDTO, error)
    QuerySingleNode(ctx, id) (*api.NodeDTO, error)
    QueryBusbarSectionPathBySwitchId(ctx, graphId, switchId) ([][]*api.NodeDTO, error)
    SearchFaultDownstreamLinkSwitchById(ctx, graphId, id) ([]*api.SwitchDTO, error)
    QuerySwitchByGraphId(ctx, graphId) (map[string]map[string]string, error)
    SearchFaultUpstreamOpenSwitchById(ctx, id) (*api.SwitchDTO, error)
    SearchFaultAreaSwitchBySwitchId(ctx, graphId, id) ([]*api.SwitchDTO, error)
    SearchFaultDownstreamLinkSwitchMapBySwitchDTOList(ctx, graphId, ids) (*api.TopoRelationshipDTO, error)
    QueryAdjacentFaGraphAndFeederTopology(ctx, feederId) (map[string]string, error)
    QueryRelatedOpenSwitchBySwitchId(ctx, graphId, switchId) ([][]*api.SwitchDTO, error)
    QueryOneFeedRelatedBySwitchId(ctx, feederId, switchId) (*api.GraphFaData, error)
    QueryAllFeedRelatedBySwitchId(ctx, feederId, switchId) (*api.GraphFaData, error)
    GetDeviceElectricSides(ctx, graphId, switchId) ([]*api.DeviceElectricSide, error)
    QueryNodeByIds(ctx, ids) ([]*api.NodeDTO, error)
}
```

**典型算法**：
- `SearchFaultUpstreamBreakerById`：MATCH path = (a{id:$id})-[:Connect*]->(b:Breaker{PSRType:'PD_30500000'})，要求路径上**所有非开关节点都闭合**（`normalOpen` 不存在或为 `'false'`）；
- `SearchFaultDownstreamLinkSwitchById`：从母线出发 shortestPath 到 `Breaker{normalOpen:'true', open:'true'}` 的联络开关；
- `GetDeviceElectricSides`：从开关的两侧方向做 BFS 找电源点，区分**电源侧/负荷侧**。

### 7.2 `balance.go`（296 行）

接口（`balance.go:14-20`）：
```go
type BalanceService interface {
    QueryRelatedSwitchByTransformerId(ctx, transformerId) ([]*NodeDTO, error)
    OrderNearestTransformerList(ctx, deviceId, transformerIds) ([]*BalanceRespDTO, error)
    QueryRelationShipByGraphId(ctx, graphId, outputBreakerId) (*TreeNodeDTO, error)
    QueryRelationShipMapByGraphId(ctx, graphId, snapName) (map[string][]map[string]string, error)
    QueryAssetKindMapByGraphId(ctx, graphId) (map[string]string, error)
}
```

**关键算法**：
- `OrderNearestTransformerList`：使用 FalkorDB `SHORTESTPATH` + `reduce(dist=0, k in [...])` 计算线段总长度，按距离排序；
- `QueryRelationShipByGraphId`：BFS/DFS 构建馈线供电树（`buildTreeDFS` 递归 `maxDepth=50`）；
- `QueryAssetKindMapByGraphId`：根据 `Assets` 关系找线路型号（容错查询）。

---

## 八、调用关系总览

```
controller/topo_analysis_controller.go
└─ service.TopAnalysisService
   ├─ service.Service.graphdb (FalkorDB)
   ├─ service.Service.TopoToolbox()
   │   └─ service.topoToolBoxSrv
   │       ├─ service.Service.graphdb (FalkorDB)
   │       ├─ service.Service.redisIns (Redis)
   │       └─ yfkclient.NewYfkHttpClient()
   └─ service.Service.balanceService（少量调用）
```

---

## 九、典型数据流（以 `GetPowerSupplyRangeColor` 为例）

```
HTTP GET /topoAnalysis/getPowerSupplyRangeColor?graphId=xxx&stationId=yyy
└─ controller/topo_analysis_controller.go:GetPowerSupplyRangeColor
   └─ topoAnalysisService.GetPowerSupplyRangeColor(ctx, graphId, stationId)
      ├─ topoToolbox.QueryGraphById(ctx, graphId, LevelTwo)
      │   ├─ FalkorDB: MATCH (n:GRAPH_NODE)-[:Connect]->(m)-[:FILE_TO]->(:FILE{id:$graphId}) ...
      │   ├─ GetGraphNodeByIds → Redis 缓存 + FalkorDB 批查
      │   ├─ batchQueryDeviceYxData(switchIds, ":SwitchPos") → Redis pipeline
      │   └─ graph.UpdateSwitchNodeYxData(...)
      ├─ 在图中找 IsPowerSource() && EquipmentContainer==stationId → busbarIds
      ├─ 对每个母线起点 BFS（遇 !IsClosed 跳过）
      └─ 返回 []*NodeDTO
```

---

## 十、风险与改进点（聚焦图核心）

### 10.1 `Graph` 数据结构风险
- `AdjacencyList` 用 `map[string]map[string]struct{}` 而非 slice of edges：边不带属性、无法表达方向/权重；
- `visited` 用 `map[*GraphNode]bool`（指针 key）——`CloneWithoutYxData` 会创建新指针，原 BFS 路径失效；
- `FindShortestPaths` 路径深拷贝在大图下内存/GC 压力大。

### 10.2 业务判定高度依赖字符串
- `IsPowerSource` / `IsOutputSwitch` / `IsLinkedSwitch` 均基于 `strings.HasPrefix(EquipmentContainer, "PD_30000000_")` 等前缀匹配；
- 类型字段 `node.Type` 是 string，无枚举保护；
- `Properties` 是 `map[string]string`，无类型校验；
- **CIM 版本升级或 ID 命名规则变化时易大面积失效**。

### 10.3 `IsClosed()` 语义复杂
- 融合遥信质量码、默认值、组合开关特判；
- 不同函数对"默认闭合"的假设不同：`IsClosed()` 默认 `!IsLinkedSwitch && Type!="GroundDisconnector"`，而 `performDfsPartition` 等算法又叠加自己的判断；
- **缺少集中的开关状态语义文档**。

### 10.4 Cypher 查询模式不一致
- 部分用参数化（`$feederId`、`$graphId`），部分用字符串拼接（`QueryNode` 的 `label`，`topo_toolbox.go` 的 `graphId/feederId`）；
- 同一文件中混用两种风格（`QueryFeederConnectionTopology` 用参数，`queryFeederAdjacencyMap` 用拼接）；
- `GetSubstationList` 的 `WHERE ... AND ... OR ...` 优先级陷阱。

### 10.5 模型生成队列生命周期
- `init()` 启动后台 goroutine，不可关闭，单元测试需特殊处理；
- 单线程串行执行，CIM 大批量导入时性能瓶颈；
- 没有优先级、取消、超时控制。

### 10.6 缓存一致性
- `graphNodeCache`（`ristretto`）缓存 `*model.GraphNode` 的**带遥信完整版**；
- `GetGraphNodeByIds` 读缓存后 `CloneWithoutYxData` 返回给调用方；
- 但 `CloneWithoutYxData` 仍然共享基类指针 → **修改返回的节点属性会影响缓存内节点**。

---

## 十一、文件清单与定位

| 路径 | 行数 | 角色 |
| --- | ---: | --- |
| `model/graph.go` | ~334 | Graph 结构 + BFS/DFS/孤岛算法 |
| `model/graph_node.go` | ~210 | GraphNode + 业务判定方法 |
| `model/das-topo-hb/ttopograph/` | 小 | GORM 实体：图主表 |
| `model/das-topo-hb/ttopofile/` | 小 | GORM 实体：拓扑文件 |
| `model/das-topo-hb/tfiledirectory/` | 小 | GORM 实体：文件目录 |
| `service/topo_analysis_service.go` | ~880 | **拓扑分析 13 接口**（已读完） |
| `service/topo_toolbox.go` | 819 | 图查询/缓存/Redis 遥信 |
| `service/topo_graph.go` | ~1500+ | 拓扑 CRUD + CIM 上传 + 模型生成队列 |
| `service/topology_graph_crud.go` | - | CRUD 拆分 |
| `service/topo_graph_draw.go` | - | 绘图拆分 |
| `service/graph_model.go` | ~2000 | **CIM → FalkorDB 图模型构建** |
| `service/fault_recovery.go` | ~1700 | 故障恢复 17 接口 |
| `service/balance.go` | 296 | 平衡分析 5 接口 |
| `service/topo_file.go` | 中 | 拓扑文件版本 |
| `service/file_directory.go` | 小 | 文件目录 |
| `service/utils.go` | 中 | `convertToGraphNode`、文件安全 |
| `service/topo_analysis_service_test.go` | - | 唯一拓扑分析测试 |
| `service/graph_model_test.go` | - | 唯一图模型测试 |

---

## 十二、入手建议

1. **理解图数据**：先看 `model/graph_node.go`（节点 + 业务判定）→ `model/graph.go`（图结构 + BFS/DFS）→ 跑一次 `topo_analysis_service_test.go` 验证算法行为。
2. **理解查询链**：`topo_toolbox.go` 是底座（被 4 个服务依赖），先看 `QueryGraphById` 如何把 FalkorDB 结果转 `Graph` + 注入遥信。
3. **理解分析算法**：`topo_analysis_service.go` 中 `IslandColor` → `performDfsPartition` → `assignElectricalProperties` 是闭环示例，再看 `GetRunMode`（最复杂的多源最短路径 + 矩阵生成）。
4. **理解 CIM 入口**：`topo_graph.go` 的 `UploadCIMFiles` + `modelGenQueue` 是模型生成入口；`graph_model.go` 是具体实现（最大单文件）。
5. **横向对比**：`fault_recovery.go` 与 `balance.go` 多处复用 `TopoToolbox` 与 `FindShortestPath`，可作为图算法复用模板。

---

## 十三、总结

`das-graph-server` 的图核心是：

- **`Graph` + `GraphNode`**：扁平化的 CIM 内存模型，**强字符串语义**（前缀匹配 + 字符串属性）；
- **`FindShortestPaths` + `DetectIsolatedIslands` + `buildTreeDFS`**：三大算法基石；
- **`TopoToolbox`**：唯一的"图 + 缓存 + 遥信 + HTTP"集成入口，被 4 个服务复用；
- **`TopoAnalysisService`**：13 个分析接口 = FalkorDB 查询 + 内存图算法 + 业务属性注入；
- **`TopoGraphService`**：CIM 上传/模型生成/绘图入口，含单线程生成队列。

主要改进空间：**字符串语义统一化、Cypher 全面参数化、图算法接口化、缓存一致性、单元测试覆盖**。
