# 拓扑分析服务 (das-graph-server)

<cite>
**本文引用的文件**   
- [cmd/das-graph-server/main.go](file://cmd/das-graph-server/main.go)
- [internal/das-graph-server/app.go](file://internal/das-graph-server/app.go)
- [internal/das-graph-server/server.go](file://internal/das-graph-server/server.go)
- [internal/das-graph-server/router.go](file://internal/das-graph-server/router.go)
- [internal/das-graph-server/service/topo_analysis_service.go](file://internal/das-graph-server/service/topo_analysis_service.go)
- [internal/das-graph-server/model/graph.go](file://internal/das-graph-server/model/graph.go)
- [internal/das-graph-server/service/topo_graph_draw.go](file://internal/das-graph-server/service/topo_graph_draw.go)
- [internal/das-graph-server/service/topo_graph.go](file://internal/das-graph-server/service/topo_graph.go)
- [internal/das-graph-server/controller/topo_graph.go](file://internal/das-graph-server/controller/topo_graph.go)
- [api-doc/swagger/das-graph-server/docs.go](file://api-doc/swagger/das-graph-server/docs.go)
</cite>

## 目录
1. [简介](#简介)
2. [项目结构](#项目结构)
3. [核心组件](#核心组件)
4. [架构总览](#架构总览)
5. [详细组件分析](#详细组件分析)
6. [依赖关系分析](#依赖关系分析)
7. [性能考虑](#性能考虑)
8. [故障排查指南](#故障排查指南)
9. [结论](#结论)
10. [附录：拓扑查询API文档](#附录拓扑查询api文档)

## 简介
本文件面向“拓扑分析服务（das-graph-server）”，围绕图数据库驱动的电网拓扑建模与分析能力进行系统化说明。内容涵盖：
- 图数据库设计思路与存储结构（节点、边、连接关系）
- 拓扑分析核心算法（连通性分析、路径查找、网络切片等）
- 图形绘制引擎工作原理（SVG生成、图层管理、可视化渲染）
- 拓扑文件管理机制（文件格式规范、版本控制、同步策略）
- 完整的拓扑查询API文档（接口、参数、返回格式）
- 实际案例分析与性能优化建议

## 项目结构
服务采用分层架构，入口程序初始化应用生命周期，注册路由与中间件，加载配置并启动HTTP服务；业务层通过服务编排调用图数据库与外部系统；模型层提供图结构与遍历算法；控制器暴露REST接口；Swagger文档自动生成。

```mermaid
graph TB
A["入口 main.go"] --> B["应用初始化 app.go"]
B --> C["服务构建 server.go"]
C --> D["路由与中间件 router.go"]
D --> E["控制器 controller/*"]
E --> F["服务 service/*"]
F --> G["图模型 model/graph.go"]
F --> H["图数据库 client(集成FalkorDB)"]
F --> I["绘图引擎 topo_graph_draw.go"]
F --> J["文件与版本管理 topo_graph.go"]
```

图表来源
- [cmd/das-graph-server/main.go:1-16](file://cmd/das-graph-server/main.go#L1-L16)
- [internal/das-graph-server/app.go:30-101](file://internal/das-graph-server/app.go#L30-L101)
- [internal/das-graph-server/server.go:32-105](file://internal/das-graph-server/server.go#L32-L105)
- [internal/das-graph-server/router.go:22-32](file://internal/das-graph-server/router.go#L22-L32)

章节来源
- [cmd/das-graph-server/main.go:1-16](file://cmd/das-graph-server/main.go#L1-L16)
- [internal/das-graph-server/app.go:30-101](file://internal/das-graph-server/app.go#L30-L101)
- [internal/das-graph-server/server.go:32-105](file://internal/das-graph-server/server.go#L32-L105)
- [internal/das-graph-server/router.go:22-32](file://internal/das-graph-server/router.go#L22-L32)

## 核心组件
- 应用与生命周期
  - 应用创建、日志/链路追踪/数据源/图数据库/Redis/MQTT初始化，最终进入HTTP服务运行。
- 路由与中间件
  - 注册Gin路由、统一错误处理、Swagger文档、SkyWalking链路追踪、请求ID注入等。
- 拓扑分析服务
  - 实现电气岛着色、供电路径追溯、馈线供电范围、开关与母线配对、运行模式判断等图论算法。
- 图模型与算法
  - 提供Graph数据结构、邻接表、最短路径搜索（BFS）、树形结构构建等。
- 图形绘制引擎
  - 解析CIM/USF/SVG，组装绘图参数，调用云图服务批量成图，回写SVG/USF并更新版本。
- 文件与版本管理
  - 支持CIM/USF/SVG上传、校验、落盘、版本递增、历史清理与关联更新。

章节来源
- [internal/das-graph-server/app.go:30-101](file://internal/das-graph-server/app.go#L30-L101)
- [internal/das-graph-server/router.go:22-32](file://internal/das-graph-server/router.go#L22-L32)
- [internal/das-graph-server/service/topo_analysis_service.go:20-34](file://internal/das-graph-server/service/topo_analysis_service.go#L20-L34)
- [internal/das-graph-server/model/graph.go:13-18](file://internal/das-graph-server/model/graph.go#L13-L18)
- [internal/das-graph-server/service/topo_graph_draw.go:25-124](file://internal/das-graph-server/service/topo_graph_draw.go#L25-L124)
- [internal/das-graph-server/service/topo_graph.go:198-232](file://internal/das-graph-server/service/topo_graph.go#L198-L232)

## 架构总览
服务对外暴露REST API，内部通过服务层组合图数据库查询与内存图计算，结合外部绘图服务完成SVG输出，并通过文件库持久化版本化结果。

```mermaid
sequenceDiagram
participant Client as "客户端"
participant Router as "路由/中间件"
participant Ctrl as "控制器"
participant Svc as "拓扑分析服务"
participant Graph as "图模型(Graph)"
participant DB as "图数据库(FalkorDB)"
participant Draw as "绘图引擎(云图服务)"
participant FS as "文件/版本管理"
Client->>Router : HTTP请求
Router->>Ctrl : 分发到控制器
Ctrl->>Svc : 调用分析/绘图方法
Svc->>DB : 执行Cypher查询/获取子图
Svc->>Graph : 构建内存图并执行算法
alt 需要出图
Svc->>Draw : 提交CIM/USF/SVG及量测配置
Draw-->>Svc : 返回SVG/USF
Svc->>FS : 落盘并更新版本
end
Svc-->>Ctrl : 返回结果DTO
Ctrl-->>Client : JSON响应
```

图表来源
- [internal/das-graph-server/router.go:22-32](file://internal/das-graph-server/router.go#L22-L32)
- [internal/das-graph-server/controller/topo_graph.go:442-471](file://internal/das-graph-server/controller/topo_graph.go#L442-L471)
- [internal/das-graph-server/service/topo_analysis_service.go:111-119](file://internal/das-graph-server/service/topo_analysis_service.go#L111-L119)
- [internal/das-graph-server/service/topo_graph_draw.go:25-124](file://internal/das-graph-server/service/topo_graph_draw.go#L25-L124)
- [internal/das-graph-server/service/topo_graph.go:766-803](file://internal/das-graph-server/service/topo_graph.go#L766-L803)

## 详细组件分析

### 图数据库设计与存储结构
- 设计目标
  - 以设备为节点、以ConnectivityNode为连接枢纽，表达一次设备与二次设备的拓扑关系，支撑快速连通性与路径查询。
- 关键标签与关系
  - 节点标签：Switch(Breaker)、BusbarSection、ACLineSegment、Feeder、Substation、PSRType、EquipmentContainer、FILE、GRAPH_NODE等
  - 关系：Connect（设备间连接）、FILE_TO（文件到节点映射）
- 典型查询
  - 查询某文件下的指定类型节点
  - 查询出线开关与其连接的母线段
  - 查询某馈线的出线开关
- 存储要点
  - 使用REAL_TIME_GRAPH作为运行时图空间
  - 节点属性包含mRID、PSRType、EquipmentContainer、open/closed状态等

章节来源
- [internal/das-graph-server/service/topo_analysis_service.go:42-94](file://internal/das-graph-server/service/topo_analysis_service.go#L42-L94)
- [internal/das-graph-server/service/topo_analysis_service.go:369-399](file://internal/das-graph-server/service/topo_analysis_service.go#L369-L399)
- [internal/das-graph-server/service/topo_analysis_service.go:657-689](file://internal/das-graph-server/service/topo_analysis_service.go#L657-L689)

### 拓扑分析核心算法
- 电气岛着色（连通分量）
  - 基于邻接表过滤断开开关的边，仅当两端均为闭合时保留边；从Breaker开始BFS划分连通分量，并对接地刀闸与电源点进行属性标注。
- 供电路径追溯（最短路径）
  - 在内存图上以BFS寻找从目标节点到电源点的最短路径，要求路径上开关节点闭合；对ConnectivityNode补充相邻母线与出线节点，形成完整供电路径。
- 馈线供电范围（网络切片）
  - 定位馈线出线开关后，从该开关出发BFS遍历，遇到断开开关停止，同时补入站内母线节点，得到该馈线当前可供电范围。
- 运行模式判断
  - 识别电源点，沿路径至变压器边界，提取路径上的开关序列并按BFS顺序排序，用于运行方式展示。

```mermaid
flowchart TD
Start(["开始"]) --> LoadGraph["加载图结构(邻接表+节点)"]
LoadGraph --> BuildValidEdges["按开关状态构建有效边<br/>仅当两端闭合才连通"]
BuildValidEdges --> BFSStart{"是否从Breaker开始?"}
BFSStart --> |是| BFSFromBreaker["从Breaker集合BFS遍历"]
BFSStart --> |否| BFSCoverAll["全图BFS补全未访问节点"]
BFSFromBreaker --> PostProcess["后处理：断开开关标记为-1"]
BFSCoverAll --> PostProcess
PostProcess --> Group["按岛号分组输出"]
Group --> End(["结束"])
```

图表来源
- [internal/das-graph-server/service/topo_analysis_service.go:121-199](file://internal/das-graph-server/service/topo_analysis_service.go#L121-L199)
- [internal/das-graph-server/service/topo_analysis_service.go:201-229](file://internal/das-graph-server/service/topo_analysis_service.go#L201-L229)
- [internal/das-graph-server/service/topo_analysis_service.go:231-320](file://internal/das-graph-server/service/topo_analysis_service.go#L231-L320)

```mermaid
flowchart TD
S(["开始"]) --> FindPath["BFS最短路径(起点->电源点)<br/>排除断开开关"]
FindPath --> PathFound{"是否找到路径?"}
PathFound --> |否| ReturnNone["返回空/不带电提示"]
PathFound --> |是| ExpandCN["遍历路径中的ConnectivityNode<br/>补充相邻母线/出线节点"]
ExpandCN --> ToDTO["转换为DTO列表"]
ToDTO --> E(["结束"])
```

图表来源
- [internal/das-graph-server/service/topo_analysis_service.go:401-472](file://internal/das-graph-server/service/topo_analysis_service.go#L401-L472)

```mermaid
flowchart TD
A(["开始"]) --> ResolveFeeder["根据设备ID解析所属馈线"]
ResolveFeeder --> GetOutSwitch["查询馈线出线开关"]
GetOutSwitch --> CheckClosed{"出线开关是否闭合?"}
CheckClosed --> |否| ReturnEmpty["返回空集"]
CheckClosed --> |是| BFSRange["从出线开关BFS遍历<br/>遇断开开关停止"]
BFSRange --> AddBusbar["补入站内母线节点"]
AddBusbar --> ToDTO["转换为DTO列表"]
ToDTO --> Z(["结束"])
```

图表来源
- [internal/das-graph-server/service/topo_analysis_service.go:528-610](file://internal/das-graph-server/service/topo_analysis_service.go#L528-L610)

章节来源
- [internal/das-graph-server/service/topo_analysis_service.go:111-320](file://internal/das-graph-server/service/topo_analysis_service.go#L111-L320)
- [internal/das-graph-server/service/topo_analysis_service.go:401-472](file://internal/das-graph-server/service/topo_analysis_service.go#L401-L472)
- [internal/das-graph-server/service/topo_analysis_service.go:528-610](file://internal/das-graph-server/service/topo_analysis_service.go#L528-L610)

### 图形绘制引擎工作原理
- 输入
  - CIM/XML模型文件、可选SVG底图、USF（用户/设备信息），以及量测配置（遥信/遥测/计算/静态）。
- 处理流程
  - 解析CIM，提取id与属性映射；按drawType选择算法类型（如COMPRESS_TREE、FEEDER_LOWVOLTAGEAREAS等）；构造MeasurementConfigs；压缩编码后提交批量绘图请求。
- 输出
  - 返回SVG与USF，解码解压后落盘，更新文件记录与版本号，触发模型重建。
- 特殊逻辑
  - 馈线图针对出线开关添加空量测配置项；低压台区图聚合用户信息与新能源设备配置。

```mermaid
sequenceDiagram
participant U as "上传方"
participant C as "控制器"
participant S as "绘图服务"
participant Y as "云图服务"
participant F as "文件/版本管理"
U->>C : 上传CIM/USF/SVG
C->>S : 构建绘图参数(算法/量测/模型文件)
S->>Y : 批量提交绘图请求
Y-->>S : 返回SVG/USF(Base64+Gzip)
S->>F : 解码解压、落盘、写入版本
F-->>C : 返回成功
C-->>U : 响应成功
```

图表来源
- [internal/das-graph-server/service/topo_graph_draw.go:25-124](file://internal/das-graph-server/service/topo_graph_draw.go#L25-L124)
- [internal/das-graph-server/service/topo_graph_draw.go:508-594](file://internal/das-graph-server/service/topo_graph_draw.go#L508-L594)
- [internal/das-graph-server/service/topo_graph.go:766-803](file://internal/das-graph-server/service/topo_graph.go#L766-L803)

章节来源
- [internal/das-graph-server/service/topo_graph_draw.go:25-124](file://internal/das-graph-server/service/topo_graph_draw.go#L25-L124)
- [internal/das-graph-server/service/topo_graph_draw.go:508-594](file://internal/das-graph-server/service/topo_graph_draw.go#L508-L594)
- [internal/das-graph-server/service/topo_graph.go:766-803](file://internal/das-graph-server/service/topo_graph.go#L766-L803)

### 拓扑文件管理机制
- 文件格式规范
  - 支持CIM(XML)、USF、SVG三类文件；命名需成对出现（同一graphName对应CIM与USF/SVG）。
- 版本控制
  - 每次变更递增版本号；保存历史版本；删除旧版本非CIM文件；更新当前版本指向最新文件。
- 同步策略
  - 文件入库后触发模型生成与图数据库重建；必要时联动配置服务更新图ID与MRID绑定。

```mermaid
flowchart TD
P(["接收文件"]) --> Parse["解析文件名/后缀/成对校验"]
Parse --> Store["本地落盘并记录元数据"]
Store --> Version["计算最新版本号"]
Version --> Save["事务写入文件记录"]
Save --> GenModel["触发模型生成/图重建"]
GenModel --> SyncCfg["同步配置服务(图ID-MRID绑定)"]
SyncCfg --> Done(["完成"])
```

图表来源
- [internal/das-graph-server/service/topo_graph.go:198-232](file://internal/das-graph-server/service/topo_graph.go#L198-L232)
- [internal/das-graph-server/service/topo_graph.go:290-327](file://internal/das-graph-server/service/topo_graph.go#L290-L327)
- [internal/das-graph-server/service/topo_graph.go:766-803](file://internal/das-graph-server/service/topo_graph.go#L766-L803)
- [internal/das-graph-server/service/topo_graph.go:989-1018](file://internal/das-graph-server/service/topo_graph.go#L989-L1018)

章节来源
- [internal/das-graph-server/service/topo_graph.go:198-232](file://internal/das-graph-server/service/topo_graph.go#L198-L232)
- [internal/das-graph-server/service/topo_graph.go:290-327](file://internal/das-graph-server/service/topo_graph.go#L290-L327)
- [internal/das-graph-server/service/topo_graph.go:766-803](file://internal/das-graph-server/service/topo_graph.go#L766-L803)
- [internal/das-graph-server/service/topo_graph.go:989-1018](file://internal/das-graph-server/service/topo_graph.go#L989-L1018)

### 类与关系图（代码级）
```mermaid
classDiagram
class TopoAnalysisService {
+IslandColor(ctx, graphId) []*IslandDTO
+PowerTrace(ctx, id, graphId) []*NodeDTO
+GetFeederSupplyRangeColorByDeviceId(ctx, deviceId) []*NodeDTO
+QueryOutputSwitchByFeeder(ctx, feederId) *NodeDTO
+QueryFeederByOutputSwitchId(ctx, outputSwitchId) *FeederDTO
+GetRunMode(ctx, graphId) *RunModeDTO
}
class Graph {
+GraphID string
+GraphNodes map[string]*GraphNode
+AdjacencyList map[string]map[string]struct{}
+FindShortestPaths(start, exclusion, termination, maxDepth, maxNum) [][]*GraphNode
+FindShortestPath(start, exclusion, termination, maxDepth) *[]*GraphNode
+ToGraphTree(cond) []*GraphTreeNode
}
class TopoGraphService {
+ChangeVersionAndGenModel(...)
+UploadFiles(...)
+UpdateSvgAndUsf(...)
}
TopoAnalysisService --> Graph : "使用内存图算法"
TopoGraphService --> TopoAnalysisService : "协作完成模型生成"
```

图表来源
- [internal/das-graph-server/service/topo_analysis_service.go:20-34](file://internal/das-graph-server/service/topo_analysis_service.go#L20-L34)
- [internal/das-graph-server/model/graph.go:13-18](file://internal/das-graph-server/model/graph.go#L13-L18)
- [internal/das-graph-server/model/graph.go:67-137](file://internal/das-graph-server/model/graph.go#L67-L137)
- [internal/das-graph-server/service/topo_graph.go:198-232](file://internal/das-graph-server/service/topo_graph.go#L198-L232)

## 依赖关系分析
- 外部依赖
  - 图数据库：FalkorDB（Go SDK v2）
  - 绘图服务：云图服务（HTTP）
  - 配置/设备服务：yfkclient（HTTP）
  - 消息与缓存：MQTT、Redis（可选）
- 内部耦合
  - 控制器依赖服务层；服务层依赖图模型与图数据库；绘图服务与文件版本管理紧密协作。

```mermaid
graph LR
Ctrl["控制器"] --> SvcA["拓扑分析服务"]
Ctrl --> SvcB["绘图服务"]
Ctrl --> SvcC["文件/版本管理"]
SvcA --> Model["图模型(Graph)"]
SvcA --> DB["图数据库(FalkorDB)"]
SvcB --> Cloud["云图服务(HTTP)"]
SvcC --> Repo["文件仓库(本地/对象存储)"]
```

图表来源
- [internal/das-graph-server/service/topo_analysis_service.go:17-18](file://internal/das-graph-server/service/topo_analysis_service.go#L17-L18)
- [internal/das-graph-server/service/topo_graph_draw.go:7-9](file://internal/das-graph-server/service/topo_graph_draw.go#L7-L9)
- [internal/das-graph-server/service/topo_graph.go:766-803](file://internal/das-graph-server/service/topo_graph.go#L766-L803)

章节来源
- [internal/das-graph-server/service/topo_analysis_service.go:17-18](file://internal/das-graph-server/service/topo_analysis_service.go#L17-L18)
- [internal/das-graph-server/service/topo_graph_draw.go:7-9](file://internal/das-graph-server/service/topo_graph_draw.go#L7-L9)
- [internal/das-graph-server/service/topo_graph.go:766-803](file://internal/das-graph-server/service/topo_graph.go#L766-L803)

## 性能考虑
- 图查询与内存计算
  - 优先使用Cypher在图数据库中筛选子图，减少数据传输；内存图算法限制最大深度与返回数量，避免无限扩展。
- 并发与队列
  - 模型生成存在队列与运行计数统计，建议合理设置并发度与超时时间。
- 文件与IO
  - 大文件压缩/编码/解压开销较大，建议异步处理与分片上传；落盘路径与磁盘容量监控。
- 缓存与索引
  - 对频繁查询的PSRType、EquipmentContainer等字典建立缓存；图数据库侧确保常用属性有索引。
- 资源隔离
  - 将分析任务与绘图任务分离，避免相互阻塞；对长耗时操作增加超时与熔断。

[本节为通用指导，不直接分析具体文件]

## 故障排查指南
- 常见错误
  - 设备不存在或无上级馈线单元：检查设备ID与属性字段是否正确。
  - 馈线无出线开关：确认馈线与开关的容器关系与PSRType匹配。
  - 不带电：检查路径上是否存在断开的开关或电源点缺失。
- 日志与链路
  - 启用SkyWalking与HTTP Span包装，定位慢请求与异常分支。
- 文件问题
  - 成对校验失败、重复覆盖、版本不一致：核对文件名与后缀，确认事务写入与版本递增逻辑。

章节来源
- [internal/das-graph-server/service/topo_analysis_service.go:502-527](file://internal/das-graph-server/service/topo_analysis_service.go#L502-L527)
- [internal/das-graph-server/service/topo_analysis_service.go:657-689](file://internal/das-graph-server/service/topo_analysis_service.go#L657-L689)
- [internal/das-graph-server/service/topo_analysis_service.go:401-423](file://internal/das-graph-server/service/topo_analysis_service.go#L401-L423)
- [internal/das-graph-server/router.go:34-42](file://internal/das-graph-server/router.go#L34-L42)

## 结论
拓扑分析服务以图数据库为核心，结合内存图算法与外部绘图服务，实现了高效的电网拓扑建模与分析能力。通过严格的文件版本管理与清晰的API契约，服务具备良好的可扩展性与可维护性。建议在大规模场景下进一步优化查询与并发策略，完善监控与告警体系。

[本节为总结，不直接分析具体文件]

## 附录：拓扑查询API文档
以下列出主要分析接口及其用途与返回类型（具体字段定义参见Swagger文档）。

- 电气岛着色
  - 方法：IslandColor(graphId)
  - 返回：岛屿节点列表（含岛号、带电/接地状态）
- 供电路径追溯
  - 方法：PowerTrace(id, graphId)
  - 返回：从设备到电源点的最短路径节点集合
- 馈线供电范围
  - 方法：GetFeederSupplyRangeColorByDeviceId(deviceId)
  - 返回：由出线开关可达的设备集合
- 查询出线开关（按馈线）
  - 方法：QueryOutputSwitchByFeeder(feederId)
  - 返回：出线开关节点DTO
- 查询馈线（按出线开关）
  - 方法：QueryFeederByOutputSwitchId(outputSwitchId)
  - 返回：馈线DTO（含主馈线图ID等）
- 运行模式
  - 方法：GetRunMode(graphId)
  - 返回：运行模式DTO（含开关序列与状态）
- 其他辅助
  - PSRType映射、设备容器映射、按标签查询节点、变电站列表等

章节来源
- [internal/das-graph-server/service/topo_analysis_service.go:20-34](file://internal/das-graph-server/service/topo_analysis_service.go#L20-L34)
- [internal/das-graph-server/service/topo_analysis_service.go:111-119](file://internal/das-graph-server/service/topo_analysis_service.go#L111-L119)
- [internal/das-graph-server/service/topo_analysis_service.go:401-472](file://internal/das-graph-server/service/topo_analysis_service.go#L401-L472)
- [internal/das-graph-server/service/topo_analysis_service.go:528-610](file://internal/das-graph-server/service/topo_analysis_service.go#L528-L610)
- [internal/das-graph-server/service/topo_analysis_service.go:657-735](file://internal/das-graph-server/service/topo_analysis_service.go#L657-L735)
- [internal/das-graph-server/service/topo_analysis_service.go:737-800](file://internal/das-graph-server/service/topo_analysis_service.go#L737-L800)
- [api-doc/swagger/das-graph-server/docs.go](file://api-doc/swagger/das-graph-server/docs.go)