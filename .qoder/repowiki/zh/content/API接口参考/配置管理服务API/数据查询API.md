# 数据查询API

<cite>
**本文引用的文件**   
- [realtime_dataquery.go](file://internal/das-config-server/controller/dataquery/realtime_dataquery.go)
- [history_data.go](file://internal/das-config-server/controller/dataquery/history_data.go)
- [statistics.go](file://internal/das-config-server/controller/dataquery/statistics.go)
- [export_data.go](file://internal/das-config-server/controller/dataquery/export_data.go)
- [feeder_monitor.go](file://internal/das-config-server/controller/dataquery/feeder_monitor.go)
- [micro_network.go](file://internal/das-config-server/controller/dataquery/micro_network.go)
- [radio_area_monitor.go](file://internal/das-config-server/controller/dataquery/radio_area_monitor.go)
- [operation_monitor.go](file://internal/das-config-server/controller/dataquery/operation_monitor.go)
- [realtime_data.go](file://internal/das-config-server/api/dataquery_api/realtime_data.go)
- [history.go](file://internal/das-config-server/api/dataquery_api/history.go)
- [statistics.go](file://internal/das-config-server/api/dataquery_api/statistics.go)
- [export_data.go](file://internal/das-config-server/api/dataquery_api/export_data.go)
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
本文件为数据查询模块的RESTful API文档，覆盖实时数据查询、历史数据查询、统计数据查询、运行监视、馈线监视、微网监视等能力。文档包含：
- HTTP方法与URL模式
- 请求与响应参数说明
- 分页机制与批量查询
- 时间范围过滤、条件查询与数据聚合
- 数据导出功能（Excel）
- 调用示例与性能优化建议

## 项目结构
数据查询相关路由按业务域拆分到多个控制器中，统一通过Gin路由注册。核心路径前缀包括：
- /common/dataquery/realtime — 实时数据查询
- /common/dataquery/history — 历史数据查询
- /common/dataquery/statistics — 配网光储充统计
- /common/dataquery/export — 历史数据导出
- /monitor/feeder — 馈线监视
- /monitor/radioArea — 台区监视
- /monitor/operation — 运行监视
- /common/dataquery/network — 微网监视

```mermaid
graph TB
subgraph "HTTP层"
R["实时数据控制器<br/>realtime_dataquery.go"]
H["历史数据控制器<br/>history_data.go"]
S["统计控制器<br/>statistics.go"]
E["导出控制器<br/>export_data.go"]
F["馈线监视控制器<br/>feeder_monitor.go"]
M["微网控制器<br/>micro_network.go"]
A["台区监视控制器<br/>radio_area_monitor.go"]
O["运行监视控制器<br/>operation_monitor.go"]
end
subgraph "DTO/VO定义"
RD["实时DTO/VO<br/>realtime_data.go"]
HD["历史DTO/VO<br/>history.go"]
SD["统计DTO/VO<br/>statistics.go"]
ED["导出DTO/VO<br/>export_data.go"]
end
R --> RD
H --> HD
S --> SD
E --> ED
F --> RD
M --> RD
A --> HD
O --> RD
```

**图示来源**
- [realtime_dataquery.go:14-35](file://internal/das-config-server/controller/dataquery/realtime_dataquery.go#L14-L35)
- [history_data.go:13-22](file://internal/das-config-server/controller/dataquery/history_data.go#L13-L22)
- [statistics.go:14-52](file://internal/das-config-server/controller/dataquery/statistics.go#L14-L52)
- [export_data.go:14-27](file://internal/das-config-server/controller/dataquery/export_data.go#L14-L27)
- [feeder_monitor.go:13-22](file://internal/das-config-server/controller/dataquery/feeder_monitor.go#L13-L22)
- [micro_network.go:14-29](file://internal/das-config-server/controller/dataquery/micro_network.go#L14-L29)
- [radio_area_monitor.go:13-22](file://internal/das-config-server/controller/dataquery/radio_area_monitor.go#L13-L22)
- [operation_monitor.go:13-27](file://internal/das-config-server/controller/dataquery/operation_monitor.go#L13-L27)

**章节来源**
- [realtime_dataquery.go:14-35](file://internal/das-config-server/controller/dataquery/realtime_dataquery.go#L14-L35)
- [history_data.go:13-22](file://internal/das-config-server/controller/dataquery/history_data.go#L13-L22)
- [statistics.go:14-52](file://internal/das-config-server/controller/dataquery/statistics.go#L14-L52)
- [export_data.go:14-27](file://internal/das-config-server/controller/dataquery/export_data.go#L14-L27)
- [feeder_monitor.go:13-22](file://internal/das-config-server/controller/dataquery/feeder_monitor.go#L13-L22)
- [micro_network.go:14-29](file://internal/das-config-server/controller/dataquery/micro_network.go#L14-L29)
- [radio_area_monitor.go:13-22](file://internal/das-config-server/controller/dataquery/radio_area_monitor.go#L13-L22)
- [operation_monitor.go:13-27](file://internal/das-config-server/controller/dataquery/operation_monitor.go#L13-L27)

## 核心组件
- 实时数据查询控制器：提供遥信/遥测/逻辑计算/统计/可调能力/设备五值等查询，支持分页与批量。
- 历史数据查询控制器：提供采集点历史数据、遥信统计、历史曲线等。
- 统计控制器：提供光伏、储能、充电桩、常规负荷等多维统计与功率曲线。
- 导出控制器：提供属性枚举、分页查询历史数据、导出Excel。
- 监视控制器：馈线、台区、运行、微网四大监视域。

**章节来源**
- [realtime_dataquery.go:37-531](file://internal/das-config-server/controller/dataquery/realtime_dataquery.go#L37-L531)
- [history_data.go:24-141](file://internal/das-config-server/controller/dataquery/history_data.go#L24-L141)
- [statistics.go:54-765](file://internal/das-config-server/controller/dataquery/statistics.go#L54-L765)
- [export_data.go:29-112](file://internal/das-config-server/controller/dataquery/export_data.go#L29-L112)
- [feeder_monitor.go:25-136](file://internal/das-config-server/controller/dataquery/feeder_monitor.go#L25-L136)
- [micro_network.go:31-285](file://internal/das-config-server/controller/dataquery/micro_network.go#L31-L285)
- [radio_area_monitor.go:24-144](file://internal/das-config-server/controller/dataquery/radio_area_monitor.go#L24-L144)
- [operation_monitor.go:29-300](file://internal/das-config-server/controller/dataquery/operation_monitor.go#L29-L300)

## 架构总览
以下为典型“实时遥测分页查询”调用序列，展示从HTTP到控制器的流程。

```mermaid
sequenceDiagram
participant C as "客户端"
participant G as "Gin路由"
participant Ctrl as "实时数据控制器"
participant Svc as "服务层(RealtimeDataQueryService)"
participant DB as "存储/缓存"
C->>G : GET /common/dataquery/realtime/getDtYcPage?page=1&rows=20&...
G->>Ctrl : getDtYcPage()
Ctrl->>Svc : GetDtYcPage(page, rows, stationMrid, bayMrids, equipmentMrids, types, keyword)
Svc->>DB : 查询配置与实时值
DB-->>Svc : 结果集+总数
Svc-->>Ctrl : 列表, total
Ctrl-->>C : YfkResponse{data : [], meta : {page, rows, total}}
```

**图示来源**
- [realtime_dataquery.go:139-175](file://internal/das-config-server/controller/dataquery/realtime_dataquery.go#L139-L175)

**章节来源**
- [realtime_dataquery.go:139-175](file://internal/das-config-server/controller/dataquery/realtime_dataquery.go#L139-L175)

## 详细接口说明

### 一、实时数据查询（/common/dataquery/realtime）
通用说明
- 分页参数：page（当前页）、rows（每页记录数）
- 筛选参数：stationMrid（厂站）、bayMrids（间隔，逗号分隔）、equipmentMrids（设备，逗号分隔）、types（量测类型，逗号分隔）、keyword（关键字模糊）
- 返回格式：YfkResponse，分页时附带meta信息

| 方法 | URL | 说明 | 主要参数 | 返回字段要点 |
|---|---|---|---|---|
| POST | /common/dataquery/realtime/data | 获取实时数据（批量mrid） | type, mridList | 实时值集合 |
| GET | /common/dataquery/realtime/getDtYxPage | 分页查询实时遥信 | page, rows, stationMrid, bayMrids, equipmentMrids, types, keyword, sourceType | 列表项含mrid/name/dtValue/dtQuality/updateTime等 |
| GET | /common/dataquery/realtime/getDtYx | 查询实时遥信（不分页） | 同上（无page/rows） | 同上 |
| GET | /common/dataquery/realtime/getDtYcPage | 分页查询实时遥测 | page, rows, stationMrid, bayMrids, equipmentMrids, types, keyword | 列表项含单位、量程、精度、dtValue等 |
| GET | /common/dataquery/realtime/getDtYc | 查询实时遥测（不分页） | 同上（无page/rows） | 同上 |
| GET | /common/dataquery/realtime/getDtCalcPage | 分页查询逻辑计算 | page, rows, stationMrid, bayMrids, equipmentMrids, evalTypes, keyword | 表达式、评估类型、实时值 |
| GET | /common/dataquery/realtime/getDtStatPage | 分页查询统计数据 | page, rows, stationMrid, equipmentMrids, types, keyword | 统计类型、周期、实时值 |
| GET | /common/dataquery/realtime/getSCDtYxPage | 数采上送原始遥信分页 | page, rows, stationMrid, bayMrids, equipmentMrids, types, keyword, sourceType(默认0) | 原始值、质量码、更新时间 |
| GET | /common/dataquery/realtime/pageDtYm | 分页查询遥脉 | page, rows, equipmentMrid, keyword | 最新值、单位、质量码 |
| GET | /common/dataquery/realtime/getStatisticData | 统计数据-配网 | stationMrid, feederMrid, radioAreaMrid | 发电/负荷/交换/反送等功率 |
| GET | /common/dataquery/realtime/getStatisticDataPlus | 统计数据Plus-配网 | subregionMrid, stationMrid, feederMrid, radioAreaMrid | 同上扩展 |
| GET | /common/dataquery/realtime/getRangeData | 可调能力-配网 | stationMrid, feederMrid, radioAreaMrid | 上调/下调能力、功率、SOC等 |
| GET | /common/dataquery/realtime/getRangeDataFromRedis | 可调能力-配网（Redis） | 同上 | 同上 |
| POST | /common/dataquery/realtime/getRangeDataList | 可调能力列表-配网 | body: []string(radioAreaMrids) | 列表项同可调能力VO |
| POST | /common/dataquery/realtime/getRadioAreaByType | 按类型查询台区 | body: {feederMrid, types} | 台区与变压器关系 |
| GET | /common/dataquery/realtime/getEquipmentFiveValue | 设备五遥数据 | equipmentMrid, type(YX/YC/YK/SET/DD), keyword, page, rows | 五值数据分页 |

调用示例
- 分页查询遥测：GET /common/dataquery/realtime/getDtYcPage?page=1&rows=20&stationMrid=xxx&keyword=电压
- 可调能力列表：POST /common/dataquery/realtime/getRangeDataList，body: ["ra001","ra002"]

**章节来源**
- [realtime_dataquery.go:14-35](file://internal/das-config-server/controller/dataquery/realtime_dataquery.go#L14-L35)
- [realtime_dataquery.go:57-74](file://internal/das-config-server/controller/dataquery/realtime_dataquery.go#L57-L74)
- [realtime_dataquery.go:92-108](file://internal/das-config-server/controller/dataquery/realtime_dataquery.go#L92-L108)
- [realtime_dataquery.go:124-137](file://internal/das-config-server/controller/dataquery/realtime_dataquery.go#L124-L137)
- [realtime_dataquery.go:154-175](file://internal/das-config-server/controller/dataquery/realtime_dataquery.go#L154-L175)
- [realtime_dataquery.go:190-209](file://internal/das-config-server/controller/dataquery/realtime_dataquery.go#L190-L209)
- [realtime_dataquery.go:226-247](file://internal/das-config-server/controller/dataquery/realtime_dataquery.go#L226-L247)
- [realtime_dataquery.go:263-283](file://internal/das-config-server/controller/dataquery/realtime_dataquery.go#L263-L283)
- [realtime_dataquery.go:301-329](file://internal/das-config-server/controller/dataquery/realtime_dataquery.go#L301-L329)
- [realtime_dataquery.go:343-361](file://internal/das-config-server/controller/dataquery/realtime_dataquery.go#L343-L361)
- [realtime_dataquery.go:374-385](file://internal/das-config-server/controller/dataquery/realtime_dataquery.go#L374-L385)
- [realtime_dataquery.go:396-409](file://internal/das-config-server/controller/dataquery/realtime_dataquery.go#L396-L409)
- [realtime_dataquery.go:422-433](file://internal/das-config-server/controller/dataquery/realtime_dataquery.go#L422-L433)
- [realtime_dataquery.go:444-457](file://internal/das-config-server/controller/dataquery/realtime_dataquery.go#L444-L457)
- [realtime_dataquery.go:471-483](file://internal/das-config-server/controller/dataquery/realtime_dataquery.go#L471-L483)
- [realtime_dataquery.go:496-507](file://internal/das-config-server/controller/dataquery/realtime_dataquery.go#L496-L507)
- [realtime_dataquery.go:518-530](file://internal/das-config-server/controller/dataquery/realtime_dataquery.go#L518-L530)
- [realtime_data.go:129-209](file://internal/das-config-server/api/dataquery_api/realtime_data.go#L129-L209)
- [realtime_data.go:298-395](file://internal/das-config-server/api/dataquery_api/realtime_data.go#L298-L395)
- [realtime_data.go:430-476](file://internal/das-config-server/api/dataquery_api/realtime_data.go#L430-L476)
- [realtime_data.go:397-428](file://internal/das-config-server/api/dataquery_api/realtime_data.go#L397-L428)
- [realtime_data.go:6-36](file://internal/das-config-server/api/dataquery_api/realtime_data.go#L6-L36)
- [realtime_data.go:38-102](file://internal/das-config-server/api/dataquery_api/realtime_data.go#L38-L102)
- [realtime_data.go:104-121](file://internal/das-config-server/api/dataquery_api/realtime_data.go#L104-L121)
- [realtime_data.go:477-492](file://internal/das-config-server/api/dataquery_api/realtime_data.go#L477-L492)

### 二、历史数据查询（/common/dataquery/history）
| 方法 | URL | 说明 | 主要参数 | 返回字段要点 |
|---|---|---|---|---|
| POST | /common/dataquery/history/listHisYcByCondition | 查询采集点历史数据 | body: {mridList[], beginTime, endTime} | 数据点数组（时间戳、格式化时间、值），总数 |
| POST | /common/dataquery/history/getYxStatisticData | 遥信统计数据 | body: {ids, statCycle, beginTime, endTime} | 数字量统计（0/1计数、跳变次数等） |
| GET | /common/dataquery/history/getHisotryYcLine | 历史遥测折线图 | maxCount, mrid, beginTime, endTime | 时序点集合（用于图表） |

调用示例
- 历史数据：POST /common/dataquery/history/listHisYcByCondition，body: {"mridList":["p001"],"beginTime":"2024-01-01 00:00:00","endTime":"2024-01-01 23:59:59"}

**章节来源**
- [history_data.go:47-72](file://internal/das-config-server/controller/dataquery/history_data.go#L47-L72)
- [history_data.go:83-106](file://internal/das-config-server/controller/dataquery/history_data.go#L83-L106)
- [history_data.go:117-140](file://internal/das-config-server/controller/dataquery/history_data.go#L117-L140)
- [history.go:5-62](file://internal/das-config-server/api/dataquery_api/history.go#L5-L62)
- [history.go:91-115](file://internal/das-config-server/api/dataquery_api/history.go#L91-L115)

### 三、统计数据查询（/common/dataquery/statistics）
| 方法 | URL | 说明 | 主要参数 | 返回字段要点 |
|---|---|---|---|---|
| POST | /common/dataquery/statistics/getConvergeData | 台区聚合数据 | body: []string(台区ID) | 光伏/储能/充电/沼气/风机/配变/常规负荷聚合 |
| GET | /common/dataquery/statistics/photovoltaicList | 光伏列表 | regionMrid | 用户数、容量、出力、消纳/外送等 |
| GET | /common/dataquery/statistics/photovoltaicPage | 光伏分页 | pageNum, pageSize, regionMrid | 同上分页 |
| GET | /common/dataquery/statistics/photovoltaicStationInfo | 光伏电站运行信息 | userMrid | 日/周/月/累计发电量、消纳率等 |
| GET | /common/dataquery/statistics/energyStorageList | 储能列表 | regionMrid | 装机容量、充放电功率、调节能力等 |
| GET | /common/dataquery/statistics/energyStoragePage | 储能分页 | pageNum, pageSize, regionMrid | 同上分页 |
| GET | /common/dataquery/statistics/energyStorageInfo | 储能电站运行信息 | userMrid | SOC、充放电次数、累计电量等 |
| GET | /common/dataquery/statistics/chargingList | 充电桩列表 | userMrid | 空闲/充电/故障数量、功率、电量、时长 |
| GET | /common/dataquery/statistics/chargingPowerLine | 充电桩功率曲线 | beginTime, endTime, mrid | 时序功率 |
| GET | /common/dataquery/statistics/userPowerLine | 用户功率曲线 | beginTime, endTime, mrid | 时序功率 |
| GET | /common/dataquery/statistics/storagePowerLine | 储能功率曲线 | beginTime, endTime, mrid | 时序功率 |
| GET | /common/dataquery/statistics/photovoltaicLine | 光伏功率曲线 | beginTime, endTime, subregionMrid | 时序功率 |
| GET | /common/dataquery/statistics/photovoltaicRadioLine | 光伏台区功率曲线 | beginTime, endTime, subregionMrid | 时序功率 |
| GET | /common/dataquery/statistics/transformerPowerLine | 配变功率曲线 | beginTime, endTime, lineId | 时序功率 |
| GET | /common/dataquery/statistics/powerLineByCondition | 按条件功率曲线 | beginTime, endTime, subregionMrid?, stationMird?, feederMrid?, radioAreaMrid?, type | 多源聚合曲线 |
| POST | /common/dataquery/statistics/getRealPowerByFeeders | 按馈线聚合实时功率 | body: []string(馈线MRID) | 各馈线实时功率 |
| POST | /common/dataquery/statistics/getHistoryPowerByFeeders | 按馈线聚合历史功率 | body: {beginTime, endTime, feeders[], type?} | 各馈线历史功率 |
| GET | /common/dataquery/statistics/powerLineBySubregion | 区域下聚合功率曲线 | beginTime, endTime, subregionMrid?, stationMird?, feederMrid?, radioAreaMrid? | 时序功率 |
| GET | /common/dataquery/statistics/biogasStationInfo | 沼气电站运行信息 | userMrid | 运行状态、发电量等 |
| GET | /common/dataquery/statistics/windStationInfo | 风机电站运行信息 | userMrid | 运行状态、发电量等 |
| GET | /common/dataquery/statistics/getStateOfCharge | 剩余电量与时间 | feeders[] | 剩余电量(kWh)、剩余时间(h) |
| GET | /common/dataquery/statistics/getHomePageParams | 首页新能源参数 | subregionMrid | 当日/累计发电量、消纳率、绿电占比 |
| POST | /common/dataquery/statistics/getConsumeRate | 台区光伏消纳率 | body: []string(台区MRID) | 各台区消纳率 |
| GET | /common/dataquery/statistics/getConventionLoadLine | 区域常规负荷曲线 | beginTime, endTime, subregionMrid | 时序功率 |
| GET | /common/dataquery/statistics/getCourtsList | 馈线下光伏或负荷台区列表 | feederId, type | 台区列表 |
| GET | /common/dataquery/statistics/getStorageAdjustment | 区域储能上下调节能力 | subregionMrid | 各台区容量/功率/调节能力 |
| GET | /common/dataquery/statistics/getCourtsListByType | 指定类型设备台区列表 | feederId, type | 台区列表 |

调用示例
- 光伏功率曲线：GET /common/dataquery/statistics/photovoltaicLine?beginTime=2024-01-01%2000:00:00&endTime=2024-01-01%2023:59:59&subregionMrid=sub001
- 按馈线聚合历史功率：POST /common/dataquery/statistics/getHistoryPowerByFeeders，body: {"beginTime":"2024-01-01 00:00:00","endTime":"2024-01-01 23:59:59","feeders":["f001","f002"],"type":"PHOTOVOLTAIC"}

**章节来源**
- [statistics.go:66-86](file://internal/das-config-server/controller/dataquery/statistics.go#L66-L86)
- [statistics.go:88-108](file://internal/das-config-server/controller/dataquery/statistics.go#L88-L108)
- [statistics.go:110-131](file://internal/das-config-server/controller/dataquery/statistics.go#L110-L131)
- [statistics.go:133-153](file://internal/das-config-server/controller/dataquery/statistics.go#L133-L153)
- [statistics.go:155-171](file://internal/das-config-server/controller/dataquery/statistics.go#L155-L171)
- [statistics.go:173-194](file://internal/das-config-server/controller/dataquery/statistics.go#L173-L194)
- [statistics.go:196-216](file://internal/das-config-server/controller/dataquery/statistics.go#L196-L216)
- [statistics.go:218-238](file://internal/das-config-server/controller/dataquery/statistics.go#L218-L238)
- [statistics.go:240-265](file://internal/das-config-server/controller/dataquery/statistics.go#L240-L265)
- [statistics.go:267-292](file://internal/das-config-server/controller/dataquery/statistics.go#L267-L292)
- [statistics.go:294-319](file://internal/das-config-server/controller/dataquery/statistics.go#L294-L319)
- [statistics.go:321-346](file://internal/das-config-server/controller/dataquery/statistics.go#L321-L346)
- [statistics.go:348-373](file://internal/das-config-server/controller/dataquery/statistics.go#L348-L373)
- [statistics.go:375-400](file://internal/das-config-server/controller/dataquery/statistics.go#L375-L400)
- [statistics.go:402-440](file://internal/das-config-server/controller/dataquery/statistics.go#L402-L440)
- [statistics.go:442-463](file://internal/das-config-server/controller/dataquery/statistics.go#L442-L463)
- [statistics.go:465-512](file://internal/das-config-server/controller/dataquery/statistics.go#L465-L512)
- [statistics.go:514-550](file://internal/das-config-server/controller/dataquery/statistics.go#L514-L550)
- [statistics.go:552-573](file://internal/das-config-server/controller/dataquery/statistics.go#L552-L573)
- [statistics.go:575-596](file://internal/das-config-server/controller/dataquery/statistics.go#L575-L596)
- [statistics.go:598-619](file://internal/das-config-server/controller/dataquery/statistics.go#L598-L619)
- [statistics.go:621-642](file://internal/das-config-server/controller/dataquery/statistics.go#L621-L642)
- [statistics.go:644-665](file://internal/das-config-server/controller/dataquery/statistics.go#L644-L665)
- [statistics.go:667-692](file://internal/das-config-server/controller/dataquery/statistics.go#L667-L692)
- [statistics.go:694-717](file://internal/das-config-server/controller/dataquery/statistics.go#L694-L717)
- [statistics.go:719-739](file://internal/das-config-server/controller/dataquery/statistics.go#L719-L739)
- [statistics.go:741-765](file://internal/das-config-server/controller/dataquery/statistics.go#L741-L765)
- [statistics.go:3-28](file://internal/das-config-server/api/dataquery_api/statistics.go#L3-L28)
- [statistics.go:30-97](file://internal/das-config-server/api/dataquery_api/statistics.go#L30-L97)
- [statistics.go:99-154](file://internal/das-config-server/api/dataquery_api/statistics.go#L99-L154)
- [statistics.go:156-274](file://internal/das-config-server/api/dataquery_api/statistics.go#L156-L274)
- [statistics.go:276-325](file://internal/das-config-server/api/dataquery_api/statistics.go#L276-L325)
- [statistics.go:327-346](file://internal/das-config-server/api/dataquery_api/statistics.go#L327-L346)
- [statistics.go:348-358](file://internal/das-config-server/api/dataquery_api/statistics.go#L348-L358)
- [statistics.go:360-379](file://internal/das-config-server/api/dataquery_api/statistics.go#L360-L379)
- [statistics.go:381-388](file://internal/das-config-server/api/dataquery_api/statistics.go#L381-L388)
- [statistics.go:390-403](file://internal/das-config-server/api/dataquery_api/statistics.go#L390-L403)
- [statistics.go:405-412](file://internal/das-config-server/api/dataquery_api/statistics.go#L405-L412)
- [statistics.go:414-437](file://internal/das-config-server/api/dataquery_api/statistics.go#L414-L437)

### 四、数据导出（/common/dataquery/export）
| 方法 | URL | 说明 | 主要参数 | 返回字段要点 |
|---|---|---|---|---|
| GET | /common/dataquery/export/getPropsByType | 查询指定设备类型的属性 | equipmentType?, equipmentSmallType? | 属性枚举列表 |
| POST | /common/dataquery/export/queryHistoryListPage | 分页查询历史数据 | body: ExportDataDTO（站点/馈线/台区/设备/属性/时间/分页） | 分页结果（data, page, rows, total, pages） |
| POST | /common/dataquery/export/exportExcel | 导出历史遥测数据到Excel | body: ExportDataDTO | 直接下载Excel文件 |

ExportDataDTO字段
- stationId, feederId, radioAreaId, equipmentType, equipmentSmallType, equipmentId, equipmentPropId
- beginTime, endTime（格式：yyyy-MM-dd HH:mm:ss）
- pageIndex, pageSize, prop

调用示例
- 分页查询：POST /common/dataquery/export/queryHistoryListPage，body: {"stationId":"s001","beginTime":"2024-01-01 00:00:00","endTime":"2024-01-01 23:59:59","pageIndex":1,"pageSize":100}
- 导出Excel：同上body，调用 /common/dataquery/export/exportExcel

**章节来源**
- [export_data.go:47-69](file://internal/das-config-server/controller/dataquery/export_data.go#L47-L69)
- [export_data.go:77-91](file://internal/das-config-server/controller/dataquery/export_data.go#L77-L91)
- [export_data.go:99-111](file://internal/das-config-server/controller/dataquery/export_data.go#L99-L111)
- [export_data.go:3-40](file://internal/das-config-server/api/dataquery_api/export_data.go#L3-L40)
- [export_data.go:42-58](file://internal/das-config-server/api/dataquery_api/export_data.go#L42-L58)
- [export_data.go:60-88](file://internal/das-config-server/api/dataquery_api/export_data.go#L60-L88)

### 五、馈线监视（/monitor/feeder）
| 方法 | URL | 说明 | 主要参数 | 返回字段要点 |
|---|---|---|---|---|
| GET | /monitor/feeder/radioAreaList | 通过馈线mrid获取实时台区数据 | feederMrid | 台区列表（负载率、电压、停电数等） |
| GET | /monitor/feeder/lineOperatingByFeederMrid | 线路运行数据 | feederMrid | 线路运行指标 |
| GET | /monitor/feeder/areaOperationByFeederMrid | 台区运行状态数据 | feederMrid | 台区汇总状态 |
| GET | /monitor/feeder/electricityUserByFeederMrid | 用电用户状态数据 | feederMrid | 用户状态汇总 |

**章节来源**
- [feeder_monitor.go:46-60](file://internal/das-config-server/controller/dataquery/feeder_monitor.go#L46-L60)
- [feeder_monitor.go:71-85](file://internal/das-config-server/controller/dataquery/feeder_monitor.go#L71-L85)
- [feeder_monitor.go:96-110](file://internal/das-config-server/controller/dataquery/feeder_monitor.go#L96-L110)
- [feeder_monitor.go:121-135](file://internal/das-config-server/controller/dataquery/feeder_monitor.go#L121-L135)

### 六、微网监视（/common/dataquery/network）
| 方法 | URL | 说明 | 主要参数 | 返回字段要点 |
|---|---|---|---|---|
| GET | /common/dataquery/network/getMonitorData | 微网监视总览 | powerAreaMrid | 总览指标 |
| GET | /common/dataquery/network/getMonitorHistoryData | 微网监视功率曲线 | beginTime, endTime, powerAreaMrid | 时序功率 |
| GET | /common/dataquery/network/getNetworkHistoryData | 并网点监视曲线 | beginTime, endTime, powerAreaMrid | 时序功率 |
| GET | /common/dataquery/network/getRunData | 运行信息-配网 | powerAreaMrid | 运行统计 |
| GET | /common/dataquery/network/getAdjustRange | 可调能力-配网 | powerAreaMrid | 可调能力 |
| GET | /common/dataquery/network/getBreakerStatus | 可控断路器状态 | powerAreaMrid | 开关状态 |
| GET | /common/dataquery/network/getRealTimeData | 微网当前实时数据 | powerAreaMrid | 实时数据 |
| GET | /common/dataquery/network/getNetworkDataVo | 微电网实时数据-彭家沟 | powerAreaMrid | 实时数据 |
| GET | /common/dataquery/network/getNetworkEquipment | 微电网绑定设备 | powerAreaMrid, type?, smallType? | 设备列表 |
| GET | /common/dataquery/network/getNetworkPower | 用电成本-彭家沟 | powerAreaMrid | 成本信息 |
| GET | /common/dataquery/network/getStrategyMonitor | 策略监视详情 | powerAreaMrid | 策略详情 |

**章节来源**
- [micro_network.go:50-59](file://internal/das-config-server/controller/dataquery/micro_network.go#L50-L59)
- [micro_network.go:72-83](file://internal/das-config-server/controller/dataquery/micro_network.go#L72-L83)
- [micro_network.go:96-107](file://internal/das-config-server/controller/dataquery/micro_network.go#L96-L107)
- [micro_network.go:118-127](file://internal/das-config-server/controller/dataquery/micro_network.go#L118-L127)
- [micro_network.go:138-147](file://internal/das-config-server/controller/dataquery/micro_network.go#L138-L147)
- [micro_network.go:158-167](file://internal/das-config-server/controller/dataquery/micro_network.go#L158-L167)
- [micro_network.go:178-187](file://internal/das-config-server/controller/dataquery/micro_network.go#L178-L187)
- [micro_network.go:198-207](file://internal/das-config-server/controller/dataquery/micro_network.go#L198-L207)
- [micro_network.go:220-244](file://internal/das-config-server/controller/dataquery/micro_network.go#L220-L244)
- [micro_network.go:255-264](file://internal/das-config-server/controller/dataquery/micro_network.go#L255-L264)
- [micro_network.go:275-284](file://internal/das-config-server/controller/dataquery/micro_network.go#L275-L284)

### 七、台区监视（/monitor/radioArea）
| 方法 | URL | 说明 | 主要参数 | 返回字段要点 |
|---|---|---|---|---|
| POST | /monitor/radioArea/getRadioUserList | 通过用户mrid获取聚合数据 | body: []string(userIds) | 用户聚合功率等 |
| GET | /monitor/radioArea/getHistroyUserList | 台区历史数据曲线 | beginTime, endTime, mrid | 时序数据 |
| GET | /monitor/radioArea/getHistoryBreakerList | 出线侧开关历史曲线 | beginTime, endTime, mrid | 时序数据 |
| GET | /monitor/radioArea/getRadioResource | 台区资源 | mrid | 光伏/储能/充电桩/风机/沼气容量 |

**章节来源**
- [radio_area_monitor.go:43-57](file://internal/das-config-server/controller/dataquery/radio_area_monitor.go#L43-L57)
- [radio_area_monitor.go:70-87](file://internal/das-config-server/controller/dataquery/radio_area_monitor.go#L70-L87)
- [radio_area_monitor.go:100-117](file://internal/das-config-server/controller/dataquery/radio_area_monitor.go#L100-L117)
- [radio_area_monitor.go:128-143](file://internal/das-config-server/controller/dataquery/radio_area_monitor.go#L128-L143)
- [history.go:64-89](file://internal/das-config-server/api/dataquery_api/history.go#L64-L89)

### 八、运行监视（/monitor/operation）
| 方法 | URL | 说明 | 主要参数 | 返回字段要点 |
|---|---|---|---|---|
| GET | /monitor/operation/powerLineOperationByMrid | 线路运行状态 | type(子区域/供区), mrid | 线路运行指标 |
| GET | /monitor/operation/areaOperationByMrid | 台区运行状态 | type(子区域/供区/馈线), mrid | 台区汇总 |
| GET | /monitor/operation/electricityUserByMrid | 用电用户状态 | type, mrid | 用户状态汇总 |
| GET | /monitor/operation/powerLineOperationList | 线路状态列表 | mrid, keyWords?, status? | 线路列表及状态 |
| GET | /monitor/operation/getRadioAreaStatusByMrid | 台区状态详情 | mrid, status, type | 台区异常明细 |
| GET | /monitor/operation/getPowerLineStatusByMrid | 线路状态详情 | mrid, status, type | 线路异常明细 |
| GET | /monitor/operation/getOffPowerUserByMrid | 用户停电数据 | mrid, type(特级/一级/二级重要) | 停电用户明细 |
| GET | /monitor/operation/getFeederQualifiedInfo | 线路电压合格率 | mrid | 合格率与详情 |
| GET | /monitor/operation/getTransformerQualifiedInfo | 配变电压合格率 | mrid | 合格率与详情 |

**章节来源**
- [operation_monitor.go:51-67](file://internal/das-config-server/controller/dataquery/operation_monitor.go#L51-L67)
- [operation_monitor.go:81-97](file://internal/das-config-server/controller/dataquery/operation_monitor.go#L81-L97)
- [operation_monitor.go:111-127](file://internal/das-config-server/controller/dataquery/operation_monitor.go#L111-L127)
- [operation_monitor.go:142-159](file://internal/das-config-server/controller/dataquery/operation_monitor.go#L142-L159)
- [operation_monitor.go:174-191](file://internal/das-config-server/controller/dataquery/operation_monitor.go#L174-L191)
- [operation_monitor.go:206-223](file://internal/das-config-server/controller/dataquery/operation_monitor.go#L206-L223)
- [operation_monitor.go:237-253](file://internal/das-config-server/controller/dataquery/operation_monitor.go#L237-L253)
- [operation_monitor.go:266-276](file://internal/das-config-server/controller/dataquery/operation_monitor.go#L266-L276)
- [operation_monitor.go:289-299](file://internal/das-config-server/controller/dataquery/operation_monitor.go#L289-L299)

## 依赖分析
- 控制器依赖服务接口，服务实现负责数据访问与聚合。
- DTO/VO定义位于api/dataquery_api包，作为HTTP层与服务层的契约。
- 部分实时能力从Redis读取以提升性能（如可调能力）。

```mermaid
classDiagram
class RealtimeDataQueryController
class HistoryController
class StatisticsController
class ExportDataController
class FeederMonitoringController
class MicroNetworkController
class RadioAreaMonitorController
class OperationMonitoringController
class RealtimeDTO
class HistoryDTO
class StatisticsDTO
class ExportDTO
RealtimeDataQueryController --> RealtimeDTO : "使用"
HistoryController --> HistoryDTO : "使用"
StatisticsController --> StatisticsDTO : "使用"
ExportDataController --> ExportDTO : "使用"
```

**图示来源**
- [realtime_dataquery.go:37-45](file://internal/das-config-server/controller/dataquery/realtime_dataquery.go#L37-L45)
- [history_data.go:24-34](file://internal/das-config-server/controller/dataquery/history_data.go#L24-L34)
- [statistics.go:54-64](file://internal/das-config-server/controller/dataquery/statistics.go#L54-L64)
- [export_data.go:29-38](file://internal/das-config-server/controller/dataquery/export_data.go#L29-L38)
- [feeder_monitor.go:25-35](file://internal/das-config-server/controller/dataquery/feeder_monitor.go#L25-L35)
- [micro_network.go:31-39](file://internal/das-config-server/controller/dataquery/micro_network.go#L31-L39)
- [radio_area_monitor.go:24-32](file://internal/das-config-server/controller/dataquery/radio_area_monitor.go#L24-L32)
- [operation_monitor.go:29-37](file://internal/das-config-server/controller/dataquery/operation_monitor.go#L29-L37)

**章节来源**
- [realtime_dataquery.go:37-45](file://internal/das-config-server/controller/dataquery/realtime_dataquery.go#L37-L45)
- [history_data.go:24-34](file://internal/das-config-server/controller/dataquery/history_data.go#L24-L34)
- [statistics.go:54-64](file://internal/das-config-server/controller/dataquery/statistics.go#L54-L64)
- [export_data.go:29-38](file://internal/das-config-server/controller/dataquery/export_data.go#L29-L38)
- [feeder_monitor.go:25-35](file://internal/das-config-server/controller/dataquery/feeder_monitor.go#L25-L35)
- [micro_network.go:31-39](file://internal/das-config-server/controller/dataquery/micro_network.go#L31-L39)
- [radio_area_monitor.go:24-32](file://internal/das-config-server/controller/dataquery/radio_area_monitor.go#L24-L32)
- [operation_monitor.go:29-37](file://internal/das-config-server/controller/dataquery/operation_monitor.go#L29-L37)

## 性能考虑
- 优先使用分页接口（page/rows）避免一次性拉取大量数据。
- 对高频实时数据（如可调能力）可使用Redis直读接口以降低数据库压力。
- 批量查询优于循环单条查询（如getRangeDataList、getRealPowerByFeeders）。
- 时间范围尽量精确，避免过大窗口导致数据量激增。
- 合理使用keyword与类型过滤减少无效扫描。
- 导出大文件建议使用分页预检与异步任务（若后续扩展）。

[本节为通用指导，不直接分析具体文件]

## 故障排查指南
- 参数校验失败：检查必填参数是否缺失或类型错误（如pageNum/pageSize需为正整数）。
- 空结果：确认mrid/regionMrid/feederMrid等标识是否存在；必要时先调用列表接口验证。
- 时间格式：确保beginTime/endTime为“yyyy-MM-dd HH:mm:ss”。
- 权限与数据可见性：某些接口受区域/厂站维度限制，确认传入mrid是否在授权范围内。
- Redis一致性：可调能力从Redis读取时，若数据未更新，可回退至非Redis接口或刷新缓存。

**章节来源**
- [realtime_dataquery.go:154-175](file://internal/das-config-server/controller/dataquery/realtime_dataquery.go#L154-L175)
- [statistics.go:118-131](file://internal/das-config-server/controller/dataquery/statistics.go#L118-L131)
- [export_data.go:77-91](file://internal/das-config-server/controller/dataquery/export_data.go#L77-L91)

## 结论
本API文档覆盖了数据查询模块的核心能力，包括实时、历史、统计、导出与多类监视场景。通过统一的响应结构与分页机制，结合批量查询与时间范围过滤，可满足多种前端与集成需求。建议在大规模数据场景下采用分页与批量接口，并结合Redis直读提升性能。

[本节为总结，不直接分析具体文件]

## 附录
- 通用分页元信息：meta包含total、hasNext、pageState（特定数据库）等。
- 通用响应体：YfkResponse包含code、msg、data、meta。
- 常用枚举：设备类型（PHOTOVOLTAIC/WIND/STORAGE/CHARGING/TRANSFORMER/BIOGAS）在统计接口中使用。

**章节来源**
- [realtime_dataquery.go:139-175](file://internal/das-config-server/controller/dataquery/realtime_dataquery.go#L139-L175)
- [statistics.go:402-440](file://internal/das-config-server/controller/dataquery/statistics.go#L402-L440)