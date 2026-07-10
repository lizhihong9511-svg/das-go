# 遥测数据点API

<cite>
**本文引用的文件**   
- [scada_yc_controller.go](file://internal/das-config-server/controller/scada/scada_yc_controller.go)
- [scada_yc_service.go](file://internal/das-config-server/service/scada/scada_yc_service.go)
- [scada_dto.go](file://internal/das-config-server/api/scada_api/scada_dto.go)
- [scada_vo.go](file://internal/das-config-server/api/scada_api/scada_vo.go)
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
本文件为SCADA遥测(yc)数据点的API接口文档，覆盖以下能力：
- 遥测点配置管理：新增、更新、批量更新、删除、分页查询、按MRID查询等
- 批量属性更新：设备、类型、单位、存盘间隔、来源类型等字段选择性更新
- 批量部署与告警联动：批量更新遥测配置并同步采集前缀；支持开启/关闭遥测告警配置（含延时、抑制时长、关联标志、限值配置）
- 实时与历史数据访问：通过统一数据查询模块提供实时与历史遥测数据查询能力
- 数据质量与有效性：包含死区、工程系数、偏移量、绝对值、小数位等处理相关字段
- 越限告警触发：支持多级越限阈值配置与报警开关控制
- 错误处理与调用示例：给出常见错误码与请求示例路径

## 项目结构
遥测点配置相关代码位于配置服务中，采用Controller-Service-Repository分层：
- Controller层：定义HTTP路由与参数绑定
- Service层：业务编排、校验、事务与缓存/临时配置写入
- API DTO/VO：请求与响应数据结构定义

```mermaid
graph TB
Client["客户端"] --> Ctrl["scadaYcController<br/>路由: /config/scada/yc/*"]
Ctrl --> Svc["scadaYcService<br/>业务逻辑"]
Svc --> Repo["ScadaYcRepository<br/>持久化"]
Svc --> BaseSvc["BaseScadaService<br/>Redis临时配置"]
Svc --> AcqSvc["AcqYcService<br/>采集点前缀同步"]
```

图表来源
- [scada_yc_controller.go](file://internal/das-config-server/controller/scada/scada_yc_controller.go)
- [scada_yc_service.go](file://internal/das-config-server/service/scada/scada_yc_service.go)

章节来源
- [scada_yc_controller.go](file://internal/das-config-server/controller/scada/scada_yc_controller.go)
- [scada_yc_service.go](file://internal/das-config-server/service/scada/scada_yc_service.go)

## 核心组件
- scadaYcController：暴露REST接口，负责参数解析与结果封装
- scadaYcService：实现增删改查、批量更新、批量部署、告警联动、缓存标记等操作
- DTO/VO：
  - BatchUpdateYCDTO/BatchUpdateMarkYCDTO/BatchUpdateMarkYCAlarmDTO：批量更新与告警配置
  - YcPageVO：分页返回的遥测点视图对象
  - ScadaYxPageQueryDTO：分页查询条件（复用）

章节来源
- [scada_yc_controller.go](file://internal/das-config-server/controller/scada/scada_yc_controller.go)
- [scada_yc_service.go](file://internal/das-config-server/service/scada/scada_yc_service.go)
- [scada_dto.go](file://internal/das-config-server/api/scada_api/scada_dto.go)
- [scada_vo.go](file://internal/das-config-server/api/scada_api/scada_vo.go)

## 架构总览
遥测点配置管理的典型调用链如下：

```mermaid
sequenceDiagram
participant C as "客户端"
participant R as "路由组 /config/scada/yc"
participant Ctrl as "scadaYcController"
participant Svc as "scadaYcService"
participant Repo as "ScadaYcRepository"
participant Base as "BaseScadaService"
participant Acq as "AcqYcService"
C->>R : HTTP请求
R->>Ctrl : 分发到具体方法
Ctrl->>Svc : 调用业务方法
alt 新增/更新/删除
Svc->>Repo : 持久化操作
Svc->>Base : 写Redis临时配置标记
end
alt 批量部署且需更新前缀
Svc->>Acq : 批量更新采集点前缀
end
Svc-->>Ctrl : 返回结果
Ctrl-->>C : JSON响应
```

图表来源
- [scada_yc_controller.go](file://internal/das-config-server/controller/scada/scada_yc_controller.go)
- [scada_yc_service.go](file://internal/das-config-server/service/scada/scada_yc_service.go)

## 详细接口说明

### 通用约定
- 基础路径：/config/scada/yc
- 内容类型：application/json
- 响应格式：统一包装（成功时data为业务数据，失败时携带错误信息）

### 1. 新增遥测配置
- 方法：POST
- URL：/config/scada/yc/add
- 请求体：TScadaYc（参考模型定义）
- 行为：
  - 写入数据库
  - 写入Redis临时配置标记（新增）
- 响应：成功返回true或新增结果

章节来源
- [scada_yc_controller.go](file://internal/das-config-server/controller/scada/scada_yc_controller.go)
- [scada_yc_service.go](file://internal/das-config-server/service/scada/scada_yc_service.go)

### 2. 更新遥测配置
- 方法：PATCH
- URL：/config/scada/yc/update
- 请求体：TScadaYc
- 行为：
  - 更新数据库
  - 同步采集点信息（点名、前缀、描述）
  - 写入Redis临时配置标记（删除旧版本以便重新加载）
- 响应：成功返回true或更新结果

章节来源
- [scada_yc_controller.go](file://internal/das-config-server/controller/scada/scada_yc_controller.go)
- [scada_yc_service.go](file://internal/das-config-server/service/scada/scada_yc_service.go)

### 3. 批量更新部署（含采集前缀与告警联动）
- 方法：PATCH
- URL：/config/scada/yc/batchUpdateDeploy
- 请求体：BatchUpdateYCDTO
  - mridList：待更新的遥测点列表
  - yc：要更新的遥测配置片段
  - batchUpdateMarkYCDTO：勾选需要更新的字段开关
  - alarmSwitch：是否启用遥测告警配置
  - ycAlarm：遥测告警配置片段
  - batchUpdateMarkYCAlarmDTO：告警字段勾选开关
- 行为：
  - 若勾选markPrefix，则批量更新采集点前缀
  - 批量更新主表
  - 根据alarmSwitch：
    - 开启：对已存在记录执行更新，对不存在记录批量新增
    - 关闭：删除对应告警记录
  - 写入Redis临时配置标记（编辑）
- 响应：成功返回true

章节来源
- [scada_yc_controller.go](file://internal/das-config-server/controller/scada/scada_yc_controller.go)
- [scada_yc_service.go](file://internal/das-config-server/service/scada/scada_yc_service.go)
- [scada_dto.go](file://internal/das-config-server/api/scada_api/scada_dto.go)

### 4. 批量更新属性（选择性字段）
- 方法：PATCH
- URL：/config/scada/yc/batchUpdate
- 请求体：BatchUpdateYcAttr
  - mridList：目标点列表
  - equipmentMridIsModified/typeIsModified/savePeriodIsModified/unitIsModified/sourceTypeIsModified：字段修改开关
  - 对应字段值：equipmentMrid、type、savePeriod、unit、sourceType
- 行为：
  - 仅更新被标记为修改的字段
  - 限制source_type=0（采集点）
- 响应：成功返回true

章节来源
- [scada_yc_controller.go](file://internal/das-config-server/controller/scada/scada_yc_controller.go)
- [scada_yc_service.go](file://internal/das-config-server/service/scada/scada_yc_service.go)
- [scada_dto.go](file://internal/das-config-server/api/scada_api/scada_dto.go)

### 5. 删除遥测配置
- 方法：POST
- URL：/config/scada/yc/delete
- 请求体：{ "mrid": "字符串" }
- 行为：
  - 删除主表记录
  - 删除关联告警记录
  - 写入Redis临时配置标记（删除）
- 响应：成功返回true

章节来源
- [scada_yc_controller.go](file://internal/das-config-server/controller/scada/scada_yc_controller.go)
- [scada_yc_service.go](file://internal/das-config-server/service/scada/scada_yc_service.go)

### 6. 批量删除遥测配置
- 方法：POST
- URL：/config/scada/yc/batchDelete
- 请求体：{ "mrids": "逗号分隔的MRID字符串" }
- 行为：
  - 批量删除主表记录
  - 批量删除关联告警记录
  - 写入Redis临时配置标记（删除）
- 响应：成功返回true

章节来源
- [scada_yc_controller.go](file://internal/das-config-server/controller/scada/scada_yc_controller.go)
- [scada_yc_service.go](file://internal/das-config-server/service/scada/scada_yc_service.go)

### 7. 分页查询遥测配置
- 方法：GET
- URL：/config/scada/yc/page
- 查询参数：ScadaYxPageQueryDTO（page、rows、stationMrid、equipmentMrid、type、keyword等）
- 响应：分页数据列表与总数
- 返回项关键字段（节选）：
  - mrid、prefix、name、description
  - stationMrid、equipmentMrid、type、unit、modulus、offset、absoluteFlag、accuracy
  - dacDband（模拟量死区）、savePeriod、statisticsFlag、sourceType
  - unitText、firstTag、secondTag

章节来源
- [scada_yc_controller.go](file://internal/das-config-server/controller/scada/scada_yc_controller.go)
- [scada_vo.go](file://internal/das-config-server/api/scada_api/scada_vo.go)
- [scada_dto.go](file://internal/das-config-server/api/scada_api/scada_dto.go)

### 8. 根据MRID查询
- 方法：POST
- URL：/config/scada/yc/findByMrid
- 请求体：{ "mrid": "字符串" }
- 响应：单个遥测点详情（含设备信息）

章节来源
- [scada_yc_controller.go](file://internal/das-config-server/controller/scada/scada_yc_controller.go)
- [scada_yc_service.go](file://internal/das-config-server/service/scada/scada_yc_service.go)

### 9. 根据MRID列表查询
- 方法：POST
- URL：/config/scada/yc/findByMridLists
- 请求体：{ "mrids": "逗号分隔的MRID字符串" }
- 响应：遥测点列表

章节来源
- [scada_yc_controller.go](file://internal/das-config-server/controller/scada/scada_yc_controller.go)
- [scada_yc_service.go](file://internal/das-config-server/service/scada/scada_yc_service.go)

### 10. 实时遥测数据查询
- 说明：通过数据查询模块提供的实时数据接口获取当前值。该能力由独立的数据查询服务暴露，不在本控制器范围内。
- 建议：使用数据查询服务的实时数据接口，传入目标MRID列表与必要过滤条件。

章节来源
- [scada_yc_controller.go](file://internal/das-config-server/controller/scada/scada_yc_controller.go)

### 11. 历史遥测数据访问
- 说明：通过数据查询模块提供的历史数据接口获取时序数据。该能力由独立的数据查询服务暴露，不在本控制器范围内。
- 建议：使用数据查询服务的历史数据接口，传入时间范围、MRID列表与聚合策略。

章节来源
- [scada_yc_controller.go](file://internal/das-config-server/controller/scada/scada_yc_controller.go)

### 12. 批量操作接口汇总
- 批量更新部署：/config/scada/yc/batchUpdateDeploy（PATCH）
- 批量更新属性：/config/scada/yc/batchUpdate（PATCH）
- 批量删除：/config/scada/yc/batchDelete（POST）
- 批量查询：/config/scada/yc/findByMridLists（POST）

章节来源
- [scada_yc_controller.go](file://internal/das-config-server/controller/scada/scada_yc_controller.go)
- [scada_yc_service.go](file://internal/das-config-server/service/scada/scada_yc_service.go)

## 依赖分析
- 控制器依赖Service，Service依赖Repository与外部服务（采集服务、基础服务）
- 批量部署流程涉及采集点前缀同步与告警配置的增删改
- Redis用于临时配置标记，驱动后续任务重新加载配置

```mermaid
classDiagram
class ScadaYcController {
+Add()
+Update()
+BatchUpdateDeploy()
+BatchUpdate()
+Delete()
+BatchDelete()
+Page()
+FindByMrid()
+FindByMridLists()
}
class ScadaYcService {
+Add()
+Update()
+BatchUpdateDeploy()
+BatchUpdate()
+Delete()
+BatchDelete()
+Page()
+FindByMrid()
+FindByMridLists()
}
class Repository {
+Add()
+Update()
+BatchDelete()
+Page()
+FindByMrid()
+FindByMridLists()
}
class BaseScadaService {
+SetSaveOrUpdateTmpRedis()
+SetDelTmpRedis()
+SetStringSaveOrUpdateTmpRedis()
+SetStringDelTmpRedis()
}
class AcqYcService {
+BatchUpdateListAcqPointPrefix()
+UpdateAcqYc()
}
ScadaYcController --> ScadaYcService : "调用"
ScadaYcService --> Repository : "持久化"
ScadaYcService --> BaseScadaService : "写临时配置"
ScadaYcService --> AcqYcService : "同步采集点"
```

图表来源
- [scada_yc_controller.go](file://internal/das-config-server/controller/scada/scada_yc_controller.go)
- [scada_yc_service.go](file://internal/das-config-server/service/scada/scada_yc_service.go)

## 性能考虑
- 批量操作优先使用batchUpdateDeploy与batchUpdate，减少网络往返与重复校验
- 分页查询建议使用合理的page/rows组合，避免一次性拉取过多数据
- 批量更新时仅勾选需要变更的字段，降低无效更新开销
- 历史数据查询建议限定时间窗口与聚合粒度，避免全量扫描

## 故障排查指南
- 参数校验失败：检查请求体结构与必填字段，确保mridList非空、DTO完整
- 无更新生效：确认批量更新属性接口中至少一个“IsModified”开关为true
- 告警未生效：检查alarmSwitch与对应的告警DTO及勾选开关是否正确
- 采集前缀不同步：确认批量部署时markPrefix为true，且采集服务可用
- Redis临时配置未触发重载：检查临时配置写入是否成功，确认监听任务正常

章节来源
- [scada_yc_service.go](file://internal/das-config-server/service/scada/scada_yc_service.go)

## 结论
本API围绕遥测点配置的全生命周期管理，提供细粒度的批量更新与告警联动能力，并通过Redis临时配置机制保障配置热更新。结合数据查询模块，可实现从配置到实时/历史数据的端到端访问。

## 附录

### 关键DTO/VO字段说明（节选）
- BatchUpdateYCDTO
  - mridList：目标MRID列表
  - yc：遥测配置片段
  - batchUpdateMarkYCDTO：字段勾选开关（如markPrefix、markUnit、markAccuracy等）
  - alarmSwitch：是否启用遥测告警配置
  - ycAlarm：遥测告警配置片段
  - batchUpdateMarkYCAlarmDTO：告警字段勾选开关（如markAlarmDelay、markForbitTime、markJoinFlag、markLimit123HighLowCfg）
- BatchUpdateYcAttr
  - mridList：目标MRID列表
  - equipmentMridIsModified/typeIsModified/savePeriodIsModified/unitIsModified/sourceTypeIsModified：字段修改开关
  - equipmentMrid、type、savePeriod、unit、sourceType：对应字段值
- YcPageVO
  - mrid、prefix、name、description
  - stationMrid、equipmentMrid、type、unit、modulus、offset、absoluteFlag、accuracy
  - dacDband（模拟量死区）、savePeriod、statisticsFlag、sourceType
  - unitText、firstTag、secondTag

章节来源
- [scada_dto.go](file://internal/das-config-server/api/scada_api/scada_dto.go)
- [scada_vo.go](file://internal/das-config-server/api/scada_api/scada_vo.go)