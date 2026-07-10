# 调度服务API

<cite>
**本文引用的文件**   
- [router.go](file://internal/das-dispatch-server/router.go)
- [banlance_config.go](file://internal/das-dispatch-server/controller/banlance_config.go)
- [line_balance.go](file://internal/das-dispatch-server/controller/line_balance.go)
- [swagger.yaml](file://api-doc\swagger\das-dispatch-server\swagger.yaml)
- [calculation_service.go](file://internal/das-dispatch-server/service/calculation_service.go)
- [reactive_power_control_service.go](file://internal/das-dispatch-server/service/reactive_power_control_service.go)
- [balance_config_service.go](file://internal/das-dispatch-server/service/balance_config_service.go)
- [device.go](file://internal/das-dispatch-server/api/device.go)
</cite>

## 目录
1. [简介](#简介)
2. [项目结构](#项目结构)
3. [核心组件](#核心组件)
4. [架构总览](#架构总览)
5. [详细接口说明](#详细接口说明)
6. [依赖分析](#依赖分析)
7. [性能考虑](#性能考虑)
8. [故障排查指南](#故障排查指南)
9. [结论](#结论)
10. [附录](#附录)

## 简介
本文件为 DAS-Go 调度服务的对外 HTTP API 文档，聚焦以下能力：
- 功率平衡计算与主动功率控制
- 潮流计算集成（仿真与优化）
- 运行方案管理
- 平衡配置管理、线路平衡计算、台区平衡控制
- 储能充放电策略相关接口（通过定时任务与配置驱动）
- 无功控制辅助查询
- 仿真记录与评估统计

所有接口统一返回 response.ApiResult 封装结构。

## 项目结构
调度服务采用分层架构：Controller 负责路由与参数绑定，Service 承载业务逻辑，Store 访问数据源，外部系统通过 HTTP 调用。Swagger 文档位于 api-doc/swagger/das-dispatch-server。

```mermaid
graph TB
Client["客户端"] --> Router["Gin 路由<br/>router.go"]
Router --> CtrlBalance["平衡配置控制器<br/>banlance_config.go"]
Router --> CtrlLine["馈线平衡控制器<br/>line_balance.go"]
CtrlBalance --> SvcBalance["平衡配置服务<br/>balance_config_service.go"]
CtrlLine --> SvcLine["线路平衡服务"]
SvcBalance --> ExtCalc["潮流计算服务<br/>calculation_service.go"]
SvcBalance --> ExtReactive["无功控制服务<br/>reactive_power_control_service.go"]
SvcBalance --> Store["存储层"]
```

图表来源
- [router.go:24-35](file://internal/das-dispatch-server/router.go#L24-L35)
- [banlance_config.go:13-32](file://internal/das-dispatch-server/controller/banlance_config.go#L13-L32)
- [line_balance.go:15-22](file://internal/das-dispatch-server/controller/line_balance.go#L15-L22)
- [calculation_service.go:18-31](file://internal/das-dispatch-server/service/calculation_service.go#L18-L31)
- [reactive_power_control_service.go:12-17](file://internal/das-dispatch-server/service/reactive_power_control_service.go#L12-L17)

章节来源
- [router.go:24-35](file://internal/das-dispatch-server/router.go#L24-L35)

## 核心组件
- 路由注册：统一在 router.go 中安装各模块路由与中间件（链路追踪、Token 注入）。
- 控制器：按功能域划分，如平衡配置、馈线平衡、无功控制、运行方案、仿真日志等。
- 服务层：封装业务逻辑，必要时调用外部服务（如潮流计算、云辅控适配器）。
- 响应体：response.ApiResult，包含 success、statusCode、message、data。

章节来源
- [router.go:24-53](file://internal/das-dispatch-server/router.go#L24-L53)

## 架构总览
调度服务对外暴露 RESTful 接口，内部通过 Service 组合业务逻辑，必要时调用外部系统（如潮流计算服务、云辅控适配器），并持久化仿真与评估结果。

```mermaid
sequenceDiagram
participant C as "客户端"
participant R as "路由层<br/>router.go"
participant B as "平衡配置控制器<br/>banlance_config.go"
participant S as "平衡配置服务<br/>balance_config_service.go"
participant CF as "潮流计算服务<br/>calculation_service.go"
participant RC as "无功控制服务<br/>reactive_power_control_service.go"
C->>R : GET /balance/getConfigByAreaId
R->>B : 分发请求
B->>S : GetConfigByAreaId(areaId)
S-->>B : 配置列表
B-->>C : ApiResult{data : []BalanceConfig}
C->>R : POST /lineBalance/mockLineBalance
R->>B : 分发请求
B->>S : MockLineBalance(vo)
S->>CF : CalcPowerFlow(...)
CF-->>S : 计算结果
S->>RC : GetCourtsInfo(lineId, token)
RC-->>S : 台区信息
S-->>B : 调试结果
B-->>C : ApiResult{data : ...}
```

图表来源
- [router.go:24-35](file://internal/das-dispatch-server/router.go#L24-L35)
- [banlance_config.go:13-32](file://internal/das-dispatch-server/controller/banlance_config.go#L13-L32)
- [line_balance.go:15-22](file://internal/das-dispatch-server/controller/line_balance.go#L15-L22)
- [calculation_service.go:18-31](file://internal/das-dispatch-server/service/calculation_service.go#L18-L31)
- [reactive_power_control_service.go:12-17](file://internal/das-dispatch-server/service/reactive_power_control_service.go#L12-L17)

## 详细接口说明

### 通用约定
- 内容类型：application/json
- 统一响应：response.ApiResult
  - success: boolean
  - statusCode: integer
  - message: string
  - data: 任意类型（由具体接口定义）

章节来源
- [swagger.yaml:641-654](file://api-doc\swagger\das-dispatch-server\swagger.yaml#L641-L654)

### 平衡配置管理
- 获取平衡配置
  - 方法：GET
  - 路径：/balance/getConfigByAreaId
  - 请求头：AreaId（必填）
  - 响应：ApiResult，data 为 BalanceConfig 列表
- 保存控制参数
  - 方法：POST
  - 路径：/balance/saveConfig
  - 请求体：[]BalanceConfig
  - 响应：ApiResult，data 为 true
- 获取台区最新主动平衡参数
  - 方法：GET
  - 路径：/balance/getLastParam
  - 查询参数：areaId（必填）
  - 响应：ApiResult，data 为 BalanceParamVo
- 获取微电网最新主动平衡参数
  - 方法：GET
  - 路径：/balance/getLastNetParam
  - 查询参数：areaId（必填）、areaType（必填，枚举值 NETWORK/MINI_NETWORK）
  - 响应：ApiResult，data 为 NetWorkBalanceParamVo

章节来源
- [banlance_config.go:13-32](file://internal/das-dispatch-server/controller/banlance_config.go#L13-L32)
- [banlance_config.go:48-65](file://internal/das-dispatch-server/controller/banlance_config.go#L48-L65)
- [banlance_config.go:67-90](file://internal/das-dispatch-server/controller/banlance_config.go#L67-L90)
- [banlance_config.go:92-114](file://internal/das-dispatch-server/controller/banlance_config.go#L92-L114)
- [banlance_config.go:116-151](file://internal/das-dispatch-server/controller/banlance_config.go#L116-L151)
- [swagger.yaml:698-768](file://api-doc\swagger\das-dispatch-server\swagger.yaml#L698-L768)
- [swagger.yaml:719-744](file://api-doc\swagger\das-dispatch-server\swagger.yaml#L719-L744)

### 线路平衡计算与调试
- 模拟馈线主动平衡调试
  - 方法：POST
  - 路径：/lineBalance/mockLineBalance
  - 请求体：MockLineBalanceVO
  - 响应：ApiResult
- 模拟馈线主动平衡调试Plus
  - 方法：POST
  - 路径：/lineBalance/mockLineBalancePlus
  - 请求体：MockPowerVO
  - 响应：ApiResult，data 为 boolean
- 查询馈线最新的主动平衡参数
  - 方法：GET
  - 路径：/lineBalance/getLineLastParam
  - 查询参数：feederId（必填）
  - 响应：ApiResult，data 为 LineBalanceParamVo

章节来源
- [line_balance.go:15-22](file://internal/das-dispatch-server/controller/line_balance.go#L15-L22)
- [line_balance.go:29-52](file://internal/das-dispatch-server/controller/line_balance.go#L29-L52)
- [line_balance.go:54-77](file://internal/das-dispatch-server/controller/line_balance.go#L54-L77)
- [line_balance.go:79-102](file://internal/das-dispatch-server/controller/line_balance.go#L79-L102)
- [swagger.yaml:795-843](file://api-doc\swagger\das-dispatch-server\swagger.yaml#L795-L843)
- [swagger.yaml:769-794](file://api-doc\swagger\das-dispatch-server\swagger.yaml#L769-L794)

### 有功控制评价
- 获取有功控制评价信息
  - 方法：GET
  - 路径：/assess/queryActivePower
  - 查询参数：area_id（台区ID）
  - 响应：ApiResult
- 获取无功控制评价信息
  - 方法：GET
  - 路径：/assess/queryReactivePower
  - 查询参数：area_id（台区ID）
  - 响应：ApiResult

章节来源
- [swagger.yaml:658-697](file://api-doc\swagger\das-dispatch-server\swagger.yaml#L658-L697)

### 无功控制
- 查询台区统计信息
  - 方法：GET
  - 路径：/reactive/getCourtsInfo
  - 查询参数：lineId（馈线ID，必填）
  - 响应：ApiResult

章节来源
- [reactive_power_control_service.go:12-17](file://internal/das-dispatch-server/service/reactive_power_control_service.go#L12-L17)
- [swagger.yaml:844-864](file://api-doc\swagger\das-dispatch-server\swagger.yaml#L844-L864)

### 运行方案管理
- 获取线路运行方案
  - 方法：GET
  - 路径：/runScheme/getRunScheme
  - 查询参数：graphId（图形ID，必填）
  - 响应：ApiResult

章节来源
- [swagger.yaml:865-885](file://api-doc\swagger\das-dispatch-server\swagger.yaml#L865-L885)

### 仿真记录与评估
- 查询指定线路仿真记录
  - 方法：GET
  - 路径：/simulation/log/getSimulationLogList
  - 查询参数：feederId（必填）、simulateTime（可选）、type（STAGE/RESULT，可选）
  - 响应：ApiResult，data 为 SimulationLog 数组
- 分页查询仿真评估列表
  - 方法：GET
  - 路径：/simulation/log/querySimulationAssessPage
  - 查询参数：pageIndex、pageSize、feederId（必填）、simulateTime（可选）、mockId（可选）、equipmentName（可选）、type（可选）
  - 响应：ApiResult，data 为 SimulationLogPageResult
- 分页查询仿真结果列表
  - 方法：GET
  - 路径：/simulation/log/querySimulationLogPage
  - 查询参数：同“分页查询仿真评估列表”
  - 响应：ApiResult，data 为 SimulationLogPageResult
- 查询仿真记录统计结果
  - 方法：GET
  - 路径：/simulation/log/queryStatisticsLog
  - 查询参数：feederId（必填）、mockId（可选）、simulateTime（可选）、type（可选）
  - 响应：ApiResult，data 为 StatisticsLogVO
- 保存仿真记录
  - 方法：GET
  - 路径：/simulation/log/saveSimulationLog
  - 查询参数：graphId（可选）、feederId（可选）、mockId（可选）
  - 响应：ApiResult，data 为 boolean
- 保存仿真记录Plus
  - 方法：POST
  - 路径：/simulation/log/saveSimulationLogPlus
  - 请求体：MockPowerVO
  - 响应：ApiResult，data 为 boolean

章节来源
- [swagger.yaml:886-1123](file://api-doc\swagger\das-dispatch-server\swagger.yaml#L886-L1123)

### 云辅控适配器测试
- 查询历史遥测数据
  - 方法：GET
  - 路径：/yfkAdapter/listHistoryYc
  - 查询参数：terminalIds（终端ID列表，逗号分隔，必填）、propertyName（属性名，必填）、startTime、endTime（时间格式：YYYY-MM-DD HH:mm:ss，必填）
  - 响应：ApiResult
- 配变功率曲线查询-配网
  - 方法：GET
  - 路径：/yfkAdapter/transformerPowerLine
  - 查询参数：beginTime、endTime（必填）、lineId（必填）
  - 响应：ApiResult

章节来源
- [swagger.yaml:1124-1191](file://api-doc\swagger\das-dispatch-server\swagger.yaml#L1124-L1191)

### 数据模型要点
- BalanceConfig：平衡配置项，含区域标识、优先级、边界条件、分配方式、启用状态等
- BalanceInput/BalanceOutput：平衡输入输出项，含调节目标、上下限、灵敏度、偏差率等
- BalanceParamVo/LineBalanceParamVo：主动平衡参数聚合，含常规负荷、光伏功率、可调范围、输入输出列表等
- MockLineBalanceVO/MockPowerVO：模拟调试参数，含设备开关状态、模拟注入功率、识别类型等
- SwitchEquipmentStatus/SwitchEquipmentStatusVO：设备状态与泛化值（电流比值/电压合格率）
- SimulationLog/SimulationLogPageResult/StatisticsLogVO：仿真记录、分页结果与统计指标

章节来源
- [swagger.yaml:2-654](file://api-doc\swagger\das-dispatch-server\swagger.yaml#L2-L654)

## 依赖分析
- 控制器到服务：每个 Controller 持有对应 Service 实例，通过 Service 工厂创建。
- 服务到外部系统：
  - CalculationService：提供 CalcPowerFlow 与 CalcOptPowerFlow，用于潮流仿真与优化。
  - ReactivePowerControlService：提供 GetCourtsInfo，用于查询台区统计信息。
- 常量与单位：
  - 设备信息与主动平衡常量定义于 device.go，包括控制目标默认值、调节裕度、电压转换系数等。

```mermaid
classDiagram
class BalanceConfigController {
+GetConfigByAreaId(ctx)
+SaveConfig(ctx)
+GetLastParam(ctx)
+GetLastNetParam(ctx)
}
class LineBalanceController {
+MockLineBalance(ctx)
+MockLineBalancePlus(ctx)
+GetLineLastParam(ctx)
}
class BalanceConfigService {
+GetConfigByAreaId(ctx, areaId)
+SaveConfig(ctx, configs, regionId)
+GetCourtsLastParam(ctx, areaId)
+GetLastNetParam(ctx, areaId, areaType)
}
class LineBalanceService {
+MockLineBalance(ctx, vo)
+MockLineBalancePlus(ctx, vo)
+GetLineLastParam(ctx, feederId)
}
class CalculationService {
+CalcPowerFlow(ctx, req)
+CalcOptPowerFlow(ctx, req)
}
class ReactivePowerControlService {
+GetCourtsInfo(ctx, lineId, token)
}
BalanceConfigController --> BalanceConfigService : "调用"
LineBalanceController --> LineBalanceService : "调用"
BalanceConfigService --> CalculationService : "使用"
BalanceConfigService --> ReactivePowerControlService : "使用"
```

图表来源
- [banlance_config.go:13-32](file://internal/das-dispatch-server/controller/banlance_config.go#L13-L32)
- [line_balance.go:15-22](file://internal/das-dispatch-server/controller/line_balance.go#L15-L22)
- [calculation_service.go:18-31](file://internal/das-dispatch-server/service/calculation_service.go#L18-L31)
- [reactive_power_control_service.go:12-17](file://internal/das-dispatch-server/service/reactive_power_control_service.go#L12-L17)

章节来源
- [calculation_service.go:18-31](file://internal/das-dispatch-server/service/calculation_service.go#L18-L31)
- [reactive_power_control_service.go:12-17](file://internal/das-dispatch-server/service/reactive_power_control_service.go#L12-L17)
- [device.go:31-37](file://internal/das-dispatch-server/api/device.go#L31-L37)

## 性能考虑
- 连接池与超时：HTTP 客户端默认最大空闲连接数与主机连接数可提升并发吞吐；合理设置超时避免长尾请求阻塞。
- 批量操作：保存配置与仿真记录建议批量提交，减少网络往返。
- 缓存与幂等：对频繁读取的配置与台区信息可引入缓存；保存类接口需保证幂等性。
- 分库与分页：仿真记录与评估结果采用分页查询，避免一次性加载大量数据。
- 异步处理：耗时计算（如潮流仿真）可考虑异步任务与回调通知。

[本节为通用指导，不直接分析具体文件]

## 故障排查指南
- 参数校验失败：当缺少必填参数或类型不合法时，控制器会返回明确的错误消息（如“台区ID不能为空”）。
- 绑定异常：JSON 绑定失败将返回 400 错误码与提示信息。
- 外部调用异常：若调用外部服务（如潮流计算、云辅控适配器）失败，应检查网络连通性与服务可用性，并在日志中记录错误上下文。
- 统一响应：所有错误均通过 response.Fail 或 response.FailWithMessage 返回，便于前端统一处理。

章节来源
- [banlance_config.go:101-114](file://internal/das-dispatch-server/controller/banlance_config.go#L101-L114)
- [banlance_config.go:126-151](file://internal/das-dispatch-server/controller/banlance_config.go#L126-L151)
- [line_balance.go:38-52](file://internal/das-dispatch-server/controller/line_balance.go#L38-L52)
- [line_balance.go:63-77](file://internal/das-dispatch-server/controller/line_balance.go#L63-L77)

## 结论
调度服务提供了完整的功率平衡与主动控制能力，涵盖配置管理、线路与台区平衡、潮流计算集成、运行方案管理与仿真评估。通过统一的 ApiResult 响应与清晰的 Swagger 文档，便于快速集成与联调。建议在集成时关注参数校验、错误处理与性能优化实践。

[本节为总结，不直接分析具体文件]

## 附录
- 调用示例（概念性）
  - 获取平衡配置：GET /balance/getConfigByAreaId?areaId=xxx
  - 保存控制参数：POST /balance/saveConfig，Body 为 BalanceConfig 数组
  - 模拟馈线平衡：POST /lineBalance/mockLineBalance，Body 为 MockLineBalanceVO
  - 查询台区统计：GET /reactive/getCourtsInfo?lineId=xxx
  - 获取运行方案：GET /runScheme/getRunScheme?graphId=xxx
  - 查询仿真记录：GET /simulation/log/querySimulationLogPage?pageIndex=1&pageSize=20&feederId=xxx
- 集成建议
  - 使用 Swagger UI 进行在线调试与生成客户端代码
  - 遵循统一的错误处理与重试策略
  - 对关键接口增加监控与告警

[本节为补充说明，不直接分析具体文件]