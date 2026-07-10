# 线路平衡计算API

<cite>
**本文引用的文件**   
- [line_balance.go](file://internal/das-dispatch-server/api/line_balance.go)
- [calculation.go](file://internal/das-dispatch-server/api/calculation.go)
- [calculate_response.go](file://internal/das-dispatch-server/api/calculate_response.go)
- [current_lb_status.go](file://internal/das-dispatch-server/api/current_lb_status.go)
- [balance_manager.go](file://internal/das-dispatch-server/api/balance_manager.go)
- [line_balance_controller.go](file://internal/das-dispatch-server/controller/line_balance.go)
- [line_balance_service.go](file://internal/das-dispatch-server/service/line_balance_service.go)
- [calculation_service.go](file://internal/das-dispatch-server/service/calculation_service.go)
- [sensitivity_line_balance.go](file://internal/das-dispatch-server/service/sensitivity_line_balance.go)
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
本文件为DAS-Go调度服务“线路平衡计算”功能的完整API接口文档，覆盖以下能力：
- 线路潮流计算（仿真）与优化潮流计算接口说明
- 负载率分析与电压合格率计算的调用方式与参数
- 拓扑结构输入格式、计算结果数据结构与精度要求
- 实时计算与离线计算的差异
- 线路平衡结果的可视化数据格式
- 性能优化建议
- 具体计算示例与错误处理指南

## 项目结构
与线路平衡计算相关的代码主要分布在如下模块：
- API层：定义请求/响应DTO、枚举与通用结构
- Controller层：HTTP路由注册与参数绑定
- Service层：业务编排、数据获取、与外部服务交互
- 计算服务：构建拓扑并调用外部潮流计算引擎
- 灵敏度任务：实现电压合格率、负载率、交换功率等算法流程

```mermaid
graph TB
subgraph "API层"
A["line_balance.go"]
B["calculation.go"]
C["calculate_response.go"]
D["current_lb_status.go"]
E["balance_manager.go"]
end
subgraph "控制器层"
F["line_balance_controller.go"]
end
subgraph "服务层"
G["line_balance_service.go"]
H["calculation_service.go"]
I["sensitivity_line_balance.go"]
end
A --> F
B --> H
C --> G
D --> G
E --> G
F --> G
G --> H
G --> I
```

图表来源
- [line_balance_controller.go:1-103](file://internal/das-dispatch-server/controller/line_balance.go#L1-L103)
- [line_balance_service.go:1-800](file://internal/das-dispatch-server/service/line_balance_service.go#L1-L800)
- [calculation_service.go:1-455](file://internal/das-dispatch-server/service/calculation_service.go#L1-L455)
- [sensitivity_line_balance.go:1-800](file://internal/das-dispatch-server/service/sensitivity_line_balance.go#L1-L800)

章节来源
- [line_balance_controller.go:1-103](file://internal/das-dispatch-server/controller/line_balance.go#L1-L103)
- [line_balance_service.go:1-800](file://internal/das-dispatch-server/service/line_balance_service.go#L1-L800)
- [calculation_service.go:1-455](file://internal/das-dispatch-server/service/calculation_service.go#L1-L455)
- [sensitivity_line_balance.go:1-800](file://internal/das-dispatch-server/service/sensitivity_line_balance.go#L1-L800)

## 核心组件
- 线路平衡控制器：提供模拟调试与查询最新参数的HTTP接口
- 线路平衡服务：组装拓扑、拉取设备与量测数据、执行仿真与平衡策略、持久化日志与状态
- 潮流计算服务：根据图形ID与变压器注入参数构建电网模型，调用外部潮流计算引擎
- 灵敏度任务：实现电压合格率、负载率、交换功率等指标的计算与调节策略

章节来源
- [line_balance_controller.go:1-103](file://internal/das-dispatch-server/controller/line_balance.go#L1-L103)
- [line_balance_service.go:1-800](file://internal/das-dispatch-server/service/line_balance_service.go#L1-L800)
- [calculation_service.go:1-455](file://internal/das-dispatch-server/service/calculation_service.go#L1-L455)
- [sensitivity_line_balance.go:1-800](file://internal/das-dispatch-server/service/sensitivity_line_balance.go#L1-L800)

## 架构总览
整体调用链从HTTP入口到内部服务再到外部潮流计算引擎，关键路径如下：

```mermaid
sequenceDiagram
participant Client as "客户端"
participant Ctrl as "LineBalanceController"
participant Svc as "LineBalanceService"
participant CalcSvc as "CalculationService"
participant Engine as "外部潮流计算引擎"
participant Task as "SensitivityLineBalanceTask"
Client->>Ctrl : POST /lineBalance/mockLineBalancePlus
Ctrl->>Svc : MockLineBalancePlus(vo)
Svc->>Svc : 查询基础设备/遥测数据
Svc->>Svc : 构建CalcReqDTO(含GraphId, TransformerList)
Svc->>CalcSvc : CalcPowerFlow(calcReqDTO)
CalcSvc->>Engine : HTTP POST 潮流计算
Engine-->>CalcSvc : 返回开关/变压器PQUI结果
CalcSvc-->>Svc : CalcItemRespDTO
Svc->>Svc : 筛选开关状态/额定电流/阈值判断
Svc->>Task : 异步执行平衡计算(按标识类型)
Task-->>Svc : BalanceManageVO
Svc-->>Client : 返回执行中/成功
```

图表来源
- [line_balance_controller.go:1-103](file://internal/das-dispatch-server/controller/line_balance.go#L1-L103)
- [line_balance_service.go:1-800](file://internal/das-dispatch-server/service/line_balance_service.go#L1-L800)
- [calculation_service.go:1-455](file://internal/das-dispatch-server/service/calculation_service.go#L1-L455)
- [sensitivity_line_balance.go:1-800](file://internal/das-dispatch-server/service/sensitivity_line_balance.go#L1-L800)

## 详细组件分析

### 接口一：模拟馈线主动平衡调试（基础）
- 方法名：MockLineBalance
- 路由：POST /lineBalance/mockLineBalance
- 功能：根据前端传入的开关设备状态，模拟执行主动平衡计算，不实际下发控制命令
- 请求体：MockLineBalanceVO
  - lineId: 馈线ID（必填）
  - identifyType: 平衡类型（默认电压合格）
  - mockValue: 模拟值（用于交换功率场景）
  - equipmentStatusVOs: 开关状态列表（包含一次/二次设备ID、当前电流/电压、额定值等）
- 响应：统一包装结果，提示“执行中，等待MQ返回”

章节来源
- [line_balance_controller.go:29-52](file://internal/das-dispatch-server/controller/line_balance.go#L29-L52)
- [line_balance.go:9-30](file://internal/das-dispatch-server/api/line_balance.go#L9-L30)
- [line_balance_service.go:100-249](file://internal/das-dispatch-server/service/line_balance_service.go#L100-L249)

### 接口二：模拟馈线主动平衡调试（增强）
- 方法名：MockLineBalancePlus
- 路由：POST /lineBalance/mockLineBalancePlus
- 功能：支持注入台区侧功率（光伏/储能），结合潮流计算进行平衡仿真
- 请求体：MockPowerVO
  - graphId: 图形ID（必填）
  - mockId: 模拟ID（可选）
  - mockLinePowerList: 台区功率注入列表（radioAreaMrid、type、mockPower）
  - 其他字段继承自MockLineBalanceVO
- 响应：布尔值表示是否进入异步仿真流程

章节来源
- [line_balance_controller.go:54-77](file://internal/das-dispatch-server/controller/line_balance.go#L54-L77)
- [line_balance.go:32-61](file://internal/das-dispatch-server/api/line_balance.go#L32-L61)
- [line_balance_service.go:251-400](file://internal/das-dispatch-server/service/line_balance_service.go#L251-L400)

### 接口三：查询馈线最新的主动平衡参数
- 方法名：GetLineLastParam
- 路由：GET /lineBalance/getLineLastParam?feederId=...
- 功能：返回指定馈线的最新平衡参数（inputs/outputs/counts等）

章节来源
- [line_balance_controller.go:79-102](file://internal/das-dispatch-server/controller/line_balance.go#L79-L102)
- [calculate_response.go:304-332](file://internal/das-dispatch-server/api/calculate_response.go#L304-L332)

### 潮流计算接口（内部服务）
- 方法名：CalcPowerFlow
- 输入：CalcReqDTO
  - graphId: 图形ID
  - transformerList: 变压器注入项（id、p、q；单位mW/mVar）
- 输出：CalcItemRespDTO
  - data: 计算结果列表（每项含id、name、type、value）
  - 名称约定：
    - 开关type=Switch时，PQUI对应name为：p_from_mw*1000, q_from_mvar*1000, vm_from_pu*10, i_ka*1000
    - 变压器type=PowerTransformer时，PQUI对应name为：p_lv_mw*1000, q_lv_mvar*1000, vm_lv_pu*0.4*1000, i_lv_ka*1000
- 备注：mw为兆瓦，1mvar=1000kvar，pu换算为kV需乘10，ka为千安

章节来源
- [calculation_service.go:18-31](file://internal/das-dispatch-server/service/calculation_service.go#L18-L31)
- [calculation_service.go:45-375](file://internal/das-dispatch-server/service/calculation_service.go#L45-L375)
- [calculation.go:1-90](file://internal/das-dispatch-server/api/calculation.go#L1-L90)
- [line_balance.go:63-99](file://internal/das-dispatch-server/api/line_balance.go#L63-L99)

### 优化潮流计算接口（预留）
- 方法名：CalcOptPowerFlow
- 用途：对接优化潮流计算引擎（当前为占位实现）

章节来源
- [calculation_service.go:377-383](file://internal/das-dispatch-server/service/calculation_service.go#L377-L383)

### 核心算法与数据处理流程

#### 电压合格率计算
- 入口：calcLineVoltagePassPercentage
- 要点：
  - 基于历史电压数据（默认过去24小时）统计合格点比例
  - 可配置过/低电压阈值（默认107%/93%）
  - 若缺少必要数据则跳过后续步骤

章节来源
- [sensitivity_line_balance.go:719-800](file://internal/das-dispatch-server/service/sensitivity_line_balance.go#L719-L800)
- [calculate_response.go:184-207](file://internal/das-dispatch-server/api/calculate_response.go#L184-L207)

#### 负载率计算
- 入口：calcLineNotOverLoaded
- 要点：
  - 使用最近时间窗口内的电流/功率数据计算负载率
  - 默认周期10分钟，可通过参数调整

章节来源
- [sensitivity_line_balance.go:653-660](file://internal/das-dispatch-server/service/sensitivity_line_balance.go#L653-L660)
- [calculate_response.go:209-223](file://internal/das-dispatch-server/api/calculate_response.go#L209-L223)

#### 交换功率计算
- 入口：calcLineExchangePower
- 要点：
  - 以绝对值比较与阈值条件，决定是否进入调节流程

章节来源
- [sensitivity_line_balance.go:662-669](file://internal/das-dispatch-server/service/sensitivity_line_balance.go#L662-L669)

#### 仿真与平衡主流程
- 入口：executeSimulationFlow
- 步骤：
  - 构建CalcReqDTO（含GraphId与变压器注入）
  - 调用CalcPowerFlow得到开关/变压器结果
  - 筛选开关设备状态（含额定电流/电压）
  - 查找平衡配置并过滤需要调节的开关
  - 异步执行平衡计算并保存仿真日志

```mermaid
flowchart TD
Start(["开始"]) --> BuildDTO["构建CalcReqDTO<br/>GraphId + TransformerList"]
BuildDTO --> CallPF["调用CalcPowerFlow"]
CallPF --> FilterSwitch["筛选开关状态<br/>额定电流/电压"]
FilterSwitch --> FindCfg["查找平衡配置"]
FindCfg --> CheckFilter{"是否需要调节?"}
CheckFilter --> |否| EndNo["结束无需调节"]
CheckFilter --> |是| AsyncSim["异步执行平衡计算"]
AsyncSim --> SaveLog["保存仿真日志"]
SaveLog --> EndOk["结束已执行"]
```

图表来源
- [line_balance_service.go:365-400](file://internal/das-dispatch-server/service/line_balance_service.go#L365-L400)
- [line_balance_service.go:713-759](file://internal/das-dispatch-server/service/line_balance_service.go#L713-L759)

章节来源
- [line_balance_service.go:365-400](file://internal/das-dispatch-server/service/line_balance_service.go#L365-L400)
- [line_balance_service.go:713-759](file://internal/das-dispatch-server/service/line_balance_service.go#L713-L759)

### 拓扑结构与输入格式
- 图形拓扑：通过GraphId关联图节点与邻接关系
- 外部电网：虚构ext_grid，以出线开关作为电源边界，电压取自Redis或默认值
- 母线/连接节点：BFS遍历生成BusbarSection与ConnectivityNode
- 线路阻抗：ACLineSegment长度与类型映射至FeederImpedance
- 变压器：SnMVA、高低压侧电压、短路参数等；注入P/Q后转换为Storage节点参与计算

章节来源
- [calculation_service.go:84-349](file://internal/das-dispatch-server/service/calculation_service.go#L84-L349)
- [calculation.go:1-90](file://internal/das-dispatch-server/api/calculation.go#L1-L90)

### 计算结果的数据结构与精度
- CalcItemDTO：每条结果包含设备ID、名称、类型、数值
- 名称与单位约定见“潮流计算接口”小节
- 精度建议：
  - P/Q保留至小数点后3位（mW/mVar）
  - 电压标幺值保留至小数点后4位，换算为kV时注意乘系数
  - 电流保留至小数点后3位（kA）

章节来源
- [calculation_service.go:18-31](file://internal/das-dispatch-server/service/calculation_service.go#L18-L31)
- [line_balance.go:82-99](file://internal/das-dispatch-server/api/line_balance.go#L82-L99)

### 实时计算与离线计算的差异
- 实时模式：优先从Redis批量读取遥测数据（t_dt_yc:*），减少DB压力
- 离线模式：从数据库查询最新遥测数据（deduction_data表）
- 选择逻辑：由配置开关决定走Redis或DB路径

章节来源
- [line_balance_service.go:254-288](file://internal/das-dispatch-server/service/line_balance_service.go#L254-L288)

### 线路平衡结果可视化数据格式
- LineBalanceParamVo：包含inputs、outputs、counts、manageId、conclusion等
- BalanceOutput：每个台区的输出目标（如功率分配）
- BalanceManager：管理记录（状态、方向、累计调节值等）
- CurrentLbStatus：当前平衡状态（标识类型、当前值、详情）

章节来源
- [calculate_response.go:304-332](file://internal/das-dispatch-server/api/calculate_response.go#L304-L332)
- [balance_manager.go:1-46](file://internal/das-dispatch-server/api/balance_manager.go#L1-L46)
- [current_lb_status.go:1-36](file://internal/das-dispatch-server/api/current_lb_status.go#L1-L36)

### 仿真日志与追踪
- SimulationLog：记录设备属性、实际值/仿真值、状态对比、目标、台区/馈线、时间、模拟ID、类型等
- 用于问题定位与效果评估

章节来源
- [line_balance.go:101-139](file://internal/das-dispatch-server/api/line_balance.go#L101-L139)
- [line_balance_service.go:748-759](file://internal/das-dispatch-server/service/line_balance_service.go#L748-L759)

## 依赖关系分析
- 控制器依赖服务接口，服务依赖仓库、适配器与外部服务
- 潮流计算服务依赖拓扑与外部引擎HTTP接口
- 灵敏度任务依赖配置、设备、历史数据与调度策略

```mermaid
classDiagram
class LineBalanceController {
+MockLineBalance(ctx, vo)
+MockLineBalancePlus(ctx, vo)
+GetLineLastParam(ctx, feederId)
}
class LineBalanceService {
+MockLineBalance(ctx, vo)
+MockLineBalancePlus(ctx, vo)
+GetLineLastParam(ctx, feederId)
-buildCalcReqDTO(...)
-executeSimulationFlow(...)
}
class CalculationService {
+CalcPowerFlow(ctx, calcReqDTO)
+CalcOptPowerFlow(ctx, calcReqDTO)
-queryRelationShipByGraphId(...)
-calc(ctx, req)
}
class SensitivityLineBalanceTask {
+MockBalance(...)
+TaskCalcLine(...)
-calcLineVoltagePassPercentage(...)
-calcLineNotOverLoaded(...)
-calcLineExchangePower(...)
}
LineBalanceController --> LineBalanceService : "调用"
LineBalanceService --> CalculationService : "调用"
LineBalanceService --> SensitivityLineBalanceTask : "调度"
```

图表来源
- [line_balance_controller.go:1-103](file://internal/das-dispatch-server/controller/line_balance.go#L1-L103)
- [line_balance_service.go:1-800](file://internal/das-dispatch-server/service/line_balance_service.go#L1-L800)
- [calculation_service.go:1-455](file://internal/das-dispatch-server/service/calculation_service.go#L1-L455)
- [sensitivity_line_balance.go:1-800](file://internal/das-dispatch-server/service/sensitivity_line_balance.go#L1-L800)

章节来源
- [line_balance_controller.go:1-103](file://internal/das-dispatch-server/controller/line_balance.go#L1-L103)
- [line_balance_service.go:1-800](file://internal/das-dispatch-server/service/line_balance_service.go#L1-L800)
- [calculation_service.go:1-455](file://internal/das-dispatch-server/service/calculation_service.go#L1-L455)
- [sensitivity_line_balance.go:1-800](file://internal/das-dispatch-server/service/sensitivity_line_balance.go#L1-L800)

## 性能考虑
- 批量读取遥测：优先使用Redis哈希批量获取，降低网络与序列化开销
- 拓扑构建：BFS遍历避免重复访问，合理设置虚拟线路与开关类型映射
- 超时与重试：对外部潮流计算引擎设置合理超时（默认30秒），失败时返回空结果集
- 异步执行：平衡计算与日志保存采用goroutine异步执行，提升吞吐
- 缓存与清理：模拟模式下使用本地缓存与ThreadLocal标记，避免跨请求污染

章节来源
- [line_balance_service.go:265-288](file://internal/das-dispatch-server/service/line_balance_service.go#L265-L288)
- [calculation_service.go:394-440](file://internal/das-dispatch-server/service/calculation_service.go#L394-L440)
- [line_balance_service.go:713-759](file://internal/das-dispatch-server/service/line_balance_service.go#L713-L759)

## 故障排查指南
- 常见错误
  - 参数绑定失败：检查JSON字段与必填项（如lineId、graphId）
  - 未找到平衡配置：确认该馈线存在运行中的配置且标识类型匹配
  - 无不合格开关/无合格交流功率：检查阈值条件与当前值
  - 潮流计算服务异常：检查服务地址配置、HTTP状态码与响应解析
- 定位手段
  - 查看仿真日志（SimulationLog）对比实际值与仿真值
  - 核对开关设备状态与额定参数是否正确加载
  - 检查Redis键是否存在与质量位是否为有效

章节来源
- [line_balance_controller.go:38-77](file://internal/das-dispatch-server/controller/line_balance.go#L38-L77)
- [line_balance_service.go:635-689](file://internal/das-dispatch-server/service/line_balance_service.go#L635-L689)
- [calculation_service.go:394-440](file://internal/das-dispatch-server/service/calculation_service.go#L394-L440)
- [line_balance.go:101-139](file://internal/das-dispatch-server/api/line_balance.go#L101-L139)

## 结论
本文档系统化梳理了DAS-Go调度服务的线路平衡计算API，涵盖接口定义、拓扑输入、计算结果、实时/离线差异、可视化数据格式以及性能与排障建议。通过统一的DTO与清晰的调用链路，便于前后端协作与后续扩展。

## 附录

### 接口清单与参数摘要
- POST /lineBalance/mockLineBalance
  - 请求：MockLineBalanceVO
  - 响应：统一包装结果
- POST /lineBalance/mockLineBalancePlus
  - 请求：MockPowerVO
  - 响应：布尔值
- GET /lineBalance/getLineLastParam?feederId=...
  - 响应：LineBalanceParamVo

章节来源
- [line_balance_controller.go:15-22](file://internal/das-dispatch-server/controller/line_balance.go#L15-L22)
- [line_balance.go:9-61](file://internal/das-dispatch-server/api/line_balance.go#L9-L61)
- [calculate_response.go:304-332](file://internal/das-dispatch-server/api/calculate_response.go#L304-L332)

### 计算示例（示意）
- 示例一：电压合格率不足
  - 输入：identifyType=电压合格，threshold=95%，当前合格率=92%
  - 流程：进入calcLineVoltageToBalanceP，生成BalanceInput与BalanceManageVO
  - 输出：outputs包含各台区功率分配目标
- 示例二：重载线路降载
  - 输入：identifyType=线路不过载，负载率=105%，阈值=100%
  - 流程：进入calcLineOverLoadedP，计算ΔP并按灵敏度分配
  - 输出：BalanceManageVO.sumNeedToBalanceP与outputMap
- 示例三：交换功率越限
  - 输入：identifyType=交换功率，abs(Pex)=1.2MW，阈值=1.0MW
  - 流程：进入calcLineExchangePowerP，生成调节指令
  - 输出：BalanceManageVO.breakUp=false，继续下发控制

章节来源
- [sensitivity_line_balance.go:625-700](file://internal/das-dispatch-server/service/sensitivity_line_balance.go#L625-L700)
- [calculate_response.go:18-64](file://internal/das-dispatch-server/api/calculate_response.go#L18-L64)