# 拓扑分析服务API

<cite>
**本文引用的文件**   
- [router.go](file://internal/das-graph-server/router.go)
- [topo_analysis_controller.go](file://internal/das-graph-server/controller/topo_analysis_controller.go)
- [topo_graph.go](file://internal/das-graph-server/controller/topo_graph.go)
- [topo_file.go](file://internal/das-graph-server/controller/topo_file.go)
- [file_directory.go](file://internal/das-graph-server/controller/file_directory.go)
- [topo_analysis_service.go](file://internal/das-graph-server/service/topo_analysis_service.go)
- [topo_graph.go](file://internal/das-graph-server/service/topo_graph.go)
- [topo_file.go](file://internal/das-graph-server/service/topo_file.go)
- [topo.go](file://internal/das-graph-server/api/topo.go)
- [swagger.json](file://api-doc\swagger\das-graph-server\swagger.json)
</cite>

## 目录
1. [简介](#简介)
2. [项目结构](#项目结构)
3. [核心组件](#核心组件)
4. [架构总览](#架构总览)
5. [详细接口说明](#详细接口说明)
6. [依赖关系分析](#依赖关系分析)
7. [性能与并发](#性能与并发)
8. [故障排查指南](#故障排查指南)
9. [结论](#结论)
10. [附录：数据模型与返回格式](#附录数据模型与返回格式)

## 简介
本文件为 DAS-Go 拓扑分析服务的 API 文档，覆盖以下核心能力：
- 电网拓扑建模与版本管理（CIM/USF/SVG）
- 网络分析（电气岛着色、电源点追溯、供电范围着色、开关/馈线查询等）
- 图形绘制与可视化数据（SVG 内联、批量下载 ZIP）
- 文件管理（上传、下载、删除、版本分页）
- 图数据库操作（基于 FalkorDB 的节点/关系查询）
- 大文件处理、并发访问与性能优化相关接口

所有 HTTP 请求采用 JSON 数据交换，响应统一封装。Swagger 文档可通过 /swagger/*any 访问。

## 项目结构
拓扑分析服务位于 das-graph-server 模块，路由注册在统一入口中，控制器负责解析请求并调用服务层，服务层实现业务逻辑并与图数据库、本地文件存储及外部服务交互。

```mermaid
graph TB
Client["客户端"] --> Router["Gin 路由<br/>/topoGraph, /topoFile, /color, /fault, /graph, /gda, /balance, /fileDirectory"]
Router --> CtrlA["TopoAnalysisController<br/>/color, /graph, /fault, /gda"]
Router --> CtrlB["TopoGraphController<br/>/topoGraph/*"]
Router --> CtrlC["TopoFileController<br/>/topoFile/*"]
Router --> CtrlD["FileDirectoryController<br/>/fileDirectory/*"]
CtrlA --> SvcA["TopoAnalysisService"]
CtrlB --> SvcB["TopoGraphService"]
CtrlC --> SvcC["TopoFileService"]
SvcA --> GraphDB["FalkorDB 图数据库"]
SvcB --> LocalFS["本地文件系统"]
SvcB --> Yuntu["云图服务(自动成图)"]
SvcB --> ConfigSvc["配置中心(HTTP)"]
SvcC --> LocalFS
```

图示来源
- [router.go:22-32](file://internal/das-graph-server/router.go#L22-L32)
- [topo_analysis_controller.go:12-36](file://internal/das-graph-server/controller/topo_analysis_controller.go#L12-L36)
- [topo_graph.go:24-54](file://internal/das-graph-server/controller/topo_graph.go#L24-L54)
- [topo_file.go:16-27](file://internal/das-graph-server/controller/topo_file.go#L16-L27)
- [file_directory.go:13-21](file://internal/das-graph-server/controller/file_directory.go#L13-L21)

章节来源
- [router.go:22-32](file://internal/das-graph-server/router.go#L22-L32)

## 核心组件
- TopoAnalysisController：提供拓扑分析、着色、电源追溯、设备/馈线查询等 REST 接口
- TopoGraphController：提供拓扑图 CRUD、批量导入/导出、模型生成、版本切换等接口
- TopoFileController：提供 SVG 展示、文件下载、删除、版本分页等接口
- FileDirectoryController：提供文件夹树增删改查接口
- TopoAnalysisService：实现图遍历、连通性分析、最短路径、图查询等算法
- TopoGraphService：实现 CIM/USF/SVG 处理、自动成图、版本与状态管理、队列化模型生成
- TopoFileService：实现文件版本管理、路径解析、删除与物理清理

章节来源
- [topo_analysis_controller.go:12-36](file://internal/das-graph-server/controller/topo_analysis_controller.go#L12-L36)
- [topo_graph.go:24-54](file://internal/das-graph-server/controller/topo_graph.go#L24-L54)
- [topo_file.go:16-27](file://internal/das-graph-server/controller/topo_file.go#L16-L27)
- [file_directory.go:13-21](file://internal/das-graph-server/controller/file_directory.go#L13-L21)
- [topo_analysis_service.go:20-34](file://internal/das-graph-server/service/topo_analysis_service.go#L20-L34)
- [topo_graph.go:37-63](file://internal/das-graph-server/service/topo_graph.go#L37-L63)
- [topo_file.go:21-31](file://internal/das-graph-server/service/topo_file.go#L21-L31)

## 架构总览
下图展示了典型“电源点追溯”调用链：客户端通过 /color/powerTrace 进入控制器，服务层加载图模型并进行最短路径搜索，最终返回路径上的关键节点集合。

```mermaid
sequenceDiagram
participant C as "客户端"
participant R as "路由"
participant A as "TopoAnalysisController"
participant S as "TopoAnalysisService"
participant T as "TopoToolbox(图工具)"
participant G as "FalkorDB"
C->>R : GET /color/powerTrace?id=...&graphId=...
R->>A : 分发到 powerTrace()
A->>S : PowerTrace(id, graphId)
S->>T : QueryGraphById(graphId, LevelTwo)
T->>G : 读取图结构与邻接表
G-->>T : 图数据
T-->>S : Graph 对象
S->>S : FindShortestPath(起点->电源点)
S-->>A : []NodeDTO
A-->>C : DasResponse{data}
```

图示来源
- [topo_analysis_controller.go:158-173](file://internal/das-graph-server/controller/topo_analysis_controller.go#L158-L173)
- [topo_analysis_service.go:401-472](file://internal/das-graph-server/service/topo_analysis_service.go#L401-L472)

## 详细接口说明

### 拓扑分析接口（/color, /graph, /fault, /gda）
- 电气岛着色
  - 方法: GET
  - URL: /color/islandColor?fileName={文件名}
  - 描述: 对电网模型进行电气岛着色分析
  - 参数: fileName（必填）
  - 返回: 岛屿列表（包含 id/mrid/type/name/islandNo/baseVoltage/electricEnum）
  - 错误码: 400 参数错误；500 内部错误

- 电源点追溯
  - 方法: GET
  - URL: /color/powerTrace?id={设备ID}&graphId={图形ID}
  - 描述: 从指定设备追溯到电源点的路径节点
  - 参数: id（必填）、graphId（必填）
  - 返回: 路径节点列表（NodeDTO[]）

- 获取变电站列表
  - 方法: GET
  - URL: /color/getSubstationList?fileName={文件名}
  - 描述: 根据图形文件名获取变电站列表
  - 参数: fileName（必填）
  - 返回: NodeDTO[]

- 按设备ID获取馈线供电范围着色
  - 方法: GET
  - URL: /color/getFeederSupplyRangeColorByDeviceId?deviceId={设备ID}
  - 描述: 计算该设备所在馈线的供电范围节点
  - 参数: deviceId（必填）
  - 返回: NodeDTO[]

- 按文件名+变电站ID获取电源供电范围着色
  - 方法: GET
  - URL: /color/getPowerSupplyRangeColor?fileName={文件名}&substationId={变电站ID}
  - 描述: 计算指定变电站电源点的供电范围
  - 参数: fileName（必填）、substationId（必填）
  - 返回: NodeDTO[]

- 基准电压映射
  - 方法: GET
  - URL: /graph/getBaseVoltageMap
  - 描述: 返回系统内基准电压映射（名称、颜色、类名）
  - 返回: map[string]interface{}

- PSR类型映射
  - 方法: GET
  - URL: /graph/getPSRTypeMap
  - 描述: 返回PSR类型映射（id/name/type）
  - 返回: map[string]*PSRTypeDTO

- 设备容器映射
  - 方法: GET
  - URL: /graph/getEquipmentContainerMap
  - 描述: 返回设备容器映射（id/name/type）
  - 返回: map[string]map[string]string

- 查询指定标签的节点
  - 方法: GET
  - URL: /graph/queryNode?graphId={图形ID}&label={节点标签}
  - 描述: 按标签过滤节点属性
  - 参数: graphId（必填）、label（必填）
  - 返回: []map[string]string

- 根据馈线ID查询出线开关
  - 方法: GET
  - URL: /fault/queryOutputSwitchByFeederId?feederId={馈线ID}
  - 描述: 查询馈线对应的出线开关
  - 参数: feederId（必填）
  - 返回: NodeDTO

- 根据出线开关ID查询馈线
  - 方法: GET
  - URL: /fault/queryFeederByOutputSwitchId?outputSwitchId={开关ID}
  - 描述: 查询开关所属馈线
  - 参数: outputSwitchId（必填）
  - 返回: FeederDTO

- 查询所有出线开关列表
  - 方法: GET
  - URL: /topo/queryAllOutputSwitchList
  - 描述: 查询系统中部分断路器开关列表（限流）
  - 返回: SwitchDTO[]

- 查询运行方式
  - 方法: GET
  - URL: /gda/getRunMode?graphId={图形ID}
  - 描述: 获取图中供电路径与开关顺序信息
  - 参数: graphId（必填）
  - 返回: RunModeDTO

章节来源
- [topo_analysis_controller.go:12-36](file://internal/das-graph-server/controller/topo_analysis_controller.go#L12-L36)
- [topo_analysis_controller.go:51-59](file://internal/das-graph-server/controller/topo_analysis_controller.go#L51-L59)
- [topo_analysis_controller.go:158-173](file://internal/das-graph-server/controller/topo_analysis_controller.go#L158-L173)
- [topo_analysis_controller.go:184-196](file://internal/das-graph-server/controller/topo_analysis_controller.go#L184-L196)
- [topo_analysis_controller.go:207-214](file://internal/das-graph-server/controller/topo_analysis_controller.go#L207-L214)
- [topo_analysis_controller.go:226-235](file://internal/das-graph-server/controller/topo_analysis_controller.go#L226-L235)
- [topo_analysis_controller.go:69-89](file://internal/das-graph-server/controller/topo_analysis_controller.go#L69-L89)
- [topo_analysis_controller.go:99-106](file://internal/das-graph-server/controller/topo_analysis_controller.go#L99-L106)
- [topo_analysis_controller.go:116-123](file://internal/das-graph-server/controller/topo_analysis_controller.go#L116-L123)
- [topo_analysis_controller.go:135-146](file://internal/das-graph-server/controller/topo_analysis_controller.go#L135-L146)
- [topo_analysis_controller.go:246-253](file://internal/das-graph-server/controller/topo_analysis_controller.go#L246-L253)
- [topo_analysis_controller.go:264-271](file://internal/das-graph-server/controller/topo_analysis_controller.go#L264-L271)
- [topo_analysis_controller.go:299-306](file://internal/das-graph-server/controller/topo_analysis_controller.go#L299-L306)
- [topo_analysis_controller.go:272-279](file://internal/das-graph-server/controller/topo_analysis_controller.go#L272-L279)

### 拓扑图管理接口（/topoGraph）
- 分页查询拓扑图
  - 方法: POST
  - URL: /topoGraph/graphPageQuery
  - 请求体: TopoGraphReq（支持名称模糊、目录ID、图状态筛选）
  - 返回: 分页结果（list + meta）

- 删除图形
  - 方法: POST
  - URL: /topoGraph/delGraph
  - 请求体: TopoGraphVO（含图ID）
  - 返回: bool

- 批量删除图形
  - 方法: POST
  - URL: /topoGraph/delGraphs
  - 请求体: []string（图ID列表）
  - 返回: bool

- 批量导入（支持 USF/CIM/SVG）
  - 方法: POST
  - URL: /topoGraph/batchImport
  - 表单: files[], directoryId, drawType, toPreHandleSvg?, updateBy?, isGetCim?, isGetSvg?
  - 返回: tips（处理提示列表）

- 批量上传CIM文件
  - 方法: POST
  - URL: /topoGraph/batchUploadCIMFile
  - 表单: files[], subregionId, directoryId, drawType, updateBy?, genUserGraphFlag?, algorithmType?, userGraphDirectoryId?
  - 返回: BatchUploadResultVO（成功/失败列表与描述）

- 不更新CIM的情况下重新生成模型
  - 方法: POST
  - URL: /topoGraph/updateModelWithoutCIMFile
  - 请求体: BatchUploadCIMFileReq
  - 返回: bool

- 更新CIM文件并重新生成模型
  - 方法: POST
  - URL: /topoGraph/updateModelWithCIMFile
  - 请求体: BatchUploadCIMFileReq（包含新CIM文件）
  - 返回: bool

- 仅上传CIM文件（不触发重绘）
  - 方法: POST
  - URL: /topoGraph/uploadCIMFileOnly
  - 请求体: BatchUploadCIMFileReq
  - 返回: bool

- 批量重新生成模型（异步）
  - 方法: POST
  - URL: /topoGraph/batchRegenerate
  - 请求体: {graphIds[], subRegionId}
  - 返回: {"description": "任务正在处理中..."}

- 切换图形版本
  - 方法: POST
  - URL: /topoGraph/changeVersion
  - 请求体: {graphId, version, subRegionId}
  - 返回: bool

- 上传并切换版本（重新绑定量测）
  - 方法: POST
  - URL: /topoGraph/uploadAndChangeVersion
  - 表单: graphId, subregionId, updateBy?
  - 返回: bool

- 更新CIM文件（新增或更新）
  - 方法: POST
  - URL: /topoGraph/updateCIMFile
  - 表单: file(CIM), directoryId, subregionId, graphId?, updateBy?
  - 返回: bool

- 生成模型（单图）
  - 方法: GET
  - URL: /topoGraph/genModel?graphId=&subRegionId=&generateLedgerFlag?
  - 返回: bool

- 批量生成模型
  - 方法: POST
  - URL: /topoGraph/genModels
  - 请求体: {graphIds[], generateLedgerFlag, subRegionId}
  - 返回: bool

- 获取模型生成队列大小
  - 方法: GET
  - URL: /topoGraph/getModelGenQueueSize
  - 返回: int（队列长度+运行中计数）

- 清理图模型
  - 方法: GET
  - URL: /topoGraph/cleanGraph?graphId=
  - 返回: bool

- 获取图形列表
  - 方法: GET
  - URL: /topoGraph/getGraphList?drawType=
  - 返回: TopoGraphVO[]

- 根据图ID获取图形详情
  - 方法: GET
  - URL: /topoGraph/getGraphInfoByGraphId?graphId=
  - 返回: TopoGraphVO

- 根据馈线查询图形信息（树形）
  - 方法: POST
  - URL: /topoGraph/queryGraphInfoByFeeder
  - 请求体: {name?, feederId}
  - 返回: TopoGraphVOTree

- 绑定USF文件到台账
  - 方法: POST
  - URL: /topoGraph/bindUsfFileToLedger
  - 表单: file(USF), mrid, type, drawType, directoryId, isGetCim?, isGetSvg?, updateBy?
  - 返回: bool

- 生成专变台区图
  - 方法: POST
  - URL: /topoGraph/generateDedicatedAreaDiagram
  - 请求体: GenerateDedicatedAreaDiagramReq
  - 返回: bool

- 生成馈线平衡图
  - 方法: POST
  - URL: /topoGraph/generateFeederBalanceDiagram
  - 请求体: GenerateFeederBalanceDiagramReq
  - 返回: bool

章节来源
- [topo_graph.go:24-54](file://internal/das-graph-server/controller/topo_graph.go#L24-L54)
- [topo_graph.go:74-87](file://internal/das-graph-server/controller/topo_graph.go#L74-L87)
- [topo_graph.go:98-111](file://internal/das-graph-server/controller/topo_graph.go#L98-L111)
- [topo_graph.go:122-135](file://internal/das-graph-server/controller/topo_graph.go#L122-L135)
- [topo_graph.go:152-169](file://internal/das-graph-server/controller/topo_graph.go#L152-L169)
- [topo_graph.go:187-199](file://internal/das-graph-server/controller/topo_graph.go#L187-L199)
- [topo_graph.go:210-223](file://internal/das-graph-server/controller/topo_graph.go#L210-L223)
- [topo_graph.go:234-262](file://internal/das-graph-server/controller/topo_graph.go#L234-L262)
- [topo_graph.go:273-286](file://internal/das-graph-server/controller/topo_graph.go#L273-L286)
- [topo_graph.go:288-301](file://internal/das-graph-server/controller/topo_graph.go#L288-L301)
- [topo_graph.go:311-314](file://internal/das-graph-server/controller/topo_graph.go#L311-L314)
- [topo_graph.go:325-340](file://internal/das-graph-server/controller/topo_graph.go#L325-L340)
- [topo_graph.go:351-368](file://internal/das-graph-server/controller/topo_graph.go#L351-L368)
- [topo_graph.go:381-396](file://internal/das-graph-server/controller/topo_graph.go#L381-L396)
- [topo_graph.go:411-437](file://internal/das-graph-server/controller/topo_graph.go#L411-L437)
- [topo_graph.go:450-471](file://internal/das-graph-server/controller/topo_graph.go#L450-L471)
- [topo_graph.go:482-501](file://internal/das-graph-server/controller/topo_graph.go#L482-L501)
- [topo_graph.go:641-649](file://internal/das-graph-server/controller/topo_graph.go#L641-L649)
- [topo_graph.go:724-740](file://internal/das-graph-server/controller/topo_graph.go#L724-L740)
- [topo_graph.go:652-670](file://internal/das-graph-server/controller/topo_graph.go#L652-L670)
- [topo_graph.go:673-691](file://internal/das-graph-server/controller/topo_graph.go#L673-L691)
- [topo_graph.go:694-707](file://internal/das-graph-server/controller/topo_graph.go#L694-L707)
- [topo_graph.go:709-722](file://internal/das-graph-server/controller/topo_graph.go#L709-L722)

### 拓扑文件管理接口（/topoFile）
- 图形版本分页查询
  - 方法: POST
  - URL: /topoFile/graphVersionPageQuery
  - 请求体: GraphVersionPageQuery（graphId, pageIndex, pageSize）
  - 返回: 分页结果（GraphVersionVO[] + meta）

- 展示SVG（内联）
  - 方法: GET
  - URL: /topoFile/displaySVG?graphId=&version=
  - 返回: image/svg+xml 内容

- 删除图形文件
  - 方法: POST
  - URL: /topoFile/delGraphFile
  - 请求体: {graphId, version}
  - 返回: bool

- 获取图形文件下载标志
  - 方法: GET
  - URL: /topoFile/getGraphFileDownloadFlag?topoFileType=&graphId=&version=
  - 返回: bool（存在且可下载）

- 获取图形文件（下载）
  - 方法: GET
  - URL: /topoFile/getGraphFile?topoFileType=&graphId=&version=
  - 返回: 二进制文件流

- 上传USF文件
  - 方法: POST
  - URL: /topoFile/uploadUSFFile
  - 表单: file(USF), graphId, version
  - 返回: bool

- 批量下载（ZIP）
  - 方法: POST
  - URL: /topoFile/batchDownload
  - 请求体: {graphIds[], type}
  - 返回: application/zip 压缩包

- 内联显示图形SVG（按当前版本）
  - 方法: GET
  - URL: /topoFile/inlineGraphSvg?graphId=
  - 返回: image/svg+xml 内容

章节来源
- [topo_file.go:16-27](file://internal/das-graph-server/controller/topo_file.go#L16-L27)
- [topo_file.go:47-59](file://internal/das-graph-server/controller/topo_file.go#L47-L59)
- [topo_file.go:71-107](file://internal/das-graph-server/controller/topo_file.go#L71-L107)
- [topo_file.go:118-133](file://internal/das-graph-server/controller/topo_file.go#L118-L133)
- [topo_file.go:146-161](file://internal/das-graph-server/controller/topo_file.go#L146-L161)
- [topo_file.go:162-178](file://internal/das-graph-server/controller/topo_file.go#L162-L178)
- [topo_file.go:191-206](file://internal/das-graph-server/controller/topo_file.go#L191-L206)
- [topo_graph.go:512-601](file://internal/das-graph-server/controller/topo_graph.go#L512-L601)
- [topo_graph.go:612-639](file://internal/das-graph-server/controller/topo_graph.go#L612-L639)

### 文件目录树接口（/fileDirectory）
- 新增文件夹
  - 方法: POST
  - URL: /fileDirectory/addDirectory
  - 请求体: AddDirectoryDTO
  - 返回: bool

- 删除文件夹
  - 方法: POST
  - URL: /fileDirectory/delDirectory
  - 请求体: DelDirectoryDTO
  - 返回: bool

- 更新文件夹名
  - 方法: POST
  - URL: /fileDirectory/updateDirectory
  - 请求体: UpdateDirectoryDTO
  - 返回: bool

- 获取文件目录树
  - 方法: GET
  - URL: /fileDirectory/tree
  - 返回: FileDirectoryTreeVO[]

章节来源
- [file_directory.go:13-21](file://internal/das-graph-server/controller/file_directory.go#L13-L21)
- [file_directory.go:40-52](file://internal/das-graph-server/controller/file_directory.go#L40-L52)
- [file_directory.go:63-75](file://internal/das-graph-server/controller/file_directory.go#L63-L75)
- [file_directory.go:86-98](file://internal/das-graph-server/controller/file_directory.go#L86-L98)
- [file_directory.go:108-115](file://internal/das-graph-server/controller/file_directory.go#L108-L115)

### 主动平衡拓扑接口（/balance）
- 查询最近变压器列表（按距离排序）
  - 方法: POST
  - URL: /balance/orderNearestTransformerList
  - 请求体: {deviceId, transformerIds[]}
  - 返回: BalanceRespDTO[]

- 根据变压器ID查询相关开关
  - 方法: GET
  - URL: /balance/queryRelatedSwitchByTransformerId?transformerId=
  - 返回: NodeDTO[]

- 根据图ID查询关系树
  - 方法: GET
  - URL: /balance/queryRelationShipByGraphId?graphId=&outputBreakerId?
  - 返回: TreeNodeDTO

章节来源
- [swagger.json:7-78](file://api-doc\swagger\das-graph-server\swagger.json#L7-L78)
- [swagger.json:80-137](file://api-doc\swagger\das-graph-server\swagger.json#L80-L137)
- [swagger.json:139-199](file://api-doc\swagger\das-graph-server\swagger.json#L139-L199)

## 依赖关系分析
- 控制器与服务层解耦：每个控制器仅负责参数绑定与响应封装，具体逻辑下沉至 Service
- 服务层依赖：
  - TopoAnalysisService 依赖图数据库（FalkorDB）与图工具（TopoToolbox）
  - TopoGraphService 依赖本地文件系统、图数据库、云图服务（自动成图）、配置中心（HTTP）
  - TopoFileService 依赖本地文件系统与数据库
- 中间件：链路追踪、Span包装、Token设置

```mermaid
classDiagram
class TopoAnalysisController
class TopoGraphController
class TopoFileController
class FileDirectoryController
class TopoAnalysisService
class TopoGraphService
class TopoFileService
class FalkorDB
class LocalFS
class YuntuClient
class ConfigHTTP
TopoAnalysisController --> TopoAnalysisService
TopoGraphController --> TopoGraphService
TopoFileController --> TopoFileService
TopoAnalysisService --> FalkorDB
TopoGraphService --> LocalFS
TopoGraphService --> YuntuClient
TopoGraphService --> ConfigHTTP
TopoFileController --> LocalFS
```

图示来源
- [topo_analysis_controller.go:12-36](file://internal/das-graph-server/controller/topo_analysis_controller.go#L12-L36)
- [topo_graph.go:24-54](file://internal/das-graph-server/controller/topo_graph.go#L24-L54)
- [topo_file.go:16-27](file://internal/das-graph-server/controller/topo_file.go#L16-L27)
- [file_directory.go:13-21](file://internal/das-graph-server/controller/file_directory.go#L13-L21)
- [topo_analysis_service.go:20-34](file://internal/das-graph-server/service/topo_analysis_service.go#L20-L34)
- [topo_graph.go:37-63](file://internal/das-graph-server/service/topo_graph.go#L37-L63)
- [topo_file.go:21-31](file://internal/das-graph-server/service/topo_file.go#L21-L31)

## 性能与并发
- 模型生成队列
  - 单线程串行执行，避免并发写冲突
  - 队列容量上限，满时拒绝提交并记录日志
  - 运行中计数使用原子变量，便于监控
  - 接口 /topoGraph/getModelGenQueueSize 可观测队列负载

- 大文件处理
  - 批量导入/上传支持 USF/CIM/SVG，USF 自动转换为 CIM/SVG
  - 批量下载以 ZIP 流式输出，减少内存占用
  - 文件落盘后持久化元数据，支持版本管理与回滚

- 并发访问
  - 控制器无状态，适合水平扩展
  - 图数据库查询与本地IO为瓶颈点，建议配合连接池与缓存策略

章节来源
- [topo_graph.go:65-128](file://internal/das-graph-server/service/topo_graph.go#L65-L128)
- [topo_graph.go:416-418](file://internal/das-graph-server/service/topo_graph.go#L416-L418)
- [topo_graph.go:512-601](file://internal/das-graph-server/controller/topo_graph.go#L512-L601)

## 故障排查指南
- 常见错误
  - 参数校验失败：检查必填字段与类型
  - 文件不存在：确认 graphId/version 与文件类型是否匹配
  - 模型生成失败：查看队列日志与图状态（IN_CHANGING_VERSION/GENERATED_FAIL）
  - 图数据库查询异常：检查图是否存在、标签与属性是否正确

- 定位步骤
  - 通过 Swagger 页面验证接口定义与示例
  - 观察响应中的错误码与消息
  - 检查服务日志（模型生成耗时、异常堆栈）
  - 核对本地文件路径与权限

章节来源
- [topo_graph.go:596-669](file://internal/das-graph-server/service/topo_graph.go#L596-L669)
- [topo_file.go:109-140](file://internal/das-graph-server/service/topo_file.go#L109-L140)

## 结论
本服务围绕拓扑建模、网络分析与可视化提供了完整的 REST API，结合图数据库与本地文件管理，满足大规模配网拓扑场景下的建模与分析需求。通过队列化模型生成与大文件流式处理，兼顾了稳定性与性能。

## 附录：数据模型与返回格式
- 通用响应
  - 成功: core.Response 或 response.DasResponse 包裹 data
  - 失败: 携带错误码与消息

- 核心数据结构
  - IslandDTO：电气岛节点（id/mrid/type/name/islandNo/baseVoltage/electricEnum）
  - NodeDTO：通用节点（id/mrid/type/name/graphId）
  - SwitchDTO：开关设备（含 psrTypeId/equipmentContainerId/pointId/isNormalOpen/properties 等）
  - RunModeDTO：运行方式（xlgd/dlyx/kgs）
  - FeederDTO：馈线（继承 NodeDTO，含 mainFeederGraphId）
  - BalanceRespDTO：主动平衡结果（currentNodeDTO/transformerNodeDTO/substationDTO/distance）

章节来源
- [topo.go:4-139](file://internal/das-graph-server/api/topo.go#L4-L139)
- [swagger.json:47-77](file://api-doc\swagger\das-graph-server\swagger.json#L47-L77)