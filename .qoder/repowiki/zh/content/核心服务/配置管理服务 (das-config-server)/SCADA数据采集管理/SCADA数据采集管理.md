# SCADA数据采集管理

<cite>
**本文引用的文件**   
- [acq_channel_controller.go](file://internal/das-config-server/controller/acq/acq_channel_controller.go)
- [acq_rtu_controller.go](file://internal/das-config-server/controller/acq/acq_rtu_controller.go)
- [acq_node_controller.go](file://internal/das-config-server/controller/acq/acq_node_controller.go)
- [acq_yc_controller.go](file://internal/das-config-server/controller/acq/acq_yc_controller.go)
- [acq_yx_controller.go](file://internal/das-config-server/controller/acq/acq_yx_controller.go)
- [acq_yk_controller.go](file://internal/das-config-server/controller/acq/acq_yk_controller.go)
- [acq_dd_controller.go](file://internal/das-config-server/controller/acq/acq_dd_controller.go)
- [acq_channel_service.go](file://internal/das-config-server/service/acq/acq_channel_service.go)
- [acq_rtu_service.go](file://internal/das-config-server/service/acq/acq_rtu_service.go)
- [acq_node_service.go](file://internal/das-config-server/service/acq/acq_node_service.go)
- [acq_yc_service.go](file://internal/das-config-server/service/acq/acq_yc_service.go)
- [acq_yx_service.go](file://internal/das-config-server/service/acq/acq_yx_service.go)
- [acq_yk_service.go](file://internal/das-config-server/service/acq/acq_yk_service.go)
- [acq_dd_service.go](file://internal/das-config-server/service/acq/acq_dd_service.go)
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
10. [附录：API参考与示例](#附录api参考与示例)

## 简介
本技术文档聚焦于SCADA数据采集管理功能，覆盖遥测(yc)、遥信(yx)、遥控(yk)和遥调(dd)四类采集点的配置与管理。文档系统化阐述采集通道、RTU设备、节点配置的CRUD接口与业务逻辑，解释采集点与设备的关联关系、数据映射规则与实时数据处理流程；并给出采集协议配置、通道状态监控与数据质量检查机制的说明。同时提供批量导入、状态查询与故障诊断等典型API调用示例，以及性能优化策略与异常处理方案。

## 项目结构
本项目采用分层架构：Controller层暴露HTTP API，Service层实现业务逻辑，Repository层对接存储（数据库/Redis）。采集域相关代码集中在 internal/das-config-server/controller/acq 与 service/acq 下，分别对应通道、RTU、节点及四类采集点（yc/yx/yk/dd）的管理能力。

```mermaid
graph TB
subgraph "控制器层"
CCh["通道控制器<br/>acq_channel_controller.go"]
CRTU["RTU控制器<br/>acq_rtu_controller.go"]
CNode["节点控制器<br/>acq_node_controller.go"]
CYC["遥测控制器<br/>acq_yc_controller.go"]
CYX["遥信控制器<br/>acq_yx_controller.go"]
CYK["遥控控制器<br/>acq_yk_controller.go"]
CDD["遥调控制器<br/>acq_dd_controller.go"]
end
subgraph "服务层"
SCh["通道服务<br/>acq_channel_service.go"]
SRtu["RTU服务<br/>acq_rtu_service.go"]
SNode["节点服务<br/>acq_node_service.go"]
SYc["遥测服务<br/>acq_yc_service.go"]
SYx["遥信服务<br/>acq_yx_service.go"]
SYk["遥控服务<br/>acq_yk_service.go"]
SDd["遥调服务<br/>acq_dd_service.go"]
end
CCh --> SCh
CRTU --> SRtu
CNode --> SNode
CYC --> SYc
CYX --> SYx
CYK --> SYk
CDD --> SDd
```

图表来源
- [acq_channel_controller.go:31-51](file://internal/das-config-server/controller/acq/acq_channel_controller.go#L31-L51)
- [acq_rtu_controller.go:30-48](file://internal/das-config-server/controller/acq/acq_rtu_controller.go#L30-L48)
- [acq_node_controller.go:30-42](file://internal/das-config-server/controller/acq/acq_node_controller.go#L30-L42)
- [acq_yc_controller.go:31-53](file://internal/das-config-server/controller/acq/acq_yc_controller.go#L31-L53)
- [acq_yx_controller.go:30-51](file://internal/das-config-server/controller/acq/acq_yx_controller.go#L30-L51)
- [acq_yk_controller.go:30-49](file://internal/das-config-server/controller/acq/acq_yk_controller.go#L30-L49)
- [acq_dd_controller.go:30-49](file://internal/das-config-server/controller/acq/acq_dd_controller.go#L30-L49)

章节来源
- [acq_channel_controller.go:31-51](file://internal/das-config-server/controller/acq/acq_channel_controller.go#L31-L51)
- [acq_rtu_controller.go:30-48](file://internal/das-config-server/controller/acq/acq_rtu_controller.go#L30-L48)
- [acq_node_controller.go:30-42](file://internal/das-config-server/controller/acq/acq_node_controller.go#L30-L42)
- [acq_yc_controller.go:31-53](file://internal/das-config-server/controller/acq/acq_yc_controller.go#L31-L53)
- [acq_yx_controller.go:30-51](file://internal/das-config-server/controller/acq/acq_yx_controller.go#L30-L51)
- [acq_yk_controller.go:30-49](file://internal/das-config-server/controller/acq/acq_yk_controller.go#L30-L49)
- [acq_dd_controller.go:30-49](file://internal/das-config-server/controller/acq/acq_dd_controller.go#L30-L49)

## 核心组件
- 采集通道（Channel）：定义通信链路参数（本地/远端IP端口、串口参数、协议ID与参数、主备标志、隔离标志等），支持增删改查、分页、Excel导入导出、在线状态统计与按条件查询。
- RTU设备：描述终端设备及其主备通道绑定、类型、父子组关系、识别码等，支持增删改查、级联删除、批量操作、克隆、分页与IoT列表。
- 采集节点（Node）：采集服务所在节点信息，支持增删改查、批量导入导出与分页。
- 采集点（yc/yx/yk/dd）：四类采集点均具备唯一标识、所属RTU、点序号、名称前缀与名称、描述等字段，支持单条/批量新增、更新、批量替换前缀/名称、级联删除、按设备/RTU批量删除、分页与Excel导入导出。其中yc/yx支持实时数据分页与导出，包含值、质量码与更新时间。

章节来源
- [acq_channel_controller.go:31-51](file://internal/das-config-server/controller/acq/acq_channel_controller.go#L31-L51)
- [acq_rtu_controller.go:30-48](file://internal/das-config-server/controller/acq/acq_rtu_controller.go#L30-L48)
- [acq_node_controller.go:30-42](file://internal/das-config-server/controller/acq/acq_node_controller.go#L30-L42)
- [acq_yc_controller.go:31-53](file://internal/das-config-server/controller/acq/acq_yc_controller.go#L31-L53)
- [acq_yx_controller.go:30-51](file://internal/das-config-server/controller/acq/acq_yx_controller.go#L30-L51)
- [acq_yk_controller.go:30-49](file://internal/das-config-server/controller/acq/acq_yk_controller.go#L30-L49)
- [acq_dd_controller.go:30-49](file://internal/das-config-server/controller/acq/acq_dd_controller.go#L30-L49)

## 架构总览
采集管理采用“控制器-服务-仓储”的分层模式，控制器负责参数校验与响应封装，服务层实现业务编排（含缓存与发布通知），仓储层完成持久化与缓存读写。实时数据通过Redis键空间进行聚合与读取，通道/RTU状态亦通过Redis维护。

```mermaid
sequenceDiagram
participant Client as "客户端"
participant Ctrl as "控制器"
participant Svc as "服务层"
participant Repo as "仓储层"
participant Redis as "Redis"
Client->>Ctrl : "POST /acq/yc/batchAdd"
Ctrl->>Svc : "BatchAdd(point)"
Svc->>Repo : "查询已存在Mrid集合"
Repo-->>Svc : "已存在列表"
Svc->>Svc : "拆分新增/更新批次"
Svc->>Repo : "批量插入/更新"
Repo-->>Svc : "成功"
Svc->>Redis : "异步写入变更标记"
Svc-->>Ctrl : "返回结果"
Ctrl-->>Client : "统一响应"
```

图表来源
- [acq_yc_controller.go:101-122](file://internal/das-config-server/controller/acq/acq_yc_controller.go#L101-L122)
- [acq_yc_service.go:74-174](file://internal/das-config-server/service/acq/acq_yc_service.go#L74-L174)

## 详细组件分析

### 采集通道（Channel）
- 关键能力
  - 增删改查、分页、按条件查询、Excel导入导出
  - 在线状态统计：基于Redis中通道状态键汇总在线/离线数量
  - 按DB条件查询并合并RTU/通道状态，支持按状态过滤
- 数据模型要点
  - 通道编号、名称、描述、类型、所属节点、本地/远端IP与端口、串口参数、协议ID与参数、启用标志、扩展字段、正反向隔离标志等
- 状态监控
  - 使用Redis Hash键 t_acq_cch_status:{mrid} 维护 status/master_flag/connect_times/recent_link_time/recent_unlink_time 等字段
- 关联关系
  - 删除前校验是否被RTU引用（主/备通道），避免破坏引用完整性

```mermaid
flowchart TD
Start(["开始"]) --> CheckRef["检查是否被RTU引用"]
CheckRef --> |是| Deny["拒绝删除并提示"]
CheckRef --> |否| Del["执行删除"]
Del --> Publish["发布表变更事件"]
Publish --> End(["结束"])
```

图表来源
- [acq_channel_service.go:219-231](file://internal/das-config-server/service/acq/acq_channel_service.go#L219-L231)
- [acq_channel_service.go:46-74](file://internal/das-config-server/service/acq/acq_channel_service.go#L46-L74)
- [acq_channel_service.go:76-193](file://internal/das-config-server/service/acq/acq_channel_service.go#L76-L193)

章节来源
- [acq_channel_controller.go:31-51](file://internal/das-config-server/controller/acq/acq_channel_controller.go#L31-L51)
- [acq_channel_service.go:46-74](file://internal/das-config-server/service/acq/acq_channel_service.go#L46-L74)
- [acq_channel_service.go:76-193](file://internal/das-config-server/service/acq/acq_channel_service.go#L76-L193)
- [acq_channel_service.go:219-231](file://internal/das-config-server/service/acq/acq_channel_service.go#L219-L231)

### RTU设备
- 关键能力
  - 增删改查、批量添加、级联删除（删除RTU时同步删除其yc/yx/yk/dd/set采集点）、分页、克隆、子RTU判断、IoT列表
- 数据模型要点
  - 编号、名称、描述、地址、主备通道、类型、父子组关系、识别码、各类点数统计等
- 关联关系
  - 删除RTU时，依次调用各采集点服务的CascadeDeleteByRtuId，确保一致性

```mermaid
classDiagram
class AcqRtuService {
+AddRtu(dto) bool
+UpdateRtu(dto) bool
+CascadeDelete(id) bool
+BatchDelete(list) bool
+Page(dto) list,total
+HasChildrenRtu(mrids) bool
}
class AcqYxService {
+CascadeDeleteByRtuId(id) bool
}
class AcqYcService {
+CascadeDeleteByRtuId(id) bool
}
class AcqYkService {
+CascadeDeleteByRtuId(id) bool
}
class AcqDdService {
+CascadeDeleteByRtuId(id) bool
}
AcqRtuService --> AcqYxService : "级联删除"
AcqRtuService --> AcqYcService : "级联删除"
AcqRtuService --> AcqYkService : "级联删除"
AcqRtuService --> AcqDdService : "级联删除"
```

图表来源
- [acq_rtu_service.go:117-133](file://internal/das-config-server/service/acq/acq_rtu_service.go#L117-L133)
- [acq_yx_service.go:34-47](file://internal/das-config-server/service/acq/acq_yx_service.go#L34-47)
- [acq_yc_service.go:34-47](file://internal/das-config-server/service/acq/acq_yc_service.go#L34-47)
- [acq_yk_service.go:29-42](file://internal/das-config-server/service/acq/acq_yk_service.go#L29-42)
- [acq_dd_service.go:29-42](file://internal/das-config-server/service/acq/acq_dd_service.go#L29-42)

章节来源
- [acq_rtu_controller.go:30-48](file://internal/das-config-server/controller/acq/acq_rtu_controller.go#L30-L48)
- [acq_rtu_service.go:117-133](file://internal/das-config-server/service/acq/acq_rtu_service.go#L117-L133)

### 采集节点（Node）
- 关键能力
  - 增删改查、批量导入导出、分页
- 数据模型要点
  - 编号、名称、IP、在线标志、采集服务个数等

章节来源
- [acq_node_controller.go:30-42](file://internal/das-config-server/controller/acq/acq_node_controller.go#L30-L42)
- [acq_node_service.go:23-50](file://internal/das-config-server/service/acq/acq_node_service.go#L23-50)

### 采集点通用规则（yc/yx/yk/dd）
- 唯一标识与命名
  - Mrid通常由 RtuMrid_PointNo 组合生成，保证全局唯一
- 点序号分配
  - NextPointNo根据RTU维度计算下一个可用序号，批量新增时可传入或自动递增
- 批量新增/更新
  - 先查询已存在Mrid集合，拆分为新增与更新批次，分批入库（每批500），并异步写入Redis变更标记
- 批量替换前缀/名称
  - 支持“替换模式”（字符串内替换）与“覆盖模式”（精确匹配后替换）
- 级联删除
  - 支持按RTU+点号或按设备Mrid前缀批量删除
- 实时数据
  - yc/yx提供分页与导出接口，从Redis Hash键 t_acq_{type}_dt:{mrid} 获取 value/quality/time_stamp 等字段

```mermaid
flowchart TD
A["接收批量新增请求"] --> B["校验RTU是否存在"]
B --> C["计算NextPointNo"]
C --> D["查询已存在Mrid集合"]
D --> E{"拆分新增/更新"}
E --> |新增| F["分批插入(500)"]
E --> |更新| G["分批更新(500)"]
F --> H["异步写Redis变更标记"]
G --> H
H --> I["返回成功/失败统计"]
```

图表来源
- [acq_yc_service.go:74-174](file://internal/das-config-server/service/acq/acq_yc_service.go#L74-L174)
- [acq_yx_service.go:247-347](file://internal/das-config-server/service/acq/acq_yx_service.go#L247-347)
- [acq_yk_service.go:81-181](file://internal/das-config-server/service/acq/acq_yk_service.go#L81-181)
- [acq_dd_service.go:90-190](file://internal/das-config-server/service/acq/acq_dd_service.go#L90-190)

章节来源
- [acq_yc_controller.go:31-53](file://internal/das-config-server/controller/acq/acq_yc_controller.go#L31-L53)
- [acq_yx_controller.go:30-51](file://internal/das-config-server/controller/acq/acq_yx_controller.go#L30-L51)
- [acq_yk_controller.go:30-49](file://internal/das-config-server/controller/acq/acq_yk_controller.go#L30-L49)
- [acq_dd_controller.go:30-49](file://internal/das-config-server/controller/acq/acq_dd_controller.go#L30-L49)
- [acq_yc_service.go:74-174](file://internal/das-config-server/service/acq/acq_yc_service.go#L74-L174)
- [acq_yx_service.go:247-347](file://internal/das-config-server/service/acq/acq_yx_service.go#L247-347)
- [acq_yk_service.go:81-181](file://internal/das-config-server/service/acq/acq_yk_service.go#L81-181)
- [acq_dd_service.go:90-190](file://internal/das-config-server/service/acq/acq_dd_service.go#L90-190)

### 实时数据与质量码
- 数据源
  - yc/yx实时数据通过Redis Hash键 t_acq_yc_dt:{mrid}/t_acq_yx_dt:{mrid} 提供
- 关键字段
  - value：实时值
  - quality：质量码
  - time_stamp：时间戳
- 展示与导出
  - 分页接口将配置信息与实时数据合并返回；导出接口支持将实时数据输出至Excel

章节来源
- [acq_yc_service.go:314-387](file://internal/das-config-server/service/acq/acq_yc_service.go#L314-L387)
- [acq_yx_service.go:49-122](file://internal/das-config-server/service/acq/acq_yx_service.go#L49-122)
- [acq_yc_controller.go:391-418](file://internal/das-config-server/controller/acq/acq_yc_controller.go#L391-L418)
- [acq_yx_controller.go:389-416](file://internal/das-config-server/controller/acq/acq_yx_controller.go#L389-L416)

## 依赖关系分析
- 控制器到服务：每个控制器仅依赖对应服务接口，职责清晰
- 服务到仓储：服务通过AcqStore访问具体仓储（数据库/Redis）
- 服务间耦合：RTU级联删除会调用yc/yx/yk/dd服务，形成弱耦合的横向依赖
- 外部依赖：Redis用于实时数据与状态缓存；系统表变更通过Publish机制通知其他模块

```mermaid
graph LR
CtrlYC["yc控制器"] --> SvcYC["yc服务"]
CtrlYX["yx控制器"] --> SvcYX["yx服务"]
CtrlYK["yk控制器"] --> SvcYK["yk服务"]
CtrlDD["dd控制器"] --> SvcDD["dd服务"]
SvcYC --> RepoYC["yc仓储"]
SvcYX --> RepoYX["yx仓储"]
SvcYK --> RepoYK["yk仓储"]
SvcDD --> RepoDD["dd仓储"]
SvcYC -.-> Redis["Redis"]
SvcYX -.-> Redis
SvcYK -.-> Redis
SvcDD -.-> Redis
```

图表来源
- [acq_yc_controller.go:31-53](file://internal/das-config-server/controller/acq/acq_yc_controller.go#L31-L53)
- [acq_yx_controller.go:30-51](file://internal/das-config-server/controller/acq/acq_yx_controller.go#L30-L51)
- [acq_yk_controller.go:30-49](file://internal/das-config-server/controller/acq/acq_yk_controller.go#L30-L49)
- [acq_dd_controller.go:30-49](file://internal/das-config-server/controller/acq/acq_dd_controller.go#L30-L49)

章节来源
- [acq_yc_service.go:74-174](file://internal/das-config-server/service/acq/acq_yc_service.go#L74-L174)
- [acq_yx_service.go:247-347](file://internal/das-config-server/service/acq/acq_yx_service.go#L247-347)
- [acq_yk_service.go:81-181](file://internal/das-config-server/service/acq/acq_yk_service.go#L81-181)
- [acq_dd_service.go:90-190](file://internal/das-config-server/service/acq/acq_dd_service.go#L90-190)

## 性能考虑
- 批量操作分片：新增/更新以500为一批次，降低单次事务压力与内存占用
- 异步缓存更新：对Redis变更标记采用goroutine异步写入，避免阻塞主流程
- 批量Redis读取：使用HPipGetData2Map一次性拉取多个Hash键，减少网络往返
- 分页与筛选：服务端分页结合关键词检索，控制返回体量
- 连接池与超时：HTTP客户端与服务端连接池参数可依据部署环境调整

[本节为通用指导，不直接分析具体文件]

## 故障排查指南
- 通道删除失败
  - 现象：删除通道时报错或返回失败
  - 原因：该通道已被RTU作为主/备通道引用
  - 处理：先解除RTU引用再删除
- 批量新增部分失败
  - 现象：返回“部分遥测点添加失败”
  - 原因：某批次插入/更新失败
  - 处理：核对Mrid重复性、RTU存在性与必填字段，重试失败批次
- 实时数据缺失
  - 现象：分页或导出无value/quality/time_stamp
  - 原因：Redis键未写入或过期
  - 处理：确认采集进程是否正常推送，检查Redis键是否存在
- 通道状态不一致
  - 现象：在线/离线计数与实际不符
  - 原因：Redis状态键未及时更新
  - 处理：刷新状态统计接口，核查状态写入逻辑

章节来源
- [acq_channel_service.go:219-231](file://internal/das-config-server/service/acq/acq_channel_service.go#L219-L231)
- [acq_yc_service.go:168-174](file://internal/das-config-server/service/acq/acq_yc_service.go#L168-L174)
- [acq_yc_service.go:314-387](file://internal/das-config-server/service/acq/acq_yc_service.go#L314-L387)
- [acq_channel_service.go:46-74](file://internal/das-config-server/service/acq/acq_channel_service.go#L46-L74)

## 结论
本模块围绕通道、RTU、节点与四类采集点构建完整的配置管理能力，并通过Redis支撑实时数据与状态监控。批量导入与替换、级联删除、分页与导出等能力满足大规模现场配置场景。建议在生产环境中关注批量分片大小、Redis容量与键过期策略，并结合日志与告警完善运维闭环。

[本节为总结，不直接分析具体文件]

## 附录：API参考与示例

### 通道管理
- 新增通道
  - 方法：POST
  - 路径：/acq/channel/add
  - 请求体：通道对象
  - 响应：统一响应
- 批量删除通道
  - 方法：POST
  - 路径：/acq/channel/batchDelete
  - 请求体：{ idList: [...] }
- 通道分页
  - 方法：GET
  - 路径：/acq/channel/page
  - 查询参数：page, rows, useFlag(可选)
- Excel导入
  - 方法：POST
  - 路径：/acq/channel/excelImport
  - 表单字段：file
- 在线状态统计
  - 方法：GET
  - 路径：/acq/channel/getCchStatusCount

章节来源
- [acq_channel_controller.go:31-51](file://internal/das-config-server/controller/acq/acq_channel_controller.go#L31-L51)
- [acq_channel_controller.go:62-74](file://internal/das-config-server/controller/acq/acq_channel_controller.go#L62-L74)
- [acq_channel_controller.go:127-139](file://internal/das-config-server/controller/acq/acq_channel_controller.go#L127-L139)
- [acq_channel_controller.go:185-207](file://internal/das-config-server/controller/acq/acq_channel_controller.go#L185-L207)
- [acq_channel_controller.go:218-269](file://internal/das-config-server/controller/acq/acq_channel_controller.go#L218-L269)
- [acq_channel_controller.go:378-386](file://internal/das-config-server/controller/acq/acq_channel_controller.go#L378-L386)

### RTU管理
- 新增RTU
  - 方法：POST
  - 路径：/acq/rtu/addRtu
  - 请求体：AddRtuDTO
- 批量新增RTU
  - 方法：POST
  - 路径：/acq/rtu/batchAddRtu
  - 请求体：[]TacqRtu
- 级联删除RTU
  - 方法：DELETE
  - 路径：/acq/rtu/cascadeDelete
  - 查询参数：id
- 分页查询
  - 方法：GET
  - 路径：/acq/rtu/page
  - 查询参数：page, rows, mrid, keyword

章节来源
- [acq_rtu_controller.go:30-48](file://internal/das-config-server/controller/acq/acq_rtu_controller.go#L30-L48)
- [acq_rtu_controller.go:78-90](file://internal/das-config-server/controller/acq/acq_rtu_controller.go#L78-L90)
- [acq_rtu_controller.go:101-113](file://internal/das-config-server/controller/acq/acq_rtu_controller.go#L101-L113)
- [acq_rtu_controller.go:147-159](file://internal/das-config-server/controller/acq/acq_rtu_controller.go#L147-L159)
- [acq_rtu_controller.go:367-385](file://internal/das-config-server/controller/acq/acq_rtu_controller.go#L367-L385)

### 节点管理
- 新增节点
  - 方法：POST
  - 路径：/acq/node/add
- 批量删除节点
  - 方法：POST
  - 路径：/acq/node/batchDelete
- 分页查询
  - 方法：GET
  - 路径：/acq/node/page

章节来源
- [acq_node_controller.go:30-42](file://internal/das-config-server/controller/acq/acq_node_controller.go#L30-L42)
- [acq_node_controller.go:53-65](file://internal/das-config-server/controller/acq/acq_node_controller.go#L53-L65)
- [acq_node_controller.go:119-131](file://internal/das-config-server/controller/acq/acq_node_controller.go#L119-L131)
- [acq_node_controller.go:160-178](file://internal/das-config-server/controller/acq/acq_node_controller.go#L160-L178)

### 遥测(yc)管理
- 批量新增
  - 方法：POST
  - 路径：/acq/yc/batchAdd
  - 请求体：{ rtuMrid, acqPointList: [...] }
- 批量替换前缀/名称
  - 方法：PATCH
  - 路径：/acq/yc/replacePrefixAndName
  - 请求体：[{ mrid, replaceType, prefixBefore/after, nameBefore/after, descriptionBefore/after }]
- 分页查询配置
  - 方法：GET
  - 路径：/acq/yc/page
  - 查询参数：page, rows, rtuMrids, keyword
- 分页查询实时数据
  - 方法：GET
  - 路径：/acq/yc/pageDt
- 导出实时数据
  - 方法：GET
  - 路径：/acq/yc/acqYcDtExcelExport
  - 查询参数：rtuMrids, fileName, fileType, keyword

章节来源
- [acq_yc_controller.go:101-122](file://internal/das-config-server/controller/acq/acq_yc_controller.go#L101-L122)
- [acq_yc_controller.go:253-265](file://internal/das-config-server/controller/acq/acq_yc_controller.go#L253-L265)
- [acq_yc_controller.go:371-389](file://internal/das-config-server/controller/acq/acq_yc_controller.go#L371-L389)
- [acq_yc_controller.go:400-418](file://internal/das-config-server/controller/acq/acq_yc_controller.go#L400-L418)
- [acq_yc_controller.go:539-591](file://internal/das-config-server/controller/acq/acq_yc_controller.go#L539-L591)

### 遥信(yx)管理
- 批量新增
  - 方法：POST
  - 路径：/acq/yx/batchAdd
- 批量替换前缀/名称
  - 方法：PATCH
  - 路径：/acq/yx/replacePrefixAndName
- 分页查询配置
  - 方法：GET
  - 路径：/acq/yx/page
- 分页查询实时数据
  - 方法：GET
  - 路径：/acq/yx/pageDt
- 导出实时数据
  - 方法：GET
  - 路径：/acq/yx/acqYxDtExcelExport

章节来源
- [acq_yx_controller.go:99-120](file://internal/das-config-server/controller/acq/acq_yx_controller.go#L99-L120)
- [acq_yx_controller.go:251-263](file://internal/das-config-server/controller/acq/acq_yx_controller.go#L251-L263)
- [acq_yx_controller.go:369-387](file://internal/das-config-server/controller/acq/acq_yx_controller.go#L369-L387)
- [acq_yx_controller.go:398-416](file://internal/das-config-server/controller/acq/acq_yx_controller.go#L398-L416)
- [acq_yx_controller.go:541-592](file://internal/das-config-server/controller/acq/acq_yx_controller.go#L541-L592)

### 遥控(yk)管理
- 批量新增
  - 方法：POST
  - 路径：/acq/yk/batchAdd
- 批量替换前缀/名称
  - 方法：PATCH
  - 路径：/acq/yk/replacePrefixAndName
- 分页查询配置
  - 方法：GET
  - 路径：/acq/yk/page

章节来源
- [acq_yk_controller.go:97-118](file://internal/das-config-server/controller/acq/acq_yk_controller.go#L97-L118)
- [acq_yk_controller.go:225-237](file://internal/das-config-server/controller/acq/acq_yk_controller.go#L225-L237)
- [acq_yk_controller.go:343-361](file://internal/das-config-server/controller/acq/acq_yk_controller.go#L343-L361)

### 遥调(dd)管理
- 批量新增
  - 方法：POST
  - 路径：/acq/dd/batchAdd
- 批量替换前缀/名称
  - 方法：PATCH
  - 路径：/acq/dd/replacePrefixAndName
- 分页查询配置
  - 方法：GET
  - 路径：/acq/dd/page

章节来源
- [acq_dd_controller.go:98-119](file://internal/das-config-server/controller/acq/acq_dd_controller.go#L98-L119)
- [acq_dd_controller.go:226-238](file://internal/das-config-server/controller/acq/acq_dd_controller.go#L226-L238)
- [acq_dd_controller.go:344-362](file://internal/das-config-server/controller/acq/acq_dd_controller.go#L344-L362)