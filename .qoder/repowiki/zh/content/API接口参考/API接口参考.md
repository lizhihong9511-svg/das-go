# API接口参考

<cite>
**本文引用的文件**   
- [readme.md](file://readme.md)
- [REPOWIKI.md](file://REPOWIKI.md)
- [internal/pkg/response/yfk_response.go](file://internal/pkg/response/yfk_response.go)
- [internal/pkg/response/das_response.go](file://internal/pkg/response/das_response.go)
- [internal/pkg/code/code.go](file://internal/pkg/code/code.go)
- [api-doc\swagger\das-config-server\swagger.yaml](file://api-doc/swagger/das-config-server/swagger.yaml)
- [api-doc\swagger\das-graph-server\swagger.yaml](file://api-doc/swagger/das-graph-server/swagger.yaml)
- [api-doc\swagger\das-dispatch-server\swagger.yaml](file://api-doc/swagger/das-dispatch-server/swagger.yaml)
- [api-doc\swagger\das-fault-server\swagger.yaml](file://api-doc/swagger/das-fault-server/swagger.yaml)
- [internal\das-config-server\controller\acq\acq_protocol_controller.go](file://internal/das-config-server/controller/acq/acq_protocol_controller.go)
- [internal\das-config-server\controller\baseType\feeder_type_controller.go](file://internal/das-config-server/controller/baseType/feeder_type_controller.go)
- [internal\das-config-server\controller\baseType\electricity_user_type_controller.go](file://internal/das-config-server/controller/baseType/electricity_user_type_controller.go)
- [internal\das-config-server\controller\scada\scada_yx_type_controller.go](file://internal/das-config-server/controller/scada/scada_yx_type_controller.go)
- [internal\das-config-server\router.go](file://internal/das-config-server/router.go)
- [internal\das-config-server\app.go](file://internal/das-config-server/app.go)
- [internal\das-config-server\server.go](file://internal/das-config-server/server.go)
- [internal\das-graph-server\app.go](file://internal/das-graph-server/app.go)
- [internal\das-dispatch-server\app.go](file://internal/das-dispatch-server/app.go)
- [internal\das-fault-server\server.go](file://internal/das-fault-server/server.go)
- [internal\pkg\httpclient\yuntuclient\yuntuclient.go](file://internal/pkg/httpclient/yuntuclient/yuntuclient.go)
- [internal\pkg\options\feature.go](file://internal/pkg/options/feature.go)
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
本文件为 DAS-Go 系统的完整 API 接口参考，覆盖以下方面：
- RESTful API 端点（HTTP 方法、URL 模式、请求/响应模式、认证与鉴权说明）
- gRPC 服务接口定义与消息格式（当前仓库未包含 .proto 定义，提供接入建议）
- WebSocket 接口（连接处理、消息格式、实时交互模式；当前仓库未实现，提供接入建议）
- 统一错误码规范与响应格式
- API 版本管理与向后兼容性策略
- 请求限流、安全考虑与性能优化建议
- 调用示例、客户端实现指南与调试工具使用
- Swagger 文档的生成与使用方法
- API 测试与集成验证最佳实践

## 项目结构
DAS-Go 采用微服务架构，包含四个独立服务：配置中心服务、图形拓扑服务、调度服务、故障服务。各服务通过 HTTP 进行服务间调用，并使用 NATS/RocketMQ 作为消息中间件，Redis 作为缓存，FalkorDB 用于图数据库。

```mermaid
graph TB
subgraph "外部客户端"
Client["客户端应用"]
end
subgraph "HTTP网关层"
ConfigAPI["das-config-server<br/>REST: /config/*, /acq/*, /scada/*"]
GraphAPI["das-graph-server<br/>REST: /topo/*, /balance/*, /color/*"]
DispatchAPI["das-dispatch-server<br/>REST: /balance/*, /assess/*, /lineBalance/*"]
FaultAPI["das-fault-server<br/>REST: /fault/*, /recovery/*"]
end
subgraph "内部服务调用"
YuntuClient["yuntuclient<br/>HTTP 客户端封装"]
end
subgraph "数据与中间件"
DB["关系型数据库"]
Redis["Redis 缓存"]
Falkor["FalkorDB 图数据库"]
NATS["NATS 消息中间件"]
MQTT["MQTT 物联网协议"]
end
Client --> ConfigAPI
Client --> GraphAPI
Client --> DispatchAPI
Client --> FaultAPI
ConfigAPI --> DB
ConfigAPI --> Redis
ConfigAPI --> NATS
ConfigAPI --> MQTT
GraphAPI --> Falkor
GraphAPI --> Redis
GraphAPI --> NATS
GraphAPI --> MQTT
DispatchAPI --> DB
DispatchAPI --> Redis
DispatchAPI --> NATS
DispatchAPI --> MQTT
FaultAPI --> DB
FaultAPI --> Redis
FaultAPI --> NATS
FaultAPI --> MQTT
ConfigAPI --> YuntuClient
GraphAPI --> YuntuClient
```

图表来源
- [REPOWIKI.md](file://REPOWIKI.md)
- [internal/pkg/httpclient/yuntuclient/yuntuclient.go](file://internal/pkg/httpclient/yuntuclient/yuntuclient.go)

章节来源
- [REPOWIKI.md](file://REPOWIKI.md)
- [readme.md](file://readme.md)

## 核心组件
- 统一响应封装
  - YFK 风格响应：code/msg/data/success/pages/total
  - DAS 风格响应：statusCode/message/data/success
- 错误码体系
  - ErrCode 实现 Coder 接口，绑定业务码与 HTTP 状态码
- 服务启动与路由
  - 各服务在 app.go 初始化依赖后，由 server.go 注册路由并启动 HTTP 服务
- 服务间 HTTP 调用
  - yuntuclient 封装通用 JSON 请求与响应解析，设置 tenantcode 等头

章节来源
- [internal/pkg/response/yfk_response.go](file://internal/pkg/response/yfk_response.go)
- [internal/pkg/response/das_response.go](file://internal/pkg/response/das_response.go)
- [internal/pkg/code/code.go](file://internal/pkg/code/code.go)
- [internal/das-config-server/app.go](file://internal/das-config-server/app.go)
- [internal/das-config-server/server.go](file://internal/das-config-server/server.go)
- [internal/pkg/httpclient/yuntuclient/yuntuclient.go](file://internal/pkg/httpclient/yuntuclient/yuntuclient.go)

## 架构总览
系统对外暴露 RESTful API，内部通过 HTTP 和消息中间件协作。Swagger 文档由各服务的 docs.go 生成，位于 api-doc/swagger/{service}/ 下。

```mermaid
sequenceDiagram
participant Client as "客户端"
participant Config as "配置中心服务"
participant Graph as "图形拓扑服务"
participant Dispatch as "调度服务"
participant Fault as "故障服务"
participant Yuntu as "yuntuclient(内部HTTP)"
Client->>Config : 设备/告警/SCADA 查询
Config-->>Client : YFK 响应
Client->>Graph : 拓扑/平衡/着色 查询
Graph-->>Client : DAS 响应
Client->>Dispatch : 平衡配置/评价 查询
Dispatch-->>Client : ApiResult 响应
Client->>Fault : 故障研判/恢复 查询
Fault-->>Client : 统一响应
Config->>Yuntu : 调用图形服务内部接口
Yuntu-->>Config : JSON 响应
```

图表来源
- [internal/pkg/httpclient/yuntuclient/yuntuclient.go](file://internal/pkg/httpclient/yuntuclient/yuntuclient.go)
- [api-doc/swagger/das-config-server/swagger.yaml](file://api-doc/swagger/das-config-server/swagger.yaml)
- [api-doc/swagger/das-graph-server/swagger.yaml](file://api-doc/swagger/das-graph-server/swagger.yaml)
- [api-doc/swagger/das-dispatch-server/swagger.yaml](file://api-doc/swagger/das-dispatch-server/swagger.yaml)
- [api-doc/swagger/das-fault-server/swagger.yaml](file://api-doc/swagger/das-fault-server/swagger.yaml)

## 详细组件分析

### 配置中心服务（das-config-server）
- 端口：41123
- 主要功能：设备台账、告警处理、数据采集、SCADA 监控、图形配置、配置版本控制、消息推送、设备控制
- 路由分组：/config/*、/acq/*、/scada/*、/control/* 等

关键控制器与示例端点
- 遥信点类型管理
  - GET /config/param/scadaYxType/page
  - POST /config/param/scadaYxType/updateTypeAndGlossary
  - GET /config/param/scadaYxType/list
- 馈线类型管理
  - POST /config/base/baseFeederType/add
  - PATCH /config/base/baseFeederType/update
  - DELETE /config/base/baseFeederType/delete
  - GET /config/base/baseFeederType/isUsedOfSmallType
  - GET /config/base/baseFeederType/queryModelByid
  - GET /config/base/baseFeederType/page
- 用电用户类型管理
  - GET /config/base/baseElectricityUserType/page
- 采集规约管理
  - GET /acq/protocol/list
  - GET /acq/protocol/page

请求/响应模式
- 请求参数：Query/Form/JSON Body（以控制器 ShouldBind* 为准）
- 响应体：YFK 风格 { code, msg, data, success, pages, total }

章节来源
- [internal/das-config-server/controller/scada/scada_yx_type_controller.go](file://internal/das-config-server/controller/scada/scada_yx_type_controller.go)
- [internal/das-config-server/controller/baseType/feeder_type_controller.go](file://internal/das-config-server/controller/baseType/feeder_type_controller.go)
- [internal/das-config-server/controller/baseType/electricity_user_type_controller.go](file://internal/das-config-server/controller/baseType/electricity_user_type_controller.go)
- [internal/das-config-server/controller/acq/acq_protocol_controller.go](file://internal/das-config-server/controller/acq/acq_protocol_controller.go)
- [internal/das-config-server/router.go](file://internal/das-config-server/router.go)
- [internal/pkg/response/yfk_response.go](file://internal/pkg/response/yfk_response.go)

### 图形拓扑服务（das-graph-server）
- 端口：10800
- 主要功能：CIM 文件处理、图库模型生成、拓扑分析计算、自动成图、用户图管理
- 典型路径：/topo/*、/balance/*、/color/*

Swagger 定义要点
- 拓扑图分页查询 TopoGraphReq/TopoGraphVO
- 主动平衡相关 NodeDTO/BalanceRespDTO
- 颜色分析返回 NodeDTO 列表
- 统一响应 core.Response

章节来源
- [api-doc/swagger/das-graph-server/swagger.yaml](file://api-doc/swagger/das-graph-server/swagger.yaml)
- [internal/das-graph-server/app.go](file://internal/das-graph-server/app.go)

### 调度服务（das-dispatch-server）
- 端口：20001
- 主要功能：能源管理、储能系统、微电网控制、潮流计算、平衡图生成、模拟数据
- 典型路径：/balance/*、/assess/*、/lineBalance/*

Swagger 定义要点
- 平衡配置 BalanceConfig
- 输入输出参数 BalanceInput/BalanceOutput
- 台区/馈线主动平衡参数 VO
- 统一响应 response.ApiResult

章节来源
- [api-doc/swagger/das-dispatch-server/swagger.yaml](file://api-doc/swagger/das-dispatch-server/swagger.yaml)
- [internal/das-dispatch-server/app.go](file://internal/das-dispatch-server/app.go)

### 故障服务（das-fault-server）
- 端口：21006
- 主要功能：故障研判分析、告警智能分析、频繁告警统计、历史告警查询
- 典型路径：/fault/*、/recovery/*

Swagger 定义要点
- 故障配置 FaultConfigDTO/FaultConfigVO
- 故障监测项与结果 DTO
- 操作记录 Operation/OperationInfoVO
- 统一响应 core.Response

章节来源
- [api-doc/swagger/das-fault-server/swagger.yaml](file://api-doc/swagger/das-fault-server/swagger.yaml)
- [internal/das-fault-server/server.go](file://internal/das-fault-server/server.go)

### gRPC 服务接口定义与消息格式
- 仓库中未发现 .proto 定义文件与服务实现注册代码
- 现有 GRPCAPIServer 基础框架可用于后续扩展
- 建议：新增 .proto 文件，按服务域划分包名，定义 Request/Response 消息，并在对应服务的 server.go 中注册服务

章节来源
- [internal/pkg/server/grpcserver/grpcserver.go](file://internal/pkg/server/grpcserver/grpcserver.go)

### WebSocket 接口
- 仓库中未发现 WebSocket 实现
- 建议：基于 Gin 的 gorilla/websocket 或 nhooyr/websocket 实现，建立连接后按主题订阅/发布消息，结合 NATS/MQTT 做实时推送

[本节为概念性内容，不直接分析具体文件]

## 依赖分析
- 服务间 HTTP 调用
  - yuntuclient 封装通用 JSON 请求，设置 Content-Type 与 tenantcode 头，统一解析响应
- 特征开关
  - FeatureOptions 支持启用 Profiling 与 Metrics，便于性能观测

```mermaid
classDiagram
class YuntuHTTPClient {
+RebindAnalogsToUsf(data) RebindAnalogsVO
+DrawBatch(args) DrawBatchResp[]
+AutoDrawForActiveBalance(args) string
}
class BaseClient {
-addr string
-httpClient http.Client
+executeHttpRequest[T](req) T
}
YuntuHTTPClient --> BaseClient : "组合"
```

图表来源
- [internal/pkg/httpclient/yuntuclient/yuntuclient.go](file://internal/pkg/httpclient/yuntuclient/yuntuclient.go)

章节来源
- [internal/pkg/httpclient/yuntuclient/yuntuclient.go](file://internal/pkg/httpclient/yuntuclient/yuntuclient.go)
- [internal/pkg/options/feature.go](file://internal/pkg/options/feature.go)

## 性能考虑
- 连接池与超时
  - HTTP 客户端默认超时 30s，空闲连接数与每主机最大空闲连接可调整
- 指标与剖析
  - 可通过 FeatureOptions 开启 metrics 与 profiling
- 批量写入
  - 数据库批量插入（如 CreateInBatches）提升吞吐
- 队列与并发
  - 模型生成单线程队列避免竞争，保证顺序

章节来源
- [internal/pkg/httpclient/yuntuclient/yuntuclient.go](file://internal/pkg/httpclient/yuntuclient/yuntuclient.go)
- [internal/pkg/options/feature.go](file://internal/pkg/options/feature.go)
- [internal/das-config-server/store/database/scada_yc_alarm_repository.go](file://internal/das-config-server/store/database/scada_yc_alarm_repository.go)

## 故障排查指南
- 统一错误码
  - ErrCode 绑定业务码与 HTTP 状态码，响应中携带 code/msg
- 响应封装
  - WriteYfkResponse/WriteDasResponse 将错误转换为标准响应体
- 常见错误场景
  - 参数校验失败：ErrBind/ErrValidation
  - 业务异常：ErrBusinessCode
  - 网络/IO 异常：HTTP 状态码映射

章节来源
- [internal/pkg/code/code.go](file://internal/pkg/code/code.go)
- [internal/pkg/response/yfk_response.go](file://internal/pkg/response/yfk_response.go)
- [internal/pkg/response/das_response.go](file://internal/pkg/response/das_response.go)

## 结论
DAS-Go 提供了完善的 RESTful API 与统一的响应/错误码规范，具备多数据源、消息中间件与图数据库支撑能力。当前仓库未包含 gRPC 与 WebSocket 的具体实现，但已提供基础框架与清晰的扩展路径。建议在生产环境完善限流、鉴权与审计，并结合 Swagger 文档与自动化测试保障质量。

## 附录

### 统一响应格式
- YFK 风格
  - 字段：code、msg、data、success、pages、total
  - 成功时 HTTP 200，业务错误码在 code 中体现
- DAS 风格
  - 字段：statusCode、message、data、success
  - 成功时 HTTP 200，业务错误码在 statusCode 中体现

章节来源
- [internal/pkg/response/yfk_response.go](file://internal/pkg/response/yfk_response.go)
- [internal/pkg/response/das_response.go](file://internal/pkg/response/das_response.go)

### 错误码规范
- ErrCode 结构
  - 字段：C（业务码）、HTTP（HTTP 状态码）、Ext（对外信息）
  - 必须注册到 errors 框架，确保 ParseCoder 能正确解析
- 常用 HTTP 状态码
  - 200、400、401、403、404、500

章节来源
- [internal/pkg/code/code.go](file://internal/pkg/code/code.go)

### API 版本管理与向后兼容
- 建议策略
  - URL 前缀版本化：/v1/...、/v2/...
  - 请求头版本协商：X-API-Version
  - 字段弃用过渡期：保留旧字段至少两个大版本
  - 变更日志：CHANGELOG 与 Swagger 更新同步

[本节为概念性内容，不直接分析具体文件]

### 请求限流与安全
- 限流
  - 建议在网关层实现令牌桶/滑动窗口限流
  - 针对高频接口（如实时数据、统计）单独限制
- 安全
  - 鉴权：JWT/OAuth2，统一中间件校验
  - 传输加密：HTTPS/TLS
  - 访问控制：RBAC 与租户隔离（tenantcode）
  - 输入校验：严格校验与白名单过滤
  - 审计：记录关键操作日志与链路追踪

[本节为概念性内容，不直接分析具体文件]

### 调用示例与客户端实现指南
- 服务间 HTTP 调用
  - 使用 yuntuclient 发送 JSON 请求，设置 Content-Type 与 tenantcode
  - 统一解析响应，非 200 或业务码非 200 时抛出错误
- 客户端实现建议
  - 封装重试与退避策略
  - 连接池复用与超时控制
  - 结构化错误处理与日志记录

章节来源
- [internal/pkg/httpclient/yuntuclient/yuntuclient.go](file://internal/pkg/httpclient/yuntuclient/yuntuclient.go)

### 调试工具使用
- Swagger 文档
  - 位置：api-doc/swagger/{service}/swagger.json 与 swagger.yaml
  - 本地预览：导入至 Postman/Swagger UI
- 链路追踪
  - SkyWalking APM 集成，查看跨服务调用链
- 日志与指标
  - 开启 metrics/profiling，结合 Prometheus/Grafana 观测

章节来源
- [api-doc/swagger/das-config-server/swagger.yaml](file://api-doc/swagger/das-config-server/swagger.yaml)
- [api-doc/swagger/das-graph-server/swagger.yaml](file://api-doc/swagger/das-graph-server/swagger.yaml)
- [api-doc/swagger/das-dispatch-server/swagger.yaml](file://api-doc/swagger/das-dispatch-server/swagger.yaml)
- [api-doc/swagger/das-fault-server/swagger.yaml](file://api-doc/swagger/das-fault-server/swagger.yaml)
- [internal/pkg/options/feature.go](file://internal/pkg/options/feature.go)

### Swagger 文档生成与使用
- 生成方式
  - 在各服务 main.go 中使用 go:generate swag init 生成 docs.go 与 swagger.*
- 使用方式
  - 部署时随服务启动提供 /swagger/index.html
  - CI 阶段校验 swagger 一致性

章节来源
- [REPOWIKI.md](file://REPOWIKI.md)

### API 测试与集成验证最佳实践
- 单元测试
  - 对控制器与服务层进行断言，Mock 外部依赖
- 集成测试
  - 使用 Testcontainers 启动数据库/Redis/NATS，端到端验证
- 契约测试
  - 基于 Swagger 生成契约，前后端并行验证
- 压测
  - 使用 JMeter/k6 对热点接口进行压测，评估限流阈值

[本节为概念性内容，不直接分析具体文件]