# 告警管理API

<cite>
**本文引用的文件**
- [router.go](file://internal/das-config-server/router.go)
- [basicAlarm_controller.go](file://internal/das-config-server/controller/basicAlarm_controller.go)
- [history_alarm_controller.go](file://internal/das-config-server/controller/history_alarm_controller.go)
- [frequent_alarm_controller.go](file://internal/das-config-server/controller/frequent_alarm_controller.go)
- [ring_alarm_controller.go](file://internal/das-config-server/controller/ring_alarm_controller.go)
- [statistic_alarm_controller.go](file://internal/das-config-server/controller/statistic_alarm_controller.go)
- [intelligent_alarm_rule_controller.go](file://internal/das-config-server/controller/intelligent_alarm_rule_controller.go)
- [alarm_dto.go](file://internal/das-config-server/api/alarm_dto.go)
- [alarm_vo.go](file://internal/das-config-server/api/alarm_vo.go)
- [alarm_request.go](file://internal/das-config-server/api/alarm_request.go)
- [alarm_config_dto.go](file://internal/das-config-server/api/common_config/alarm_config_dto.go)
- [alarm_config_vo.go](file://internal/das-config-server/api/common_config/alarm_config_vo.go)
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
本文件为“告警管理模块”的RESTful API文档，覆盖基础告警管理、历史告警查询、频繁告警统计、合环告警处理、告警统计分析、智能告警规则配置等能力。同时包含告警抑制配置、告警级别管理、告警分类设置与通知配置的接口说明，并提供事件订阅、实时推送与关联分析的调用示例与最佳实践建议。

## 项目结构
告警相关路由在统一入口中注册，按功能域拆分为多个控制器：
- 基础告警：/alarm/basicAlarm
- 历史告警：/alarm/history
- 频繁告警：/frequentAlarm（实际挂载于 /alarm/frequentAlarm）
- 合环告警：/alarm/ringAlarm
- 告警统计：/alarm/statistic
- 智能告警规则：/intelligentAlarmRule

```mermaid
graph TB
A["Gin 引擎"] --> B["路由初始化<br/>installController + Install*Router"]
B --> C["基础告警控制器<br/>/alarm/basicAlarm/*"]
B --> D["历史告警控制器<br/>/alarm/history/*"]
B --> E["频繁告警控制器<br/>/frequentAlarm/*"]
B --> F["合环告警控制器<br/>/alarm/ringAlarm/*"]
B --> G["告警统计控制器<br/>/alarm/statistic/*"]
B --> H["智能告警规则控制器<br/>/intelligentAlarmRule/*"]
```

图表来源
- [router.go:29-113](file://internal/das-config-server/router.go#L29-L113)

章节来源
- [router.go:29-113](file://internal/das-config-server/router.go#L29-L113)

## 核心组件
- 控制器层：负责HTTP请求解析、参数校验、分页封装与响应包装。
- 服务层：通过接口注入实现业务逻辑（如分页查询、确认、恢复、启用/禁用等）。
- DTO/VO：定义请求体、响应体与分页结构。

章节来源
- [basicAlarm_controller.go:14-37](file://internal/das-config-server/controller/basicAlarm_controller.go#L14-L37)
- [history_alarm_controller.go:17-49](file://internal/das-config-server/controller/history_alarm_controller.go#L17-L49)
- [frequent_alarm_controller.go:14-33](file://internal/das-config-server/controller/frequent_alarm_controller.go#L14-L33)
- [ring_alarm_controller.go:16-32](file://internal/das-config-server/controller/ring_alarm_controller.go#L16-L32)
- [statistic_alarm_controller.go:16-51](file://internal/das-config-server/controller/statistic_alarm_controller.go#L16-L51)
- [intelligent_alarm_rule_controller.go:17-40](file://internal/das-config-server/controller/intelligent_alarm_rule_controller.go#L17-L40)

## 架构总览
以下序列图展示典型“历史告警分页查询”的请求链路：客户端→控制器→服务层→数据库/缓存→返回分页结果。

```mermaid
sequenceDiagram
participant Client as "客户端"
participant Controller as "HistoryAlarmController"
participant Service as "HistoryAlarmService"
participant Store as "存储层"
Client->>Controller : POST /alarm/history/queryHistoryAlarmPage
Controller->>Controller : 解析JSON并设置默认分页
Controller->>Service : QueryHistoryAlarmPage(req)
Service->>Store : 执行查询(条件+分页)
Store-->>Service : 数据列表+总数
Service-->>Controller : 返回结果
Controller-->>Client : 标准分页响应
```

图表来源
- [history_alarm_controller.go:224-246](file://internal/das-config-server/controller/history_alarm_controller.go#L224-L246)

## 详细接口说明

### 基础告警管理
- 基础告警信息分页查询
  - 方法：GET
  - URL：/alarm/basicAlarm/basicAlarmInfo
  - 查询参数：
    - page: int, 可选，默认1
    - rows: int, 可选，默认10
    - stationMrid: string, 可选
    - subregionMrid: string, 可选
    - radioAreaMrid: string, 可选
    - feederMrid: string, 可选
    - operationType: int, 可选(-1表示全部)
    - alarmState: int, 可选(-1表示全部)
    - keyword: string, 可选
  - 响应：分页对象，包含基础告警列表及汇总统计字段
  - 错误码：400/500
  - 参考路径：[basicAlarm_controller.go:77-132](file://internal/das-config-server/controller/basicAlarm_controller.go#L77-L132)

- 基础告警通用分页
  - 方法：GET
  - URL：/alarm/basicAlarm/page
  - 查询参数：同 basicAlarmInfo
  - 响应：标准分页对象
  - 参考路径：[basicAlarm_controller.go:39-75](file://internal/das-config-server/controller/basicAlarm_controller.go#L39-L75)

章节来源
- [basicAlarm_controller.go:25-37](file://internal/das-config-server/controller/basicAlarm_controller.go#L25-L37)
- [basicAlarm_controller.go:39-75](file://internal/das-config-server/controller/basicAlarm_controller.go#L39-L75)
- [basicAlarm_controller.go:77-132](file://internal/das-config-server/controller/basicAlarm_controller.go#L77-L132)

### 历史告警查询
- 根据时间范围与厂站ID分页查询
  - 方法：GET
  - URL：/alarm/history/page
  - 查询参数：
    - stationMrid: string, 必填
    - beginTime: int64, 必填（秒或毫秒时间戳）
    - endTime: int64, 必填（秒或毫秒时间戳）
    - page: int, 可选，默认1
    - rows: int, 可选，默认10
  - 响应：分页对象
  - 错误码：400（参数缺失或格式错误）、500
  - 参考路径：[history_alarm_controller.go:51-97](file://internal/das-config-server/controller/history_alarm_controller.go#L51-L97)

- 按MRIDs条件分页查询
  - 方法：POST
  - URL：/alarm/history/pageByMrids
  - 请求体：StatisticsDetailRealAlarmReqPage
  - 响应：分页对象
  - 参考路径：[history_alarm_controller.go:99-114](file://internal/das-config-server/controller/history_alarm_controller.go#L99-L114)

- 按设备MRID列表查询历史告警
  - 方法：POST
  - URL：/alarm/history/queryHistoryAlarmByDeviceMrid
  - 请求体：AlarmRequest（含 equipmentMrids 非空）
  - 响应：分页对象
  - 参考路径：[history_alarm_controller.go:116-148](file://internal/das-config-server/controller/history_alarm_controller.go#L116-L148)

- 按馈线ID查询历史告警列表
  - 方法：POST
  - URL：/alarm/history/queryHistoryAlarmListByFeederId
  - 查询参数：feederId, beginTime, endTime（均必填）
  - 响应：列表
  - 参考路径：[history_alarm_controller.go:150-173](file://internal/das-config-server/controller/history_alarm_controller.go#L150-L173)

- 条件查询历史告警（表单）
  - 方法：GET
  - URL：/alarm/history/queryHistoryAlarm
  - 查询参数：page, size, startTime, endTime, subregionMrid, feederMrid, stationMrid
  - 响应：列表
  - 参考路径：[history_alarm_controller.go:175-198](file://internal/das-config-server/controller/history_alarm_controller.go#L175-L198)

- 分页查询历史告警（配网）
  - 方法：POST
  - URL：/alarm/history/queryHistoryAlarmPage
  - 请求体：AlarmRequest（pageIndex, pageSize 可选，默认1/10）
  - 响应：分页对象
  - 参考路径：[history_alarm_controller.go:213-246](file://internal/das-config-server/controller/history_alarm_controller.go#L213-L246)

- 查询用户实时告警数据（当天）
  - 方法：POST
  - URL：/alarm/history/queryRealAlarmPage
  - 请求体：AlarmRequest（自动填充当天起止时间）
  - 响应：分页对象
  - 参考路径：[history_alarm_controller.go:248-291](file://internal/das-config-server/controller/history_alarm_controller.go#L248-L291)

- 告警确认
  - 方法：POST
  - URL：/alarm/history/confirmAlarm
  - 请求体：AlarmConfirmVO（支持单条或多条确认，支持全部确认）
  - 响应：布尔值
  - 参考路径：[history_alarm_controller.go:293-318](file://internal/das-config-server/controller/history_alarm_controller.go#L293-L318)

- 根据电源ID获取告警信息
  - 方法：POST
  - URL：/alarm/history/getAlarmByPowerId
  - 请求体：{ id, pageIndex?, pageSize? }
  - 响应：分页对象
  - 参考路径：[history_alarm_controller.go:320-365](file://internal/das-config-server/controller/history_alarm_controller.go#L320-L365)

章节来源
- [history_alarm_controller.go:27-49](file://internal/das-config-server/controller/history_alarm_controller.go#L27-L49)
- [history_alarm_controller.go:51-97](file://internal/das-config-server/controller/history_alarm_controller.go#L51-L97)
- [history_alarm_controller.go:99-114](file://internal/das-config-server/controller/history_alarm_controller.go#L99-L114)
- [history_alarm_controller.go:116-148](file://internal/das-config-server/controller/history_alarm_controller.go#L116-L148)
- [history_alarm_controller.go:150-173](file://internal/das-config-server/controller/history_alarm_controller.go#L150-L173)
- [history_alarm_controller.go:175-198](file://internal/das-config-server/controller/history_alarm_controller.go#L175-L198)
- [history_alarm_controller.go:213-246](file://internal/das-config-server/controller/history_alarm_controller.go#L213-L246)
- [history_alarm_controller.go:248-291](file://internal/das-config-server/controller/history_alarm_controller.go#L248-L291)
- [history_alarm_controller.go:293-318](file://internal/das-config-server/controller/history_alarm_controller.go#L293-L318)
- [history_alarm_controller.go:320-365](file://internal/das-config-server/controller/history_alarm_controller.go#L320-L365)

### 频繁告警统计
- 频繁告警列表（分页）
  - 方法：POST
  - URL：/frequentAlarm/page（路由前缀 /alarm/frequentAlarm）
  - 请求体：FrequentAlarmQuery（equipmentName, alarmStatus, regionMrid, subregionMrid, jitterStartTime, jitterLastUpdateTime, page, rows）
  - 响应：分页对象
  - 参考路径：[frequent_alarm_controller.go:25-72](file://internal/das-config-server/controller/frequent_alarm_controller.go#L25-L72)

- 手动恢复告警
  - 方法：POST
  - URL：/frequentAlarm/restoreAlarm
  - 请求体：[]string（告警ID列表）
  - 响应：布尔值
  - 参考路径：[frequent_alarm_controller.go:74-101](file://internal/das-config-server/controller/frequent_alarm_controller.go#L74-L101)

章节来源
- [frequent_alarm_controller.go:25-33](file://internal/das-config-server/controller/frequent_alarm_controller.go#L25-L33)
- [frequent_alarm_controller.go:35-72](file://internal/das-config-server/controller/frequent_alarm_controller.go#L35-L72)
- [frequent_alarm_controller.go:74-101](file://internal/das-config-server/controller/frequent_alarm_controller.go#L74-L101)

### 合环告警处理
- 分页查询合环告警
  - 方法：POST
  - URL：/alarm/ringAlarm/page
  - 请求体：QueryRingAlarmDTO（subregionMrid, stationMrid, feederMrid, keyword, startTime, endTime, pageNo, pageSize）
  - 响应：分页对象
  - 参考路径：[ring_alarm_controller.go:26-79](file://internal/das-config-server/controller/ring_alarm_controller.go#L26-L79)

章节来源
- [ring_alarm_controller.go:26-32](file://internal/das-config-server/controller/ring_alarm_controller.go#L26-L32)
- [ring_alarm_controller.go:34-79](file://internal/das-config-server/controller/ring_alarm_controller.go#L34-L79)

### 告警统计分析
- 记录统计
  - 方法：GET
  - URL：/alarm/statistic/recordStatistic
  - 查询参数：equipmenttypeId（必填）, subRegionMrid（可选）
  - 响应：统计数据映射
  - 参考路径：[statistic_alarm_controller.go:53-74](file://internal/das-config-server/controller/statistic_alarm_controller.go#L53-L74)

- 分页查询告警记录
  - 方法：GET
  - URL：/alarm/statistic/pageRecord
  - 查询参数：page, rows, equipmenttypeId（必填）, subRegionMrid（可选）
  - 响应：分页对象
  - 参考路径：[statistic_alarm_controller.go:76-123](file://internal/das-config-server/controller/statistic_alarm_controller.go#L76-L123)

- 告警统计（整体）
  - 方法：GET
  - URL：/alarm/statistic/alarmStatistic
  - 响应：统计数据
  - 参考路径：[statistic_alarm_controller.go:125-136](file://internal/das-config-server/controller/statistic_alarm_controller.go#L125-L136)

- 条件统计（配网）
  - 方法：POST
  - URL：/alarm/statistic/alarmStatisticQuery
  - 请求体：AlarmRequest
  - 响应：统计数据
  - 参考路径：[statistic_alarm_controller.go:138-156](file://internal/das-config-server/controller/statistic_alarm_controller.go#L138-L156)

- 台区异常数据
  - 方法：GET
  - URL：/alarm/statistic/getZoneAreaErrors
  - 查询参数：zoneAreaId（必填）
  - 响应：异常数据
  - 参考路径：[statistic_alarm_controller.go:158-178](file://internal/das-config-server/controller/statistic_alarm_controller.go#L158-L178)

- 指定时间内台区异常统计
  - 方法：POST
  - URL：/alarm/statistic/getZoneErrorStaticsByTime
  - 请求体：ZoneErrorDTO（startTime, endTime, zoneList）
  - 响应：统计数据
  - 参考路径：[statistic_alarm_controller.go:180-198](file://internal/das-config-server/controller/statistic_alarm_controller.go#L180-L198)

- 按时间区间查询台区异常数据
  - 方法：GET
  - URL：/alarm/statistic/getZoneAreaErrorsByTime
  - 查询参数：zoneAreaIds[], startTime, endTime, type
  - 响应：异常数据列表
  - 参考路径：[statistic_alarm_controller.go:200-223](file://internal/das-config-server/controller/statistic_alarm_controller.go#L200-L223)

- 查询用户实时告警数据
  - 方法：POST
  - URL：/alarm/statistic/getRealTimeAlarm
  - 请求体：RealTimeDTO（page, rows, mridList）
  - 响应：分页对象
  - 参考路径：[statistic_alarm_controller.go:225-248](file://internal/das-config-server/controller/statistic_alarm_controller.go#L225-L248)

- 查询用户实时告警统计数据
  - 方法：POST
  - URL：/alarm/statistic/getRealTimeAlarmTotal
  - 请求体：RealTimeDTO（mridList 必填）
  - 响应：统计结果
  - 参考路径：[statistic_alarm_controller.go:250-273](file://internal/das-config-server/controller/statistic_alarm_controller.go#L250-L273)

章节来源
- [statistic_alarm_controller.go:27-51](file://internal/das-config-server/controller/statistic_alarm_controller.go#L27-L51)
- [statistic_alarm_controller.go:53-74](file://internal/das-config-server/controller/statistic_alarm_controller.go#L53-L74)
- [statistic_alarm_controller.go:76-123](file://internal/das-config-server/controller/statistic_alarm_controller.go#L76-L123)
- [statistic_alarm_controller.go:125-136](file://internal/das-config-server/controller/statistic_alarm_controller.go#L125-L136)
- [statistic_alarm_controller.go:138-156](file://internal/das-config-server/controller/statistic_alarm_controller.go#L138-L156)
- [statistic_alarm_controller.go:158-178](file://internal/das-config-server/controller/statistic_alarm_controller.go#L158-L178)
- [statistic_alarm_controller.go:180-198](file://internal/das-config-server/controller/statistic_alarm_controller.go#L180-L198)
- [statistic_alarm_controller.go:200-223](file://internal/das-config-server/controller/statistic_alarm_controller.go#L200-L223)
- [statistic_alarm_controller.go:225-248](file://internal/das-config-server/controller/statistic_alarm_controller.go#L225-L248)
- [statistic_alarm_controller.go:250-273](file://internal/das-config-server/controller/statistic_alarm_controller.go#L250-L273)

### 智能告警规则配置
- 规则列表（分页）
  - 方法：POST
  - URL：/intelligentAlarmRule/listRule
  - 请求体：IntelligentAlarmRuleQuery（pageNo, pageSize）
  - 响应：分页对象
  - 参考路径：[intelligent_alarm_rule_controller.go:27-72](file://internal/das-config-server/controller/intelligent_alarm_rule_controller.go#L27-L72)

- 新增或更新规则
  - 方法：POST
  - URL：/intelligentAlarmRule/saveOrUpdate
  - 请求体：TIntelligentAlarmRule（保证一个设备类型仅一条关联点告警类型的规则）
  - 响应：布尔值
  - 参考路径：[intelligent_alarm_rule_controller.go:74-99](file://internal/das-config-server/controller/intelligent_alarm_rule_controller.go#L74-L99)

- 删除规则（批量）
  - 方法：POST
  - URL：/intelligentAlarmRule/delete
  - 请求体：[]string（规则ID列表）
  - 响应：布尔值
  - 参考路径：[intelligent_alarm_rule_controller.go:101-126](file://internal/das-config-server/controller/intelligent_alarm_rule_controller.go#L101-L126)

- 启用/禁用规则
  - 方法：POST
  - URL：/intelligentAlarmRule/enabled
  - 请求体：EnableRuleDTO
  - 响应：布尔值
  - 参考路径：[intelligent_alarm_rule_controller.go:128-153](file://internal/das-config-server/controller/intelligent_alarm_rule_controller.go#L128-L153)

章节来源
- [intelligent_alarm_rule_controller.go:27-40](file://internal/das-config-server/controller/intelligent_alarm_rule_controller.go#L27-L40)
- [intelligent_alarm_rule_controller.go:42-72](file://internal/das-config-server/controller/intelligent_alarm_rule_controller.go#L42-L72)
- [intelligent_alarm_rule_controller.go:74-99](file://internal/das-config-server/controller/intelligent_alarm_rule_controller.go#L74-L99)
- [intelligent_alarm_rule_controller.go:101-126](file://internal/das-config-server/controller/intelligent_alarm_rule_controller.go#L101-L126)
- [intelligent_alarm_rule_controller.go:128-153](file://internal/das-config-server/controller/intelligent_alarm_rule_controller.go#L128-L153)

### 告警抑制配置
- 内存级告警抑制数据信息
  - 用途：记录实时库中的告警抑制相关数据，定时从实时库拉取并维护当前状态
  - 关键字段：forbitTime, timeStamp, stationMrid, mrid, mridType
  - 参考路径：[alarm_dto.go:473-487](file://internal/das-config-server/api/alarm_dto.go#L473-L487)

章节来源
- [alarm_dto.go:473-487](file://internal/das-config-server/api/alarm_dto.go#L473-L487)

### 告警级别管理
- 级别字段与名称
  - 历史告警VO中包含 level 与 levelName 字段，用于标识与展示告警级别
  - 参考路径：[alarm_vo.go:95-98](file://internal/das-config-server/api/alarm_vo.go#L95-L98)

章节来源
- [alarm_vo.go:95-98](file://internal/das-config-server/api/alarm_vo.go#L95-L98)

### 告警分类设置
- 类别DTO/VO
  - AlarmCategoryDTO：包含id、mridType、alarmType、measureType、clientUseFlag、webUseFlag
  - UpdateAlarmCategoryWebUserFlagDTO：更新WEB端使用标志
  - UpdateAlarmCategoryClientUserFlagDTO：更新客户端使用标志
  - AlarmCategoryVO/CategoryVO：返回分类聚合视图
  - 参考路径：
    - [alarm_config_dto.go:1-35](file://internal/das-config-server/api/common_config/alarm_config_dto.go#L1-L35)
    - [alarm_config_vo.go:1-18](file://internal/das-config-server/api/common_config/alarm_config_vo.go#L1-L18)

章节来源
- [alarm_config_dto.go:1-35](file://internal/das-config-server/api/common_config/alarm_config_dto.go#L1-L35)
- [alarm_config_vo.go:1-18](file://internal/das-config-server/api/common_config/alarm_config_vo.go#L1-L18)

### 告警通知配置
- 说明：当前仓库未提供独立的“告警通知配置”REST接口；通知相关能力可通过MQ/MQTT通道进行扩展（例如消息发送工具类）。如需对接短信、语音、IM等渠道，建议在现有控制器或服务层基础上增加对应配置与发送逻辑。

[本节不直接分析具体文件，故无章节来源]

### 告警事件订阅与实时推送
- MQTT订阅者
  - 位置：mqtthandler/subscribers.go
  - 作用：定义MQTT主题订阅与消息分发，可用于接收实时告警事件
  - 参考路径：[subscribers.go](file://internal/das-config-server/mqtthandler/subscribers.go)

- 生产者与消息发送
  - 位置：mqtthandler/mqtt_producer.go、utils/mqtt_send_utils.go
  - 作用：封装MQTT连接与消息发布，便于将告警事件推送到外部系统
  - 参考路径：
    - [mqtt_producer.go](file://internal/das-config-server/mqtthandler/mqtt_producer.go)
    - [mqtt_send_utils.go](file://internal/das-config-server/utils/mqtt_send_utils.go)

章节来源
- [subscribers.go](file://internal/das-config-server/mqtthandler/subscribers.go)
- [mqtt_producer.go](file://internal/das-config-server/mqtthandler/mqtt_producer.go)
- [mqtt_send_utils.go](file://internal/das-config-server/utils/mqtt_send_utils.go)

### 告警关联分析
- 说明：当前仓库未提供专门的“告警关联分析”REST接口。可在统计控制器或新增控制器中接入拓扑/图谱服务（如das-graph-server），基于设备MRID、区域、时间窗口等进行关联分析与可视化展示。

[本节不直接分析具体文件，故无章节来源]

## 依赖分析
- 路由注册依赖控制器安装函数，控制器依赖服务接口，服务接口由服务工厂创建实例。
- 响应统一通过 response.WriteDasResponse / WriteYfkResponse 包装，确保前端一致的分页与错误结构。

```mermaid
classDiagram
class BasicAlarmController {
+Page(ctx)
+BasicAlarmInfo(ctx)
}
class HistoryAlarmController {
+Page(ctx)
+PageByMrids(ctx)
+QueryHistoryAlarmByDeviceMrid(ctx)
+QueryHistoryAlarmListByFeederId(ctx)
+QueryHistoryAlarm(ctx)
+QueryHistoryAlarmPage(ctx)
+QueryRealAlarmPage(ctx)
+ConfirmAlarm(ctx)
+GetAlarmByPowerId(ctx)
}
class FrequentAlarmController {
+Page(ctx)
+RestoreAlarm(ctx)
}
class RingAlarmController {
+Page(ctx)
}
class StatisticAlarmController {
+RecordStatistic(ctx)
+PageRecord(ctx)
+AlarmStatistic(ctx)
+AlarmStatisticQuery(ctx)
+GetZoneAreaErrors(ctx)
+GetZoneErrorStaticsByTime(ctx)
+GetZoneAreaErrorsByTime(ctx)
+GetRealTimeAlarm(ctx)
+GetRealTimeAlarmTotal(ctx)
}
class IntelligentAlarmRuleController {
+ListRule(ctx)
+SaveOrUpdate(ctx)
+Delete(ctx)
+Enabled(ctx)
}
BasicAlarmController --> "依赖" BasicAlarmService
HistoryAlarmController --> "依赖" HistoryAlarmService
FrequentAlarmController --> "依赖" FrequentAlarmService
RingAlarmController --> "依赖" RingAlarmService
StatisticAlarmController --> "依赖" StatisticAlarmService
IntelligentAlarmRuleController --> "依赖" IntelligentAlarmRuleService
```

图表来源
- [basicAlarm_controller.go:14-37](file://internal/das-config-server/controller/basicAlarm_controller.go#L14-L37)
- [history_alarm_controller.go:17-49](file://internal/das-config-server/controller/history_alarm_controller.go#L17-L49)
- [frequent_alarm_controller.go:14-33](file://internal/das-config-server/controller/frequent_alarm_controller.go#L14-L33)
- [ring_alarm_controller.go:16-32](file://internal/das-config-server/controller/ring_alarm_controller.go#L16-L32)
- [statistic_alarm_controller.go:16-51](file://internal/das-config-server/controller/statistic_alarm_controller.go#L16-L51)
- [intelligent_alarm_rule_controller.go:17-40](file://internal/das-config-server/controller/intelligent_alarm_rule_controller.go#L17-L40)

章节来源
- [router.go:29-113](file://internal/das-config-server/router.go#L29-L113)

## 性能考虑
- 分页与过滤：尽量在控制器层尽早校验必填参数，减少无效查询；对keyword等模糊匹配字段注意索引与性能影响。
- 时间戳兼容：历史告警接口支持秒/毫秒时间戳，避免重复转换开销。
- 默认分页：当客户端未传分页参数时，服务端设置合理默认值，防止大数据量一次性返回。
- 实时统计：getRealTimeAlarmTotal 要求 mridList 非空，避免全表扫描。

[本节为通用指导，不直接分析具体文件，故无章节来源]

## 故障排查指南
- 常见错误码
  - 400：参数绑定失败、参数缺失或格式错误（如时间戳非法、必填字段为空）
  - 500：内部服务器错误（服务层异常、存储层不可用等）
- 定位步骤
  - 检查请求体/查询参数是否符合接口定义
  - 查看日志中的错误码与堆栈
  - 核对分页参数是否越界或过大
  - 对于实时告警统计，确认 mridList 是否为空

章节来源
- [history_alarm_controller.go:57-74](file://internal/das-config-server/controller/history_alarm_controller.go#L57-L74)
- [history_alarm_controller.go:100-114](file://internal/das-config-server/controller/history_alarm_controller.go#L100-L114)
- [statistic_alarm_controller.go:250-273](file://internal/das-config-server/controller/statistic_alarm_controller.go#L250-L273)

## 结论
本API文档覆盖了告警管理的核心能力：基础告警、历史查询、频繁告警、合环告警、统计分析、智能规则配置，以及告警抑制、级别与分类的配置项。结合MQTT订阅与生产机制，可实现事件订阅与实时推送。建议在后续迭代中补充“告警通知配置”与“告警关联分析”的REST接口，以完善端到端的告警闭环。

[本节为总结性内容，不直接分析具体文件，故无章节来源]

## 附录

### 关键数据结构参考
- 历史告警VO字段：id, type, alarmTypeName, mridType, mridTypeName, measureType, measureTypeName, mrid, mridName, time, timeStr, content, ackFlag, ackUser, ackTime, level, levelName, stationMrid, stationName, value, state, extend, equipmentMrid, equipmentName, professionType, professionTypeName, detailType, detailContent, feederMrid, feederName, radioAreaMrid, radioAreaName, alarmCategory
  - 参考路径：[alarm_vo.go:63-131](file://internal/das-config-server/api/alarm_vo.go#L63-L131)

- 频繁告警DTO字段：id, substationId, substationName, lineId, lineName, equipmentId, equipmentName, yxName, scadaYxId, currentStatus, alarmStatus, actionCount, jitterTimeLimit, jitterCountLimit, jitterStartTime, jitterLastUpdateTime
  - 参考路径：[alarm_dto.go:190-224](file://internal/das-config-server/api/alarm_dto.go#L190-L224)

- 智能告警规则DTO字段：id, alarmName, alarmDescription, relatedDeviceType, relatedDeviceTypeName, relatedPointAlarmType, relatedPointAlarmTypeDesc, mergeIntervalTimes, intervalUnit, actionCount, actionTimeLimit, eventLevel, alarmMethod, enableFlag
  - 参考路径：[alarm_dto.go:226-256](file://internal/das-config-server/api/alarm_dto.go#L226-L256)

- 基础告警DTO汇总字段：setTotal, tagTotal, jumpTotal, yxBlockTotal, alarmSuppressTotal, alarmTotal, listTotal, basicAlarmList
  - 参考路径：[alarm_dto.go:258-276](file://internal/das-config-server/api/alarm_dto.go#L258-L276)

- 实时告警统计：dayAbnormalTotal, dayFaultTotal, weekAbnormalTotal, weekFaultTotal, monthAbnormalTotal, monthFaultTotal, yearAbnormalTotal, yearFaultTotal, weekNormalRate, monthNormalRate, yearNormalRate
  - 参考路径：[alarm_dto.go:10-34](file://internal/das-config-server/api/alarm_dto.go#L10-L34)

章节来源
- [alarm_vo.go:63-131](file://internal/das-config-server/api/alarm_vo.go#L63-L131)
- [alarm_dto.go:10-34](file://internal/das-config-server/api/alarm_dto.go#L10-L34)
- [alarm_dto.go:190-224](file://internal/das-config-server/api/alarm_dto.go#L190-L224)
- [alarm_dto.go:226-256](file://internal/das-config-server/api/alarm_dto.go#L226-L256)
- [alarm_dto.go:258-276](file://internal/das-config-server/api/alarm_dto.go#L258-L276)