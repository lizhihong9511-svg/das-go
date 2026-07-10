# 计算点配置API

<cite>
**本文引用的文件**   
- [calculation_controller.go](file://internal/das-config-server/controller/scada/calculation_controller.go)
- [calculation_service.go](file://internal/das-config-server/service/scada/calculation_service.go)
- [calculation_repository.go](file://internal/das-config-server/store/database/calculation_repository.go)
- [scada_dto.go](file://internal/das-config-server/api/scada_api/scada_dto.go)
- [scada_vo.go](file://internal/das-config-server/api/scada_api/scada_vo.go)
- [expression_utils.go](file://internal/das-config-server/utils/expression_utils.go)
- [cron_util.go](file://internal/das-config-server/utils/cron_util.go)
</cite>

## 目录
1. [简介](#简介)
2. [项目结构](#项目结构)
3. [核心组件](#核心组件)
4. [架构总览](#架构总览)
5. [详细接口说明](#详细接口说明)
6. [依赖关系分析](#依赖关系分析)
7. [表达式语法与变量引用](#表达式语法与变量引用)
8. [计算周期与调度](#计算周期与调度)
9. [性能调优建议](#性能调优建议)
10. [调试与排错指南](#调试与排错指南)
11. [最佳实践与示例](#最佳实践与示例)
12. [结论](#结论)

## 简介
本文件为 SCADA 计算点配置的 API 文档，覆盖计算点的定义、管理、表达式校验、描述解析、分页查询等能力。重点包括：
- HTTP 方法与 URL 模式
- 请求/响应结构与参数说明
- 表达式语法、变量引用与函数库使用约定
- 计算结果存储与关联（遥测/遥信/定值/逻辑计算点）
- 复杂计算场景、性能调优与调试工具使用
- 配置示例与最佳实践

## 项目结构
计算点相关代码采用分层组织：
- Controller 层：负责路由注册、参数绑定与统一响应封装
- Service 层：业务编排、表达式校验、描述解析、联动删除报警配置、发布系统表变更
- Repository 层：数据访问，包含分页、批量保存/更新、按条件过滤与多表关联查询
- API DTO/VO：请求与响应对象定义
- Utils：表达式解析与 Cron 转换工具

```mermaid
graph TB
Client["客户端"] --> Ctrl["计算点控制器<br/>controller/scada/calculation_controller.go"]
Ctrl --> Svc["计算点服务<br/>service/scada/calculation_service.go"]
Svc --> Repo["计算点仓储<br/>store/database/calculation_repository.go"]
Svc --> UtilExpr["表达式工具<br/>utils/expression_utils.go"]
Svc --> UtilCron["Cron工具<br/>utils/cron_util.go"]
Repo --> DB["数据库(t_calculation, t_base_equipment, t_base_station)"]
```

图表来源
- [calculation_controller.go:26-41](file://internal/das-config-server/controller/scada/calculation_controller.go#L26-L41)
- [calculation_service.go:14-24](file://internal/das-config-server/service/scada/calculation_service.go#L14-L24)
- [calculation_repository.go:17-23](file://internal/das-config-server/store/database/calculation_repository.go#L17-L23)
- [expression_utils.go:1-139](file://internal/das-config-server/utils/expression_utils.go#L1-139)
- [cron_util.go:1-158](file://internal/das-config-server/utils/cron_util.go#L1-158)

章节来源
- [calculation_controller.go:26-41](file://internal/das-config-server/controller/scada/calculation_controller.go#L26-L41)
- [calculation_service.go:14-24](file://internal/das-config-server/service/scada/calculation_service.go#L14-L24)
- [calculation_repository.go:17-23](file://internal/das-config-server/store/database/calculation_repository.go#L17-L23)

## 核心组件
- 控制器：提供 RESTful 路由，统一错误处理与分页元信息返回
- 服务：实现表达式校验、描述替换、CRUD 流程、与报警配置联动清理、系统表发布
- 仓储：实现分页、批量保存/更新、按设备/厂站/关键字/类型过滤、按 mrid 列表查询
- DTO/VO：定义分页查询、表达式校验、表达式描述、计算点页面展示等结构
- 工具：表达式语法检查、括号匹配、变量提取；秒/分钟到 Cron 表达式转换

章节来源
- [calculation_controller.go:26-41](file://internal/das-config-server/controller/scada/calculation_controller.go#L26-L41)
- [calculation_service.go:47-75](file://internal/das-config-server/service/scada/calculation_service.go#L47-L75)
- [calculation_repository.go:60-117](file://internal/das-config-server/store/database/calculation_repository.go#L60-L117)
- [scada_dto.go:212-293](file://internal/das-config-server/api/scada_api/scada_dto.go#L212-L293)
- [scada_vo.go:184-206](file://internal/das-config-server/api/scada_api/scada_vo.go#L184-L206)
- [expression_utils.go:1-139](file://internal/das-config-server/utils/expression_utils.go#L1-139)
- [cron_util.go:1-158](file://internal/das-config-server/utils/cron_util.go#L1-158)

## 架构总览
计算点配置在配置服务中完成，通过仓储持久化至数据库，并在增删改后发布系统表变更事件，供其他模块订阅刷新缓存或热加载。

```mermaid
sequenceDiagram
participant C as "客户端"
participant R as "路由/控制器"
participant S as "计算点服务"
participant U as "表达式工具"
participant D as "仓储/数据库"
C->>R : POST /config/calculation/check {expression}
R->>S : Check(expression)
S->>U : CheckIfExpression()/CheckBrackets()
U-->>S : bool
S-->>R : {valid}
R-->>C : Response{code,data,msg}
C->>R : POST /config/calculation/add {TCalculation}
R->>S : Add(TCalculation)
S->>D : Create
D-->>S : ok
S-->>R : true
R-->>C : Response{code,data,msg}
```

图表来源
- [calculation_controller.go:98-110](file://internal/das-config-server/controller/scada/calculation_controller.go#L98-L110)
- [calculation_service.go:47-75](file://internal/das-config-server/service/scada/calculation_service.go#L47-L75)
- [calculation_repository.go:179-185](file://internal/das-config-server/store/database/calculation_repository.go#L179-L185)
- [expression_utils.go:8-46](file://internal/das-config-server/utils/expression_utils.go#L8-L46)

## 详细接口说明
以下接口均位于前缀 /config/calculation 下，统一返回格式见“响应格式”。

### 通用分页查询
- 方法：GET
- URL：/config/calculation/page
- 查询参数（Query）：
  - page: 页号
  - rows: 每页条数
  - stationMrid: 所属厂站
  - mridType: 结果类型(1数字量/2模拟量)
  - evalType: 计算类型(0表达式;1凝露点;2双遥信)
  - keyword: 关键字(点名/描述模糊匹配)
  - equipmentMrid/equipmentMrids/equipmentMridList: 设备筛选
  - enabledFlag: 启用标志
  - feederMrid/radioAreaMrid: 馈线/台区筛选
- 响应体：分页列表 + meta(total, hasNext, pageState)

章节来源
- [calculation_controller.go:256-277](file://internal/das-config-server/controller/scada/calculation_controller.go#L256-L277)
- [calculation_service.go:145-160](file://internal/das-config-server/service/scada/calculation_service.go#L145-L160)
- [calculation_repository.go:208-278](file://internal/das-config-server/store/database/calculation_repository.go#L208-L278)
- [scada_dto.go:260-287](file://internal/das-config-server/api/scada_api/scada_dto.go#L260-L287)
- [scada_vo.go:184-206](file://internal/das-config-server/api/scada_api/scada_vo.go#L184-L206)

### 数字量计算点分页
- 方法：GET
- URL：/config/calculation/selectDigitalPage
- 查询参数（Query）：同通用分页，支持 evalTypes 列表
- 响应体：分页列表 + meta

章节来源
- [calculation_controller.go:43-64](file://internal/das-config-server/controller/scada/calculation_controller.go#L43-L64)
- [calculation_service.go:34-41](file://internal/das-config-server/service/scada/calculation_service.go#L34-L41)
- [calculation_repository.go:118-170](file://internal/das-config-server/store/database/calculation_repository.go#L118-L170)
- [scada_dto.go:212-221](file://internal/das-config-server/api/scada_api/scada_dto.go#L212-L221)

### 计算点分页（含设备维度）
- 方法：GET
- URL：/config/calculation/selectPointPage
- 查询参数（Query）：支持单个 equipmentMrid 或多个 equipmentMrids
- 响应体：分页列表 + meta

章节来源
- [calculation_controller.go:66-87](file://internal/das-config-server/controller/scada/calculation_controller.go#L66-L87)
- [calculation_service.go:161-179](file://internal/das-config-server/service/scada/calculation_service.go#L161-L179)

### 表达式校验
- 方法：POST
- URL：/config/calculation/check
- 请求体（JSON）：
  - expression: 表达式字符串
  - type: 表达式类型（可选）
- 响应体：布尔值表示是否合法

章节来源
- [calculation_controller.go:89-110](file://internal/das-config-server/controller/scada/calculation_controller.go#L89-L110)
- [calculation_service.go:47-75](file://internal/das-config-server/service/scada/calculation_service.go#L47-L75)
- [expression_utils.go:8-46](file://internal/das-config-server/utils/expression_utils.go#L8-L46)
- [scada_dto.go:255-258](file://internal/das-config-server/api/scada_api/scada_dto.go#L255-L258)

### 新增计算点
- 方法：POST
- URL：/config/calculation/add
- 请求体（JSON）：计算点实体字段（参考 VO 字段）
- 响应体：操作结果

章节来源
- [calculation_controller.go:112-133](file://internal/das-config-server/controller/scada/calculation_controller.go#L112-L133)
- [calculation_service.go:77-87](file://internal/das-config-server/service/scada/calculation_service.go#L77-L87)
- [calculation_repository.go:179-185](file://internal/das-config-server/store/database/calculation_repository.go#L179-L185)
- [scada_vo.go:184-206](file://internal/das-config-server/api/scada_api/scada_vo.go#L184-L206)

### 更新计算点
- 方法：PATCH
- URL：/config/calculation/update
- 请求体（JSON）：计算点实体字段（需包含 mrid）
- 行为：若 mridType 变化，会清理对应报警配置；成功后发布系统表变更

章节来源
- [calculation_controller.go:135-156](file://internal/das-config-server/controller/scada/calculation_controller.go#L135-L156)
- [calculation_service.go:89-113](file://internal/das-config-server/service/scada/calculation_service.go#L89-L113)
- [calculation_repository.go:187-193](file://internal/das-config-server/store/database/calculation_repository.go#L187-L193)

### 删除计算点
- 方法：DELETE
- URL：/config/calculation/delete
- 查询参数：mrid
- 行为：同时清理对应的报警配置并发布系统表变更

章节来源
- [calculation_controller.go:158-179](file://internal/das-config-server/controller/scada/calculation_controller.go#L158-L179)
- [calculation_service.go:114-126](file://internal/das-config-server/service/scada/calculation_service.go#L114-L126)
- [calculation_repository.go:194-200](file://internal/das-config-server/store/database/calculation_repository.go#L194-L200)

### 批量删除计算点
- 方法：POST
- URL：/config/calculation/batchDelete
- 请求体（JSON）：mrids（逗号分隔的字符串）
- 行为：批量删除并清理报警配置、发布系统表变更

章节来源
- [calculation_controller.go:181-202](file://internal/das-config-server/controller/scada/calculation_controller.go#L181-L202)
- [calculation_service.go:127-144](file://internal/das-config-server/service/scada/calculation_service.go#L127-L144)
- [calculation_repository.go:201-207](file://internal/das-config-server/store/database/calculation_repository.go#L201-L207)

### 根据 mrid 获取计算点
- 方法：GET
- URL：/config/calculation/{mrid}
- 路径参数：mrid
- 响应体：计算点详情

章节来源
- [calculation_controller.go:204-225](file://internal/das-config-server/controller/scada/calculation_controller.go#L204-L225)
- [calculation_repository.go:172-178](file://internal/das-config-server/store/database/calculation_repository.go#L172-L178)

### 根据 mrid 列表获取计算点
- 方法：POST
- URL：/config/calculation/findByMridLists
- 请求体（JSON）：mrids（逗号分隔的字符串）
- 响应体：计算点列表

章节来源
- [calculation_controller.go:227-254](file://internal/das-config-server/controller/scada/calculation_controller.go#L227-L254)
- [calculation_service.go:26-28](file://internal/das-config-server/service/scada/calculation_service.go#L26-L28)
- [calculation_repository.go:25-31](file://internal/das-config-server/store/database/calculation_repository.go#L25-L31)

### 根据 mrid 获取单条（兼容旧接口）
- 方法：POST
- URL：/config/calculation/findByMrid
- 请求体（JSON）：mrid（字符串）
- 响应体：计算点详情

章节来源
- [calculation_controller.go:302-323](file://internal/das-config-server/controller/scada/calculation_controller.go#L302-L323)
- [calculation_service.go:248-250](file://internal/das-config-server/service/scada/calculation_service.go#L248-L250)
- [calculation_repository.go:279-296](file://internal/das-config-server/store/database/calculation_repository.go#L279-L296)

### 获取表达式描述（将变量替换为可读名称）
- 方法：POST
- URL：/config/calculation/getExprDesc
- 请求体（JSON）：expr（表达式字符串）
- 响应体：替换后的表达式描述字符串

章节来源
- [calculation_controller.go:279-300](file://internal/das-config-server/controller/scada/calculation_controller.go#L279-L300)
- [calculation_service.go:180-247](file://internal/das-config-server/service/scada/calculation_service.go#L180-L247)
- [scada_dto.go:289-292](file://internal/das-config-server/api/scada_api/scada_dto.go#L289-L292)

### 响应格式
所有接口统一返回结构如下：
- code: 业务错误码
- data: 数据体（具体接口不同）
- msg: 对外展示信息
- meta: 分页元信息（pageState, total, hasNext）

章节来源
- [scada_vo.go:184-206](file://internal/das-config-server/api/scada_api/scada_vo.go#L184-L206)

## 依赖关系分析
- 控制器依赖服务接口，服务注入仓储与系统表发布能力
- 仓储直接操作数据库，使用 GORM 进行分页与条件查询
- 服务在表达式校验时调用表达式工具，在描述解析时调用各点服务以替换变量名为描述文本
- 增删改后触发系统表发布，通知下游刷新

```mermaid
classDiagram
class CalculationController {
+InstallScadaCalculationRouter(router)
+SelectDigitalPage(ctx)
+SelectPointPage(ctx)
+Check(ctx)
+Add(ctx)
+Update(ctx)
+Delete(ctx)
+BatchDelete(ctx)
+GetById(ctx)
+FindByMridLists(ctx)
+Page(ctx)
+GetExprDesc(ctx)
+FindByMrid(ctx)
}
class CalculationService {
+GetByMrids(set)
+SaveOrUpdateBatch(list)
+SelectDigitalPage(ctx,dto)
+GetOneById(ctx,mrid)
+Check(ctx,dto)
+Add(ctx,calc)
+Update(ctx,calc)
+Delete(ctx,mrid)
+BatchDelete(ctx,mrids)
+Page(ctx,dto)
+SelectPointPage(ctx,dto)
+GetExprDesc(ctx,expr)
+FindByMrid(ctx,mrid)
}
class CalculationRepository {
+GetByMrids(set)
+SaveOrUpdateBatch(list)
+PageQuery(ctx,page,rows,keyword,station,equipment,evalTypes)
+SelectDigitalPage(ctx,dto)
+GetOneById(ctx,mrid)
+Add(ctx,calc)
+Update(ctx,calc)
+Delete(ctx,mrid)
+BatchDelete(ctx,list)
+Page(ctx,dto)
+FindByMrid(ctx,mrid)
}
CalculationController --> CalculationService : "调用"
CalculationService --> CalculationRepository : "数据访问"
```

图表来源
- [calculation_controller.go:26-41](file://internal/das-config-server/controller/scada/calculation_controller.go#L26-L41)
- [calculation_service.go:14-24](file://internal/das-config-server/service/scada/calculation_service.go#L14-L24)
- [calculation_repository.go:17-23](file://internal/das-config-server/store/database/calculation_repository.go#L17-L23)

章节来源
- [calculation_controller.go:26-41](file://internal/das-config-server/controller/scada/calculation_controller.go#L26-L41)
- [calculation_service.go:14-24](file://internal/das-config-server/service/scada/calculation_service.go#L14-L24)
- [calculation_repository.go:17-23](file://internal/das-config-server/store/database/calculation_repository.go#L17-L23)

## 表达式语法与变量引用
- 基本语法
  - 支持常规数学运算与括号
  - 支持 if-else 分支表达式，形如 if(...){} else {}
  - 支持方括号作为参数占位符，用于动态参数注入
- 变量引用
  - 变量以“类型:mrid”形式引用，例如：
    - t_dt_yx:mrid（遥信点）
    - t_dt_yc:mrid（遥测点）
    - t_dt_calc:mrid（逻辑计算点）
    - t_dt_dd:mrid（定值点）
- 函数库
  - 当前未暴露内置函数库，表达式以运算符与变量为主
- 校验与描述
  - 校验：区分 if-else 与普通表达式，分别进行结构检查与括号匹配
  - 描述：getExprDesc 会将变量名替换为对应点的 description，便于前端展示

```mermaid
flowchart TD
Start(["输入表达式"]) --> DetectIF["检测是否包含if/else"]
DetectIF --> |是| IfPath["if-else结构校验"]
DetectIF --> |否| NormalPath["普通表达式校验"]
IfPath --> IfValid{"结构有效?"}
IfValid --> |否| ReturnFalse["返回不合法"]
IfValid --> |是| ReplaceParams["提取方括号参数并替换为数值"]
NormalPath --> ReplaceParams
ReplaceParams --> Brackets["检查括号匹配"]
Brackets --> Valid{"匹配成功?"}
Valid --> |否| ReturnFalse
Valid --> |是| ReturnTrue["返回合法"]
```

图表来源
- [calculation_service.go:47-75](file://internal/das-config-server/service/scada/calculation_service.go#L47-L75)
- [expression_utils.go:8-46](file://internal/das-config-server/utils/expression_utils.go#L8-L46)
- [expression_utils.go:96-111](file://internal/das-config-server/utils/expression_utils.go#L96-L111)

章节来源
- [calculation_service.go:47-75](file://internal/das-config-server/service/scada/calculation_service.go#L47-L75)
- [expression_utils.go:8-46](file://internal/das-config-server/utils/expression_utils.go#L8-L46)
- [expression_utils.go:96-111](file://internal/das-config-server/utils/expression_utils.go#L96-L111)
- [calculation_service.go:180-247](file://internal/das-config-server/service/scada/calculation_service.go#L180-L247)

## 计算周期与调度
- 计算周期
  - period（秒）：控制计算触发频率
  - savePeriod（分钟）：控制结果存盘间隔
- Cron 生成
  - 提供工具将分钟或秒转换为 Cron 表达式（6段式，带秒），支持秒级/分钟级/小时级/天级
- 调度策略
  - 实际调度器未在计算点配置服务中实现，通常由外部任务框架读取 period/savePeriod 并执行

章节来源
- [scada_vo.go:184-206](file://internal/das-config-server/api/scada_api/scada_vo.go#L184-L206)
- [cron_util.go:19-66](file://internal/das-config-server/utils/cron_util.go#L19-L66)
- [cron_util.go:68-157](file://internal/das-config-server/utils/cron_util.go#L68-L157)

## 性能调优建议
- 分页与索引
  - 分页查询已对 name/mrid/设备/厂站/类型等条件进行过滤，建议在常用过滤字段建立索引
- 批量写入
  - 支持 SaveOrUpdateBatch，使用 ON CONFLICT 实现幂等写入，批次大小默认 200，可按吞吐调整
- 表达式复杂度
  - 避免过深嵌套与过多变量引用，必要时拆分为多级逻辑计算点
- 描述解析开销
  - getExprDesc 会多次查询点描述，建议前端缓存或使用批量查询接口减少往返

章节来源
- [calculation_repository.go:33-53](file://internal/das-config-server/store/database/calculation_repository.go#L33-L53)
- [calculation_repository.go:60-117](file://internal/das-config-server/store/database/calculation_repository.go#L60-L117)
- [calculation_service.go:180-247](file://internal/das-config-server/service/scada/calculation_service.go#L180-L247)

## 调试与排错指南
- 表达式校验失败
  - 检查 if-else 结构是否符合 if(...){} else {} 范式
  - 检查括号是否匹配，方括号参数是否正确
- 变量替换为空
  - 确认变量引用格式“类型:mrid”正确
  - 确保被引用的点存在且 description 非空
- 删除/更新异常
  - 更新时需保证 mrid 存在；类型变更会清理对应报警配置
  - 删除会级联清理报警配置并触发系统表发布

章节来源
- [calculation_service.go:89-113](file://internal/das-config-server/service/scada/calculation_service.go#L89-L113)
- [calculation_service.go:114-126](file://internal/das-config-server/service/scada/calculation_service.go#L114-L126)
- [calculation_service.go:180-247](file://internal/das-config-server/service/scada/calculation_service.go#L180-L247)

## 最佳实践与示例
- 命名与描述
  - 为每个计算点填写清晰的 name 与 description，便于 getExprDesc 输出可读表达式
- 表达式设计
  - 优先使用简单表达式组合，复杂逻辑拆分为多级计算点
  - 合理使用 if-else 表达分支，避免深层嵌套
- 周期与存盘
  - period 不宜过小，避免高频计算造成压力
  - savePeriod 设置为 0 表示不存盘，按需开启统计与极值功能
- 批量操作
  - 使用批量接口进行导入/更新，注意 mrid 唯一性与冲突处理
- 典型场景
  - 功率聚合：多个遥测点相加求和
  - 凝露点计算：基于温度与湿度计算露点
  - 双遥信逻辑：两个遥信状态组合判定

[本节为概念性指导，无需源码引用]

## 结论
计算点配置 API 提供了完整的 CRUD、表达式校验与描述解析能力，并通过系统表发布机制与其他模块解耦。结合合理的表达式设计与周期设置，可在保障性能的同时满足复杂的 SCADA 计算需求。