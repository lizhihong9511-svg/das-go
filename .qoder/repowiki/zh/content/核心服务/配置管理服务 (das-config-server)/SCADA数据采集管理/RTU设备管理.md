# RTU设备管理

<cite>
**本文引用的文件**   
- [acq_rtu_controller.go](file://internal/das-config-server/controller/acq/acq_rtu_controller.go)
- [acq_rtu_service.go](file://internal/das-config-server/service/acq/acq_rtu_service.go)
- [t_acq_rtu.gen.go](file://internal/das-config-server/model/das-yfk-acq/tacqrtu/t_acq_rtu.gen.go)
- [acq_rtu_repository.go](file://internal/das-config-server/store/database_acq/acq_rtu_repository.go)
- [acq_common_dto.go](file://internal/das-config-server/api/acq/acq_common_dto.go)
- [acq_vo.go](file://internal/das-config-server/api/acq/acq_vo.go)
- [excel_utils.go](file://internal/das-config-server/utils/excel_utils.go)
- [acq_channel_service.go](file://internal/das-config-server/service/acq/acq_channel_service.go)
- [acq_yc_service.go](file://internal/das-config-server/service/acq/acq_yc_service.go)
- [controlservice.go](file://internal/das-config-server/go-control/service/controlservice.go)
</cite>

## 更新摘要
**已进行的变更**   
- 新增主从关系支持：完善RTU组与子RTU的层级管理
- 增强批量操作能力：支持大规模数据导入导出和批量CRUD操作
- 集成Excel工具：提供完整的Excel导入导出功能用于大规模数据处理
- 优化设备枚举：扩展RTU类型定义和设备分类管理
- 改进查询性能：增加分页、过滤和聚合查询能力

## 目录
1. [简介](#简介)
2. [项目结构](#项目结构)
3. [核心组件](#核心组件)
4. [架构总览](#架构总览)
5. [详细组件分析](#详细组件分析)
6. [依赖关系分析](#依赖关系分析)
7. [性能考虑](#性能考虑)
8. [故障诊断与排障指南](#故障诊断与排障指南)
9. [结论](#结论)
10. [附录：API参考](#附录api参考)

## 简介
本技术文档围绕SCADA系统中的RTU（远程终端单元）设备管理能力，系统阐述设备的注册、配置、监控与维护流程。重点覆盖以下方面：
- RTU的主从关系管理和设备分组机制
- 增强的CRUD接口与批量操作能力
- Excel集成的数据导入导出功能
- RTU与采集点（遥信/遥测/遥控/电度/设置等）的绑定关系
- 通信通道参数与主备通道配置
- 数据同步机制（数据库持久化与Redis实时缓存）
- 在线状态监控、链路质量评估与异常处理
- 通过API进行批量管理与自动化运维的实践建议

## 项目结构
RTU设备管理功能位于配置服务模块中，采用控制器-服务-仓储的分层架构，配合DTO/VO模型定义与Redis缓存交互，形成清晰的职责边界。

```mermaid
graph TB
subgraph "HTTP接口层"
C["AcqRtuController<br/>REST路由与入参校验"]
end
subgraph "业务逻辑层"
S["AcqRtuService<br/>CRUD/级联删除/发布配置"]
CS["AcqChannelService<br/>通道与在线状态聚合"]
YC["AcqYcService<br/>遥测数据与RTU名称映射"]
ES["ExcelService<br/>Excel导入导出处理"]
end
subgraph "数据访问层"
R["AcqRtuRepository<br/>DB读写/分页/批量"]
end
subgraph "模型与协议"
M["TacqRtu<br/>表t_acq_rtu映射"]
DTO["AddRtuDTO/AcqRTUPageDTO<br/>请求参数"]
VO["AcqOnlineVO/AcqVO<br/>响应视图"]
EXCEL["ExcelConfig/ExcelUtil<br/>Excel工具类"]
end
subgraph "外部存储"
DB["MySQL/GORM"]
REDIS["Redis<br/>实时值/状态键"]
FILE["文件系统<br/>Excel文件存储"]
end
C --> S
C --> CS
C --> YC
C --> ES
S --> R
CS --> R
YC --> R
ES --> EXCEL
S --> DB
R --> DB
CS --> REDIS
YC --> REDIS
S --> M
DTO --> C
VO --> C
EXCEL --> FILE
```

**图表来源**
- [acq_rtu_controller.go:30-48](file://internal/das-config-server/controller/acq/acq_rtu_controller.go#L30-L48)
- [acq_rtu_service.go:14-27](file://internal/das-config-server/service/acq/acq_rtu_service.go#L14-L27)
- [acq_rtu_repository.go:14-22](file://internal/das-config-server/store/database_acq/acq_rtu_repository.go#L14-L22)
- [t_acq_rtu.gen.go:33-100](file://internal/das-config-server/model/das-yfk-acq/tacqrtu/t_acq_rtu.gen.go#L33-L100)
- [excel_utils.go:18-52](file://internal/das-config-server/utils/excel_utils.go#L18-L52)

## 核心组件
- **控制器层**：提供RTU的增删改查、分页、导入导出、克隆、子RTU判断等HTTP接口，统一封装响应格式。
- **服务层**：实现业务规则，包括父子RTU标记、级联删除关联采集点、配置变更后的系统表发布。
- **仓储层**：基于GORM对t_acq_rtu表进行CRUD、分页查询、批量创建或更新、按类型/父ID过滤等。
- **模型层**：TacqRtu对应数据库表字段，包含地址、主备通道、类型、父子关系、识别码等。
- **视图与DTO**：AddRtuDTO用于新增/更新；AcqRTUPageDTO用于分页查询；AcqOnlineVO用于通道/RTU在线状态展示；AcqVO用于遥测点列表及实时值回填。
- **Excel工具**：ExcelConfig和ExcelUtil提供完整的Excel导入导出功能，支持数据验证、类型转换和错误处理。
- **缓存与实时数据**：Redis用于存储通道/RTU状态与遥测实时值，服务层批量读取并组装到VO。

**章节来源**
- [acq_rtu_controller.go:30-48](file://internal/das-config-server/controller/acq/acq_rtu_controller.go#L30-L48)
- [acq_rtu_service.go:29-115](file://internal/das-config-server/service/acq/acq_rtu_service.go#L29-L115)
- [acq_rtu_repository.go:66-139](file://internal/das-config-server/store/database_acq/acq_rtu_repository.go#L66-L139)
- [t_acq_rtu.gen.go:33-100](file://internal/das-config-server/model/das-yfk-acq/tacqrtu/t_acq_rtu.gen.go#L33-L100)
- [acq_common_dto.go:78-107](file://internal/das-config-server/api/acq/acq_common_dto.go#L78-L107)
- [acq_vo.go:58-77](file://internal/das-config-server/api/acq/acq_vo.go#L58-77)
- [excel_utils.go:18-52](file://internal/das-config-server/utils/excel_utils.go#L18-L52)

## 架构总览
下图展示了RTU管理的端到端调用链路与关键数据流：从HTTP请求进入控制器，经服务层执行业务逻辑，仓储层完成数据库操作，必要时与Redis交互获取实时数据，最终返回结构化响应。

```mermaid
sequenceDiagram
participant Client as "客户端"
participant Ctrl as "AcqRtuController"
participant Svc as "AcqRtuService"
participant Repo as "AcqRtuRepository"
participant DB as "数据库(t_acq_rtu)"
participant Pub as "系统表发布(配置中心)"
Client->>Ctrl : POST /acq/rtu/addRtu
Ctrl->>Svc : AddRtu(dto)
Svc->>Repo : AddRtu(rtu)
Repo->>DB : INSERT t_acq_rtu
DB-->>Repo : 成功
Repo-->>Svc : true
Svc->>Pub : Publish("t_acq_rtu")
Svc-->>Ctrl : true
Ctrl-->>Client : 响应{code,data}
```

**图表来源**
- [acq_rtu_controller.go:78-90](file://internal/das-config-server/controller/acq/acq_rtu_controller.go#L78-L90)
- [acq_rtu_service.go:29-63](file://internal/das-config-server/service/acq/acq_rtu_service.go#L29-L63)
- [acq_rtu_repository.go:186-192](file://internal/das-config-server/store/database_acq/acq_rtu_repository.go#L186-L192)

## 详细组件分析

### RTU实体与数据模型
- **表名**：t_acq_rtu
- **关键字段**：唯一编号(mrid)、名称(name)、描述(description)、地址(addr)、主备通道(master/slave1~slave5)、类型(type)、是否为子RTU(child_rtu_flag)、所属RTU组(parent_rtu)、终端识别码(identify_code)等。
- **类型说明**：type支持多种设备类型（如物联网、其他、FTU、DTU、SCU、RTU组等），在控制与监控逻辑中用于区分设备行为。

```mermaid
classDiagram
class TacqRtu {
+string mrid
+string name
+string description
+int addr
+int yxCounts
+int ycCounts
+int ykCounts
+int ddCounts
+int setCounts
+int fwCounts
+string master
+string slave1
+string slave2
+string slave3
+string slave4
+string slave5
+string extend
+int type
+int childRtuFlag
+string parentRtu
+string identifyCode
}
```

**图表来源**
- [t_acq_rtu.gen.go:33-100](file://internal/das-config-server/model/das-yfk-acq/tacqrtu/t_acq_rtu.gen.go#L33-L100)

**章节来源**
- [t_acq_rtu.gen.go:33-100](file://internal/das-config-server/model/das-yfk-acq/tacqrtu/t_acq_rtu.gen.go#L33-L100)

### 主从关系与设备分组管理
**新增功能**：系统现在支持RTU的主从关系管理，允许将多个RTU组织成RTU组，提高设备管理的层次性和效率。

- **父子关系**：通过parent_rtu字段建立RTU组与子RTU的关联关系
- **自动标记**：当设置parent_rtu时，系统自动将child_rtu_flag设置为1
- **分组查询**：支持按父RTU查询所有子RTU，以及排除子RTU的查询
- **数量统计**：GetRTUGroup方法可统计每个RTU组的子RTU数量

```mermaid
flowchart TD
Start(["开始"]) --> SetParent["设置parent_rtu字段"]
SetParent --> CheckParent{"parent_rtu是否为空?"}
CheckParent -- 是 --> NoChild["保持child_rtu_flag=0"]
CheckParent -- 否 --> SetChild["设置child_rtu_flag=1"]
NoChild --> Save["保存RTU记录"]
SetChild --> Save
Save --> Query["支持父子关系查询"]
Query --> End(["结束"])
```

**图表来源**
- [acq_rtu_service.go:51-53](file://internal/das-config-server/service/acq/acq_rtu_service.go#L51-L53)
- [acq_rtu_service.go:103-105](file://internal/das-config-server/service/acq/acq_rtu_service.go#L103-L105)
- [acq_rtu_repository.go:224-239](file://internal/das-config-server/store/database_acq/acq_rtu_repository.go#L224-L239)

**章节来源**
- [acq_rtu_service.go:51-53](file://internal/das-config-server/service/acq/acq_rtu_service.go#L51-L53)
- [acq_rtu_service.go:103-105](file://internal/das-config-server/service/acq/acq_rtu_service.go#L103-L105)
- [acq_rtu_repository.go:224-239](file://internal/das-config-server/store/database_acq/acq_rtu_repository.go#L224-L239)

### 增强的CRUD与批量操作
**增强功能**：系统现在提供更强大的批量操作能力，支持大规模数据的快速处理。

- **批量新增**：BatchAddRtu使用批量插入提升性能，每批100条记录
- **批量更新**：BatchCreateOrUpdate支持存在则更新、不存在则创建的UPSERT操作
- **批量删除**：BatchDelete循环执行级联删除，确保数据一致性
- **事务处理**：批量操作使用事务保证数据完整性

```mermaid
flowchart TD
Start(["开始"]) --> Bind["绑定DTO/参数"]
Bind --> Validate{"参数有效?"}
Validate -- 否 --> Err["返回错误响应"]
Validate -- 是 --> Op{"操作类型"}
Op -- 新增 --> Add["AddRtu -> Repository.AddRtu"]
Op -- 批量新增 --> BatchAdd["BatchAddRtu -> CreateInBatches(100)"]
Op -- 批量更新 --> BatchUpdate["BatchCreateOrUpdate -> UPSERT逻辑"]
Op -- 更新 --> Update["UpdateRtu -> Repository.UpdateRtu"]
Op -- 级联删除 --> Cascade["CascadeDelete -> 删除RTU+级联采集点"]
Op -- 批量删除 --> BatchDel["BatchDelete -> 循环级联删除"]
Op -- 分页 --> Page["Page -> Repository.Page"]
Add --> Publish["Publish('t_acq_rtu')"]
BatchAdd --> Publish
BatchUpdate --> Publish
Update --> Publish
Cascade --> Publish
BatchDel --> End(["结束"])
Page --> End
Publish --> End
```

**图表来源**
- [acq_rtu_controller.go:78-182](file://internal/das-config-server/controller/acq/acq_rtu_controller.go#L78-L182)
- [acq_rtu_service.go:29-143](file://internal/das-config-server/service/acq/acq_rtu_service.go#L29-L143)
- [acq_rtu_repository.go:178-192](file://internal/das-config-server/store/database_acq/acq_rtu_repository.go#L178-L192)

**章节来源**
- [acq_rtu_controller.go:78-182](file://internal/das-config-server/controller/acq/acq_rtu_controller.go#L78-L182)
- [acq_rtu_service.go:29-143](file://internal/das-config-server/service/acq/acq_rtu_service.go#L29-L143)
- [acq_rtu_repository.go:178-192](file://internal/das-config-server/store/database_acq/acq_rtu_repository.go#L178-L192)

### Excel集成与大规模数据处理
**新增功能**：系统集成了完整的Excel导入导出功能，支持大规模RTU数据的批量处理。

- **Excel导出**：ExcelExport支持按条件导出RTU数据，自定义列宽和格式
- **Excel导入**：ExcelImport支持批量导入，包含数据验证和错误处理
- **模板支持**：预定义的Excel模板，包含所有必需字段和可选字段
- **错误处理**：详细的导入错误报告，支持行级错误定位

```mermaid
sequenceDiagram
participant Admin as "管理员"
participant Ctrl as "AcqRtuController"
participant ExcelUtil as "ExcelUtil"
participant Svc as "AcqRtuService"
participant Repo as "AcqRtuRepository"
Admin->>Ctrl : POST /acq/rtu/excelImport (multipart/form-data)
Ctrl->>ExcelUtil : Import(file, TacqRtu类型)
ExcelUtil->>ExcelUtil : 验证表头和数据格式
ExcelUtil->>ExcelUtil : 类型转换和必填项检查
ExcelUtil-->>Ctrl : 返回[]TacqRtu或错误
Ctrl->>Svc : BatchCreateOrUpdate(list)
Svc->>Repo : BatchCreateOrUpdate(list)
Repo->>Repo : 事务处理(存在则更新,不存在则创建)
Repo-->>Svc : 成功
Svc-->>Ctrl : 成功
Ctrl-->>Admin : 导入结果
```

**图表来源**
- [acq_rtu_controller.go:283-343](file://internal/das-config-server/controller/acq/acq_rtu_controller.go#L283-L343)
- [excel_utils.go:266-362](file://internal/das-config-server/utils/excel_utils.go#L266-362)
- [acq_rtu_repository.go:96-139](file://internal/das-config-server/store/database_acq/acq_rtu_repository.go#L96-L139)

**章节来源**
- [acq_rtu_controller.go:283-343](file://internal/das-config-server/controller/acq/acq_rtu_controller.go#L283-L343)
- [excel_utils.go:266-362](file://internal/das-config-server/utils/excel_utils.go#L266-362)
- [acq_rtu_repository.go:96-139](file://internal/das-config-server/store/database_acq/acq_rtu_repository.go#L96-L139)

### RTU与采集点的绑定关系
- **绑定方式**：采集点（遥信/遥测/遥控/电度/设置）通过字段rtuMrid关联到RTU的唯一编号mrid。
- **级联清理**：删除RTU时，服务层会依次调用各采集点服务的级联删除方法，确保数据一致性。
- **查询增强**：在遥测列表查询中，服务层会加载RTU列表构建mrid到名称的映射，以便在VO中显示RTU名称。

```mermaid
erDiagram
RTU {
string mrid PK
string name
int type
string parent_rtu
}
YX {
string mrid PK
string rtu_mrid FK
int point_no
}
YC {
string mrid PK
string rtu_mrid FK
int point_no
}
YK {
string mrid PK
string rtu_mrid FK
int point_no
}
DD {
string mrid PK
string rtu_mrid FK
int point_no
}
SET {
string mrid PK
string rtu_mrid FK
int point_no
}
RTU ||--o{ YX : "包含"
RTU ||--o{ YC : "包含"
RTU ||--o{ YK : "包含"
RTU ||--o{ DD : "包含"
RTU ||--o{ SET : "包含"
```

**图表来源**
- [acq_rtu_service.go:117-133](file://internal/das-config-server/service/acq/acq_rtu_service.go#L117-L133)
- [acq_yc_service.go:328-354](file://internal/das-config-server/service/acq/acq_yc_service.go#L328-L354)

**章节来源**
- [acq_rtu_service.go:117-133](file://internal/das-config-server/service/acq/acq_rtu_service.go#L117-L133)
- [acq_yc_service.go:328-354](file://internal/das-config-server/service/acq/acq_yc_service.go#L328-L354)

### 通信参数与主备通道
- **通道字段**：master/slave1~slave5用于配置主备通信通道标识，通常指向通道表的mrid。
- **通道删除保护**：删除通道前检查是否被RTU引用，避免破坏现有拓扑。
- **通道在线状态**：通过Redis键t_acq_cch_status:{cchId}维护通道状态、主备标志、连接次数、最近上线/下线时间等。

```mermaid
sequenceDiagram
participant Admin as "管理员"
participant Ctrl as "通道控制器"
participant Svc as "AcqChannelService"
participant Repo as "AcqCchRepository"
participant RTURepo as "AcqRtuRepository"
participant Redis as "Redis"
Admin->>Ctrl : DELETE /channel/{id}
Ctrl->>Svc : Delete(id)
Svc->>RTURepo : CountByMaster(id)
RTURepo-->>Svc : 引用计数
alt 引用计数>0
Svc-->>Ctrl : 拒绝删除
else 引用计数=0
Svc->>Repo : Delete(id)
Repo-->>Svc : 成功
Svc->>Redis : 清理/更新状态键
Svc-->>Ctrl : 成功
end
```

**图表来源**
- [acq_channel_service.go:219-231](file://internal/das-config-server/service/acq/acq_channel_service.go#L219-L231)
- [acq_rtu_repository.go:24-33](file://internal/das-config-server/store/database_acq/acq_rtu_repository.go#L24-L33)

**章节来源**
- [acq_channel_service.go:219-231](file://internal/das-config-server/service/acq/acq_channel_service.go#L219-L231)
- [acq_rtu_repository.go:24-33](file://internal/das-config-server/store/database_acq/acq_rtu_repository.go#L24-L33)

### 数据同步机制（数据库与Redis）
- **遥测实时值**：以键t_acq_yc_dt:{mrid}存储hash，包含value、quality、updateTime等字段。
- **通道/RTU状态**：分别以t_acq_cch_status:{cchId}和t_acq_rtu_status:{rtuId}存储，包含status、master_flag、connect_times、recent_link_time/recent_unlink_time等。
- **批量读取**：服务层通过HPipGetData2Map批量拉取Redis数据，减少网络往返，提高性能。

```mermaid
flowchart TD
A["采集点列表查询"] --> B["收集mrid集合"]
B --> C["构造Redis键集合<br/>t_acq_yc_dt:{mrid}"]
C --> D["HPipGetData2Map批量读取"]
D --> E["填充VO的dtValue/dtQuality/updateTime"]
E --> F["返回带实时值的列表"]
```

**图表来源**
- [acq_yc_service.go:328-379](file://internal/das-config-server/service/acq/acq_yc_service.go#L328-L379)

**章节来源**
- [acq_yc_service.go:328-379](file://internal/das-config-server/service/acq/acq_yc_service.go#L328-L379)

### 设备在线状态检测与链路质量评估
- **在线判定**：根据Redis中的status字段判断通道/RTU在线/离线，并设置StatusName/RtuStatusName。
- **最近上线/下线时间**：当status为在线时填充recent_link_time，否则填充recent_unlink_time。
- **连接次数**：统计connect_times，辅助评估链路稳定性。
- **过滤与聚合**：支持按在线/离线状态过滤结果，便于大屏展示与告警。

```mermaid
sequenceDiagram
participant UI as "前端/监控"
participant Ctrl as "通道控制器"
participant Svc as "AcqChannelService"
participant Repo as "AcqCchRepository"
participant Redis as "Redis"
UI->>Ctrl : GET /acq/channel/list?status=1
Ctrl->>Svc : ListByDb(dto)
Svc->>Repo : NoPageAcqInfo(dto)
Repo-->>Svc : 基础信息列表
Svc->>Redis : HPipGetData2Map([t_acq_cch_status, t_acq_rtu_status])
Redis-->>Svc : 状态哈希集合
Svc->>Svc : 组装AcqOnlineVO(在线/离线/时间/次数)
Svc-->>Ctrl : 过滤后的列表
Ctrl-->>UI : 响应
```

**图表来源**
- [acq_channel_service.go:76-193](file://internal/das-config-server/service/acq/acq_channel_service.go#L76-L193)

**章节来源**
- [acq_channel_service.go:76-193](file://internal/das-config-server/service/acq/acq_channel_service.go#L76-L193)

### 控制下发与RTU绑定解析
- **控制目标解析**：对于特定设备类型（如FTU/DTU），控制命令的目标MRID由"设备绑定的RTU的mrid"拼接点序号构成；否则由设备自身MRID拼接。
- **消息下发**：将控制请求序列化为JSON并通过MQ处理器发送，标签类型为控制指令。

```mermaid
sequenceDiagram
participant Client as "客户端"
participant Ctrl as "控制服务"
participant EqRepo as "设备仓库"
participant MQ as "消息队列"
Client->>Ctrl : 下发控制命令
Ctrl->>EqRepo : 查询设备ParentMrid对应的RTU
EqRepo-->>Ctrl : 返回RTU信息
Ctrl->>Ctrl : 解析ykMrid = id + " : " + parts[1]
Ctrl->>MQ : HandleMsg(MQTagTypeControl, JSON)
MQ-->>Client : 异步回执
```

**图表来源**
- [controlservice.go:125-166](file://internal/das-config-server/go-control/service/controlservice.go#L125-L166)

**章节来源**
- [controlservice.go:125-166](file://internal/das-config-server/go-control/service/controlservice.go#L125-L166)

## 依赖关系分析
- **控制器依赖服务接口**，服务依赖仓储与Redis客户端，仓储依赖GORM数据库连接。
- **服务层在配置变更后**调用系统表发布接口，保证配置中心一致性。
- **遥测与通道服务均依赖Redis**进行实时数据与状态聚合。
- **Excel工具独立于业务逻辑**，提供通用的Excel处理能力。

```mermaid
graph LR
Ctrl["AcqRtuController"] --> Svc["AcqRtuService"]
Svc --> Repo["AcqRtuRepository"]
Svc --> Pub["AcqSysTableRepository.Publish"]
Svc --> Redis["Redis(DB4)"]
Repo --> DB["MySQL(GORM)"]
Yc["AcqYcService"] --> Redis
Ch["AcqChannelService"] --> Redis
Excel["ExcelUtil"] --> File["文件系统"]
```

**图表来源**
- [acq_rtu_service.go:14-27](file://internal/das-config-server/service/acq/acq_rtu_service.go#L14-L27)
- [acq_rtu_repository.go:14-22](file://internal/das-config-server/store/database_acq/acq_rtu_repository.go#L14-L22)
- [acq_channel_service.go:16-29](file://internal/das-config-server/service/acq/acq_channel_service.go#L16-L29)
- [acq_yc_service.go:328-379](file://internal/das-config-server/service/acq/acq_yc_service.go#L328-L379)
- [excel_utils.go:18-52](file://internal/das-config-server/utils/excel_utils.go#L18-L52)

**章节来源**
- [acq_rtu_service.go:14-27](file://internal/das-config-server/service/acq/acq_rtu_service.go#L14-L27)
- [acq_rtu_repository.go:14-22](file://internal/das-config-server/store/database_acq/acq_rtu_repository.go#L14-L22)
- [acq_channel_service.go:16-29](file://internal/das-config-server/service/acq/acq_channel_service.go#L16-L29)
- [acq_yc_service.go:328-379](file://internal/das-config-server/service/acq/acq_yc_service.go#L328-L379)

## 性能考虑
- **批量操作优化**：新增与导入导出使用批量插入/批量创建或更新，降低数据库往返开销。
- **分页查询增强**：支持关键字与mrid过滤，结合Limit/Offset优化大数据量场景。
- **Redis批量读取**：通过HPipGetData2Map一次性拉取多个键值，显著减少网络延迟。
- **索引与排序**：按mrid倒序返回，建议在mrid上建立合适索引以提升查询效率。
- **事务处理**：批量操作使用事务保证数据完整性，避免部分成功的情况。
- **Excel流式处理**：支持大文件的流式导入导出，减少内存占用。
- **级联删除优化**：删除RTU时级联清理采集点，注意事务与错误回滚策略，避免长事务锁表。

## 故障诊断与排障指南
- **新增失败**：检查DTO必填字段与类型约束，确认数据库写入权限与唯一性冲突。
- **更新无效**：确认传入字段非空且类型正确，注意Type为空时的默认值处理。
- **删除受限**：通道删除需确保未被任何RTU引用；RTU删除会级联清理采集点，请提前备份。
- **在线状态异常**：核对Redis键是否存在与格式是否正确，检查状态字段status取值范围。
- **遥测无实时值**：确认Redis键t_acq_yc_dt:{mrid}存在且包含value/quality字段。
- **控制下发失败**：检查设备绑定的RTU是否存在，解析ykMrid是否符合"mrid:pointNo"格式。
- **Excel导入失败**：检查Excel文件格式、表头匹配和数据类型转换，查看具体的错误行信息。
- **批量操作超时**：检查数据库连接池配置和网络延迟，适当调整批量大小。

**章节来源**
- [acq_rtu_service.go:29-143](file://internal/das-config-server/service/acq/acq_rtu_service.go#L29-L143)
- [acq_channel_service.go:219-231](file://internal/das-config-server/service/acq/acq_channel_service.go#L219-L231)
- [acq_yc_service.go:328-379](file://internal/das-config-server/service/acq/acq_yc_service.go#L328-L379)
- [controlservice.go:125-166](file://internal/das-config-server/go-control/service/controlservice.go#L125-L166)
- [excel_utils.go:266-362](file://internal/das-config-server/utils/excel_utils.go#L266-362)

## 结论
本方案通过清晰的分层架构与完善的CRUD能力，实现了RTU设备的注册、配置、监控与维护闭环。**新增的主从关系管理**提供了更灵活的设备组织结构，**增强的批量操作能力**支持大规模数据的快速处理，**Excel集成**简化了数据迁移和批量管理流程。借助Redis实时缓存与批量操作，系统在大规模设备场景下具备良好的性能与可扩展性。同时，通过系统表发布机制保障配置一致性，为上层监控与控制提供了可靠的数据基础。

## 附录：API参考
以下为RTU相关API概览（仅列出路径与用途，具体请求/响应结构请参考对应DTO/VO定义）：
- **新增RTU**：POST /acq/rtu/addRtu
- **批量新增RTU**：POST /acq/rtu/batchAddRtu
- **更新RTU**：PATCH /acq/rtu/updateRtu
- **级联删除RTU**：DELETE /acq/rtu/cascadeDelete?id={mrid}
- **批量删除RTU**：POST /acq/rtu/batchDelete
- **分页查询RTU**：GET /acq/rtu/page?page=&rows=&keyword=&mrid=
- **导出RTU Excel**：POST /acq/rtu/excelExport
- **导入RTU Excel**：POST /acq/rtu/excelImport
- **克隆RTU**：GET /acq/rtu/cloneRtu?rtuId={mrid}
- **获取IoT RTU列表**：GET /acq/rtu/iotRtuList
- **判断是否有子RTU**：GET /acq/rtu/hasChildrenRtu?mrids={mrid1,mrid2,...}
- **排除特定类型RTU列表**：GET /acq/rtu/listExcept12?keyword=
- **排除子RTU列表**：GET /acq/rtu/listExceptChildren?keyword=
- **获取RTU组信息**：GET /acq/rtu/getRTUGroup

**章节来源**
- [acq_rtu_controller.go:30-48](file://internal/das-config-server/controller/acq/acq_rtu_controller.go#L30-L48)
- [acq_common_dto.go:78-107](file://internal/das-config-server/api/acq/acq_common_dto.go#L78-L107)
- [acq_vo.go:58-77](file://internal/das-config-server/api/acq/acq_vo.go#L58-L77)