# Kubernetes部署

<cite>
**本文引用的文件**   
- [cmd/das-config-server/main.go](file://cmd/das-config-server/main.go)
- [cmd/das-dispatch-server/main.go](file://cmd/das-dispatch-server/main.go)
- [cmd/das-fault-server/main.go](file://cmd/das-fault-server/main.go)
- [cmd/das-graph-server/main.go](file://cmd/das-graph-server/main.go)
- [configs/das-config.yaml](file://configs/das-config.yaml)
- [configs/das-dispatch-server.yaml](file://configs/das-dispatch-server.yaml)
- [configs/das-fault-server.yaml](file://configs/das-fault-server.yaml)
- [configs/das-graph.yaml](file://configs/das-graph.yaml)
- [readme.md](file://readme.md)
- [REPOWIKI.md](file://REPOWIKI.md)
</cite>

## 目录
1. [简介](#简介)
2. [项目结构](#项目结构)
3. [核心组件](#核心组件)
4. [架构总览](#架构总览)
5. [详细组件分析](#详细组件分析)
6. [依赖关系分析](#依赖关系分析)
7. [性能与扩缩容](#性能与扩缩容)
8. [故障排查指南](#故障排查指南)
9. [结论](#结论)
10. [附录：Kubernetes部署清单](#附录kubernetes部署清单)

## 简介
本方案为 DAS-Go 系统在 Kubernetes 上的完整部署指南，覆盖四个核心服务（配置中心、图形、调度、故障）的 Deployment、Service、ConfigMap/Secret、Ingress、HPA、PDB、资源配额、持久化存储、监控指标与日志收集、滚动更新与回滚等。所有端口、健康检查、指标暴露、链路追踪等能力均以仓库内配置文件为依据进行编排。

## 项目结构
DAS-Go 由四个独立可执行入口组成，分别对应四个微服务；每个服务通过各自的 YAML 配置文件加载运行时参数，包括 HTTP 监听端口、数据库、Redis、NATS/MQTT/RocketMQ、SkyWalking 等。

```mermaid
graph TB
subgraph "服务入口"
A["das-config-server<br/>cmd/das-config-server/main.go"]
B["das-graph-server<br/>cmd/das-graph-server/main.go"]
C["das-dispatch-server<br/>cmd/das-dispatch-server/main.go"]
D["das-fault-server<br/>cmd/das-fault-server/main.go"]
end
subgraph "配置与外部依赖"
CM1["ConfigMap: das-config.yaml"]
CM2["ConfigMap: das-graph.yaml"]
CM3["ConfigMap: das-dispatch-server.yaml"]
CM4["ConfigMap: das-fault-server.yaml"]
SEC["Secret: 数据库/Redis/NATS/MQTT 凭据"]
DB["数据库(达梦/SQLite/MySQL)"]
REDIS["Redis 集群"]
NATS["NATS 集群"]
MQTT["EMQX(MQTT)"]
RMQ["RocketMQ(可选)"]
FALKOR["FalkorDB(图数据库)"]
end
A --> CM1
B --> CM2
C --> CM3
D --> CM4
A --> SEC
B --> SEC
C --> SEC
D --> SEC
A --> DB
B --> DB
C --> DB
D --> DB
A --> REDIS
B --> REDIS
C --> REDIS
D --> REDIS
A --> NATS
D --> NATS
A --> MQTT
B --> MQTT
C --> MQTT
D --> MQTT
A --> RMQ
B --> RMQ
C --> RMQ
D --> RMQ
B --> FALKOR
```

图表来源
- [cmd/das-config-server/main.go:1-17](file://cmd/das-config-server/main.go#L1-L17)
- [cmd/das-graph-server/main.go:1-16](file://cmd/das-graph-server/main.go#L1-L16)
- [cmd/das-dispatch-server/main.go:1-17](file://cmd/das-dispatch-server/main.go#L1-L17)
- [cmd/das-fault-server/main.go:1-18](file://cmd/das-fault-server/main.go#L1-L18)
- [configs/das-config.yaml:1-227](file://configs/das-config.yaml#L1-L227)
- [configs/das-graph.yaml:1-117](file://configs/das-graph.yaml#L1-L117)
- [configs/das-dispatch-server.yaml:1-138](file://configs/das-dispatch-server.yaml#L1-L138)
- [configs/das-fault-server.yaml:1-136](file://configs/das-fault-server.yaml#L1-L136)

章节来源
- [cmd/das-config-server/main.go:1-17](file://cmd/das-config-server/main.go#L1-L17)
- [cmd/das-graph-server/main.go:1-16](file://cmd/das-graph-server/main.go#L1-L16)
- [cmd/das-dispatch-server/main.go:1-17](file://cmd/das-dispatch-server/main.go#L1-L17)
- [cmd/das-fault-server/main.go:1-18](file://cmd/das-fault-server/main.go#L1-L18)
- [configs/das-config.yaml:1-227](file://configs/das-config.yaml#L1-L227)
- [configs/das-graph.yaml:1-117](file://configs/das-graph.yaml#L1-L117)
- [configs/das-dispatch-server.yaml:1-138](file://configs/das-dispatch-server.yaml#L1-L138)
- [configs/das-fault-server.yaml:1-136](file://configs/das-fault-server.yaml#L1-L136)

## 核心组件
- 配置中心服务(das-config-server)
  - HTTP 端口: 41123
  - 健康检查: /healthz
  - 指标: /metrics (feature.enable-metrics=true)
  - pprof: /debug/pprof/ (feature.profiling=true)
  - 数据源: config/acq/history 多数据源，支持 SQLite/达梦/MySQL
  - 缓存: Redis(DB0/DB4/DB5)
  - 消息: NATS、MQTT、RocketMQ(可选)
- 图形服务(das-graph-server)
  - HTTP 端口: 10800
  - 健康检查: /healthz
  - 指标: /metrics
  - 图数据库: FalkorDB
  - 缓存: Redis
  - 消息: MQTT、RocketMQ(可选)
- 调度服务(das-dispatch-server)
  - HTTP 端口: 20001
  - gRPC 端口: 5001
  - 健康检查: /healthz
  - 指标: /metrics
  - 数据源: DM8/MySQL
  - 消息: RocketMQ、MQTT
- 故障服务(das-fault-server)
  - HTTP 端口: 21006
  - 健康检查: /healthz
  - 指标: /metrics
  - 数据源: SQLite/达梦/MySQL
  - 缓存: Redis(DB0/DB1)
  - 消息: NATS、MQTT、RocketMQ(可选)

章节来源
- [configs/das-config.yaml:1-227](file://configs/das-config.yaml#L1-L227)
- [configs/das-graph.yaml:1-117](file://configs/das-graph.yaml#L1-L117)
- [configs/das-dispatch-server.yaml:1-138](file://configs/das-dispatch-server.yaml#L1-L138)
- [configs/das-fault-server.yaml:1-136](file://configs/das-fault-server.yaml#L1-L136)
- [readme.md:1-387](file://readme.md#L1-L387)
- [REPOWIKI.md:1246-1325](file://REPOWIKI.md#L1246-L1325)

## 架构总览
下图展示在 Kubernetes 中的整体部署形态：Ingress 将外部流量路由到各服务的 ClusterIP Service，Pod 通过 ConfigMap/Secret 注入配置与敏感信息，并通过内部网络访问数据库、缓存与消息中间件。

```mermaid
graph TB
Client["客户端/浏览器"] --> Ingress["Ingress 控制器"]
Ingress --> SVC_Config["Service: das-config-server(ClusterIP)"]
Ingress --> SVC_Graph["Service: das-graph-server(ClusterIP)"]
Ingress --> SVC_Dispatch["Service: das-dispatch-server(ClusterIP)"]
Ingress --> SVC_Fault["Service: das-fault-server(ClusterIP)"]
subgraph "Kubernetes 集群"
Pod_Config["Deployment: das-config-server"]
Pod_Graph["Deployment: das-graph-server"]
Pod_Dispatch["Deployment: das-dispatch-server"]
Pod_Fault["Deployment: das-fault-server"]
end
SVC_Config --> Pod_Config
SVC_Graph --> Pod_Graph
SVC_Dispatch --> Pod_Dispatch
SVC_Fault --> Pod_Fault
Pod_Config --> DB["数据库(达梦/MySQL/SQLite)"]
Pod_Graph --> DB
Pod_Dispatch --> DB
Pod_Fault --> DB
Pod_Config --> Redis["Redis"]
Pod_Graph --> Redis
Pod_Dispatch --> Redis
Pod_Fault --> Redis
Pod_Config --> NATS["NATS"]
Pod_Fault --> NATS
Pod_Config --> MQTT["EMQX(MQTT)"]
Pod_Graph --> MQTT
Pod_Dispatch --> MQTT
Pod_Fault --> MQTT
Pod_Config --> RMQ["RocketMQ(可选)"]
Pod_Graph --> RMQ
Pod_Dispatch --> RMQ
Pod_Fault --> RMQ
Pod_Graph --> Falkor["FalkorDB"]
```

图表来源
- [configs/das-config.yaml:1-227](file://configs/das-config.yaml#L1-L227)
- [configs/das-graph.yaml:1-117](file://configs/das-graph.yaml#L1-L117)
- [configs/das-dispatch-server.yaml:1-138](file://configs/das-dispatch-server.yaml#L1-L138)
- [configs/das-fault-server.yaml:1-136](file://configs/das-fault-server.yaml#L1-L136)

## 详细组件分析

### 配置中心服务(das-config-server)
- 容器镜像与启动
  - 入口: cmd/das-config-server/main.go
  - 运行模式: release/debug/test
  - 健康检查: /healthz
  - 指标: /metrics
  - pprof: /debug/pprof/
- 配置挂载
  - ConfigMap: 映射 configs/das-config.yaml 到容器内路径
  - Secret: 注入数据库、Redis、NATS、MQTT、RocketMQ 凭据
- 存储
  - history 数据源使用季度分库策略，建议将历史数据目录持久化到 PVC
- 扩缩容与可用性
  - HPA: 基于 CPU/内存或自定义指标
  - PDB: 保障最小可用副本
  - 滚动更新: 设置 maxUnavailable/maxSurge

```mermaid
sequenceDiagram
participant K as "Kubernetes"
participant Pod as "Pod : das-config-server"
participant CM as "ConfigMap"
participant Sec as "Secret"
participant DB as "数据库"
participant R as "Redis"
participant N as "NATS"
participant M as "MQTT"
K->>Pod : 创建Pod并挂载CM/Secret
Pod->>CM : 读取应用配置
Pod->>Sec : 读取敏感信息
Pod->>DB : 初始化连接池/迁移
Pod->>R : 初始化连接池
Pod->>N : 初始化消费者/生产者
Pod->>M : 初始化连接
Pod-->>K : 健康检查/指标就绪
```

图表来源
- [cmd/das-config-server/main.go:1-17](file://cmd/das-config-server/main.go#L1-L17)
- [configs/das-config.yaml:1-227](file://configs/das-config.yaml#L1-L227)

章节来源
- [cmd/das-config-server/main.go:1-17](file://cmd/das-config-server/main.go#L1-L17)
- [configs/das-config.yaml:1-227](file://configs/das-config.yaml#L1-L227)

### 图形服务(das-graph-server)
- 容器镜像与启动
  - 入口: cmd/das-graph-server/main.go
  - HTTP 端口: 10800
  - 健康检查: /healthz
  - 指标: /metrics
- 配置挂载
  - ConfigMap: 映射 configs/das-graph.yaml
  - Secret: 注入数据库、Redis、MQTT、RocketMQ、FalkorDB 凭据
- 存储
  - 本地文件同步目录(file-sync.local-directory)建议持久化到 PVC
- 扩缩容与可用性
  - HPA/PDB/滚动更新同上

```mermaid
flowchart TD
Start(["启动"]) --> LoadCfg["加载ConfigMap/Secret"]
LoadCfg --> InitDB["初始化数据库/FalkorDB"]
InitDB --> InitCache["初始化Redis"]
InitCache --> InitMsg["初始化MQTT/RocketMQ"]
InitMsg --> Ready["暴露/healthz与/metrics"]
Ready --> End(["就绪"])
```

图表来源
- [cmd/das-graph-server/main.go:1-16](file://cmd/das-graph-server/main.go#L1-L16)
- [configs/das-graph.yaml:1-117](file://configs/das-graph.yaml#L1-L117)

章节来源
- [cmd/das-graph-server/main.go:1-16](file://cmd/das-graph-server/main.go#L1-L16)
- [configs/das-graph.yaml:1-117](file://configs/das-graph.yaml#L1-L117)

### 调度服务(das-dispatch-server)
- 容器镜像与启动
  - 入口: cmd/das-dispatch-server/main.go
  - HTTP 端口: 20001, gRPC 端口: 5001
  - 健康检查: /healthz
  - 指标: /metrics
- 配置挂载
  - ConfigMap: 映射 configs/das-dispatch-server.yaml
  - Secret: 注入数据库、Redis、MQTT、RocketMQ 凭据
- 扩缩容与可用性
  - HPA/PDB/滚动更新同上

章节来源
- [cmd/das-dispatch-server/main.go:1-17](file://cmd/das-dispatch-server/main.go#L1-L17)
- [configs/das-dispatch-server.yaml:1-138](file://configs/das-dispatch-server.yaml#L1-L138)

### 故障服务(das-fault-server)
- 容器镜像与启动
  - 入口: cmd/das-fault-server/main.go
  - HTTP 端口: 21006
  - 健康检查: /healthz
  - 指标: /metrics
- 配置挂载
  - ConfigMap: 映射 configs/das-fault-server.yaml
  - Secret: 注入数据库、Redis、NATS、MQTT、RocketMQ 凭据
- 扩缩容与可用性
  - HPA/PDB/滚动更新同上

章节来源
- [cmd/das-fault-server/main.go:1-18](file://cmd/das-fault-server/main.go#L1-L18)
- [configs/das-fault-server.yaml:1-136](file://configs/das-fault-server.yaml#L1-L136)

## 依赖关系分析
- 服务间HTTP调用
  - 通过环境变量 client.${servername}.http.base-path 指定目标服务地址，生产环境建议使用“服务名+内部端口”
- 外部依赖
  - 数据库: 达梦/MySQL/SQLite
  - 缓存: Redis
  - 消息: NATS、MQTT、RocketMQ(可选)
  - 图数据库: FalkorDB(仅图形服务)

```mermaid
graph LR
Config["das-config-server"] -- HTTP --> Graph["das-graph-server"]
Dispatch["das-dispatch-server"] -- HTTP --> Config
Dispatch -- HTTP --> Graph
Fault["das-fault-server"] -- HTTP --> Config
Fault -- HTTP --> Graph
Config --> DB["数据库"]
Graph --> DB
Dispatch --> DB
Fault --> DB
Config --> Redis
Graph --> Redis
Dispatch --> Redis
Fault --> Redis
Config --> NATS
Fault --> NATS
Config --> MQTT
Graph --> MQTT
Dispatch --> MQTT
Fault --> MQTT
Graph --> Falkor["FalkorDB"]
```

图表来源
- [readme.md:1-387](file://readme.md#L1-L387)
- [configs/das-config.yaml:1-227](file://configs/das-config.yaml#L1-L227)
- [configs/das-graph.yaml:1-117](file://configs/das-graph.yaml#L1-L117)
- [configs/das-dispatch-server.yaml:1-138](file://configs/das-dispatch-server.yaml#L1-L138)
- [configs/das-fault-server.yaml:1-136](file://configs/das-fault-server.yaml#L1-L136)

章节来源
- [readme.md:1-387](file://readme.md#L1-L387)
- [configs/das-config.yaml:1-227](file://configs/das-config.yaml#L1-L227)
- [configs/das-graph.yaml:1-117](file://configs/das-graph.yaml#L1-L117)
- [configs/das-dispatch-server.yaml:1-138](file://configs/das-dispatch-server.yaml#L1-L138)
- [configs/das-fault-server.yaml:1-136](file://configs/das-fault-server.yaml#L1-L136)

## 性能与扩缩容
- 指标与监控
  - 所有服务默认开启 feature.enable-metrics=true，暴露 /metrics
  - 可通过 Prometheus 抓取，Grafana 可视化
- 性能分析
  - feature.profiling=true 暴露 /debug/pprof/
- 自动扩缩容(Horizontal Pod Autoscaler)
  - 基于 CPU/内存阈值或自定义指标(如 QPS、延迟)
- 可用性(PodDisruptionBudget)
  - 设置 minAvailable 或 maxUnavailable，确保滚动升级/节点维护时服务可用
- 资源配额(ResourceQuota/LimitRange)
  - Namespace 级别限制总资源与单Pod上限，防止资源争用

[本节为通用指导，不直接分析具体文件]

## 故障排查指南
- 健康检查
  - 所有服务提供 /healthz，用于 Liveness/Readiness 探针
- 日志
  - log.format 支持 console/json；log.level 控制输出级别
  - 建议将 stdout 接入集中式日志系统(如 Filebeat/Fluent Bit + Elasticsearch/ClickHouse)
- 链路追踪
  - skywalking.enable-type 支持关闭/本地/远程三种模式
- 常见问题
  - 配置未生效: 确认 ConfigMap 已挂载且环境变量覆盖正确
  - 连接失败: 检查 Secret 中凭据与服务发现地址
  - 指标缺失: 确认 feature.enable-metrics=true 且 /metrics 未被拦截

章节来源
- [configs/das-config.yaml:1-227](file://configs/das-config.yaml#L1-L227)
- [configs/das-graph.yaml:1-117](file://configs/das-graph.yaml#L1-L117)
- [configs/das-dispatch-server.yaml:1-138](file://configs/das-dispatch-server.yaml#L1-L138)
- [configs/das-fault-server.yaml:1-136](file://configs/das-fault-server.yaml#L1-L136)
- [REPOWIKI.md:1246-1325](file://REPOWIKI.md#L1246-L1325)

## 结论
本方案以仓库现有配置为基础，给出完整的 Kubernetes 部署蓝图，涵盖服务定义、网络暴露、配置与密钥管理、外部访问、弹性伸缩、高可用、持久化、监控与日志、滚动更新与回滚等关键要素。按此方案实施，可在不同环境中快速、稳定地交付 DAS-Go 系统。

[本节为总结性内容，不直接分析具体文件]

## 附录：Kubernetes部署清单

说明
- 以下清单为可直接应用的示例模板，字段值需根据实际环境与仓库配置项对齐。
- 所有端口、健康检查、指标路径均来源于仓库配置。

### 命名空间与资源配额
- 命名空间: das-go
- ResourceQuota/LimitRange: 为命名空间设定总资源与单Pod上限

### ConfigMap
- das-config-cm: 包含 configs/das-config.yaml
- das-graph-cm: 包含 configs/das-graph.yaml
- das-dispatch-cm: 包含 configs/das-dispatch-server.yaml
- das-fault-cm: 包含 configs/das-fault-server.yaml

章节来源
- [configs/das-config.yaml:1-227](file://configs/das-config.yaml#L1-L227)
- [configs/das-graph.yaml:1-117](file://configs/das-graph.yaml#L1-L117)
- [configs/das-dispatch-server.yaml:1-138](file://configs/das-dispatch-server.yaml#L1-L138)
- [configs/das-fault-server.yaml:1-136](file://configs/das-fault-server.yaml#L1-L136)

### Secret
- das-go-secret: 存放数据库、Redis、NATS、MQTT、RocketMQ、FalkorDB 等凭据
- 通过 envFrom.secretRef 或 volumeMount 方式注入

章节来源
- [configs/das-config.yaml:1-227](file://configs/das-config.yaml#L1-L227)
- [configs/das-graph.yaml:1-117](file://configs/das-graph.yaml#L1-L117)
- [configs/das-dispatch-server.yaml:1-138](file://configs/das-dispatch-server.yaml#L1-L138)
- [configs/das-fault-server.yaml:1-136](file://configs/das-fault-server.yaml#L1-L136)

### Service
- das-config-server-svc: ClusterIP, 端口 41123
- das-graph-server-svc: ClusterIP, 端口 10800
- das-dispatch-server-svc: ClusterIP, 端口 20001(HTTP), 5001(gRPC)
- das-fault-server-svc: ClusterIP, 端口 21006

如需 NodePort/LoadBalancer 暴露，请额外创建对应 Service 类型或使用 Ingress。

章节来源
- [configs/das-config.yaml:1-227](file://configs/das-config.yaml#L1-L227)
- [configs/das-graph.yaml:1-117](file://configs/das-graph.yaml#L1-L117)
- [configs/das-dispatch-server.yaml:1-138](file://configs/das-dispatch-server.yaml#L1-L138)
- [configs/das-fault-server.yaml:1-136](file://configs/das-fault-server.yaml#L1-L136)

### Deployment
- 四个服务各一个 Deployment
- 挂载 ConfigMap 与 Secret
- 健康检查: /healthz
- 资源请求/限制: 依据业务负载设定
- 滚动更新策略: maxUnavailable=1, maxSurge=1

章节来源
- [cmd/das-config-server/main.go:1-17](file://cmd/das-config-server/main.go#L1-L17)
- [cmd/das-graph-server/main.go:1-16](file://cmd/das-graph-server/main.go#L1-L16)
- [cmd/das-dispatch-server/main.go:1-17](file://cmd/das-dispatch-server/main.go#L1-L17)
- [cmd/das-fault-server/main.go:1-18](file://cmd/das-fault-server/main.go#L1-L18)

### Ingress
- 统一入口域名: *.das.example.com
- 规则示例:
  - config.das.example.com -> das-config-server-svc:41123
  - graph.das.example.com -> das-graph-server-svc:10800
  - dispatch.das.example.com -> das-dispatch-server-svc:20001
  - fault.das.example.com -> das-fault-server-svc:21006

章节来源
- [configs/das-config.yaml:1-227](file://configs/das-config.yaml#L1-L227)
- [configs/das-graph.yaml:1-117](file://configs/das-graph.yaml#L1-L117)
- [configs/das-dispatch-server.yaml:1-138](file://configs/das-dispatch-server.yaml#L1-L138)
- [configs/das-fault-server.yaml:1-136](file://configs/das-fault-server.yaml#L1-L136)

### Horizontal Pod Autoscaler
- 基于 CPU/内存或自定义指标(如 /metrics 暴露的业务指标)
- 建议为每个服务单独配置 HPA

[本节为通用指导，不直接分析具体文件]

### PodDisruptionBudget
- 为每个服务设置 minAvailable 或 maxUnavailable，保证滚动升级期间可用性

[本节为通用指导，不直接分析具体文件]

### 持久化存储
- 推荐将历史数据目录(如 history 数据源的季度DB目录)与图形服务 file-sync.local-directory 挂载至 PVC
- StorageClass 按需选择(云盘/分布式存储)

[本节为通用指导，不直接分析具体文件]

### 监控与日志
- 指标: 通过 Prometheus 抓取各 Pod 的 /metrics
- 日志: 采集 stdout/stderr，结合 Fluent Bit/Filebeat 推送至 ELK/ClickHouse
- 链路追踪: SkyWalking 按需启用

章节来源
- [configs/das-config.yaml:1-227](file://configs/das-config.yaml#L1-L227)
- [configs/das-graph.yaml:1-117](file://configs/das-graph.yaml#L1-L117)
- [configs/das-dispatch-server.yaml:1-138](file://configs/das-dispatch-server.yaml#L1-L138)
- [configs/das-fault-server.yaml:1-136](file://configs/das-fault-server.yaml#L1-L136)
- [REPOWIKI.md:1246-1325](file://REPOWIKI.md#L1246-L1325)

### 滚动更新与回滚
- 滚动更新: 使用 Deployment 的 rollingUpdate 策略
- 回滚: kubectl rollout undo deployment/<name>
- 灰度发布: 借助金丝雀/蓝绿策略工具链

[本节为通用指导，不直接分析具体文件]