# Repository模式

<cite>
**本文引用的文件**   
- [repostiory.go](file://internal/das-config-server/store/repostiory.go)
- [acq_repository.go](file://internal/das-config-server/store/acq_repository.go)
- [store.go](file://internal/das-config-server/store/store.go)
- [store_acq.go](file://internal/das-config-server/store/store_acq.go)
- [database.go](file://internal/das-config-server/store/database/database.go)
- [equipment_repository.go](file://internal/das-config-server/store/database/equipment_repository.go)
- [region_repository.go](file://internal/das-config-server/store/database/region_repository.go)
- [database_acq.go](file://internal/das-config-server/store/database_acq/database_acq.go)
- [acq_cch_repository.go](file://internal/das-config-server/store/database_acq/acq_cch_repository.go)
- [acq_node_repository.go](file://internal/das-config-server/store/database_acq/acq_node_repository.go)
- [acq_yx_repository.go](file://internal/das-config-server/store/database_acq/acq_yx_repository.go)
- [acq_yk_repository.go](file://internal/das-config-server/store/database_acq/acq_yk_repository.go)
- [repository.go](file://internal/das-dispatch-server/store/repository.go)
- [switch_equipment_status_repository.go](file://internal/das-dispatch-server/store/database/switch_equipment_status_repository.go)
- [feeder_impedance_repository.go](file://internal/das-dispatch-server/store/database/feeder_impedance_repository.go)
- [balance_output_repository.go](file://internal/das-dispatch-server/store/database/balance_output_repository.go)
- [REPOWIKI.md](file://REPOWIKI.md)
</cite>

## 目录
1. [引言](#引言)
2. [项目结构](#项目结构)
3. [核心组件](#核心组件)
4. [架构总览](#架构总览)
5. [详细组件分析](#详细组件分析)
6. [依赖关系分析](#依赖关系分析)
7. [性能考量](#性能考量)
8. [故障排查指南](#故障排查指南)
9. [结论](#结论)
10. [附录](#附录)

## 引言
本文件系统化梳理 DAS-Go 系统中 Repository 层的设计与实现，聚焦以下目标：
- 明确 Repository 层的职责边界与数据访问抽象，实现业务逻辑与持久化细节解耦
- 文档化接口定义与实现类组织方式，覆盖 CRUD、分页、条件查询与批量操作
- 说明事务管理机制（本地事务），并给出可扩展到分布式事务的建议
- 总结软删除、审计日志与权限控制等数据访问增强点的落地方式
- 提供单元测试方法与 Mock 策略
- 给出性能优化建议，包括避免 N+1 查询与批量操作优化

## 项目结构
DAS-Go 采用微服务分层架构，Repository 层位于 store 包下，按“接口定义 + 工厂方法 + GORM 实现”的模式组织。以 das-config-server 为例：
- 接口集中定义于 store 包下的 repository 接口文件
- 工厂接口 Factory/AcqFactory 暴露各领域 Repository 的获取方法
- 具体实现位于 database 或 database_acq 子包中，基于 GORM 完成 SQL 构建与执行

```mermaid
graph TB
subgraph "配置中心服务(das-config-server)"
IF["接口定义<br/>repostiory.go / acq_repository.go"]
FAC["工厂接口<br/>store.go / store_acq.go"]
IMPL["GORM实现<br/>database/*.go / database_acq/*.go"]
DB["数据库实例<br/>GetRDSFactory()"]
end
IF --> FAC
FAC --> IMPL
IMPL --> DB
```

图表来源
- [repostiory.go:1-788](file://internal/das-config-server/store/repostiory.go#L1-L788)
- [acq_repository.go:1-181](file://internal/das-config-server/store/acq_repository.go#L1-L181)
- [store.go:1-39](file://internal/das-config-server/store/store.go#L1-L39)
- [store_acq.go:1-35](file://internal/das-config-server/store/store_acq.go#L1-L35)
- [database.go:1-268](file://internal/das-config-server/store/database/database.go#L1-L268)

章节来源
- [REPOWIKI.md:1396-1408](file://REPOWIKI.md#L1396-L1408)

## 核心组件
- 接口定义
  - 主库领域接口：设备、区域、站、馈线、SCADA点表、告警统计等，统一在 repository 接口文件中声明
  - 采集库接口：YX/YC/YK/DD/RTU/Channel/Node/SysTable 等采集相关实体接口
- 工厂接口
  - Factory：返回主库各领域 Repository 实例
  - AcqFactory：返回采集库各领域 Repository 实例
- 实现类
  - 通过 datastore 持有 *gorm.DB，使用 WithTransaction 封装事务
  - 每个 Repository 实现类由 NewXxxRepository(ds) 构造，内部持有 db 指针

章节来源
- [repostiory.go:78-788](file://internal/das-config-server/store/repostiory.go#L78-L788)
- [acq_repository.go:17-181](file://internal/das-config-server/store/acq_repository.go#L17-L181)
- [store.go:9-39](file://internal/das-config-server/store/store.go#L9-L39)
- [store_acq.go:9-35](file://internal/das-config-server/store/store_acq.go#L9-L35)
- [database.go:13-65](file://internal/das-config-server/store/database/database.go#L13-L65)

## 架构总览
Repository 层整体调用链如下：Service → Factory → 具体 Repository 实现 → GORM → 数据库。

```mermaid
sequenceDiagram
participant S as "Service"
participant F as "Factory/AcqFactory"
participant R as "具体Repository实现"
participant DB as "GORM/DB"
S->>F : 获取某领域Repository
F-->>S : 返回Repository实例
S->>R : 调用CRUD/分页/批量等方法
R->>DB : 构建SQL并执行
DB-->>R : 返回结果/错误
R-->>S : 返回业务结果
```

图表来源
- [store.go:9-39](file://internal/das-config-server/store/store.go#L9-L39)
- [store_acq.go:9-35](file://internal/das-config-server/store/store_acq.go#L9-L35)
- [database.go:67-268](file://internal/das-config-server/store/database/database.go#L67-L268)

## 详细组件分析

### 设备仓储（EquipmentRepository）
- 职责边界
  - 设备实体的增删改查、复杂条件查询、分页、批量创建/更新、导出列表、关联查询等
- 关键能力
  - 分页查询：支持多字段动态条件、排序、总数统计
  - 条件查询：按站点、馈线、区域、类型、关键词等组合过滤
  - 批量操作：批量新增、批量保存或更新（含事务）
  - 复杂关联：左连接父设备、类型字典表，按需 Select/Omit 大字段
- 典型流程（分页查询）

```mermaid
flowchart TD
Start(["进入 PageOneNoParent"]) --> BuildQuery["构建基础查询<br/>Select + Joins + Where"]
BuildQuery --> AddConditions["拼接动态条件<br/>类型/区域/关键词等"]
AddConditions --> CountTotal["Count 统计总数"]
CountTotal --> LimitOffset["Limit/Offset 分页"]
LimitOffset --> ScanResult["Scan 映射到 VO"]
ScanResult --> Return(["返回结果与总数"])
```

图表来源
- [equipment_repository.go:317-411](file://internal/das-config-server/store/database/equipment_repository.go#L317-L411)

章节来源
- [repostiory.go:87-132](file://internal/das-config-server/store/repostiory.go#L87-L132)
- [equipment_repository.go:317-411](file://internal/das-config-server/store/database/equipment_repository.go#L317-L411)
- [equipment_repository.go:586-627](file://internal/das-config-server/store/database/equipment_repository.go#L586-L627)

### 区域仓储（RegionRepository）
- 职责边界
  - 区域的增删改查、分页、模糊匹配、全量列表
- 典型流程（分页查询）

```mermaid
flowchart TD
Start(["进入 Region.Page"]) --> BaseQ["Model + Where(可选)"]
BaseQ --> Total["Count 总数"]
Total --> Paged["Limit/Offset 分页"]
Paged --> Order["Order by mrid desc"]
Order --> Find["Find 列表"]
Find --> Return(["返回列表与总数"])
```

图表来源
- [region_repository.go:143-161](file://internal/das-config-server/store/database/region_repository.go#L143-L161)

章节来源
- [repostiory.go:180-190](file://internal/das-config-server/store/repostiory.go#L180-L190)
- [region_repository.go:143-161](file://internal/das-config-server/store/database/region_repository.go#L143-L161)

### 采集仓储（Acq* 系列）
- 职责边界
  - YX/YC/YK/DD/RTU/Channel/Node/SysTable 等采集对象的数据访问
- 典型能力
  - 分页、批量新增/更新、级联删除、前缀批量更新、按 RTU 聚合查询
- 示例：通道仓储（AcqCchRepository）

```mermaid
classDiagram
class AcqCchRepository {
+Add(context, channel) bool
+Update(context, channel) bool
+Delete(context, id) bool
+Page(context, dto) (list,total,error)
+BatchCreateOrUpdate(context, list) bool
}
class acqCchRepository {
-db : gorm.DB
+ListAll(context) []*TacqCch
+NoPageAcqInfo(context, dto) []*AcqOnlineVO
+BatchCreateOrUpdate(context, list) (bool,error)
}
AcqCchRepository <|.. acqCchRepository : "实现"
```

图表来源
- [acq_repository.go:161-173](file://internal/das-config-server/store/acq_repository.go#L161-L173)
- [acq_cch_repository.go:1-93](file://internal/das-config-server/store/database_acq/acq_cch_repository.go#L1-L93)

章节来源
- [acq_repository.go:17-181](file://internal/das-config-server/store/acq_repository.go#L17-L181)
- [acq_cch_repository.go:1-93](file://internal/das-config-server/store/database_acq/acq_cch_repository.go#L1-L93)

### 调度服务仓储（das-dispatch-server）
- 职责边界
  - 主动平衡配置、控制记录、输入输出、管理记录、仿真日志、开关状态、馈线阻抗等
- 特点
  - 接口以 context.Context 为主，强调可测试性与可取消性
  - 常见模式：按区域ID/运行状态筛选、批量保存或更新、最新记录查询

章节来源
- [repository.go:1-201](file://internal/das-dispatch-server/store/repository.go#L1-L201)
- [switch_equipment_status_repository.go:1-47](file://internal/das-dispatch-server/store/database/switch_equipment_status_repository.go#L1-L47)
- [feeder_impedance_repository.go:1-40](file://internal/das-dispatch-server/store/database/feeder_impedance_repository.go#L1-L40)
- [balance_output_repository.go:1-42](file://internal/das-dispatch-server/store/database/balance_output_repository.go#L1-L42)

## 依赖关系分析
- 耦合与内聚
  - 接口与实现分离良好，通过 Factory 注入，降低 Service 对实现的直接依赖
  - 同一领域 Repository 高内聚，跨领域依赖通过 Service 编排
- 外部依赖
  - GORM 作为 ORM 框架；部分仓库使用 gormutil 工具进行分页参数计算
- 潜在循环依赖
  - 当前未见循环导入；若新增跨领域查询，建议在 Service 层协调而非 Repository 互相引用

```mermaid
graph LR
SVC["Service层"] --> IF["Repository接口"]
IF --> FAC["Factory/AcqFactory"]
FAC --> IMP["GORM实现"]
IMP --> GORM["GORM/DB"]
```

图表来源
- [store.go:9-39](file://internal/das-config-server/store/store.go#L9-L39)
- [store_acq.go:9-35](file://internal/das-config-server/store/store_acq.go#L9-L35)
- [database.go:67-268](file://internal/das-config-server/store/database/database.go#L67-L268)

章节来源
- [store.go:9-39](file://internal/das-config-server/store/store.go#L9-L39)
- [store_acq.go:9-35](file://internal/das-config-server/store/store_acq.go#L9-L35)

## 性能考量
- 避免 N+1 查询
  - 使用 JOIN 一次性拉取关联数据，如设备分页查询中左连接父设备与类型字典表
  - 对只读场景使用 Omit 排除大字段，减少网络传输
- 批量操作优化
  - 批量新增/更新使用事务包裹，减少往返次数
  - 批量前缀更新、批量删除等专用方法，避免逐条处理
- 分页与索引
  - 合理设置 Limit/Offset，配合 where 条件与排序字段建立索引
  - 先 Count 再分页，注意大数据集下 Count 成本，必要时使用近似计数或缓存
- 查询裁剪
  - 仅 Select 必要字段，避免 SELECT *
  - 对高频查询建立视图或物化结果（结合缓存）

章节来源
- [equipment_repository.go:317-411](file://internal/das-config-server/store/database/equipment_repository.go#L317-L411)
- [equipment_repository.go:586-627](file://internal/das-config-server/store/database/equipment_repository.go#L586-L627)
- [acq_yx_repository.go:33-46](file://internal/das-config-server/store/database_acq/acq_yx_repository.go#L33-L46)
- [acq_yk_repository.go:88-111](file://internal/das-config-server/store/database_acq/acq_yk_repository.go#L88-L111)

## 故障排查指南
- 事务回滚与异常恢复
  - 批量写入时捕获 panic 并 Rollback，确保一致性
- 常见错误定位
  - 检查 Where 条件是否遗漏导致空结果或性能问题
  - 确认分页参数 Limit/Offset 是否正确计算
  - 关注大字段（object_case、ledger_case）是否被误选
- 调试建议
  - 开启 GORM 日志打印最终 SQL
  - 针对慢查询使用 EXPLAIN 分析执行计划

章节来源
- [equipment_repository.go:610-627](file://internal/das-config-server/store/database/equipment_repository.go#L610-L627)
- [acq_cch_repository.go:81-93](file://internal/das-config-server/store/database_acq/acq_cch_repository.go#L81-L93)

## 结论
DAS-Go 的 Repository 层通过清晰的接口定义、统一的工厂注入与 GORM 实现，实现了数据访问抽象与业务解耦。其分页、条件查询与批量操作模式成熟，具备较好的扩展性与可维护性。建议在后续演进中持续强化事务边界、完善审计与权限增强，并结合监控与压测持续优化性能。

## 附录

### 事务管理机制
- 本地事务
  - 通过 datastore.WithTransaction 封装事务上下文，传入函数内可复用同一事务
  - 批量写操作在仓库内部也可自行 Begin/Commit/Rollback
- 分布式事务建议
  - 跨库/跨服务场景可采用 Saga/TCC 或消息驱动的最终一致性方案
  - 将补偿逻辑下沉至 Service 层编排，Repository 保持单一资源事务语义

章节来源
- [database.go:59-65](file://internal/das-config-server/store/database/database.go#L59-L65)
- [database_acq.go:59-65](file://internal/das-config-server/store/database_acq/database_acq.go#L59-L65)

### 分页查询、条件查询与批量操作模式
- 分页查询
  - 标准模式：Count 总数 + Limit/Offset 分页 + Order 排序
- 条件查询
  - 动态拼接 Where 条件，支持 IN、LIKE、等于、范围等
- 批量操作
  - 批量新增/更新/删除，优先使用批量 API 并在事务中执行

章节来源
- [region_repository.go:143-161](file://internal/das-config-server/store/database/region_repository.go#L143-L161)
- [acq_yx_repository.go:33-46](file://internal/das-config-server/store/database_acq/acq_yx_repository.go#L33-L46)
- [acq_yk_repository.go:88-111](file://internal/das-config-server/store/database_acq/acq_yk_repository.go#L88-L111)

### 软删除、审计日志与权限控制
- 软删除
  - 可在模型层增加 is_deleted 字段，Repository 层默认追加 WHERE is_deleted = false
- 审计日志
  - 在 Save/Update/Delete 前后记录操作人、时间、变更快照（可落库或入消息队列）
- 权限控制
  - 在 Repository 层根据上下文注入用户角色/区域权限，自动附加过滤条件（如 station_mrid/subregion_mrid）

[本节为通用实践建议，不直接分析具体文件]

### 单元测试方法与 Mock 策略
- 推荐策略
  - 使用 gomock 或 testify/mock 生成 Repository 接口的 Mock
  - 针对复杂查询，使用 sqlmock 验证 SQL 行为
  - 对事务路径，使用 mock 的 Expect/Run 断言事务提交/回滚
- 用例设计
  - 正常路径：成功插入/更新/删除/分页
  - 异常路径：数据库错误、约束冲突、空结果
  - 边界路径：空列表、超大分页、非法参数

[本节为通用实践建议，不直接分析具体文件]