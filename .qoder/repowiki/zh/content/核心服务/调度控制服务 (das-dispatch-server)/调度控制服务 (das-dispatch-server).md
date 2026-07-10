# 调度控制服务 (das-dispatch-server)

<cite>
**本文引用的文件**   
- [app.go](file://internal/das-dispatch-server/app.go)
- [router.go](file://internal/das-dispatch-server/router.go)
- [config.go](file://internal/das-dispatch-server/config/config.go)
- [line_balance.go](file://internal/das-dispatch-server/controller/line_balance.go)
- [banlance_config.go](file://internal/das-dispatch-server/controller/banlance_config.go)
- [active_balance.go](file://internal/das-dispatch-server/service/active_balance.go)
- [line_balance_service.go](file://internal/das-dispatch-server/service/line_balance_service.go)
- [courts_balance_service.go](file://internal/das-dispatch-server/service/courts_balance_service.go)
- [sensitivity_line_balance.go](file://internal/das-dispatch-server/service/sensitivity_line_balance.go)
- [calculation_service.go](file://internal/das-dispatch-server/service/calculation_service.go)
- [line_balance_api.go](file://internal/das-dispatch-server/api/line_balance.go)
- [balance_manager_api.go](file://internal/das-dispatch-server/api/balance_manager.go)
</cite>

## 目录
1. [简介](#简介)
2. [项目结构](#项目结构)
3. [核心组件](#核心组件)
4. [架构总览](#架构总览)
5. [详细组件分析](#详细组件分析)
6. [依赖关系分析](#依赖关系分析)
7. [性能与可靠性](#性能与可靠性)
8. [故障排查指南](#故障排查指南)
9. [结论](#结论)
10. [附录：API接口文档](#附录api接口文档)

## 简介
本文件面向“调度控制服务（das-dispatch-server）”，聚焦其在配电网自动化中的核心作用，包括：
- 功率平衡计算：线路平衡、台区平衡的识别与调节策略
- 潮流计算集成：构建拓扑、调用外部潮流引擎并解析结果
- 主动功率控制：储能充放电、无功调节等高级功能
- 运行方案管理：平衡配置、仿真日志、控制记录与状态管理

该服务通过HTTP控制器暴露能力，结合消息总线（MQTT/RocketMQ）、Redis缓存、数据库持久化以及外部计算服务，形成闭环的“感知-计算-决策-执行”体系。

## 项目结构
调度控制服务采用分层架构：
- 启动与配置：应用初始化、中间件、路由注册、外部依赖初始化
- 控制器层：HTTP接口定义与参数校验
- 服务层：业务编排、算法实现、外部系统交互
- 数据访问层：Repository封装（DB/Redis/MQ）
- API模型：请求/响应DTO、枚举与常量

```mermaid
graph TB
subgraph "进程入口"
A["应用启动(app.go)"] --> B["路由与中间件(router.go)"]
end
subgraph "控制器层"
C["馈线平衡控制器(line_balance.go)"]
D["平衡配置控制器(banlance_config.go)"]
end
subgraph "服务层"
E["线路平衡服务(line_balance_service.go)"]
F["台区平衡服务(courts_balance_service.go)"]
G["灵敏度线路平衡任务(sensitivity_line_balance.go)"]
H["主动平衡算法(active_balance.go)"]
I["潮流计算服务(calculation_service.go)"]
end
subgraph "外部系统"
J["潮流计算引擎(HTTP)"]
K["云辅控适配器(YFK)"]
L["拓扑服务(Topo)"]
M["消息总线(MQTT/RocketMQ)"]
N["Redis/数据库"]
end
B --> C
B --> D
C --> E
D --> F
E --> G
E --> I
F --> H
G --> K
G --> L
E --> M
I --> J
E --> N
F --> N
```

图示来源
- [app.go:31-111](file://internal/das-dispatch-server/app.go#L31-L111)
- [router.go:23-54](file://internal/das-dispatch-server/router.go#L23-L54)
- [line_balance.go:15-22](file://internal/das-dispatch-server/controller/line_balance.go#L15-L22)
- [banlance_config.go:13-32](file://internal/das-dispatch-server/controller/banlance_config.go#L13-L32)
- [line_balance_service.go:70-98](file://internal/das-dispatch-server/service/line_balance_service.go#L70-L98)
- [courts_balance_service.go:48-66](file://internal/das-dispatch-server/service/courts_balance_service.go#L48-L66)
- [sensitivity_line_balance.go:69-106](file://internal/das-dispatch-server/service/sensitivity_line_balance.go#L69-L106)
- [calculation_service.go:38-43](file://internal/das-dispatch-server/service/calculation_service.go#L38-L43)

章节来源
- [app.go:31-111](file://internal/das-dispatch-server/app.go#L31-L111)
- [router.go:23-54](file://internal/das-dispatch-server/router.go#L23-L54)

## 核心组件
- 应用启动与配置
  - 初始化日志、链路追踪、RocketMQ消费者、Redis客户端、MQTT订阅者；设置模拟模式开关、仅储能模式开关、潮流计算服务地址；最终调用Run(cfg)启动服务。
- 路由与中间件
  - 注册链路追踪、Span包装、Token注入中间件；安装各模块控制器路由；提供Swagger文档入口。
- 控制器
  - 馈线主动平衡：MockLineBalance、MockLineBalancePlus、GetLineLastParam
  - 平衡配置：按区域获取配置、保存配置、查询最新参数
- 服务层
  - 线路平衡服务：组装仿真输入、调用潮流计算、筛选开关状态、异步执行平衡与落库、发送MQTT
  - 台区平衡服务：读取配置、计算目标值、生成输出、下发控制指令（预留）
  - 灵敏度线路平衡任务：按优先级依次处理电压合格、线路不过载、交换功率等场景，维护BalanceManager与输入输出记录
  - 主动平衡算法：根据标识类型与分配方式，将偏差转化为设备有功/无功调节量
  - 潮流计算服务：从图形ID构建拓扑、构造计算请求、调用外部引擎、过滤开关/变压器结果
- API模型
  - MockLineBalanceVO、MockPowerVO、CalcReqDTO、TransformerItemDTO、CalcItemRespDTO、SimulationLog、BalanceManager等

章节来源
- [app.go:51-111](file://internal/das-dispatch-server/app.go#L51-L111)
- [router.go:23-54](file://internal/das-dispatch-server/router.go#L23-L54)
- [line_balance.go:15-22](file://internal/das-dispatch-server/controller/line_balance.go#L15-L22)
- [banlance_config.go:13-32](file://internal/das-dispatch-server/controller/banlance_config.go#L13-L32)
- [line_balance_service.go:70-98](file://internal/das-dispatch-server/service/line_balance_service.go#L70-L98)
- [courts_balance_service.go:48-66](file://internal/das-dispatch-server/service/courts_balance_service.go#L48-L66)
- [sensitivity_line_balance.go:69-106](file://internal/das-dispatch-server/service/sensitivity_line_balance.go#L69-L106)
- [active_balance.go:12-26](file://internal/das-dispatch-server/service/active_balance.go#L12-L26)
- [calculation_service.go:38-43](file://internal/das-dispatch-server/service/calculation_service.go#L38-L43)
- [line_balance_api.go:9-80](file://internal/das-dispatch-server/api/line_balance.go#L9-L80)
- [balance_manager_api.go:9-46](file://internal/das-dispatch-server/api/balance_manager.go#L9-L46)

## 架构总览
调度控制服务在配电网自动化中的关键流程如下：
- 接收前端或定时任务的请求
- 查询平衡配置与实时/历史数据
- 构建潮流计算请求，调用外部引擎
- 基于计算结果进行灵敏度分析与功率分配
- 生成控制指令并通过消息总线下发
- 持久化管理记录、输入输出与控制日志

```mermaid
sequenceDiagram
participant Client as "客户端"
participant Controller as "控制器"
participant LineSvc as "线路平衡服务"
participant Task as "灵敏度线路平衡任务"
participant CalcSvc as "潮流计算服务"
participant Engine as "潮流计算引擎"
participant MQ as "消息总线"
participant DB as "数据库/缓存"
Client->>Controller : POST /lineBalance/mockLineBalancePlus
Controller->>LineSvc : MockLineBalancePlus(vo)
LineSvc->>LineSvc : 查询基础设备/遥测数据
LineSvc->>CalcSvc : CalcPowerFlow(graphId, transformerList)
CalcSvc->>Engine : HTTP POST 计算请求
Engine-->>CalcSvc : 计算结果(JSON)
CalcSvc-->>LineSvc : 过滤后的开关/变压器结果
LineSvc->>Task : MockBalance(..., calcFunc)
Task->>Task : 计算实际值/ΔP/ΔI/灵敏度
Task->>DB : 保存输入/开关状态/管理器
Task->>MQ : 发送控制消息
LineSvc-->>Controller : 返回执行中/结果
Controller-->>Client : 统一响应
```

图示来源
- [line_balance.go:38-77](file://internal/das-dispatch-server/controller/line_balance.go#L38-L77)
- [line_balance_service.go:254-400](file://internal/das-dispatch-server/service/line_balance_service.go#L254-L400)
- [calculation_service.go:45-375](file://internal/das-dispatch-server/service/calculation_service.go#L45-L375)
- [sensitivity_line_balance.go:352-426](file://internal/das-dispatch-server/service/sensitivity_line_balance.go#L352-L426)

## 详细组件分析

### 线路平衡服务（LineBalanceService）
职责
- 组装仿真输入（设备列表、遥测数据、模拟功率注入）
- 调用潮流计算服务，得到开关/变压器侧的计算结果
- 筛选不合格开关，构建平衡上下文
- 异步执行平衡计算，保存仿真日志，发送MQTT消息

关键流程
- MockLineBalancePlus：支持从Redis或DB取数，构建CalcReqDTO，调用CalcPowerFlow，过滤开关状态，查找平衡配置，检查条件，异步执行仿真与落库
- executeSimulationFlow：构建计算请求、调用潮流计算、查询额定电流、筛选开关、执行异步仿真
- buildTransformerItem：按台区聚合设备，组合P/Q，考虑光伏符号与均摊

```mermaid
flowchart TD
Start(["进入MockLineBalancePlus"]) --> CheckCfg["查询平衡配置"]
CheckCfg --> BuildReq["构建CalcReqDTO(含GraphId/变压器P,Q)"]
BuildReq --> CallCalc["调用CalcPowerFlow"]
CallCalc --> FilterSwitch["筛选开关状态(电流/电压/负载率)"]
FilterSwitch --> FindConfig["匹配标识类型配置"]
FindConfig --> CheckCondition{"是否满足触发条件?"}
CheckCondition -- 否 --> ReturnNo["返回无需调节"]
CheckCondition -- 是 --> AsyncExec["异步执行平衡计算"]
AsyncExec --> SaveLog["保存仿真日志"]
SaveLog --> SendMQ["发送MQTT消息"]
SendMQ --> End(["完成"])
```

图示来源
- [line_balance_service.go:254-400](file://internal/das-dispatch-server/service/line_balance_service.go#L254-L400)
- [line_balance_service.go:402-523](file://internal/das-dispatch-server/service/line_balance_service.go#L402-L523)
- [line_balance_service.go:555-626](file://internal/das-dispatch-server/service/line_balance_service.go#L555-L626)

章节来源
- [line_balance_service.go:70-98](file://internal/das-dispatch-server/service/line_balance_service.go#L70-L98)
- [line_balance_service.go:254-400](file://internal/das-dispatch-server/service/line_balance_service.go#L254-L400)
- [line_balance_service.go:402-523](file://internal/das-dispatch-server/service/line_balance_service.go#L402-L523)
- [line_balance_service.go:555-626](file://internal/das-dispatch-server/service/line_balance_service.go#L555-L626)

### 灵敏度线路平衡任务（SensitivityLineBalanceTask）
职责
- 按优先级顺序处理多个平衡目标（电压合格率、线路不过载、交换功率）
- 计算实际值与调节量，生成输入记录与开关状态记录
- 生成BalanceManager，维护不平衡/平衡状态
- 在平衡后关闭储能充放电，避免耗尽

关键逻辑
- TaskCalcLine：查询配置、计算实际值与ΔP/ΔI、判断是否全平衡、保存输入、调度处理、保存管理记录、输出汇总
- MockBalance：用于调试，注入不同计算函数（电压/过载/交换功率），保存输入/状态/管理记录，发送控制命令
- closeStorageWhenInBalance：当长时间不平衡后恢复平衡，且超过阈值时间，关闭储能充电

```mermaid
classDiagram
class SensitivityLineBalanceTask {
+CalcLineBalance(lineId) error
+LineBalance() error
+TaskCalcLine(ctx, lineId, needToSendControl) *LineBalanceParamVo
+MockBalance(ctx, mockVO, balanceDto, dataType, calcFunc) *BalanceManageVO
-closeStorageWhenInBalance(ctx, lineId, now) void
-genInput(response, manager) *BalanceInput
-handleSwitchEquipmentStatus(...)
}
class BalanceInput
class BalanceManager
class SwitchEquipmentStatus
SensitivityLineBalanceTask --> BalanceInput : "生成/保存"
SensitivityLineBalanceTask --> BalanceManager : "创建/更新"
SensitivityLineBalanceTask --> SwitchEquipmentStatus : "生成/保存"
```

图示来源
- [sensitivity_line_balance.go:108-272](file://internal/das-dispatch-server/service/sensitivity_line_balance.go#L108-L272)
- [sensitivity_line_balance.go:352-426](file://internal/das-dispatch-server/service/sensitivity_line_balance.go#L352-L426)
- [sensitivity_line_balance.go:472-564](file://internal/das-dispatch-server/service/sensitivity_line_balance.go#L472-L564)

章节来源
- [sensitivity_line_balance.go:108-272](file://internal/das-dispatch-server/service/sensitivity_line_balance.go#L108-L272)
- [sensitivity_line_balance.go:352-426](file://internal/das-dispatch-server/service/sensitivity_line_balance.go#L352-L426)
- [sensitivity_line_balance.go:472-564](file://internal/das-dispatch-server/service/sensitivity_line_balance.go#L472-L564)

### 台区平衡服务（CourtsBalanceService）
职责
- 读取台区平衡配置，计算目标值（电压合格率、配变不重过载等）
- 生成输出（储能、光伏、充电桩）并限制在可调范围
- 保存输入输出记录，生成/更新BalanceManager
- 下发控制指令（预留对接储能等设备）

关键流程
- DoCalcCourts：查询配置、计算真实值、计算调控值、排序、汇总Counts、处理输出偏差
- TaskCalcCourts：核心计算、判断是否全部平衡、生成管理器、保存IO、下发控制
- sendCourtsControlCmd：限制目标值在上下限，更新管理器状态为处理中

```mermaid
flowchart TD
Start(["DoCalcCourts"]) --> LoadCfg["加载台区平衡配置"]
LoadCfg --> GetReal["计算真实值(电压/过载/绿电/消纳)"]
GetReal --> CalcCtrl["计算调控值(智能调度)"]
CalcCtrl --> SortInputs["按优先级排序输入"]
SortInputs --> GenOutputs["生成输出(储能/光伏/充电桩)"]
GenOutputs --> LimitRange["限制目标值在可调范围"]
LimitRange --> SaveIO["保存输入/输出记录"]
SaveIO --> UpdateMgr["更新BalanceManager"]
UpdateMgr --> SendCmd["下发控制指令(预留)"]
SendCmd --> End(["完成"])
```

图示来源
- [courts_balance_service.go:74-201](file://internal/das-dispatch-server/service/courts_balance_service.go#L74-L201)
- [courts_balance_service.go:203-248](file://internal/das-dispatch-server/service/courts_balance_service.go#L203-L248)
- [courts_balance_service.go:499-540](file://internal/das-dispatch-server/service/courts_balance_service.go#L499-L540)

章节来源
- [courts_balance_service.go:74-201](file://internal/das-dispatch-server/service/courts_balance_service.go#L74-L201)
- [courts_balance_service.go:203-248](file://internal/das-dispatch-server/service/courts_balance_service.go#L203-L248)
- [courts_balance_service.go:499-540](file://internal/das-dispatch-server/service/courts_balance_service.go#L499-L540)

### 主动平衡算法（ActiveBalanceServiceImpl）
职责
- 根据标识类型与分配方式，将系统偏差转换为设备有功/无功调节量
- 支持按可调能力轮控与按可调能力均分两种策略
- 针对电压不合格、线路重过载、交换功率等场景分别处理

算法要点
- voltageToPower/voltageToPowerBySumU：依据灵敏度系数与最大可调节范围，计算NeedRegulateP，必要时补充NeedRegulateQ
- currentToPower/currentToPowerBySumI：基于视在功率与功率因数推导需要调节的有功功率
- exchangePower：对当前P/Q与上限比较，计算NeedRegulateP/NeedRegulateQ

```mermaid
flowchart TD
Start(["AdjustPower"]) --> CheckType{"分配方式"}
CheckType --> |轮控| BranchA["按可调能力轮控"]
CheckType --> |均分| BranchB["按可调能力均分"]
BranchA --> Identify{"标识类型"}
BranchB --> Identify
Identify --> |电压合格| V1["voltageToPower / voltageToPowerBySumU"]
Identify --> |线路不过载| I1["currentToPower / currentToPowerBySumI"]
Identify --> |交换功率| X1["exchangePower"]
V1 --> End(["完成"])
I1 --> End
X1 --> End
```

图示来源
- [active_balance.go:28-65](file://internal/das-dispatch-server/service/active_balance.go#L28-L65)
- [active_balance.go:67-128](file://internal/das-dispatch-server/service/active_balance.go#L67-L128)
- [active_balance.go:130-184](file://internal/das-dispatch-server/service/active_balance.go#L130-L184)
- [active_balance.go:186-208](file://internal/das-dispatch-server/service/active_balance.go#L186-L208)
- [active_balance.go:210-280](file://internal/das-dispatch-server/service/active_balance.go#L210-L280)

章节来源
- [active_balance.go:28-65](file://internal/das-dispatch-server/service/active_balance.go#L28-L65)
- [active_balance.go:67-128](file://internal/das-dispatch-server/service/active_balance.go#L67-L128)
- [active_balance.go:130-184](file://internal/das-dispatch-server/service/active_balance.go#L130-L184)
- [active_balance.go:186-208](file://internal/das-dispatch-server/service/active_balance.go#L186-L208)
- [active_balance.go:210-280](file://internal/das-dispatch-server/service/active_balance.go#L210-L280)

### 潮流计算集成（CalculationService）
职责
- 根据图形ID构建拓扑节点与边，生成计算请求（Grid/Bus/Switch/Line/Transformer/Load/Storage）
- 调用外部潮流计算引擎，解析响应并过滤出开关与变压器项
- 单位约定：P单位为mW（正送负返），Q单位为mVar；开关name如i_ka/p_to_mw等

关键流程
- CalcPowerFlow：BFS遍历图，构造计算属性与关系，设置外网虚拟电源，映射开关/变压器，调用calc
- calc：HTTP POST到配置的潮流计算服务地址，超时与错误处理，反序列化为CalcItemRespDTO

```mermaid
sequenceDiagram
participant Svc as "CalculationService"
participant Graph as "拓扑关系(待接入)"
participant Engine as "潮流计算引擎"
Svc->>Graph : queryRelationShipByGraphId(graphId)
Svc->>Svc : BFS构建Property/Relation
Svc->>Engine : HTTP POST CalculationReqDTO
Engine-->>Svc : CalcItemRespDTO(JSON)
Svc->>Svc : 过滤开关/变压器项
Svc-->>Caller : CalcItemRespDTO
```

图示来源
- [calculation_service.go:45-375](file://internal/das-dispatch-server/service/calculation_service.go#L45-L375)
- [calculation_service.go:393-440](file://internal/das-dispatch-server/service/calculation_service.go#L393-L440)

章节来源
- [calculation_service.go:45-375](file://internal/das-dispatch-server/service/calculation_service.go#L45-L375)
- [calculation_service.go:393-440](file://internal/das-dispatch-server/service/calculation_service.go#L393-L440)

## 依赖关系分析
- 控制器依赖服务层接口，服务层依赖仓库与外部适配器
- 线路平衡服务依赖：
  - 潮流计算服务（CalculationService）
  - 云辅控适配器（IYfkAdapterService）
  - 拓扑服务（TopoAnalysisService）
  - Redis/数据库（通过store层）
  - MQTT/RocketMQ（消息发布/消费）
- 台区平衡服务依赖：
  - 主动平衡算法（ActiveBalanceService）
  - 云辅控适配器（IYfkAdapterService）
  - 仓库层（BalanceManager/Input/Output）

```mermaid
graph LR
CtrlLB["LineBalanceController"] --> SvcLB["LineBalanceService"]
CtrlBC["BalanceConfigController"] --> SvcBC["CourtsBalanceService"]
SvcLB --> Task["SensitivityLineBalanceTask"]
SvcLB --> Calc["CalculationService"]
SvcLB --> YFK["IYfkAdapterService"]
SvcLB --> Topo["TopoAnalysisService"]
SvcLB --> Store["Store(DB/Redis/MQ)"]
SvcBC --> Active["ActiveBalanceService"]
SvcBC --> YFK
SvcBC --> Store
```

图示来源
- [line_balance.go:15-22](file://internal/das-dispatch-server/controller/line_balance.go#L15-L22)
- [banlance_config.go:13-32](file://internal/das-dispatch-server/controller/banlance_config.go#L13-L32)
- [line_balance_service.go:70-98](file://internal/das-dispatch-server/service/line_balance_service.go#L70-L98)
- [courts_balance_service.go:48-66](file://internal/das-dispatch-server/service/courts_balance_service.go#L48-L66)
- [sensitivity_line_balance.go:69-106](file://internal/das-dispatch-server/service/sensitivity_line_balance.go#L69-L106)
- [calculation_service.go:38-43](file://internal/das-dispatch-server/service/calculation_service.go#L38-L43)

章节来源
- [line_balance.go:15-22](file://internal/das-dispatch-server/controller/line_balance.go#L15-L22)
- [banlance_config.go:13-32](file://internal/das-dispatch-server/controller/banlance_config.go#L13-L32)
- [line_balance_service.go:70-98](file://internal/das-dispatch-server/service/line_balance_service.go#L70-L98)
- [courts_balance_service.go:48-66](file://internal/das-dispatch-server/service/courts_balance_service.go#L48-L66)
- [sensitivity_line_balance.go:69-106](file://internal/das-dispatch-server/service/sensitivity_line_balance.go#L69-L106)
- [calculation_service.go:38-43](file://internal/das-dispatch-server/service/calculation_service.go#L38-L43)

## 性能与可靠性
- 异步执行：线路平衡仿真与日志保存采用goroutine异步执行，降低主流程延迟
- 本地缓存：模拟模式下使用sync.Map作为线程局部缓存，避免并发污染
- 幂等与清理：模拟结束后清理localCache与标记，防止跨请求干扰
- 外部调用容错：潮流计算服务HTTP调用具备超时与错误日志，失败时返回空结果集，不影响整体流程
- 储能保护：在不平衡恢复后，若超过阈值时间仍无控制动作，自动关闭储能充电，避免资源耗尽

[本节为通用指导，不涉及具体文件分析]

## 故障排查指南
- 潮流计算服务未配置或不可用
  - 现象：CalcPowerFlow返回空结果集，日志提示未配置或调用失败
  - 排查：确认CalcUrl配置、网络连通性、服务健康状态
- 拓扑关系为空
  - 现象：queryRelationShipByGraphId返回空，导致无法构建计算请求
  - 排查：确认GraphId有效、拓扑服务可用、节点类型与字段完整
- 开关/变压器结果缺失
  - 现象：CalcItemRespDTO.Data为空或类型不符
  - 排查：确认过滤逻辑（open属性、type映射）、外部引擎返回字段是否符合约定
- 平衡配置缺失或标识类型不匹配
  - 现象：返回“没有开启的配置”或“没有合格的开关”
  - 排查：检查balanceConfig.Identifier与LimitCondition/LimitValue配置
- 储能未关闭
  - 现象：长时间不平衡后恢复平衡，但储能仍在充电
  - 排查：确认toCloseStorageTag、时间阈值、控制记录是否存在、YFK命令发送是否成功

章节来源
- [calculation_service.go:393-440](file://internal/das-dispatch-server/service/calculation_service.go#L393-L440)
- [line_balance_service.go:635-654](file://internal/das-dispatch-server/service/line_balance_service.go#L635-L654)
- [sensitivity_line_balance.go:472-564](file://internal/das-dispatch-server/service/sensitivity_line_balance.go#L472-L564)

## 结论
调度控制服务以“配置驱动+灵敏度分析+潮流仿真”为核心，实现了线路与台区两级平衡控制。通过模块化设计，服务具备良好的扩展性与可观测性。建议在生产环境完善拓扑与潮流引擎对接、增强异常告警与指标采集，并持续优化灵敏度系数自适应与多目标协调策略。

[本节为总结，不涉及具体文件分析]

## 附录：API接口文档

### 馈线主动平衡接口
- 路径：POST /lineBalance/mockLineBalance
- 描述：模拟馈线主动平衡调试
- 请求体：MockLineBalanceVO
  - lineId: string（必填）
  - lineName: string
  - identifyType: enum（默认电压合格）
  - mockValue: float32
  - equipmentStatusVOs: array（开关状态列表）
- 响应：统一ApiResult（data为字符串提示）

- 路径：POST /lineBalance/mockLineBalancePlus
- 描述：模拟馈线主动平衡调试Plus（支持功率注入与潮流仿真）
- 请求体：MockPowerVO
  - graphId: string（必填）
  - mockId: string
  - mockLinePowerList: array（台区设备模拟功率）
  - 继承MockLineBalanceVO字段
- 响应：统一ApiResult（data为boolean）

- 路径：GET /lineBalance/getLineLastParam
- 描述：查询馈线最新的主动平衡参数
- 查询参数：feederId（必填）
- 响应：统一ApiResult（data为LineBalanceParamVo）

章节来源
- [line_balance.go:15-22](file://internal/das-dispatch-server/controller/line_balance.go#L15-L22)
- [line_balance.go:38-102](file://internal/das-dispatch-server/controller/line_balance.go#L38-L102)
- [line_balance_api.go:9-80](file://internal/das-dispatch-server/api/line_balance.go#L9-L80)

### 平衡配置接口
- 路径：GET /balance/getConfigByAreaId
- 描述：根据区域ID获取平衡配置信息
- 查询参数：areaId（必填）
- 响应：统一ApiResult（data为配置列表）

- 路径：POST /balance/saveConfig
- 描述：保存控制参数配置列表
- 请求体：[]BalanceConfig
- 响应：统一ApiResult（data为true）

- 路径：GET /balance/getLastParam
- 描述：查询台区最新主动平衡参数
- 查询参数：areaId（必填）
- 响应：统一ApiResult（data为BalanceParamVo）

- 路径：GET /balance/getLastNetParam
- 描述：查询微电网最新主动平衡参数
- 查询参数：areaId（必填）、areaType（必填，NETWORK/MINI_NETWORK）
- 响应：统一ApiResult（data为NetWorkBalanceParamVo）

章节来源
- [banlance_config.go:13-32](file://internal/das-dispatch-server/controller/banlance_config.go#L13-L32)
- [banlance_config.go:57-151](file://internal/das-dispatch-server/controller/banlance_config.go#L57-L151)

### 数据模型说明
- MockLineBalanceVO/MockPowerVO：用于馈线平衡仿真与功率注入
- CalcReqDTO/TransformerItemDTO：潮流计算请求与变压器项
- CalcItemRespDTO/CalcItemDTO：潮流计算响应与单项结果
- SimulationLog：仿真日志实体
- BalanceManager：平衡管理实体（状态、方向、总值、数据类型、处理状态）

章节来源
- [line_balance_api.go:9-139](file://internal/das-dispatch-server/api/line_balance.go#L9-L139)
- [balance_manager_api.go:9-46](file://internal/das-dispatch-server/api/balance_manager.go#L9-L46)