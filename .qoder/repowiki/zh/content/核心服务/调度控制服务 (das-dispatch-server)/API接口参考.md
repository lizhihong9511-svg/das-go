# API接口参考

<cite>
**本文引用的文件**
- [router.go](file://internal/das-dispatch-server/router.go)
- [banlance_config.go](file://internal/das-dispatch-server/controller/banlance_config.go)
- [line_balance.go](file://internal/das-dispatch-server/controller/line_balance.go)
- [run_scheme.go](file://internal/das-dispatch-server/controller/run_scheme.go)
- [simulation_log_controller.go](file://internal/das-dispatch-server/controller/simulation_log_controller.go)
- [swagger.yaml](file://api-doc\swagger\das-dispatch-server\swagger.yaml)
- [error_code_generated.md](file://docs/error_code_generated.md)
- [insecure_serving.go](file://internal/pkg/options/insecure_serving.go)
- [secure_serving.go](file://internal/pkg/options/secure_serving.go)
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
本文件为调度控制服务（das-dispatch-server）的API接口参考，覆盖以下能力：
- RESTful 端点清单：HTTP方法、URL路径、请求参数与响应格式
- 功率平衡计算接口：线路平衡、台区平衡与主动控制的调用方式
- 控制策略管理接口：策略配置、运行方案管理与执行控制
- 仿真分析接口：仿真记录保存、分页查询与统计结果
- 错误码定义与异常处理说明
- 认证授权与安全访问控制策略

## 项目结构
调度控制服务采用分层架构：路由层注册控制器，控制器负责参数校验与响应封装，业务逻辑下沉至Service层。Swagger文档由注解生成，统一返回体使用response.ApiResult。

```mermaid
graph TB
Client["客户端"] --> Router["Gin 路由<br/>initRouter()"]
Router --> CfgCtrl["平衡配置控制器<br/>/balance/*"]
Router --> LineCtrl["馈线主动平衡控制器<br/>/lineBalance/*"]
Router --> SchemeCtrl["运行方案控制器<br/>/runScheme/*"]
Router --> SimCtrl["仿真记录控制器<br/>/simulation/log/*"]
CfgCtrl --> Svc["Service 层"]
LineCtrl --> Svc
SchemeCtrl --> Svc
SimCtrl --> Svc
Svc --> DB["数据库/缓存/外部系统"]
```

图表来源
- [router.go:24-35](file://internal/das-dispatch-server/router.go#L24-L35)
- [banlance_config.go:13-32](file://internal/das-dispatch-server/controller/banlance_config.go#L13-L32)
- [line_balance.go:16-22](file://internal/das-dispatch-server/controller/line_balance.go#L16-L22)
- [run_scheme.go:21-28](file://internal/das-dispatch-server/controller/run_scheme.go#L21-L28)
- [simulation_log_controller.go:18-27](file://internal/das-dispatch-server/controller/simulation_log_controller.go#L18-L27)

章节来源
- [router.go:24-54](file://internal/das-dispatch-server/router.go#L24-L54)

## 核心组件
- 路由与中间件
  - 安装链路追踪、Span包装、TokenId设置等中间件
  - 提供 /swagger/*any 用于在线文档浏览
- 控制器分组
  - /balance：平衡配置与台区/微电网最新参数查询
  - /lineBalance：馈线主动平衡模拟调试与最新参数查询
  - /runScheme：运行方案获取与临时YX下发测试
  - /simulation/log：仿真记录的保存、分页查询与统计
- 统一响应
  - response.ApiResult 包含 success、statusCode、message、data 字段

章节来源
- [router.go:37-53](file://internal/das-dispatch-server/router.go#L37-L53)
- [swagger.yaml:641-654](file://api-doc\swagger\das-dispatch-server\swagger.yaml#L641-L654)

## 架构总览
下图展示一次“保存平衡配置”的典型请求流程：客户端发起POST到/saveConfig，路由分发至控制器，控制器绑定JSON并调用Service完成持久化，最终通过统一响应体返回。

```mermaid
sequenceDiagram
participant C as "客户端"
participant R as "路由层"
participant B as "平衡配置控制器"
participant S as "平衡配置Service"
participant D as "数据源"
C->>R : POST /balance/saveConfig
R->>B : 解析请求并转发
B->>B : JSON参数绑定与校验
B->>S : SaveConfig(configs, regionId)
S->>D : 写入配置
D-->>S : 成功/失败
S-->>B : 结果
B-->>C : response.ApiResult
```

图表来源
- [banlance_config.go:76-90](file://internal/das-dispatch-server/controller/banlance_config.go#L76-L90)
- [router.go:24-35](file://internal/das-dispatch-server/router.go#L24-L35)

## 详细组件分析

### 平衡配置管理（/balance）
- 获取平衡配置
  - 方法：GET
  - 路径：/balance/getConfigByAreaId
  - 请求头：AreaId（必填）
  - 响应：response.ApiResult
- 保存控制参数
  - 方法：POST
  - 路径：/balance/saveConfig
  - 请求体：[]BalanceConfig
  - 响应：response.ApiResult
- 获取台区最新主动平衡参数
  - 方法：GET
  - 路径：/balance/getLastParam
  - 查询参数：areaId（必填）
  - 响应：response.ApiResult{data=BalanceParamVo}
- 获取微电网最新主动平衡参数
  - 方法：GET
  - 路径：/balance/getLastNetParam
  - 查询参数：areaId（必填）、areaType（必填，枚举值见下方）
  - 响应：response.ApiResult{data=NetWorkBalanceParamVo}

章节来源
- [banlance_config.go:13-32](file://internal/das-dispatch-server/controller/banlance_config.go#L13-L32)
- [banlance_config.go:48-151](file://internal/das-dispatch-server/controller/banlance_config.go#L48-L151)
- [swagger.yaml:698-768](file://api-doc\swagger\das-dispatch-server\swagger.yaml#L698-L768)

### 馈线主动平衡（/lineBalance）
- 模拟馈线主动平衡调试
  - 方法：POST
  - 路径：/lineBalance/mockLineBalance
  - 请求体：MockLineBalanceVO
  - 响应：response.ApiResult
- 模拟馈线主动平衡调试Plus
  - 方法：POST
  - 路径：/lineBalance/mockLineBalancePlus
  - 请求体：MockPowerVO
  - 响应：response.ApiResult{data=boolean}
- 查询馈线最新的主动平衡参数
  - 方法：GET
  - 路径：/lineBalance/getLineLastParam
  - 查询参数：feederId（必填）
  - 响应：response.ApiResult{data=LineBalanceParamVo}

章节来源
- [line_balance.go:16-22](file://internal/das-dispatch-server/controller/line_balance.go#L16-L22)
- [line_balance.go:29-102](file://internal/das-dispatch-server/controller/line_balance.go#L29-L102)
- [swagger.yaml:795-843](file://api-doc\swagger\das-dispatch-server\swagger.yaml#L795-L843)

### 运行方案管理（/runScheme）
- 获取线路运行方案
  - 方法：GET
  - 路径：/runScheme/getRunScheme
  - 查询参数：graphId（必填）
  - 请求头：Authorization（用于鉴权透传）
  - 响应：response.ApiResult
- 临时YX手动下发（调试用）
  - 方法：POST
  - 路径：/pw-operation/yx/manualSetYx
  - 请求体：{"pointId": string, "value": int}
  - 响应：response.ApiResult

章节来源
- [run_scheme.go:21-28](file://internal/das-dispatch-server/controller/run_scheme.go#L21-L28)
- [run_scheme.go:35-81](file://internal/das-dispatch-server/controller/run_scheme.go#L35-L81)
- [swagger.yaml:865-885](file://api-doc\swagger\das-dispatch-server\swagger.yaml#L865-L885)

### 仿真记录（/simulation/log）
- 查询指定线路仿真记录
  - 方法：GET
  - 路径：/simulation/log/getSimulationLogList
  - 查询参数：feederId（必填）、simulateTime（可选）、type（可选，STAGE/RESULT）
  - 响应：response.ApiResult{data=[]SimulationLog}
- 分页查询仿真结果列表
  - 方法：GET
  - 路径：/simulation/log/querySimulationLogPage
  - 查询参数：pageIndex（必填）、pageSize（必填）、feederId（必填）、mockId（可选）、simulateTime（可选）、equipmentName（可选）、type（可选）
  - 响应：response.ApiResult{data=SimulationLogPageResult}
- 分页查询仿真评估列表
  - 方法：GET
  - 路径：/simulation/log/querySimulationAssessPage
  - 查询参数：同分页查询仿真结果列表
  - 响应：response.ApiResult{data=SimulationLogPageResult}
- 保存仿真记录
  - 方法：GET
  - 路径：/simulation/log/saveSimulationLog
  - 查询参数：graphId（可选）、feederId（可选）、mockId（可选）
  - 响应：response.ApiResult{data=bool}
- 保存仿真记录Plus
  - 方法：POST
  - 路径：/simulation/log/saveSimulationLogPlus
  - 请求体：MockPowerVO
  - 响应：response.ApiResult{data=bool}
- 查询仿真记录统计结果
  - 方法：GET
  - 路径：/simulation/log/queryStatisticsLog
  - 查询参数：feederId（必填）、mockId（可选）、simulateTime（可选）、type（可选）
  - 响应：response.ApiResult{data=StatisticsLogVO}

章节来源
- [simulation_log_controller.go:18-27](file://internal/das-dispatch-server/controller/simulation_log_controller.go#L18-L27)
- [simulation_log_controller.go:34-240](file://internal/das-dispatch-server/controller/simulation_log_controller.go#L34-L240)
- [swagger.yaml:886-1123](file://api-doc\swagger\das-dispatch-server\swagger.yaml#L886-L1123)

### 云辅控适配器测试（/yfkAdapter）
- 查询历史遥测数据
  - 方法：GET
  - 路径：/yfkAdapter/listHistoryYc
  - 查询参数：terminalIds（必填，逗号分隔）、propertyName（必填）、startTime（必填）、endTime（必填）
  - 响应：response.ApiResult
- 配变功率曲线查询-配网
  - 方法：GET
  - 路径：/yfkAdapter/transformerPowerLine
  - 查询参数：beginTime（必填）、endTime（必填）、lineId（必填）
  - 响应：response.ApiResult

章节来源
- [swagger.yaml:1124-1191](file://api-doc\swagger\das-dispatch-server\swagger.yaml#L1124-L1191)

### 控制评价管理（/assess）
- 获取有功控制评价信息
  - 方法：GET
  - 路径：/assess/queryActivePower
  - 查询参数：area_id（必填）
  - 响应：response.ApiResult
- 获取无功控制评价信息
  - 方法：GET
  - 路径：/assess/queryReactivePower
  - 查询参数：area_id（必填）
  - 响应：response.ApiResult

章节来源
- [swagger.yaml:658-697](file://api-doc\swagger\das-dispatch-server\swagger.yaml#L658-L697)

### 无功控制（/reactive）
- 查询台区统计信息
  - 方法：GET
  - 路径：/reactive/getCourtsInfo
  - 查询参数：lineId（必填）
  - 响应：response.ApiResult

章节来源
- [swagger.yaml:844-864](file://api-doc\swagger\das-dispatch-server\swagger.yaml#L844-L864)

### 通用响应体与示例
- 统一响应体：response.ApiResult
  - 字段：success、statusCode、message、data
- 请求示例（以保存平衡配置为例）
  - 方法：POST
  - 路径：/balance/saveConfig
  - 请求体：数组元素为BalanceConfig对象
- 响应示例
  - {
      "success": true,
      "statusCode": 200,
      "message": "保存成功",
      "data": true
    }

章节来源
- [swagger.yaml:641-654](file://api-doc\swagger\das-dispatch-server\swagger.yaml#L641-L654)
- [banlance_config.go:76-90](file://internal/das-dispatch-server/controller/banlance_config.go#L76-L90)

### 关键枚举与类型说明
- BalanceDispatchType：上调/下调
- ConditionTypeEnum：大于、小于、等于及其带等号版本
- MockTypeEnum：STAGE、RESULT
- StatusTypeEnum：RUN、STOP
- DataType：HISTORY_POINT_COUNT、MOCK
- AreaTypeEnum：区域类型（如NETWORK/MINI_NETWORK）
- EquipmentTypeEnum：设备类型（含label/name/description）

章节来源
- [swagger.yaml:546-640](file://api-doc\swagger\das-dispatch-server\swagger.yaml#L546-L640)

## 依赖分析
- 路由注册
  - initRouter 中集中安装中间件与控制器路由
- 控制器依赖
  - 各控制器通过 service.NewService() 获取对应 Service 实例
- 外部依赖
  - 运行方案接口从请求头读取 Authorization 进行鉴权透传
  - 仿真记录与平衡配置涉及数据库与缓存

```mermaid
graph LR
A["router.go<br/>initRouter()"] --> B["banlance_config.go"]
A --> C["line_balance.go"]
A --> D["run_scheme.go"]
A --> E["simulation_log_controller.go"]
B --> F["service.BalanceConfigService"]
C --> G["service.LineBalanceService"]
D --> H["service.RunSchemeService"]
E --> I["service.SimulationLogService"]
```

图表来源
- [router.go:24-35](file://internal/das-dispatch-server/router.go#L24-L35)
- [banlance_config.go:13-32](file://internal/das-dispatch-server/controller/banlance_config.go#L13-L32)
- [line_balance.go:16-22](file://internal/das-dispatch-server/controller/line_balance.go#L16-L22)
- [run_scheme.go:21-28](file://internal/das-dispatch-server/controller/run_scheme.go#L21-L28)
- [simulation_log_controller.go:18-27](file://internal/das-dispatch-server/controller/simulation_log_controller.go#L18-L27)

章节来源
- [router.go:24-54](file://internal/das-dispatch-server/router.go#L24-L54)

## 性能考虑
- 合理分页：仿真记录分页接口需传入合理的 pageIndex 与 pageSize，避免一次性拉取过多数据
- 幂等性：保存类接口建议具备幂等设计，防止重复提交导致数据不一致
- 超时与重试：对外部系统（如YFK适配）调用应设置合理超时与重试策略
- 连接池：HTTP客户端与数据库连接池按负载调优，避免资源耗尽

## 故障排查指南
- 常见错误码
  - 100001：OK
  - 100002：服务器错误
  - 100003：绑定参数错误
  - 100004：参数检验失败
  - 100005：Token不合法
  - 100006：找不到页面
  - 100007：找不到记录
  - 100008：调用接口错误
  - 100009：方法未实现
  - 100101：数据库错误
  - 100102：记录已存在
  - 5002：未登录
  - 5003：用户信息过期
  - 5004：无访问权限
  - 5005：缺少token
  - 5006：Token已失效
  - 100206：加密错误
  - 100207：签名不合法
  - 100208：密码不正确
  - 100301~100308：编码/解码/序列化相关错误
  - 110001：用户未找到
  - 110002：用户已存在
- 定位步骤
  - 检查HTTP状态码与返回code/message
  - 核对请求参数是否满足必填与格式要求
  - 查看链路追踪ID（中间件注入）辅助跨服务排查
  - 对鉴权问题确认Authorization是否正确传递

章节来源
- [error_code_generated.md:1-54](file://docs/error_code_generated.md#L1-L54)
- [router.go:37-45](file://internal/das-dispatch-server/router.go#L37-L45)

## 结论
本文档基于仓库中的控制器与Swagger定义，梳理了调度控制服务的RESTful接口，涵盖平衡配置、馈线主动平衡、运行方案与仿真记录等核心能力，并给出错误码与安全策略说明。建议在集成时结合Swagger在线文档与统一响应体规范进行联调与排障。

## 附录

### 安全与认证
- 非安全端口（HTTP）
  - 默认监听地址与端口可配置，适用于内网或开发环境
- 安全端口（HTTPS）
  - 支持TLS证书配置，生产环境建议使用HTTPS
- 鉴权
  - 部分接口（如运行方案）从请求头读取 Authorization 进行鉴权透传
  - 未登录或缺少Token将返回相应错误码

章节来源
- [insecure_serving.go:16-37](file://internal/pkg/options/insecure_serving.go#L16-L37)
- [secure_serving.go:16-68](file://internal/pkg/options/secure_serving.go#L16-L68)
- [run_scheme.go:51-54](file://internal/das-dispatch-server/controller/run_scheme.go#L51-L54)