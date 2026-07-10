# API接口参考

<cite>
**本文引用的文件**   
- [router.go](file://internal/das-graph-server/router.go)
- [topo_analysis_controller.go](file://internal/das-graph-server/controller/topo_analysis_controller.go)
- [topo_graph.go](file://internal/das-graph-server/controller/topo_graph.go)
- [topo.go](file://internal/das-graph-server/api/topo.go)
- [topo_graph.go](file://internal/das-graph-server/api/topo_graph.go)
- [topo_analysis_service.go](file://internal/das-graph-server/service/topo_analysis_service.go)
- [topo_graph.go](file://internal/das-graph-server/service/topo_graph.go)
- [docs.go](file://api-doc/swagger/das-graph-server/docs.go)
</cite>

## 目录
1. [简介](#简介)
2. [项目结构](#项目结构)
3. [核心组件](#核心组件)
4. [架构总览](#架构总览)
5. [详细组件分析](#详细组件分析)
6. [依赖分析](#依赖分析)
7. [性能考虑](#性能考虑)
8. [故障排查指南](#故障排查指南)
9. [结论](#结论)
10. [附录](#附录)

## 简介
本参考文档面向拓扑分析服务（das-graph-server）的RESTful API，覆盖以下能力：
- 拓扑查询接口：节点信息获取、连接关系查询、路径分析与着色结果返回
- 拓扑操作接口：拓扑创建、修改、删除与版本管理
- 图形渲染接口：SVG生成、图层控制与样式配置相关参数说明
- 消息订阅接口：实时拓扑变更通知与事件处理机制
- 请求/响应示例：成功与错误响应格式说明
- 最佳实践：错误处理、重试机制与性能优化建议

## 项目结构
拓扑分析服务采用分层架构：路由层负责HTTP端点注册与中间件；控制器层解析请求并调用服务；服务层实现业务逻辑并与图数据库、外部系统交互。Swagger文档由swaggo自动生成，便于在线查阅与调试。

```mermaid
graph TB
Client["客户端"] --> Router["路由与中间件<br/>router.go"]
Router --> CtrlA["拓扑分析控制器<br/>topo_analysis_controller.go"]
Router --> CtrlB["拓扑图管理控制器<br/>topo_graph.go"]
CtrlA --> SvcA["拓扑分析服务<br/>topo_analysis_service.go"]
CtrlB --> SvcB["拓扑图服务<br/>topo_graph.go"]
SvcA --> GraphDB["图数据库(FalkorDB)"]
SvcB --> Repo["持久化仓储(文件/元数据)"]
SvcB --> Ext["云图/台账等外部服务"]
Router --> Swagger["Swagger文档<br/>/swagger/*any"]
```

**图示来源** 
- [router.go:22-32](file://internal/das-graph-server/router.go#L22-L32)
- [topo_analysis_controller.go:12-36](file://internal/das-graph-server/controller/topo_analysis_controller.go#L12-L36)
- [topo_graph.go:24-54](file://internal/das-graph-server/controller/topo_graph.go#L24-L54)
- [topo_analysis_service.go:20-34](file://internal/das-graph-server/service/topo_analysis_service.go#L20-L34)
- [topo_graph.go:37-63](file://internal/das-graph-server/service/topo_graph.go#L37-L63)

**章节来源**
- [router.go:22-32](file://internal/das-graph-server/router.go#L22-L32)

## 核心组件
- 路由与中间件
  - 统一安装链路追踪、Span包装与TokenId设置
  - 提供Swagger在线文档访问入口
- 控制器
  - 拓扑分析控制器：暴露着色、电源追溯、设备容器映射、PSR类型映射、节点查询、馈线/开关关系等接口
  - 拓扑图管理控制器：提供分页查询、批量导入、CIM/USF/SVG上传、模型生成、版本切换、清理、内联SVG展示、批量下载等接口
- 服务
  - 拓扑分析服务：基于图数据库进行连通性分析、最短路径搜索、电气岛划分、供电范围计算等
  - 拓扑图服务：文件生命周期管理、版本控制、异步模型生成队列、与外部系统交互（云图、台账）
- 数据模型
  - 统一的DTO/VO定义，如IslandDTO、NodeDTO、TopoGraphVO、BatchUploadResultVO等

**章节来源**
- [topo_analysis_controller.go:12-36](file://internal/das-graph-server/controller/topo_analysis_controller.go#L12-L36)
- [topo_graph.go:24-54](file://internal/das-graph-server/controller/topo_graph.go#L24-L54)
- [topo_analysis_service.go:20-34](file://internal/das-graph-server/service/topo_analysis_service.go#L20-L34)
- [topo_graph.go:37-63](file://internal/das-graph-server/service/topo_graph.go#L37-L63)
- [topo.go:1-139](file://internal/das-graph-server/api/topo.go#L1-L139)
- [topo_graph.go:1-279](file://internal/das-graph-server/api/topo_graph.go#L1-L279)

## 架构总览
下图展示了从HTTP请求到服务处理的典型调用链，以及关键的数据流向。

```mermaid
sequenceDiagram
participant C as "客户端"
participant R as "路由层<br/>router.go"
participant A as "拓扑分析控制器<br/>topo_analysis_controller.go"
participant B as "拓扑图管理控制器<br/>topo_graph.go"
participant SA as "拓扑分析服务<br/>topo_analysis_service.go"
participant SB as "拓扑图服务<br/>topo_graph.go"
participant DB as "图数据库"
participant FS as "文件系统/对象存储"
C->>R : HTTP请求
R->>A : GET /color/islandColor?fileName=...
A->>SA : IslandColor(ctx, graphId)
SA->>DB : 查询图结构与节点
DB-->>SA : 节点/邻接表
SA-->>A : 岛屿列表(IslandDTO[])
A-->>C : DasResponse{data}
C->>R : POST /topoGraph/batchImport (multipart/form-data)
R->>B : batchImport(req)
B->>SB : BatchImport(ctx, req)
SB->>FS : 写入USF/SVG/CIM文件
SB->>DB : 保存图与文件元数据
SB-->>B : 处理提示(tips[])
B-->>C : DasResponse{data=tips[]}
```

**图示来源** 
- [router.go:22-32](file://internal/das-graph-server/router.go#L22-L32)
- [topo_analysis_controller.go:51-59](file://internal/das-graph-server/controller/topo_analysis_controller.go#L51-L59)
- [topo_analysis_service.go:111-119](file://internal/das-graph-server/service/topo_analysis_service.go#L111-L119)
- [topo_graph.go:152-169](file://internal/das-graph-server/controller/topo_graph.go#L152-L169)
- [topo_graph.go:255-415](file://internal/das-graph-server/service/topo_graph.go#L255-L415)

## 详细组件分析

### 拓扑分析服务API
- 基础信息
  - 标签：拓扑分析服务
  - 内容类型：application/json
  - 通用响应：response.DasResponse
- 端点清单
  - GET /color/islandColor
    - 描述：对电网模型进行电气岛着色分析
    - 参数：fileName(string, query, 必填)
    - 响应：data=[]IslandDTO
  - GET /color/powerTrace
    - 描述：对指定设备进行电源点追溯分析
    - 参数：id(string, query, 必填), graphId(string, query, 必填)
    - 响应：data=[]NodeDTO
  - GET /color/getSubstationList
    - 描述：根据图形文件名获取变电站列表
    - 参数：fileName(string, query, 必填)
    - 响应：data=[]NodeDTO
  - GET /color/getFeederSupplyRangeColorByDeviceId
    - 描述：根据设备ID获取馈线供电范围的颜色信息
    - 参数：deviceId(string, query, 必填)
    - 响应：data=[]NodeDTO
  - GET /color/getPowerSupplyRangeColor
    - 描述：根据图形文件名和变电站ID获取电源供电范围的颜色信息
    - 参数：fileName(string, query, 必填), substationId(string, query, 必填)
    - 响应：data=[]NodeDTO
  - GET /graph/getBaseVoltageMap
    - 描述：获取系统中基准电压的映射关系
    - 参数：无
    - 响应：data=map[string]interface{}
  - GET /graph/getPSRTypeMap
    - 描述：获取PSR类型的映射关系
    - 参数：无
    - 响应：data=map[string]PSRTypeDTO
  - GET /graph/getEquipmentContainerMap
    - 描述：获取设备容器的映射关系
    - 参数：无
    - 响应：data=map[string]map[string]string
  - GET /graph/queryNode
    - 描述：根据图形ID和标签查询节点信息
    - 参数：graphId(string, query, 必填), label(string, query, 必填)
    - 响应：data=[]map[string]string
  - GET /fault/queryOutputSwitchByFeederId
    - 描述：根据馈线ID查询其对应的出线开关信息
    - 参数：feederId(string, query, 必填)
    - 响应：data=[]NodeDTO
  - GET /fault/queryFeederByOutputSwitchId
    - 描述：根据出线开关ID查询其对应的馈线信息
    - 参数：outputSwitchId(string, query, 必填)
    - 响应：data=[]FeederDTO
  - GET /gda/getRunMode
    - 描述：获取运行方式
    - 参数：graphId(string, query, 必填)
    - 响应：data=RunModeDTO
  - GET /topo/queryAllOutputSwitchList
    - 描述：查询所有出线开关列表
    - 参数：无
    - 响应：data=[]interface{}

- 关键数据结构
  - IslandDTO：包含id、mrid、type、name、islandNo、baseVoltage、electricEnum
  - NodeDTO：包含id、mRID、type、name、graphId
  - FeederDTO：继承NodeDTO，含mainFeederGraphId
  - RunModeDTO：包含xlgd、dlyx、kgs等字段

- 调用序列示例（电源点追溯）
```mermaid
sequenceDiagram
participant C as "客户端"
participant A as "拓扑分析控制器"
participant SA as "拓扑分析服务"
participant DB as "图数据库"
C->>A : GET /color/powerTrace?id=xxx&graphId=yyy
A->>SA : PowerTrace(ctx, id, graphId)
SA->>DB : 查询图结构与节点
DB-->>SA : 图与邻接表
SA-->>A : []NodeDTO(追溯路径)
A-->>C : DasResponse{data}
```

**图示来源** 
- [topo_analysis_controller.go:158-173](file://internal/das-graph-server/controller/topo_analysis_controller.go#L158-L173)
- [topo_analysis_service.go:401-472](file://internal/das-graph-server/service/topo_analysis_service.go#L401-L472)

**章节来源**
- [topo_analysis_controller.go:12-36](file://internal/das-graph-server/controller/topo_analysis_controller.go#L12-L36)
- [topo_analysis_controller.go:51-59](file://internal/das-graph-server/controller/topo_analysis_controller.go#L51-L59)
- [topo_analysis_controller.go:69-89](file://internal/das-graph-server/controller/topo_analysis_controller.go#L69-L89)
- [topo_analysis_controller.go:99-106](file://internal/das-graph-server/controller/topo_analysis_controller.go#L99-L106)
- [topo_analysis_controller.go:116-123](file://internal/das-graph-server/controller/topo_analysis_controller.go#L116-L123)
- [topo_analysis_controller.go:135-146](file://internal/das-graph-server/controller/topo_analysis_controller.go#L135-L146)
- [topo_analysis_controller.go:184-196](file://internal/das-graph-server/controller/topo_analysis_controller.go#L184-L196)
- [topo_analysis_controller.go:207-214](file://internal/das-graph-server/controller/topo_analysis_controller.go#L207-L214)
- [topo_analysis_controller.go:226-235](file://internal/das-graph-server/controller/topo_analysis_controller.go#L226-L235)
- [topo_analysis_controller.go:246-253](file://internal/das-graph-server/controller/topo_analysis_controller.go#L246-L253)
- [topo_analysis_controller.go:264-271](file://internal/das-graph-server/controller/topo_analysis_controller.go#L264-L271)
- [topo_analysis_controller.go:272-279](file://internal/das-graph-server/controller/topo_analysis_controller.go#L272-L279)
- [topo_analysis_controller.go:299-306](file://internal/das-graph-server/controller/topo_analysis_controller.go#L299-L306)
- [topo_analysis_service.go:111-119](file://internal/das-graph-server/service/topo_analysis_service.go#L111-L119)
- [topo_analysis_service.go:322-344](file://internal/das-graph-server/service/topo_analysis_service.go#L322-L344)
- [topo_analysis_service.go:346-367](file://internal/das-graph-server/service/topo_analysis_service.go#L346-L367)
- [topo_analysis_service.go:369-399](file://internal/das-graph-server/service/topo_analysis_service.go#L369-L399)
- [topo_analysis_service.go:474-499](file://internal/das-graph-server/service/topo_analysis_service.go#L474-L499)
- [topo_analysis_service.go:528-610](file://internal/das-graph-server/service/topo_analysis_service.go#L528-L610)
- [topo_analysis_service.go:612-656](file://internal/das-graph-server/service/topo_analysis_service.go#L612-L656)
- [topo_analysis_service.go:657-689](file://internal/das-graph-server/service/topo_analysis_service.go#L657-L689)
- [topo_analysis_service.go:691-735](file://internal/das-graph-server/service/topo_analysis_service.go#L691-L735)
- [topo_analysis_service.go:737-800](file://internal/das-graph-server/service/topo_analysis_service.go#L737-L800)
- [topo.go:1-139](file://internal/das-graph-server/api/topo.go#L1-L139)
- [docs.go:378-430](file://api-doc/swagger/das-graph-server/docs.go#L378-L430)
- [docs.go:431-490](file://api-doc/swagger/das-graph-server/docs.go#L431-L490)
- [docs.go:544-596](file://api-doc/swagger/das-graph-server/docs.go#L544-L596)

### 拓扑图管理API
- 基础信息
  - 分组前缀：/topoGraph
  - 内容类型：application/json 或 multipart/form-data（文件上传）
  - 通用响应：core.Response 或 response.DasResponse（视接口而定）
- 端点清单
  - POST /topoGraph/graphPageQuery
    - 描述：拓扑图分页查询
    - 请求体：TopoGraphReq（graphName、directoryId、graphStatus、pageIndex、pageSize）
    - 响应：data=[]TopoGraphVO，meta分页信息
  - POST /topoGraph/delGraph
    - 描述：删除图形信息
    - 请求体：TopoGraphVO
    - 响应：bool
  - POST /topoGraph/delGraphs
    - 描述：批量删除图形信息
    - 请求体：[]string（图ID列表）
    - 响应：bool
  - POST /topoGraph/batchImport
    - 描述：批量导入拓扑图文件（支持USF/SVG/CIM）
    - 表单：files[], directoryId(int64), drawType(string), toPreHandleSvg(bool), updateBy(string), isGetCim(bool), isGetSvg(bool)
    - 响应：[]string（处理提示）
  - POST /topoGraph/batchUploadCIMFile
    - 描述：批量上传CIM文件
    - 表单：files[], subregionId(string), directoryId(int64), drawType(string), updateBy(string), genUserGraphFlag(bool), algorithmType(string), userGraphDirectoryId(int64)
    - 响应：BatchUploadResultVO
  - POST /topoGraph/updateModelWithoutCIMFile
    - 描述：不更新CIM文件的情况下更新模型
    - 请求体：BatchUploadCIMFileReq
    - 响应：bool
  - POST /topoGraph/batchRegenerate
    - 描述：批量重新生成模型
    - 请求体：{graphIds:[]string, subRegionId:string}
    - 响应：{"description":"任务正在处理中..."}
  - POST /topoGraph/changeVersion
    - 描述：切换图形版本
    - 请求体：{graphId:int64, version:int, subRegionId:string}
    - 响应：bool
  - POST /topoGraph/updateCIMFile
    - 描述：更新CIM文件
    - 表单：file(file), subregionId(string), graphId(int64), updateBy(string)
    - 响应：bool
  - GET /topoGraph/genModel
    - 描述：生成模型
    - 查询：graphId(int64), subRegionId(string), generateLedgerFlag(bool)
    - 响应：bool
  - POST /topoGraph/genModels
    - 描述：批量生成模型
    - 请求体：{graphIds:[]string, generateLedgerFlag=bool, subRegionId:string}
    - 响应：bool
  - GET /topoGraph/getModelGenQueueSize
    - 描述：获取生成模型队列大小
    - 响应：int
  - GET /topoGraph/cleanGraph
    - 描述：清理图模型
    - 查询：graphId(string)
    - 响应：bool
  - GET /topoGraph/uploadAndChangeVersion
    - 描述：上传并切换版本（重新绑定模拟量后上传USF和SVG）
    - 查询：graphId(int64), subregionId(string), updateBy(string)
    - 响应：bool
  - GET /topoGraph/inlineGraphSvg
    - 描述：内联显示图形SVG
    - 查询：graphId(int64)
    - 响应：image/svg+xml
  - GET /topoGraph/getGraphList
    - 描述：获取图列表
    - 查询：drawType(string)
    - 响应：[]TopoGraphVO
  - GET /topoGraph/getGraphInfoByGraphId
    - 描述：按图ID获取图信息
    - 查询：graphId(string)
    - 响应：TopoGraphVO
  - POST /topoGraph/bindUsfFileToLedger
    - 描述：绑定USF文件到台账
    - 表单：file(file), mrid(string), type(string), drawType(string), updateBy(string), isGetCim(bool), isGetSvg(bool)
    - 响应：bool
  - POST /topoGraph/generateDedicatedAreaDiagram
    - 描述：生成专变台区图
    - 请求体：GenerateDedicatedAreaDiagramReq
    - 响应：bool
  - POST /topoGraph/generateFeederBalanceDiagram
    - 描述：生成馈线平衡图
    - 请求体：GenerateFeederBalanceDiagramReq
    - 响应：bool

- 关键数据结构
  - TopoGraphReq：分页查询条件
  - TopoGraphVO：图元数据视图对象
  - BatchImportReq：批量导入表单参数
  - BatchUploadCIMFileReq：批量上传CIM参数
  - BatchUploadResultVO：批量上传结果（successFiles、failureFiles、description）
  - GenerateDedicatedAreaDiagramReq、GenerateFeederBalanceDiagramReq：生成专用图的请求参数

- 调用序列示例（批量导入）
```mermaid
sequenceDiagram
participant C as "客户端"
participant B as "拓扑图管理控制器"
participant SB as "拓扑图服务"
participant FS as "对象存储"
participant DB as "持久化仓储"
C->>B : POST /topoGraph/batchImport (multipart/form-data)
B->>SB : BatchImport(ctx, req)
SB->>FS : 写入USF/SVG/CIM文件
SB->>DB : 保存图与文件元数据
SB-->>B : tips[]
B-->>C : DasResponse{data=tips[]}
```

**图示来源** 
- [topo_graph.go:152-169](file://internal/das-graph-server/controller/topo_graph.go#L152-L169)
- [topo_graph.go:255-415](file://internal/das-graph-server/service/topo_graph.go#L255-L415)

**章节来源**
- [topo_graph.go:24-54](file://internal/das-graph-server/controller/topo_graph.go#L24-L54)
- [topo_graph.go:74-87](file://internal/das-graph-server/controller/topo_graph.go#L74-L87)
- [topo_graph.go:98-111](file://internal/das-graph-server/controller/topo_graph.go#L98-L111)
- [topo_graph.go:122-135](file://internal/das-graph-server/controller/topo_graph.go#L122-L135)
- [topo_graph.go:152-169](file://internal/das-graph-server/controller/topo_graph.go#L152-L169)
- [topo_graph.go:187-199](file://internal/das-graph-server/controller/topo_graph.go#L187-L199)
- [topo_graph.go:210-223](file://internal/das-graph-server/controller/topo_graph.go#L210-L223)
- [topo_graph.go:234-262](file://internal/das-graph-server/controller/topo_graph.go#L234-L262)
- [topo_graph.go:273-286](file://internal/das-graph-server/controller/topo_graph.go#L273-L286)
- [topo_graph.go:311-314](file://internal/das-graph-server/controller/topo_graph.go#L311-L314)
- [topo_graph.go:325-340](file://internal/das-graph-server/controller/topo_graph.go#L325-L340)
- [topo_graph.go:351-368](file://internal/das-graph-server/controller/topo_graph.go#L351-L368)
- [topo_graph.go:381-396](file://internal/das-graph-server/controller/topo_graph.go#L381-L396)
- [topo_graph.go:411-437](file://internal/das-graph-server/controller/topo_graph.go#L411-L437)
- [topo_graph.go:450-471](file://internal/das-graph-server/controller/topo_graph.go#L450-L471)
- [topo_graph.go:482-501](file://internal/das-graph-server/controller/topo_graph.go#L482-L501)
- [topo_graph.go:612-639](file://internal/das-graph-server/controller/topo_graph.go#L612-L639)
- [topo_graph.go:641-649](file://internal/das-graph-server/controller/topo_graph.go#L641-L649)
- [topo_graph.go:652-670](file://internal/das-graph-server/controller/topo_graph.go#L652-L670)
- [topo_graph.go:673-691](file://internal/das-graph-server/controller/topo_graph.go#L673-L691)
- [topo_graph.go:694-707](file://internal/das-graph-server/controller/topo_graph.go#L694-L707)
- [topo_graph.go:709-722](file://internal/das-graph-server/controller/topo_graph.go#L709-L722)
- [topo_graph.go:724-741](file://internal/das-graph-server/controller/topo_graph.go#L724-L741)
- [topo_graph.go:37-63](file://internal/das-graph-server/service/topo_graph.go#L37-L63)
- [topo_graph.go:255-415](file://internal/das-graph-server/service/topo_graph.go#L255-L415)
- [topo_graph.go:461-593](file://internal/das-graph-server/service/topo_graph.go#L461-L593)
- [topo_graph.go:596-669](file://internal/das-graph-server/service/topo_graph.go#L596-L669)
- [topo_graph.go:672-736](file://internal/das-graph-server/service/topo_graph.go#L672-L736)
- [topo_graph.go:738-800](file://internal/das-graph-server/service/topo_graph.go#L738-L800)
- [topo_graph.go:1-279](file://internal/das-graph-server/api/topo_graph.go#L1-L279)

### 图形渲染接口（SVG与样式）
- SVG内联显示
  - GET /topoGraph/inlineGraphSvg
    - 参数：graphId(int64, query, 必填)
    - 响应：image/svg+xml（当前版本的SVG文件内容）
- 图层控制与样式配置
  - 通过查询映射接口获取渲染所需的基础数据：
    - GET /graph/getBaseVoltageMap：返回基准电压映射（名称、rgba、class）
    - GET /graph/getPSRTypeMap：返回PSR类型映射
    - GET /graph/getEquipmentContainerMap：返回设备容器映射
- 颜色与着色
  - GET /color/islandColor：电气岛着色结果
  - GET /color/getFeederSupplyRangeColorByDeviceId：馈线供电范围着色
  - GET /color/getPowerSupplyRangeColor：电源供电范围着色

**章节来源**
- [topo_graph.go:612-639](file://internal/das-graph-server/controller/topo_graph.go#L612-L639)
- [topo_analysis_controller.go:69-89](file://internal/das-graph-server/controller/topo_analysis_controller.go#L69-L89)
- [topo_analysis_controller.go:99-106](file://internal/das-graph-server/controller/topo_analysis_controller.go#L99-L106)
- [topo_analysis_controller.go:116-123](file://internal/das-graph-server/controller/topo_analysis_controller.go#L116-L123)
- [topo_analysis_controller.go:51-59](file://internal/das-graph-server/controller/topo_analysis_controller.go#L51-L59)
- [topo_analysis_controller.go:207-214](file://internal/das-graph-server/controller/topo_analysis_controller.go#L207-L214)
- [topo_analysis_controller.go:226-235](file://internal/das-graph-server/controller/topo_analysis_controller.go#L226-L235)

### 消息订阅接口（实时拓扑变更通知）
- 发布通道
  - 主题：/UIOT/HB/T31/GENMODEL
  - 触发时机：模型生成完成后（包括成功与失败），推送当前图实体状态
- 使用建议
  - 订阅该主题以监听模型生成状态变化
  - 结合changeVersion与genModel接口进行版本管理与模型重建
  - 在客户端侧实现幂等处理与重试策略，避免重复消费

**章节来源**
- [topo_graph.go:619-669](file://internal/das-graph-server/service/topo_graph.go#L619-L669)

### 请求/响应示例
- 成功响应（通用）
  - 拓扑分析接口：response.DasResponse{data: ...}
  - 拓扑图管理接口：core.Response{data: ...}
- 错误响应（通用）
  - 400：请求参数错误或绑定失败
  - 500：内部服务器错误
- 具体示例（参考Swagger）
  - 电气岛着色：GET /color/islandColor → 200 { data: []IslandDTO }
  - 电源点追溯：GET /color/powerTrace → 200 { data: []NodeDTO }
  - 批量导入：POST /topoGraph/batchImport → 200 { data: []string }

**章节来源**
- [docs.go:378-430](file://api-doc/swagger/das-graph-server/docs.go#L378-L430)
- [docs.go:431-490](file://api-doc/swagger/das-graph-server/docs.go#L431-L490)
- [docs.go:544-596](file://api-doc/swagger/das-graph-server/docs.go#L544-L596)

### 最佳实践
- 错误处理
  - 统一检查响应码与data字段，区分业务错误与系统错误
  - 对400类错误优先校验请求参数完整性与类型
- 重试机制
  - 对网络抖动导致的临时错误实施指数退避重试
  - 对模型生成任务可轮询getModelGenQueueSize并结合消息通知确认完成
- 性能优化
  - 批量导入与批量生成时合理拆分批次，避免单次请求过大
  - 利用缓存（如PSR类型映射、设备容器映射）减少重复查询
  - 对SVG内联展示按需加载，避免一次性渲染大图

[本节为通用指导，无需源码引用]

## 依赖分析
- 组件耦合
  - 控制器与服务之间通过接口解耦，便于替换实现与测试
  - 服务层依赖图数据库与外部系统（云图、台账），通过工厂与仓储抽象
- 外部依赖
  - 图数据库：FalkorDB（用于拓扑查询与分析）
  - 对象存储：用于USF/SVG/CIM文件持久化
  - 外部服务：云图（自动成图）、台账（图绑定）
- 循环依赖
  - 未发现直接循环依赖；模块间通过接口与包级依赖组织

```mermaid
graph LR
CtrlA["拓扑分析控制器"] --> SvcA["拓扑分析服务"]
CtrlB["拓扑图管理控制器"] --> SvcB["拓扑图服务"]
SvcA --> GDB["图数据库(FalkorDB)"]
SvcB --> Repo["仓储(文件/元数据)"]
SvcB --> Ext["云图/台账"]
```

**图示来源** 
- [topo_analysis_controller.go:12-36](file://internal/das-graph-server/controller/topo_analysis_controller.go#L12-L36)
- [topo_graph.go:24-54](file://internal/das-graph-server/controller/topo_graph.go#L24-L54)
- [topo_analysis_service.go:20-34](file://internal/das-graph-server/service/topo_analysis_service.go#L20-L34)
- [topo_graph.go:37-63](file://internal/das-graph-server/service/topo_graph.go#L37-L63)

**章节来源**
- [topo_analysis_controller.go:12-36](file://internal/das-graph-server/controller/topo_analysis_controller.go#L12-L36)
- [topo_graph.go:24-54](file://internal/das-graph-server/controller/topo_graph.go#L24-L54)
- [topo_analysis_service.go:20-34](file://internal/das-graph-server/service/topo_analysis_service.go#L20-L34)
- [topo_graph.go:37-63](file://internal/das-graph-server/service/topo_graph.go#L37-L63)

## 性能考虑
- 模型生成队列
  - 单线程串行执行，容量上限1000，避免并发冲突与资源争用
  - 提供队列大小查询接口，便于前端展示与限流
- 图查询优化
  - 使用标签与属性索引（如PSRType、EquipmentContainer）提升匹配效率
  - 对大规模图进行分块遍历与短路判断（遇到断开开关停止传播）
- 文件处理
  - 批量导入时对文件成对校验与去重，减少无效入库
  - 大文件传输建议使用分片与断点续传

**章节来源**
- [topo_graph.go:69-128](file://internal/das-graph-server/service/topo_graph.go#L69-L128)
- [topo_graph.go:416-418](file://internal/das-graph-server/service/topo_graph.go#L416-L418)
- [topo_analysis_service.go:123-199](file://internal/das-graph-server/service/topo_analysis_service.go#L123-L199)

## 故障排查指南
- 常见问题
  - 参数缺失或类型错误：检查query/body表单字段是否齐全且类型正确
  - 文件未成对：确保USF/SVG/CIM同名文件成对出现
  - 模型生成失败：查看图实体的modelFailureReason字段与日志
- 定位步骤
  - 使用Swagger在线文档验证接口参数与响应结构
  - 通过getModelGenQueueSize观察队列负载
  - 订阅/监听GENMODEL消息，确认模型生成状态
- 恢复措施
  - 对失败任务进行重试或回滚至上一版本
  - 清理异常模型后重新生成

**章节来源**
- [topo_graph.go:619-669](file://internal/das-graph-server/service/topo_graph.go#L619-L669)
- [topo_graph.go:416-418](file://internal/das-graph-server/service/topo_graph.go#L416-L418)

## 结论
拓扑分析服务提供了完善的拓扑查询、图管理、渲染与消息通知能力。通过清晰的接口设计与分层架构，既满足复杂电网模型的拓扑分析需求，又具备良好的扩展性与可维护性。建议在生产环境结合监控与告警，持续优化性能与稳定性。

[本节为总结，无需源码引用]

## 附录
- Swagger在线文档
  - 访问地址：/swagger/*any
  - 用途：在线浏览与调试API，查看参数与响应结构

**章节来源**
- [router.go:49-49](file://internal/das-graph-server/router.go#L49-L49)