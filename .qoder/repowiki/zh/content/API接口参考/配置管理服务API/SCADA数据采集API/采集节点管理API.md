# 采集节点管理API

<cite>
**本文引用的文件**   
- [acq_node_controller.go](file://internal/das-config-server/controller/acq/acq_node_controller.go)
- [acq_set_controller.go](file://internal/das-config-server/controller/acq/acq_set_controller.go)
- [topo_graph.go](file://internal/das-graph-server/controller/topo_graph.go)
- [banlance_config.go](file://internal/das-dispatch-server/controller/banlance_config.go)
- [fault_controller.go](file://internal/das-fault-server/controller/fault_controller.go)
- [swagger.yaml（配置服务）](file://api-doc\swagger\das-config-server\swagger.yaml)
- [swagger.yaml（调度服务）](file://api-doc\swagger\das-dispatch-server\swagger.yaml)
- [swagger.yaml（故障服务）](file://api-doc\swagger\das-fault-server\swagger.yaml)
- [swagger.yaml（图服务）](file://api-doc\swagger\das-graph-server\swagger.yaml)
- [readme.md](file://readme.md)
</cite>

## 目录
1. [简介](#简介)
2. [项目结构](#项目结构)
3. [核心组件](#核心组件)
4. [架构总览](#架构总览)
5. [详细接口说明](#详细接口说明)
6. [依赖关系分析](#依赖关系分析)
7. [性能与可用性](#性能与可用性)
8. [故障排查指南](#故障排查指南)
9. [部署与运维示例](#部署与运维示例)
10. [结论](#结论)

## 简介
本文件面向“采集节点管理”的API文档，覆盖以下能力：
- 采集节点的注册、信息维护、批量导入导出
- 通信参数与采集设置点配置
- 拓扑关系查询与可视化支撑
- 负载均衡与主动平衡相关配置与查询
- 故障处理与遥控命令下发
- 健康检查、性能指标收集与告警通知建议

所有接口均基于HTTP/JSON，统一响应格式见各服务的Swagger定义。

## 项目结构
本项目采用多服务拆分：
- 配置服务（das-config-server）：提供采集节点与采集设置的CRUD与导入导出
- 图服务（das-graph-server）：提供拓扑图管理与拓扑分析接口
- 调度服务（das-dispatch-server）：提供主动平衡配置与最新参数查询
- 故障服务（das-fault-server）：提供故障处理与遥控命令下发

```mermaid
graph TB
subgraph "配置服务"
CFG["采集节点控制器<br/>/acq/node/*"]
SET["采集设置控制器<br/>/acq/set/*"]
end
subgraph "图服务"
TOPO["拓扑图控制器<br/>/topoGraph/*"]
end
subgraph "调度服务"
BAL["平衡配置控制器<br/>/balance/*"]
end
subgraph "故障服务"
FAULT["故障控制器<br/>/fault/*"]
end
CFG --> TOPO
SET --> TOPO
BAL --> TOPO
FAULT --> TOPO
```

图表来源
- [acq_node_controller.go:30-42](file://internal/das-config-server/controller/acq/acq_node_controller.go#L30-L42)
- [acq_set_controller.go:107-185](file://internal/das-config-server/controller/acq/acq_set_controller.go#L107-L185)
- [topo_graph.go:24-54](file://internal/das-graph-server/controller/topo_graph.go#L24-L54)
- [banlance_config.go:13-32](file://internal/das-dispatch-server/controller/banlance_config.go#L13-L32)
- [fault_controller.go:27-38](file://internal/das-fault-server/controller/fault_controller.go#L27-L38)

章节来源
- [acq_node_controller.go:30-42](file://internal/das-config-server/controller/acq/acq_node_controller.go#L30-L42)
- [topo_graph.go:24-54](file://internal/das-graph-server/controller/topo_graph.go#L24-L54)
- [banlance_config.go:13-32](file://internal/das-dispatch-server/controller/banlance_config.go#L13-L32)
- [fault_controller.go:27-38](file://internal/das-fault-server/controller/fault_controller.go#L27-L38)

## 核心组件
- 采集节点管理（配置服务）
  - 节点增删改查、分页、批量删除、Excel导入导出
  - 路由前缀：/acq/node
- 采集设置点管理（配置服务）
  - 采集设置点的批量新增、更新、批量更新前缀等
  - 路由前缀：/acq/set
- 拓扑图管理（图服务）
  - 图形分页查询、版本切换、模型生成、CIM文件上传、SVG内联显示、批量下载等
  - 路由前缀：/topoGraph
- 主动平衡配置（调度服务）
  - 按区域获取平衡配置、保存控制参数、查询最新主动平衡参数
  - 路由前缀：/balance
- 故障处理（故障服务）
  - 下发遥控命令
  - 路由前缀：/fault

章节来源
- [acq_node_controller.go:30-42](file://internal/das-config-server/controller/acq/acq_node_controller.go#L30-L42)
- [acq_set_controller.go:107-185](file://internal/das-config-server/controller/acq/acq_set_controller.go#L107-L185)
- [topo_graph.go:24-54](file://internal/das-graph-server/controller/topo_graph.go#L24-L54)
- [banlance_config.go:13-32](file://internal/das-dispatch-server/controller/banlance_config.go#L13-L32)
- [fault_controller.go:27-38](file://internal/das-fault-server/controller/fault_controller.go#L27-L38)

## 架构总览
采集节点管理的端到端流程：
- 节点注册与维护通过配置服务完成
- 拓扑关系由图服务提供，供上层展示与分析
- 主动平衡策略在调度服务中配置与查询
- 故障场景下通过故障服务下发遥控命令，结合图服务进行拓扑定位

```mermaid
sequenceDiagram
participant Client as "客户端"
participant Config as "配置服务(/acq)"
participant Graph as "图服务(/topoGraph)"
participant Dispatch as "调度服务(/balance)"
participant Fault as "故障服务(/fault)"
Client->>Config : POST /acq/node/add
Config-->>Client : 返回节点创建结果
Client->>Graph : GET /topoGraph/getGraphList
Graph-->>Client : 返回拓扑图列表
Client->>Dispatch : GET /balance/getLastParam?areaId=...
Dispatch-->>Client : 返回最新平衡参数
Client->>Fault : POST /fault/faultYKCmd?faultId=...&faultStepType=...
Fault-->>Client : 返回遥控执行结果
```

图表来源
- [acq_node_controller.go:30-42](file://internal/das-config-server/controller/acq/acq_node_controller.go#L30-L42)
- [topo_graph.go:24-54](file://internal/das-graph-server/controller/topo_graph.go#L24-L54)
- [banlance_config.go:13-32](file://internal/das-dispatch-server/controller/banlance_config.go#L13-L32)
- [fault_controller.go:27-38](file://internal/das-fault-server/controller/fault_controller.go#L27-L38)

## 详细接口说明

### 采集节点管理（/acq/node）
- 添加节点
  - 方法：POST
  - URL：/acq/node/add
  - 请求体：节点对象（参考控制器绑定类型）
  - 响应：统一响应格式（参见各服务Swagger定义）
- 更新节点
  - 方法：PATCH
  - URL：/acq/node/update
  - 请求体：节点对象
  - 响应：统一响应格式
- 删除节点
  - 方法：DELETE
  - URL：/acq/node/delete?id={id}
  - 响应：统一响应格式
- 批量删除节点
  - 方法：POST
  - URL：/acq/node/batchDelete
  - 请求体：ID列表对象
  - 响应：统一响应格式
- 节点列表
  - 方法：GET
  - URL：/acq/node/list
  - 响应：统一响应格式
- 节点分页列表
  - 方法：GET
  - URL：/acq/node/page
  - 查询参数：页码、每页大小等（参考控制器绑定）
  - 响应：分页包装后的统一响应格式
- Excel导出
  - 方法：GET
  - URL：/acq/node/excelExport
  - 响应：Excel文件流
- Excel导入
  - 方法：POST
  - URL：/acq/node/excelImport
  - 表单字段：file（Excel文件）
  - 响应：统一响应格式

章节来源
- [acq_node_controller.go:30-42](file://internal/das-config-server/controller/acq/acq_node_controller.go#L30-L42)
- [acq_node_controller.go:44-178](file://internal/das-config-server/controller/acq/acq_node_controller.go#L44-L178)
- [acq_node_controller.go:180-268](file://internal/das-config-server/controller/acq/acq_node_controller.go#L180-L268)

### 采集设置点管理（/acq/set）
- 批量新增采集设置点
  - 方法：POST
  - URL：/acq/set/batchAdd
  - 请求体：批量采集设置点对象
  - 响应：统一响应格式
- 更新采集设置点
  - 方法：PATCH
  - URL：/acq/set/update
  - 请求体：采集设置点对象
  - 响应：统一响应格式
- 更新采集设置点（单条）
  - 方法：POST
  - URL：/acq/set/updateAcqSet
  - 请求体：采集点对象
  - 响应：统一响应格式
- 批量更新前缀
  - 方法：POST
  - URL：/acq/set/batchUpdatePrefix
  - 请求体：采集设置点列表
  - 响应：统一响应格式

章节来源
- [acq_set_controller.go:107-185](file://internal/das-config-server/controller/acq/acq_set_controller.go#L107-L185)

### 拓扑图管理（/topoGraph）
- 分页查询拓扑图
  - 方法：POST
  - URL：/topoGraph/graphPageQuery
  - 请求体：TopoGraphReq（名称、目录ID、状态、分页等）
  - 响应：分页包装后的统一响应格式
- 删除图形
  - 方法：POST
  - URL：/topoGraph/delGraph
  - 请求体：TopoGraphVO
  - 响应：统一响应格式
- 批量删除图形
  - 方法：POST
  - URL：/topoGraph/delGraphs
  - 请求体：[]string（图ID列表）
  - 响应：统一响应格式
- 批量导入
  - 方法：POST
  - URL：/topoGraph/batchImport
  - 表单字段：files、directoryId、drawType、updateBy、isGetCim、isGetSvg等
  - 响应：统一响应格式
- 批量上传CIM文件
  - 方法：POST
  - URL：/topoGraph/batchUploadCIMFile
  - 表单字段：files[]、subregionId、directoryId、drawType、updateBy、genUserGraphFlag、algorithmType、userGraphDirectoryId等
  - 响应：统一响应格式
- 不更新CIM文件的情况下更新模型
  - 方法：POST
  - URL：/topoGraph/updateModelWithoutCIMFile
  - 请求体：BatchUploadCIMFileReq
  - 响应：统一响应格式
- 批量重新生成模型
  - 方法：POST
  - URL：/topoGraph/batchRegenerate
  - 请求体：{graphIds, subRegionId}
  - 响应：统一响应格式
- 更新CIM文件并重新生成模型
  - 方法：POST
  - URL：/topoGraph/updateModelWithCIMFile
  - 表单字段：BatchUploadCIMFileReq
  - 响应：统一响应格式
- 仅上传CIM文件
  - 方法：POST
  - URL：/topoGraph/uploadCIMFileOnly
  - 表单字段：BatchUploadCIMFileReq
  - 响应：统一响应格式
- 获取模型生成队列大小
  - 方法：GET
  - URL：/topoGraph/getModelGenQueueSize
  - 响应：统一响应格式
- 清理图模型
  - 方法：GET
  - URL：/topoGraph/cleanGraph?graphId={graphId}
  - 响应：统一响应格式
- 切换图形版本
  - 方法：POST
  - URL：/topoGraph/changeVersion
  - 请求体：{graphId, version, subRegionId}
  - 响应：统一响应格式
- 上传并切换版本
  - 方法：POST
  - URL：/topoGraph/uploadAndChangeVersion
  - 表单字段：graphId、subregionId、updateBy
  - 响应：统一响应格式
- 更新CIM文件（单图）
  - 方法：POST
  - URL：/topoGraph/updateCIMFile
  - 表单字段：file、subregionId、graphId、updateBy
  - 响应：统一响应格式
- 生成模型（单图）
  - 方法：GET
  - URL：/topoGraph/genModel?graphId={graphId}&subRegionId={subRegionId}&generateLedgerFlag={flag}
  - 响应：统一响应格式
- 批量生成模型
  - 方法：POST
  - URL：/topoGraph/genModels
  - 请求体：{graphIds, generateLedgerFlag, subRegionId}
  - 响应：统一响应格式
- 批量下载文件
  - 方法：POST
  - URL：/topoGraph/batchDownload
  - 请求体：{graphIds, type}
  - 响应：ZIP文件流
- 内联显示图形SVG
  - 方法：GET
  - URL：/topoGraph/inlineGraphSvg?graphId={graphId}
  - 响应：image/svg+xml
- 获取图列表
  - 方法：GET
  - URL：/topoGraph/getGraphList?drawType={type}
  - 响应：统一响应格式
- 根据馈线查询图形信息
  - 方法：POST
  - URL：/topoGraph/queryGraphInfoByFeeder
  - 请求体：{name, feederId}
  - 响应：统一响应格式
- 绑定USF文件到台账
  - 方法：POST
  - URL：/topoGraph/bindUsfFileToLedger
  - 请求体：BindUsfFileToLedgerReq
  - 响应：统一响应格式
- 台账收资成图
  - 方法：POST
  - URL：/topoGraph/generateDedicatedAreaDiagram
  - 请求体：GenerateDedicatedAreaDiagramReq
  - 响应：统一响应格式
- 生成馈线平衡图
  - 方法：POST
  - URL：/topoGraph/generateFeederBalanceDiagram
  - 请求体：GenerateFeederBalanceDiagramReq
  - 响应：统一响应格式
- 根据图ID获取图信息
  - 方法：GET
  - URL：/topoGraph/getGraphInfoByGraphId?graphId={graphId}
  - 响应：统一响应格式

章节来源
- [topo_graph.go:24-54](file://internal/das-graph-server/controller/topo_graph.go#L24-L54)
- [topo_graph.go:65-741](file://internal/das-graph-server/controller/topo_graph.go#L65-L741)

### 主动平衡配置（/balance）
- 获取平衡配置
  - 方法：GET
  - URL：/balance/getConfigByAreaId
  - 查询参数：areaId
  - 响应：统一响应格式
- 保存控制参数
  - 方法：POST
  - URL：/balance/saveConfig
  - 请求体：[]BalanceConfig
  - 响应：统一响应格式
- 获取台区最新主动平衡参数
  - 方法：GET
  - URL：/balance/getLastParam
  - 查询参数：areaId
  - 响应：统一响应格式
- 获取微电网最新主动平衡参数
  - 方法：GET
  - URL：/balance/getLastNetParam
  - 查询参数：areaId、areaType
  - 响应：统一响应格式

章节来源
- [banlance_config.go:13-32](file://internal/das-dispatch-server/controller/banlance_config.go#L13-L32)
- [banlance_config.go:48-151](file://internal/das-dispatch-server/controller/banlance_config.go#L48-L151)

### 故障处理（/fault）
- 下发遥控命令
  - 方法：POST
  - URL：/fault/faultYKCmd
  - 查询参数：faultId、faultStepType
  - 响应：统一响应格式

章节来源
- [fault_controller.go:27-38](file://internal/das-fault-server/controller/fault_controller.go#L27-L38)
- [fault_controller.go:40-64](file://internal/das-fault-server/controller/fault_controller.go#L40-L64)

### 通用响应格式
- 配置服务与图服务使用 core.Response 或 response.DasResponse 作为统一响应封装
- 调度服务使用 response.ApiResult 作为统一响应封装
- 具体字段定义请参考各服务Swagger definitions

章节来源
- [swagger.yaml（配置服务）](file://api-doc\swagger\das-config-server\swagger.yaml)
- [swagger.yaml（调度服务）](file://api-doc\swagger\das-dispatch-server\swagger.yaml)
- [swagger.yaml（故障服务）](file://api-doc\swagger\das-fault-server\swagger.yaml)
- [swagger.yaml（图服务）](file://api-doc\swagger\das-graph-server\swagger.yaml)

## 依赖关系分析
- 控制器与服务层解耦：Controller通过Service工厂获取业务服务实例
- 数据持久化：各服务内部通过store/repository访问数据库
- 消息中间件：NATS用于跨服务事件驱动（如配置变更、监控上报等）
- HTTP客户端：服务间调用使用HTTP+JSON，统一超时与连接池配置

```mermaid
classDiagram
class AcqNodeController {
+Add(ctx)
+Update(ctx)
+Delete(ctx)
+BatchDelete(ctx)
+List(ctx)
+Page(ctx)
+ExcelExport(ctx)
+ExcelImport(ctx)
}
class TopoGraphController {
+graphPageQuery(ctx)
+delGraph(ctx)
+batchImport(ctx)
+batchUploadCIMFile(ctx)
+updateModelWithCIMFile(ctx)
+updateModelWithoutCIMFile(ctx)
+batchRegenerate(ctx)
+changeVersion(ctx)
+uploadAndChangeVersion(ctx)
+updateCIMFile(ctx)
+genModel(ctx)
+genModels(ctx)
+batchDownload(ctx)
+inlineGraphSvg(ctx)
+getGraphList(ctx)
+queryGraphInfoByFeeder(ctx)
+bindUsfFileToLedger(ctx)
+generateDedicatedAreaDiagram(ctx)
+generateFeederBalanceDiagram(ctx)
+getGraphInfoByGraphId(ctx)
}
class BalanceConfigController {
+GetConfigByAreaId(ctx)
+SaveConfig(ctx)
+GetLastParam(ctx)
+GetLastNetParam(ctx)
}
class FaultController {
+faultYKCmd(ctx)
}
AcqNodeController --> Service : "依赖注入"
TopoGraphController --> Service : "依赖注入"
BalanceConfigController --> Service : "依赖注入"
FaultController --> Service : "依赖注入"
```

图表来源
- [acq_node_controller.go:20-28](file://internal/das-config-server/controller/acq/acq_node_controller.go#L20-L28)
- [topo_graph.go:56-63](file://internal/das-graph-server/controller/topo_graph.go#L56-L63)
- [banlance_config.go:34-46](file://internal/das-dispatch-server/controller/banlance_config.go#L34-L46)
- [fault_controller.go:19-25](file://internal/das-fault-server/controller/fault_controller.go#L19-L25)

章节来源
- [acq_node_controller.go:20-28](file://internal/das-config-server/controller/acq/acq_node_controller.go#L20-L28)
- [topo_graph.go:56-63](file://internal/das-graph-server/controller/topo_graph.go#L56-L63)
- [banlance_config.go:34-46](file://internal/das-dispatch-server/controller/banlance_config.go#L34-L46)
- [fault_controller.go:19-25](file://internal/das-fault-server/controller/fault_controller.go#L19-L25)

## 性能与可用性
- 连接池与超时
  - 服务间HTTP调用默认超时30秒，最大空闲连接数与每主机最大空闲连接可配置
- 异步任务
  - 批量模型生成等耗时操作采用后台任务，避免阻塞请求
- 分页与导出
  - 分页查询减少单次负载；Excel导出支持大数据量导出
- 消息中间件
  - NATS用于轻量级高吞吐消息传递，适合监控与日志类消息

章节来源
- [readme.md:15-29](file://readme.md#L15-L29)
- [topo_graph.go:250-262](file://internal/das-graph-server/controller/topo_graph.go#L250-L262)

## 故障排查指南
- 常见错误
  - 参数校验失败：检查必填参数与类型
  - 绑定失败：确认请求体结构与Content-Type
  - 资源不存在：核对ID与版本
- 日志与追踪
  - 控制器层记录关键步骤日志
  - 使用统一错误码与消息便于前端提示
- 重试与幂等
  - 对批量导入/导出与模型生成等操作实现幂等性
  - 失败时记录错误原因与上下文

章节来源
- [topo_graph.go:74-87](file://internal/das-graph-server/controller/topo_graph.go#L74-L87)
- [acq_node_controller.go:152-178](file://internal/das-config-server/controller/acq/acq_node_controller.go#L152-L178)

## 部署与运维示例
- 服务间HTTP调用配置
  - 通过配置文件指定服务地址与环境变量
  - 示例：client.das-graph-server.http.base-path
- 数据库初始化
  - 混合模式：AutoMigration建表 + SQL Migration插入初始数据
  - 配置项：auto-migrate、sql-migrate
- NATS消息中间件
  - 配置url、username、password、server-name、queue-group
  - 消费者注册与发布消息最佳实践

章节来源
- [readme.md:31-54](file://readme.md#L31-L54)
- [readme.md:82-118](file://readme.md#L82-L118)
- [readme.md:254-387](file://readme.md#L254-L387)

## 结论
采集节点管理API围绕配置、拓扑、平衡与故障四大域展开，形成从节点注册、配置下发、拓扑可视到运行期调控与故障处理的闭环。通过统一的HTTP/JSON协议与Swagger文档，配合NATS消息机制与数据库迁移策略，可实现高效、可扩展的采集节点管理体系。