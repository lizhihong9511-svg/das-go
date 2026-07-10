# 配置管理服务API

<cite>
**本文引用的文件**   
- [main.go](file://cmd/das-config-server/main.go)
- [router.go](file://internal/das-config-server/router.go)
- [docs.go](file://api-doc/swagger/das-config-server/docs.go)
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
本文件为 DAS-Go 配置管理服务的 RESTful API 文档，聚焦设备管理、SCADA 数据采集与配置、告警配置、基础数据维护等能力。文档基于服务路由注册与 Swagger 生成产物进行整理，提供统一的响应格式、错误码规范、Swagger 使用方式与测试建议。

## 项目结构
配置管理服务采用 Gin 作为 HTTP 框架，通过集中式路由初始化函数将各业务控制器挂载到网关；同时集成链路追踪中间件与 Swagger 文档访问入口。

```mermaid
graph TB
A["进程入口<br/>cmd/das-config-server/main.go"] --> B["应用启动<br/>internal/das-config-server/app.go"]
B --> C["HTTP 服务器<br/>internal/das-config-server/server.go"]
C --> D["路由与中间件初始化<br/>internal/das-config-server/router.go"]
D --> E["业务控制器组<br/>controller/*"]
D --> F["Swagger 文档访问<br/>/swagger/*any"]
```

图表来源
- [main.go:1-16](file://cmd/das-config-server/main.go#L1-L16)
- [router.go:29-132](file://internal/das-config-server/router.go#L29-L132)

章节来源
- [main.go:1-16](file://cmd/das-config-server/main.go#L1-L16)
- [router.go:29-132](file://internal/das-config-server/router.go#L29-L132)

## 核心组件
- 路由与中间件
  - 统一安装链路追踪、请求上下文 TokenId 设置等中间件
  - 集中注册设备、站端、区域、馈线、台区、用户、电网区、图模、微网、黑启动、SCADA、基础类型、通用告警、智能告警规则、统计、导入导出、查询、控制、采集等模块路由
- Swagger 文档
  - 提供 /swagger/*any 访问入口，便于在线调试与客户端生成
- 统一响应与错误
  - 未匹配路由返回“页面不存在”错误
  - 所有接口遵循统一的 Response 包装结构（包含 code、msg、data、meta）

章节来源
- [router.go:115-132](file://internal/das-config-server/router.go#L115-L132)

## 架构总览
下图展示从请求进入至控制器处理的总体流程，以及 Swagger 文档的访问路径。

```mermaid
sequenceDiagram
participant Client as "客户端"
participant Gin as "Gin 引擎"
participant MW as "中间件(链路追踪/TokenId)"
participant Router as "路由分发"
participant Ctrl as "业务控制器"
participant SW as "Swagger 处理器"
Client->>Gin : HTTP 请求
Gin->>MW : 执行中间件
MW-->>Gin : 继续处理
alt 访问 /swagger/*any
Gin->>SW : 转发到 Swagger 处理器
SW-->>Client : 返回文档或 UI
else 业务接口
Gin->>Router : 按路径与方法分派
Router->>Ctrl : 调用对应控制器方法
Ctrl-->>Gin : 返回统一响应体
Gin-->>Client : JSON 响应
end
```

图表来源
- [router.go:115-132](file://internal/das-config-server/router.go#L115-L132)

## 详细接口说明

### 统一响应格式
- 响应体结构
  - code: 整数，业务错误码
  - msg: 字符串，对外展示信息
  - data: 任意对象，业务数据
  - meta: 分页元信息（可选），包含 total、hasNext、pageState 等字段
- 分页元信息
  - total: 总数
  - hasNext: 是否有下一页
  - pageState: 特定数据库游标（如 Cassandra）

章节来源
- [docs.go:480-519](file://api-doc/swagger/das-config-server/docs.go#L480-L519)

### 认证与授权
- 当前路由层已注入 TokenId 设置中间件，用于在请求上下文中携带标识
- 具体鉴权策略由上层中间件或控制器实现，本文档不展开细节

章节来源
- [router.go:115-123](file://internal/das-config-server/router.go#L115-L123)

### 错误码规范
- 未找到路由：返回“页面不存在”错误
- 其他业务错误码定义请参考系统内错误码常量与统一响应中的 code 字段

章节来源
- [router.go:125-128](file://internal/das-config-server/router.go#L125-L128)

### 设备管理接口
- 删除设备
  - 方法: GET
  - 路径: /equipment/delete
  - 描述: 根据 mrid 删除设备
  - 请求参数: 见下方“设备台账查询条件”中 mrid 相关字段（以实际控制器为准）
  - 响应: 统一 Response，data 为空对象
- 一次设备分页查询
  - 方法: POST
  - 路径: /equipment/pageOne
  - 描述: 根据条件分页查询一次设备
  - 请求体: EquipmentReq（见下）
  - 响应: 统一 Response，data 为 EquipmentVO 数组，meta 包含分页信息
- 二次设备分页查询
  - 方法: POST
  - 路径: /equipment/pageSecond
  - 描述: 根据条件分页查询二次设备
  - 请求体: EquipmentReq（见下）
  - 响应: 统一 Response，data 为 EquipmentVO 数组，meta 包含分页信息

设备台账查询条件（EquipmentReq）
- equipment_type: 所属设备类型（整数）
- equipment_small_type: 设备小类（整数）
- equipment_types: 设备集合（整数数组）
- feeder_mrid: 所属馈线（字符串）
- keyword: 关键字（字符串）
- pageNo: 页号（整数）
- pageSize: 页大小（整数）
- parent_mrid: 所属父设备（字符串）
- radio_area_mrid: 所属台区（字符串）
- sn_id: SN 编码（字符串）
- station_mrid: 所属厂站（字符串）
- subregion_mrid: 所属子区域（字符串）

设备台账实体（EquipmentVO）
- 关键字段包括：mrid、name、description、stationMrid、feederMrid、radioAreaMrid、subregionMrid、parentMrid、equipmentType、equipmentSmalltype、snID、ip、model、manufacturer、productionDate、productionNum、assetID、phyassetID、active、operationStatus、operationTime、downTime、pathName、pathAliasName、aliasName、voltageLevelMrid、voltageBaseMrid、regionMrid、powerAreaMrid、powerGridMrid、powerGridUnitMrid、electricityUserMrid、professionType、aggregate、convergenceModel、objectCase、objectCaseFlag、ledgerCase、ledgerCaseFlag、fwCheckFlag、fwMrid、rtuMrid、bayMrid、cabinetMrid、esn、chipSerialNum、mainTransformerID、superiorUnitEquipID、positionX、positionY、manageUnit、madein、systemType、createdAt、updatedAt 等

章节来源
- [docs.go:17-159](file://api-doc/swagger/das-config-server/docs.go#L17-L159)
- [docs.go:162-217](file://api-doc/swagger/das-config-server/docs.go#L162-L217)
- [docs.go:218-479](file://api-doc/swagger/das-config-server/docs.go#L218-L479)

### SCADA 数据采集与配置接口
- 路由注册
  - 类型与词表：scada.InstallScadaYcTypeRouter、InstallScadaYxTypeRouter、InstallScadaYkTypeRouter、InstallScadaYcGlossaryRouter、InstallScadaYxGlossaryRouter、InstallScadaYkGlossaryRouter
  - 遥测/遥信/遥控点：InstallScadaYcRouter、InstallScadaYxRouter、InstallScadaYkRouter
  - 报警关联：InstallScadaYcAlarmRouter、InstallScadaYxAlarmRouter、InstallCalculationYcAlarmRouter、InstallCalculationYxAlarmRouter
  - 配置与计算：InstallScadaSetRouter、InstallScadaDdRouter、InstallScadaCalculationRouter
- 说明
  - 上述路由均通过 controller/scada 下的控制器实现，具体方法与参数请以运行时生成的 Swagger 文档为准

章节来源
- [router.go:45-58](file://internal/das-config-server/router.go#L45-L58)

### 告警配置与管理接口
- 通用告警
  - InstallBasicAlarmRouter、InstallFrequentAlarmRouter、InstallHistoryAlarmRouter、InstallRingAlarmRouter、InstallStatisticAlarmRouter
- 智能告警规则
  - InstallIntelligentAlarmRuleRouter
- 说明
  - 以上路由位于 controller 包下，具体方法与参数请以运行时生成的 Swagger 文档为准

章节来源
- [router.go:78-83](file://internal/das-config-server/router.go#L78-L83)

### 基础数据维护接口
- 区域与层级
  - InstallStationRouter、InstallRegionRouter、InstallSubregionRouter、InstallFeederRouter、InstallRadioAreaRouter、InstallPowerAreaRouter、InstallElectricityUserRouter
- 基础类型
  - InstallSubregionTypeRouter、InstallStationTypeRouter、InstallFeederTypeRouter、InstallRadioAreaTypeRouter、InstallElectricityUserTypeRouter、InstallPowerAreaTypeRouter、InstallEquipmentClassRouter、InstallEquipmentTypeRouter、InstallEquipmentSmallTypeRouter
- 说明
  - 以上路由分别位于 controller 与 baseType 包下，具体方法与参数请以运行时生成的 Swagger 文档为准

章节来源
- [router.go:33-40](file://internal/das-config-server/router.go#L33-L40)
- [router.go:59-67](file://internal/das-config-server/router.go#L59-L67)

### 系统配置管理接口
- 公共配置
  - InstallAlarmLevelConfigRouter、InstallAlarmCategoryConfigRouter、InstallSysSettingConfigRouter、InstallMapInfoRouter、InstallRoleSubregionRouter、InstallAlarmTypeConfigRouter、InstallMridTypeRouter、InstallSysTableConfigRouter、InstallVoltageBaseRouter、InstallBuiltInRouter
- 说明
  - 以上路由位于 common_config 包下，具体方法与参数请以运行时生成的 Swagger 文档为准

章节来源
- [router.go:68-77](file://internal/das-config-server/router.go#L68-L77)

### 通用查询与导出接口
- 实时数据与统计
  - InstallRealtimeDataQueryRouter、InstallStatisticsRouter
- 约定加载与导出
  - InstallConventionLoadRouter、InstallExportDataRouter
- 监测与历史
  - InstallRadioAreaMonitorRouter、InstallFeederMonitoringRouter、InstallMicroNetworkRouter、InstallOperationMonitoringRouter、InstallHistoryDataRouter、InstallHistoryOperationRouter
- 说明
  - 以上路由位于 dataquery 与 controller 包下，具体方法与参数请以运行时生成的 Swagger 文档为准

章节来源
- [router.go:88-97](file://internal/das-config-server/router.go#L88-L97)

### 控制与采集接口
- 控制
  - InstallControlTestRouter、InstallRemoteControlRouter
- 采集
  - InstallAcqYxRouter、InstallAcqYcRouter、InstallAcqRtuRouter、InstallAcqYkRouter、InstallAcqSetRouter、InstallAcqDdRouter、InstallAcqChannelRouter、InstallAcqNodeRouter、InstallAcqProtocolRouter、InstallAcqSysTableRouter
- 说明
  - 以上路由位于 control 与 acq 包下，具体方法与参数请以运行时生成的 Swagger 文档为准

章节来源
- [router.go:98-111](file://internal/das-config-server/router.go#L98-L111)

## 依赖分析
- 外部依赖
  - Gin：HTTP 路由与中间件
  - swaggo/gin-swagger：Swagger 文档与 UI 托管
  - SkyAPM go2sky：分布式链路追踪
- 内部依赖
  - 各控制器分组通过 router.go 集中注册，形成松耦合的路由装配
  - 统一响应与错误处理通过 core.WriteResponse 输出

```mermaid
graph LR
Main["cmd/das-config-server/main.go"] --> App["internal/das-config-server/app.go"]
App --> Server["internal/das-config-server/server.go"]
Server --> Router["internal/das-config-server/router.go"]
Router --> CtlEqp["controller/equipment_*"]
Router --> CtlSta["controller/station_*"]
Router --> CtlReg["controller/region_*"]
Router --> CtlSub["controller/subregion_*"]
Router --> CtlFed["controller/feeder_*"]
Router --> CtlRad["controller/radio_area_*"]
Router --> CtlElec["controller/electricity_user_*"]
Router --> CtlPow["controller/power_area_*"]
Router --> CtlGraph["controller/graph_config_*"]
Router --> CtlMG["controller/microgrid_config_*"]
Router --> CtlPlan["controller/feeder_install_plan_*"]
Router --> CtlBS["controller/black_start_*"]
Router --> Scada["controller/scada/*"]
Router --> BaseType["controller/baseType/*"]
Router --> CommonCfg["controller/common_config/*"]
Router --> Alarm["controller/basic_alarm_*|frequent_alarm_*|history_alarm_*|ring_alarm_*|intelligent_alarm_rule_*|statistic_alarm_*"]
Router --> DataQ["controller/dataquery/*"]
Router --> Control["controller/control/*"]
Router --> Acq["controller/acq/*"]
```

图表来源
- [router.go:30-112](file://internal/das-config-server/router.go#L30-L112)

章节来源
- [router.go:30-112](file://internal/das-config-server/router.go#L30-L112)

## 性能考虑
- 链路追踪中间件会记录请求耗时与跨度，建议在压测时按需关闭或降低采样率
- 分页查询应合理设置 pageSize，避免一次性返回过多数据
- 对高频读接口可结合缓存层（如 Redis）提升吞吐

[本节为通用建议，无需代码引用]

## 故障排查指南
- 404 未匹配路由
  - 现象：返回“Page not found.”
  - 原因：请求路径未在路由表中注册
  - 处理：检查路径与方法是否正确，确认对应控制器是否已安装路由
- Swagger 无法访问
  - 现象：/swagger/*any 返回异常
  - 原因：文档未正确生成或未引入 gin-swagger 处理器
  - 处理：确认 main.go 的 swag 初始化注释与 router.go 的 /swagger/*any 注册存在

章节来源
- [router.go:125-130](file://internal/das-config-server/router.go#L125-L130)
- [main.go:12-15](file://cmd/das-config-server/main.go#L12-L15)

## 结论
配置管理服务通过集中式路由装配与统一响应格式，提供了覆盖设备、SCADA、告警、基础数据、查询与控制等全量能力。借助 Swagger 文档，开发者可快速定位接口契约并进行自动化测试与客户端生成。

[本节为总结性内容，无需代码引用]

## 附录

### Swagger 文档使用方法
- 访问地址
  - 本地开发：http://localhost:<端口>/swagger/index.html
  - 远程环境：替换域名与端口后访问相同路径
- 生成与更新
  - 在 cmd/das-config-server/main.go 中存在 swag 初始化注释，构建前执行 swag init 以重新生成 api-doc/swagger/das-config-server 下的文档
- 在线调试
  - 通过 Swagger UI 直接发起请求，查看请求体结构与响应示例

章节来源
- [router.go:129-130](file://internal/das-config-server/router.go#L129-L130)
- [main.go:12-15](file://cmd/das-config-server/main.go#L12-L15)

### API 测试最佳实践
- 使用统一响应断言
  - 校验 code 是否为成功码，msg 是否符合预期，data 与 meta 是否存在且结构正确
- 分页边界用例
  - 验证 pageNo=1、pageSize 极值、total 与 hasNext 的一致性
- 幂等与重复提交
  - 对删除与更新接口进行重复调用，确保结果一致且不产生副作用
- 错误场景
  - 构造缺失必填字段、非法枚举值、越界 ID 等输入，验证错误码与提示信息
- 自动化
  - 基于 Swagger 生成客户端 SDK 或 Postman 集合，纳入 CI 回归

[本节为通用建议，无需代码引用]