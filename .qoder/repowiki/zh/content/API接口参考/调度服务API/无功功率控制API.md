# 无功功率控制API

<cite>
**本文引用的文件**   
- [reactive_power_control.go](file://internal/das-dispatch-server/controller/reactive_power_control.go)
- [reactive_power_control_service.go](file://internal/das-dispatch-server/service/reactive_power_control_service.go)
- [reactive_power_control_api.go](file://internal/das-dispatch-server/api/reactive_power_control.go)
- [control_assess_api.go](file://internal/das-dispatch-server/api/control_assess.go)
- [yfk_types.go](file://internal/das-dispatch-server/api/yfk_types.go)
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
本文件为DAS-Go调度服务的“无功功率控制”功能提供API接口文档，聚焦于电压调节、无功补偿与功率因数校正相关的数据查询与控制评估能力。当前仓库已实现“台区统计信息查询”接口，用于获取馈线下各台区的电压、功率因数等监视信息以及合格率等统计指标；同时定义了控制效果评价指标模型，便于后续扩展自动/手动控制策略与优化计算模块。

## 项目结构
与无功功率控制相关的代码主要分布在以下层次：
- API层（请求/响应结构体）：定义对外返回的统计信息与评价模型
- Controller层：路由注册与参数校验，调用服务层
- Service层：业务编排，调用外部YFK客户端获取数据并计算统计结果
- 通用类型：设备、台区、开关等基础数据结构

```mermaid
graph TB
Client["客户端"] --> Router["Gin路由<br/>/reactive/*"]
Router --> Ctrl["ReactivePowerControlController<br/>GetCourtsInfo"]
Ctrl --> Svc["ReactivePowerControlService<br/>GetCourtsInfo"]
Svc --> YFK["YFK HTTP客户端<br/>BaseRadioAreaService.List"]
Svc --> Resp["CourtsInfoVo/MonitorInfo"]
```

图示来源
- [reactive_power_control.go:1-53](file://internal/das-dispatch-server/controller/reactive_power_control.go#L1-L53)
- [reactive_power_control_service.go:1-149](file://internal/das-dispatch-server/service/reactive_power_control_service.go#L1-L149)
- [reactive_power_control_api.go:1-40](file://internal/das-dispatch-server/api/reactive_power_control.go#L1-L40)

章节来源
- [reactive_power_control.go:1-53](file://internal/das-dispatch-server/controller/reactive_power_control.go#L1-L53)
- [reactive_power_control_service.go:1-149](file://internal/das-dispatch-server/service/reactive_power_control_service.go#L1-L149)
- [reactive_power_control_api.go:1-40](file://internal/das-dispatch-server/api/reactive_power_control.go#L1-L40)

## 核心组件
- 控制器：负责路由注册、参数校验、统一响应封装
- 服务：根据馈线ID查询台区列表，聚合电压与功率因数等监视点，计算越限计数与合格率
- API结构体：定义返回给前端的统计与监视对象
- 控制评价模型：定义控制效果评估的关键指标字段

章节来源
- [reactive_power_control.go:1-53](file://internal/das-dispatch-server/controller/reactive_power_control.go#L1-L53)
- [reactive_power_control_service.go:1-149](file://internal/das-dispatch-server/service/reactive_power_control_service.go#L1-L149)
- [reactive_power_control_api.go:1-40](file://internal/das-dispatch-server/api/reactive_power_control.go#L1-L40)
- [control_assess_api.go:1-29](file://internal/das-dispatch-server/api/control_assess.go#L1-L29)

## 架构总览
下图展示了从HTTP请求到外部数据源的数据流与处理逻辑。

```mermaid
sequenceDiagram
participant C as "客户端"
participant R as "Gin路由"
participant Ctrl as "ReactivePowerControlController"
participant Svc as "ReactivePowerControlService"
participant YFK as "YFK BaseRadioAreaService"
C->>R : GET /reactive/getCourtsInfo?lineId=...
R->>Ctrl : 解析参数 lineId
Ctrl->>Svc : GetCourtsInfo(ctx, lineId, token)
Svc->>YFK : List(RadioAreaQueryDTO{FeederMrid=lineId})
YFK-->>Svc : 台区列表
Svc->>Svc : 统计Counts/MaxValue/MinValue/Up/Down/Rate
Svc-->>Ctrl : CourtsInfoVo
Ctrl-->>C : ApiResult<CourtsInfoVo>
```

图示来源
- [reactive_power_control.go:1-53](file://internal/das-dispatch-server/controller/reactive_power_control.go#L1-L53)
- [reactive_power_control_service.go:1-149](file://internal/das-dispatch-server/service/reactive_power_control_service.go#L1-L149)

## 详细组件分析

### 接口：查询台区统计信息
- 方法名：GET /reactive/getCourtsInfo
- 功能：根据馈线ID查询该馈线下的台区统计信息，包括总数、最大/最小电压、越上限/下限数量、电压合格率及监视明细
- 请求参数
  - 查询参数
    - lineId: string，必填，馈线ID
  - 请求头
    - Authorization: string，可选，透传给下游服务使用
- 响应体
  - 统一包装：ApiResult<CourtsInfoVo>
  - 业务对象
    - counts: int，台区总数
    - maxValue: float32，最大台区电压
    - minValue: float32，最小台区电压
    - up: int，电压越上限台区数
    - down: int，电压越下限台区数
    - rate: float32，电压合格率（百分比）
    - monitor: MonitorInfo[]，监视明细数组
      - vol: float32，电压
      - cos: float32，功率因数
      - id: string，台区ID
      - name: string，台区名称

```mermaid
flowchart TD
Start(["进入 GetCourtsInfo"]) --> Validate["校验 lineId 是否为空"]
Validate --> |为空| Err["返回错误：馈线ID不能为空"]
Validate --> |非空| Query["调用 YFK 获取台区列表"]
Query --> BuildMap["构建台区映射与ID集合"]
BuildMap --> Loop["遍历台区预留采集点聚合逻辑"]
Loop --> Stats["计算 Counts/Max/Min/Up/Down/Rate"]
Stats --> Return["返回 CourtsInfoVo"]
```

图示来源
- [reactive_power_control_service.go:30-149](file://internal/das-dispatch-server/service/reactive_power_control_service.go#L30-L149)

章节来源
- [reactive_power_control.go:14-53](file://internal/das-dispatch-server/controller/reactive_power_control.go#L14-L53)
- [reactive_power_control_service.go:30-149](file://internal/das-dispatch-server/service/reactive_power_control_service.go#L30-L149)
- [reactive_power_control_api.go:1-40](file://internal/das-dispatch-server/api/reactive_power_control.go#L1-L40)

### 控制评价模型
- 用途：记录与展示控制执行效果的关键指标，便于评估电压调节、无功补偿与功率因数校正的效果
- 字段说明
  - id: string，台区ID
  - name: string，台区名称
  - counts: int64，日控制次数
  - responseRate: float32，准确响应率
  - delayTime: int64，响应延迟时间
  - accuracy: float32，控制精度
  - investRate: float32，投入率
  - onlineRate: float32，在线率

章节来源
- [control_assess_api.go:1-29](file://internal/das-dispatch-server/api/control_assess.go#L1-L29)

### 数据类型与约束
- 电压上下限阈值：在统计逻辑中采用固定常量（例如上限242.0V、下限198.0V），用于判定越限计数
- 合格率计算：基于未越限台区占比计算百分比
- 监视明细：包含电压与功率因数两个关键量，便于前端可视化与告警

章节来源
- [reactive_power_control_service.go:30-149](file://internal/das-dispatch-server/service/reactive_power_control_service.go#L30-L149)
- [reactive_power_control_api.go:1-40](file://internal/das-dispatch-server/api/reactive_power_control.go#L1-L40)

## 依赖分析
- 控制器依赖服务接口，服务通过YFK HTTP客户端访问外部系统获取台区列表
- 控制评价模型独立于统计接口，可作为后续控制日志与评估报表的基础结构

```mermaid
classDiagram
class ReactivePowerControlController {
+InstallReactivePowerControlRouter(router)
+GetCourtsInfo(ctx)
}
class ReactivePowerControlService {
+GetCourtsInfo(ctx, lineId, token) *CourtsInfoVo
}
class YFKClient {
+BaseRadioAreaService()
}
class CourtsInfoVo {
+counts int
+maxValue float32
+minValue float32
+up int
+down int
+rate float32
+monitor []MonitorInfo
}
class ControlAssess {
+id string
+name string
+counts int64
+responseRate float32
+delayTime int64
+accuracy float32
+investRate float32
+onlineRate float32
}
ReactivePowerControlController --> ReactivePowerControlService : "调用"
ReactivePowerControlService --> YFKClient : "获取台区列表"
ReactivePowerControlService --> CourtsInfoVo : "构造返回"
ControlAssess <.. CourtsInfoVo : "可组合用于评估报告"
```

图示来源
- [reactive_power_control.go:1-53](file://internal/das-dispatch-server/controller/reactive_power_control.go#L1-L53)
- [reactive_power_control_service.go:1-149](file://internal/das-dispatch-server/service/reactive_power_control_service.go#L1-L149)
- [reactive_power_control_api.go:1-40](file://internal/das-dispatch-server/api/reactive_power_control.go#L1-L40)
- [control_assess_api.go:1-29](file://internal/das-dispatch-server/api/control_assess.go#L1-L29)

章节来源
- [reactive_power_control.go:1-53](file://internal/das-dispatch-server/controller/reactive_power_control.go#L1-L53)
- [reactive_power_control_service.go:1-149](file://internal/das-dispatch-server/service/reactive_power_control_service.go#L1-L149)
- [reactive_power_control_api.go:1-40](file://internal/das-dispatch-server/api/reactive_power_control.go#L1-L40)
- [control_assess_api.go:1-29](file://internal/das-dispatch-server/api/control_assess.go#L1-L29)

## 性能考虑
- 减少不必要的遥测点读取：当前实现仅拉取台区列表，避免对每个台区进行大量遥测点查询，降低网络与IO开销
- 批量聚合：在内存中完成最大值、最小值与越限计数统计，避免多次数据库或外部系统往返
- 可扩展性：预留了设备与点位聚合逻辑位置，可按需接入实时数据源以提升准确性

[本节为通用建议，不直接分析具体文件]

## 故障排查指南
- 常见错误
  - 缺少lineId：控制器会返回“馈线ID不能为空”的错误提示
  - 外部服务异常：若YFK客户端调用失败，服务将向上抛出错误，由控制器统一返回
- 定位步骤
  - 检查请求参数lineId是否正确
  - 确认Authorization是否按下游要求传递
  - 查看YFK客户端返回的台区列表是否为空
  - 核对统计逻辑中的阈值与计算公式是否符合预期

章节来源
- [reactive_power_control.go:35-53](file://internal/das-dispatch-server/controller/reactive_power_control.go#L35-L53)
- [reactive_power_control_service.go:30-149](file://internal/das-dispatch-server/service/reactive_power_control_service.go#L30-L149)

## 结论
当前无功功率控制API提供了基础的台区统计信息查询能力，涵盖电压与功率因数的监视项以及合格率等关键指标，并为控制效果评价模型预留了数据结构。后续可在服务层扩展设备级遥测点聚合、自动/手动控制策略下发与优化计算模块，形成完整的无功优化闭环。

[本节为总结性内容，不直接分析具体文件]

## 附录

### 实际应用场景示例（调用流程示意）
- 场景一：运行态监测
  - 前端定时调用 /reactive/getCourtsInfo，传入lineId，刷新台区电压与功率因数分布，识别越限台区
- 场景二：控制效果评估
  - 结合ControlAssess模型，汇总某台区在某日的控制次数、响应率、延迟、精度、投入率与在线率，生成日报

```mermaid
sequenceDiagram
participant FE as "前端"
participant API as "/reactive/getCourtsInfo"
participant SVC as "服务层"
participant YFK as "YFK"
FE->>API : 请求 lineId
API->>SVC : 获取台区统计
SVC->>YFK : 拉取台区列表
YFK-->>SVC : 返回列表
SVC-->>API : 返回统计结果
API-->>FE : 渲染图表与指标
```

图示来源
- [reactive_power_control.go:14-53](file://internal/das-dispatch-server/controller/reactive_power_control.go#L14-L53)
- [reactive_power_control_service.go:30-149](file://internal/das-dispatch-server/service/reactive_power_control_service.go#L30-L149)

### 调优建议
- 阈值配置化：将电压上下限阈值从常量迁移至配置中心，支持按区域或时段动态调整
- 数据质量治理：对缺失或异常的遥测点进行过滤与插补，提升合格率计算的可靠性
- 异步与缓存：对热点台区的统计结果引入短时缓存，降低重复计算压力
- 指标扩展：在ControlAssess基础上增加“目标达成度”“能耗变化”等维度，完善评估体系

[本节为通用建议，不直接分析具体文件]