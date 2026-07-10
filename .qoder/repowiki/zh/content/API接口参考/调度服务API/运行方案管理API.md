# 运行方案管理API

<cite>
**本文引用的文件**   
- [run_scheme.go](file://internal/das-dispatch-server/api/run_scheme.go)
- [run_scheme.go](file://internal/das-dispatch-server/controller/run_scheme.go)
- [run_scheme_service.go](file://internal/das-dispatch-server/service/run_scheme_service.go)
- [service.go](file://internal/das-dispatch-server/service/service.go)
- [docs.go](file://api-doc/swagger/das-dispatch-server/docs.go)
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
本文件为DAS-Go调度服务的“运行方案管理”能力提供完整的API接口文档，覆盖运行方案的查询、执行、监控与回滚等全生命周期管理。当前仓库已实现“获取线路运行方案”的查询能力，并预留了YX变位消息发送的调试接口；同时提供了与拓扑服务交互的服务层实现。后续可扩展创建、编辑、版本控制、权限校验、异步执行与进度查询等能力。

## 项目结构
运行方案相关代码位于调度服务模块中，采用分层组织：
- API定义：请求/响应数据结构与枚举
- 控制器：HTTP路由注册与参数校验
- 服务层：业务编排与外部服务调用
- Swagger文档：自动生成接口描述

```mermaid
graph TB
Client["客户端"] --> Ctl["RunSchemeController<br/>控制器"]
Ctl --> Svc["RunSchemeService<br/>服务层"]
Svc --> Graph["拓扑分析服务<br/>TopoAnalysisService"]
Ctl --> Resp["统一响应封装<br/>response.ApiResult"]
```

图表来源
- [run_scheme.go:1-82](file://internal/das-dispatch-server/controller/run_scheme.go#L1-L82)
- [run_scheme_service.go:1-103](file://internal/das-dispatch-server/service/run_scheme_service.go#L1-L103)
- [service.go:136-139](file://internal/das-dispatch-server/service/service.go#L136-L139)

章节来源
- [run_scheme.go:1-82](file://internal/das-dispatch-server/controller/run_scheme.go#L1-L82)
- [run_scheme_service.go:1-103](file://internal/das-dispatch-server/service/run_scheme_service.go#L1-L103)
- [service.go:136-139](file://internal/das-dispatch-server/service/service.go#L136-L139)

## 核心组件
- 控制器：负责路由注册、参数校验、鉴权头读取、错误处理与结果返回
- 服务接口与实现：对外暴露GetRunScheme方法，内部调用拓扑分析服务组装运行方案数据
- DTO与枚举：定义运行方案、线路、设备的数据结构与状态枚举
- 统一响应：所有接口以标准响应体返回

章节来源
- [run_scheme.go:15-61](file://internal/das-dispatch-server/controller/run_scheme.go#L15-L61)
- [run_scheme_service.go:10-103](file://internal/das-dispatch-server/service/run_scheme_service.go#L10-L103)
- [run_scheme.go:1-79](file://internal/das-dispatch-server/api/run_scheme.go#L1-L79)

## 架构总览
运行方案查询流程如下：客户端发起请求，控制器校验参数并提取Authorization头，服务层调用拓扑分析服务获取运行模式，再映射为运行方案DTO返回。

```mermaid
sequenceDiagram
participant U as "客户端"
participant C as "RunSchemeController"
participant S as "RunSchemeService"
participant G as "拓扑分析服务"
participant R as "统一响应"
U->>C : GET /runScheme/getRunScheme?graphId=...
C->>C : 校验graphId非空
C->>C : 从请求头读取Authorization
C->>S : GetRunScheme(ctx, token, graphId)
S->>G : TopoAnalysisService.GetRunMode(graphId)
G-->>S : 返回运行模式数据
S-->>C : 组装RunSchemeDto
C-->>U : response.ApiResult(成功/失败)
```

图表来源
- [run_scheme.go:44-61](file://internal/das-dispatch-server/controller/run_scheme.go#L44-L61)
- [run_scheme_service.go:28-103](file://internal/das-dispatch-server/service/run_scheme_service.go#L28-L103)
- [docs.go:348-379](file://api-doc/swagger/das-dispatch-server/docs.go#L348-L379)

## 详细组件分析

### 接口清单与规范
- 获取线路运行方案
  - 路径与方法：GET /runScheme/getRunScheme
  - 标签：线路运行方案
  - 请求参数（Query）：
    - graphId：字符串，必填，图形ID
  - 请求头：
    - Authorization：字符串，可选，用于鉴权透传
  - 响应体：
    - 统一响应对象 response.ApiResult，包含code、message、data
    - data为RunSchemeDto，包含topoDevices与lines
  - 状态码：
    - 200：成功
    - 400：参数校验失败（如graphId为空）
  - 备注：
    - 该接口在Swagger中已生成文档条目

章节来源
- [run_scheme.go:35-61](file://internal/das-dispatch-server/controller/run_scheme.go#L35-L61)
- [docs.go:348-379](file://api-doc/swagger/das-dispatch-server/docs.go#L348-L379)

### 数据结构定义
- RunSchemeDto
  - topoDevices：[]RunSchemeDevice，图上设备列表
  - lines：[]RunSchemeLine，运行线路列表信息
- RunSchemeLine
  - lineId：线路id
  - lineName：线路名称
  - mainPowerSupplyId：主电源id
  - mainPowerSupplyName：主电源名称
  - invest：投入情况枚举（投入/退出）
  - runMode：运行方式枚举（交流联网/独立运行）
  - devices：[]RunSchemeDevice，运行设备列表信息
- RunSchemeDevice
  - devId：设备id
  - devName：设备名称
  - status：设备状态（0断开，1闭合）
- 枚举
  - InvestEnum：投入、退出
  - RunModeEnum：交流联网、独立运行
- YX变位消息（调试用途）
  - YxChangeMessage：包含code、time、data数组
  - YxChangeItem：mrid、quality、value等字段

章节来源
- [run_scheme.go:1-79](file://internal/das-dispatch-server/api/run_scheme.go#L1-L79)

### 控制器实现要点
- 路由注册：
  - 分组前缀 /runScheme
  - 子路由 GET /getRunScheme
- 参数校验：
  - 校验graphId是否为空，否则返回400错误
- 鉴权透传：
  - 从请求头读取Authorization并传递给服务层
- 错误处理：
  - 使用统一响应封装Fail/OkWithData

章节来源
- [run_scheme.go:20-61](file://internal/das-dispatch-server/controller/run_scheme.go#L20-L61)

### 服务层实现要点
- 接口定义：
  - RunSchemeService.GetRunScheme(ctx, token, graphId) -> *RunSchemeDto, error
- 实现逻辑：
  - 调用拓扑分析服务获取运行模式
  - 将Kgs设备映射为topoDevices
  - 将Xlgd线路映射为lines，并为每条线路填充devices及默认状态
  - 补充“独立运行”线路及其设备状态
  - 设置第一条线路为“投入”状态
- 工厂注入：
  - Service.RunSchemeService() 返回新实例

章节来源
- [run_scheme_service.go:10-103](file://internal/das-dispatch-server/service/run_scheme_service.go#L10-L103)
- [service.go:136-139](file://internal/das-dispatch-server/service/service.go#L136-L139)

### 时序图（YX变位调试接口）
- 路径与方法：POST /pw-operation/yx/manualSetYx
- 请求体：pointId、value
- 行为：构造YX变位消息并通过MQTT发布到指定主题
- 注意：该接口为临时调试用途，生产环境不建议直接暴露

```mermaid
sequenceDiagram
participant U as "客户端"
participant C as "RunSchemeController"
participant M as "MQTT客户端"
U->>C : POST /pw-operation/yx/manualSetYx {pointId,value}
C->>C : 解析JSON并校验
C->>M : Publish("ZNYFK_ACQ_YX/1", payload)
M-->>C : 发送完成
C-->>U : 统一响应(成功/失败)
```

图表来源
- [run_scheme.go:63-81](file://internal/das-dispatch-server/controller/run_scheme.go#L63-L81)

## 依赖分析
- 控制器依赖服务接口，服务实现依赖拓扑分析HTTP客户端
- 服务工厂集中创建各服务实例，便于扩展与替换
- 统一响应与错误码由公共包提供

```mermaid
classDiagram
class RunSchemeController {
+InstallRunSchemeRouter(router)
+GetRunScheme(ctx)
}
class RunSchemeService {
<<interface>>
+GetRunScheme(ctx, token, graphId) *RunSchemeDto
}
class runSchemeService {
+GetRunScheme(ctx, token, graphId) *RunSchemeDto
}
class Service {
+RunSchemeService() RunSchemeService
}
class TopoAnalysisService {
+GetRunMode(graphId)
}
RunSchemeController --> RunSchemeService : "调用"
runSchemeService ..|> RunSchemeService : "实现"
Service --> runSchemeService : "工厂创建"
runSchemeService --> TopoAnalysisService : "HTTP调用"
```

图表来源
- [run_scheme.go:15-33](file://internal/das-dispatch-server/controller/run_scheme.go#L15-L33)
- [run_scheme_service.go:10-26](file://internal/das-dispatch-server/service/run_scheme_service.go#L10-L26)
- [service.go:136-139](file://internal/das-dispatch-server/service/service.go#L136-L139)

章节来源
- [run_scheme.go:15-33](file://internal/das-dispatch-server/controller/run_scheme.go#L15-L33)
- [run_scheme_service.go:10-26](file://internal/das-dispatch-server/service/run_scheme_service.go#L10-L26)
- [service.go:136-139](file://internal/das-dispatch-server/service/service.go#L136-L139)

## 性能考虑
- 拓扑服务调用为同步阻塞，建议在高并发场景下增加缓存或限流策略
- 对lines/devices的映射可考虑批量处理与预分配切片容量，减少内存分配
- 若后续引入异步执行与进度查询，建议使用任务队列与Redis记录任务状态，避免长连接占用

[本节为通用指导，不直接分析具体文件]

## 故障排查指南
- 参数错误（400）：检查graphId是否传入且非空
- 服务加载失败：当MQTT客户端未初始化时，手动YX变位接口会返回业务错误码
- 外部服务异常：拓扑分析服务调用失败时，服务层会向上抛出错误，控制器统一封装返回

章节来源
- [run_scheme.go:44-61](file://internal/das-dispatch-server/controller/run_scheme.go#L44-L61)
- [run_scheme.go:63-81](file://internal/das-dispatch-server/controller/run_scheme.go#L63-L81)

## 结论
当前调度服务已提供“获取线路运行方案”的查询能力，具备清晰的控制器-服务-外部服务分层结构，并支持通过Authorization头进行鉴权透传。后续可在现有基础上扩展创建、编辑、版本控制、权限管理、异步执行与进度查询等能力，以满足运行方案的全生命周期管理需求。

[本节为总结性内容，不直接分析具体文件]

## 附录

### 典型运行场景与最佳实践
- 场景一：按图形ID查询运行方案
  - 步骤：携带Authorization头，调用GET /runScheme/getRunScheme?graphId=xxx
  - 预期：返回包含topoDevices与lines的运行方案数据
- 场景二：调试开关变位（仅开发/测试）
  - 步骤：POST /pw-operation/yx/manualSetYx，提交pointId与value
  - 注意：确保MQTT客户端已初始化，避免业务错误
- 最佳实践
  - 在控制器层严格校验输入参数
  - 在服务层统一处理外部服务异常与重试策略
  - 对敏感操作（如YX变位）增加权限校验与审计日志
  - 对高频查询接口增加缓存层，降低拓扑服务压力

[本节为概念性内容，不直接分析具体文件]