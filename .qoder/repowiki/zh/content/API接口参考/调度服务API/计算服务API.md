# 计算服务API

<cite>
**本文引用的文件**   
- [calculation_service.go](file://internal/das-dispatch-server/service/calculation_service.go)
- [calculation.go](file://internal/das-dispatch-server/api/calculation.go)
- [calculate_response.go](file://internal/das-dispatch-server/api/calculate_response.go)
- [simulation_log_controller.go](file://internal/das-dispatch-server/controller/simulation_log_controller.go)
- [simulation_log_service.go](file://internal/das-dispatch-server/service/simulation_log_service.go)
- [swagger.yaml](file://api-doc\swagger\das-dispatch-server\swagger.yaml)
- [simple_connection_pool.go](file://internal/das-config-server/utils/simple_connection_pool.go)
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
10. [附录](#附录)

## 简介
本文件面向DAS-Go调度服务的通用计算能力，聚焦于潮流计算、短路计算与稳定性分析等电力系统计算任务的接口定义与使用流程。文档覆盖以下要点：
- 计算任务提交、参数配置、进度监控与结果获取的完整流程
- 批量计算与并行处理的接口支持建议
- 计算引擎扩展机制与自定义算法集成方式
- 计算性能优化建议与故障恢复策略

说明：
- 当前仓库已实现“潮流仿真计算”相关服务与控制器；“短路计算”“稳定性分析”在代码中尚未暴露独立接口，本文给出概念性设计与接入建议。
- 所有接口调用采用HTTP+JSON方式，统一响应格式见Swagger定义。

## 项目结构
与计算服务相关的核心位置如下：
- API层（请求/响应DTO）：internal/das-dispatch-server/api
- 控制器层（HTTP路由）：internal/das-dispatch-server/controller
- 服务层（业务编排）：internal/das-dispatch-server/service
- Swagger文档：api-doc/swagger/das-dispatch-server

```mermaid
graph TB
Client["客户端"] --> Ctl["仿真记录控制器<br/>/simulation/log/*"]
Ctl --> Svc["仿真日志服务<br/>SimulationLogService"]
Svc --> CalcSvc["潮流计算服务<br/>CalculationService"]
CalcSvc --> ExtCalc["外部潮流计算引擎<br/>HTTP POST"]
Svc --> Yfk["云辅控适配器服务<br/>IYfkAdapterService"]
Svc --> Repo["仿真日志仓储<br/>SimulationLogRepository"]
```

图表来源
- [simulation_log_controller.go:18-27](file://internal/das-dispatch-server/controller/simulation_log_controller.go#L18-L27)
- [simulation_log_service.go:37-51](file://internal/das-dispatch-server/service/simulation_log_service.go#L37-L51)
- [calculation_service.go:18-43](file://internal/das-dispatch-server/service/calculation_service.go#L18-L43)
- [swagger.yaml:657-800](file://api-doc\swagger\das-dispatch-server\swagger.yaml#L657-L800)

章节来源
- [simulation_log_controller.go:18-27](file://internal/das-dispatch-server/controller/simulation_log_controller.go#L18-L27)
- [swagger.yaml:657-800](file://api-doc\swagger\das-dispatch-server\swagger.yaml#L657-L800)

## 核心组件
- 潮流计算服务 CalculationService
  - 提供潮流仿真计算与优化潮流计算的接口定义与实现
  - 负责将图形拓扑与设备参数转换为计算引擎所需的数据模型，并调用外部计算引擎
- 仿真日志服务 SimulationLogService
  - 封装“保存STAGE/RESULT仿真日志”的业务流程
  - 协调实时数据查询、潮流计算、结果持久化与统计
- 控制器层
  - 提供REST接口用于保存仿真日志、分页查询、统计汇总等
- API DTO
  - 定义计算请求/响应结构体，包括电网节点、线路、变压器、开关、负荷、储能等元素及连接关系

章节来源
- [calculation_service.go:18-43](file://internal/das-dispatch-server/service/calculation_service.go#L18-L43)
- [simulation_log_service.go:16-51](file://internal/das-dispatch-server/service/simulation_log_service.go#L16-L51)
- [calculation.go:1-90](file://internal/das-dispatch-server/api/calculation.go#L1-L90)
- [calculate_response.go:18-64](file://internal/das-dispatch-server/api/calculate_response.go#L18-L64)

## 架构总览
计算服务整体采用分层架构：Controller -> Service -> Repository/External HTTP。潮流计算通过HTTP调用外部引擎，仿真日志服务负责数据准备、结果组装与落库。

```mermaid
sequenceDiagram
participant C as "客户端"
participant Ctrl as "仿真记录控制器"
participant Svc as "仿真日志服务"
participant Yfk as "云辅控适配器服务"
participant Calc as "潮流计算服务"
participant Ext as "外部潮流计算引擎"
participant Repo as "仿真日志仓储"
C->>Ctrl : POST /simulation/log/saveSimulationLogPlus
Ctrl->>Svc : SaveSimulationLogPlus(mockLineBalanceVO)
Svc->>Repo : 查询已有STAGE记录
Svc->>Yfk : 查询设备列表/额定值
Svc->>Svc : 组装CalcReqDTO(含GraphId, 变压器P/Q)
Svc->>Calc : CalcPowerFlow(calcReqDTO)
Calc->>Ext : HTTP POST 计算请求
Ext-->>Calc : 返回计算结果
Calc-->>Svc : CalcItemRespDTO
Svc->>Svc : 构建RESULT类型仿真日志
Svc->>Repo : 批量保存RESULT记录
Svc-->>Ctrl : 成功
Ctrl-->>C : ApiResult
```

图表来源
- [simulation_log_controller.go:183-206](file://internal/das-dispatch-server/controller/simulation_log_controller.go#L183-L206)
- [simulation_log_service.go:302-440](file://internal/das-dispatch-server/service/simulation_log_service.go#L302-L440)
- [calculation_service.go:393-440](file://internal/das-dispatch-server/service/calculation_service.go#L393-L440)

## 详细组件分析

### 潮流计算服务（CalculationService）
职责
- 接收图形ID与变压器参数，构建电网拓扑与设备属性
- 调用外部潮流计算引擎，返回标准化结果
- 对结果进行筛选与映射，仅输出开关与变压器相关项

关键方法
- CalcPowerFlow(ctx, calcReqDTO)
- CalcOptPowerFlow(ctx, calcReqDTO)
- calc(ctx, req)：内部HTTP调用外部引擎

数据模型
- CalculationReqDTO/Property/Relation：描述电网节点、线路、变压器、开关、负荷、储能及其连接关系

```mermaid
classDiagram
class CalculationService {
+CalcPowerFlow(ctx, calcReqDTO) CalcItemRespDTO
+CalcOptPowerFlow(ctx, calcReqDTO) CalcItemRespDTO
-queryRelationShipByGraphId(ctx, graphId) (nodeMap, adjMap)
-calc(ctx, req) CalcItemRespDTO
}
class CalculationReqDTO {
+Property CalculationPropertyDTO
+Relation map[string]*CalculationRelationDTO
}
class CalculationPropertyDTO {
+Grid []*CalculationGridDTO
+Bus []*CalculationBusDTO
+SwitchX []*CalculationSwitchDTO
+Line []*CalculationLineDTO
+Transformer []*CalculationTransformerDTO
+Load []*CalculationLoadDTO
+Storage []*CalculationStorageDTO
}
class CalculationRelationDTO {
+From string
+To string
}
CalculationService --> CalculationReqDTO : "构造/解析"
```

图表来源
- [calculation_service.go:18-43](file://internal/das-dispatch-server/service/calculation_service.go#L18-L43)
- [calculation.go:1-90](file://internal/das-dispatch-server/api/calculation.go#L1-L90)

章节来源
- [calculation_service.go:45-375](file://internal/das-dispatch-server/service/calculation_service.go#L45-L375)
- [calculation.go:1-90](file://internal/das-dispatch-server/api/calculation.go#L1-L90)

### 仿真日志服务（SimulationLogService）
职责
- 保存STAGE/RESULT两类仿真日志
- 从云辅控适配器查询设备与实时数据，组装计算参数
- 调用潮流计算服务，生成仿真日志并批量落库
- 提供分页查询与统计接口

关键方法
- SaveSimulationLog(ctx, graphId, feederId, mockId)
- SaveSimulationLogPlus(ctx, mockLineBalanceVO)
- QuerySimulationLogPage(...)
- QueryStatisticsLog(...)

```mermaid
flowchart TD
Start(["进入SaveSimulationLogPlus"]) --> LoadStage["查询已有STAGE记录"]
LoadStage --> QueryEquip["查询设备列表与额定值"]
QueryEquip --> BuildReq["组装CalcReqDTO(含GraphId, P/Q)"]
BuildReq --> CallCalc["调用CalculationService.CalcPowerFlow"]
CallCalc --> HasResult{"是否返回结果?"}
HasResult --> |否| ReturnErr["返回错误"]
HasResult --> |是| BuildLogs["构建RESULT类型仿真日志"]
BuildLogs --> SaveBatch["批量保存RESULT记录"]
SaveBatch --> End(["完成"])
```

图表来源
- [simulation_log_service.go:302-440](file://internal/das-dispatch-server/service/simulation_log_service.go#L302-L440)
- [simulation_log_service.go:53-155](file://internal/das-dispatch-server/service/simulation_log_service.go#L53-L155)

章节来源
- [simulation_log_service.go:37-51](file://internal/das-dispatch-server/service/simulation_log_service.go#L37-L51)
- [simulation_log_service.go:302-440](file://internal/das-dispatch-server/service/simulation_log_service.go#L302-L440)
- [simulation_log_service.go:578-733](file://internal/das-dispatch-server/service/simulation_log_service.go#L578-L733)

### 控制器层（仿真记录）
职责
- 注册仿真日志相关HTTP路由
- 校验入参、绑定JSON、调用服务层并返回统一响应

主要路由
- GET /simulation/log/getSimulationLogList
- GET /simulation/log/querySimulationLogPage
- GET /simulation/log/querySimulationAssessPage
- GET /simulation/log/saveSimulationLog
- POST /simulation/log/saveSimulationLogPlus
- GET /simulation/log/queryStatisticsLog

章节来源
- [simulation_log_controller.go:18-27](file://internal/das-dispatch-server/controller/simulation_log_controller.go#L18-L27)
- [simulation_log_controller.go:183-206](file://internal/das-dispatch-server/controller/simulation_log_controller.go#L183-L206)
- [swagger.yaml:657-800](file://api-doc\swagger\das-dispatch-server\swagger.yaml#L657-L800)

### 接口定义与数据结构
- 计算请求/响应DTO
  - CalculationReqDTO、CalculationPropertyDTO、CalculationRelationDTO
  - 包含外部电网、母线、开关、线路、变压器、负荷、储能等元素
- 计算响应
  - CalculateResponse、SwitchEquipmentStatus、BalanceManageVO等
- Swagger定义
  - 统一响应结构 response.ApiResult
  - 仿真日志相关分页与统计结构

章节来源
- [calculation.go:1-90](file://internal/das-dispatch-server/api/calculation.go#L1-L90)
- [calculate_response.go:18-64](file://internal/das-dispatch-server/api/calculate_response.go#L18-L64)
- [swagger.yaml:641-654](file://api-doc\swagger\das-dispatch-server\swagger.yaml#L641-L654)

## 依赖关系分析
- 控制器依赖服务层
- 仿真日志服务依赖：
  - 云辅控适配器服务（设备与实时数据）
  - 潮流计算服务（外部引擎HTTP调用）
  - 仿真日志仓储（批量写入）
- 潮流计算服务依赖：
  - 馈线阻抗仓储（可选）
  - Redis（读取出线开关电压）
  - 外部潮流计算引擎（HTTP）

```mermaid
graph LR
Ctrl["仿真记录控制器"] --> Svc["仿真日志服务"]
Svc --> Yfk["云辅控适配器服务"]
Svc --> Repo["仿真日志仓储"]
Svc --> Calc["潮流计算服务"]
Calc --> Imp["馈线阻抗仓储"]
Calc --> Redis["Redis"]
Calc --> Ext["外部潮流计算引擎(HTTP)"]
```

图表来源
- [simulation_log_controller.go:18-27](file://internal/das-dispatch-server/controller/simulation_log_controller.go#L18-L27)
- [simulation_log_service.go:37-51](file://internal/das-dispatch-server/service/simulation_log_service.go#L37-L51)
- [calculation_service.go:34-43](file://internal/das-dispatch-server/service/calculation_service.go#L34-L43)

章节来源
- [calculation_service.go:34-43](file://internal/das-dispatch-server/service/calculation_service.go#L34-L43)
- [simulation_log_service.go:37-51](file://internal/das-dispatch-server/service/simulation_log_service.go#L37-L51)

## 性能考虑
- 并发与队列
  - 可参考简单线程池实现（带拒绝处理、动态扩缩容、超时等待），用于批量计算任务排队与限流
- 外部调用超时
  - 对外部潮流计算引擎的HTTP调用设置合理超时，避免长尾阻塞
- 批量写入
  - 仿真日志采用批量保存，减少数据库往返开销
- 缓存与预取
  - 提前查询设备额定值与实时数据，减少重复IO
- 幂等与重试
  - 对保存操作设计幂等键（如mockId），失败时可安全重试

章节来源
- [simple_connection_pool.go:195-280](file://internal/das-config-server/utils/simple_connection_pool.go#L195-L280)
- [calculation_service.go:393-440](file://internal/das-dispatch-server/service/calculation_service.go#L393-L440)
- [simulation_log_service.go:424-440](file://internal/das-dispatch-server/service/simulation_log_service.go#L424-L440)

## 故障排查指南
- 外部引擎未配置或不可达
  - 现象：返回空结果或日志提示未配置地址
  - 排查：检查GetCalcUrl配置与网络连通性
- 序列化/反序列化异常
  - 现象：日志打印序列化失败或解析失败
  - 排查：核对请求/响应字段与外部引擎契约一致性
- 非200状态码
  - 现象：外部引擎返回非200
  - 排查：查看状态码与响应体，定位上游错误
- 实时数据缺失
  - 现象：Redis为空导致无法组装参数
  - 排查：确认Redis Key前缀与字段名是否正确
- 批量保存失败
  - 现象：SaveBatch报错
  - 排查：检查数据库连接、事务与约束冲突

章节来源
- [calculation_service.go:393-440](file://internal/das-dispatch-server/service/calculation_service.go#L393-L440)
- [simulation_log_service.go:157-174](file://internal/das-dispatch-server/service/simulation_log_service.go#L157-L174)
- [simulation_log_service.go:424-440](file://internal/das-dispatch-server/service/simulation_log_service.go#L424-L440)

## 结论
- 当前系统已具备完整的潮流仿真计算链路：控制器->仿真日志服务->潮流计算服务->外部引擎，并提供仿真日志的保存、查询与统计能力
- 短路计算与稳定性分析可在现有架构上以相同模式扩展：新增控制器与服务层，复用DTO与统一响应格式，并通过HTTP对接相应引擎
- 建议引入任务队列与批处理机制提升吞吐，完善超时、重试与幂等策略保障稳定性

## 附录

### 接口清单（节选）
- 仿真记录
  - GET /simulation/log/getSimulationLogList
  - GET /simulation/log/querySimulationLogPage
  - GET /simulation/log/querySimulationAssessPage
  - GET /simulation/log/saveSimulationLog
  - POST /simulation/log/saveSimulationLogPlus
  - GET /simulation/log/queryStatisticsLog
- 统一响应
  - response.ApiResult

章节来源
- [swagger.yaml:657-800](file://api-doc\swagger\das-dispatch-server\swagger.yaml#L657-L800)
- [swagger.yaml:641-654](file://api-doc\swagger\das-dispatch-server\swagger.yaml#L641-L654)

### 扩展机制与自定义算法集成建议
- 新增计算类型（如短路、稳定性）
  - 新增Controller路由与方法
  - 新增Service编排逻辑，复用DTO与统一响应
  - 通过HTTP调用对应计算引擎，遵循统一的请求/响应契约
- 任务编排与并行
  - 基于简单线程池实现任务队列与限流，支持拒绝处理与超时等待
  - 对大批量场景采用分片与批量保存
- 可靠性
  - 为外部调用增加超时与重试（指数退避）
  - 为保存操作设计幂等键（如mockId+设备ID+属性名）

章节来源
- [simple_connection_pool.go:195-280](file://internal/das-config-server/utils/simple_connection_pool.go#L195-L280)
- [calculation_service.go:393-440](file://internal/das-dispatch-server/service/calculation_service.go#L393-L440)
- [simulation_log_service.go:424-440](file://internal/das-dispatch-server/service/simulation_log_service.go#L424-L440)