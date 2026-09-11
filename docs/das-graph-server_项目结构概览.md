# `internal/das-graph-server` 项目结构概览

> 阅读对象：`f:\das-go\internal\das-graph-server` 整个微服务
> 阅读范围：模块职责、文件划分、调用关系、技术栈、入口与生命周期、配置、依赖、现状与风险
> 不评价业务流程、缩进/Tab/空格、`gofmt` 格式差异

---

## 一、项目定位（一句话）

`das-graph-server` 是**配电自动化系统的图模（Graph Model）服务端**：以 **FalkorDB 图数据库** 为核心，承载**电网拓扑（CIM）模型**的导入、查询、染色、电源追踪、故障定位、馈线/平衡分析与自动绘图，并通过 **HTTP（Swagger）**、**RocketMQ**、**MQTT** 三类接口对外提供能力。

---

## 二、整体目录结构

```
internal/das-graph-server/
├── app.go              # 应用入口（NewApp + run）
├── run.go              # Run(cfg) 阻塞入口
├── server.go           # 生命周期：createAPIServer / PrepareRun / Run
├── router.go           # Gin 路由 + 中间件
│
├── api/                # 接口 DTO（Swagger 注释在此）
│   ├── topo.go
│   ├── topo_graph.go
│   ├── file_directory.go
│   └── fault_recovery.go
│
├── config/             # 配置聚合（仅做 Options 包装）
│   └── config.go
│
├── controller/         # HTTP 控制器层（Gin Handler）
│   ├── balance.go
│   ├── fault_recovery.go
│   ├── file_directory.go
│   ├── topo_analysis_controller.go
│   ├── topo_file.go
│   └── topo_graph.go
│
├── enums/              # 业务枚举
│   ├── draw_type.go
│   ├── graph_level.go
│   ├── graph_status.go
│   └── topo_file_type.go
│
├── model/              # 领域模型（核心数据结构）
│   ├── graph.go            # Graph + 图遍历算法（DFS/BFS/DetectIsolatedIslands/FindShortestPath...）
│   ├── graph_node.go       # GraphNode / GraphBaseNode / DeviceYxData
│   └── das-topo-hb/        # GORM 实体（按表分包）
│       ├── tfiledirectory/
│       ├── ttopofile/
│       └── ttopograph/
│
├── mqhandler/          # RocketMQ 消费者（按业务分包）
│   ├── consumer/
│   │   └── consumers.go        # 注册入口（当前为空，仅有注释示例）
│   └── exampleconsumer/
│       └── example.go          # 示例消费者
│
├── mqtthandler/        # MQTT 订阅 / 断连 / 消息处理
│   ├── mqtt_connection_lost_handler.go
│   ├── mqtt_message_handler.go
│   └── subscribers.go           # RegistrySubscribers（当前空实现）
│
├── options/            # 启动参数 / viper 配置
│   ├── options.go
│   └── validation.go
│
├── service/            # 业务服务层（核心，~6000+ 行）
│   ├── service.go               # Service 聚合根 + 各 Service 工厂
│   ├── utils.go                 # 通用工具（convertToGraphNode / FileSecurityValidator / base64+zlib）
│   ├── graph_model.go           # CIM → FalkorDB 图模型构建（最大文件）
│   ├── topo_graph.go            # 拓扑 CRUD（TopoGraphService 接口 39 行起）
│   ├── topo_graph_crud.go
│   ├── topo_graph_draw.go
│   ├── topo_file.go             # TopoFileService
│   ├── topo_analysis_service.go # 拓扑分析（IslandColor/PowerTrace/RunMode...）
│   ├── topo_analysis_service_test.go   # 唯一的服务层测试
│   ├── topo_toolbox.go          # 工具方法（图查询 + Redis 遥信 + 缓存）
│   ├── file_directory.go
│   ├── fault_recovery.go        # 故障恢复（16+ 接口）
│   ├── balance.go               # 平衡分析（5 接口）
│   ├── graph_model_test.go      # graph_model 测试
│   └── utils.go                 # convertToGraphNode + 文件安全
│
└── store/              # 数据访问层
    ├── store.go                 # Factory 接口 + 全局 client
    ├── repository.go            # 仓储接口定义
    ├── database/                # MySQL 仓储（GORM）
    │   ├── database.go
    │   ├── file_directory.go
    │   ├── topo_file.go
    │   ├── topo_graph.go
    │   └── migrate_database.gen.go    # 自动生成的迁移代码（勿手改）
    ├── graphdatabase/
    │   └── graphdb.go           # FalkorDB 初始化 + 索引/约束
    ├── mqttclient/
    │   ├── mqttclient.go
    │   ├── mqtt_model.go
    │   └── topics.go            # 仅 1 个测试主题
    └── rocketmqclient/
        ├── rocketmqclient.go
        └── topics.go            # 仅 ExampleTopic
```

---

## 三、技术栈与依赖

| 维度 | 选型 |
| --- | --- |
| Web 框架 | **Gin** |
| 配置 | **viper**（via `pkg-base`） |
| 日志 | `gdbds1a-team/gdbds1a-go/pkg-base/log` |
| 链路追踪 | **SkyWalking**（`go2sky` + `go2sky-plugins/gin/v3`） |
| Swagger | `swaggo/gin-swagger` |
| ORM | **GORM**（MySQL） |
| 图数据库 | **FalkorDB**（`github.com/FalkorDB/falkordb-go/v2`） |
| 缓存 | **ristretto**（包级全局 `graphNodeCache`） |
| 消息队列 | **RocketMQ** + **MQTT** |
| 优雅关停 | `pkg-base/shutdown` + posix signal |
| HTTP 客户端 | `yfkclient`（已审查） |
| 应用框架 | `pkg-base/app`（NewApp + RunFunc 模式） |

---

## 四、入口与生命周期

### 启动链路（`app.go` → `run.go` → `server.go`）

```
NewApp(basename)
└─ app.WithRunFunc(run(opts))          ← 装载到通用 app 框架
   └─ run() 内部匿名函数（启动顺序敏感）：
      1. log.Init / defer log.Flush
      2. datasource.GetDataSourceManager().InitFromViper()   ← 多数据源（MySQL）
      3. graphdatabase.InitGraphDatabase(opts.FalkordbOptions)  ← FalkorDB
      4. sky.New(...)                                        ← SkyWalking
      5. initRedis(opts.RedisOptions)                        ← 可选（Enable 判断）
      6. initMqtt(opts.MQTTOptions)                          ← URL 为空则跳过
      7. config.CreateConfigFromOptions(opts)
      8. Run(cfg)                                            ← 进入 server
         └─ createAPIServer → PrepareRun → Run
            ├─ initRouter：装载 6 路由（见下文）
            ├─ 注册关停回调：database.GetRDSFactory().Close() + genericAPIServer.Close()
            └─ gs.Start() + http Run()
```

### 路由注册（`router.go` + 各 controller）

```
GET  /swagger/*any                                  ← Swagger UI

GET  /balance/queryRelatedSwitchByTransformerId
POST /balance/orderNearestTransformerList
GET  /balance/queryRelationShipByGraphId
GET  /balance/queryAssetKindMapByGraphId           ← 注意重复注册（line 25、28）
GET  /balance/queryRelationShipMapByGraphId

GET  /faultRecovery/queryBreakerByGraphId
GET  /faultRecovery/queryRelationshipOfSwitchByGraphId
GET  /faultRecovery/searchFaultUpstreamBreakerById
GET  /faultRecovery/queryLowVoltageSwitchByFaultAreaSwitchId
GET  /faultRecovery/querySingleNode
GET  /faultRecovery/queryBusbarSectionPathBySwitchId
GET  /faultRecovery/searchFaultDownstreamLinkSwitchById
GET  /faultRecovery/querySwitchByGraphId
GET  /faultRecovery/searchFaultUpstreamOpenSwitchById
GET  /faultRecovery/searchFaultAreaSwitchBySwitchId
GET  /faultRecovery/queryRelatedOpenSwitchBySwitchId
GET  /faultRecovery/queryAdjacentFaGraphAndFeederTopology
GET  /faultRecovery/queryOneFeedRelatedBySwitchId
GET  /faultRecovery/queryAllFeedRelatedBySwitchId
GET  /faultRecovery/getDeviceElectricSides
POST /faultRecovery/queryNodeByIds
POST /faultRecovery/searchFaultDownstreamLinkSwitchMapBySwitchDTOList

InstallTopoGraphRouter / InstallFileDirectoryRouter / InstallTopoFileRouter / InstallTopoAnalysisRouter
```

### 中间件链

```
g.Use(v3.Middleware(g, go2sky.GetGlobalTracer()))   ← SkyWalking
g.Use(middleware.WrapSpanForHttp())                  ← span 包装
g.Use(middleware.SetTokenId())                       ← token 注入
```

---

## 五、核心服务（service.Service 聚合根）

```go
type Service struct {
    store    store.Factory            // MySQL + Repository 聚合
    mqClient *rocketmqclient.Client   // RocketMQ
    graphdb  *falkordb.FalkorDB       // FalkorDB 单例
    redisIns *redis.Redis             // Redis 单例
}
```

7 个子服务（通过 `Service.xxxService()` 工厂方法返回）：

| 子服务 | 文件 | 关注点 |
| --- | --- | --- |
| `TopoGraphService` | `topo_graph.go` (~2000 行) | 拓扑 CRUD + CIM 导入 + 模型生成（最大模块） |
| `GraphModelService` | `graph_model.go` | CIM→FalkorDB 图模型构建、`generateLedgerAndPoint` |
| `TopoFileService` | `topo_file.go` | 拓扑文件版本管理 |
| `TopoAnalysisService` | `topo_analysis_service.go` (~880 行) | 拓扑分析（孤岛/电源追踪/馈线供电范围/运行模式） |
| `TopoToolbox` | `topo_toolbox.go` (819 行) | 通用工具：图查询 + 缓存 + Redis 遥信 + HTTP 馈线 |
| `BalanceService` | `balance.go` | 主动平衡相关查询 |
| `FaultRecoveryService` | `fault_recovery.go` (~1700 行) | 故障定位、上下游开关、电源侧/负荷侧判定 |

> ⚠ `Service` 不是线程安全友好的：`NewService()` 中依赖了多个**全局单例**（`database.GetRDSFactory()`、`rocketmqclient.GetClientIns(nil)`、`graphdatabase.GetGraphDB()`、`redis.GetClient(nil)`），所有 controller 都 `service.NewService()` 重新构造（**每请求都 new 一个 Service**）。

---

## 六、领域模型

### `Graph`（`model/graph.go`）

```go
type Graph struct {
    GraphID       string
    GraphNodes    map[string]*GraphNode
    AdjacencyList map[string]map[string]struct{}
}
```

提供核心图算法：
- `DetectIsolatedIslands()` —— BFS 找孤岛
- `FindShortestPath()` / `FindShortestPaths()` —— BFS 路径搜索（自定义 Condition/FindNodeCondition/maxDepth 回调）
- `UpdateSwitchNodeYxData()` —— 注入遥信

### `GraphNode`（`model/graph_node.go`）

```go
type GraphBaseNode struct {
    ID         string
    Name       Type
    Labels     map[string]bool     // set 语义
    Properties map[string]string   // CIM 属性扁平化
}
type GraphNode struct {
    *GraphBaseNode
    yxData map[string]*DeviceYxData
}
```

辅助方法：`HasLabel` / `AddLabel` / `GetProperty` / `SetProperty` / `CloneWithoutYxData` / `IsClosed` / `IsPowerSource` / `IsLinkedSwitch` / `IsOutputSwitch` 等。

### `model/das-topo-hb/`

按表分包，每个子包对应一张 MySQL 表的 GORM 模型：
- `tfiledirectory/`：文件目录
- `ttopofile/`：拓扑文件（含 SVG/CIM 版本）
- `ttopograph/`：图（meta）

---

## 七、数据访问层

### `store.Factory` 接口（`store/store.go`）

```go
type Factory interface {
    Close() error
    GetGORMDB() *gorm.DB
    WithTransaction(func(Factory) error) error
    TopoGraphRepository() TopoGraphRepository
    TopoFileRepository() TopoFileRepository
    FileDirectoryRepository() FileDirectoryRepository
}
```

### 仓储实现（`store/database/`）

- `topo_graph.go` / `topo_file.go` / `file_directory.go` 实现上述接口；
- `database.go` 持有 GORM 实例；
- `migrate_database.gen.go` 为自动生成（注释 `// Code generated ... DO NOT EDIT.`）。

### 图数据库（`store/graphdatabase/graphdb.go`）

- 单例 `var graphDB *falkordb.FalkorDB`；
- `InitGraphDatabase` 创建 `REAL_TIME_GRAPH` 图并索引；
- 索引：`FILE.id`、`GRAPH_NODE.id`、`GRAPH_NODE.id1`（含 `GRAPH.CONSTRAINT` UNIQUE）；
- TODO 注释 `// TODO 索引不生效`（68 行）表明已知索引可能无效。

### 缓存（`topo_toolbox.go`）

- 全局 `var graphNodeCache *ristretto.Cache`（`init()` 中构造）；
- 容量 10000 keys / 20MB / 5min TTL。

---

## 八、配置（`options/options.go`）

```go
type Options struct {
    GenericServerRunOptions
    GRPCOptions                 // 当前未使用
    InsecureServing             // HTTP 服务
    MySQLOptions                // MySQL
    RedisOptions                // 可选（Enable 标志）
    Log
    FeatureOptions
    SkywalkingOptions
    RocketMQOptions
    MQTTOptions                 // URL 为空则跳过
    FalkordbOptions             // FalkorDB
}
```

特点：
- `ApplyTo` 与 `Complete` 当前都是 `return nil`，未实现配置生效逻辑；
- GRPC 框架代码已注释（`run.go`、`server.go`），保留接口但未启用。

---

## 九、MQ 与异步

| 组件 | 当前状态 |
| --- | --- |
| `mqhandler/consumer/consumers.go` | `RegisterMQConsumers` 为空实现，仅注释示例 |
| `mqhandler/exampleconsumer/example.go` | 仅 `ExampleTopic` 的示例消费者（打印消息） |
| `mqhandler/.../topics.go` | `TopicList = ["FWPF_EXAMPLE_TOPIC"]` |
| `mqtthandler/subscribers.go` | `RegistrySubscribers` 为空实现 |
| `app.go` 中的 RocketMQ 启动 | **被注释**（80-83 行），不实际启动消费者 |

**结论：RocketMQ / MQTT 在当前代码中仅完成了"骨架"——可启动、可连接，但实际业务消费者/订阅者均未注册。**

---

## 十、关键风险与现状

### 10.1 服务构造重复
- 所有 controller 在 `newXxxController(service.NewService())` 中**每个请求路径都重新构造 Service**；
- `Service` 持有 4 个全局单例的引用，构造本身廉价，但每请求 new 一个 Service 没有意义（不持有请求级状态）。

### 10.2 `Service` 初始化错误被吞
```go
func NewService() *Service {
    storeIns, _ := database.GetRDSFactory()
    mq, _ := rocketmqclient.GetClientIns(nil)
    redisIns, _ := redis.GetClient(nil)
    return &Service{ ... }
}
```
所有错误用 `_` 丢弃，初始化失败也返回"假成功"的 Service，下游使用会 panic。

### 10.3 路由重复注册
- `controller/balance.go` 中 `queryAssetKindMapByGraphId` 注册了两次（25、28 行）；
- 后注册的覆盖前者，行为取决于 Gin 内部 map 顺序，**可能引发诡异的"接口消失"**。

### 10.4 RocketMQ / MQTT 启动代码被注释
- `app.go:80-83` 与 `server.go:81-83` RocketMQ 启动被整段注释；
- `mqhandler/consumer/consumers.go` 与 `mqtthandler/subscribers.go` 是空实现；
- 意味着当前所有异步能力实际未生效。

### 10.5 `Graph` 图算法性能
- BFS/DFS 使用 `map[string]*GraphNode` + `map[string]map[string]struct{}`；
- 大规模图（数十万节点）会有 GC 与缓存压力；
- `FindShortestPath` 等算法使用 `queue[1:]` 复制（O(n)），而非环形队列。

### 10.6 缓存与全局状态
- `graphNodeCache` 包级全局，namespace/TTL 不可配置；
- `init()` 失败后 `nil`，调用方需做 nil 检查（**当前未做**，会 panic）。

### 10.7 测试覆盖严重不足
- `service/` 下 13 个 `.go` 文件，**仅 2 个 `_test.go`**（`topo_analysis_service_test.go`、`graph_model_test.go`）；
- `store/`、`controller/`、`mqhandler/`、`mqtthandler/` 全部零测试；
- `topo_toolbox.go`、`balance.go`、`fault_recovery.go` 均无测试。

### 10.8 `convertToGraphNode` 类型断言丢错
- 在 `topo_toolbox.go`、`fault_recovery.go`、`balance.go`、`topo_analysis_service.go` 多处 `node, _ := convertToGraphNode(...)`；
- 静默丢错导致脏数据进图。

### 10.9 `yfkclient` 强耦合 HTTP 依赖
- `topo_toolbox.go`、`fault_recovery.go` 多处 `yfkclient.NewYfkHttpClient().BaseFeederService().GetFeeder(...)`；
- 每次调用都 new client，连接未复用。

### 10.10 `migrate_database.gen.go` 已生成
- 表明该项目使用 GORM 自动迁移工具链；
- 但实际 GORM 模型（`model/das-topo-hb/`）如何与 `database.GetRDSFactory()` 同步？需要核 `database.go`（未读取）。

---

## 十一、模块依赖图

```
cmd/.../das-graph-server (cmd)
    └─ internal/das-graph-server/app.go
        ├─ options.NewOptions()
        ├─ datasource.GetDataSourceManager().InitFromViper()
        ├─ graphdatabase.InitGraphDatabase()        ← FalkorDB
        ├─ sky.New()                                ← SkyWalking
        ├─ initRedis() / initMqtt()                 ← 启动失败可降级
        └─ config.CreateConfigFromOptions() → Run()
            └─ server.PrepareRun().Run()
                ├─ installMiddleware (SkyWalking)
                ├─ installController (路由)
                ├─ InstallTopoGraphRouter  → TopoGraphService
                ├─ InstallFileDirectoryRouter → FileDirectoryService
                ├─ InstallTopoFileRouter → TopoFileService
                ├─ InstallTopoAnalysisRouter → TopoAnalysisService
                ├─ InstallBalanceRouter → BalanceService
                └─ InstallFaultRecoveryRouter → FaultRecoveryService
                                                  │
                                                  ▼
                                            service.Service (聚合)
                                                  │
                       ┌──────────────┬───────────┼─────────────┐
                       ▼              ▼           ▼             ▼
                  store.Factory  FalkorDB   RocketMQ      Redis + 缓存
                       │
            ┌──────────┼──────────┐
            ▼          ▼          ▼
       TopoGraph    TopoFile    FileDirectory
       Repository   Repository  Repository
            │
            ▼
         MySQL (GORM)
```

---

## 十二、文件大小（核心 .go 文件）

| 文件 | 行数估算 | 备注 |
| --- | ---: | --- |
| `service/graph_model.go` | ~2000 | CIM 解析 + 图模型构建，最大 |
| `service/fault_recovery.go` | ~1700 | 故障恢复 16+ 接口 |
| `service/topo_graph.go` | ~1500 | 拓扑 CRUD + CIM 导入 + 队列 |
| `service/topo_analysis_service.go` | ~880 | 拓扑分析 + 图算法 |
| `service/topo_toolbox.go` | 819 | 工具（图 + 缓存 + Redis） |
| `service/balance.go` | 296 | 平衡分析 |
| `service/topo_file.go` | 中 | 文件版本 |
| `service/file_directory.go` | 小 | 目录管理 |
| `store/database/*.go` | 中 | 仓储实现 |
| `controller/*.go` | 共 ~1500 | Swagger 注释密集 |

---

## 十三、典型请求示例（以 `fault_recovery/queryBreakerByGraphId` 为例）

```
HTTP GET /faultRecovery/queryBreakerByGraphId?graphId=xxx
└─ controller/fault_recovery.go:QueryBreakerByGraphId
   ├─ 参数校验：graphId 非空
   ├─ service.NewService() → faultSrv
   ├─ faultSrv.QueryBreakerByGraphId(ctx, graphId)
   │  └─ FalkorDB: MATCH(n:Breaker)-[:FILE_TO]->(:FILE {id:$graphId}) RETURN n LIMIT 5000
   └─ response.WriteDasResponse(ctx, nil, result)
```

---

## 十四、评估总结

| 维度 | 评价 |
| --- | --- |
| 模块划分 | 清晰（api/controller/service/store/model） |
| 依赖注入 | 弱（包级单例 + Service Locator） |
| 配置化 | 弱（`ApplyTo`/`Complete` 未实现） |
| 测试覆盖 | 极低（2/13 service 文件） |
| 异步能力 | 骨架已就位，业务消费者未注册 |
| 性能/缓存 | 局部使用 ristretto，但全局无 namespace/TTL 配置 |
| 图数据库 | 索引/约束已建（CIM 模型），但有 "TODO 索引不生效" 注释 |
| HTTP 入口 | Gin + Swagger 完整；REST 风格统一 |
| 错误处理 | 风格不一（详见各服务审查报告） |
| 可观测性 | SkyWalking 已接入，业务日志仅基础 |

### 主要技术债

1. **service.NewService() 吞错 + 每请求 new 实例**
2. **MQ/MQTT 业务消费者全部未注册**
3. **Cypher 注入风险**（`topo_toolbox.go`、`fault_recovery.go`）
4. **类型断言丢错导致脏数据**（`convertToGraphNode` 多处）
5. **路由重复注册**（`balance.go:25,28`）
6. **测试覆盖严重不足**

---

## 十五、建议的入手顺序（若需深入）

1. 先看 `service/service.go`（聚合根）+ `app.go`（启动顺序）
2. 再看 `store/graphdatabase/graphdb.go`（FalkorDB 入口）
3. 然后从 `controller/balance.go` 一个完整请求向下追到 `service/balance.go` → FalkorDB
4. 接着读 `service/topo_toolbox.go`（核心图查询 + 缓存）
5. 最后看 `service/graph_model.go`（CIM → 图模型构建，最复杂）
