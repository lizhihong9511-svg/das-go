# 控制评估API

<cite>
**本文引用的文件**   
- [control_assess.go](file://internal/das-dispatch-server/api/control_assess.go)
- [control_assess_controller.go](file://internal/das-dispatch-server/controller/control_assess.go)
- [control_assess_service.go](file://internal/das-dispatch-server/service/control_assess_service.go)
- [simulation_log_controller.go](file://internal/das-dispatch-server/controller/simulation_log_controller.go)
- [simulation_log_service.go](file://internal/das-dispatch-server/service/simulation_log_service.go)
- [simulation_log_vo.go](file://internal/das-dispatch-server/api/simulation_log_vo.go)
- [balance_control_log.go](file://internal/das-dispatch-server/api/balance_control_log.go)
- [mock_type_enum.go](file://internal/das-dispatch-server/enums/mock_type_enum.go)
- [balance_config_enum.go](file://internal/das-dispatch-server/enums/balance_config_enum.go)
- [repository.go](file://internal/das-dispatch-server/store/repository.go)
- [docs.go](file://api-doc/swagger/das-dispatch-server/docs.go)
</cite>

## 目录
1. [简介](#简介)
2. [项目结构](#项目结构)
3. [核心组件](#核心组件)
4. [架构总览](#架构总览)
5. [详细接口说明](#详细接口说明)
6. [依赖关系分析](#依赖关系分析)
7. [性能与可用性](#性能与可用性)
8. [可视化与导出](#可视化与导出)
9. [质量控制与异常处理](#质量控制与异常处理)
10. [结论](#结论)

## 简介
本文件为 DAS-Go 调度服务“控制评估”能力的 API 文档，覆盖以下能力：
- 控制策略仿真（场景/结果）的查询、保存与统计
- 风险评估与安全校核（基于潮流计算与边界条件）
- 在线评估与离线评估的差异说明
- 评估指标体系与计算方法
- 评估结果的可视化展示与数据导出建议
- 评估精度质量控制与异常情况处理机制

## 项目结构
控制评估相关代码位于 das-dispatch-server 模块中，主要包含：
- API 定义：控制评价 VO、仿真日志 VO
- Controller：HTTP 路由注册与参数校验
- Service：业务编排、指标计算、与外部系统适配
- Store：持久化访问接口
- Enums：枚举类型（仿真类型、控制类型等）
- Swagger：自动生成接口文档

```mermaid
graph TB
subgraph "das-dispatch-server"
C["Controller<br/>控制评价/仿真记录"] --> S["Service<br/>控制评价/仿真日志"]
S --> R["Repository<br/>BalanceControlLog/SimulationLog"]
S --> Y["YFK适配器<br/>设备/区域/额定值"]
S --> CF["潮流计算服务<br/>CalcPowerFlow"]
S --> RD["Redis客户端<br/>实时数据"]
end
SW["Swagger文档<br/>docs.go"] --> C
```

图表来源
- [control_assess_controller.go:16-21](file://internal/das-dispatch-server/controller/control_assess.go#L16-L21)
- [control_assess_service.go:20-32](file://internal/das-dispatch-server/service/control_assess_service.go#L20-L32)
- [simulation_log_controller.go:18-27](file://internal/das-dispatch-server/controller/simulation_log_controller.go#L18-L27)
- [simulation_log_service.go:37-51](file://internal/das-dispatch-server/service/simulation_log_service.go#L37-L51)
- [repository.go:26-46](file://internal/das-dispatch-server/store/repository.go#L26-L46)
- [docs.go:17-70](file://api-doc/swagger/das-dispatch-server/docs.go#L17-L70)

章节来源
- [control_assess_controller.go:16-21](file://internal/das-dispatch-server/controller/control_assess.go#L16-L21)
- [simulation_log_controller.go:18-27](file://internal/das-dispatch-server/controller/simulation_log_controller.go#L18-L27)
- [docs.go:17-70](file://api-doc/swagger/das-dispatch-server/docs.go#L17-L70)

## 核心组件
- 控制评价VO：用于返回有功/无功控制的评价指标
- 仿真日志VO：用于分页查询与统计仿真评估结果
- 控制器：提供 /assess 与 /simulation/log 路由
- 服务层：实现指标计算、仿真流程编排、与外部系统交互
- 存储接口：控制记录与仿真记录的读写
- 枚举：仿真类型（STAGE/RESULT）、控制类型（ACTIVE/REACTIVE）、控制状态（SUCCESS等）

章节来源
- [control_assess.go:4-28](file://internal/das-dispatch-server/api/control_assess.go#L4-L28)
- [simulation_log_vo.go:6-45](file://internal/das-dispatch-server/api/simulation_log_vo.go#L6-L45)
- [mock_type_enum.go:4-12](file://internal/das-dispatch-server/enums/mock_type_enum.go#L4-L12)
- [balance_config_enum.go:682-743](file://internal/das-dispatch-server/enums/balance_config_enum.go#L682-L743)

## 架构总览
控制评估由两条主线组成：
- 控制评价线：根据台区ID获取有功/无功控制评价信息，聚合历史控制记录并计算指标
- 仿真评估线：保存/查询仿真阶段与结果记录，支持分页与统计，结合潮流计算进行安全校核

```mermaid
sequenceDiagram
participant Client as "调用方"
participant Ctrl as "控制评价控制器"
participant Svc as "控制评价服务"
participant Repo as "控制记录仓库"
participant Yfk as "YFK适配器"
Client->>Ctrl : GET /assess/queryActivePower?region=...
Ctrl->>Svc : GetActiveControlAssess(ctx, regionId, ACTIVE)
Svc->>Yfk : GetZoneByLine("", regionId)
Yfk-->>Svc : 区域列表
Svc->>Repo : GetByAreaId(areaIds, ACTIVE)
Repo-->>Svc : 控制记录集合
Svc->>Svc : 计算日次数/响应率/延迟/精度
Svc-->>Ctrl : ControlAssess
Ctrl-->>Client : ApiResult{data}
```

图表来源
- [control_assess_controller.go:36-44](file://internal/das-dispatch-server/controller/control_assess.go#L36-L44)
- [control_assess_service.go:34-76](file://internal/das-dispatch-server/service/control_assess_service.go#L34-L76)
- [repository.go:26-46](file://internal/das-dispatch-server/store/repository.go#L26-L46)

## 详细接口说明

### 控制评价接口

#### 获取有功控制评价信息
- 方法：GET
- 路径：/assess/queryActivePower
- 请求头：region（必填，作为台区ID）
- 响应：ApiResult，data 为 ControlAssess
- 行为：
  - 通过区域映射获取关联区域ID集合
  - 查询该区域下所有有功控制记录
  - 计算日控制次数、准确响应率、平均响应延迟、控制精度、投入率、在线率
  - 若无记录则返回空数据

章节来源
- [control_assess_controller.go:27-44](file://internal/das-dispatch-server/controller/control_assess.go#L27-L44)
- [control_assess_service.go:34-76](file://internal/das-dispatch-server/service/control_assess_service.go#L34-L76)
- [control_assess.go:4-28](file://internal/das-dispatch-server/api/control_assess.go#L4-L28)

#### 获取无功控制评价信息
- 方法：GET
- 路径：/assess/queryReactivePower
- 请求头：region（必填，作为台区ID）
- 响应：ApiResult，data 为 ControlAssess
- 行为：与有功一致，仅控制类型为 REACTIVE

章节来源
- [control_assess_controller.go:46-63](file://internal/das-dispatch-server/controller/control_assess.go#L46-L63)
- [control_assess_service.go:78-119](file://internal/das-dispatch-server/service/control_assess_service.go#L78-L119)

### 仿真评估接口

#### 查询指定线路仿真记录
- 方法：GET
- 路径：/simulation/log/getSimulationLogList
- 参数：
  - feederId（必填）
  - simulateTime（可选）
  - type（可选，STAGE/RESULT）
- 响应：ApiResult，data 为 SimulationLog 数组

章节来源
- [simulation_log_controller.go:34-64](file://internal/das-dispatch-server/controller/simulation_log_controller.go#L34-L64)
- [simulation_log_service.go:578-594](file://internal/das-dispatch-server/service/simulation_log_service.go#L578-L594)

#### 分页查询仿真结果列表
- 方法：GET
- 路径：/simulation/log/querySimulationLogPage
- 参数：
  - pageIndex（必填）
  - pageSize（必填）
  - feederId（必填）
  - mockId（可选）
  - simulateTime（可选）
  - equipmentName（可选）
  - type（可选，STAGE/RESULT）
- 响应：ApiResult，data 为 SimulationLogPageResult

章节来源
- [simulation_log_controller.go:66-110](file://internal/das-dispatch-server/controller/simulation_log_controller.go#L66-L110)
- [simulation_log_service.go:596-628](file://internal/das-dispatch-server/service/simulation_log_service.go#L596-L628)
- [simulation_log_vo.go:6-15](file://internal/das-dispatch-server/api/simulation_log_vo.go#L6-L15)

#### 分页查询仿真评估列表
- 方法：GET
- 路径：/simulation/log/querySimulationAssessPage
- 参数：同分页查询仿真结果列表
- 响应：ApiResult，data 为 SimulationLogPageResult
- 说明：与“仿真结果列表”相同参数与返回结构，便于统一前端分页展示

章节来源
- [simulation_log_controller.go:112-156](file://internal/das-dispatch-server/controller/simulation_log_controller.go#L112-L156)
- [simulation_log_service.go:630-662](file://internal/das-dispatch-server/service/simulation_log_service.go#L630-L662)

#### 保存仿真记录
- 方法：GET
- 路径：/simulation/log/saveSimulationLog
- 参数：
  - graphId（可选）
  - feederId（可选）
  - mockId（可选）
- 行为：
  - 查询设备列表与实时遥测
  - 组装潮流计算输入
  - 执行潮流计算
  - 构建 STAGE 类型仿真日志并批量保存
- 响应：ApiResult，data 为 bool

章节来源
- [simulation_log_controller.go:158-181](file://internal/das-dispatch-server/controller/simulation_log_controller.go#L158-L181)
- [simulation_log_service.go:53-155](file://internal/das-dispatch-server/service/simulation_log_service.go#L53-L155)

#### 保存仿真记录Plus（生成RESULT）
- 方法：POST
- 路径：/simulation/log/saveSimulationLogPlus
- 请求体：MockPowerVO（模拟功率注入参数）
- 行为：
  - 读取已有 STAGE 记录
  - 应用模拟功率调整变压器P/Q
  - 再次执行潮流计算
  - 构建 RESULT 类型仿真日志并批量保存
- 响应：ApiResult，data 为 bool

章节来源
- [simulation_log_controller.go:183-206](file://internal/das-dispatch-server/controller/simulation_log_controller.go#L183-L206)
- [simulation_log_service.go:302-440](file://internal/das-dispatch-server/service/simulation_log_service.go#L302-L440)

#### 查询仿真记录统计结果
- 方法：GET
- 路径：/simulation/log/queryStatisticsLog
- 参数：
  - feederId（必填）
  - mockId（可选）
  - simulateTime（可选）
  - type（可选，STAGE/RESULT）
- 响应：ApiResult，data 为 StatisticsLogVO（含正常/异常开关数、正常/异常台区数等）

章节来源
- [simulation_log_controller.go:208-241](file://internal/das-dispatch-server/controller/simulation_log_controller.go#L208-L241)
- [simulation_log_service.go:664-733](file://internal/das-dispatch-server/service/simulation_log_service.go#L664-L733)
- [simulation_log_vo.go:17-45](file://internal/das-dispatch-server/api/simulation_log_vo.go#L17-L45)

### 模型配置与边界条件
- 模型配置：仿真过程中从设备台账与实时数据装配潮流计算输入，包括变压器 P/Q、电压、电流等
- 边界条件：在仿真日志构建时依据设备额定值与限制阈值判定是否越限（如电压合格、线路不过载），并标记 SimulateStatus 与 Target
- 评估指标体系：
  - 控制评价：日控制次数、准确响应率、响应延迟时间、控制精度、投入率、在线率
  - 仿真评估：按设备属性（开关/变压器）统计正常/异常数量，输出统计VO

章节来源
- [simulation_log_service.go:176-300](file://internal/das-dispatch-server/service/simulation_log_service.go#L176-L300)
- [simulation_log_service.go:472-576](file://internal/das-dispatch-server/service/simulation_log_service.go#L472-L576)
- [control_assess_service.go:164-217](file://internal/das-dispatch-server/service/control_assess_service.go#L164-L217)
- [balance_control_log.go:53-53](file://internal/das-dispatch-server/api/balance_control_log.go#L53-L53)

### 在线评估与离线评估差异
- 在线评估：
  - 使用实时遥测数据（Redis）构造潮流计算输入
  - 直接执行潮流计算并生成 STAGE/RESULT 记录
  - 适用于运行态快速校核与闭环控制
- 离线评估：
  - 基于历史或注入的模拟功率（MockPowerVO）调整变压器 P/Q
  - 重新执行潮流计算，生成 RESULT 记录
  - 适用于策略验证、回溯分析与方案对比

章节来源
- [simulation_log_service.go:53-155](file://internal/das-dispatch-server/service/simulation_log_service.go#L53-L155)
- [simulation_log_service.go:302-440](file://internal/das-dispatch-server/service/simulation_log_service.go#L302-L440)

## 依赖关系分析

```mermaid
classDiagram
class ControlAssessController {
+GetActiveControlAssess(ctx)
+GetReactiveControlAssess(ctx)
}
class ControlAssessService {
+GetActiveControlAssess(ctx,id,type)
+GetReactiveControlAssess(ctx,id,type)
-calculateDailyCounts(logs)
-calculateStatics(logs,vo)
}
class BalanceControlLogRepository {
+GetByAreaId(ctx,areaIds,type)
}
class IYfkAdapterService {
+GetZoneByLine(ctx,lineId,areaId)
}
class SimulationLogController {
+QuerySimulationLogPage(...)
+QuerySimulationAssessPage(...)
+SaveSimulationLog(...)
+SaveSimulationLogPlus(...)
+QueryStatisticsLog(...)
}
class SimulationLogService {
+SaveSimulationLog(...)
+SaveSimulationLogPlus(...)
+QuerySimulationLogPage(...)
+QuerySimulationAssessPage(...)
+QueryStatisticsLog(...)
-buildSimulationLog(...)
-buildBreakerSimulationLog(...)
-buildTransformerSimulationLog(...)
}
class CalculationService {
+CalcPowerFlow(ctx,req)
}
ControlAssessController --> ControlAssessService : "调用"
ControlAssessService --> BalanceControlLogRepository : "查询控制记录"
ControlAssessService --> IYfkAdapterService : "区域映射"
SimulationLogController --> SimulationLogService : "调用"
SimulationLogService --> CalculationService : "潮流计算"
SimulationLogService --> IYfkAdapterService : "设备/额定值"
```

图表来源
- [control_assess_controller.go:10-25](file://internal/das-dispatch-server/controller/control_assess.go#L10-L25)
- [control_assess_service.go:14-32](file://internal/das-dispatch-server/service/control_assess_service.go#L14-L32)
- [simulation_log_controller.go:12-32](file://internal/das-dispatch-server/controller/simulation_log_controller.go#L12-L32)
- [simulation_log_service.go:37-51](file://internal/das-dispatch-server/service/simulation_log_service.go#L37-L51)
- [repository.go:26-46](file://internal/das-dispatch-server/store/repository.go#L26-L46)

章节来源
- [control_assess_controller.go:10-25](file://internal/das-dispatch-server/controller/control_assess.go#L10-L25)
- [control_assess_service.go:14-32](file://internal/das-dispatch-server/service/control_assess_service.go#L14-L32)
- [simulation_log_controller.go:12-32](file://internal/das-dispatch-server/controller/simulation_log_controller.go#L12-L32)
- [simulation_log_service.go:37-51](file://internal/das-dispatch-server/service/simulation_log_service.go#L37-L51)
- [repository.go:26-46](file://internal/das-dispatch-server/store/repository.go#L26-L46)

## 性能与可用性
- 控制评价：
  - 指标计算为线性扫描，复杂度 O(N)，N 为控制记录条数
  - 日控制次数采用时间跨度归一化，避免单日内多次调用导致计数偏差
- 仿真评估：
  - 潮流计算为外部服务调用，耗时取决于模型规模与计算引擎
  - 批量保存减少数据库往返，提升吞吐
- 可用性：
  - 对缺失数据（如无记录、无设备）返回空集合或空对象，避免异常中断
  - 参数校验失败返回明确错误码与消息

章节来源
- [control_assess_service.go:121-162](file://internal/das-dispatch-server/service/control_assess_service.go#L121-L162)
- [control_assess_service.go:164-217](file://internal/das-dispatch-server/service/control_assess_service.go#L164-L217)
- [simulation_log_service.go:596-628](file://internal/das-dispatch-server/service/simulation_log_service.go#L596-L628)

## 可视化与导出
- 可视化建议：
  - 控制评价：以仪表盘形式展示日控制次数、响应率、延迟、精度、投入率、在线率
  - 仿真评估：以表格+筛选器展示 STAGE/RESULT 记录，支持按馈线、时间、设备名称过滤；统计面板显示正常/异常开关与台区数
- 数据导出建议：
  - 将分页查询结果导出为 Excel/CSV，字段包含设备ID、设备名称、属性、仿真值、实际值、状态、目标项、时间戳等
  - 控制评价结果可导出为报表，便于审计与复盘

[本节为通用建议，不直接分析具体文件]

## 质量控制与异常处理
- 评估精度质量控制：
  - 控制精度 = 平均(控制值/计划值)*100%，对零计划值进行保护
  - 响应延迟 = 成功记录的平均接收-发送时间差
  - 准确响应率 = 成功次数/总次数*100%
- 异常情况处理：
  - 无设备/无记录：返回空集合或空对象
  - 潮流计算结果为空：返回错误提示
  - 参数校验失败：返回明确的错误码与消息
- 状态判定：
  - 基于设备额定值与限制阈值判断电压合格、线路不过载等，并记录 Target 与 SimulateStatus

章节来源
- [control_assess_service.go:164-217](file://internal/das-dispatch-server/service/control_assess_service.go#L164-L217)
- [simulation_log_service.go:176-300](file://internal/das-dispatch-server/service/simulation_log_service.go#L176-L300)
- [simulation_log_service.go:472-576](file://internal/das-dispatch-server/service/simulation_log_service.go#L472-L576)
- [simulation_log_controller.go:45-64](file://internal/das-dispatch-server/controller/simulation_log_controller.go#L45-L64)

## 结论
控制评估API提供了完整的控制策略仿真与安全校核能力，涵盖在线与离线两种模式。通过统一的接口与清晰的指标体系，既满足运行态的快速评估，也支持离线策略验证与回溯分析。建议在接入侧完善可视化与导出功能，并结合质量控制规则持续优化评估精度与稳定性。