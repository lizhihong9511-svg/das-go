# 故障处理服务 (das-fault-server)

<cite>
**本文引用的文件**   
- [main.go](file://cmd/das-fault-server/main.go)
- [app.go](file://internal/das-fault-server/app.go)
- [router.go](file://internal/das-fault-server/router.go)
- [das-fault-server.yaml](file://configs/das-fault-server.yaml)
- [fault_process_service.go](file://internal/das-fault-server/service/fault_process_service.go)
- [fault_section_judge_service.go](file://internal/das-fault-server/service/fault_section_judge_service.go)
- [fa_load_transfer_server.go](file://internal/das-fault-server/service/fa_load_transfer_server.go)
- [topo_transfer_block_and_route.go](file://internal/das-fault-server/service/topo_transfer_block_and_route.go)
- [fa_basic_function.go](file://internal/das-fault-server/service/fa_basic_function.go)
- [fault_recovery_process.go](file://internal/das-fault-server/service/fault_recovery_process.go)
- [fault_controller.go](file://internal/das-fault-server/controller/fault_controller.go)
- [protection_type_enum.go](file://internal/das-fault-server/enums/protection_type_enum.go)
- [fault_constant.go](file://internal/das-fault-server/constant/fault_constant.go)
- [fault_info.go](file://internal/das-fault-server/api/fault_info.go)
- [nats_client.go](file://internal/pkg/message/nats_client.go)
- [natsconsumer.go](file://internal/das-fault-server/natsconsumer/natsconsumer.go)
- [yx_change_consumer.go](file://internal/das-fault-server/natsconsumer/yx_change_consumer.go)
- [save_yx_change_consumer.go](file://internal/das-fault-server/natsconsumer/save_yx_change_consumer.go)
- [nats_options.go](file://internal/pkg/options/nats_options.go)
</cite>

## 更新摘要
**变更内容**   
- 重构NATS初始化架构，采用集中式消息包管理模式
- 简化initNATS()函数实现，移除直接客户端管理逻辑
- 引入共享消费者注册模式，统一消费者生命周期管理
- 新增NATS消费者注册中心，支持多主题订阅和队列组负载均衡

## 目录
1. [简介](#简介)
2. [项目结构](#项目结构)
3. [核心组件](#核心组件)
4. [架构总览](#架构总览)
5. [详细组件分析](#详细组件分析)
6. [依赖关系分析](#依赖关系分析)
7. [性能与可靠性考虑](#性能与可靠性考虑)
8. [故障排查指南](#故障排查指南)
9. [结论](#结论)
10. [附录：状态机与流程图](#附录状态机与流程图)

## 简介
本文件面向配电网自动化系统中的"故障处理服务（das-fault-server）"，系统性阐述其在故障检测、定位、隔离与恢复中的关键作用。重点覆盖：
- 基于遥信信号变化的故障识别逻辑
- 单侧电源与双侧电源网络的故障区段判断策略
- 自动恢复流程：负荷转供策略、开关操作序列生成与执行监控
- 保护动作分析：不同保护类型的动作逻辑与配合关系
- 完整的故障处理流程图与状态机定义
- 实际案例与分析评估方法

**更新** 本次更新重点介绍了NATS消息系统的重构优化，包括集中式客户端管理和共享消费者注册模式的实现。

## 项目结构
服务采用分层架构，入口程序负责应用初始化、中间件注册、HTTP路由装配以及外部消息总线（MQTT/NATS）订阅；业务层由多个服务组成，分别承担故障记录、区间判断、负荷转供、拓扑搜索等职责；数据访问通过Redis缓存与外部图拓扑服务、设备与遥控服务交互。

```mermaid
graph TB
subgraph "进程入口"
M["main.go"] --> A["app.go<br/>应用启动/配置/中间件"]
A --> R["router.go<br/>Gin路由/中间件/Swagger"]
end
subgraph "消息系统重构"
NATS["集中式NATS客户端<br/>nats_client.go"]
REG["消费者注册中心<br/>natsconsumer.go"]
SUB1["遥信变化处理器<br/>yx_change_consumer.go"]
SUB2["数据保存处理器<br/>save_yx_change_consumer.go"]
end
subgraph "控制器层"
C1["fault_controller.go"]
end
subgraph "服务层"
S1["fault_recovery_process.go"]
S2["fault_section_judge_service.go"]
S3["fa_load_transfer_server.go"]
S4["topo_transfer_block_and_route.go"]
S5["fa_basic_function.go"]
S6["fault_process_service.go"]
end
subgraph "外部依赖"
DB["Redis(DB0/DB1)"]
TOP["拓扑服务(图计算)"]
YFK["设备/遥信/遥控服务"]
MQTT["MQTT"]
NATSSRV["NATS服务器"]
end
C1 --> S1
S1 --> S2
S1 --> S3
S3 --> S4
S2 --> S5
S3 --> S5
S1 --> S6
S2 --> DB
S3 --> DB
S5 --> DB
S2 --> TOP
S3 --> TOP
S5 --> YFK
S2 --> YFK
S3 --> YFK
A --> MQTT
A --> NATS
NATS --> REG
REG --> SUB1
REG --> SUB2
SUB1 --> NATSSRV
SUB2 --> NATSSRV
```

**图示来源**
- [app.go:121-127](file://internal/das-fault-server/app.go#L121-L127)
- [nats_client.go:35-61](file://internal/pkg/message/nats_client.go#L35-L61)
- [natsconsumer.go:15-37](file://internal/das-fault-server/natsconsumer/natsconsumer.go#L15-L37)
- [yx_change_consumer.go:23-28](file://internal/das-fault-server/natsconsumer/yx_change_consumer.go#L23-L28)
- [save_yx_change_consumer.go:38-50](file://internal/das-fault-server/natsconsumer/save_yx_change_consumer.go#L38-L50)

章节来源
- [main.go:1-18](file://cmd/das-fault-server/main.go#L1-L18)
- [app.go:27-93](file://internal/das-fault-server/app.go#L27-L93)
- [router.go:22-53](file://internal/das-fault-server/router.go#L22-L53)
- [das-fault-server.yaml:1-138](file://configs/das-fault-server.yaml#L1-L138)

## 核心组件
- 应用启动与中间件
  - 初始化日志、多数据源、Redis、SkyWalking链路追踪、MQTT/NATS客户端并注册订阅者
  - 安装Gin中间件（链路追踪、TokenID设置）、Swagger文档、全局404处理
- **重构的NATS消息系统**
  - 集中式NATS客户端管理，提供统一的连接池和生命周期控制
  - 消费者注册中心，支持动态注册和管理多个消息处理器
  - 共享消费者模式，避免重复连接和资源浪费
- 控制器
  - 提供下发遥控命令的REST接口，用于人工干预或流程驱动
- 故障自愈编排服务
  - 统一入口：读取线路FA阶段配置，写入故障发生时刻数据，调用故障区间判断，按配置生成隔离/转供方案，必要时自动执行
- 故障区间判断服务
  - 基于遥信变化与保护类型匹配，结合拓扑与开关状态，判定故障区段，输出边界开关集合
- 负荷转供服务
  - 在已知故障区段基础上，搜索可转供路径与块，计算备用容量与负荷，生成隔离/转供操作票，支持手动/自动模式
- 拓扑搜索工具
  - 支持BFS/DFS、两侧方向搜索，过滤故障边界与不可转供设备，识别联络开关与隔离点
- 基础功能工具
  - 读写Redis中的故障记录、节点拓扑、父子关系、遥信映射、保护测点MRID选择、区域着色、遥控命令封装等
- 故障过程服务
  - 将"故障发生"和"判断依据"等关键信息持久化到Redis队列/键值中，便于追溯与展示

**更新** 新增了重构的NATS消息系统组件，实现了集中式管理和共享消费者模式。

章节来源
- [app.go:27-93](file://internal/das-fault-server/app.go#L27-L93)
- [app.go:121-127](file://internal/das-fault-server/app.go#L121-L127)
- [nats_client.go:35-61](file://internal/pkg/message/nats_client.go#L35-L61)
- [natsconsumer.go:15-37](file://internal/das-fault-server/natsconsumer/natsconsumer.go#L15-L37)
- [router.go:22-53](file://internal/das-fault-server/router.go#L22-L53)
- [fault_controller.go:27-65](file://internal/das-fault-server/controller/fault_controller.go#L27-L65)
- [fault_recovery_process.go:75-118](file://internal/das-fault-server/service/fault_recovery_process.go#L75-L118)
- [fault_section_judge_service.go:79-149](file://internal/das-fault-server/service/fault_section_judge_service.go#L79-L149)
- [fa_load_transfer_server.go:117-153](file://internal/das-fault-server/service/fa_load_transfer_server.go#L117-L153)
- [topo_transfer_block_and_route.go:114-143](file://internal/das-fault-server/service/topo_transfer_block_and_route.go#L114-L143)
- [fa_basic_function.go:89-107](file://internal/das-fault-server/service/fa_basic_function.go#L89-L107)
- [fault_process_service.go:27-36](file://internal/das-fault-server/service/fault_process_service.go#L27-L36)

## 架构总览
服务以事件驱动为主，接收来自SCADA/采集系统的遥信变化事件，触发故障自愈流程；同时暴露REST接口供上层系统调用。对外依赖包括：
- 拓扑服务：查询馈线相关拓扑、母线分段路径、出线开关等
- 设备/遥信/遥控服务：获取设备属性、实时遥信、下发遥控指令
- Redis：存储故障记录、拓扑快照、区域着色、延时重试等
- MQTT/NATS：接收遥信变化、发布结果通知

**更新** NATS消息系统采用新的集中式架构，通过消费者注册中心统一管理所有消息处理器。

```mermaid
sequenceDiagram
participant SC as "SCADA/采集"
participant NATSSRV as "NATS服务器"
participant App as "应用(app.go)"
participant NATSClient as "集中式NATS客户端"
participant Registry as "消费者注册中心"
participant Handler1 as "遥信变化处理器"
participant Handler2 as "数据保存处理器"
participant MQ as "MQTT"
participant Ctrl as "控制器(fault_controller.go)"
participant Rec as "自愈编排(fault_recovery_process.go)"
participant Sec as "区间判断(fault_section_judge_service.go)"
participant Ld as "负荷转供(fa_load_transfer_server.go)"
participant Topo as "拓扑服务"
participant Yfk as "设备/遥信/遥控"
participant Rdb as "Redis"
SC->>NATSSRV : 遥信变化/告警
NATSSRV-->>App : 消息分发
App->>NATSClient : 初始化集中式客户端
NATSClient->>Registry : 创建注册中心
Registry->>Handler1 : 注册遥信变化处理器
Registry->>Handler2 : 注册数据保存处理器
Handler1->>Rec : 触发自愈流程(FaultInfoDTO)
Handler2->>Rdb : 保存遥信数据
Rec->>Rdb : 写入故障发生数据
Rec->>Sec : CurFaultSectionJudge(faultId)
Sec->>Topo : 查询馈线拓扑/母线分段
Sec->>Yfk : 查询遥信/设备信息
Sec->>Rdb : 写入判断依据/区域着色
Sec-->>Rec : 返回故障区段开关集合
alt 瞬时故障(保持合闸)
Rec-->>Ctrl : 结束(无需隔离转供)
else 永久故障
Rec->>Ld : MainLoadTransfer(...)
Ld->>Topo : 查询出线开关/全量拓扑
Ld->>Yfk : 查询额定电流/当前负荷
Ld->>Rdb : 计算转供块/路径/备用容量
Ld-->>Rec : 生成隔离/转供方案
opt 自动模式
Rec->>Ctrl : 执行方案(自动)
end
end
```

**图示来源**
- [app.go:121-127](file://internal/das-fault-server/app.go#L121-L127)
- [nats_client.go:35-61](file://internal/pkg/message/nats_client.go#L35-L61)
- [natsconsumer.go:15-37](file://internal/das-fault-server/natsconsumer/natsconsumer.go#L15-L37)
- [yx_change_consumer.go:23-28](file://internal/das-fault-server/natsconsumer/yx_change_consumer.go#L23-L28)
- [save_yx_change_consumer.go:38-50](file://internal/das-fault-server/natsconsumer/save_yx_change_consumer.go#L38-L50)
- [fault_recovery_process.go:75-118](file://internal/das-fault-server/service/fault_recovery_process.go#L75-L118)
- [fault_section_judge_service.go:79-149](file://internal/das-fault-server/service/fault_section_judge_service.go#L79-L149)
- [fa_load_transfer_server.go:117-153](file://internal/das-fault-server/service/fa_load_transfer_server.go#L117-L153)
- [fault_controller.go:27-65](file://internal/das-fault-server/controller/fault_controller.go#L27-L65)

## 详细组件分析

### 重构的NATS消息系统

#### 集中式NATS客户端管理
**更新** 新架构采用集中式NATS客户端管理，提供统一的连接池和生命周期控制。

- **核心特性**
  - 单例模式确保全局唯一客户端实例
  - 自动重连机制和连接健康检查
  - JetStream支持和普通模式兼容
  - 线程安全的连接管理和资源清理

- **主要功能**
  - `InitAndRegisterNATSConsumer()`: 初始化并注册消费者
  - `GetNATSClient()`: 获取全局客户端实例
  - `HealthCheck()`: 连接健康检查
  - `Publish()/Subscribe()`: 消息发布和订阅接口

```mermaid
classDiagram
class NATSClient {
+conn *nats.Conn
+js nats.JetStreamContext
+opts *NATSOptions
+mu sync.RWMutex
+closed bool
+InitAndRegisterNATSConsumer(registerFunc) *NATSConsumerRegistry
+GetNATSClient() *NATSClient
+HealthCheck(ctx) error
+Publish(ctx, subject, data) error
+Close() error
}
class NATSConsumerRegistry {
+client *NATSClient
+configs []ConsumerConfig
+mu sync.RWMutex
+started bool
+Register(config) error
+Start(ctx) error
}
class ConsumerConfig {
+Subject string
+QueueGroup string
+Handler nats.MsgHandler
+UseJetStream bool
+ManualAck bool
}
NATSClient --> NATSConsumerRegistry : 创建
NATSConsumerRegistry --> ConsumerConfig : 管理
```

**图示来源**
- [nats_client.go:20-27](file://internal/pkg/message/nats_client.go#L20-L27)
- [nats_client.go:318-324](file://internal/pkg/message/nats_client.go#L318-L324)
- [nats_client.go:309-316](file://internal/pkg/message/nats_client.go#L309-L316)

#### 共享消费者注册模式
**更新** 引入统一的消费者注册中心，支持动态注册和管理多个消息处理器。

- **注册流程**
  - 服务启动时调用`RegisterConsumers()`函数
  - 通过`registry.Register()`注册各个消费者处理器
  - 注册中心统一启动所有已注册的消费者
  - 支持队列组负载均衡和JetStream持久化

- **支持的消费者类型**
  - 遥信变化处理器：处理断路器跳闸事件
  - 数据保存处理器：持久化遥信数据和前端通知

```mermaid
flowchart TD
A["服务启动"] --> B["调用initNATS()"]
B --> C["message.InitAndRegisterNATSConsumer()"]
C --> D["初始化NATS客户端"]
D --> E["创建消费者注册中心"]
E --> F["调用RegisterConsumers()"]
F --> G["注册遥信变化处理器"]
F --> H["注册数据保存处理器"]
G --> I["registry.Register()"]
H --> I
I --> J["registry.Start()"]
J --> K["启动所有消费者"]
K --> L["消费者就绪"]
```

**图示来源**
- [app.go:121-127](file://internal/das-fault-server/app.go#L121-L127)
- [nats_client.go:35-61](file://internal/pkg/message/nats_client.go#L35-L61)
- [natsconsumer.go:15-37](file://internal/das-fault-server/natsconsumer/natsconsumer.go#L15-L37)

#### 简化的initNATS()函数
**更新** initNATS()函数被大幅简化，移除了直接的客户端管理逻辑。

- **重构前**：需要手动管理NATS连接、消费者注册、错误处理等复杂逻辑
- **重构后**：仅需一行代码调用集中式初始化函数

```go
// 重构后的简化实现
func initNATS() error {
    _, err := message.InitAndRegisterNATSConsumer(natsconsumer.RegisterConsumers)
    if err != nil {
        return fmt.Errorf("初始化NATS消费者失败: %w", err)
    }
    return nil
}
```

**章节来源**
- [app.go:121-127](file://internal/das-fault-server/app.go#L121-L127)
- [nats_client.go:35-61](file://internal/pkg/message/nats_client.go#L35-L61)
- [natsconsumer.go:15-37](file://internal/das-fault-server/natsconsumer/natsconsumer.go#L15-L37)

### 故障自愈编排服务（FaultRecoveryProcessService）
- 职责
  - 校验输入参数，加载线路FA阶段配置
  - 写入"故障发生时刻"数据，推送告警
  - 调用区间判断服务，根据是否瞬时故障分流
  - 按FA阶段（仅定位/仅隔离/自动隔离+恢复）生成并可选执行方案
- 关键流程
  - 读取Redis中的故障记录表与线路配置
  - 若为瞬时故障（断路器保持合闸），直接结束
  - 否则进入隔离/转供流程，支持手动/自动两种执行方式

```mermaid
flowchart TD
Start(["开始"]) --> Check["校验faultId/graphId"]
Check --> LoadCfg["加载线路FA阶段配置"]
LoadCfg --> WriteOccure["写入故障发生数据"]
WriteOccure --> Judge["调用区间判断(CurFaultSectionJudge)"]
Judge --> KeepClose{"是否瞬时故障?"}
KeepClose --> |是| End1(["结束(无需隔离转供)"])
KeepClose --> |否| Stage{"FA阶段"}
Stage --> |仅定位| GenPlan1["生成未执行隔离转供方案"]
Stage --> |仅隔离| GenPlan2["生成隔离方案(可自动执行)"]
Stage --> |自动隔离+恢复| GenPlan3["生成隔离+恢复方案(可自动执行)"]
GenPlan1 --> End2(["结束"])
GenPlan2 --> End3(["结束"])
GenPlan3 --> End4(["结束"])
```

**图示来源**
- [fault_recovery_process.go:75-118](file://internal/das-fault-server/service/fault_recovery_process.go#L75-L118)
- [fault_recovery_process.go:119-179](file://internal/das-fault-server/service/fault_recovery_process.go#L119-L179)
- [fault_recovery_process.go:181-318](file://internal/das-fault-server/service/fault_recovery_process.go#L181-L318)

章节来源
- [fault_recovery_process.go:75-118](file://internal/das-fault-server/service/fault_recovery_process.go#L75-L118)
- [fault_recovery_process.go:119-179](file://internal/das-fault-server/service/fault_recovery_process.go#L119-L179)
- [fault_recovery_process.go:181-318](file://internal/das-fault-server/service/fault_recovery_process.go#L181-L318)

### 故障区间判断服务（FaultSectionJudgeService）
- 职责
  - 基于跳闸开关、保护类型与遥信变化，判定故障区段
  - 维护上下文（父设备、下游设备、保护信号、真实故障设备等）
  - 输出故障区段边界开关集合，并更新区域着色与判断依据
- 算法要点
  - 从拓扑服务获取馈线相关拓扑与母线分段路径
  - 收集所有开关及其保护遥信映射，确定最优先保护类型
  - 递归遍历跳闸开关下游分支，匹配保护类型一致性
  - 对边界设备检查终端在线、退投运状态、保护测点配置
  - 使用"事故总"与具体保护类型的优先级规则进行匹配
- 保护类型与匹配逻辑
  - 支持：事故总、过流、速断、零序、接地
  - 当跳闸端为"事故总"时，需与末端设备的过流/速断/零序/接地等具体类型一致
  - 当跳闸端为具体类型时，要求末端设备具备对应类型且非"事故总"

```mermaid
classDiagram
class FaultSectionJudgeService {
+CurFaultSectionJudge(faultRecordId) []*SwitchDTO
-conAfterBrachFaultSingle(devId, initType, mapBef, ctx) bool
-judgeFaultEndEquipment(allDev, endDevId, ctx) string
-conbeforeBrachFaultSingle(endDevId, ctx) bool
-isTrueFaultSingle(endDev, ctx) bool
-istrueFaTermSingle(endDevId, ctx) bool
}
class FaBasicFunction {
+GetNodes(id) map[string]*SwitchDTO
+GetAllSwitchDTO(id) map[string]map[string]struct{}
+DevYxMap(equipId,fcbId) map[string]int
+GetFaPromrid(equipId,fcbId) string
+SetFaultdevProRecord(equipId,fcbId,faultId) error
}
FaultSectionJudgeService --> FaBasicFunction : "使用"
```

**图示来源**
- [fault_section_judge_service.go:27-77](file://internal/das-fault-server/service/fault_section_judge_service.go#L27-L77)
- [fault_section_judge_service.go:79-149](file://internal/das-fault-server/service/fault_section_judge_service.go#L79-L149)
- [fault_section_judge_service.go:496-540](file://internal/das-fault-server/service/fault_section_judge_service.go#L496-L540)
- [fault_section_judge_service.go:542-585](file://internal/das-fault-server/service/fault_section_judge_service.go#L542-L585)
- [fault_section_judge_service.go:587-650](file://internal/das-fault-server/service/fault_section_judge_service.go#L587-L650)
- [fault_section_judge_service.go:652-722](file://internal/das-fault-server/service/fault_section_judge_service.go#L652-L722)
- [fault_section_judge_service.go:724-800](file://internal/das-fault-server/service/fault_section_judge_service.go#L724-L800)
- [fa_basic_function.go:183-203](file://internal/das-fault-server/service/fa_basic_function.go#L183-L203)
- [fa_basic_function.go:228-274](file://internal/das-fault-server/service/fa_basic_function.go#L228-L274)
- [fa_basic_function.go:276-340](file://internal/das-fault-server/service/fa_basic_function.go#L276-L340)
- [fa_basic_function.go:342-398](file://internal/das-fault-server/service/fa_basic_function.go#L342-L398)

章节来源
- [fault_section_judge_service.go:79-149](file://internal/das-fault-server/service/fault_section_judge_service.go#L79-L149)
- [fault_section_judge_service.go:496-540](file://internal/das-fault-server/service/fault_section_judge_service.go#L496-L540)
- [fault_section_judge_service.go:542-585](file://internal/das-fault-server/service/fault_section_judge_service.go#L542-L585)
- [fault_section_judge_service.go:587-650](file://internal/das-fault-server/service/fault_section_judge_service.go#L587-L650)
- [fault_section_judge_service.go:652-722](file://internal/das-fault-server/service/fault_section_judge_service.go#L652-L722)
- [fault_section_judge_service.go:724-800](file://internal/das-fault-server/service/fault_section_judge_service.go#L724-L800)
- [fa_basic_function.go:228-274](file://internal/das-fault-server/service/fa_basic_function.go#L228-L274)
- [fa_basic_function.go:276-340](file://internal/das-fault-server/service/fa_basic_function.go#L276-L340)
- [fa_basic_function.go:342-398](file://internal/das-fault-server/service/fa_basic_function.go#L342-L398)

### 负荷转供服务（FaLoadTransferService）
- 职责
  - 在已知故障区段基础上，搜索可转供路径与块
  - 计算各路径备用容量与块负荷，生成隔离/转供操作票
  - 支持手动/自动执行，失败设备延迟重试
- 关键步骤
  - 查询出线开关与馈线拓扑（单馈线与全量拓扑）
  - 构建"不可转供设备集合"（故障区段+已搜索设备）
  - 筛选停电设备中的LS/BS开关作为候选转供设备
  - 对每个候选设备执行拓扑搜索，得到转供块与路径
  - 计算块负荷与路径备用容量，组装RouteAndBlock
  - 编制隔离操作票（区分电源侧/负荷侧隔离设备）
  - 自动模式下执行方案，手动模式下仅生成方案

```mermaid
flowchart TD
A["开始(MainLoadTransfer)"] --> B["查询出线开关/馈线拓扑"]
B --> C["加载线路配置/故障区域信息"]
C --> D["构建不可转供设备集合"]
D --> E["筛选停电设备中的LS/BS开关"]
E --> F["对每个候选设备执行拓扑搜索(Swknsrh)"]
F --> G["计算块负荷与路径备用容量"]
G --> H{"请求类型=隔离?"}
H --> |是| I["编制隔离操作票"]
H --> |否| J["执行转供计算/生成方案"]
I --> K["结束"]
J --> L{"自动模式?"}
L --> |是| M["自动执行方案"]
L --> |否| N["仅生成方案(手动)"]
M --> O["结束"]
N --> O
```

**图示来源**
- [fa_load_transfer_server.go:117-153](file://internal/das-fault-server/service/fa_load_transfer_server.go#L117-L153)
- [fa_load_transfer_server.go:177-228](file://internal/das-fault-server/service/fa_load_transfer_server.go#L177-L228)
- [fa_load_transfer_server.go:256-274](file://internal/das-fault-server/service/fa_load_transfer_server.go#L256-L274)
- [fa_load_transfer_server.go:330-401](file://internal/das-fault-server/service/fa_load_transfer_server.go#L330-L401)
- [fa_load_transfer_server.go:428-470](file://internal/das-fault-server/service/fa_load_transfer_server.go#L428-L470)
- [fa_load_transfer_server.go:541-621](file://internal/das-fault-server/service/fa_load_transfer_server.go#L541-L621)
- [fa_load_transfer_server.go:623-729](file://internal/das-fault-server/service/fa_load_transfer_server.go#L623-L729)
- [fa_load_transfer_server.go:731-800](file://internal/das-fault-server/service/fa_load_transfer_server.go#L731-L800)

章节来源
- [fa_load_transfer_server.go:117-153](file://internal/das-fault-server/service/fa_load_transfer_server.go#L117-L153)
- [fa_load_transfer_server.go:177-228](file://internal/das-fault-server/service/fa_load_transfer_server.go#L177-L228)
- [fa_load_transfer_server.go:256-274](file://internal/das-fault-server/service/fa_load_transfer_server.go#L256-L274)
- [fa_load_transfer_server.go:330-401](file://internal/das-fault-server/service/fa_load_transfer_server.go#L330-L401)
- [fa_load_transfer_server.go:428-470](file://internal/das-fault-server/service/fa_load_transfer_server.go#L428-L470)
- [fa_load_transfer_server.go:541-621](file://internal/das-fault-server/service/fa_load_transfer_server.go#L541-L621)
- [fa_load_transfer_server.go:623-729](file://internal/das-fault-server/service/fa_load_transfer_server.go#L623-L729)
- [fa_load_transfer_server.go:731-800](file://internal/das-fault-server/service/fa_load_transfer_server.go#L731-L800)

### 拓扑搜索工具（TopoTransferBlockAndRoute）
- 职责
  - 在给定起始设备与搜索策略下，识别转供块与路径
  - 排除故障边界设备，记录隔离开关
  - 标记联络开关与电源侧路径
- 搜索策略
  - BFS/DFS可选，电源侧/负荷侧/两侧方向可选
  - 连接检查：是否在转供块内、是否已处理、是否连通、是否允许
  - 遇到故障边界设备停止扩展并记录隔离点

```mermaid
flowchart TD
S["Swknsrh(startDevId)"] --> C1["conchk(startDevId)?"]
C1 --> |否| E1["结束(无效/排除)"]
C1 --> |是| K{"SearchKind=DFS?"}
K --> |是| DFS["dfsSearch(startDevId, level)"]
K --> |否| BFS["bfsSearch(startDevId)"]
DFS --> R["设置结果(RouteAndBlock)"]
BFS --> R
R --> E2["结束"]
```

**图示来源**
- [topo_transfer_block_and_route.go:114-143](file://internal/das-fault-server/service/topo_transfer_block_and_route.go#L114-L143)
- [topo_transfer_block_and_route.go:145-187](file://internal/das-fault-server/service/topo_transfer_block_and_route.go#L145-L187)
- [topo_transfer_block_and_route.go:189-200](file://internal/das-fault-server/service/topo_transfer_block_and_route.go#L189-200)

章节来源
- [topo_transfer_block_and_route.go:114-143](file://internal/das-fault-server/service/topo_transfer_block_and_route.go#L114-L143)
- [topo_transfer_block_and_route.go:145-187](file://internal/das-fault-server/service/topo_transfer_block_and_route.go#L145-L187)
- [topo_transfer_block_and_route.go:189-200](file://internal/das-fault-server/service/topo_transfer_block_and_route.go#L189-200)

### 基础功能工具（FaBasicFunction）
- 职责
  - 读写Redis中的故障记录、拓扑快照、父子关系、区域着色
  - 查询设备遥信映射与保护测点MRID，选择最小有效保护类型
  - 记录故障设备保护信号到操作票
  - 发送遥控命令（选择/执行/直接控制）
- 关键点
  - 保护类型常量：事故总、过流、速断、零序、接地
  - 保护测点MRID选择：优先排除"事故总"，取最小类型对应的测点
  - 遥控命令封装：通过设备Mrid与遥控点信息下发

```mermaid
classDiagram
class FaBasicFunction {
+GetMapBef(id) map[string]string
+GetAllSwitchDTO(id) map[string]map[string]struct{}
+GetNodes(id) map[string]*SwitchDTO
+GetLsColour() []*FaAreaOnlineVO
+DevYxMap(equipId,fcbId) map[string]int
+GetFaPromrid(equipId,fcbId) string
+SetFaultdevProRecord(equipId,fcbId,faultId) error
+SendYKCmd(switchDTO, cmdType, value, faultId, operationId) error
+GetSingleFaultRecordTable(id) *FaultRecordTable
+SetFaultRecordTable(id, data) error
}
```

**图示来源**
- [fa_basic_function.go:109-128](file://internal/das-fault-server/service/fa_basic_function.go#L109-L128)
- [fa_basic_function.go:158-181](file://internal/das-fault-server/service/fa_basic_function.go#L158-L181)
- [fa_basic_function.go:183-203](file://internal/das-fault-server/service/fa_basic_function.go#L183-L203)
- [fa_basic_function.go:205-226](file://internal/das-fault-server/service/fa_basic_function.go#L205-L226)
- [fa_basic_function.go:228-274](file://internal/das-fault-server/service/fa_basic_function.go#L228-L274)
- [fa_basic_function.go:276-340](file://internal/das-fault-server/service/fa_basic_function.go#L276-L340)
- [fa_basic_function.go:342-398](file://internal/das-fault-server/service/fa_basic_function.go#L342-L398)
- [fa_basic_function.go:499-559](file://internal/das-fault-server/service/fa_basic_function.go#L499-L559)
- [fa_basic_function.go:561-640](file://internal/das-fault-server/service/fa_basic_function.go#L561-L640)

章节来源
- [fa_basic_function.go:228-274](file://internal/das-fault-server/service/fa_basic_function.go#L228-L274)
- [fa_basic_function.go:276-340](file://internal/das-fault-server/service/fa_basic_function.go#L276-L340)
- [fa_basic_function.go:342-398](file://internal/das-fault-server/service/fa_basic_function.go#L342-L398)
- [fa_basic_function.go:499-559](file://internal/das-fault-server/service/fa_basic_function.go#L499-L559)
- [fa_basic_function.go:561-640](file://internal/das-fault-server/service/fa_basic_function.go#L561-L640)

### 故障过程服务（FaultProcessService）
- 职责
  - 将"故障发生时刻"与"判断依据"写入Redis，供前端展示与审计
- 关键点
  - 使用列表键聚合判定数据，便于批量消费
  - 超时控制与错误码包装

章节来源
- [fault_process_service.go:19-36](file://internal/das-fault-server/service/fault_process_service.go#L19-L36)
- [fault_process_service.go:38-71](file://internal/das-fault-server/service/fault_process_service.go#L38-L71)

### 控制器与API
- REST接口
  - POST /fault/faultYKCmd：根据faultId与faultStepType下发遥控命令
- 中间件
  - 链路追踪、TokenID设置、Swagger文档

章节来源
- [fault_controller.go:27-65](file://internal/das-fault-server/controller/fault_controller.go#L27-L65)
- [router.go:22-53](file://internal/das-fault-server/router.go#L22-L53)

### 枚举与常量
- 保护类型枚举：事故总、过流、速断、零序、接地
- 设备类型常量：断路器、负荷开关、隔离开关、地刀、变压器、交流线段、母线段等
- 故障处理阶段与Redis键前缀：故障记录、区域着色、控制失败设备、延时重试等

章节来源
- [protection_type_enum.go:10-43](file://internal/das-fault-server/enums/protection_type_enum.go#L10-L43)
- [fault_constant.go:10-75](file://internal/das-fault-server/constant/fault_constant.go#L10-L75)

## 依赖关系分析
- 内部耦合
  - 自愈编排服务组合区间判断与负荷转供服务，形成主流程
  - 区间判断与负荷转供均依赖基础功能工具进行Redis读写与外部服务调用
  - 拓扑搜索工具被负荷转供服务复用，实现通用搜索能力
  - **重构的NATS系统**：应用层通过集中式客户端与消费者注册中心交互，解耦了具体的消息处理逻辑
- 外部依赖
  - 拓扑服务：提供馈线拓扑、母线分段路径、出线开关等
  - 设备/遥信/遥控服务：提供设备属性、实时遥信、遥控下发
  - Redis：存储故障记录、拓扑快照、区域着色、延时重试等
  - MQTT/NATS：接收遥信变化、发布结果通知

**更新** NATS依赖关系重构，采用集中式客户端管理和共享消费者模式。

```mermaid
graph LR
Rec["fault_recovery_process.go"] --> Sec["fault_section_judge_service.go"]
Rec --> Ld["fa_load_transfer_server.go"]
Sec --> Basic["fa_basic_function.go"]
Ld --> Basic
Ld --> Topo["topo_transfer_block_and_route.go"]
Sec --> Topo
Basic --> Rdb["Redis"]
Sec --> TopoSvc["拓扑服务"]
Ld --> TopoSvc
Basic --> Yfk["设备/遥信/遥控服务"]
Sec --> Yfk
Ld --> Yfk
App["app.go"] --> NATSClient["集中式NATS客户端"]
NATSClient --> Registry["消费者注册中心"]
Registry --> YXHandler["遥信变化处理器"]
Registry --> SaveHandler["数据保存处理器"]
YXHandler --> Rec
SaveHandler --> Basic
```

**图示来源**
- [fault_recovery_process.go:75-118](file://internal/das-fault-server/service/fault_recovery_process.go#L75-L118)
- [fault_section_judge_service.go:79-149](file://internal/das-fault-server/service/fault_section_judge_service.go#L79-L149)
- [fa_load_transfer_server.go:117-153](file://internal/das-fault-server/service/fa_load_transfer_server.go#L117-L153)
- [fa_basic_function.go:89-107](file://internal/das-fault-server/service/fa_basic_function.go#L89-L107)
- [topo_transfer_block_and_route.go:114-143](file://internal/das-fault-server/service/topo_transfer_block_and_route.go#L114-L143)
- [app.go:121-127](file://internal/das-fault-server/app.go#L121-L127)
- [nats_client.go:35-61](file://internal/pkg/message/nats_client.go#L35-L61)
- [natsconsumer.go:15-37](file://internal/das-fault-server/natsconsumer/natsconsumer.go#L15-L37)
- [yx_change_consumer.go:23-28](file://internal/das-fault-server/natsconsumer/yx_change_consumer.go#L23-L28)
- [save_yx_change_consumer.go:38-50](file://internal/das-fault-server/natsconsumer/save_yx_change_consumer.go#L38-L50)

章节来源
- [fault_recovery_process.go:75-118](file://internal/das-fault-server/service/fault_recovery_process.go#L75-L118)
- [fault_section_judge_service.go:79-149](file://internal/das-fault-server/service/fault_section_judge_service.go#L79-L149)
- [fa_load_transfer_server.go:117-153](file://internal/das-fault-server/service/fa_load_transfer_server.go#L117-L153)
- [fa_basic_function.go:89-107](file://internal/das-fault-server/service/fa_basic_function.go#L89-L107)
- [topo_transfer_block_and_route.go:114-143](file://internal/das-fault-server/service/topo_transfer_block_and_route.go#L114-L143)
- [app.go:121-127](file://internal/das-fault-server/app.go#L121-L127)
- [nats_client.go:35-61](file://internal/pkg/message/nats_client.go#L35-L61)
- [natsconsumer.go:15-37](file://internal/das-fault-server/natsconsumer/natsconsumer.go#L15-L37)

## 性能与可靠性考虑
- 拓扑查询优化
  - 先查询单馈线拓扑，再按需查询全量拓扑，减少不必要的数据传输
- 搜索策略选择
  - 默认BFS，适合快速发现最短路径；DFS可用于深度探索特定分支
- 设备过滤
  - 提前构建"不可转供设备集合"，避免重复计算与无效搜索
- 负载计算
  - 从Redis获取最新负荷统计，避免频繁IO；异常捕获兜底为零
- 延时重试
  - 无有效转供路径时，加入延时重试队列，提升成功率
- 并发与锁
  - 使用Redis Hash/Set/List等原子操作，降低竞争风险
- 可观测性
  - SkyWalking链路追踪、结构化日志、指标暴露
- **重构的NATS系统优势**
  - 连接池复用：避免重复创建NATS连接，提升性能
  - 资源管理：统一的连接生命周期管理，防止资源泄漏
  - 负载均衡：通过队列组实现消费者间的消息负载均衡
  - 容错性：自动重连机制和连接健康检查，提升系统稳定性

**更新** 新增了重构NATS系统的性能和可靠性优势说明。

[本节为通用指导，不直接分析具体文件]

## 故障排查指南
- 常见问题
  - 无实时电源点：检查拓扑服务返回与母线分段路径查询
  - 终端不在线：检查设备活跃状态键是否存在且值为在线
  - 保护测点缺失：确认设备配置了相应保护遥信点号
  - 设备退运：检查设备调试状态与运行状态
  - 遥控失败：记录失败设备集合，后续流程跳过或重试
  - **NATS连接问题**：检查NATS服务器配置、网络连接、认证信息
  - **消费者注册失败**：验证消费者处理器是否正确注册，主题名称是否匹配
  - **消息处理异常**：查看消费者日志，确认消息格式和处理逻辑
- 定位手段
  - 查看Redis中的故障记录、区域着色、判断依据
  - 检查MQTT/NATS消息是否到达与处理
  - 查看链路追踪与日志，定位外部服务调用失败
  - **NATS系统诊断**：使用`HealthCheck()`方法检查连接状态，查看连接统计信息

**更新** 新增了NATS相关的故障排查指南。

章节来源
- [fault_section_judge_service.go:587-650](file://internal/das-fault-server/service/fault_section_judge_service.go#L587-L650)
- [fa_load_transfer_server.go:541-621](file://internal/das-fault-server/service/fa_load_transfer_server.go#L541-L621)
- [fa_basic_function.go:228-274](file://internal/das-fault-server/service/fa_basic_function.go#L228-L274)
- [nats_client.go:201-218](file://internal/pkg/message/nats_client.go#L201-L218)

## 结论
故障处理服务通过"自愈编排—区间判断—负荷转供—拓扑搜索—基础工具"的分层设计，实现了从遥信变化到自动隔离与恢复的闭环。其核心在于：
- 基于保护类型匹配的精准区段定位
- 灵活的拓扑搜索与路径选择
- 完善的方案生成与执行机制（支持手动/自动）
- 健壮的异常处理与可观测性
- **重构的NATS消息系统**：采用集中式客户端管理和共享消费者注册模式，提升了系统的可维护性和扩展性

**更新** 强调了重构NATS系统带来的架构改进和性能提升。

[本节为总结，不直接分析具体文件]

## 附录：状态机与流程图

### 故障处理状态机
```mermaid
stateDiagram-v2
[*] --> 暂态
暂态 --> 判定中 : "收到遥信变化"
判定中 --> 瞬时故障 : "保持合闸"
判定中 --> 永久故障 : "跳闸且非瞬时"
瞬时故障 --> 结束
永久故障 --> 隔离转供
隔离转供 --> 自动执行 : "自动模式"
隔离转供 --> 手动执行 : "手动模式"
自动执行 --> 结束
手动执行 --> 结束
```

[此图为概念性状态机，不直接映射具体源码文件]

### 完整故障处理流程图
```mermaid
flowchart TD
A["遥信变化/告警"] --> B["应用启动/订阅"]
B --> C["自愈编排(FaultRecoveryProcessRun)"]
C --> D["写入故障发生数据"]
D --> E["区间判断(CurFaultSectionJudge)"]
E --> F{"瞬时故障?"}
F --> |是| G["结束(无需隔离转供)"]
F --> |否| H["按FA阶段生成方案"]
H --> I["隔离/转供方案"]
I --> J{"自动模式?"}
J --> |是| K["自动执行方案"]
J --> |否| L["仅生成方案(手动)"]
K --> M["结束"]
L --> M
```

**图示来源**
- [fault_recovery_process.go:75-118](file://internal/das-fault-server/service/fault_recovery_process.go#L75-L118)
- [fault_section_judge_service.go:79-149](file://internal/das-fault-server/service/fault_section_judge_service.go#L79-L149)
- [fa_load_transfer_server.go:117-153](file://internal/das-fault-server/service/fa_load_transfer_server.go#L117-L153)

### NATS消息处理流程图
**更新** 新增重构后的NATS消息处理流程图。

```mermaid
flowchart TD
A["NATS服务器"] --> B["集中式NATS客户端"]
B --> C["消费者注册中心"]
C --> D["遥信变化处理器"]
C --> E["数据保存处理器"]
D --> F["故障自愈流程"]
E --> G["Redis数据存储"]
F --> H["故障处理结果"]
G --> I["前端通知"]
```

**图示来源**
- [nats_client.go:35-61](file://internal/pkg/message/nats_client.go#L35-L61)
- [natsconsumer.go:15-37](file://internal/das-fault-server/natsconsumer/natsconsumer.go#L15-L37)
- [yx_change_consumer.go:23-28](file://internal/das-fault-server/natsconsumer/yx_change_consumer.go#L23-L28)
- [save_yx_change_consumer.go:38-50](file://internal/das-fault-server/natsconsumer/save_yx_change_consumer.go#L38-L50)