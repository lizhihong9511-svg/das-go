# 遥信数据点API

<cite>
**本文引用的文件**   
- [scada_yx_controller.go](file://internal/das-config-server/controller/scada/scada_yx_controller.go)
- [scada_yx_alarm_controller.go](file://internal/das-config-server/controller/scada/scada_yx_alarm_controller.go)
- [scada_yx_type_controller.go](file://internal/das-config-server/controller/scada/scada_yx_type_controller.go)
- [scada_yx_glossary_controller.go](file://internal/das-config-server/controller/scada/scada_yx_glossary_controller.go)
- [realtime_data.go](file://internal/das-config-server/service/dataquery/realtime_data.go)
- [history_data.go](file://internal/das-config-server/controller/dataquery/history_data.go)
- [realtime_data_api.go](file://internal/das-config-server/api/dataquery_api/realtime_data.go)
- [history_api.go](file://internal/das-config-server/api/dataquery_api/history.go)
- [yxchangesignal.go](file://internal/das-fault-server/api/yxchangesignal.go)
- [consumers.go](file://internal/das-dispatch-server/mqhandler/consumer/consumers.go)
- [fault_basic_func.go](file://internal/das-fault-server/utils/fault_basic_func.go)
</cite>

## 目录
1. [简介](#简介)
2. [项目结构](#项目结构)
3. [核心组件](#核心组件)
4. [架构总览](#架构总览)
5. [详细接口说明](#详细接口说明)
6. [依赖关系分析](#依赖关系分析)
7. [性能与优化建议](#性能与优化建议)
8. [故障排查指南](#故障排查指南)
9. [结论](#结论)

## 简介
本文件面向SCADA遥信(yx)数据点的配置管理与查询能力，提供完整的HTTP API文档。内容覆盖：
- 遥信点配置管理（增删改查、批量操作）
- 遥信点类型与术语（多状态映射）管理
- 实时遥信状态查询与批量同步
- 历史变位记录与统计
- 事件过滤机制（防抖/抖动）与告警配置
- 调用示例与性能优化建议

## 项目结构
遥信相关API主要分布在配置服务的数据查询与配置控制器中，同时涉及遥信变更消息的订阅与处理链路。

```mermaid
graph TB
subgraph "配置服务"
C1["scada_yx_controller.go<br/>遥信点CRUD"]
C2["scada_yx_alarm_controller.go<br/>遥信告警配置"]
C3["scada_yx_type_controller.go<br/>遥信类型与术语"]
C4["scada_yx_glossary_controller.go<br/>术语维护入口"]
S1["realtime_data.go<br/>实时查询/批量同步/术语映射"]
H1["history_data.go<br/>历史统计接口"]
end
subgraph "调度/故障服务"
M1["consumers.go<br/>YXCHG消息消费"]
U1["fault_basic_func.go<br/>Redis存取/扫描"]
A1["yxchangesignal.go<br/>遥信变位消息模型"]
end
C1 --> S1
C2 --> S1
C3 --> S1
C4 --> S1
H1 --> S1
M1 --> U1
M1 --> A1
```

图表来源
- [scada_yx_controller.go:26-41](file://internal/das-config-server/controller/scada/scada_yx_controller.go#L26-L41)
- [scada_yx_alarm_controller.go:23-31](file://internal/das-config-server/controller/scada/scada_yx_alarm_controller.go#L23-L31)
- [scada_yx_type_controller.go:32-48](file://internal/das-config-server/controller/scada/scada_yx_type_controller.go#L32-L48)
- [scada_yx_glossary_controller.go:20-24](file://internal/das-config-server/controller/scada/scada_yx_glossary_controller.go#L20-L24)
- [realtime_data.go:241-285](file://internal/das-config-server/service/dataquery/realtime_data.go#L241-L285)
- [history_data.go:74-101](file://internal/das-config-server/controller/dataquery/history_data.go#L74-L101)
- [consumers.go:35-65](file://internal/das-dispatch-server/mqhandler/consumer/consumers.go#L35-L65)
- [fault_basic_func.go:308-328](file://internal/das-fault-server/utils/fault_basic_func.go#L308-L328)
- [yxchangesignal.go:10-27](file://internal/das-fault-server/api/yxchangesignal.go#L10-L27)

章节来源
- [scada_yx_controller.go:26-41](file://internal/das-config-server/controller/scada/scada_yx_controller.go#L26-L41)
- [scada_yx_alarm_controller.go:23-31](file://internal/das-config-server/controller/scada/scada_yx_alarm_controller.go#L23-L31)
- [scada_yx_type_controller.go:32-48](file://internal/das-config-server/controller/scada/scada_yx_type_controller.go#L32-L48)
- [scada_yx_glossary_controller.go:20-24](file://internal/das-config-server/controller/scada/scada_yx_glossary_controller.go#L20-L24)
- [realtime_data.go:241-285](file://internal/das-config-server/service/dataquery/realtime_data.go#L241-L285)
- [history_data.go:74-101](file://internal/das-config-server/controller/dataquery/history_data.go#L74-L101)
- [consumers.go:35-65](file://internal/das-dispatch-server/mqhandler/consumer/consumers.go#L35-L65)
- [fault_basic_func.go:308-328](file://internal/das-fault-server/utils/fault_basic_func.go#L308-L328)
- [yxchangesignal.go:10-27](file://internal/das-fault-server/api/yxchangesignal.go#L10-L27)

## 核心组件
- 遥信点配置控制器：提供新增、更新、删除、分页、按设备查询等能力
- 遥信告警配置控制器：提供遥信点告警规则的新增、修改、删除、按ID获取
- 遥信类型与术语控制器：提供类型与术语的增删改查、导入导出、列表与分页
- 实时数据查询服务：支持按条件分页/列表查询、批量同步、术语名称映射
- 历史数据查询控制器：提供遥信统计数据接口
- 遥信变更消息模型与消费者：定义YXCHG消息体并转发至MQTT

章节来源
- [scada_yx_controller.go:26-41](file://internal/das-config-server/controller/scada/scada_yx_controller.go#L26-L41)
- [scada_yx_alarm_controller.go:23-31](file://internal/das-config-server/controller/scada/scada_yx_alarm_controller.go#L23-L31)
- [scada_yx_type_controller.go:32-48](file://internal/das-config-server/controller/scada/scada_yx_type_controller.go#L32-L48)
- [realtime_data.go:286-409](file://internal/das-config-server/service/dataquery/realtime_data.go#L286-L409)
- [history_data.go:74-101](file://internal/das-config-server/controller/dataquery/history_data.go#L74-L101)
- [yxchangesignal.go:10-27](file://internal/das-fault-server/api/yxchangesignal.go#L10-L27)
- [consumers.go:35-65](file://internal/das-dispatch-server/mqhandler/consumer/consumers.go#L35-L65)

## 架构总览
遥信数据从采集侧以“YXCHG”消息进入系统，经调度服务消费后写入Redis缓存；配置服务对外暴露REST接口用于配置管理与查询；历史统计通过独立接口聚合计算。

```mermaid
sequenceDiagram
participant 采集 as "采集端"
participant MQ as "消息队列(RocketMQ)"
participant 调度 as "调度服务(consumers.go)"
participant Redis as "Redis缓存"
participant 配置 as "配置服务(realtime_data.go)"
participant 客户端 as "外部客户端"
采集->>MQ : 发布 YXCHG 消息
MQ-->>调度 : 推送 YXCHG 消息
调度->>Redis : 保存/更新遥信最新值(键前缀+MRID)
客户端->>配置 : GET /config/scada/yx/page 或 /common/dataquery/...
配置->>Redis : 批量读取实时值(HGETALL/HMGET)
配置-->>客户端 : 返回分页/列表结果(含术语映射)
```

图表来源
- [consumers.go:35-65](file://internal/das-dispatch-server/mqhandler/consumer/consumers.go#L35-L65)
- [fault_basic_func.go:308-328](file://internal/das-fault-server/utils/fault_basic_func.go#L308-L328)
- [realtime_data.go:286-409](file://internal/das-config-server/service/dataquery/realtime_data.go#L286-L409)
- [scada_yx_controller.go:26-41](file://internal/das-config-server/controller/scada/scada_yx_controller.go#L26-L41)

## 详细接口说明

### 一、遥信点配置管理
基础路径：/config/scada/yx

- 新增遥信点
  - 方法：POST
  - URL：/config/scada/yx/add
  - 请求体：TScadaYx对象
  - 响应：标准YfkResponse
  - 说明：新增一个遥信点配置项

- 更新遥信点
  - 方法：PATCH
  - URL：/config/scada/yx/update
  - 请求体：TScadaYx对象
  - 响应：标准YfkResponse

- 批量更新部署
  - 方法：PATCH
  - URL：/config/scada/yx/batchUpdateDeploy
  - 请求体：BatchUpdateYXDTO
  - 响应：标准YfkResponse

- 删除遥信点
  - 方法：POST
  - URL：/config/scada/yx/delete
  - 请求体：BatchDeleteMridsDTO（包含mrid列表）
  - 响应：标准YfkResponse

- 批量删除
  - 方法：POST
  - URL：/config/scada/yx/batchDelete
  - 请求体：BatchDeleteMridsDTO
  - 响应：标准YfkResponse

- 分页查询
  - 方法：GET
  - URL：/config/scada/yx/page
  - 查询参数：page, rows, stationMrid, bayMrids, equipmentMrids, types, keyword, sourceType
  - 响应：标准YfkResponse（带分页信息）

- 根据MRID查询
  - 方法：POST
  - URL：/config/scada/yx/findByMrid
  - 请求体：BatchDeleteMridsDTO（mrid列表）
  - 响应：标准YfkResponse

- 按设备查询列表
  - 方法：GET
  - URL：/config/scada/yx/queryList
  - 查询参数：equipmentMrid（必填）, type（可选）
  - 响应：标准YfkResponse

章节来源
- [scada_yx_controller.go:26-41](file://internal/das-config-server/controller/scada/scada_yx_controller.go#L26-L41)
- [scada_yx_controller.go:43-64](file://internal/das-config-server/controller/scada/scada_yx_controller.go#L43-L64)
- [scada_yx_controller.go:66-87](file://internal/das-config-server/controller/scada/scada_yx_controller.go#L66-L87)
- [scada_yx_controller.go:89-110](file://internal/das-config-server/controller/scada/scada_yx_controller.go#L89-L110)
- [scada_yx_controller.go:124-145](file://internal/das-config-server/controller/scada/scada_yx_controller.go#L124-L145)
- [scada_yx_controller.go:147-168](file://internal/das-config-server/controller/scada/scada_yx_controller.go#L147-L168)
- [scada_yx_controller.go:170-191](file://internal/das-config-server/controller/scada/scada_yx_controller.go#L170-L191)
- [scada_yx_controller.go:197-218](file://internal/das-config-server/controller/scada/scada_yx_controller.go#L197-L218)
- [scada_yx_controller.go:220-247](file://internal/das-config-server/controller/scada/scada_yx_controller.go#L220-L247)

### 二、遥信点告警配置管理
基础路径：/config/scada/yxAlarm

- 新增告警配置
  - 方法：POST
  - URL：/config/scada/yxAlarm/add
  - 请求体：TScadaYxAlarm对象
  - 响应：标准YfkResponse

- 修改告警配置
  - 方法：PATCH
  - URL：/config/scada/yxAlarm/update
  - 请求体：TScadaYxAlarm对象
  - 响应：标准YfkResponse

- 删除告警配置
  - 方法：POST
  - URL：/config/scada/yxAlarm/delete
  - 请求体：BatchDeleteMridsDTO
  - 响应：标准YfkResponse

- 批量删除告警配置
  - 方法：POST
  - URL：/config/scada/yxAlarm/batchDelete
  - 请求体：BatchDeleteMridsDTO
  - 响应：标准YfkResponse

- 按ID获取告警配置
  - 方法：POST
  - URL：/config/scada/yxAlarm/getById
  - 请求体：BatchDeleteMridsDTO（mrid字段）
  - 响应：标准YfkResponse

章节来源
- [scada_yx_alarm_controller.go:23-31](file://internal/das-config-server/controller/scada/scada_yx_alarm_controller.go#L23-L31)
- [scada_yx_alarm_controller.go:33-54](file://internal/das-config-server/controller/scada/scada_yx_alarm_controller.go#L33-L54)
- [scada_yx_alarm_controller.go:56-77](file://internal/das-config-server/controller/scada/scada_yx_alarm_controller.go#L56-L77)
- [scada_yx_alarm_controller.go:79-100](file://internal/das-config-server/controller/scada/scada_yx_alarm_controller.go#L79-L100)
- [scada_yx_alarm_controller.go:102-123](file://internal/das-config-server/controller/scada/scada_yx_alarm_controller.go#L102-L123)
- [scada_yx_alarm_controller.go:125-146](file://internal/das-config-server/controller/scada/scada_yx_alarm_controller.go#L125-L146)

### 三、遥信点类型与术语管理（多状态支持）
基础路径：/config/param/scadaYxType

- 新增类型
  - 方法：POST
  - URL：/config/param/scadaYxType/add
  - 请求体：TScadaYxType对象
  - 响应：标准YfkResponse

- 新增类型及术语
  - 方法：POST
  - URL：/config/param/scadaYxType/addTypeAndGlossary
  - 请求体：ScadaYxTypeDto（包含类型与术语集合）
  - 响应：标准YfkResponse

- 更新类型
  - 方法：PATCH
  - URL：/config/param/scadaYxType/update
  - 请求体：TScadaYxType对象
  - 响应：标准YfkResponse

- 更新类型及术语
  - 方法：POST
  - URL：/config/param/scadaYxType/updateTypeAndGlossary
  - 请求体：ScadaYxTypeDto
  - 响应：标准YfkResponse

- 删除类型
  - 方法：DELETE
  - URL：/config/param/scadaYxType/delete
  - 查询参数：id（必填）
  - 响应：标准YfkResponse

- 批量删除类型
  - 方法：POST
  - URL：/config/param/scadaYxType/batchDelete
  - 请求体：BatchDeleteMridsDTO（mridList）
  - 响应：标准YfkResponse

- 搜索术语
  - 方法：GET
  - URL：/config/param/scadaYxType/searchGlossary
  - 查询参数：id（必填）
  - 响应：标准YfkResponse

- 类型列表
  - 方法：GET
  - URL：/config/param/scadaYxType/list
  - 查询参数：keyword（可选）
  - 响应：标准YfkResponse

- 类型分页
  - 方法：GET
  - URL：/config/param/scadaYxType/page
  - 查询参数：page, size, keyword
  - 响应：标准YfkResponse（带分页信息）

- Excel导出
  - 方法：GET
  - URL：/config/param/scadaYxType/excelExport
  - 查询参数：fileName, fileType(csv/xls/xlsx)
  - 响应：文件流

- Excel导入
  - 方法：POST
  - URL：/config/param/scadaYxType/excelImport
  - 表单字段：file（multipart/form-data）
  - 响应：标准YfkResponse

术语维护入口（预留）
- 基础路径：/config/param/scadaYxGlossary
- 当前仅注册路由，具体实现待完善

章节来源
- [scada_yx_type_controller.go:32-48](file://internal/das-config-server/controller/scada/scada_yx_type_controller.go#L32-L48)
- [scada_yx_type_controller.go:50-67](file://internal/das-config-server/controller/scada/scada_yx_type_controller.go#L50-L67)
- [scada_yx_type_controller.go:69-86](file://internal/das-config-server/controller/scada/scada_yx_type_controller.go#L69-L86)
- [scada_yx_type_controller.go:88-105](file://internal/das-config-server/controller/scada/scada_yx_type_controller.go#L88-L105)
- [scada_yx_type_controller.go:107-124](file://internal/das-config-server/controller/scada/scada_yx_type_controller.go#L107-L124)
- [scada_yx_type_controller.go:126-147](file://internal/das-config-server/controller/scada/scada_yx_type_controller.go#L126-L147)
- [scada_yx_type_controller.go:149-166](file://internal/das-config-server/controller/scada/scada_yx_type_controller.go#L149-L166)
- [scada_yx_type_controller.go:168-191](file://internal/das-config-server/controller/scada/scada_yx_type_controller.go#L168-L191)
- [scada_yx_type_controller.go:193-210](file://internal/das-config-server/controller/scada/scada_yx_type_controller.go#L193-L210)
- [scada_yx_type_controller.go:212-235](file://internal/das-config-server/controller/scada/scada_yx_type_controller.go#L212-L235)
- [scada_yx_type_controller.go:237-295](file://internal/das-config-server/controller/scada/scada_yx_type_controller.go#L237-L295)
- [scada_yx_type_controller.go:297-423](file://internal/das-config-server/controller/scada/scada_yx_type_controller.go#L297-L423)
- [scada_yx_glossary_controller.go:20-24](file://internal/das-config-server/controller/scada/scada_yx_glossary_controller.go#L20-L24)

### 四、实时遥信状态查询与批量同步
- 设备五值查询（YX/YC/YK/SET/DD）
  - 方法：POST
  - URL：/config/scada/fiveValue（由服务层GetEquipmentFiveValue支撑）
  - 请求体：FiveValueDateDTO（equipmentMrid, type, keyword, page, rows）
  - 响应：FiveValueDate数组与总数
  - 说明：type=YX时返回遥信最新值、质量码、时间戳

- 批量实时数据同步
  - 方法：POST
  - URL：/config/scada/realtime/sync
  - 请求体：{typeParam, mridList}
  - 响应：RealTimeData（code为Redis键前缀，data为各点实时值）
  - 说明：内部基于Redis键前缀批量读取

- 遥信分页查询（含术语映射）
  - 方法：GET
  - URL：/config/scada/yx/page（配置页）
  - 查询参数：同“遥信点配置管理-分页查询”
  - 响应：YxPageVo数组（含dtValue、dtQuality、glossaryName等）

- 遥信列表查询（含术语映射）
  - 方法：GET
  - URL：/config/scada/yx/queryList
  - 查询参数：equipmentMrid, type
  - 响应：YxPageVo数组

章节来源
- [realtime_data.go:41-240](file://internal/das-config-server/service/dataquery/realtime_data.go#L41-L240)
- [realtime_data.go:241-285](file://internal/das-config-server/service/dataquery/realtime_data.go#L241-L285)
- [realtime_data.go:286-409](file://internal/das-config-server/service/dataquery/realtime_data.go#L286-L409)
- [realtime_data_api.go:129-209](file://internal/das-config-server/api/dataquery_api/realtime_data.go#L129-L209)
- [realtime_data_api.go:477-492](file://internal/das-config-server/api/dataquery_api/realtime_data.go#L477-L492)
- [scada_yx_controller.go:170-191](file://internal/das-config-server/controller/scada/scada_yx_controller.go#L170-L191)
- [scada_yx_controller.go:220-247](file://internal/das-config-server/controller/scada/scada_yx_controller.go#L220-L247)

### 五、历史变位记录与统计
- 遥信统计数据
  - 方法：POST
  - URL：/common/dataquery/history/getYxStatisticData
  - 请求体：{ids, statCycle, beginTime, endTime}
  - 响应：Standard YfkResponse，data为统计VO列表
  - 说明：按日/月/年周期统计遥信动作次数、状态分布等

章节来源
- [history_data.go:74-101](file://internal/das-config-server/controller/dataquery/history_data.go#L74-L101)
- [history_api.go:91-115](file://internal/das-config-server/api/dataquery_api/history.go#L91-L115)

### 六、事件过滤机制（防抖/抖动）
- 频繁告警记录模型包含抖动相关字段：
  - jitterTimeLimit（秒）
  - jitterCountLimit（次数）
  - jitterStartTime/jitterLastUpdateTime
- 使用场景：在遥信频繁变位时，依据时间与次数阈值进行抑制/合并，避免告警风暴

章节来源
- [t_frequent_alarm_req.gen.go:27-36](file://internal/das-config-server/model/das-yfk/t_frequent_alarm/t_frequent_alarm_req.gen.go#L27-L36)

### 七、遥信变更消息模型与转发
- 遥信变位消息体
  - Code：YXCHG
  - Time：毫秒时间戳
  - Data：[]YxItem（mrid、value、quality、stationMrid、equipmentMrid、type、lastTime）
- 调度服务消费YXCHG消息后，将遥信变位封装为MQTT消息转发至UIOT通道

章节来源
- [yxchangesignal.go:10-27](file://internal/das-fault-server/api/yxchangesignal.go#L10-L27)
- [consumers.go:35-65](file://internal/das-dispatch-server/mqhandler/consumer/consumers.go#L35-L65)

## 依赖关系分析
- 控制器到服务：所有遥信相关控制器均依赖对应Service接口
- 服务到存储：实时查询服务通过Store访问数据库与Redis
- 消息消费：调度服务订阅YXCHG主题，处理后写入Redis并转发MQTT
- 术语映射：实时查询服务加载类型与术语表，构建“类型:值 -> 术语名”映射

```mermaid
classDiagram
class ScadaYxController {
+Add()
+Update()
+BatchUpdateDeploy()
+Delete()
+BatchDelete()
+Page()
+FindByMrid()
+QueryList()
}
class ScadaYxAlarmController {
+Add()
+Update()
+Delete()
+BatchDelete()
+GetById()
}
class ScadaYxTypeController {
+Add()
+AddTypeAndGlossary()
+Update()
+UpdateTypeAndGlossary()
+Delete()
+BatchDelete()
+SearchGlossary()
+List()
+Page()
+ExcelExport()
+ExcelImport()
}
class RealtimeDataQueryService {
+GetEquipmentFiveValue()
+GetRealTimeData()
+GetDtYxPage()
+GetDtYx()
}
class HistoryDataController {
+getYxStatisticData()
}
ScadaYxController --> RealtimeDataQueryService : "调用"
ScadaYxAlarmController --> RealtimeDataQueryService : "间接依赖"
ScadaYxTypeController --> RealtimeDataQueryService : "术语映射"
HistoryDataController --> RealtimeDataQueryService : "统计"
```

图表来源
- [scada_yx_controller.go:26-41](file://internal/das-config-server/controller/scada/scada_yx_controller.go#L26-L41)
- [scada_yx_alarm_controller.go:23-31](file://internal/das-config-server/controller/scada/scada_yx_alarm_controller.go#L23-L31)
- [scada_yx_type_controller.go:32-48](file://internal/das-config-server/controller/scada/scada_yx_type_controller.go#L32-L48)
- [realtime_data.go:241-285](file://internal/das-config-server/service/dataquery/realtime_data.go#L241-L285)
- [history_data.go:74-101](file://internal/das-config-server/controller/dataquery/history_data.go#L74-L101)

章节来源
- [scada_yx_controller.go:26-41](file://internal/das-config-server/controller/scada/scada_yx_controller.go#L26-L41)
- [scada_yx_alarm_controller.go:23-31](file://internal/das-config-server/controller/scada/scada_yx_alarm_controller.go#L23-L31)
- [scada_yx_type_controller.go:32-48](file://internal/das-config-server/controller/scada/scada_yx_type_controller.go#L32-L48)
- [realtime_data.go:241-285](file://internal/das-config-server/service/dataquery/realtime_data.go#L241-L285)
- [history_data.go:74-101](file://internal/das-config-server/controller/dataquery/history_data.go#L74-L101)

## 性能与优化建议
- 批量读取优先：实时查询采用Redis批量HGETALL/HMGET，减少网络往返
- 分页与过滤：服务端对station/equipment/type/keyword进行预过滤，降低Redis键空间
- 术语映射缓存：在服务内构建“类型:值 -> 术语名”映射，避免重复查询
- 过期策略：遥信最新值设置合理过期时间，避免脏读
- 限流与去重：结合抖动阈值与时间窗口，抑制高频变位导致的冗余处理

[本节为通用指导，无需源码引用]

## 故障排查指南
- 遥信无实时值
  - 检查YXCHG消息是否被消费
  - 确认Redis键是否存在且未过期
- 术语名称为空
  - 检查类型与术语配置是否正确
  - 确认“类型:值”组合是否在映射表中
- 历史统计异常
  - 校验时间范围与统计周期参数
  - 核对后端统计逻辑与数据源一致性

章节来源
- [consumers.go:35-65](file://internal/das-dispatch-server/mqhandler/consumer/consumers.go#L35-L65)
- [fault_basic_func.go:308-328](file://internal/das-fault-server/utils/fault_basic_func.go#L308-L328)
- [realtime_data.go:286-409](file://internal/das-config-server/service/dataquery/realtime_data.go#L286-L409)
- [history_data.go:74-101](file://internal/das-config-server/controller/dataquery/history_data.go#L74-L101)

## 结论
本API体系围绕遥信点配置、类型与术语、实时查询、历史统计与事件过滤展开，形成从数据采集到配置管理再到查询展示的完整闭环。通过批量Redis读取与术语映射缓存，兼顾了性能与可读性；结合抖动抑制策略，有效降低了告警风暴风险。建议在大规模接入场景中进一步引入读写分离与热点键保护，以提升整体稳定性。