# 平衡配置管理API

<cite>
**本文引用的文件**   
- [banlance_config.go](file://internal/das-dispatch-server/controller/banlance_config.go)
- [balance_config_service.go](file://internal/das-dispatch-server/service/balance_config_service.go)
- [balance_config.go](file://internal/das-dispatch-server/api/balance_config.go)
- [balance_config_enum.go](file://internal/das-dispatch-server/enums/balance_config_enum.go)
- [swagger.json](file://api-doc/swagger/das-dispatch-server/swagger.json)
</cite>

## 目录
1. [简介](#简介)
2. [项目结构](#项目结构)
3. [核心组件](#核心组件)
4. [架构总览](#架构总览)
5. [详细接口说明](#详细接口说明)
6. [依赖分析](#依赖分析)
7. [性能与一致性](#性能与一致性)
8. [故障排查指南](#故障排查指南)
9. [结论](#结论)
10. [附录：参数字典与取值范围](#附录参数字典与取值范围)

## 简介
本文件为 DAS-Go 调度服务中“平衡配置管理”的 API 文档，聚焦功率平衡配置的增删改查能力，覆盖线路阻抗、设备容量限制、运行约束等配置项的管理。文档包含：
- HTTP 方法与 URL 模式
- 请求参数校验规则
- 响应数据结构
- 配置参数的业务含义与取值范围
- 版本管理与批量操作的使用示例（基于现有接口的组合用法）

## 项目结构
与平衡配置管理相关的代码位于 das-dispatch-server 模块内，采用 Controller-Service-API/DTO 分层组织：
- Controller 层负责路由注册与入参绑定、调用 Service
- Service 层实现业务逻辑，包括查询最新或历史参数、计算控制值、读取外部数据源等
- API 层定义请求/响应模型与枚举类型
- Swagger 文档提供对外接口契约

```mermaid
graph TB
Client["客户端"] --> Router["Gin 路由组 /balance"]
Router --> Ctrl["BalanceConfigController<br/>banlance_config.go"]
Ctrl --> Svc["BalanceConfigService<br/>balance_config_service.go"]
Svc --> RepoCfg["配置仓储 BalanceConfigRepository"]
Svc --> RepoIn["输入仓储 BalanceInputRepository"]
Svc --> RepoOut["输出仓储 BalanceOutputRepository"]
Svc --> Yfk["YFK 适配器 IYfkAdapterService"]
Svc --> Feeder["BaseFeederService"]
Svc --> RadioArea["BaseRadioAreaClient"]
```

图表来源
- [banlance_config.go:11-32](file://internal/das-dispatch-server/controller/banlance_config.go#L11-L32)
- [balance_config_service.go:40-64](file://internal/das-dispatch-server/service/balance_config_service.go#L40-L64)

章节来源
- [banlance_config.go:11-32](file://internal/das-dispatch-server/controller/banlance_config.go#L11-L32)
- [balance_config_service.go:40-64](file://internal/das-dispatch-server/service/balance_config_service.go#L40-L64)

## 核心组件
- 控制器：负责路由注册与参数解析，调用服务层完成业务处理
- 服务层：封装配置保存、按区域查询配置、台区/微电网最新参数获取与计算、历史参数回退等
- API 模型：定义配置实体、输入输出 VO、经济策略等数据结构
- 枚举：统一标识类型、边界条件、优先级、启用状态、分配方式等

章节来源
- [banlance_config.go:34-46](file://internal/das-dispatch-server/controller/banlance_config.go#L34-L46)
- [balance_config_service.go:18-38](file://internal/das-dispatch-server/service/balance_config_service.go#L18-L38)
- [balance_config.go:16-62](file://internal/das-dispatch-server/api/balance_config.go#L16-L62)
- [balance_config_enum.go:70-169](file://internal/das-dispatch-server/enums/balance_config_enum.go#L70-L169)

## 架构总览
下图展示了从 HTTP 请求到数据落库与外部系统交互的整体流程。

```mermaid
sequenceDiagram
participant C as "客户端"
participant R as "路由 /balance"
participant Ctrl as "BalanceConfigController"
participant Svc as "BalanceConfigService"
participant Repo as "配置仓储"
participant Ext as "外部系统(馈线/台区/YFK)"
C->>R : POST /balance/saveConfig
R->>Ctrl : 解析JSON并绑定
Ctrl->>Svc : SaveConfig(configs, regionId)
Svc->>Ext : 根据type查询区域名称(可选)
Svc->>Repo : 批量保存配置
Repo-->>Svc : 成功
Svc-->>Ctrl : 返回成功
Ctrl-->>C : {code,msg,data : true}
```

图表来源
- [banlance_config.go:76-90](file://internal/das-dispatch-server/controller/banlance_config.go#L76-L90)
- [balance_config_service.go:76-103](file://internal/das-dispatch-server/service/balance_config_service.go#L76-L103)

## 详细接口说明

### 通用约定
- 基础路径：/balance
- 请求格式：application/json
- 响应格式：统一包装 response.ApiResult
- 区域上下文：部分接口通过请求头 region 传入 regionId

章节来源
- [banlance_config.go:13-32](file://internal/das-dispatch-server/controller/banlance_config.go#L13-L32)
- [swagger.json:145-180](file://api-doc/swagger/das-dispatch-server/swagger.json#L145-L180)

---

### 1) 获取平衡配置
- 方法：GET
- 路径：/balance/getConfigByAreaId
- 请求头：
  - AreaId: string，必填，区域ID
- 响应：response.ApiResult，data 为配置列表

业务说明
- 用于根据区域ID获取该区域的平衡配置集合，便于前端展示与编辑。

章节来源
- [banlance_config.go:48-65](file://internal/das-dispatch-server/controller/banlance_config.go#L48-L65)
- [swagger.json:69-99](file://api-doc/swagger/das-dispatch-server/swagger.json#L69-L99)

---

### 2) 保存控制参数（批量）
- 方法：POST
- 路径：/balance/saveConfig
- 请求体：[]BalanceConfig，必填
- 请求头：
  - region: string，可选，区域上下文ID（用于写入配置记录）
- 响应：response.ApiResult，data 为 true

字段说明（BalanceConfig）
- id: string，唯一标识；为空时服务端自动生成
- identifier: IdentifyTypeEnum，标识类型（如电压合格、线路不过载、配变不重过载、经济性目标等）
- allot: AllotTypeEnum，分配方式（按可调能力分配/轮控）
- type: AreaTypeEnum，区域类型（SUBSTATION/LINE/COURTS/SOFT/NETWORK/MINI_NETWORK）
- priorityLevel: PriorityTypeEnum，优先级（ONE/TWO/THREE/FOUR）
- limitCondition: ConditionTypeEnum，边界条件（GE/LE/GEEQ/LEEQ/EQ，兼容 >/< />= /<= /==）
- limitValue: string，边界值（字符串形式，便于单位与精度表达）
- limitUnit: string，边界值单位
- runStatus: StatusTypeEnum，启用状态（RUN/STOP）
- areaId: string，区域ID
- areaName: string，区域名称（由服务端根据areaId与type回填）
- regionId: string，村/区域上下文ID（由请求头region注入）
- otherInfo: string，备用扩展字段
- times: string，时间段（非数据库字段，用于展示）
- parameter: string，参数（非数据库字段，用于展示）

校验规则
- 请求体必须为非空数组
- identifier、type、priorityLevel、limitCondition、runStatus 需为合法枚举值
- limitValue 应为可解析的数字字符串
- 若未传 id，服务端将生成新ID；已存在ID则视为更新

业务说明
- 支持批量保存多条配置，自动填充区域名称与上下文ID，适用于线路阻抗、设备容量限制、运行约束等配置的统一维护。

章节来源
- [banlance_config.go:67-90](file://internal/das-dispatch-server/controller/banlance_config.go#L67-L90)
- [balance_config.go:16-62](file://internal/das-dispatch-server/api/balance_config.go#L16-L62)
- [balance_config_service.go:76-103](file://internal/das-dispatch-server/service/balance_config_service.go#L76-L103)
- [swagger.json:145-180](file://api-doc/swagger/das-dispatch-server/swagger.json#L145-L180)

---

### 3) 获取台区最新主动平衡参数
- 方法：GET
- 路径：/balance/getLastParam
- 查询参数：
  - areaId: string，必填，台区ID
- 响应：response.ApiResult，data 为 BalanceParamVo

返回字段要点
- areaName: 区域名称
- inputs: 输入参数列表（含标识、优先级、边界条件、实际值、调节命令值等）
- counts: 台区调节值
- loadValue: 常规负荷
- photovoltaicPower: 光伏发电功率
- courtsValue: 台区主动平衡值
- outputs: 输出参数（储能、光伏、充电枪等的上下限与控制信息）
- balanceDispatchType: 调节方向（上调/下调）
- manageId: 管理ID（当处于计算过程中时返回）

业务说明
- 优先返回最近一次计算结果；若超过时间阈值或无进行中任务，则实时计算并返回最新值。

章节来源
- [banlance_config.go:92-114](file://internal/das-dispatch-server/controller/banlance_config.go#L92-L114)
- [balance_config_service.go:455-542](file://internal/das-dispatch-server/service/balance_config_service.go#L455-L542)
- [swagger.json:101-143](file://api-doc/swagger/das-dispatch-server/swagger.json#L101-L143)

---

### 4) 获取微电网最新主动平衡参数
- 方法：GET
- 路径：/balance/getLastNetParam
- 查询参数：
  - areaId: string，必填，区域ID
  - areaType: string，必填，区域类型（NETWORK/MINI_NETWORK）
- 响应：response.ApiResult，data 为 NetWorkBalanceParamVo

返回字段要点
- areaName: 区域名称
- inputs: 输入参数列表（含经济性目标、电压合格、配变不重过载等）
- counts: 微电网调节值
- loadValue: 常规负荷
- photovoltaicPower: 光伏发电功率
- courtsValue: 微电网主动平衡值
- outputs: 输出参数（储能、光伏、沼气、可控负荷等的上下限与控制信息）
- conclusion: 结论（上调/下调/平衡）
- balanceDispatchType: 调节方向
- manageId: 管理ID（当处于计算过程中时返回）

业务说明
- 支持经济性目标时段匹配与实时数据回填；若上次计算未完成且未超时，则返回历史中间结果。

章节来源
- [banlance_config.go:116-151](file://internal/das-dispatch-server/controller/banlance_config.go#L116-L151)
- [balance_config_service.go:105-271](file://internal/das-dispatch-server/service/balance_config_service.go#L105-L271)
- [swagger.json:101-143](file://api-doc/swagger/das-dispatch-server/swagger.json#L101-L143)

---

### 5) 其他相关接口（同域）
- 线路平衡参数查询：GET /lineBalance/getLineLastParam
- 模拟调试接口：POST /lineBalance/mockLineBalance、POST /lineBalance/mockLineBalancePlus
- 无功控制统计：GET /reactive/getCourtsInfo
- 运行方案查询：GET /runScheme/getRunScheme

章节来源
- [swagger.json:182-369](file://api-doc/swagger/das-dispatch-server/swagger.json#L182-L369)

## 依赖分析
- 控制器依赖服务层，服务层依赖多个仓储与外部适配：
  - 配置仓储：保存/查询配置
  - 输入/输出仓储：持久化计算过程中的输入输出
  - 平衡管理器仓储：查询与管理计算任务状态
  - 外部适配：
    - BaseFeederService：根据线路MRID获取名称
    - BaseRadioAreaClient：根据台区/微网ID获取名称
    - IYfkAdapterService：获取功率、设备、调节范围、经济策略等

```mermaid
classDiagram
class BalanceConfigController {
+GetConfigByAreaId(ctx, areaId)
+SaveConfig(ctx, configs, regionId)
+GetLastParam(ctx, areaId)
+GetLastNetParam(ctx, areaId, areaType)
}
class BalanceConfigService {
+GetConfigByAreaId(ctx, areaId)
+SaveConfig(ctx, configs, regionId)
+GetCourtsLastParam(ctx, areaId)
+GetLastNetParam(ctx, areaId, areaType)
+SpecialHandleConfig(ctx, lineId)
+ListRunConfigLineIds(ctx)
}
class BalanceConfigRepository
class BalanceInputRepository
class BalanceOutputRepository
class BalanceManagerRepository
class BaseFeederService
class BaseRadioAreaClient
class IYfkAdapterService
BalanceConfigController --> BalanceConfigService : "调用"
BalanceConfigService --> BalanceConfigRepository : "读写配置"
BalanceConfigService --> BalanceInputRepository : "读写输入"
BalanceConfigService --> BalanceOutputRepository : "读写输出"
BalanceConfigService --> BalanceManagerRepository : "查询管理记录"
BalanceConfigService --> BaseFeederService : "获取线路名称"
BalanceConfigService --> BaseRadioAreaClient : "获取台区/微网名称"
BalanceConfigService --> IYfkAdapterService : "获取功率/范围/策略"
```

图表来源
- [banlance_config.go:34-46](file://internal/das-dispatch-server/controller/banlance_config.go#L34-L46)
- [balance_config_service.go:40-64](file://internal/das-dispatch-server/service/balance_config_service.go#L40-L64)

章节来源
- [banlance_config.go:34-46](file://internal/das-dispatch-server/controller/banlance_config.go#L34-L46)
- [balance_config_service.go:40-64](file://internal/das-dispatch-server/service/balance_config_service.go#L40-L64)

## 性能与一致性
- 缓存与刷新策略
  - 台区/微电网参数查询会判断上一次计算是否完成或是否超过时间阈值（例如5分钟），以决定是否重新计算
  - 台区在特定状态下（如长时间未刷新且不平衡）可能触发清理并重算
- 幂等性
  - 保存接口对未传ID的配置自动生成ID，已传ID视为更新；建议调用方在重试时携带原ID以保证幂等
- 并发安全
  - 计算过程通过管理记录进行状态隔离，避免重复计算冲突

章节来源
- [balance_config_service.go:120-145](file://internal/das-dispatch-server/service/balance_config_service.go#L120-L145)
- [balance_config_service.go:476-508](file://internal/das-dispatch-server/service/balance_config_service.go#L476-L508)

## 故障排查指南
- 常见错误
  - 参数缺失：如 areaId、areaType 为空，将返回明确错误消息
  - 枚举非法：identifier、type、priorityLevel、limitCondition、runStatus 等枚举值不在允许范围内
  - 外部依赖失败：YFK 适配器或基础服务不可用导致查询失败
- 定位步骤
  - 检查请求头 region 是否正确传递
  - 确认 areaId 与 type 的组合是否有效
  - 查看服务日志中的具体错误信息（如“缺少请求参数”、“查询管理记录失败”等）

章节来源
- [banlance_config.go:101-114](file://internal/das-dispatch-server/controller/banlance_config.go#L101-L114)
- [banlance_config.go:126-151](file://internal/das-dispatch-server/controller/banlance_config.go#L126-L151)
- [balance_config_service.go:110-118](file://internal/das-dispatch-server/service/balance_config_service.go#L110-L118)

## 结论
平衡配置管理提供了统一的配置保存与查询能力，结合台区与微电网的最新参数计算，满足功率平衡场景下的配置维护与运行监控需求。通过枚举化的约束与灵活的边界条件，能够覆盖线路阻抗、设备容量限制、运行约束等多种配置项。

## 附录：参数字典与取值范围

### 区域类型 AreaTypeEnum
- SUBSTATION：厂站
- LINE：线路
- COURTS：台区
- SOFT：柔直
- NETWORK：微网
- MINI_NETWORK：微电网

章节来源
- [balance_config_enum.go:16-33](file://internal/das-dispatch-server/enums/balance_config_enum.go#L16-L33)

### 标识类型 IdentifyTypeEnum
- VOLTAGE_QUALIFIED：电压合格
- LINE_NOT_OVERLOAD：线路不过载
- GREEN_POWER_SUPPLY：100%绿电供应
- NIGHT_GREEN：夜间绿电
- EXCHANGE_POWER：交换功率平滑
- TRANSFORMER_NOT_OVER：配变不重过载
- ENERGY_CONSUMPTION：新能源消纳
- ECONOMIC_OBJECTIVES：经济性目标

章节来源
- [balance_config_enum.go:78-119](file://internal/das-dispatch-server/enums/balance_config_enum.go#L78-L119)

### 分配方式 AllotTypeEnum
- ADJUST_ALLOT：按可调能力分配
- ADJUST_MEAN：按可调能力轮控

章节来源
- [balance_config_enum.go:178-187](file://internal/das-dispatch-server/enums/balance_config_enum.go#L178-L187)

### 优先级 PriorityTypeEnum
- ONE：优先级(1)
- TWO：优先级(2)
- THREE：优先级(3)
- FOUR：优先级(4)

章节来源
- [balance_config_enum.go:240-245](file://internal/das-dispatch-server/enums/balance_config_enum.go#L240-L245)

### 边界条件 ConditionTypeEnum
- GE：大于（>）
- LE：小于（<）
- GEEQ：大于等于（>=）
- LEEQ：小于等于（<=）
- EQ：等于（==）

章节来源
- [balance_config_enum.go:313-347](file://internal/das-dispatch-server/enums/balance_config_enum.go#L313-L347)

### 启用状态 StatusTypeEnum
- RUN：投入
- STOP：退出

章节来源
- [balance_config_enum.go:393-410](file://internal/das-dispatch-server/enums/balance_config_enum.go#L393-L410)

### 调节方向 BalanceDispatchType
- TO_DOWN：下调
- TO_UP：上调

章节来源
- [balance_config_enum.go:789-797](file://internal/das-dispatch-server/enums/balance_config_enum.go#L789-L797)

### 配置字段业务含义与取值范围
- identifier：控制目标标识，决定后续计算与数据来源
- allot：分配方式，影响多设备间的调节策略
- type：区域类型，决定数据来源与名称回填逻辑
- priorityLevel：优先级，数值越小优先级越高（排序逻辑见服务层）
- limitCondition/limitValue/limitUnit：边界条件表达式与单位，用于判定是否越界
- runStatus：是否启用，仅 RUN 状态的配置参与计算
- areaId/areaName：区域标识与名称，由服务端根据外部系统回填
- regionId：区域上下文，来自请求头 region
- times/parameter：展示型字段，用于显示时段与附加参数

章节来源
- [balance_config.go:16-62](file://internal/das-dispatch-server/api/balance_config.go#L16-L62)
- [balance_config_service.go:76-103](file://internal/das-dispatch-server/service/balance_config_service.go#L76-L103)

### 使用示例（基于现有接口的组合）
- 新增配置（批量）
  - 调用 POST /balance/saveConfig，传入多条配置，每条包含 identifier、type、priorityLevel、limitCondition、limitValue、limitUnit、runStatus、areaId 等
  - 如需指定区域上下文，添加请求头 region
- 更新配置（批量）
  - 在请求体中带上已有记录的 id，其余字段按需更新
- 删除配置（组合用法）
  - 当前无直接删除接口，可通过 GET /balance/getConfigByAreaId 获取配置列表后，再次调用 POST /balance/saveConfig 提交不含待删除项的新列表，以实现“差量更新”的效果
- 版本管理（组合用法）
  - 建议在应用层维护版本号（如每次保存时递增），并在请求体中携带 version 字段（可扩展至 BalanceConfig.otherInfo 或自定义字段），以便前端展示与回滚
  - 查询时使用 GET /balance/getConfigByAreaId 获取最新版本配置

章节来源
- [banlance_config.go:76-90](file://internal/das-dispatch-server/controller/banlance_config.go#L76-L90)
- [banlance_config.go:48-65](file://internal/das-dispatch-server/controller/banlance_config.go#L48-L65)