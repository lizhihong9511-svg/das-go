# 采集通道与协议API

<cite>
**本文引用的文件**   
- [acq_channel_controller.go](file://internal/das-config-server/controller/acq/acq_channel_controller.go)
- [acq_protocol_controller.go](file://internal/das-config-server/controller/acq/acq_protocol_controller.go)
- [acq_common_dto.go](file://internal/das-config-server/api/acq/acq_common_dto.go)
- [acq_vo.go](file://internal/das-config-server/api/acq/acq_vo.go)
- [t_acq_cch_gen.go](file://internal/das-config-server/model/das-yfk-acq/tacqcch/t_acq_cch_gen.go)
- [readme.md](file://readme.md)
</cite>

## 目录
1. [简介](#简介)
2. [项目结构](#项目结构)
3. [核心组件](#核心组件)
4. [架构总览](#架构总览)
5. [详细接口说明](#详细接口说明)
6. [依赖关系分析](#依赖关系分析)
7. [性能考虑](#性能考虑)
8. [故障诊断指南](#故障诊断指南)
9. [结论](#结论)
10. [附录：配置示例与集成指南](#附录配置示例与集成指南)

## 简介
本文件面向“采集通道与协议”的HTTP API，覆盖通道的建立、配置与管理，以及协议元数据的管理。重点包括：
- HTTP方法与URL模式
- 请求/响应结构与参数说明
- 支持的通信协议类型与扩展方式（通过协议ID与协议参数）
- 连接池与并发控制建议
- 报文解析规则与异常处理机制
- 性能调优与故障诊断要点
- 配置示例与集成步骤

## 项目结构
本项目采用分层架构：控制器层负责HTTP路由与入参绑定，服务层封装业务逻辑，存储层访问数据库。采集通道与协议相关能力集中在配置中心服务的采集模块中。

```mermaid
graph TB
Client["客户端"] --> Router["Gin路由组<br/>/acq/channel, /acq/protocol"]
Router --> CtrlCh["AcqChannelController"]
Router --> CtrlPr["AcqProtocolController"]
CtrlCh --> SrvCh["AcqChannelService"]
CtrlPr --> SrvPr["AcqProtocolService"]
SrvCh --> DB["采集数据库<br/>tacqcch等模型"]
SrvPr --> DB
```

图表来源
- [acq_channel_controller.go:31-51](file://internal/das-config-server/controller/acq/acq_channel_controller.go#L31-L51)
- [acq_protocol_controller.go:25-36](file://internal/das-config-server/controller/acq/acq_protocol_controller.go#L25-L36)

章节来源
- [acq_channel_controller.go:31-51](file://internal/das-config-server/controller/acq/acq_channel_controller.go#L31-L51)
- [acq_protocol_controller.go:25-36](file://internal/das-config-server/controller/acq/acq_protocol_controller.go#L25-L36)

## 核心组件
- AcqChannelController：提供通道CRUD、分页查询、在线状态统计、Excel导入导出等接口。
- AcqProtocolController：提供协议元数据管理接口（新增、更新、删除、分页、列表、下一个ID）。
- DTO/VO：定义通用分页、查询条件、Excel导入导出参数等数据结构。
- 模型：通道实体包含串口参数、协议ID、协议参数等字段，用于描述通信与规约配置。

章节来源
- [acq_channel_controller.go:31-51](file://internal/das-config-server/controller/acq/acq_channel_controller.go#L31-L51)
- [acq_protocol_controller.go:25-36](file://internal/das-config-server/controller/acq/acq_protocol_controller.go#L25-L36)
- [acq_common_dto.go:108-134](file://internal/das-config-server/api/acq/acq_common_dto.go#L108-L134)
- [t_acq_cch_gen.go:56-63](file://internal/das-config-server/model/das-yfk-acq/tacqcch/t_acq_cch_gen.go#L56-L63)

## 架构总览
采集通道与协议API的请求链路如下：客户端发起HTTP请求→Gin路由分发→控制器校验并绑定参数→调用服务层→访问数据库→返回统一响应体。

```mermaid
sequenceDiagram
participant C as "客户端"
participant R as "Gin路由"
participant CH as "AcqChannelController"
participant PR as "AcqProtocolController"
participant SVC as "服务层"
participant DB as "数据库"
C->>R : "POST /acq/channel/add"
R->>CH : "Add()"
CH->>SVC : "Add(context, channel)"
SVC->>DB : "写入通道记录"
DB-->>SVC : "成功/失败"
SVC-->>CH : "结果"
CH-->>C : "统一响应体"
C->>R : "GET /acq/protocol/page"
R->>PR : "Page()"
PR->>SVC : "Page(pageDTO)"
SVC->>DB : "分页查询协议"
DB-->>SVC : "分页结果"
SVC-->>PR : "结果"
PR-->>C : "统一响应体"
```

图表来源
- [acq_channel_controller.go:62-74](file://internal/das-config-server/controller/acq/acq_channel_controller.go#L62-L74)
- [acq_protocol_controller.go:198-216](file://internal/das-config-server/controller/acq/acq_protocol_controller.go#L198-L216)

## 详细接口说明

### 通道管理接口（/acq/channel）
- 添加通道
  - 方法：POST
  - URL：/acq/channel/add
  - 请求体：通道对象（参考通道模型字段）
  - 响应：统一响应体
  - 说明：用于新建一条通道配置，包含节点、IP/端口、协议ID与协议参数等。

- 更新通道
  - 方法：PATCH
  - URL：/acq/channel/update
  - 请求体：通道对象（含需更新的字段）
  - 响应：统一响应体

- 删除通道
  - 方法：DELETE
  - URL：/acq/channel/delete
  - 查询参数：id（字符串）
  - 响应：统一响应体

- 批量删除通道
  - 方法：POST
  - URL：/acq/channel/batchDelete
  - 请求体：ID列表对象
  - 响应：统一响应体

- 获取通道视图列表
  - 方法：GET
  - URL：/acq/channel/listChannelView
  - 响应：统一响应体（通道视图集合）

- 获取通道数量
  - 方法：GET
  - URL：/acq/channel/count
  - 响应：统一响应体（计数）

- 分页查询通道
  - 方法：GET
  - URL：/acq/channel/page
  - 查询参数：page、rows、nodeMrid、ip、port、useFlag、keyword
  - 响应：统一响应体（分页对象）

- Excel导入通道
  - 方法：POST
  - URL：/acq/channel/excelImport
  - 表单字段：file（Excel文件）
  - 说明：支持批量导入通道，包含唯一编号、名称、类型、节点、本地/远端IP与端口、串口参数、协议ID、协议参数、启用标志、隔离标志等列。

- Excel导出通道
  - 方法：POST
  - URL：/acq/channel/excelExport
  - 请求体：文件名、文件类型、RTU标识列表
  - 响应：统一响应体（导出成功标记）

- 根据数据库条件查询通道列表
  - 方法：POST
  - URL：/acq/channel/listByDb
  - 请求体：AcqDTO（分页、远程IP/端口、状态、时间范围、节点、连接次数、名称关键字等）
  - 响应：统一响应体（分页对象）

- 获取通道状态数量
  - 方法：GET
  - URL：/acq/channel/getCchStatusCount
  - 响应：统一响应体（在线/离线数量）

- 获取通道点数统计
  - 方法：GET
  - URL：/acq/channel/pointCount
  - 响应：统一响应体（点数统计）

- 导出通道在线数据（Excel）
  - 方法：GET
  - URL：/acq/channel/excelExportCCH
  - 查询参数：fileName、fileType、status
  - 响应：统一响应体（导出成功标记）

章节来源
- [acq_channel_controller.go:31-51](file://internal/das-config-server/controller/acq/acq_channel_controller.go#L31-L51)
- [acq_channel_controller.go:62-74](file://internal/das-config-server/controller/acq/acq_channel_controller.go#L62-L74)
- [acq_channel_controller.go:85-97](file://internal/das-config-server/controller/acq/acq_channel_controller.go#L85-L97)
- [acq_channel_controller.go:108-116](file://internal/das-config-server/controller/acq/acq_channel_controller.go#L108-L116)
- [acq_channel_controller.go:127-139](file://internal/das-config-server/controller/acq/acq_channel_controller.go#L127-L139)
- [acq_channel_controller.go:149-156](file://internal/das-config-server/controller/acq/acq_channel_controller.go#L149-L156)
- [acq_channel_controller.go:166-173](file://internal/das-config-server/controller/acq/acq_channel_controller.go#L166-L173)
- [acq_channel_controller.go:185-207](file://internal/das-config-server/controller/acq/acq_channel_controller.go#L185-L207)
- [acq_channel_controller.go:218-269](file://internal/das-config-server/controller/acq/acq_channel_controller.go#L218-L269)
- [acq_channel_controller.go:280-332](file://internal/das-config-server/controller/acq/acq_channel_controller.go#L280-L332)
- [acq_channel_controller.go:343-368](file://internal/das-config-server/controller/acq/acq_channel_controller.go#L343-L368)
- [acq_channel_controller.go:378-385](file://internal/das-config-server/controller/acq/acq_channel_controller.go#L378-L385)
- [acq_channel_controller.go:396-403](file://internal/das-config-server/controller/acq/acq_channel_controller.go#L396-L403)
- [acq_channel_controller.go:405-460](file://internal/das-config-server/controller/acq/acq_channel_controller.go#L405-L460)

### 协议管理接口（/acq/protocol）
- 获取下一个协议ID
  - 方法：GET
  - URL：/acq/protocol/nextId
  - 响应：统一响应体（下一个可用ID）

- 添加协议
  - 方法：POST
  - URL：/acq/protocol/add
  - 请求体：协议对象
  - 响应：统一响应体

- 更新协议
  - 方法：PATCH
  - URL：/acq/protocol/update
  - 请求体：协议对象（含需更新的字段）
  - 响应：统一响应体

- 删除协议
  - 方法：DELETE
  - URL：/acq/protocol/delete
  - 查询参数：id（字符串）
  - 响应：统一响应体

- 批量删除协议
  - 方法：POST
  - URL：/acq/protocol/batchDelete
  - 请求体：ID列表对象
  - 响应：统一响应体

- 按ID查询协议
  - 方法：GET
  - URL：/acq/protocol/queryById
  - 查询参数：id（字符串）
  - 响应：统一响应体

- 查询协议列表
  - 方法：GET
  - URL：/acq/protocol/list
  - 响应：统一响应体（协议集合）

- 分页查询协议
  - 方法：GET
  - URL：/acq/protocol/page
  - 查询参数：page、rows、nodeMrid、ip、port、useFlag、keyword
  - 响应：统一响应体（分页对象）

章节来源
- [acq_protocol_controller.go:25-36](file://internal/das-config-server/controller/acq/acq_protocol_controller.go#L25-L36)
- [acq_protocol_controller.go:46-53](file://internal/das-config-server/controller/acq/acq_protocol_controller.go#L46-L53)
- [acq_protocol_controller.go:64-76](file://internal/das-config-server/controller/acq/acq_protocol_controller.go#L64-L76)
- [acq_protocol_controller.go:87-99](file://internal/das-config-server/controller/acq/acq_protocol_controller.go#L87-L99)
- [acq_protocol_controller.go:110-123](file://internal/das-config-server/controller/acq/acq_protocol_controller.go#L110-L123)
- [acq_protocol_controller.go:134-146](file://internal/das-config-server/controller/acq/acq_protocol_controller.go#L134-L146)
- [acq_protocol_controller.go:157-170](file://internal/das-config-server/controller/acq/acq_protocol_controller.go#L157-L170)
- [acq_protocol_controller.go:180-187](file://internal/das-config-server/controller/acq/acq_protocol_controller.go#L180-L187)
- [acq_protocol_controller.go:198-216](file://internal/das-config-server/controller/acq/acq_protocol_controller.go#L198-L216)

### 请求/响应结构与关键参数
- 统一响应体：所有接口均返回统一响应格式（由框架封装），错误时携带错误码与消息。
- 分页对象：包含总数、当前页、每页条数、总页数与记录集合。
- 通道查询条件（AcqDTO）：支持分页、远程IP/端口、状态、最近上线/离线时间范围、节点、连接次数、名称关键字等。
- 通道分页查询（AcqCchPageDTO）：支持分页、节点、IP、端口、使用标志、关键字。
- Excel导入/导出：支持指定文件名与文件类型；导入模板包含通道基本属性、网络参数、串口参数、协议ID与协议参数等。

章节来源
- [acq_common_dto.go:108-134](file://internal/das-config-server/api/acq/acq_common_dto.go#L108-L134)
- [acq_vo.go:28-31](file://internal/das-config-server/api/acq/acq_vo.go#L28-L31)
- [acq_vo.go:48-51](file://internal/das-config-server/api/acq/acq_vo.go#L48-L51)
- [t_acq_cch_gen.go:56-63](file://internal/das-config-server/model/das-yfk-acq/tacqcch/t_acq_cch_gen.go#L56-L63)

### 支持的通信协议与扩展开发
- 协议选择：通过通道对象的“协议ID”字段关联具体协议实现。
- 通信参数：
  - 串口参数：用于串行通信场景（如RS485/232）。
  - 协议参数：以JSON或结构化文本形式保存，供对应协议解析器读取。
- 扩展新协议：
  - 在协议表中新增协议元数据（名称、版本、参数Schema等）。
  - 在通道配置中设置该协议ID，并在协议参数中填写对应参数。
  - 在运行时根据协议ID加载对应的解析器与连接策略。
- 常见协议类型（示例）：IEC104、Modbus、DNP3等（具体实现由协议解析器决定）。

章节来源
- [t_acq_cch_gen.go:56-63](file://internal/das-config-server/model/das-yfk-acq/tacqcch/t_acq_cch_gen.go#L56-L63)
- [acq_vo.go:28-31](file://internal/das-config-server/api/acq/acq_vo.go#L28-L31)
- [acq_vo.go:48-51](file://internal/das-config-server/api/acq/acq_vo.go#L48-L51)

### 报文解析规则与异常处理
- 报文解析：由协议解析器依据“协议参数”进行解码与校验，不同协议具有各自的帧头、长度、校验位、时序要求等。
- 异常处理：
  - 网络异常：超时、连接失败、端口不可达等。
  - 协议异常：帧格式错误、校验失败、序列号不匹配等。
  - 业务异常：参数缺失、权限不足、资源冲突等。
- 统一错误响应：控制器捕获异常后通过统一响应体返回错误码与消息，便于前端展示与日志追踪。

章节来源
- [acq_channel_controller.go:62-74](file://internal/das-config-server/controller/acq/acq_channel_controller.go#L62-L74)
- [acq_protocol_controller.go:64-76](file://internal/das-config-server/controller/acq/acq_protocol_controller.go#L64-L76)

## 依赖关系分析
- 控制器与服务层解耦：控制器仅负责HTTP交互与参数绑定，业务逻辑下沉至服务层。
- 数据存储：通道与协议数据持久化到采集数据库，模型字段包含串口参数与协议参数。
- 外部依赖：HTTP客户端封装与统一响应体由公共包提供。

```mermaid
classDiagram
class AcqChannelController {
+Add(ctx)
+Update(ctx)
+Delete(ctx)
+BatchDelete(ctx)
+ListChannelView(ctx)
+Count(ctx)
+Page(ctx)
+ExcelImport(ctx)
+ExcelExport(ctx)
+ListByDb(ctx)
+GetCchStatusCount(ctx)
+PointCount(ctx)
+ExcelExportCCH(ctx)
}
class AcqProtocolController {
+NextId(ctx)
+Add(ctx)
+Update(ctx)
+Delete(ctx)
+BatchDelete(ctx)
+QueryById(ctx)
+List(ctx)
+Page(ctx)
}
class TacqCch {
+ComParam : string
+ProtocolParam : string
+ProtocolId : int32
+RemoteIp : string
+RemotePort : int
+LocalIp : string
+LocalPort : int
}
AcqChannelController --> TacqCch : "读写通道配置"
AcqProtocolController --> TacqCch : "关联协议元数据"
```

图表来源
- [acq_channel_controller.go:31-51](file://internal/das-config-server/controller/acq/acq_channel_controller.go#L31-L51)
- [acq_protocol_controller.go:25-36](file://internal/das-config-server/controller/acq/acq_protocol_controller.go#L25-L36)
- [t_acq_cch_gen.go:56-63](file://internal/das-config-server/model/das-yfk-acq/tacqcch/t_acq_cch_gen.go#L56-L63)

章节来源
- [acq_channel_controller.go:31-51](file://internal/das-config-server/controller/acq/acq_channel_controller.go#L31-L51)
- [acq_protocol_controller.go:25-36](file://internal/das-config-server/controller/acq/acq_protocol_controller.go#L25-L36)
- [t_acq_cch_gen.go:56-63](file://internal/das-config-server/model/das-yfk-acq/tacqcch/t_acq_cch_gen.go#L56-L63)

## 性能考虑
- 连接池与并发控制：
  - 建议为每个协议类型维护独立的连接池，避免跨协议共享导致的锁竞争。
  - 合理设置最大空闲连接数、单主机最大空闲连接、连接存活时间等参数。
- 分页与过滤：
  - 优先在服务层或数据库层完成分页与过滤，减少内存占用与网络传输。
- 批量操作：
  - 批量导入/导出使用流式处理，避免一次性加载大量数据到内存。
- 监控与指标：
  - 记录连接建立耗时、重连次数、报文解析时长、错误率等指标，辅助容量规划与问题定位。

章节来源
- [readme.md:15-29](file://readme.md#L15-L29)

## 故障诊断指南
- 常见问题定位：
  - 通道无法建立：检查IP/端口可达性、防火墙策略、串口参数是否正确。
  - 协议解析失败：核对协议ID与协议参数是否匹配目标设备。
  - 频繁重连：关注网络抖动、对端设备重启、认证失败等。
- 日志与追踪：
  - 开启详细日志，记录握手过程、报文收发、异常堆栈。
  - 结合统一响应体的错误码与消息快速定位问题。
- 恢复策略：
  - 自动重试与退避策略，避免雪崩。
  - 熔断与降级，保护系统稳定性。

章节来源
- [acq_channel_controller.go:62-74](file://internal/das-config-server/controller/acq/acq_channel_controller.go#L62-L74)
- [acq_protocol_controller.go:64-76](file://internal/das-config-server/controller/acq/acq_protocol_controller.go#L64-L76)

## 结论
采集通道与协议API提供了完整的通道与协议管理能力，支持灵活的协议扩展与参数配置。通过统一的响应体与完善的分页、导入导出能力，便于系统集成与运维管理。在生产环境中，应重点关注连接池配置、性能监控与异常恢复策略。

## 附录：配置示例与集成指南
- 环境变量与服务地址：
  - 支持通过环境变量注入服务地址与敏感配置项。
  - 服务间HTTP调用基于统一客户端封装，具备连接池与超时控制。
- 配置示例（节选）：
  - 客户端基础路径：client.das-graph-server.http.base-path
  - NATS配置：nats.url、username、password、server-name、queue-group
- 集成步骤：
  - 启动服务并初始化NATS消费者。
  - 注册所需主题与处理器。
  - 发布/订阅消息，确保幂等性与错误处理。

章节来源
- [readme.md:31-54](file://readme.md#L31-L54)
- [readme.md:254-387](file://readme.md#L254-L387)