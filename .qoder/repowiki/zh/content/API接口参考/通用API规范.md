# 通用API规范

<cite>
**本文引用的文件**   
- [internal/pkg/response/api_result.go](file://internal/pkg/response/api_result.go)
- [internal/pkg/response/das_response.go](file://internal/pkg/response/das_response.go)
- [internal/pkg/response/yfk_response.go](file://internal/pkg/response/yfk_response.go)
- [internal/pkg/code/base.go](file://internal/pkg/code/base.go)
- [internal/pkg/code/code.go](file://internal/pkg/code/code.go)
- [docs/error_code_generated.md](file://docs/error_code_generated.md)
- [internal/das-config-server/router.go](file://internal/das-config-server/router.go)
- [internal/das-fault-server/router.go](file://internal/das-fault-server/router.go)
- [internal/das-graph-server/router.go](file://internal/das-graph-server/router.go)
- [api-doc/swagger/das-fault-server/docs.go](file://api-doc/swagger/das-fault-server/docs.go)
- [internal/das-config-server/controller/statistic_alarm_controller.go](file://internal/das-config-server/controller/statistic_alarm_controller.go)
- [internal/das-config-server/controller/acq/acq_protocol_controller.go](file://internal/das-config-server/controller/acq/acq_protocol_controller.go)
- [internal/das-config-server/model/das-yfk/tjoinctrlstep/t_joinctrl_step_validate.go](file://internal/das-config-server/model/das-yfk/tjoinctrlstep/t_joinctrl_step_validate.go)
- [internal/das-config-server/model/das-yfk/ttttask/t_tt_task_validate.go](file://internal/das-config-server/model/das-yfk/ttttask/t_tt_task_validate.go)
- [internal/das-config-server/model/das-yfk/tbasebay/t_base_bay_validate.go](file://internal/das-config-server/model/das-yfk/tbasebay/t_base_bay_validate.go)
- [internal/das-config-server/model/das-yfk/tsbay/t_s_bay_validate.go](file://internal/das-config-server/model/das-yfk/tsbay/t_s_bay_validate.go)
- [internal/das-config-server/model/das-yfk/tscadatwoyx/t_scada_two_yx_validate.go](file://internal/das-config-server/model/das-yfk/tscadatwoyx/t_scada_two_yx_validate.go)
- [internal/das-config-server/model/das-yfk/tscadaycalarm/t_scada_yc_alarm_validate.go](file://internal/das-config-server/model/das-yfk/tscadaycalarm/t_scada_yc_alarm_validate.go)
- [internal/das-config-server/store/database_acq/acq_cch_repository.go](file://internal/das-config-server/store/database_acq/acq_cch_repository.go)
- [internal/das-config-server/service/common_config/built_in_service.go](file://internal/das-config-server/service/common_config/built_in_service.go)
- [internal/das-dispatch-server/service/calculation_service.go](file://internal/das-dispatch-server/service/calculation_service.go)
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
本规范面向DAS-Go系统，统一各服务对外HTTP API的响应格式、错误码与HTTP状态码映射、认证授权机制、数据验证规则、分页查询标准、版本管理策略、向后兼容与安全要求，并给出请求限流、缓存策略与性能监控的统一建议。文档同时提供最佳实践与开发指南，帮助团队在配置、故障、图计算与调度等子系统中保持一致的接口契约。

## 项目结构
DAS-Go采用多服务拆分（配置、故障、图、调度），每个服务基于Gin框架暴露REST接口，并通过统一的响应封装与错误码体系对外输出。Swagger文档位于各服务的api-doc目录下，便于生成与查阅接口定义。

```mermaid
graph TB
subgraph "网关/客户端"
Client["调用方"]
end
subgraph "服务层"
ConfigSrv["配置服务<br/>das-config-server"]
FaultSrv["故障服务<br/>das-fault-server"]
GraphSrv["图服务<br/>das-graph-server"]
DispatchSrv["调度服务<br/>das-dispatch-server"]
end
subgraph "公共能力"
Resp["统一响应封装<br/>response/*"]
Code["错误码与映射<br/>code/*"]
Swagger["Swagger文档<br/>api-doc/swagger/*"]
end
Client --> ConfigSrv
Client --> FaultSrv
Client --> GraphSrv
Client --> DispatchSrv
ConfigSrv --> Resp
FaultSrv --> Resp
GraphSrv --> Resp
DispatchSrv --> Resp
Resp --> Code
ConfigSrv --> Swagger
FaultSrv --> Swagger
GraphSrv --> Swagger
```

图表来源
- [internal/das-config-server/router.go:1-132](file://internal/das-config-server/router.go#L1-L132)
- [internal/das-fault-server/router.go:1-53](file://internal/das-fault-server/router.go#L1-L53)
- [internal/das-graph-server/router.go:1-57](file://internal/das-graph-server/router.go#L1-L57)
- [internal/pkg/response/das_response.go:1-94](file://internal/pkg/response/das_response.go#L1-L94)
- [internal/pkg/response/yfk_response.go:1-70](file://internal/pkg/response/yfk_response.go#L1-L70)
- [internal/pkg/code/base.go:1-105](file://internal/pkg/code/base.go#L1-L105)
- [internal/pkg/code/code.go:1-65](file://internal/pkg/code/code.go#L1-L65)

章节来源
- [internal/das-config-server/router.go:1-132](file://internal/das-config-server/router.go#L1-L132)
- [internal/das-fault-server/router.go:1-53](file://internal/das-fault-server/router.go#L1-L53)
- [internal/das-graph-server/router.go:1-57](file://internal/das-graph-server/router.go#L1-L57)

## 核心组件
- 统一响应体
  - DasResponse：字段包含 statusCode、message、data、success；用于部分业务场景。
  - YfkResponse：字段包含 code、msg、data、success、pages、total；用于另一类业务场景。
  - ApiResult：字段包含 success、statusCode、message、data；作为早期或特定场景的通用返回。
- 错误码与HTTP状态码映射
  - ErrCode实现Coder接口，绑定业务码、HTTP状态码与对外消息。
  - 通过errors.ParseCoder将错误转换为Coder，再写入响应与HTTP状态码。
- 路由与中间件
  - 各服务router.go中注册控制器、全局NoRoute处理、Swagger入口。
  - 中间件包含链路追踪、Span包装与TokenId设置。

章节来源
- [internal/pkg/response/das_response.go:1-94](file://internal/pkg/response/das_response.go#L1-L94)
- [internal/pkg/response/yfk_response.go:1-70](file://internal/pkg/response/yfk_response.go#L1-L70)
- [internal/pkg/response/api_result.go:1-97](file://internal/pkg/response/api_result.go#L1-L97)
- [internal/pkg/code/code.go:1-65](file://internal/pkg/code/code.go#L1-L65)
- [internal/das-config-server/router.go:115-131](file://internal/das-config-server/router.go#L115-L131)
- [internal/das-fault-server/router.go:36-52](file://internal/das-fault-server/router.go#L36-L52)
- [internal/das-graph-server/router.go:34-56](file://internal/das-graph-server/router.go#L34-L56)

## 架构总览
下图展示一次典型请求从进入路由到返回响应的流程，以及错误码如何影响HTTP状态码与响应体。

```mermaid
sequenceDiagram
participant C as "客户端"
participant R as "Gin路由/中间件"
participant Ctrl as "控制器"
participant Svc as "服务层"
participant Repo as "存储层"
participant Resp as "响应封装"
participant Code as "错误码映射"
C->>R : HTTP请求
R->>Ctrl : 分发到控制器
Ctrl->>Svc : 执行业务逻辑
Svc->>Repo : 访问数据库/外部服务
Repo-->>Svc : 返回结果或错误
Svc-->>Ctrl : 返回数据或错误
alt 成功
Ctrl->>Resp : WriteDasResponse/WriteYfkResponse(无错)
Resp-->>C : 200 + {success : true, data : ...}
else 失败
Ctrl->>Resp : Write... (err!=nil)
Resp->>Code : ParseCoder(err)
Code-->>Resp : {业务码, HTTP状态码, 消息}
Resp-->>C : HTTP状态码 + {success : false, code/msg/data}
end
```

图表来源
- [internal/pkg/response/das_response.go:24-55](file://internal/pkg/response/das_response.go#L24-L55)
- [internal/pkg/response/yfk_response.go:26-57](file://internal/pkg/response/yfk_response.go#L26-L57)
- [internal/pkg/code/code.go:40-64](file://internal/pkg/code/code.go#L40-L64)
- [internal/das-config-server/router.go:125-131](file://internal/das-config-server/router.go#L125-L131)

## 详细组件分析

### 统一响应格式
- DasResponse
  - 字段：statusCode、message、data、success
  - 成功：HTTP 200，success=true，data为业务数据
  - 失败：根据错误码映射HTTP状态码，success=false，code/msg填充
- YfkResponse
  - 字段：code、msg、data、success、pages、total
  - 成功：HTTP 200，success=true，data为业务数据
  - 失败：根据错误码映射HTTP状态码，success=false，code/msg填充
- ApiResult
  - 字段：success、statusCode、message、data
  - 成功：HTTP 200，success=true
  - 失败：根据错误码映射HTTP状态码，success=false

注意：不同响应体字段名存在差异（如code vs statusCode、msg vs message），调用方需按实际使用的响应类型解析。

章节来源
- [internal/pkg/response/das_response.go:11-55](file://internal/pkg/response/das_response.go#L11-L55)
- [internal/pkg/response/yfk_response.go:11-57](file://internal/pkg/response/yfk_response.go#L11-L57)
- [internal/pkg/response/api_result.go:14-77](file://internal/pkg/response/api_result.go#L14-L77)

### 错误码与HTTP状态码规范
- 错误码分类
  - 公共模块错误码（以10开头）
  - 数据库错误码（以1001开头）
  - 认证与授权错误码（以5002/1002开头）
  - 编码/解码错误码（以1003开头）
- 映射关系
  - ErrCode.HTTPStatus()决定HTTP状态码
  - 当错误为自定义业务错误且ErrBusinessCode时，统一返回500与具体消息
- 生成文档
  - docs/error_code_generated.md由代码生成，列出所有错误码、HTTP状态码与描述

章节来源
- [internal/pkg/code/base.go:10-104](file://internal/pkg/code/base.go#L10-L104)
- [internal/pkg/code/code.go:40-64](file://internal/pkg/code/code.go#L40-L64)
- [docs/error_code_generated.md:1-54](file://docs/error_code_generated.md#L1-L54)

### 认证与授权机制
- 中间件
  - SetTokenId：在每个请求上下文中设置tokenId，便于后续鉴权与审计
- 未登录/权限不足
  - 使用ErrNoLogin、ErrPermissionDenied等错误码，对应HTTP 401/403
- 建议
  - 在网关或统一鉴权中间件中校验Token有效性、权限范围，并在Controller前拦截非法请求

章节来源
- [internal/das-config-server/router.go:115-123](file://internal/das-config-server/router.go#L115-L123)
- [internal/das-fault-server/router.go:36-44](file://internal/das-fault-server/router.go#L36-L44)
- [internal/das-graph-server/router.go:34-42](file://internal/das-graph-server/router.go#L34-L42)
- [internal/pkg/code/base.go:49-73](file://internal/pkg/code/base.go#L49-L73)

### 数据验证规则
- 模型级验证
  - 各实体模型提供Validate方法，定义字段必填、数值型等规则及中文提示
  - 示例：TJoinctrlStep、TTtTask、TBaseBay、TSBay、TScadaTwoYx、TScadaYcAlarm等
- 控制器参数绑定
  - ShouldBindQuery/ShouldBindJSON后直接调用模型Validate，若失败则返回相应错误码
- 建议
  - 统一在Controller入口处执行验证，并将验证错误转换为ErrValidation

章节来源
- [internal/das-config-server/model/das-yfk/tjoinctrlstep/t_joinctrl_step_validate.go:1-23](file://internal/das-config-server/model/das-yfk/tjoinctrlstep/t_joinctrl_step_validate.go#L1-L23)
- [internal/das-config-server/model/das-yfk/ttttask/t_tt_task_validate.go:1-27](file://internal/das-config-server/model/das-yfk/ttttask/t_tt_task_validate.go#L1-L27)
- [internal/das-config-server/model/das-yfk/tbasebay/t_base_bay_validate.go:1-27](file://internal/das-config-server/model/das-yfk/tbasebay/t_base_bay_validate.go#L1-L27)
- [internal/das-config-server/model/das-yfk/tsbay/t_s_bay_validate.go:1-23](file://internal/das-config-server/model/das-yfk/tsbay/t_s_bay_validate.go#L1-L23)
- [internal/das-config-server/model/das-yfk/tscadatwoyx/t_scada_two_yx_validate.go:1-27](file://internal/das-config-server/model/das-yfk/tscadatwoyx/t_scada_two_yx_validate.go#L1-L27)
- [internal/das-config-server/model/das-yfk/tscadaycalarm/t_scada_yc_alarm_validate.go:1-23](file://internal/das-config-server/model/das-yfk/tscadaycalarm/t_scada_yc_alarm_validate.go#L1-L23)

### 分页查询标准
- 输入参数
  - 常见分页参数：page（页码）、rows（每页条数）
  - 可选排序：paramOrderBy（字段+方向）
- 输出结构
  - DasResponse分页封装：WrapDasResponsePage/WrapDasResponsePage2
    - records/rows：数据列表
    - total：总数
    - pageIndex/pageSize/pageCount：分页元信息
  - YfkResponse分页封装：WithYfkResponsePage
    - pages：总页数
    - total：总数
- 数据库分页
  - gormutil.GetLimitAndOffset(dto.Page, dto.Rows)计算Limit/Offset
  - 先Count统计总数，再Limit/Offset取数据

```mermaid
flowchart TD
Start(["接收分页请求"]) --> Bind["绑定查询参数<br/>page, rows, orderBy"]
Bind --> Validate{"参数合法?"}
Validate -- "否" --> ReturnErr["返回ErrValidation"]
Validate -- "是" --> Count["统计总数(total)"]
Count --> LimitOffset["计算Limit/Offset"]
LimitOffset --> Query["分页查询数据(rows/records)"]
Query --> Wrap["封装分页结果<br/>pageIndex/pageSize/pageCount/pages"]
Wrap --> ReturnOk["返回200 + 分页数据"]
```

图表来源
- [internal/das-config-server/controller/statistic_alarm_controller.go:97-123](file://internal/das-config-server/controller/statistic_alarm_controller.go#L97-L123)
- [internal/das-config-server/controller/acq/acq_protocol_controller.go:189-216](file://internal/das-config-server/controller/acq/acq_protocol_controller.go#L189-L216)
- [internal/das-config-server/store/database_acq/acq_cch_repository.go:166-178](file://internal/das-config-server/store/database_acq/acq_cch_repository.go#L166-L178)
- [internal/das-config-server/service/common_config/built_in_service.go:87-102](file://internal/das-config-server/service/common_config/built_in_service.go#L87-L102)
- [internal/pkg/response/das_response.go:59-93](file://internal/pkg/response/das_response.go#L59-L93)
- [internal/pkg/response/yfk_response.go:61-69](file://internal/pkg/response/yfk_response.go#L61-L69)

章节来源
- [internal/das-config-server/controller/statistic_alarm_controller.go:97-123](file://internal/das-config-server/controller/statistic_alarm_controller.go#L97-L123)
- [internal/das-config-server/controller/acq/acq_protocol_controller.go:189-216](file://internal/das-config-server/controller/acq/acq_protocol_controller.go#L189-L216)
- [internal/das-config-server/store/database_acq/acq_cch_repository.go:166-178](file://internal/das-config-server/store/database_acq/acq_cch_repository.go#L166-L178)
- [internal/das-config-server/service/common_config/built_in_service.go:87-102](file://internal/das-config-server/service/common_config/built_in_service.go#L87-L102)
- [internal/pkg/response/das_response.go:59-93](file://internal/pkg/response/das_response.go#L59-L93)
- [internal/pkg/response/yfk_response.go:61-69](file://internal/pkg/response/yfk_response.go#L61-L69)

### 版本管理与向后兼容
- 现状
  - 路由中预留了v1分组注释，但未启用统一版本前缀
- 建议
  - 引入URL路径版本化（如/v1/...），在路由初始化时集中注册
  - 对破坏性变更仅在新版本生效，旧版本保持兼容
  - 通过Swagger按版本隔离文档

章节来源
- [internal/das-graph-server/router.go:53-56](file://internal/das-graph-server/router.go#L53-L56)

### 安全与防护措施
- Token与鉴权
  - 中间件SetTokenId注入上下文，结合ErrNoLogin/ErrPermissionDenied进行鉴权控制
- 签名与加密
  - 错误码中包含ErrSignatureInvalid、ErrEncrypt等，可用于签名校验与加解密失败场景
- 建议
  - 增加请求签名校验、敏感字段脱敏、速率限制、IP白名单等

章节来源
- [internal/das-config-server/router.go:115-123](file://internal/das-config-server/router.go#L115-L123)
- [internal/das-fault-server/router.go:36-44](file://internal/das-fault-server/router.go#L36-L44)
- [internal/das-graph-server/router.go:34-42](file://internal/das-graph-server/router.go#L34-L42)
- [internal/pkg/code/base.go:49-73](file://internal/pkg/code/base.go#L49-L73)

### 请求限流、缓存策略与性能监控
- 性能监控
  - 已集成SkyWalking链路追踪中间件，可观测请求耗时与依赖调用
- 限流与缓存
  - 当前未在路由层发现统一限流/缓存中间件
  - 建议在网关或统一中间件层实现令牌桶/漏桶限流，并对热点读接口增加Redis缓存
- 外部服务调用
  - 调度服务调用外部计算服务时设置超时与错误日志，避免雪崩

章节来源
- [internal/das-config-server/router.go:115-123](file://internal/das-config-server/router.go#L115-L123)
- [internal/das-fault-server/router.go:36-44](file://internal/das-fault-server/router.go#L36-L44)
- [internal/das-graph-server/router.go:34-42](file://internal/das-graph-server/router.go#L34-L42)
- [internal/das-dispatch-server/service/calculation_service.go:407-440](file://internal/das-dispatch-server/service/calculation_service.go#L407-L440)

### API设计最佳实践与开发指南
- 统一响应
  - 优先使用WriteDasResponse/WriteYfkResponse，避免在Controller内手动构造响应
- 错误处理
  - 使用errors.WithCode/ParseCoder统一错误码与HTTP状态码映射
- 参数校验
  - 在Controller入口绑定参数后立即执行模型Validate，失败即返回ErrValidation
- 分页一致性
  - 统一使用gormutil.GetLimitAndOffset与响应封装函数，确保字段一致
- 文档同步
  - 使用Swagger注解描述接口，定期更新api-doc下的swagger.json/yaml

章节来源
- [internal/pkg/response/das_response.go:24-55](file://internal/pkg/response/das_response.go#L24-L55)
- [internal/pkg/response/yfk_response.go:26-57](file://internal/pkg/response/yfk_response.go#L26-L57)
- [internal/das-config-server/controller/acq/acq_protocol_controller.go:189-216](file://internal/das-config-server/controller/acq/acq_protocol_controller.go#L189-L216)
- [internal/das-config-server/controller/statistic_alarm_controller.go:97-123](file://internal/das-config-server/controller/statistic_alarm_controller.go#L97-L123)

## 依赖分析
- 响应封装依赖错误码映射
- 控制器依赖服务层，服务层依赖存储层
- 路由层依赖中间件与Swagger

```mermaid
graph LR
Router["路由/中间件"] --> Controller["控制器"]
Controller --> Service["服务层"]
Service --> Repository["存储层"]
Response["响应封装"] --> Code["错误码映射"]
Controller --> Response
```

图表来源
- [internal/das-config-server/router.go:115-131](file://internal/das-config-server/router.go#L115-L131)
- [internal/pkg/response/das_response.go:24-55](file://internal/pkg/response/das_response.go#L24-L55)
- [internal/pkg/code/code.go:40-64](file://internal/pkg/code/code.go#L40-L64)

章节来源
- [internal/das-config-server/router.go:115-131](file://internal/das-config-server/router.go#L115-L131)
- [internal/pkg/response/das_response.go:24-55](file://internal/pkg/response/das_response.go#L24-L55)
- [internal/pkg/code/code.go:40-64](file://internal/pkg/code/code.go#L40-L64)

## 性能考虑
- 分页查询
  - 先Count再Limit/Offset，避免全表扫描
- 批量操作
  - 使用CreateInBatches减少DB往返
- 外部调用
  - 设置合理超时与重试策略，记录错误日志
- 监控
  - 利用SkyWalking追踪关键路径，定位瓶颈

章节来源
- [internal/das-config-server/store/database_acq/acq_cch_repository.go:166-178](file://internal/das-config-server/store/database_acq/acq_cch_repository.go#L166-L178)
- [internal/das-config-server/service/common_config/built_in_service.go:87-102](file://internal/das-config-server/service/common_config/built_in_service.go#L87-L102)
- [internal/das-dispatch-server/service/calculation_service.go:407-440](file://internal/das-dispatch-server/service/calculation_service.go#L407-L440)

## 故障排查指南
- 常见问题
  - 参数绑定失败：检查ShouldBindQuery/ShouldBindJSON与模型标签
  - 分页异常：确认page/rows默认值与Limit/Offset计算
  - 错误码不一致：核对ErrCode.HTTPStatus与业务错误码映射
- 定位步骤
  - 查看链路追踪Span，定位慢点
  - 检查错误日志中的业务码与HTTP状态码
  - 对照Swagger文档确认请求/响应结构

章节来源
- [internal/das-config-server/controller/basicAlarm_controller.go:84-132](file://internal/das-config-server/controller/basicAlarm_controller.go#L84-L132)
- [internal/das-config-server/controller/statistic_alarm_controller.go:97-123](file://internal/das-config-server/controller/statistic_alarm_controller.go#L97-L123)
- [internal/pkg/response/das_response.go:24-55](file://internal/pkg/response/das_response.go#L24-L55)
- [internal/pkg/response/yfk_response.go:26-57](file://internal/pkg/response/yfk_response.go#L26-L57)

## 结论
通过统一响应体、错误码与HTTP状态码映射、模型级验证、标准化分页封装与链路监控，DAS-Go在多服务架构下实现了稳定的API契约。建议后续引入统一版本前缀、限流与缓存中间件，进一步提升系统的可维护性与稳定性。

## 附录
- Swagger文档位置
  - das-config-server：api-doc/swagger/das-config-server
  - das-fault-server：api-doc/swagger/das-fault-server
  - das-graph-server：api-doc/swagger/das-graph-server
- 错误码清单
  - docs/error_code_generated.md

章节来源
- [api-doc/swagger/das-fault-server/docs.go:2005-2015](file://api-doc/swagger/das-fault-server/docs.go#L2005-L2015)
- [docs/error_code_generated.md:1-54](file://docs/error_code_generated.md#L1-L54)