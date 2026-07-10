# 遥控数据点API

<cite>
**本文引用的文件**   
- [scada_yk_controller.go](file://internal/das-config-server/controller/scada/scada_yk_controller.go)
- [control.go](file://internal/das-config-server/go-control/model/control.go)
- [mq_msg_handler.go](file://internal/das-config-server/go-control/service/mq_msg_handler.go)
- [select_task.go](file://internal/das-config-server/go-control/service/select_task.go)
- [execute_task.go](file://internal/das-config-server/go-control/service/execute_task.go)
- [direct_ctrl_task.go](file://internal/das-config-server/go-control/service/direct_ctrl_task.go)
- [base_task.go](file://internal/das-config-server/go-control/service/base_task.go)
- [yk_point_locker.go](file://internal/das-config-server/go-control/service/yk_point_locker.go)
- [yk_common_util.go](file://internal/das-config-server/go-control/util/yk_common_util.go)
- [yk_cmd_dto.go](file://internal/das-fault-server/api/yk_cmd_dto.go)
</cite>

## 目录
1. [简介](#简介)
2. [项目结构](#项目结构)
3. [核心组件](#核心组件)
4. [架构总览](#架构总览)
5. [详细组件分析](#详细组件分析)
6. [依赖关系分析](#依赖关系分析)
7. [性能与可靠性](#性能与可靠性)
8. [故障排查指南](#故障排查指南)
9. [结论](#结论)
10. [附录：接口清单与安全策略](#附录接口清单与安全策略)

## 简介
本文件面向SCADA遥控(yk)数据点的配置管理与控制执行，覆盖以下能力：
- 遥控点配置的增删改查、批量更新与描述查询
- 两步式控制（选择-执行）、直接控制（一键顺控）流程
- 权限校验、闭锁条件检查（挂牌、防误、控0/控1允许条件）
- 命令下发、执行结果反馈与异常处理机制
- 安全策略与调用示例

## 项目结构
- 配置管理HTTP接口集中在配置服务控制器中，提供对遥控点配置的CRUD与分页查询等能力。
- 控制执行走消息驱动：网关代理转发MQ消息至控制服务，由消息处理器解析并调度任务，最终通过采集前置或设备侧完成动作并将结果回推前端。

```mermaid
graph TB
UI["前端界面"] --> GW["网关代理(MQ)"]
GW --> MQH["控制服务消息处理器<br/>mq_msg_handler.go"]
MQH --> SEL["预置任务<br/>select_task.go"]
MQH --> EXE["执行任务<br/>execute_task.go"]
MQH --> DC["直接控制任务<br/>direct_ctrl_task.go"]
SEL --> LOCK["点锁定器<br/>yk_point_locker.go"]
EXE --> LOCK
DC --> LOCK
SEL --> BASE["基础任务逻辑<br/>base_task.go"]
EXE --> BASE
DC --> BASE
BASE --> MQTT["MQTT推送结果到前端"]
BASE --> REDIS["Redis缓存(配置/临时结果)"]
```

**图表来源**
- [mq_msg_handler.go:44-244](file://internal/das-config-server/go-control/service/mq_msg_handler.go#L44-L244)
- [select_task.go:21-91](file://internal/das-config-server/go-control/service/select_task.go#L21-L91)
- [execute_task.go:22-92](file://internal/das-config-server/go-control/service/execute_task.go#L22-L92)
- [direct_ctrl_task.go:21-127](file://internal/das-config-server/go-control/service/direct_ctrl_task.go#L21-L127)
- [base_task.go:465-566](file://internal/das-config-server/go-control/service/base_task.go#L465-L566)
- [yk_point_locker.go:26-71](file://internal/das-config-server/go-control/service/yk_point_locker.go#L26-L71)

**章节来源**
- [scada_yk_controller.go:24-38](file://internal/das-config-server/controller/scada/scada_yk_controller.go#L24-L38)
- [mq_msg_handler.go:44-244](file://internal/das-config-server/go-control/service/mq_msg_handler.go#L44-L244)

## 核心组件
- 配置控制器：提供遥控点配置的HTTP接口（新增、更新、删除、分页、按MRID查询、允许值描述获取）。
- 消息处理器：接收网关转发的控制请求，进行参数校验、权限校验、两步式顺序控制校验、点锁定、任务提交与超时监控。
- 任务模型：预置任务、执行任务、直接控制任务；统一继承自基础任务，封装统计、记录、响应推送等通用逻辑。
- 点锁定器：基于Redis实现点级互斥与“选择-执行”状态关联，保证同一时刻仅一个用户/进程对某点进行关键操作。
- 公共工具：操作类型映射、数据校验、双遥控点识别、进程ID获取等。

**章节来源**
- [scada_yk_controller.go:24-38](file://internal/das-config-server/controller/scada/scada_yk_controller.go#L24-L38)
- [mq_msg_handler.go:44-244](file://internal/das-config-server/go-control/service/mq_msg_handler.go#L44-L244)
- [select_task.go:21-91](file://internal/das-config-server/go-control/service/select_task.go#L21-L91)
- [execute_task.go:22-92](file://internal/das-config-server/go-control/service/execute_task.go#L22-L92)
- [direct_ctrl_task.go:21-127](file://internal/das-config-server/go-control/service/direct_ctrl_task.go#L21-L127)
- [base_task.go:35-123](file://internal/das-config-server/go-control/service/base_task.go#L35-L123)
- [yk_point_locker.go:26-71](file://internal/das-config-server/go-control/service/yk_point_locker.go#L26-L71)
- [yk_common_util.go:128-160](file://internal/das-config-server/go-control/util/yk_common_util.go#L128-L160)

## 架构总览
控制流采用“消息驱动+任务编排”的架构：
- 前端通过网关代理发送MQ消息，消息包含操作人、时间戳、UUID、token及具体遥控数据。
- 控制服务解析消息后，根据type创建对应任务（预置/执行/直接控制），并进行权限与闭锁检查。
- 任务执行完成后，将结果写入Redis并通过MQTT推送给前端，同时生成操作记录。

```mermaid
sequenceDiagram
participant UI as "前端"
participant GW as "网关代理"
participant MQH as "消息处理器"
participant TSK as "任务(预置/执行/直控)"
participant LCK as "点锁定器"
participant DB as "Redis/数据库"
participant MQTT as "MQTT"
UI->>GW : 发送控制请求(JSON)
GW-->>MQH : 转发MQ消息
MQH->>MQH : 参数校验/过期检查
MQH->>MQH : 权限校验(可选)
alt 执行(type=Execute)
MQH->>LCK : 校验是否存在有效预置锁
LCK-->>MQH : 返回校验结果
end
MQH->>LCK : 锁定点(非预置或预置失败时清理)
MQH->>TSK : 提交任务
TSK->>DB : 读取配置/实时数据
TSK->>TSK : 闭锁检查(挂牌/防误/允许条件)
TSK-->>MQH : 执行结果(YKRspResult, Reason)
MQH->>DB : 保存临时结果
MQH->>MQTT : 推送结果到前端
```

**图表来源**
- [mq_msg_handler.go:44-244](file://internal/das-config-server/go-control/service/mq_msg_handler.go#L44-L244)
- [select_task.go:21-91](file://internal/das-config-server/go-control/service/select_task.go#L21-L91)
- [execute_task.go:22-92](file://internal/das-config-server/go-control/service/execute_task.go#L22-L92)
- [direct_ctrl_task.go:21-127](file://internal/das-config-server/go-control/service/direct_ctrl_task.go#L21-L127)
- [base_task.go:465-566](file://internal/das-config-server/go-control/service/base_task.go#L465-L566)
- [yk_point_locker.go:26-71](file://internal/das-config-server/go-control/service/yk_point_locker.go#L26-L71)

## 详细组件分析

### 配置管理接口（HTTP）
- 路由前缀：/config/scada/yk
- 方法列表与说明：
  - POST /config/scada/yk/add：新增遥控点配置
  - PATCH /config/scada/yk/update：更新遥控点配置
  - PATCH /config/scada/yk/batchUpdateDeploy：批量更新部署
  - PATCH /config/scada/yk/updatePrefix：更新前缀（未使用）
  - POST /config/scada/yk/batchReplacePrefixAndName：批量替换前缀与名称（未使用）
  - POST /config/scada/yk/batchUpdate：批量更新（未使用）
  - POST /config/scada/yk/delete：删除遥控点配置
  - POST /config/scada/yk/batchDelete：批量删除
  - GET /config/scada/yk/page：分页查询
  - POST /config/scada/yk/findByMrid：按MRID查询
  - GET /config/scada/yk/getOffOnAllowDesc：获取允许值描述

请求/响应模式：
- 请求体：遵循各DTO定义（如TScadaYk、BatchUpdateYkDTO、BatchDeleteMridsDTO等）
- 响应体：统一包装为YFK响应格式（code/msg/data/success）

注意：
- 分页接口支持rows等分页参数
- 允许值描述接口通过offAllow/onAllow查询

**章节来源**
- [scada_yk_controller.go:24-38](file://internal/das-config-server/controller/scada/scada_yk_controller.go#L24-L38)
- [scada_yk_controller.go:40-244](file://internal/das-config-server/controller/scada/scada_yk_controller.go#L40-L244)

### 控制执行接口（MQ消息）
- 入口：网关代理转发MQ消息至控制服务
- 消息标签：控制类(tagType=Control)、配网总召(tagType=Pwcall)、配网参数(tagType=Pwparam)
- 控制类型(type)：取消(0)、预置(1)、执行(2)、直接控制(3)
- 请求体字段（CtrlReqInfo.Data[]）：
  - mrid：点唯一标识
  - value：控制值（0分/1合）
  - type：控制类型
  - outTime：超时时间（毫秒）
  - checkFlag：是否进行控后状态判断
  - associateMridType：关联点类型（遥信/遥测）
  - associateMrid：关联点ID
  - beforeValue/afterValue：前后值（可选）
  - extend：扩展字段（如双席标志）
  - name/equipmentMrid：名称与设备标识（可选）

响应与结果：
- 结果码：成功(1)/失败(0)/超时(2)/未知(-1)
- 原因信息：reason
- 结果推送：通过MQTT主题/UIOT/Yk/Response/{uuid}推送前端
- 临时结果：保存在Redis键空间/tmp_control_result:{uuid}:{mrid}

**章节来源**
- [mq_msg_handler.go:44-244](file://internal/das-config-server/go-control/service/mq_msg_handler.go#L44-L244)
- [control.go:186-278](file://internal/das-config-server/go-control/model/control.go#L186-L278)
- [base_task.go:509-566](file://internal/das-config-server/go-control/service/base_task.go#L509-L566)

### 两步式控制（选择-执行）
- 预置成功后在Redis中设置点锁定信息，包含操作类型、操作者、进程ID、任务ID等
- 执行前校验：
  - 必须存在有效的预置锁
  - 锁定的操作类型必须是预置
  - 当前进程与预置进程一致
  - 预置任务已完成
- 若任一条件不满足，则拒绝执行并返回相应原因

```mermaid
flowchart TD
Start(["开始"]) --> CheckLock["检查是否存在预置锁"]
CheckLock --> LockExist{"存在锁?"}
LockExist --> |否| Reject1["拒绝: 请先执行预置"]
LockExist --> |是| CheckType["检查锁类型为预置?"]
CheckType --> |否| Reject2["拒绝: 正在执行其他操作"]
CheckType --> |是| CheckProc["检查是否为同一进程"]
CheckProc --> |否| Reject3["拒绝: 不在同一进程"]
CheckProc --> |是| CheckDone["检查预置任务是否完成"]
CheckDone --> |否| Reject4["拒绝: 预置未完成"]
CheckDone --> |是| Allow["允许执行"]
Reject1 --> End(["结束"])
Reject2 --> End
Reject3 --> End
Reject4 --> End
Allow --> End
```

**图表来源**
- [mq_msg_handler.go:152-194](file://internal/das-config-server/go-control/service/mq_msg_handler.go#L152-L194)
- [yk_point_locker.go:53-71](file://internal/das-config-server/go-control/service/yk_point_locker.go#L53-L71)

**章节来源**
- [mq_msg_handler.go:152-194](file://internal/das-config-server/go-control/service/mq_msg_handler.go#L152-L194)
- [yk_point_locker.go:53-71](file://internal/das-config-server/go-control/service/yk_point_locker.go#L53-L71)

### 直接控制（一键顺控）
- 直接控制任务内部自动组合“预置+执行”，不受配置中的控制方式影响
- 预置失败则直接返回失败；预置成功后立即执行执行任务
- 适用于需要快速一次完成的场景

```mermaid
sequenceDiagram
participant MQH as "消息处理器"
participant DC as "直接控制任务"
participant SEL as "预置任务"
participant EXE as "执行任务"
MQH->>DC : 创建DirectCtrlTask
DC->>SEL : 复制任务信息并设置为预置
SEL->>SEL : DoTask(预置)
alt 预置成功
DC->>EXE : 复制任务信息并设置为执行
EXE->>EXE : DoTask(执行)
else 预置失败
DC-->>MQH : 返回失败
end
```

**图表来源**
- [direct_ctrl_task.go:77-116](file://internal/das-config-server/go-control/service/direct_ctrl_task.go#L77-L116)

**章节来源**
- [direct_ctrl_task.go:21-127](file://internal/das-config-server/go-control/service/direct_ctrl_task.go#L21-L127)

### 权限校验与闭锁条件
- 权限校验：
  - 可跳过全局校验或指定用户校验
  - 校验token有效性，查询用户信息与权限列表
  - 无权限则拒绝并返回原因
- 闭锁条件：
  - 挂牌检查：若设备挂牌且禁止控制，则拒绝
  - 防误校验：根据设备或点配置开关决定是否调用防误服务
  - 控0/控1允许条件：根据表达式mridType:mrid=value进行条件匹配

```mermaid
flowchart TD
S(["开始"]) --> Perm["权限校验(可选)"]
Perm --> Tag["挂牌检查"]
Tag --> Fw["防误校验(可选)"]
Fw --> OnOff["控0/控1允许条件校验"]
OnOff --> Result{"全部通过?"}
Result --> |否| Deny["拒绝并返回原因"]
Result --> |是| Pass["允许继续执行"]
```

**图表来源**
- [mq_msg_handler.go:113-142](file://internal/das-config-server/go-control/service/mq_msg_handler.go#L113-L142)
- [base_task.go:692-743](file://internal/das-config-server/go-control/service/base_task.go#L692-L743)
- [base_task.go:810-867](file://internal/das-config-server/go-control/service/base_task.go#L810-L867)

**章节来源**
- [mq_msg_handler.go:113-142](file://internal/das-config-server/go-control/service/mq_msg_handler.go#L113-L142)
- [base_task.go:692-743](file://internal/das-config-server/go-control/service/base_task.go#L692-L743)
- [base_task.go:810-867](file://internal/das-config-server/go-control/service/base_task.go#L810-L867)

### 双遥控点与关联点检查
- 双遥控点：当配置为非采集点且存在于双遥控配置表时，根据value选择实际下发的控分/控合点，并将下发值固定为1
- 关联点检查：
  - 控后状态开关开启时，根据关联点类型（遥信/遥测）进行值变化等待与校验
  - 若为遥测，记录控制前的实时值用于对比

**章节来源**
- [base_task.go:745-808](file://internal/das-config-server/go-control/service/base_task.go#L745-L808)
- [execute_task.go:139-162](file://internal/das-config-server/go-control/service/execute_task.go#L139-L162)
- [execute_task.go:170-220](file://internal/das-config-server/go-control/service/execute_task.go#L170-L220)

### 结果反馈与异常处理
- 结果码：成功(1)/失败(0)/超时(2)/未知(-1)
- 原因信息：reason
- 结果存储：临时结果写入Redis，供查询与审计
- 结果推送：通过MQTT主题推送前端
- 异常路径：参数无效、权限不足、点被锁定、预置未完成、防误校验失败、关联点校验失败等

**章节来源**
- [control.go:256-278](file://internal/das-config-server/go-control/model/control.go#L256-L278)
- [base_task.go:509-566](file://internal/das-config-server/go-control/service/base_task.go#L509-L566)
- [mq_msg_handler.go:453-481](file://internal/das-config-server/go-control/service/mq_msg_handler.go#L453-L481)

## 依赖关系分析
- 控制器依赖服务层，服务层依赖Redis/MQTT/数据库
- 消息处理器依赖任务管理器、点锁定器、用户RPC服务
- 任务体系以BaseTask为核心，SelectTask/ExecuteTask/DirectCtrlTask分别实现特定流程
- 公共工具提供操作类型映射、数据校验、双遥控点检测等

```mermaid
classDiagram
class ScadaYkController {
+Add()
+Update()
+BatchUpdateDeploy()
+Delete()
+BatchDelete()
+Page()
+FindByMrid()
+GetOffOnAllowDesc()
}
class MQMsgHandler {
+HandleMsg()
+convertRequestInfoToTaskList()
+sendToGWProxy()
}
class BaseTask {
+Run()
+CleanupAfterTask()
+SendToGWProxy()
+CheckTagRights()
+OffOnAllowCheck()
+CheckTwoYk()
}
class SelectTask
class ExecuteTask
class DirectCtrlTask
class YKPointLocker {
+GetYKLockInfo()
+CheckIfCompletedYKSelect()
}
class YKCommonUtil {
+ValidateCtrlData()
+CreateAcqCtrlReqInfo()
}
ScadaYkController --> MQMsgHandler : "HTTP -> MQ"
MQMsgHandler --> SelectTask : "创建任务"
MQMsgHandler --> ExecuteTask : "创建任务"
MQMsgHandler --> DirectCtrlTask : "创建任务"
SelectTask --> BaseTask : "继承"
ExecuteTask --> BaseTask : "继承"
DirectCtrlTask --> BaseTask : "继承"
MQMsgHandler --> YKPointLocker : "锁定/解锁"
BaseTask --> YKCommonUtil : "工具"
```

**图表来源**
- [scada_yk_controller.go:24-38](file://internal/das-config-server/controller/scada/scada_yk_controller.go#L24-L38)
- [mq_msg_handler.go:44-244](file://internal/das-config-server/go-control/service/mq_msg_handler.go#L44-L244)
- [base_task.go:35-123](file://internal/das-config-server/go-control/service/base_task.go#L35-L123)
- [select_task.go:21-91](file://internal/das-config-server/go-control/service/select_task.go#L21-L91)
- [execute_task.go:22-92](file://internal/das-config-server/go-control/service/execute_task.go#L22-L92)
- [direct_ctrl_task.go:21-127](file://internal/das-config-server/go-control/service/direct_ctrl_task.go#L21-L127)
- [yk_point_locker.go:26-71](file://internal/das-config-server/go-control/service/yk_point_locker.go#L26-L71)
- [yk_common_util.go:128-160](file://internal/das-config-server/go-control/util/yk_common_util.go#L128-L160)

**章节来源**
- [scada_yk_controller.go:24-38](file://internal/das-config-server/controller/scada/scada_yk_controller.go#L24-L38)
- [mq_msg_handler.go:44-244](file://internal/das-config-server/go-control/service/mq_msg_handler.go#L44-L244)
- [base_task.go:35-123](file://internal/das-config-server/go-control/service/base_task.go#L35-L123)

## 性能与可靠性
- 超时控制：预置/执行/直接控制均具备超时机制，避免长时间占用资源
- 并发控制：点级锁定确保同一时刻仅一个用户/进程对某点进行关键操作
- 幂等性：通过UUID与任务ID追踪，避免重复执行
- 异步推送：结果通过MQTT异步推送前端，提升用户体验
- 建议：
  - 合理设置outTime与系统默认超时
  - 关注Redis与MQTT可用性，避免单点故障
  - 对高频操作进行限流与熔断保护

[本节为通用指导，无需源码引用]

## 故障排查指南
- 常见错误与定位：
  - 参数为空或无效：检查operator、uuid、type、mrid等必填字段
  - 权限不足：确认token有效性与用户权限列表
  - 点被锁定：检查是否存在其他用户的预置锁或进行中任务
  - 预置未完成：确认预置任务状态为已完成
  - 防误校验失败：检查设备防误开关与防误服务状态
  - 关联点校验失败：检查关联点类型与值变化等待逻辑
- 日志与追踪：
  - 查看任务运行状态与结果原因
  - 检查Redis临时结果键空间
  - 核对MQTT推送主题与消息内容

**章节来源**
- [mq_msg_handler.go:246-275](file://internal/das-config-server/go-control/service/mq_msg_handler.go#L246-L275)
- [base_task.go:509-566](file://internal/das-config-server/go-control/service/base_task.go#L509-L566)

## 结论
本方案通过配置管理HTTP接口与控制执行MQ消息通道，实现了SCADA遥控点的完整生命周期管理。两步式控制与直接控制满足不同业务场景需求，结合权限校验、挂牌与防误闭锁、控0/控1允许条件等安全策略，保障操作的安全性与一致性。结果反馈与异常处理机制完善，便于运维与排障。

[本节为总结，无需源码引用]

## 附录：接口清单与安全策略

### 配置管理接口清单
- POST /config/scada/yk/add
- PATCH /config/scada/yk/update
- PATCH /config/scada/yk/batchUpdateDeploy
- PATCH /config/scada/yk/updatePrefix
- POST /config/scada/yk/batchReplacePrefixAndName
- POST /config/scada/yk/batchUpdate
- POST /config/scada/yk/delete
- POST /config/scada/yk/batchDelete
- GET /config/scada/yk/page
- POST /config/scada/yk/findByMrid
- GET /config/scada/yk/getOffOnAllowDesc

**章节来源**
- [scada_yk_controller.go:24-38](file://internal/das-config-server/controller/scada/scada_yk_controller.go#L24-L38)
- [scada_yk_controller.go:40-244](file://internal/das-config-server/controller/scada/scada_yk_controller.go#L40-L244)

### 控制执行消息规范
- 消息标签：Control/Pwcall/Pwparam
- 控制类型：取消(0)/预置(1)/执行(2)/直接控制(3)
- 关键字段：mrid/value/type/outTime/checkFlag/associateMridType/associateMrid/name/equipmentMrid/extend
- 结果推送：/UIOT/Yk/Response/{uuid}

**章节来源**
- [mq_msg_handler.go:44-244](file://internal/das-config-server/go-control/service/mq_msg_handler.go#L44-L244)
- [control.go:186-278](file://internal/das-config-server/go-control/model/control.go#L186-L278)
- [base_task.go:509-566](file://internal/das-config-server/go-control/service/base_task.go#L509-L566)

### 安全策略要点
- 权限校验：token验证、用户信息查询、权限编码校验
- 闭锁条件：挂牌禁止控制、防误校验、控0/控1允许条件表达式
- 点级互斥：预置锁与进程ID一致性检查
- 超时与重试：合理设置outTime，避免长时间阻塞

**章节来源**
- [mq_msg_handler.go:113-142](file://internal/das-config-server/go-control/service/mq_msg_handler.go#L113-L142)
- [base_task.go:692-743](file://internal/das-config-server/go-control/service/base_task.go#L692-L743)
- [base_task.go:810-867](file://internal/das-config-server/go-control/service/base_task.go#L810-L867)
- [mq_msg_handler.go:152-194](file://internal/das-config-server/go-control/service/mq_msg_handler.go#L152-L194)

### 调用示例（概念性）
- 配置新增：POST /config/scada/yk/add，请求体包含mrid、description、controlType、equipmentMrid、fwFlag、associateMrid、associateMridType、checkflag、offAllow、onAllow、name、sourceType、stationMrid
- 两步式控制：
  - 预置：发送type=1的消息，包含mrid、value、outTime等
  - 执行：发送type=2的消息，需确保预置锁有效且同进程
- 直接控制：发送type=3的消息，内部自动完成预置+执行

[本节为概念性示例，无需源码引用]