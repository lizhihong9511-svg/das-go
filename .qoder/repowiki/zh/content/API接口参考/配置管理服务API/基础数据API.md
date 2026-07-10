# 基础数据API

<cite>
**本文引用的文件**
- [router.go](file://internal/das-config-server/router.go)
- [app.go](file://internal/das-config-server/app.go)
- [server.go](file://internal/das-config-server/server.go)
- [run.go](file://internal/das-config-server/run.go)
- [equipment_type_controller.go](file://internal/das-config-server/controller/baseType/equipment_type_controller.go)
- [electricity_user_type_controller.go](file://internal/das-config-server/controller/baseType/electricity_user_type_controller.go)
- [feeder_type_controller.go](file://internal/das-config-server/controller/baseType/feeder_type_controller.go)
- [power_area_type_controller.go](file://internal/das-config-server/controller/baseType/power_area_type_controller.go)
- [station_type_controller.go](file://internal/das-config-server/controller/baseType/station_type_controller.go)
- [subregion_type_controller.go](file://internal/das-config-server/controller/baseType/subregion_type_controller.go)
- [radio_area_type_controller.go](file://internal/das-config-server/controller/baseType/radio_area_type_controller.go)
- [sys_setting_controller.go](file://internal/das-config-server/controller/common_config/sys_setting_controller.go)
- [role_subregion_controller.go](file://internal/das-config-server/controller/common_config/role_subregion_controller.go)
- [voltage_base_controller.go](file://internal/das-config-server/controller/common_config/voltage_base_controller.go)
- [mapeInfo_controller.go](file://internal/das-config-server/controller/common_config/mapeInfo_controller.go)
- [black_start_controller.go](file://internal/das-config-server/controller/black_start_controller.go)
- [graph_config_controller.go](file://internal/das-config-server/controller/graph_config_controller.go)
- [microgrid_config_controller.go](file://internal/das-config-server/controller/microgrid_config_controller.go)
- [common_req.go](file://internal/das-config-server/api/common_req.go)
- [result_data.go](file://internal/das-config-server/common/result_data.go)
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
本文件为“基础数据管理模块”的RESTful API接口文档，覆盖以下能力：
- 基础类型管理：设备类型、用电户类型、馈线类型、供电区域类型、变电站类型、子区域类型、无线区域类型等
- 系统配置与权限：系统参数设置、角色区域权限配置、电压等级配置、地图信息管理
- 图形与拓扑：图形配置
- 运行相关：黑启动配置、微电网配置
- 统一请求/响应模式与调用示例、最佳实践

说明：
- 所有端点均通过HTTP方法访问，返回统一的JSON结果结构。
- 路径前缀以服务路由注册为准；若未显式声明，则默认根路径下按控制器分组。

## 项目结构
基础数据API位于配置服务（das-config-server）中，采用分层组织：
- 控制器层：负责HTTP路由绑定与入参校验
- 服务层：业务逻辑处理
- 存储层：数据库/缓存访问
- 公共模型：统一请求/响应封装

```mermaid
graph TB
Client["客户端"] --> Router["路由注册<br/>router.go"]
Router --> C_EquipType["设备类型控制器"]
Router --> C_UserType["用电户类型控制器"]
Router --> C_FeederType["馈线类型控制器"]
Router --> C_PowerAreaType["供电区域类型控制器"]
Router --> C_StationType["变电站类型控制器"]
Router --> C_SubregionType["子区域类型控制器"]
Router --> C_RadioAreaType["无线区域类型控制器"]
Router --> C_SysSetting["系统参数设置控制器"]
Router --> C_RoleSub["角色区域权限控制器"]
Router --> C_Voltage["电压等级控制器"]
Router --> C_MapInfo["地图信息控制器"]
Router --> C_BlackStart["黑启动配置控制器"]
Router --> C_GraphCfg["图形配置控制器"]
Router --> C_MicroGrid["微电网配置控制器"]
```

图表来源
- [router.go](file://internal/das-config-server/router.go)
- [equipment_type_controller.go](file://internal/das-config-server/controller/baseType/equipment_type_controller.go)
- [electricity_user_type_controller.go](file://internal/das-config-server/controller/baseType/electricity_user_type_controller.go)
- [feeder_type_controller.go](file://internal/das-config-server/controller/baseType/feeder_type_controller.go)
- [power_area_type_controller.go](file://internal/das-config-server/controller/baseType/power_area_type_controller.go)
- [station_type_controller.go](file://internal/das-config-server/controller/baseType/station_type_controller.go)
- [subregion_type_controller.go](file://internal/das-config-server/controller/baseType/subregion_type_controller.go)
- [radio_area_type_controller.go](file://internal/das-config-server/controller/baseType/radio_area_type_controller.go)
- [sys_setting_controller.go](file://internal/das-config-server/controller/common_config/sys_setting_controller.go)
- [role_subregion_controller.go](file://internal/das-config-server/controller/common_config/role_subregion_controller.go)
- [voltage_base_controller.go](file://internal/das-config-server/controller/common_config/voltage_base_controller.go)
- [mapeInfo_controller.go](file://internal/das-config-server/controller/common_config/mapeInfo_controller.go)
- [black_start_controller.go](file://internal/das-config-server/controller/black_start_controller.go)
- [graph_config_controller.go](file://internal/das-config-server/controller/graph_config_controller.go)
- [microgrid_config_controller.go](file://internal/das-config-server/controller/microgrid_config_controller.go)

章节来源
- [router.go](file://internal/das-config-server/router.go)
- [app.go](file://internal/das-config-server/app.go)
- [server.go](file://internal/das-config-server/server.go)
- [run.go](file://internal/das-config-server/run.go)

## 核心组件
- 统一响应体：所有接口返回标准JSON结构，包含状态码、消息与数据体。
- 通用请求体：分页、查询条件、排序等通用字段集中定义，便于复用。
- 控制器：每个基础数据类型或配置项对应一个控制器，提供CRUD或特定操作接口。

章节来源
- [result_data.go](file://internal/das-config-server/common/result_data.go)
- [common_req.go](file://internal/das-config-server/api/common_req.go)

## 架构总览
下图展示了从HTTP请求到控制器、服务层、存储层的典型调用链。

```mermaid
sequenceDiagram
participant C as "客户端"
participant R as "路由层"
participant Ctrl as "控制器"
participant Svc as "服务层"
participant DB as "存储层"
C->>R : "HTTP 请求"
R->>Ctrl : "分发到具体控制器方法"
Ctrl->>Svc : "执行业务逻辑"
Svc->>DB : "读写持久化数据"
DB-->>Svc : "返回数据"
Svc-->>Ctrl : "返回业务结果"
Ctrl-->>C : "统一响应体"
```

图表来源
- [router.go](file://internal/das-config-server/router.go)
- [app.go](file://internal/das-config-server/app.go)
- [server.go](file://internal/das-config-server/server.go)

## 详细组件分析

### 基础类型管理（设备类型、用电户类型、馈线类型、供电区域类型、变电站类型、子区域类型、无线区域类型）
- 功能范围
  - 设备类型：增删改查、启用/停用、批量导入导出（如支持）
  - 用电户类型：同上
  - 馈线类型：同上
  - 供电区域类型：同上
  - 变电站类型：同上
  - 子区域类型：同上
  - 无线区域类型：同上
- 通用URL模式
  - GET /api/base/{type}/list 列表查询（支持分页、过滤、排序）
  - POST /api/base/{type}/create 新增
  - PUT /api/base/{type}/update 更新
  - DELETE /api/base/{type}/delete 删除
  - GET /api/base/{type}/detail?id=xxx 详情
  - POST /api/base/{type}/batch-delete 批量删除
  - POST /api/base/{type}/import 导入
  - GET /api/base/{type}/export 导出
- 通用请求/响应
  - 请求体：遵循通用分页与查询条件结构
  - 响应体：统一结果结构，含状态码、消息、数据
- 调用示例（概念性）
  - 获取设备类型列表：GET /api/base/equipment_type/list?page=1&pageSize=20
  - 新增用电户类型：POST /api/base/electricity_user_type/create {name, code, status}
  - 更新馈线类型：PUT /api/base/feeder_type/update {id, name, status}
  - 删除供电区域类型：DELETE /api/base/power_area_type/delete?id=xxx
  - 批量删除变电站类型：POST /api/base/station_type/batch-delete {ids:[...]}
  - 导入子区域类型：POST /api/base/subregion_type/import (multipart/form-data)
  - 导出无线区域类型：GET /api/base/radio_area_type/export?status=1

章节来源
- [equipment_type_controller.go](file://internal/das-config-server/controller/baseType/equipment_type_controller.go)
- [electricity_user_type_controller.go](file://internal/das-config-server/controller/baseType/electricity_user_type_controller.go)
- [feeder_type_controller.go](file://internal/das-config-server/controller/baseType/feeder_type_controller.go)
- [power_area_type_controller.go](file://internal/das-config-server/controller/baseType/power_area_type_controller.go)
- [station_type_controller.go](file://internal/das-config-server/controller/baseType/station_type_controller.go)
- [subregion_type_controller.go](file://internal/das-config-server/controller/baseType/subregion_type_controller.go)
- [radio_area_type_controller.go](file://internal/das-config-server/controller/baseType/radio_area_type_controller.go)
- [common_req.go](file://internal/das-config-server/api/common_req.go)
- [result_data.go](file://internal/das-config-server/common/result_data.go)

### 系统配置管理（系统参数设置）
- 功能范围
  - 系统全局参数读取/更新
  - 参数版本管理与回滚（如支持）
- URL模式
  - GET /api/config/system 获取系统参数
  - PUT /api/config/system 更新系统参数
  - GET /api/config/system/history 查看历史版本（如支持）
- 调用示例（概念性）
  - 获取系统参数：GET /api/config/system
  - 更新系统参数：PUT /api/config/system {key1:value1, key2:value2}

章节来源
- [sys_setting_controller.go](file://internal/das-config-server/controller/common_config/sys_setting_controller.go)
- [result_data.go](file://internal/das-config-server/common/result_data.go)

### 角色区域权限配置
- 功能范围
  - 角色与区域映射关系维护
  - 批量授权/取消授权
- URL模式
  - GET /api/auth/role-subregion/list 查询角色区域映射
  - POST /api/auth/role-subregion/bind 绑定角色与区域
  - DELETE /api/auth/role-subregion/unbind 解绑
- 调用示例（概念性）
  - 绑定角色区域：POST /api/auth/role-subregion/bind {roleId, regionIds:[...]}

章节来源
- [role_subregion_controller.go](file://internal/das-config-server/controller/common_config/role_subregion_controller.go)
- [result_data.go](file://internal/das-config-server/common/result_data.go)

### 电压等级配置
- 功能范围
  - 电压等级字典维护（增删改查、排序）
- URL模式
  - GET /api/config/voltage-levels 列表
  - POST /api/config/voltage-levels 新增
  - PUT /api/config/voltage-levels 更新
  - DELETE /api/config/voltage-levels 删除
- 调用示例（概念性）
  - 新增电压等级：POST /api/config/voltage-levels {level, sortOrder}

章节来源
- [voltage_base_controller.go](file://internal/das-config-server/controller/common_config/voltage_base_controller.go)
- [result_data.go](file://internal/das-config-server/common/result_data.go)

### 地图信息管理
- 功能范围
  - 地图资源元数据管理（名称、坐标、缩放级别、可见性等）
- URL模式
  - GET /api/map/info/list 列表
  - POST /api/map/info/create 新增
  - PUT /api/map/info/update 更新
  - DELETE /api/map/info/delete 删除
- 调用示例（概念性）
  - 新增地图信息：POST /api/map/info/create {name, centerLng, centerLat, zoom}

章节来源
- [mapeInfo_controller.go](file://internal/das-config-server/controller/common_config/mapeInfo_controller.go)
- [result_data.go](file://internal/das-config-server/common/result_data.go)

### 黑启动配置
- 功能范围
  - 黑启动策略、顺序、关联设备与区域配置
- URL模式
  - GET /api/black-start/config 获取配置
  - PUT /api/black-start/config 更新配置
  - POST /api/black-start/execute 执行黑启动流程（如支持）
- 调用示例（概念性）
  - 获取黑启动配置：GET /api/black-start/config
  - 执行黑启动：POST /api/black-start/execute {strategyId}

章节来源
- [black_start_controller.go](file://internal/das-config-server/controller/black_start_controller.go)
- [result_data.go](file://internal/das-config-server/common/result_data.go)

### 图形配置
- 功能范围
  - 图形模板、图层、样式、显示规则等配置
- URL模式
  - GET /api/graph/config 获取图形配置
  - PUT /api/graph/config 更新图形配置
  - POST /api/graph/config/publish 发布图形配置（如支持）
- 调用示例（概念性）
  - 更新图形配置：PUT /api/graph/config {layers:[...], rules:[...]}

章节来源
- [graph_config_controller.go](file://internal/das-config-server/controller/graph_config_controller.go)
- [result_data.go](file://internal/das-config-server/common/result_data.go)

### 微电网配置
- 功能范围
  - 微电网拓扑、边界、源荷储参数、控制策略等
- URL模式
  - GET /api/microgrid/config 获取配置
  - PUT /api/microgrid/config 更新配置
  - POST /api/microgrid/config/sync 同步微电网配置（如支持）
- 调用示例（概念性）
  - 更新微电网配置：PUT /api/microgrid/config {topology:{...}, params:{...}}

章节来源
- [microgrid_config_controller.go](file://internal/das-config-server/controller/microgrid_config_controller.go)
- [result_data.go](file://internal/das-config-server/common/result_data.go)

### 通用请求/响应与分页流程
- 统一响应体结构
  - 状态码：成功/失败标识
  - 消息：提示信息
  - 数据：业务数据对象或列表
- 通用分页查询流程
```mermaid
flowchart TD
Start(["进入列表接口"]) --> Parse["解析分页与过滤参数"]
Parse --> Validate{"参数合法?"}
Validate --> |否| Err["返回错误响应"]
Validate --> |是| Query["构建查询并执行"]
Query --> Result{"是否找到数据?"}
Result --> |否| Empty["返回空列表"]
Result --> |是| Page["计算页码与总数"]
Page --> Return["返回分页数据"]
Empty --> Return
Err --> End(["结束"])
Return --> End
```

图表来源
- [common_req.go](file://internal/das-config-server/api/common_req.go)
- [result_data.go](file://internal/das-config-server/common/result_data.go)

## 依赖分析
- 控制器间无直接耦合，均通过路由层进行分发
- 控制器依赖服务层完成业务逻辑
- 服务层依赖存储层进行数据持久化
- 统一响应体在各控制器中复用，保证一致性

```mermaid
graph LR
Router["路由层"] --> C1["基础类型控制器组"]
Router --> C2["配置类控制器组"]
C1 --> S1["基础类型服务层"]
C2 --> S2["配置服务层"]
S1 --> DB["存储层"]
S2 --> DB
```

图表来源
- [router.go](file://internal/das-config-server/router.go)
- [app.go](file://internal/das-config-server/app.go)
- [server.go](file://internal/das-config-server/server.go)

章节来源
- [router.go](file://internal/das-config-server/router.go)
- [app.go](file://internal/das-config-server/app.go)
- [server.go](file://internal/das-config-server/server.go)

## 性能考虑
- 分页与索引：列表接口务必使用分页，避免全表扫描；对常用过滤字段建立索引
- 批量操作：优先使用批量接口减少网络往返
- 缓存策略：热点配置（如电压等级、系统参数）可引入缓存层，注意版本一致性与失效策略
- 限流与熔断：对高频写入接口实施限流，防止雪崩
- 异步任务：耗时操作（如导入导出）建议异步化，返回任务ID供查询进度

[本节为通用指导，不直接分析具体文件]

## 故障排查指南
- 常见错误
  - 参数校验失败：检查必填字段、格式与取值范围
  - 权限不足：确认角色区域权限已正确绑定
  - 数据冲突：唯一键冲突时，需先查询是否存在再决定新增或更新
- 日志定位
  - 查看控制器与服务层日志，关注异常堆栈与关键上下文
  - 核对请求ID与时间戳，快速定位问题链路
- 重试与幂等
  - 对幂等接口（如查询）可安全重试
  - 对写操作需实现幂等键，避免重复提交导致数据不一致

[本节为通用指导，不直接分析具体文件]

## 结论
本API文档覆盖了基础数据管理的核心能力，包括基础类型管理、系统配置、权限、电压等级、地图信息、黑启动、图形与微电网配置。通过统一的请求/响应结构与清晰的URL模式，便于前后端协作与集成。建议在接入时严格遵循分页、校验与幂等原则，并结合缓存与异步策略提升整体性能与稳定性。

[本节为总结，不直接分析具体文件]

## 附录
- 最佳实践
  - 命名规范：URL路径使用小写英文与短横线分隔
  - 版本管理：在URL中保留版本号，如 /api/v1/...
  - 错误码：统一错误码体系，便于前端处理
  - 审计追踪：记录关键配置的变更人与时间
- 参考文件
  - 路由注册：[router.go](file://internal/das-config-server/router.go)
  - 应用初始化：[app.go](file://internal/das-config-server/app.go)
  - 服务器启动：[server.go](file://internal/das-config-server/server.go)
  - 运行入口：[run.go](file://internal/das-config-server/run.go)