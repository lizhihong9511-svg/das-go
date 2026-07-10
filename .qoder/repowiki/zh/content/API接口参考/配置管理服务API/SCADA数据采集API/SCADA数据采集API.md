# SCADA数据采集API

<cite>
**本文引用的文件**
- [scada_yc_controller.go](file://internal/das-config-server/controller/scada/scada_yc_controller.go)
- [scada_yx_controller.go](file://internal/das-config-server/controller/scada/scada_yx_controller.go)
- [scada_yk_controller.go](file://internal/das-config-server/controller/scada/scada_yk_controller.go)
- [acq_node_controller.go](file://internal/das-config-server/controller/acq/acq_node_controller.go)
- [router.go](file://internal/das-config-server/router.go)
- [server.go](file://internal/das-config-server/server.go)
- [response.go](file://internal/pkg/response/api_result.go)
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
10. [附录](#附录)

## 简介
本文件为SCADA数据采集模块的RESTful API文档，覆盖遥测(yc)、遥信(yx)、遥控(yk)数据点的配置与管理、采集节点管理、以及统一响应格式。文档基于控制器路由注册与服务调用实现进行梳理，提供HTTP方法、URL模式、请求/响应结构与参数说明，并给出典型调用示例与性能优化建议。

## 项目结构
SCADA相关API由多个控制器按功能域划分：
- 遥测点管理：/config/scada/yc/*
- 遥信点管理：/config/scada/yx/*
- 遥控点管理：/config/scada/yk/*
- 采集节点管理：/acq/node/*

这些路由在各自控制器的安装函数中注册，并在服务启动时挂载到Gin引擎。

```mermaid
graph TB
subgraph "SCADA配置服务"
R["路由注册<br/>router.go"] --> S["服务器启动<br/>server.go"]
S --> G["Gin引擎"]
G --> YC["遥测控制器<br/>/config/scada/yc/*"]
G --> YX["遥信控制器<br/>/config/scada/yx/*"]
G --> YK["遥控控制器<br/>/config/scada/yk/*"]
G --> AN["采集节点控制器<br/>/acq/node/*"]
end
```

图表来源
- [router.go](file://internal/das-config-server/router.go)
- [server.go](file://internal/das-config-server/server.go)
- [scada_yc_controller.go](file://internal/das-config-server/controller/scada/scada_yc_controller.go)
- [scada_yx_controller.go](file://internal/das-config-server/controller/scada/scada_yx_controller.go)
- [scada_yk_controller.go](file://internal/das-config-server/controller/scada/scada_yk_controller.go)
- [acq_node_controller.go](file://internal/das-config-server/controller/acq/acq_node_controller.go)

章节来源
- [scada_yc_controller.go:24-39](file://internal/das-config-server/controller/scada/scada_yc_controller.go#L24-L39)
- [scada_yx_controller.go:26-41](file://internal/das-config-server/controller/scada/scada_yx_controller.go#L26-L41)
- [scada_yk_controller.go:24-38](file://internal/das-config-server/controller/scada/scada_yk_controller.go#L24-L38)
- [acq_node_controller.go:30-42](file://internal/das-config-server/controller/acq/acq_node_controller.go#L30-L42)

## 核心组件
- 控制器层：负责解析请求、绑定参数、调用服务层、返回统一响应。
- 服务层：封装业务逻辑（增删改查、批量操作、分页等）。
- 模型层：定义数据对象（如TScadaYc/TScadaYx/TScadaYk/TacqNode）。
- 响应包装：统一返回结构，包含code、msg、data、meta等字段。

章节来源
- [scada_yc_controller.go:13-22](file://internal/das-config-server/controller/scada/scada_yc_controller.go#L13-L22)
- [scada_yx_controller.go:15-24](file://internal/das-config-server/controller/scada/scada_yx_controller.go#L15-L24)
- [scada_yk_controller.go:13-22](file://internal/das-config-server/controller/scada/scada_yk_controller.go#L13-L22)
- [acq_node_controller.go:20-28](file://internal/das-config-server/controller/acq/acq_node_controller.go#L20-L28)
- [response.go](file://internal/pkg/response/api_result.go)

## 架构总览
以下序列图展示一次“新增遥测点”的典型调用流程：客户端请求进入Gin路由，控制器解析JSON体后调用服务层，服务层执行业务逻辑并持久化，最终通过统一响应结构返回结果。

```mermaid
sequenceDiagram
participant Client as "客户端"
participant Gin as "Gin路由"
participant Ctrl as "遥测控制器"
participant Svc as "遥测服务"
participant Resp as "统一响应"
Client->>Gin : POST /config/scada/yc/add
Gin->>Ctrl : 解析请求体(JSON)
Ctrl->>Svc : Add(context, yc)
Svc-->>Ctrl : 返回结果或错误
Ctrl->>Resp : WriteYfkResponse(...)
Resp-->>Client : {code,msg,data,meta}
```

图表来源
- [scada_yc_controller.go:24-62](file://internal/das-config-server/controller/scada/scada_yc_controller.go#L24-L62)
- [response.go](file://internal/pkg/response/api_result.go)

## 详细接口说明

### 通用约定
- 内容类型：application/json
- 统一响应结构：包含code、msg、data、meta；分页接口额外携带meta.total、meta.hasNext等
- 分页查询参数：page、rows（部分接口使用）

章节来源
- [scada_yc_controller.go:187-199](file://internal/das-config-server/controller/scada/scada_yc_controller.go#L187-L199)
- [scada_yx_controller.go:179-191](file://internal/das-config-server/controller/scada/scada_yx_controller.go#L179-L191)
- [scada_yk_controller.go:188-200](file://internal/das-config-server/controller/scada/scada_yk_controller.go#L188-L200)
- [acq_node_controller.go:160-178](file://internal/das-config-server/controller/acq/acq_node_controller.go#L160-L178)

### 遥测(yc)点管理
- 基础路径：/config/scada/yc
- 端点列表
  - POST /config/scada/yc/add
    - 描述：新增遥测配置信息
    - 请求体：遥测数据对象
    - 响应：统一响应结构
  - PATCH /config/scada/yc/update
    - 描述：更新遥测配置信息
    - 请求体：遥测数据对象
    - 响应：统一响应结构
  - PATCH /config/scada/yc/batchUpdateDeploy
    - 描述：批量更新遥测配置信息（部署）
    - 请求体：批量更新DTO
    - 响应：统一响应结构
  - PATCH /config/scada/yc/updatePrefix
    - 描述：更新前缀（当前未启用）
  - POST /config/scada/yc/batchReplacePrefixAndName
    - 描述：批量替换前缀与名称（当前未启用）
  - PATCH /config/scada/yc/batchUpdate
    - 描述：批量更新属性（当前未启用）
  - POST /config/scada/yc/delete
    - 描述：删除遥测配置信息
    - 请求体：包含mrid或mrids
    - 响应：统一响应结构
  - POST /config/scada/yc/batchDelete
    - 描述：批量删除遥测配置信息
    - 请求体：包含mrids
    - 响应：统一响应结构
  - GET /config/scada/yc/page
    - 描述：分页查询遥测配置信息
    - 查询参数：分页条件（如page、rows等）
    - 响应：统一响应结构+分页元信息
  - POST /config/scada/yc/findByMrid
    - 描述：根据mrid查询遥测配置信息
    - 请求体：包含mrid
    - 响应：统一响应结构
  - POST /config/scada/yc/findByMridLists
    - 描述：根据mrid列表查询遥测配置信息
    - 请求体：包含mrids
    - 响应：统一响应结构

章节来源
- [scada_yc_controller.go:24-39](file://internal/das-config-server/controller/scada/scada_yc_controller.go#L24-L39)
- [scada_yc_controller.go:41-62](file://internal/das-config-server/controller/scada/scada_yc_controller.go#L41-L62)
- [scada_yc_controller.go:64-85](file://internal/das-config-server/controller/scada/scada_yc_controller.go#L64-L85)
- [scada_yc_controller.go:87-108](file://internal/das-config-server/controller/scada/scada_yc_controller.go#L87-L108)
- [scada_yc_controller.go:110-116](file://internal/das-config-server/controller/scada/scada_yc_controller.go#L110-L116)
- [scada_yc_controller.go:118-130](file://internal/das-config-server/controller/scada/scada_yc_controller.go#L118-L130)
- [scada_yc_controller.go:132-153](file://internal/das-config-server/controller/scada/scada_yc_controller.go#L132-L153)
- [scada_yc_controller.go:155-176](file://internal/das-config-server/controller/scada/scada_yc_controller.go#L155-L176)
- [scada_yc_controller.go:178-199](file://internal/das-config-server/controller/scada/scada_yc_controller.go#L178-L199)
- [scada_yc_controller.go:201-222](file://internal/das-config-server/controller/scada/scada_yc_controller.go#L201-L222)
- [scada_yc_controller.go:224-245](file://internal/das-config-server/controller/scada/scada_yc_controller.go#L224-L245)

### 遥信(yx)点管理
- 基础路径：/config/scada/yx
- 端点列表
  - POST /config/scada/yx/add
    - 描述：新增遥信点配置信息
    - 请求体：遥信数据对象
    - 响应：统一响应结构
  - PATCH /config/scada/yx/update
    - 描述：更新遥信点配置信息
    - 请求体：遥信数据对象
    - 响应：统一响应结构
  - PATCH /config/scada/yx/batchUpdateDeploy
    - 描述：批量更新遥信点配置信息（部署）
    - 请求体：批量更新DTO
    - 响应：统一响应结构
  - PATCH /config/scada/yx/updatePrefix
    - 描述：更新前缀（当前未启用）
  - POST /config/scada/yx/batchReplacePrefixAndName
    - 描述：批量替换前缀与名称（当前未启用）
  - POST /config/scada/yx/batchUpdate
    - 描述：批量更新（当前未启用）
  - POST /config/scada/yx/delete
    - 描述：删除遥信点配置信息
    - 请求体：包含mrids
    - 响应：统一响应结构
  - POST /config/scada/yx/batchDelete
    - 描述：批量删除遥信点配置信息
    - 请求体：包含mrids
    - 响应：统一响应结构
  - GET /config/scada/yx/page
    - 描述：分页查询遥信点配置信息
    - 查询参数：分页条件
    - 响应：统一响应结构+分页元信息
  - GET /config/scada/yx/excludeExistingPage
    - 描述：排除已存在项的分页查询（当前未启用）
  - POST /config/scada/yx/findByMrid
    - 描述：根据ID查询遥信点配置信息
    - 请求体：包含mrids
    - 响应：统一响应结构
  - GET /config/scada/yx/queryList
    - 描述：根据设备ID查询遥信点配置信息
    - 查询参数：equipmentMrid（必填）、type（可选）
    - 响应：统一响应结构

章节来源
- [scada_yx_controller.go:26-41](file://internal/das-config-server/controller/scada/scada_yx_controller.go#L26-L41)
- [scada_yx_controller.go:43-64](file://internal/das-config-server/controller/scada/scada_yx_controller.go#L43-L64)
- [scada_yx_controller.go:66-87](file://internal/das-config-server/controller/scada/scada_yx_controller.go#L66-L87)
- [scada_yx_controller.go:89-110](file://internal/das-config-server/controller/scada/scada_yx_controller.go#L89-L110)
- [scada_yx_controller.go:112-122](file://internal/das-config-server/controller/scada/scada_yx_controller.go#L112-L122)
- [scada_yx_controller.go:124-145](file://internal/das-config-server/controller/scada/scada_yx_controller.go#L124-L145)
- [scada_yx_controller.go:147-168](file://internal/das-config-server/controller/scada/scada_yx_controller.go#L147-L168)
- [scada_yx_controller.go:170-191](file://internal/das-config-server/controller/scada/scada_yx_controller.go#L170-L191)
- [scada_yx_controller.go:193-195](file://internal/das-config-server/controller/scada/scada_yx_controller.go#L193-L195)
- [scada_yx_controller.go:197-218](file://internal/das-config-server/controller/scada/scada_yx_controller.go#L197-L218)
- [scada_yx_controller.go:220-247](file://internal/das-config-server/controller/scada/scada_yx_controller.go#L220-L247)

### 遥控(yk)点管理
- 基础路径：/config/scada/yk
- 端点列表
  - POST /config/scada/yk/add
    - 描述：新增遥控点配置信息
    - 请求体：遥控数据对象
    - 响应：统一响应结构
  - PATCH /config/scada/yk/update
    - 描述：更新遥控点配置信息
    - 请求体：遥控数据对象
    - 响应：统一响应结构
  - PATCH /config/scada/yk/batchUpdateDeploy
    - 描述：批量更新遥控点配置信息（部署）
    - 请求体：批量更新DTO
    - 响应：统一响应结构
  - PATCH /config/scada/yk/updatePrefix
    - 描述：更新前缀（当前未启用）
  - POST /config/scada/yk/batchReplacePrefixAndName
    - 描述：批量替换前缀与名称（当前未启用）
  - POST /config/scada/yk/batchUpdate
    - 描述：批量更新（当前未启用）
  - POST /config/scada/yk/delete
    - 描述：删除遥控点配置信息
    - 请求体：包含mrid或mrids
    - 响应：统一响应结构
  - POST /config/scada/yk/batchDelete
    - 描述：批量删除遥控点配置信息
    - 请求体：包含mrids
    - 响应：统一响应结构
  - GET /config/scada/yk/page
    - 描述：分页查询遥控点配置信息
    - 查询参数：分页条件
    - 响应：统一响应结构+分页元信息
  - POST /config/scada/yk/findByMrid
    - 描述：根据id查询遥控点配置信息
    - 请求体：包含mrid
    - 响应：统一响应结构
  - GET /config/scada/yk/getOffOnAllowDesc
    - 描述：获取遥控点允许值描述
    - 查询参数：offAllow、onAllow
    - 响应：统一响应结构

章节来源
- [scada_yk_controller.go:24-38](file://internal/das-config-server/controller/scada/scada_yk_controller.go#L24-L38)
- [scada_yk_controller.go:40-60](file://internal/das-config-server/controller/scada/scada_yk_controller.go#L40-L60)
- [scada_yk_controller.go:62-82](file://internal/das-config-server/controller/scada/scada_yk_controller.go#L62-L82)
- [scada_yk_controller.go:84-104](file://internal/das-config-server/controller/scada/scada_yk_controller.go#L84-L104)
- [scada_yk_controller.go:106-125](file://internal/das-config-server/controller/scada/scada_yk_controller.go#L106-L125)
- [scada_yk_controller.go:127-147](file://internal/das-config-server/controller/scada/scada_yk_controller.go#L127-L147)
- [scada_yk_controller.go:149-169](file://internal/das-config-server/controller/scada/scada_yk_controller.go#L149-L169)
- [scada_yk_controller.go:179-200](file://internal/das-config-server/controller/scada/scada_yk_controller.go#L179-L200)
- [scada_yk_controller.go:202-222](file://internal/das-config-server/controller/scada/scada_yk_controller.go#L202-L222)
- [scada_yk_controller.go:224-243](file://internal/das-config-server/controller/scada/scada_yk_controller.go#L224-L243)

### 采集节点管理
- 基础路径：/acq/node
- 端点列表
  - POST /acq/node/add
    - 描述：添加节点
    - 请求体：节点数据对象
    - 响应：统一响应结构
  - PATCH /acq/node/update
    - 描述：更新节点
    - 请求体：节点数据对象
    - 响应：统一响应结构
  - DELETE /acq/node/delete
    - 描述：删除节点
    - 查询参数：id
    - 响应：统一响应结构
  - POST /acq/node/batchDelete
    - 描述：批量删除节点
    - 请求体：包含IdList
    - 响应：统一响应结构
  - GET /acq/node/list
    - 描述：节点列表
    - 响应：统一响应结构
  - GET /acq/node/page
    - 描述：节点分页列表
    - 查询参数：分页条件（page、rows等）
    - 响应：统一响应结构+分页元信息
  - GET /acq/node/excelExport
    - 描述：节点数据导出
    - 响应：统一响应结构（导出成功标志）
  - POST /acq/node/excelImport
    - 描述：节点数据导入
    - 表单字段：file（Excel文件）
    - 响应：统一响应结构

章节来源
- [acq_node_controller.go:30-42](file://internal/das-config-server/controller/acq/acq_node_controller.go#L30-L42)
- [acq_node_controller.go:44-65](file://internal/das-config-server/controller/acq/acq_node_controller.go#L44-L65)
- [acq_node_controller.go:67-88](file://internal/das-config-server/controller/acq/acq_node_controller.go#L67-L88)
- [acq_node_controller.go:90-108](file://internal/das-config-server/controller/acq/acq_node_controller.go#L90-L108)
- [acq_node_controller.go:110-132](file://internal/das-config-server/controller/acq/acq_node_controller.go#L110-L132)
- [acq_node_controller.go:134-150](file://internal/das-config-server/controller/acq/acq_node_controller.go#L134-L150)
- [acq_node_controller.go:152-178](file://internal/das-config-server/controller/acq/acq_node_controller.go#L152-L178)
- [acq_node_controller.go:180-217](file://internal/das-config-server/controller/acq/acq_node_controller.go#L180-L217)
- [acq_node_controller.go:219-268](file://internal/das-config-server/controller/acq/acq_node_controller.go#L219-L268)

### 计算点配置、告警阈值设置与数据质量监控
- 当前仓库中未发现直接暴露的计算点配置、告警阈值设置与数据质量监控的REST接口定义。
- 若需扩展，建议在现有控制器分组下新增对应Controller与Service，遵循统一的响应结构与分页规范。

[本节不直接分析具体文件，故无章节来源]

### 实时数据查询、历史数据访问与数据同步机制
- 当前仓库中未发现直接的实时数据查询、历史数据访问与数据同步的REST接口定义。
- 建议后续在独立的数据查询服务或模块中提供相应API，并与现有统一响应结构保持一致。

[本节不直接分析具体文件，故无章节来源]

### 调用示例（以新增遥测点为例）
- 请求
  - 方法：POST
  - URL：/config/scada/yc/add
  - 头部：Content-Type: application/json
  - 请求体：遥测数据对象（参考控制器绑定的模型）
- 响应
  - 结构：{ code, msg, data, meta }
  - 成功时code为业务成功码，data为新增结果；失败时code为非零错误码，msg为错误信息

章节来源
- [scada_yc_controller.go:41-62](file://internal/das-config-server/controller/scada/scada_yc_controller.go#L41-L62)
- [response.go](file://internal/pkg/response/api_result.go)

## 依赖关系分析
- 控制器依赖服务接口，服务接口再依赖存储层与外部系统。
- 路由注册集中在各控制器的Install*Router函数中，便于模块化维护。
- 统一响应封装位于pkg/response，确保跨模块一致。

```mermaid
classDiagram
class ScadaYcController {
+Add(ctx)
+Update(ctx)
+BatchUpdateDeploy(ctx)
+Delete(ctx)
+BatchDelete(ctx)
+Page(ctx)
+FindByMrid(ctx)
+FindByMridLists(ctx)
}
class ScadaYxController {
+Add(ctx)
+Update(ctx)
+BatchUpdateDeploy(ctx)
+Delete(ctx)
+BatchDelete(ctx)
+Page(ctx)
+QueryList(ctx)
}
class ScadaYkController {
+Add(ctx)
+Update(ctx)
+BatchUpdateDeploy(ctx)
+Delete(ctx)
+BatchDelete(ctx)
+Page(ctx)
+GetOffOnAllowDesc(ctx)
}
class AcqNodeController {
+Add(ctx)
+Update(ctx)
+Delete(ctx)
+BatchDelete(ctx)
+List(ctx)
+Page(ctx)
+ExcelExport(ctx)
+ExcelImport(ctx)
}
class Response {
+WriteYfkResponse(ctx, err, data, opts...)
}
ScadaYcController --> Response : "返回统一响应"
ScadaYxController --> Response : "返回统一响应"
ScadaYkController --> Response : "返回统一响应"
AcqNodeController --> Response : "返回统一响应"
```

图表来源
- [scada_yc_controller.go:24-39](file://internal/das-config-server/controller/scada/scada_yc_controller.go#L24-L39)
- [scada_yx_controller.go:26-41](file://internal/das-config-server/controller/scada/scada_yx_controller.go#L26-L41)
- [scada_yk_controller.go:24-38](file://internal/das-config-server/controller/scada/scada_yk_controller.go#L24-L38)
- [acq_node_controller.go:30-42](file://internal/das-config-server/controller/acq/acq_node_controller.go#L30-L42)
- [response.go](file://internal/pkg/response/api_result.go)

章节来源
- [scada_yc_controller.go:24-39](file://internal/das-config-server/controller/scada/scada_yc_controller.go#L24-L39)
- [scada_yx_controller.go:26-41](file://internal/das-config-server/controller/scada/scada_yx_controller.go#L26-L41)
- [scada_yk_controller.go:24-38](file://internal/das-config-server/controller/scada/scada_yk_controller.go#L24-L38)
- [acq_node_controller.go:30-42](file://internal/das-config-server/controller/acq/acq_node_controller.go#L30-L42)

## 性能与优化建议
- 批量操作优先：对大规模配置变更使用batchUpdateDeploy与batchDelete，减少网络往返与事务开销。
- 分页查询：所有分页接口务必合理设置page与rows，避免一次性拉取过多数据。
- 缓存策略：对于频繁读取的配置项（如允许值描述），可在服务层引入缓存以降低数据库压力。
- 异步处理：导入导出等耗时操作可考虑异步任务与回调通知机制，提升用户体验。
- 连接池与超时：确保数据库与外部依赖的连接池大小与超时时间合理配置，避免资源耗尽。

[本节提供一般性指导，无需特定文件来源]

## 故障排查指南
- 请求体校验失败：检查Content-Type是否为application/json，确认请求体字段与模型定义一致。
- 分页参数缺失：确保分页接口传入page与rows等必要参数。
- 统一响应码：根据返回的code定位错误类别，结合msg信息进行快速定位。
- Excel导入失败：检查文件格式与列头是否与导入规则匹配，关注返回的错误详情数组。

章节来源
- [scada_yc_controller.go:50-62](file://internal/das-config-server/controller/scada/scada_yc_controller.go#L50-L62)
- [scada_yx_controller.go:52-64](file://internal/das-config-server/controller/scada/scada_yx_controller.go#L52-L64)
- [scada_yk_controller.go:49-60](file://internal/das-config-server/controller/scada/scada_yk_controller.go#L49-L60)
- [acq_node_controller.go:227-268](file://internal/das-config-server/controller/acq/acq_node_controller.go#L227-L268)

## 结论
本文档梳理了SCADA数据采集模块中与遥测、遥信、遥控及采集节点相关的REST接口，明确了HTTP方法、URL模式、请求/响应结构与关键参数，并提供了调用示例与性能优化建议。对于计算点配置、告警阈值、数据质量监控、实时与历史数据查询等能力，当前仓库未直接暴露相应REST接口，建议后续在独立模块中扩展并保持统一响应规范。

[本节为总结性内容，无需特定文件来源]

## 附录
- 统一响应结构字段说明
  - code：业务错误码
  - msg：对外展示的信息
  - data：数据主体
  - meta：分页元信息（total、hasNext等）

章节来源
- [response.go](file://internal/pkg/response/api_result.go)