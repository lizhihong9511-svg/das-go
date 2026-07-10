# 远程控制API

<cite>
**本文引用的文件**
- [remote_control_controller.go](file://internal/das-config-server/controller/control/remote_control_controller.go)
- [router.go](file://internal/das-config-server/router.go)
- [controlservice.go](file://internal/das-config-server/go-control/service/controlservice.go)
- [control.go](file://internal/das-config-server/go-control/model/control.go)
- [base_task.go](file://internal/das-config-server/go-control/service/base_task.go)
- [direct_ctrl_task.go](file://internal/das-config-server/go-control/service/direct_ctrl_task.go)
- [yk_common_util.go](file://internal/das-config-server/go-control/util/yk_common_util.go)
- [t_control_ticket.gen.go](file://internal/das-config-server/model/das-yfk/tcontrolticket/t_control_ticket.gen.go)
- [remote_control_result_service.go](file://internal/das-fault-server/service/remote_control_result_service.go)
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
本文件为“远程控制模块”的RESTful API接口文档，覆盖遥控命令下发、选择预置、执行控制、配网总召与参数操作、控制任务管理、结果查询等能力。同时说明控制票证模型、权限校验要点、控制流程控制与结果反馈机制，并提供状态监控、异常处理与回滚建议及最佳实践。

## 项目结构
远程控制相关代码主要位于配置服务（das-config-server）中：
- 控制器层：定义HTTP路由与请求校验
- 服务层：编排业务逻辑、消息投递、结果查询
- 模型层：统一请求/响应数据结构与枚举
- 任务与工具：预置/执行任务、直接控制、通用校验与转换
- 路由注册：集中挂载到Gin引擎

```mermaid
graph TB
Client["客户端"] --> Router["Gin路由<br/>/config/gxjc/control/*"]
Router --> Ctrl["RemoteControlController<br/>sendYkCmd/sendPwYkCmd/sendPWCallCmd/sendPWParamCmd/getPWCmdResult/getYkCmdResult"]
Ctrl --> Service["ControlService<br/>Send*/Get*"]
Service --> MQ["MQ消息处理器<br/>HandleMsg(按Tag分发)"]
Service --> Redis["Redis临时结果存储"]
MQ --> Tasks["任务执行器<br/>SelectTask/ExecuteTask/DirectCtrlTask"]
Tasks --> Redis
Tasks --> GW["网关代理/采集系统"]
```

图表来源
- [remote_control_controller.go:29-38](file://internal/das-config-server/controller/control/remote_control_controller.go#L29-L38)
- [controlservice.go:84-318](file://internal/das-config-server/go-control/service/controlservice.go#L84-L318)
- [base_task.go:509-538](file://internal/das-config-server/go-control/service/base_task.go#L509-L538)
- [direct_ctrl_task.go:75-134](file://internal/das-config-server/go-control/service/direct_ctrl_task.go#L75-L134)

章节来源
- [router.go:98-100](file://internal/das-config-server/router.go#L98-L100)
- [remote_control_controller.go:29-38](file://internal/das-config-server/controller/control/remote_control_controller.go#L29-L38)

## 核心组件
- RemoteControlController：暴露REST端点，负责入参校验与调用服务层
- ControlService：封装遥控/配网命令发送与结果查询，协调MQ与Redis
- 模型control.go：统一定义请求/响应结构、枚举与中间态数据
- 任务体系：预置/执行/直接控制任务，以及结果落库与推送
- 工具与校验：遥控数据校验、采集侧请求构造

章节来源
- [remote_control_controller.go:12-38](file://internal/das-config-server/controller/control/remote_control_controller.go#L12-L38)
- [controlservice.go:38-82](file://internal/das-config-server/go-control/service/controlservice.go#L38-L82)
- [control.go:13-34](file://internal/das-config-server/go-control/model/control.go#L13-L34)
- [yk_common_util.go:128-142](file://internal/das-config-server/go-control/util/yk_common_util.go#L128-L142)

## 架构总览
远程控制采用“HTTP入口 + 异步任务 + 结果轮询”的模式：
- 客户端通过HTTP发起遥控或配网命令
- 服务层将请求序列化为JSON并投递至MQ（按Tag区分类型）
- 后台任务根据类型创建预置/执行或直接控制任务
- 设备侧返回结果后写入Redis临时结果区
- 客户端通过UUID+MRID列表轮询获取结果

```mermaid
sequenceDiagram
participant C as "客户端"
participant R as "路由/控制器"
participant S as "ControlService"
participant M as "MQ消息处理器"
participant T as "任务执行器"
participant D as "设备/网关"
participant RS as "Redis"
C->>R : POST /config/gxjc/control/sendYkCmd
R->>S : SendYkCmd(req)
S->>M : HandleMsg(tag=control, json)
M->>T : 创建预置/执行或直接控制任务
T->>D : 下发控制指令
D-->>T : 返回结果
T->>RS : 写入临时结果(uuid,mrid,result,reason)
C->>R : GET /config/gxjc/control/getYkCmdResult?uuid=&mrids=
R->>S : GetYkCmdResult(uuid,mrids)
S->>RS : 读取临时结果
RS-->>S : 结果列表
S-->>R : 结果列表
R-->>C : 返回结果
```

图表来源
- [remote_control_controller.go:49-74](file://internal/das-config-server/controller/control/remote_control_controller.go#L49-L74)
- [controlservice.go:84-95](file://internal/das-config-server/go-control/service/controlservice.go#L84-L95)
- [base_task.go:509-538](file://internal/das-config-server/go-control/service/base_task.go#L509-L538)
- [direct_ctrl_task.go:75-134](file://internal/das-config-server/go-control/service/direct_ctrl_task.go#L75-L134)

## 详细组件分析

### REST API 端点清单
所有端点前缀：/config/gxjc/control

- 发送遥控请求
  - 方法：POST
  - URL：/config/gxjc/control/sendYkCmd
  - 请求体：CtrlReqInfo（包含operator、uuid、data[]）
  - 响应：标准ApiResult包装
  - 说明：支持取消、预置、执行、直接控制等类型

- 发送配网遥控请求（自动解析MRID）
  - 方法：POST
  - URL：/config/gxjc/control/sendPwYkCmd
  - 请求体：CtrlReqInfo（data[].mrid形如“设备ID:子点标识”，服务会解析为最终遥控MRID）
  - 响应：标准ApiResult包装

- 发送配网总召请求
  - 方法：POST
  - URL：/config/gxjc/control/sendPWCallCmd
  - 请求体：PWCallReqInfo（uuid、data.deviceId、data.type[0总召遥信/1总召遥测]、data.paras）
  - 响应：标准ApiResult包装

- 发送配网参数相关请求
  - 方法：POST
  - URL：/config/gxjc/control/sendPWParamCmd
  - 请求体：PWParamReqInfo（uuid、data.deviceId、data.area、data.isActivate、data.type[0参数查询/1参数设置/2参数激活/3撤销参数设置]、data.paras）
  - 响应：标准ApiResult包装

- 获取配网相关请求命令结果
  - 方法：GET
  - URL：/config/gxjc/control/getPWCmdResult?uuid=&mrids=
  - 查询参数：uuid（必填）、mrids（逗号分隔的设备MRID列表，必填）
  - 响应：标准ApiResult包装，data为PwCmdResult数组

- 获取遥控请求命令结果
  - 方法：GET
  - URL：/config/gxjc/control/getYkCmdResult?uuid=&mrids=
  - 查询参数：uuid（必填）、mrids（逗号分隔的遥控点MRID列表，必填）
  - 响应：标准ApiResult包装，data为TmpControlResult数组

章节来源
- [remote_control_controller.go:29-38](file://internal/das-config-server/controller/control/remote_control_controller.go#L29-L38)
- [remote_control_controller.go:49-74](file://internal/das-config-server/controller/control/remote_control_controller.go#L49-L74)
- [remote_control_controller.go:85-110](file://internal/das-config-server/controller/control/remote_control_controller.go#L85-L110)
- [remote_control_controller.go:121-144](file://internal/das-config-server/controller/control/remote_control_controller.go#L121-L144)
- [remote_control_controller.go:155-178](file://internal/das-config-server/controller/control/remote_control_controller.go#L155-L178)
- [remote_control_controller.go:190-209](file://internal/das-config-server/controller/control/remote_control_controller.go#L190-L209)
- [remote_control_controller.go:221-240](file://internal/das-config-server/controller/control/remote_control_controller.go#L221-L240)

### 请求与响应数据模型
- 基础请求信息 ReqInfo
  - code：业务码
  - time：时间戳
  - operator：操作人
  - uuid：客户端请求唯一编号
  - token：令牌（可选）
  - faultId：关联故障ID（可选）

- 遥控请求 CtrlReqInfo
  - data：CtrlReqData数组
    - mrid：遥控点标识
    - value：动作值（例如分/合）
    - type：操作类型（0取消/1预置/2执行/3直接控制）
    - outTime：超时时间（毫秒）
    - checkFlag：是否判断对应点值
    - associateMridType/associateMrid：关联点类型与ID
    - beforeValue/afterValue：前后值
    - extend：扩展字段
    - name/equipmentMrid：名称与设备标识

- 配网总召 PWCallReqInfo/PWCallReqData
  - deviceId：设备ID
  - type：0总召遥信/1总召遥测
  - paras：量测参数键值对

- 配网参数 PWParamReqInfo/PWParamReqData
  - deviceId：设备ID
  - area：区域
  - isActivate：是否激活
  - type：0参数查询/1参数设置/2参数激活/3撤销参数设置
  - paras：参数键值对

- 结果查询
  - PwCmdResult：uuid、mrid、result、time、reason、paras
  - TmpControlResult：uuid、mrid、deviceId、result、reason、faultId、type

- 枚举与状态
  - YKReqType：遥控请求类型常量
  - YKRspResult：遥控响应结果（未知/失败/成功/超时）
  - YKTaskRunStatus：任务运行状态（未开始/运行中/超时/结束）

章节来源
- [control.go:4-11](file://internal/das-config-server/go-control/model/control.go#L4-L11)
- [control.go:13-34](file://internal/das-config-server/go-control/model/control.go#L13-L34)
- [control.go:581-605](file://internal/das-config-server/go-control/model/control.go#L581-L605)
- [control.go:732-752](file://internal/das-config-server/go-control/model/control.go#L732-L752)
- [control.go:186-254](file://internal/das-config-server/go-control/model/control.go#L186-L254)
- [control.go:256-278](file://internal/das-config-server/go-control/model/control.go#L256-L278)

### 控制流程与任务编排
- 普通遥控（选控模式）
  - 先预置（Select），再执行（Execute）
  - 若任一阶段失败，立即终止并返回原因
- 直接控制（Directctrl）
  - 由“预置+执行”两步组合完成，不受配置表控制方式影响
  - 预置成功后才执行执行任务
- 结果落库与推送
  - 结果写入Redis临时结果区，供查询接口拉取
  - 任务状态机驱动生命周期与超时处理

```mermaid
flowchart TD
Start(["收到遥控请求"]) --> Validate["校验operator/uuid/data"]
Validate --> Valid{"校验通过?"}
Valid -- 否 --> Err["返回错误响应"]
Valid -- 是 --> Mode{"控制类型"}
Mode -- 预置/执行 --> PreExec["创建预置任务"]
PreExec --> PreOk{"预置成功?"}
PreOk -- 否 --> ReturnPreFail["返回失败原因"]
PreOk -- 是 --> Exec["创建执行任务"]
Exec --> ExecOk{"执行成功?"}
ExecOk -- 否 --> ReturnExecFail["返回失败原因"]
ExecOk -- 是 --> SaveRes["写入Redis临时结果"]
Mode -- 直接控制 --> Direct["预置+执行两步组合"]
Direct --> SaveRes
SaveRes --> End(["结束"])
```

图表来源
- [direct_ctrl_task.go:75-134](file://internal/das-config-server/go-control/service/direct_ctrl_task.go#L75-L134)
- [base_task.go:509-538](file://internal/das-config-server/go-control/service/base_task.go#L509-L538)

章节来源
- [direct_ctrl_task.go:75-134](file://internal/das-config-server/go-control/service/direct_ctrl_task.go#L75-L134)
- [base_task.go:509-538](file://internal/das-config-server/go-control/service/base_task.go#L509-L538)

### 控制票证管理与操作权限验证
- 控制票证模型
  - 表名：t_control_ticket
  - 关键字段：id、name、description、type（1并控/2程控/3群控）、station_mrid、sub_region_mrid、conditions、content（关联遥控点）
- 权限校验要点
  - 请求需携带operator与uuid，用于审计与幂等
  - 用户信息UserInfo包含权限列表与资源编码，可在服务层进行细粒度鉴权
  - 建议在网关或中间件层结合token进行身份认证与授权校验

章节来源
- [t_control_ticket.gen.go:22-42](file://internal/das-config-server/model/das-yfk/tcontrolticket/t_control_ticket.gen.go#L22-L42)
- [control.go:119-134](file://internal/das-config-server/go-control/model/control.go#L119-L134)

### 控制结果查询与状态监控
- 查询接口
  - 配网结果：getPWCmdResult，返回PwCmdResult数组
  - 遥控结果：getYkCmdResult，返回TmpControlResult数组
- 状态语义
  - result：-1请求/0失败/1成功/2超时
  - reason：失败或提示信息
  - 任务运行状态：未开始/运行中/超时/结束

章节来源
- [controlservice.go:249-318](file://internal/das-config-server/go-control/service/controlservice.go#L249-L318)
- [control.go:550-573](file://internal/das-config-server/go-control/model/control.go#L550-L573)
- [control.go:270-278](file://internal/das-config-server/go-control/model/control.go#L270-L278)

### 异常处理与回滚机制
- 常见异常
  - 参数缺失或格式错误：controller层快速返回400
  - 序列化失败/Redis不可用：服务层返回500
  - 设备查询为空/RTU绑定异常：配网遥控场景下返回明确错误
- 回滚建议
  - 预置成功后执行失败时，可尝试发送“取消”或“复位”类指令以恢复安全状态
  - 对于双遥控点，确保两路一致；若一路失败，应中止并提示人工介入
  - 任务超时后清理监听队列，避免僵尸任务

章节来源
- [remote_control_controller.go:49-74](file://internal/das-config-server/controller/control/remote_control_controller.go#L49-L74)
- [controlservice.go:97-167](file://internal/das-config-server/go-control/service/controlservice.go#L97-L167)
- [direct_ctrl_task.go:116-127](file://internal/das-config-server/go-control/service/direct_ctrl_task.go#L116-L127)

### 典型调用示例（描述性）
- 发送遥控请求
  - 使用POST /config/gxjc/control/sendYkCmd，body包含operator、uuid、data数组（每项含mrid、type、value）
- 发送配网遥控
  - 使用POST /config/gxjc/control/sendPwYkCmd，data[].mrid形如“设备ID:子点标识”，服务会自动解析为最终遥控MRID
- 发送配网总召
  - 使用POST /config/gxjc/control/sendPWCallCmd，指定type为0或1，并附带paras
- 发送配网参数
  - 使用POST /config/gxjc/control/sendPWParamCmd，指定type为0/1/2/3，并附带area/isActivate/paras
- 查询结果
  - 使用GET /config/gxjc/control/getYkCmdResult?uuid=&mrids=或getPWCmdResult，传入uuid与逗号分隔的mrids

章节来源
- [remote_control_controller.go:49-74](file://internal/das-config-server/controller/control/remote_control_controller.go#L49-L74)
- [remote_control_controller.go:85-110](file://internal/das-config-server/controller/control/remote_control_controller.go#L85-L110)
- [remote_control_controller.go:121-144](file://internal/das-config-server/controller/control/remote_control_controller.go#L121-L144)
- [remote_control_controller.go:155-178](file://internal/das-config-server/controller/control/remote_control_controller.go#L155-L178)
- [remote_control_controller.go:190-209](file://internal/das-config-server/controller/control/remote_control_controller.go#L190-L209)
- [remote_control_controller.go:221-240](file://internal/das-config-server/controller/control/remote_control_controller.go#L221-L240)

## 依赖分析
- 控制器依赖服务层，服务层依赖MQ消息处理器、Redis与设备仓库
- 任务执行器依赖Redis与MQTT生产者
- 配网遥控依赖设备仓库解析MRID

```mermaid
classDiagram
class RemoteControlController {
+sendYkCmd()
+sendPwYkCmd()
+sendPWCallCmd()
+sendPWParamCmd()
+getPWCmdResult()
+getYkCmdResult()
}
class ControlService {
+SendYkCmd()
+SendPwYkCmd()
+SendPWCallCmd()
+SendPWParamCmd()
+GetPWCmdResult()
+GetYkCmdResult()
}
class MQMsgHandler {
+HandleMsg()
}
class YKPointLocker
class TaskSubmitter
class UserRpcService
class EquipmentRepository
RemoteControlController --> ControlService : "调用"
ControlService --> MQMsgHandler : "消息投递"
ControlService --> EquipmentRepository : "设备查询"
MQMsgHandler --> YKPointLocker : "锁点"
MQMsgHandler --> TaskSubmitter : "提交任务"
MQMsgHandler --> UserRpcService : "用户RPC"
```

图表来源
- [remote_control_controller.go:12-38](file://internal/das-config-server/controller/control/remote_control_controller.go#L12-L38)
- [controlservice.go:38-82](file://internal/das-config-server/go-control/service/controlservice.go#L38-L82)

章节来源
- [controlservice.go:38-82](file://internal/das-config-server/go-control/service/controlservice.go#L38-L82)

## 性能考虑
- 批量查询：mrids支持逗号分隔，减少多次往返
- 结果缓存：Redis临时结果提供低延迟查询
- 任务并发：预置/执行任务串行化保证一致性，必要时引入点级锁避免冲突
- 超时控制：合理设置outTime，避免长时间占用资源

## 故障排查指南
- 常见问题
  - 参数缺失：检查operator、uuid、data是否为空
  - MRID解析失败：确认设备ID与子点标识格式正确，且设备存在
  - 结果未返回：确认已发起过对应操作，uuid与mrids匹配
- 定位步骤
  - 查看控制器日志与错误码
  - 检查服务层序列化与MQ投递日志
  - 核对Redis临时结果key是否存在
  - 关注任务状态机与超时事件

章节来源
- [remote_control_controller.go:49-74](file://internal/das-config-server/controller/control/remote_control_controller.go#L49-L74)
- [controlservice.go:249-318](file://internal/das-config-server/go-control/service/controlservice.go#L249-L318)

## 结论
远程控制API通过清晰的REST入口与异步任务编排，实现了稳定可靠的遥控与配网命令下发与结果查询。结合控制票证与权限模型，可满足生产环境的安全与审计需求。建议在生产部署中完善网关鉴权、限流与熔断策略，并持续优化超时与回滚策略以提升鲁棒性。

## 附录
- 安全控制最佳实践
  - 在网关层强制HTTPS与Token校验
  - 基于用户权限列表与资源编码进行细粒度授权
  - 对敏感操作增加二次确认与审批流程
  - 记录完整审计日志（operator、uuid、时间戳、结果）
- 参考实现
  - 故障侧遥控结果处理：订阅并持久化结果，便于跨服务追踪

章节来源
- [remote_control_result_service.go:86-109](file://internal/das-fault-server/service/remote_control_result_service.go#L86-L109)