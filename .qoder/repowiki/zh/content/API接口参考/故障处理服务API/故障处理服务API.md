# 故障处理服务API

<cite>
**本文引用的文件**
- [router.go](file://internal/das-fault-server/router.go)
- [swagger.json](file://api-doc/swagger/das-fault-server/swagger.json)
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

## 简介
本文件为 DAS-Go 故障处理服务的对外 HTTP API 文档，覆盖故障检测、自动恢复、保护动作分析、故障记录管理等核心能力。重点包括：
- 故障区域颜色管理
- 故障线路配置（馈线自动化）
- 故障过程记录与可视化监视
- 故障模拟与仿真
- 遥控命令下发与执行控制
- 自愈记录查询与管理
- 错误处理、状态管理与链路追踪等横切关注点

所有接口均以 JSON 作为请求/响应格式，统一返回体见“通用响应”章节。

## 项目结构
DAS-Go 的故障处理服务通过 Gin 框架提供 HTTP 接口，路由注册在初始化阶段完成，并挂载 Swagger 文档。关键入口如下：
- 路由与中间件初始化：包含链路追踪、Token 注入、未匹配路由处理、Swagger 文档访问路径
- 控制器分组：按功能域安装各自的路由组（如故障处理、馈线自动化、故障区域着色、故障自愈记录等）

```mermaid
graph TB
A["HTTP 客户端"] --> B["Gin 引擎<br/>中间件链"]
B --> C["全局路由注册<br/>installController()"]
C --> D["故障处理路由<br/>InstallFaultProcessRecordRouter"]
C --> E["故障模拟路由<br/>InstallFaultSimulationRouter"]
C --> F["故障线路配置路由<br/>InstallFaultLineCfgRouter"]
C --> G["馈线自动化路由<br/>InstallFeederAutomationRouter"]
C --> H["故障自愈记录路由<br/>InstallFaultRecoveryRecordRouter"]
C --> I["故障区域着色路由<br/>InstallFaultAreaColorRouter"]
C --> J["故障主路由<br/>InstallFaultRouter"]
B --> K["Swagger 文档<br/>/swagger/*any"]
```

图表来源
- [router.go:22-34](file://internal/das-fault-server/router.go#L22-L34)
- [router.go:46-52](file://internal/das-fault-server/router.go#L46-L52)

章节来源
- [router.go:22-52](file://internal/das-fault-server/router.go#L22-L52)

## 核心组件
- 路由与中间件
  - 链路追踪中间件：集成 SkyWalking，用于全链路观测
  - 请求包装中间件：为每个 HTTP 请求创建 Span
  - TokenId 设置：为后续审计与追踪提供上下文
  - 未匹配路由处理：统一返回“页面不存在”的错误响应
- 控制器分组
  - 故障处理：隔离、转供、方案确认与执行、监控等
  - 故障模拟：生成/更新仿真总览记录、基于拓扑与设备发起仿真
  - 故障线路配置：CRUD、分页、树形结构、按线路或名称检索
  - 馈线自动化：故障模拟入口
  - 故障自愈记录：分页查询、执行中列表
  - 故障区域着色：根据故障ID与着色类型获取着色结果
  - 故障主路由：其他故障相关能力（详见各控制器）

章节来源
- [router.go:22-52](file://internal/das-fault-server/router.go#L22-L52)

## 架构总览
从外部视角看，故障处理服务暴露一组 RESTful 接口，内部由多个控制器负责不同业务域。所有请求经中间件链处理后进入对应控制器，再调用服务层完成业务逻辑。

```mermaid
sequenceDiagram
participant Client as "客户端"
participant Gin as "Gin 引擎"
participant MW as "中间件(链路追踪/Token)"
participant Ctrl as "控制器"
participant Svc as "服务层"
participant DB as "存储/外部系统"
Client->>Gin : HTTP 请求
Gin->>MW : 进入中间件链
MW-->>Gin : 注入追踪/Token
Gin->>Ctrl : 路由分发
Ctrl->>Svc : 执行业务逻辑
Svc->>DB : 读写数据/调用外部
DB-->>Svc : 返回结果
Svc-->>Ctrl : 业务结果
Ctrl-->>Client : 统一响应体
```

[此图为概念性流程示意，不直接映射具体源码文件]

## 详细接口说明

### 通用约定
- 内容类型：application/json
- 成功响应：HTTP 200 + 统一响应体
- 失败响应：HTTP 200 + 统一响应体（业务码非成功），或 404（未匹配路由）
- 统一响应体定义见“通用响应”小节

#### 通用响应
- response.DasResponse
  - statusCode: integer，业务错误码
  - message: string，对外展示信息
  - success: boolean，是否成功
  - data: any，业务数据
- core.Response
  - code: integer，业务错误码
  - msg: string，对外展示信息
  - data: any，业务数据
  - meta: v1.ListMeta，分页元信息（hasNext, pageState, total）
- v1.ListMeta
  - hasNext: boolean，是否有下一页
  - pageState: string，Cassandra 专用游标
  - total: integer，总数

章节来源
- [swagger.json:2492-2510](file://api-doc/swagger/das-fault-server/swagger.json#L2492-L2510)
- [swagger.json:1994-2016](file://api-doc/swagger/das-fault-server/swagger.json#L1994-L2016)
- [swagger.json:2551-2566](file://api-doc/swagger/das-fault-server/swagger.json#L2551-L2566)

---

### 故障区域颜色管理
- 获取区域着色
  - 方法：GET
  - URL：/faultAreaColor/getAreaColor
  - 参数：
    - faultId: string，必填，故障ID
    - type: string，必填，着色类型枚举值
      - 1：故障区间
      - 2：故障上游
      - 3：故障下游
      - 4：转供路径
  - 响应：response.DasResponse

章节来源
- [swagger.json:41-78](file://api-doc/swagger/das-fault-server/swagger.json#L41-L78)

---

### 故障线路配置（馈线自动化）
- 删除配置（逻辑删除）
  - 方法：GET
  - URL：/faultLineCfg/delLineCfg
  - 参数：configId: string，必填
  - 响应：core.Response，data: boolean
- 根据馈线ID获取关联配置
  - 方法：POST
  - URL：/faultLineCfg/getByFeedId
  - 请求体：string[]，馈线ID列表
  - 响应：core.Response，data: string[]
- 根据配置ID获取详情
  - 方法：GET
  - URL：/faultLineCfg/getById
  - 参数：configId: string，必填
  - 响应：core.Response，data: FaultConfigVO
- 根据线路ID或名称获取配置
  - 方法：POST
  - URL：/faultLineCfg/getByLineId
  - 请求体：FaultConfigParamDTO
    - lineId: string
    - lineName: string
  - 响应：core.Response，data: FaultConfigVO
- 获取变电站-线路树形结构
  - 方法：GET
  - URL：/faultLineCfg/getLineTree
  - 响应：core.Response，data: DataTreeNode[]
- 分页查询配置列表
  - 方法：POST
  - URL：/faultLineCfg/queryPage
  - 请求体：FaultConfigPageDTO
    - stationId: string
    - feederId: string
    - executeMethodEnum: ExecuteMethodEnum
    - startConditionEnum: StartConditionEnum
    - pageIndex: integer
    - pageSize: integer
  - 响应：core.Response，data: PageResult<FaultConfigVO>
- 保存配置
  - 方法：POST
  - URL：/faultLineCfg/saveLineCfg
  - 请求体：FaultConfigDTO
    - id: string
    - substationId: string
    - substationName: string
    - lineId: string
    - lineName: string
    - faStage: FaultStageEnum
    - faultFeedConfigDTO: FaultFeedConfigDTO
    - faStartDTO: FaStartDTO
    - faPositionDTO: FaPositionDTO
    - faIsolateDTO: FaIsolateDTO
    - faUpRecoveryDTO: FaUpRecoveryDTO
    - faDownRecoveryDTO: FaDownRecoveryDTO
    - autoProcessDTO: AutoProcessDTO
    - lineDTOs: FaultLineDTO[]
  - 响应：core.Response，data: boolean
- 修改配置
  - 方法：POST
  - URL：/faultLineCfg/updateLineCfg
  - 请求体：FaultConfigDTO（同上）
  - 响应：core.Response，data: boolean

章节来源
- [swagger.json:80-122](file://api-doc/swagger/das-fault-server/swagger.json#L80-L122)
- [swagger.json:124-174](file://api-doc/swagger/das-fault-server/swagger.json#L124-L174)
- [swagger.json:176-218](file://api-doc/swagger/das-fault-server/swagger.json#L176-L218)
- [swagger.json:220-264](file://api-doc/swagger/das-fault-server/swagger.json#L220-L264)
- [swagger.json:266-302](file://api-doc/swagger/das-fault-server/swagger.json#L266-L302)
- [swagger.json:304-348](file://api-doc/swagger/das-fault-server/swagger.json#L304-L348)
- [swagger.json:350-394](file://api-doc/swagger/das-fault-server/swagger.json#L350-L394)
- [swagger.json:396-441](file://api-doc/swagger/das-fault-server/swagger.json#L396-L441)
- [swagger.json:1245-1281](file://api-doc/swagger/das-fault-server/swagger.json#L1245-L1281)
- [swagger.json:1283-1304](file://api-doc/swagger/das-fault-server/swagger.json#L1283-L1304)
- [swagger.json:1306-1316](file://api-doc/swagger/das-fault-server/swagger.json#L1306-L1316)
- [swagger.json:1317-1359](file://api-doc/swagger/das-fault-server/swagger.json#L1317-L1359)
- [swagger.json:1361-1384](file://api-doc/swagger/das-fault-server/swagger.json#L1361-L1384)
- [swagger.json:1386-1402](file://api-doc/swagger/das-fault-server/swagger.json#L1386-L1402)
- [swagger.json:2511-2529](file://api-doc/swagger/das-fault-server/swagger.json#L2511-L2529)

---

### 故障过程记录与可视化监视
- 下发遥控命令
  - 方法：POST
  - URL：/fault/faultYKCmd
  - 请求体：{ faultId, faultStepType }
  - 响应：response.DasResponse
- 确认负荷转供方案
  - 方法：POST
  - URL：/faultProcessRecord/confirmScheme
  - 请求体：LoadTransferAnalysisDTO[]
  - 响应：response.DasResponse
- 顺序执行操作票方案
  - 方法：POST
  - URL：/faultProcessRecord/executeScheme
  - 请求体：{ faultId, executeMethod }
  - 响应：response.DasResponse
- 单步执行操作票方案
  - 方法：POST
  - URL：/faultProcessRecord/executeSchemeOne
  - 请求体：Operation
  - 响应：response.DasResponse
- 隔离故障
  - 方法：POST
  - URL：/faultProcessRecord/faultIsolation
  - 请求体：{ faultId }
  - 响应：response.DasResponse
- 恢复故障前状态
  - 方法：POST
  - URL：/faultProcessRecord/faultRecovery
  - 请求体：{ faultId }
  - 响应：response.DasResponse
- 解除故障区间
  - 方法：POST
  - URL：/faultProcessRecord/releaseFaultInterval
  - 请求体：{ faultId }
  - 响应：response.DasResponse
- 计算负荷转供
  - 方法：POST
  - URL：/faultProcessRecord/loadTransfer
  - 请求体：{ faultId }
  - 响应：response.DasResponse
- 分析负荷转供方案
  - 方法：POST
  - URL：/faultProcessRecord/loadTransferAnalysis
  - 请求体：{ faultId }
  - 响应：response.DasResponse，data: LoadTransferAnalysisDTO[]
- 监视自愈记录
  - 方法：GET
  - URL：/faultProcessRecord/monitor
  - 参数：faultId: string，必填
  - 响应：response.DasResponse
- 查询故障可视化监视信息
  - 方法：POST
  - URL：/faultProcessRecord/queryFaultStageRecord
  - 请求体：{ faultId }
  - 响应：response.DasResponse，data: FaultMonitorRespDTO
- 获取操作票序列
  - 方法：POST
  - URL：/faultProcessRecord/getOperationTicketSequence
  - 请求体：{ faultId }
  - 响应：response.DasResponse，data: Operation[]

章节来源
- [swagger.json:7-39](file://api-doc/swagger/das-fault-server/swagger.json#L7-L39)
- [swagger.json:442-477](file://api-doc/swagger/das-fault-server/swagger.json#L442-L477)
- [swagger.json:479-511](file://api-doc/swagger/das-fault-server/swagger.json#L479-L511)
- [swagger.json:513-545](file://api-doc/swagger/das-fault-server/swagger.json#L513-L545)
- [swagger.json:547-579](file://api-doc/swagger/das-fault-server/swagger.json#L547-L579)
- [swagger.json:581-613](file://api-doc/swagger/das-fault-server/swagger.json#L581-L613)
- [swagger.json:825-857](file://api-doc/swagger/das-fault-server/swagger.json#L825-L857)
- [swagger.json:664-696](file://api-doc/swagger/das-fault-server/swagger.json#L664-L696)
- [swagger.json:698-745](file://api-doc/swagger/das-fault-server/swagger.json#L698-L745)
- [swagger.json:747-777](file://api-doc/swagger/das-fault-server/swagger.json#L747-L777)
- [swagger.json:779-823](file://api-doc/swagger/das-fault-server/swagger.json#L779-L823)
- [swagger.json:615-662](file://api-doc/swagger/das-fault-server/swagger.json#L615-L662)
- [swagger.json:1718-1789](file://api-doc/swagger/das-fault-server/swagger.json#L1718-L1789)
- [swagger.json:1439-1511](file://api-doc/swagger/das-fault-server/swagger.json#L1439-L1511)
- [swagger.json:1791-1866](file://api-doc/swagger/das-fault-server/swagger.json#L1791-L1866)

---

### 故障自愈记录
- 查询当前区域下执行中的自愈记录列表
  - 方法：GET
  - URL：/faultRecoveryRecord/queryExecutingRecoveryRecordList
  - 响应：core.Response，data: FaultRecoveryRecordDTO[]
- 分页查询故障自愈记录列表
  - 方法：POST
  - URL：/faultRecoveryRecord/queryFaultRecoveryRecordPage
  - 请求体：FaultRecoveryRecordPageReqDTO
    - beginTime: string
    - endTime: string
    - executeMethod: ExecuteMethodEnum
    - faultDevice: string
    - faultRecoveryTypeEnum: FaultRecoveryTypeEnum
    - faultTypeEnum: FaultTypeEnum
    - feederId: string
    - feederName: string
    - graphId: integer
    - operateResult: OperateResultEnum
    - pageIndex: integer
    - pageSize: integer
    - stationId: string
    - stationName: string
  - 响应：core.Response，data: PageResult<FaultRecoveryRecordDTO>

章节来源
- [swagger.json:859-895](file://api-doc/swagger/das-fault-server/swagger.json#L859-L895)
- [swagger.json:897-941](file://api-doc/swagger/das-fault-server/swagger.json#L897-L941)
- [swagger.json:1513-1596](file://api-doc/swagger/das-fault-server/swagger.json#L1513-L1596)
- [swagger.json:1598-1673](file://api-doc/swagger/das-fault-server/swagger.json#L1598-L1673)
- [swagger.json:2531-2549](file://api-doc/swagger/das-fault-server/swagger.json#L2531-L2549)

---

### 故障模拟
- 生成自愈总览记录
  - 方法：POST
  - URL：/faultSimulation/saveFaultSimulationScheme
  - 请求体：GraphInfoVO
    - createUserId: string
    - createUserName: string
    - feederId: string
    - graphId: string
    - graphName: string
    - regionId: string
  - 响应：response.DasResponse
- 更新自愈总览记录
  - 方法：POST
  - URL：/faultSimulation/updateFaultSimulationScheme
  - 请求体：OperationInfoVO
    - chargeUserId: string
    - chargeUserName: string
    - checkStage: integer
    - checkTypeEnum: CheckTypeEnum
    - checkUserId: string
    - checkUserName: string
    - faultId: string
    - graphId: string
  - 响应：response.DasResponse
- 故障模拟（基于拓扑图ID和设备ID）
  - 方法：GET
  - URL：/feeder/faultSimulation
  - 参数：
    - graphId: string，必填
    - deviceId: string，必填
  - 响应：core.Response，data: SimulationRespDTO

章节来源
- [swagger.json:943-975](file://api-doc/swagger/das-fault-server/swagger.json#L943-L975)
- [swagger.json:977-1009](file://api-doc/swagger/das-fault-server/swagger.json#L977-L1009)
- [swagger.json:1011-1061](file://api-doc/swagger/das-fault-server/swagger.json#L1011-L1061)
- [swagger.json:1675-1702](file://api-doc/swagger/das-fault-server/swagger.json#L1675-L1702)
- [swagger.json:1868-1907](file://api-doc/swagger/das-fault-server/swagger.json#L1868-L1907)
- [swagger.json:1909-1957](file://api-doc/swagger/das-fault-server/swagger.json#L1909-L1957)

---

### 枚举与数据结构参考
- ExecuteMethodEnum：自动模式、交互模式
- FaultStageEnum：不启动FA、启动FA、自动定位、自动隔离、上游/下游/上下游隔离恢复
- FaultTypeEnum：断路、短路、过载、接地、漏电、过流、跳闸、瞬时、模拟、未知、疑似
- FeedStageEnum：电压时间型、电流型、差动型、本地智能分布式、混合型
- IntervalTypeEnum：电源侧、负荷侧
- IsolateFailStrategy：转交互模式、扩大隔离范围
- LoadRejectStrategy：最小甩负荷值、按重要用户等级保留
- OperateAreaEnum：识别故障区域、故障区间/上游/下游隔离、故障上游/下游恢复、故障前状态恢复、独立供电
- OperateContentEnum：分闸、合闸、闭锁、过流动作
- OperateResultEnum：未执行、执行中、已执行、执行失败
- ProcessTypeEnum：故障概述、故障隔离、负荷转供、故障恢复、独立供电、处理结束
- StartConditionEnum：跳闸+保护、跳闸+合+跳闸、跳闸、跳闸+事故总
- TransferDeviceOpt：全部、自动化
- TransferFailStrategy：转为交互模式、选择其他路径转供
- TransferLoadType：实时负荷、预测负荷
- TransferStrategy：按优先级转供、均衡转供

章节来源
- [swagger.json:2037-2054](file://api-doc/swagger/das-fault-server/swagger.json#L2037-L2054)
- [swagger.json:2075-2112](file://api-doc/swagger/das-fault-server/swagger.json#L2075-L2112)
- [swagger.json:2114-2167](file://api-doc/swagger/das-fault-server/swagger.json#L2114-L2167)
- [swagger.json:2169-2198](file://api-doc/swagger/das-fault-server/swagger.json#L2169-L2198)
- [swagger.json:2200-2217](file://api-doc/swagger/das-fault-server/swagger.json#L2200-L2217)
- [swagger.json:2219-2236](file://api-doc/swagger/das-fault-server/swagger.json#L2219-L2236)
- [swagger.json:2238-2255](file://api-doc/swagger/das-fault-server/swagger.json#L2238-L2255)
- [swagger.json:2257-2298](file://api-doc/swagger/das-fault-server/swagger.json#L2257-L2298)
- [swagger.json:2300-2325](file://api-doc/swagger/das-fault-server/swagger.json#L2300-L2325)
- [swagger.json:2327-2352](file://api-doc/swagger/das-fault-server/swagger.json#L2327-L2352)
- [swagger.json:2354-2387](file://api-doc/swagger/das-fault-server/swagger.json#L2354-L2387)
- [swagger.json:2389-2414](file://api-doc/swagger/das-fault-server/swagger.json#L2389-L2414)
- [swagger.json:2416-2433](file://api-doc/swagger/das-fault-server/swagger.json#L2416-L2433)
- [swagger.json:2435-2452](file://api-doc/swagger/das-fault-server/swagger.json#L2435-L2452)
- [swagger.json:2454-2471](file://api-doc/swagger/das-fault-server/swagger.json#L2454-L2471)
- [swagger.json:2473-2490](file://api-doc/swagger/das-fault-server/swagger.json#L2473-L2490)

## 依赖分析
- 外部依赖
  - SkyWalking go2sky：链路追踪
  - gin-swagger：在线文档
- 内部依赖
  - 控制器分组：按功能域分别安装路由
  - 中间件：WrapSpanForHttp、SetTokenId
  - 未匹配路由：统一错误响应

```mermaid
graph LR
R["router.go<br/>initRouter/installMiddleware/installController"] --> M1["SkyWalking 中间件"]
R --> M2["WrapSpanForHttp"]
R --> M3["SetTokenId"]
R --> C1["InstallFaultProcessRecordRouter"]
R --> C2["InstallFaultSimulationRouter"]
R --> C3["InstallFaultLineCfgRouter"]
R --> C4["InstallFeederAutomationRouter"]
R --> C5["InstallFaultRecoveryRecordRouter"]
R --> C6["InstallFaultAreaColorRouter"]
R --> C7["InstallFaultRouter"]
R --> SW["/swagger/*any"]
```

图表来源
- [router.go:22-52](file://internal/das-fault-server/router.go#L22-L52)

章节来源
- [router.go:22-52](file://internal/das-fault-server/router.go#L22-L52)

## 性能考虑
- 链路追踪开销：建议在生产环境合理采样，避免对高吞吐接口造成额外延迟
- 分页查询：使用合理的 pageSize，避免一次性拉取过多数据
- 并发执行：对于批量操作（如批量下发遥控命令），建议在服务端进行限流与重试控制
- 缓存策略：对热点配置（如线路树、配置项）可引入缓存层降低数据库压力

[本节为通用指导，不直接分析具体文件]

## 故障排查指南
- 未匹配路由
  - 现象：访问任意未注册路径返回“页面不存在”
  - 原因：NoRoute 处理器统一返回错误
  - 处理：检查请求路径是否正确，确认路由是否已注册
- 链路追踪
  - 现象：请求无 TraceId 或链路不完整
  - 原因：中间件未生效或 SkyWalking 探针异常
  - 处理：检查中间件链顺序与服务端探针状态
- 统一响应体
  - 现象：前端无法解析响应
  - 原因：后端返回了不同的响应结构
  - 处理：对照“通用响应”定义，确保字段一致

章节来源
- [router.go:46-52](file://internal/das-fault-server/router.go#L46-L52)

## 结论
本 API 文档覆盖了 DAS-Go 故障处理服务的关键能力，包括故障区域着色、线路配置、过程记录与可视化、仿真模拟、自愈记录查询以及遥控命令下发等。通过统一的响应体与清晰的枚举定义，便于前后端协作与系统集成。建议结合链路追踪与分页优化，提升整体稳定性与性能。