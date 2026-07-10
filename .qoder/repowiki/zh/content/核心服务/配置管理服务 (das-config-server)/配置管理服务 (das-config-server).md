# 配置管理服务 (das-config-server)

<cite>
**本文引用的文件**   
- [cmd/das-config-server/main.go](file://cmd/das-config-server/main.go)
- [internal/das-config-server/app.go](file://internal/das-config-server/app.go)
- [internal/das-config-server/server.go](file://internal/das-config-server/server.go)
- [internal/das-config-server/run.go](file://internal/das-config-server/run.go)
- [internal/das-config-server/router.go](file://internal/das-config-server/router.go)
- [internal/das-config-server/config/config.go](file://internal/das-config-server/config/config.go)
- [internal/das-config-server/service/service.go](file://internal/das-config-server/service/service.go)
- [internal/das-config-server/store/store.go](file://internal/das-config-server/store/store.go)
- [internal/das-config-server/store/repostiory.go](file://internal/das-config-server/store/repostiory.go)
- [internal/das-config-server/store/acq_repository.go](file://internal/das-config-server/store/acq_repository.go)
- [internal/das-config-server/controller/equipment_controller.go](file://internal/das-config-server/controller/equipment_controller.go)
- [internal/das-config-server/controller/station_controller.go](file://internal/das-config-server/controller/station_controller.go)
- [internal/das-config-server/controller/region_controller.go](file://internal/das-config-server/controller/region_controller.go)
- [internal/das-config-server/controller/subregion_controller.go](file://internal/das-config-server/controller/subregion_controller.go)
</cite>

## 目录
1. [简介](#简介)
2. [项目结构](#项目结构)
3. [核心组件](#核心组件)
4. [架构总览](#架构总览)
5. [详细组件分析](#详细组件分析)
6. [依赖关系分析](#依赖关系分析)
7. [性能与优化建议](#性能与优化建议)
8. [故障排查指南](#故障排查指南)
9. [结论](#结论)
10. [附录：API 参考与集成示例](#附录api-参考与集成示例)

## 简介
配置管理服务（das-config-server）是 DAS-Go 系统的核心配置中心，承担 SCADA 数据采集管理、设备台账维护、告警规则配置与基础数据管理等职责。服务提供统一的 RESTful API，支撑上层业务对“设备-厂站-区域-采集点-告警”等配置数据的增删改查与批量操作，并通过消息总线（MQTT/NATS/RocketMQ）与外部系统协同。

## 项目结构
- 启动入口位于 cmd/das-config-server/main.go，负责创建应用并调用 Run。
- 应用初始化在 internal/das-config-server/app.go 中完成，包括日志、数据库迁移、Redis、NATS、MQTT、ControlService 单例等基础设施的初始化。
- 服务生命周期与 HTTP 服务器在 server.go 中定义，包含路由注册、定时任务、优雅关停等。
- 路由统一在 router.go 中安装，按功能域划分 Controller 组。
- Service 层聚合各业务领域接口，通过 store.Factory 暴露 Repository 访问能力。
- Store 层定义仓库接口，Repository 实现具体数据访问。

```mermaid
graph TB
A["main.go<br/>应用入口"] --> B["app.go<br/>初始化与运行"]
B --> C["server.go<br/>HTTP服务/生命周期"]
C --> D["router.go<br/>路由与中间件"]
D --> E["controller/*<br/>设备/厂站/区域/SCADA/告警等"]
E --> F["service/service.go<br/>业务编排"]
F --> G["store/store.go<br/>仓储工厂接口"]
G --> H["store/repostiory.go<br/>仓储接口定义"]
G --> I["store/acq_repository.go<br/>采集仓储接口定义"]
```

图示来源
- [cmd/das-config-server/main.go:14-16](file://cmd/das-config-server/main.go#L14-L16)
- [internal/das-config-server/app.go:58-114](file://internal/das-config-server/app.go#L58-L114)
- [internal/das-config-server/server.go:85-117](file://internal/das-config-server/server.go#L85-L117)
- [internal/das-config-server/router.go:29-113](file://internal/das-config-server/router.go#L29-L113)
- [internal/das-config-server/service/service.go:29-38](file://internal/das-config-server/service/service.go#L29-L38)
- [internal/das-config-server/store/store.go:9-71](file://internal/das-config-server/store/store.go#L9-L71)
- [internal/das-config-server/store/repostiory.go:78-132](file://internal/das-config-server/store/repostiory.go#L78-L132)
- [internal/das-config-server/store/acq_repository.go:18-181](file://internal/das-config-server/store/acq_repository.go#L18-L181)

章节来源
- [cmd/das-config-server/main.go:14-16](file://cmd/das-config-server/main.go#L14-L16)
- [internal/das-config-server/app.go:58-114](file://internal/das-config-server/app.go#L58-L114)
- [internal/das-config-server/server.go:85-117](file://internal/das-config-server/server.go#L85-L117)
- [internal/das-config-server/router.go:29-113](file://internal/das-config-server/router.go#L29-L113)
- [internal/das-config-server/service/service.go:29-38](file://internal/das-config-server/service/service.go#L29-L38)
- [internal/das-config-server/store/store.go:9-71](file://internal/das-config-server/store/store.go#L9-L71)
- [internal/das-config-server/store/repostiory.go:78-132](file://internal/das-config-server/store/repostiory.go#L78-L132)
- [internal/das-config-server/store/acq_repository.go:18-181](file://internal/das-config-server/store/acq_repository.go#L18-L181)

## 核心组件
- 应用与生命周期
  - NewApp 构建应用实例，run 完成日志、多数据源、迁移、Redis、NATS、MQTT、ControlService 初始化后，调用 Run 启动 HTTP 服务。
  - createAPIServer 组装通用 API Server、业务 Service、定时任务管理器；PrepareRun 注册路由、监听器与关停回调；Run 启动服务。
- 路由与中间件
  - 统一安装中间件（链路追踪、请求上下文），并按模块安装控制器路由（设备、厂站、区域、SCADA、告警、查询、控制等）。
- Service 层
  - service.NewService 聚合 store 与 acqStore、消息客户端，并提供各业务领域 Service 的获取方法（如 EquipmentService、StationService、ScadaYcService 等）。
- Store/Repository 层
  - store.Factory 作为仓储工厂，提供各类实体 Repository 的访问入口；repostiory.go 与 acq_repository.go 分别定义主库与采集库的仓储接口。

章节来源
- [internal/das-config-server/app.go:58-114](file://internal/das-config-server/app.go#L58-L114)
- [internal/das-config-server/server.go:40-117](file://internal/das-config-server/server.go#L40-L117)
- [internal/das-config-server/router.go:29-113](file://internal/das-config-server/router.go#L29-L113)
- [internal/das-config-server/service/service.go:29-38](file://internal/das-config-server/service/service.go#L29-L38)
- [internal/das-config-server/store/store.go:9-71](file://internal/das-config-server/store/store.go#L9-L71)
- [internal/das-config-server/store/repostiory.go:78-132](file://internal/das-config-server/store/repostiory.go#L78-L132)
- [internal/das-config-server/store/acq_repository.go:18-181](file://internal/das-config-server/store/acq_repository.go#L18-L181)

## 架构总览
配置管理服务采用分层架构：Controller -> Service -> Store(Factory) -> Repository -> Database/MQ。同时集成链路追踪、定时任务、配置版本监听、消息订阅/发布等横切能力。

```mermaid
sequenceDiagram
participant Client as "客户端"
participant Router as "Gin路由"
participant Ctrl as "设备控制器"
participant Svc as "设备服务"
participant Repo as "设备仓储"
participant DB as "数据库"
Client->>Router : POST /config/base/equipment/add
Router->>Ctrl : 解析参数/校验
Ctrl->>Svc : Add(equipmentEntity)
Svc->>Repo : Add(entity)
Repo->>DB : INSERT/UPDATE
DB-->>Repo : 结果
Repo-->>Svc : 成功/失败
Svc-->>Ctrl : 返回结果
Ctrl-->>Client : JSON响应
```

图示来源
- [internal/das-config-server/router.go:29-113](file://internal/das-config-server/router.go#L29-L113)
- [internal/das-config-server/controller/equipment_controller.go:22-95](file://internal/das-config-server/controller/equipment_controller.go#L22-L95)
- [internal/das-config-server/service/service.go:46-48](file://internal/das-config-server/service/service.go#L46-L48)
- [internal/das-config-server/store/repostiory.go:88-132](file://internal/das-config-server/store/repostiory.go#L88-L132)

## 详细组件分析

### 设备管理（Equipment）
- 职责
  - 设备台账的增删改查、分页、批量更新、导入导出、子设备树查询、克隆、按类型/MRID 列表查询等。
- 关键端点（节选）
  - POST /config/base/equipment/add
  - POST /config/base/equipment/updateEquipment
  - DELETE /config/base/equipment/delete
  - POST /config/base/equipment/batchDelete
  - GET /config/base/equipment/pageOneNew
  - GET /config/base/equipment/getChildren
  - GET /config/base/equipment/excelExportOne
- 处理流程
  - 控制器绑定请求体/查询参数，调用 Service 执行业务逻辑，Service 通过 Repository 访问数据库，必要时触发缓存或消息通知。
- 错误处理
  - 使用统一响应封装，参数校验失败返回业务错误码，数据库异常返回对应错误码。

```mermaid
flowchart TD
Start(["进入 Add"]) --> Bind["绑定JSON到设备实体"]
Bind --> Valid{"参数有效?"}
Valid --> |否| Err["返回绑定错误"]
Valid --> |是| CallSvc["调用设备服务Add"]
CallSvc --> RepoCall["仓储层写入数据库"]
RepoCall --> Result{"写入成功?"}
Result --> |否| ErrDb["返回数据库错误"]
Result --> |是| Ok["返回成功"]
```

图示来源
- [internal/das-config-server/controller/equipment_controller.go:83-95](file://internal/das-config-server/controller/equipment_controller.go#L83-L95)
- [internal/das-config-server/service/service.go:46-48](file://internal/das-config-server/service/service.go#L46-L48)
- [internal/das-config-server/store/repostiory.go:88-132](file://internal/das-config-server/store/repostiory.go#L88-L132)

章节来源
- [internal/das-config-server/controller/equipment_controller.go:22-95](file://internal/das-config-server/controller/equipment_controller.go#L22-L95)
- [internal/das-config-server/service/service.go:46-48](file://internal/das-config-server/service/service.go#L46-L48)
- [internal/das-config-server/store/repostiory.go:88-132](file://internal/das-config-server/store/repostiory.go#L88-L132)

### 厂站管理（Station）
- 职责
  - 变电站的增删改查、分页、按区域筛选、Excel 导入导出。
- 关键端点（节选）
  - POST /config/base/station/add
  - PATCH /config/base/station/update
  - DELETE /config/base/station/delete
  - POST /config/base/station/batchDelete
  - POST /config/base/station/page
  - GET /config/base/station/excelExport
  - POST /config/base/station/excelImport
- 处理流程
  - 控制器接收表单/JSON，调用 Service 进行持久化或批量操作，Excel 导入通过工具类解析为实体集合后批量保存。

章节来源
- [internal/das-config-server/controller/station_controller.go:21-103](file://internal/das-config-server/controller/station_controller.go#L21-L103)
- [internal/das-config-server/controller/station_controller.go:226-335](file://internal/das-config-server/controller/station_controller.go#L226-L335)
- [internal/das-config-server/service/service.go:57-59](file://internal/das-config-server/service/service.go#L57-L59)
- [internal/das-config-server/store/repostiory.go:164-178](file://internal/das-config-server/store/repostiory.go#L164-L178)

### 区域管理（Region/Subregion）
- 职责
  - 区域与子区域的层级管理、路径查询、树形导航、批量删除、分页与条件查询。
- 关键端点（节选）
  - Region: POST /config/base/region/add, PATCH /config/base/region/update, DELETE /config/base/region/delete, POST /config/base/region/batchDelete, GET /config/base/region/list, GET /config/base/region/page
  - Subregion: GET /config/base/subregion/getSubregionTree, GET /config/tree/base/getRouteByMrid, POST /config/tree/base/getRouteByEquipmentMrid
- 处理流程
  - 控制器根据查询条件构造 DTO，调用 Service 执行复杂查询（含树构建、路径拼接），返回结构化 VO。

章节来源
- [internal/das-config-server/controller/region_controller.go:26-105](file://internal/das-config-server/controller/region_controller.go#L26-L105)
- [internal/das-config-server/controller/subregion_controller.go:27-54](file://internal/das-config-server/controller/subregion_controller.go#L27-L54)
- [internal/das-config-server/controller/subregion_controller.go:247-283](file://internal/das-config-server/controller/subregion_controller.go#L247-L283)
- [internal/das-config-server/service/service.go:61-67](file://internal/das-config-server/service/service.go#L61-L67)
- [internal/das-config-server/store/repostiory.go:180-209](file://internal/das-config-server/store/repostiory.go#L180-L209)

### SCADA 数据采集管理
- 职责
  - 遥测(YC)、遥信(YX)、遥控(YK)、定值(Set)、动态(Dd)等采集点的类型、词表、配置与告警规则管理。
- 关键端点（节选）
  - 类型与词表：/config/scada/yctype/*, /config/scada/yxtype/*, /config/scada/yktype/*, /config/scada/ycglossary/*, /config/scada/yxglossary/*
  - 配置与告警：/config/scada/yc/*, /config/scada/yx/*, /config/scada/yk/*, /config/scada/set/*, /config/scada/dd/*, /config/scada/ycalarm/*, /config/scada/yxalarm/*
- 处理流程
  - 控制器接收配置对象，Service 进行一致性校验、关联检查，Repository 执行批量插入/更新，必要时刷新缓存或推送变更事件。

章节来源
- [internal/das-config-server/router.go:45-58](file://internal/das-config-server/router.go#L45-L58)
- [internal/das-config-server/service/service.go:109-165](file://internal/das-config-server/service/service.go#L109-L165)
- [internal/das-config-server/store/repostiory.go:357-604](file://internal/das-config-server/store/repostiory.go#L357-L604)

### 采集子系统（ACQ）
- 职责
  - RTU、通道、节点、协议、系统表以及 YC/YX/YK/Set/Dd 等采集点的主从库仓储访问。
- 关键仓储接口（节选）
  - AcqRtuRepository、AcqCchRepository、AcqNodeRepository、AcqProtocolRepository、AcqSysTableRepository
  - AcqYcRepository、AcqYxRepository、AcqYkRepository、AcqSetRepository、AcqDdRepository
- 典型操作
  - 分页查询、批量新增/更新、前缀批量更新、级联删除、按 RTU 维度查询等。

章节来源
- [internal/das-config-server/store/acq_repository.go:18-181](file://internal/das-config-server/store/acq_repository.go#L18-L181)
- [internal/das-config-server/router.go:101-111](file://internal/das-config-server/router.go#L101-L111)

### 告警规则与统计
- 职责
  - 历史告警、环形告警、智能告警规则、频繁告警、告警统计 VO 等配置与查询。
- 关键仓储接口（节选）
  - HistoryAlarmRepository、RingAlarmRepository、IntelligentAlarmRuleRepository、FrequentAlarmRepository、AlarmStatisticVORepository
- 典型操作
  - 分页查询、按时间范围统计、批量保存/更新、确认/恢复等操作。

章节来源
- [internal/das-config-server/store/repostiory.go:624-700](file://internal/das-config-server/store/repostiory.go#L624-L700)
- [internal/das-config-server/service/service.go:232-250](file://internal/das-config-server/service/service.go#L232-L250)

## 依赖关系分析
- 组件耦合
  - Controller 仅依赖 Service 接口，Service 通过 Factory 解耦具体 Repository 实现，降低耦合度。
  - Store 层以接口形式暴露所有仓储能力，便于测试替换与扩展。
- 外部依赖
  - 数据库：通过 GORM 工厂访问，支持自动迁移。
  - Redis：用于 ControlService 单例与缓存。
  - 消息：NATS、MQTT、RocketMQ（可选）用于异步事件与远程控制。
- 潜在循环依赖
  - 当前结构清晰，未发现直接循环引用；若新增跨领域 Service 调用需谨慎设计接口边界。

```mermaid
classDiagram
class Service {
+EquipmentService()
+StationService()
+RegionService()
+SubregionService()
+ScadaYcService()
+HistoryAlarmService()
+...
}
class StoreFactory {
+EquipmentRepository()
+StationRepository()
+ScadaYcRepository()
+...
}
class EquipmentRepository
class StationRepository
class ScadaYcRepository
Service --> StoreFactory : "依赖"
StoreFactory --> EquipmentRepository : "提供"
StoreFactory --> StationRepository : "提供"
StoreFactory --> ScadaYcRepository : "提供"
```

图示来源
- [internal/das-config-server/service/service.go:29-38](file://internal/das-config-server/service/service.go#L29-L38)
- [internal/das-config-server/store/store.go:9-71](file://internal/das-config-server/store/store.go#L9-L71)
- [internal/das-config-server/store/repostiory.go:88-132](file://internal/das-config-server/store/repostiory.go#L88-L132)
- [internal/das-config-server/store/repostiory.go:164-178](file://internal/das-config-server/store/repostiory.go#L164-L178)
- [internal/das-config-server/store/repostiory.go:540-553](file://internal/das-config-server/store/repostiory.go#L540-L553)

章节来源
- [internal/das-config-server/service/service.go:29-38](file://internal/das-config-server/service/service.go#L29-L38)
- [internal/das-config-server/store/store.go:9-71](file://internal/das-config-server/store/store.go#L9-L71)
- [internal/das-config-server/store/repostiory.go:88-132](file://internal/das-config-server/store/repostiory.go#L88-L132)

## 性能与优化建议
- 数据库
  - 合理使用分页与索引，避免全表扫描；批量操作优先使用 SaveOrUpdateBatch。
  - 复杂查询尽量下推到数据库层，减少内存中拼装。
- 缓存
  - 热点字典与常量数据可引入 Redis 缓存，配合配置版本监听机制实现热更新。
- 并发与事务
  - 写操作涉及多表时，使用 WithTransaction 包裹，保证一致性。
- 消息队列
  - 异步场景使用 MQ 削峰填谷，注意幂等与重试策略。
- 监控
  - 启用 SkyWalking 链路追踪，结合中间件记录耗时与错误率。

[本节为通用指导，不直接分析具体文件]

## 故障排查指南
- 启动阶段
  - 检查日志初始化、数据库连接、Redis、NATS、MQTT 配置是否正确；关注迁移是否成功。
- 路由与中间件
  - 确认路由已安装，Swagger 文档可访问；链路追踪中间件是否生效。
- 业务错误
  - 统一响应中包含错误码与消息，定位到具体 Controller/Service 方法。
- 数据一致性与事务
  - 批量更新失败时，检查事务回滚与错误码；必要时查看仓储层 SQL 日志。

章节来源
- [internal/das-config-server/app.go:58-114](file://internal/das-config-server/app.go#L58-L114)
- [internal/das-config-server/server.go:85-117](file://internal/das-config-server/server.go#L85-L117)
- [internal/das-config-server/router.go:115-131](file://internal/das-config-server/router.go#L115-L131)

## 结论
配置管理服务通过清晰的层次划分与接口抽象，实现了设备台账、SCADA 采集点、告警规则与基础数据的集中化管理。借助消息总线与配置版本监听，服务具备良好的可扩展性与实时性。建议在后续迭代中持续完善监控指标、错误码规范与性能调优策略。

[本节为总结性内容，不直接分析具体文件]

## 附录：API 参考与集成示例
- 设备管理（节选）
  - POST /config/base/equipment/add
  - POST /config/base/equipment/updateEquipment
  - DELETE /config/base/equipment/delete
  - POST /config/base/equipment/batchDelete
  - GET /config/base/equipment/pageOneNew
  - GET /config/base/equipment/getChildren
  - GET /config/base/equipment/excelExportOne
- 厂站管理（节选）
  - POST /config/base/station/add
  - PATCH /config/base/station/update
  - DELETE /config/base/station/delete
  - POST /config/base/station/batchDelete
  - POST /config/base/station/page
  - GET /config/base/station/excelExport
  - POST /config/base/station/excelImport
- 区域管理（节选）
  - POST /config/base/region/add
  - PATCH /config/base/region/update
  - DELETE /config/base/region/delete
  - POST /config/base/region/batchDelete
  - GET /config/base/region/list
  - GET /config/base/region/page
  - GET /config/base/subregion/getSubregionTree
  - GET /config/tree/base/getRouteByMrid
  - POST /config/tree/base/getRouteByEquipmentMrid
- SCADA 采集点（节选）
  - /config/scada/yctype/*, /config/scada/yxtype/*, /config/scada/yktype/*
  - /config/scada/ycglossary/*, /config/scada/yxglossary/*
  - /config/scada/yc/*, /config/scada/yx/*, /config/scada/yk/*, /config/scada/set/*, /config/scada/dd/*
  - /config/scada/ycalarm/*, /config/scada/yxalarm/*
- ACQ 采集（节选）
  - /config/acq/yx/*, /config/acq/yc/*, /config/acq/yk/*, /config/acq/set/*, /config/acq/dd/*
  - /config/acq/channel/*, /config/acq/node/*, /config/acq/protocol/*, /config/acq/sysTable/*

章节来源
- [internal/das-config-server/controller/equipment_controller.go:22-95](file://internal/das-config-server/controller/equipment_controller.go#L22-L95)
- [internal/das-config-server/controller/station_controller.go:21-103](file://internal/das-config-server/controller/station_controller.go#L21-L103)
- [internal/das-config-server/controller/region_controller.go:26-105](file://internal/das-config-server/controller/region_controller.go#L26-L105)
- [internal/das-config-server/controller/subregion_controller.go:27-54](file://internal/das-config-server/controller/subregion_controller.go#L27-L54)
- [internal/das-config-server/router.go:45-111](file://internal/das-config-server/router.go#L45-L111)