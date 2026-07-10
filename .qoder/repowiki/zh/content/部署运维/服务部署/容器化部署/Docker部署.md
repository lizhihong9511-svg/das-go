# Docker部署

<cite>
**本文引用的文件**   
- [cmd/das-config-server/main.go](file://cmd/das-config-server/main.go)
- [cmd/das-dispatch-server/main.go](file://cmd/das-dispatch-server/main.go)
- [cmd/das-fault-server/main.go](file://cmd/das-fault-server/main.go)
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
6. [依赖分析](#依赖分析)
7. [性能考虑](#性能考虑)
8. [故障排查指南](#故障排查指南)
9. [结论](#结论)
10. [附录](#附录)

## 简介
本指南面向DAS-Go系统的容器化部署，提供多阶段Dockerfile构建方案、镜像优化策略、四个核心服务的镜像构建说明、基于Docker Compose的编排配置（包含MySQL、Redis、RocketMQ、NATS、MQTT Broker等依赖）、环境变量与配置文件挂载策略、容器网络与服务间通信设置、健康检查、日志收集与卷持久化，以及完整的启动脚本与故障排查命令。

## 项目结构
DAS-Go采用微服务分层组织，四个核心服务入口位于cmd目录，配置文件集中于configs目录，运行时通过Viper加载YAML配置并支持环境变量覆盖。

```mermaid
graph TB
subgraph "应用服务"
A["das-config-server<br/>HTTP/GRPC"]
B["das-dispatch-server<br/>HTTP/GRPC"]
C["das-fault-server<br/>HTTP/GRPC"]
D["das-graph-server<br/>HTTP/GRPC"]
end
subgraph "中间件与存储"
E["MySQL/达梦数据库"]
F["Redis"]
G["RocketMQ"]
H["NATS"]
I["MQTT Broker(EMQX)"]
J["FalkorDB(图数据库)"]
end
A --> E
A --> F
A --> G
A --> H
A --> I
B --> E
B --> F
B --> G
B --> I
C --> E
C --> F
C --> G
C --> H
C --> I
D --> E
D --> F
D --> G
D --> I
D --> J
```

**章节来源**
- [cmd/das-config-server/main.go:1-17](file://cmd/das-config-server/main.go#L1-L17)
- [cmd/das-dispatch-server/main.go:1-17](file://cmd/das-dispatch-server/main.go#L1-L17)
- [cmd/das-fault-server/main.go:1-18](file://cmd/das-fault-server/main.go#L1-L18)
- [configs/das-dispatch-server.yaml:1-138](file://configs/das-dispatch-server.yaml#L1-L138)
- [configs/das-fault-server.yaml:1-136](file://configs/das-fault-server.yaml#L1-L136)
- [configs/das-graph.yaml:1-117](file://configs/das-graph.yaml#L1-L117)

## 核心组件
- 服务入口：每个服务在cmd下提供main.go，初始化应用并运行HTTP/GRPC服务。
- 配置中心：各服务通过configs/*.yaml进行配置，支持环境变量覆盖。
- 消息中间件：RocketMQ与NATS并存，部分服务同时使用MQTT。
- 数据存储：关系型数据库（MySQL/达梦）与Redis缓存；图形服务额外依赖FalkorDB。

**章节来源**
- [readme.md:1-387](file://readme.md#L1-L387)
- [REPOWIKI.md:94-312](file://REPOWIKI.md#L94-L312)

## 架构总览
下图展示四服务与外部依赖的交互关系，包括HTTP调用、消息订阅/发布、数据库访问与缓存读写。

```mermaid
sequenceDiagram
participant Client as "客户端"
participant Config as "das-config-server"
participant Dispatch as "das-dispatch-server"
participant Fault as "das-fault-server"
participant Graph as "das-graph-server"
participant DB as "数据库"
participant Redis as "Redis"
participant MQ as "RocketMQ/NATS/MQTT"
Client->>Config : HTTP请求
Config->>DB : 读取/写入配置数据
Config->>Redis : 缓存配置/常量
Config->>MQ : 发布/订阅消息
Client->>Dispatch : HTTP请求
Dispatch->>DB : 业务数据存取
Dispatch->>Redis : 缓存/状态
Dispatch->>MQ : 消费/生产消息
Client->>Fault : HTTP请求
Fault->>DB : 故障记录/处理结果
Fault->>Redis : 临时状态
Fault->>MQ : 事件驱动处理
Client->>Graph : HTTP请求
Graph->>DB : 拓扑元数据
Graph->>FalkorDB : 图计算/查询
Graph->>MQ : 同步/异步通知
```

**图表来源**
- [configs/das-dispatch-server.yaml:1-138](file://configs/das-dispatch-server.yaml#L1-L138)
- [configs/das-fault-server.yaml:1-136](file://configs/das-fault-server.yaml#L1-L136)
- [configs/das-graph.yaml:1-117](file://configs/das-graph.yaml#L1-L117)

## 详细组件分析

### 构建与镜像优化（多阶段Dockerfile）
- 构建阶段：使用golang:1.24-alpine作为构建器，启用CGO=0以生成静态二进制，减少体积与依赖。
- 运行阶段：使用alpine或distroless基础镜像，仅拷贝可执行文件与必要配置文件。
- 缓存优化：先复制go.mod/go.sum并下载依赖，再复制源码，提升层缓存命中率。
- 安全加固：非root用户运行，最小权限原则。

建议的多阶段Dockerfile模板（以das-config-server为例，其他服务同理替换目标路径与输出名）：
- 构建阶段
  - FROM golang:1.24-alpine AS builder
  - WORKDIR /app
  - COPY go.mod go.sum ./
  - RUN go mod download
  - COPY . .
  - RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o das-config-server cmd/das-config-server/main.go
- 运行阶段
  - FROM alpine:latest
  - RUN addgroup -S app && adduser -S app -G app
  - USER app
  - COPY --from=builder /app/das-config-server /usr/local/bin/
  - COPY configs/das-config.yaml /etc/das-config.yaml
  - EXPOSE 41123
  - CMD ["das-config-server"]

注意：
- 若需内嵌Swagger文档，可在构建阶段执行swag init，并将生成的api-doc目录拷贝至运行镜像。
- 若需要嵌入SQL迁移文件，确保migrations目录存在且非空，避免编译失败。

**章节来源**
- [REPOWIKI.md:1327-1392](file://REPOWIKI.md#L1327-L1392)
- [readme.md:120-210](file://readme.md#L120-L210)

### 服务镜像构建说明
- das-config-server
  - 入口：cmd/das-config-server/main.go
  - 端口：默认HTTP 41123（参考配置与环境变量）
  - 依赖：数据库、Redis、RocketMQ、NATS、MQTT
- das-dispatch-server
  - 入口：cmd/das-dispatch-server/main.go
  - 端口：HTTP 20001（见配置insecure.bind-port）
  - 依赖：数据库、Redis、RocketMQ、MQTT
- das-fault-server
  - 入口：cmd/das-fault-server/main.go
  - 端口：HTTP 21006（见配置insecure.bind-port）
  - 依赖：数据库、Redis、RocketMQ、NATS、MQTT
- das-graph-server
  - 入口：internal/das-graph-server（对应cmd未列出，但配置显示HTTP 10800）
  - 端口：HTTP 10800（见配置insecure.bind-port）
  - 依赖：数据库、Redis、RocketMQ、MQTT、FalkorDB

**章节来源**
- [cmd/das-config-server/main.go:1-17](file://cmd/das-config-server/main.go#L1-L17)
- [cmd/das-dispatch-server/main.go:1-17](file://cmd/das-dispatch-server/main.go#L1-L17)
- [cmd/das-fault-server/main.go:1-18](file://cmd/das-fault-server/main.go#L1-L18)
- [configs/das-dispatch-server.yaml:14-21](file://configs/das-dispatch-server.yaml#L14-L21)
- [configs/das-fault-server.yaml:14-18](file://configs/das-fault-server.yaml#L14-L18)
- [configs/das-graph.yaml:12-16](file://configs/das-graph.yaml#L12-L16)

### Docker Compose编排（含依赖服务）
以下编排示例涵盖四服务与依赖（MySQL、Redis、RocketMQ、NATS、MQTT Broker）。请根据实际环境调整镜像版本、密码与端口映射。

- 关键要点
  - 使用自定义网络（如das-net）实现服务发现与隔离。
  - 通过volumes挂载配置文件与数据目录，便于持久化与热更新。
  - 通过environment注入环境变量，覆盖YAML中的占位符。
  - 为关键服务添加healthcheck，配合depends_on条件启动。

- 示例编排结构（概念性描述）
  - services:
    - mysql: 暴露3306，挂载data目录，设置root密码
    - redis: 暴露6379，可选密码
    - rocketmq: NameServer与Broker，暴露相应端口
    - nats: 暴露4222
    - emqx(mqtt): 暴露1883与Web管理端口
    - das-config-server: 依赖mysql/redis/rocketmq/nats/emqx，挂载配置，暴露41123
    - das-dispatch-server: 依赖mysql/redis/rocketmq/emqx，挂载配置，暴露20001
    - das-fault-server: 依赖mysql/redis/rocketmq/nats/emqx，挂载配置，暴露21006
    - das-graph-server: 依赖mysql/redis/rocketmq/emqx/falkordb，挂载配置，暴露10800
    - falkordb: 暴露16380，挂载data目录

- 健康检查示例（以MySQL为例）
  - healthcheck:
    - test: ["CMD", "mysqladmin", "ping", "-h", "localhost"]
    - interval: 10s
    - timeout: 5s
    - retries: 5

- 环境变量与配置挂载
  - 将configs/*.yaml映射到容器内固定路径（如/etc/configs/），并通过--config-path参数或环境变量指定。
  - 使用.env文件或docker-compose.yml中environment字段注入DM_HOST、REDIS_HOST、ROCKETMQ_*、NATS_*、EMQX_*等。

**章节来源**
- [configs/das-dispatch-server.yaml:23-44](file://configs/das-dispatch-server.yaml#L23-L44)
- [configs/das-fault-server.yaml:20-44](file://configs/das-fault-server.yaml#L20-L44)
- [configs/das-graph.yaml:23-36](file://configs/das-graph.yaml#L23-L36)
- [readme.md:82-118](file://readme.md#L82-L118)

### 环境变量配置管理与配置文件挂载策略
- 环境变量覆盖
  - 配置文件中广泛使用${VAR:default}语法，例如DM_HOST、REDIS_HOST、ROCKETMQ_USERNAME等。
  - 建议在Compose中使用environment或.env统一注入，避免硬编码。
- 配置文件挂载
  - 将configs目录映射到容器内只读路径，便于集中管理与灰度切换。
  - 对于SQLite场景，需将数据目录映射到宿主机卷，防止容器重启丢失数据。
- 注意事项
  - SQL Migration要求migrations目录非空，否则编译失败。
  - 生产环境建议关闭auto-migrate，由独立迁移工具控制DDL变更。

**章节来源**
- [readme.md:82-118](file://readme.md#L82-L118)
- [readme.md:145-210](file://readme.md#L145-L210)
- [configs/das-dispatch-server.yaml:23-44](file://configs/das-dispatch-server.yaml#L23-L44)
- [configs/das-fault-server.yaml:20-44](file://configs/das-fault-server.yaml#L20-L44)
- [configs/das-graph.yaml:23-36](file://configs/das-graph.yaml#L23-L36)

### 容器网络配置与服务间通信设置
- 网络模型
  - 使用自定义bridge网络，服务间通过服务名解析。
  - 对外暴露端口时，建议限制IP白名单或使用反向代理。
- 服务间HTTP调用
  - 通过client.*.http.base-path配置，结合环境变量注入内部地址。
  - 示例：DAS_GRAPH_SERVER、DAS_CONFIG_SERVER等。
- 消息中间件
  - RocketMQ：name-srvs与credentials通过配置注入。
  - NATS：url、username、password通过配置注入。
  - MQTT：tcp://${HOST_IP}:${EMQX_PORT}形式连接。

**章节来源**
- [readme.md:31-63](file://readme.md#L31-L63)
- [configs/das-dispatch-server.yaml:36-50](file://configs/das-dispatch-server.yaml#L36-L50)
- [configs/das-fault-server.yaml:75-93](file://configs/das-fault-server.yaml#L75-L93)
- [configs/das-graph.yaml:56-69](file://configs/das-graph.yaml#L56-L69)

### 健康检查、日志收集与卷持久化
- 健康检查
  - 服务开启/healthz路由，可通过curl或k8s探针检测。
  - 依赖服务（如MySQL、Redis）应配置健康检查，避免主服务提前启动。
- 日志收集
  - 支持console与json格式，生产建议使用json并输出到stdout，由日志采集器收集。
  - 可将log目录映射到宿主机，便于本地调试。
- 卷持久化
  - 数据库文件（SQLite）与图数据库数据目录需持久化。
  - 配置文件与日志目录建议只读挂载，避免误改。

**章节来源**
- [configs/das-dispatch-server.yaml:6-12](file://configs/das-dispatch-server.yaml#L6-L12)
- [configs/das-fault-server.yaml:6-12](file://configs/das-fault-server.yaml#L6-L12)
- [configs/das-graph.yaml:6-10](file://configs/das-graph.yaml#L6-L10)
- [configs/das-dispatch-server.yaml:71-89](file://configs/das-dispatch-server.yaml#L71-L89)
- [configs/das-fault-server.yaml:95-112](file://configs/das-fault-server.yaml#L95-L112)
- [configs/das-graph.yaml:71-88](file://configs/das-graph.yaml#L71-L88)

### 完整启动脚本与故障排查命令
- 启动脚本（示例流程）
  - 准备.env与configs目录
  - docker compose up -d
  - 等待依赖健康检查通过
  - 验证服务端口与/healthz
- 常用排查命令
  - docker compose logs -f <service>
  - docker exec -it <container> sh
  - curl http://<host>:<port>/healthz
  - 查看数据库连通性：mysqladmin ping -h <db-host>
  - 检查消息中间件：nats-top、rocketmq-console、emqx控制台

[本节为通用操作指导，不直接分析具体源文件]

## 依赖分析
- 服务耦合
  - 配置中心为其他服务提供基础配置与字典数据。
  - 调度与故障服务强依赖消息中间件进行事件驱动。
  - 图形服务依赖图数据库进行拓扑计算。
- 外部依赖
  - MySQL/达梦：结构化数据持久化。
  - Redis：热点数据与分布式锁。
  - RocketMQ/NATS：高吞吐消息通道。
  - MQTT：设备侧接入与指令下发。
  - FalkorDB：图结构存储与查询。

```mermaid
graph LR
Config["das-config-server"] --> DB["数据库"]
Config --> Redis["Redis"]
Config --> MQ["RocketMQ/NATS/MQTT"]
Dispatch["das-dispatch-server"] --> DB
Dispatch --> Redis
Dispatch --> MQ
Fault["das-fault-server"] --> DB
Fault --> Redis
Fault --> MQ
Graph["das-graph-server"] --> DB
Graph --> Redis
Graph --> MQ
Graph --> Falkor["FalkorDB"]
```

**图表来源**
- [configs/das-dispatch-server.yaml:23-44](file://configs/das-dispatch-server.yaml#L23-L44)
- [configs/das-fault-server.yaml:20-44](file://configs/das-fault-server.yaml#L20-L44)
- [configs/das-graph.yaml:23-36](file://configs/das-graph.yaml#L23-L36)

**章节来源**
- [readme.md:1-63](file://readme.md#L1-L63)
- [REPOWIKI.md:94-312](file://REPOWIKI.md#L94-L312)

## 性能考虑
- 构建优化
  - 使用多阶段构建与静态链接，减小镜像体积。
  - 利用层缓存，优先下载依赖。
- 运行优化
  - 合理设置数据库连接池与超时时间。
  - 消息消费者并发度与批处理策略调优。
  - 日志级别在生产环境调整为info或warn，减少IO开销。
- 资源限制
  - 为容器设置CPU与内存上限，避免资源争用。
  - 使用只读根文件系统，提升安全性与稳定性。

[本节为通用指导，不直接分析具体源文件]

## 故障排查指南
- 常见问题
  - 配置加载失败：检查环境变量是否覆盖正确，配置文件路径是否挂载成功。
  - 数据库连接失败：确认host/port/用户名/密码，检查防火墙与安全组。
  - 消息中间件不可用：检查NameServer/Broker/NATS/MQTT端口与认证信息。
  - 健康检查失败：确认/healthz路由可用，服务进程存活。
- 定位步骤
  - 查看服务日志：docker compose logs -f
  - 进入容器调试：docker exec -it
  - 检查依赖健康：分别对MySQL/Redis/MQ/NATS/MQTT执行连通性测试
  - 校验配置：打印最终生效的配置项，确认环境变量优先级

**章节来源**
- [configs/das-dispatch-server.yaml:71-89](file://configs/das-dispatch-server.yaml#L71-L89)
- [configs/das-fault-server.yaml:95-112](file://configs/das-fault-server.yaml#L95-L112)
- [configs/das-graph.yaml:71-88](file://configs/das-graph.yaml#L71-L88)

## 结论
通过多阶段Dockerfile与Docker Compose编排，可实现DAS-Go系统的高效构建与稳定运行。合理的配置管理、网络规划与健康检查是保障生产环境可靠性的关键。建议在生产环境关闭自动迁移、启用JSON日志与外部采集、并对所有依赖服务实施健康检查与资源限制。

[本节为总结性内容，不直接分析具体源文件]

## 附录
- 环境变量清单（示例）
  - DM_HOST、DM_PORT、DM_USERNAME、DM_PASSWORD
  - REDIS_HOST、REDIS_PORT、REDIS_PASSWORD
  - ROCKETMQ_HOST、ROCKETMQ_PORT、ROCKETMQ_USERNAME、ROCKETMQ_PASSWORD
  - NATS_URL、NATS_USERNAME、NATS_PASSWORD
  - EMQX_HOST、EMQX_PORT、EMQX_PASSWORD
  - DAS_GRAPH_SERVER、DAS_CONFIG_SERVER
- 端口映射（示例）
  - das-config-server: 41123
  - das-dispatch-server: 20001
  - das-fault-server: 21006
  - das-graph-server: 10800
  - MySQL: 3306
  - Redis: 6379
  - RocketMQ: 9876/10911
  - NATS: 4222
  - MQTT: 1883
  - FalkorDB: 16380

[本节为补充信息，不直接分析具体源文件]