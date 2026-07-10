# 设备管理API

<cite>
**本文引用的文件**
- [equipment_controller.go](file://internal/das-config-server/controller/equipment_controller.go)
- [equipment_import_controller.go](file://internal/das-config-server/controller/equipment_import_controller.go)
- [equipment_dto.go](file://internal/das-config-server/api/equipment/equipment_dto.go)
- [equipment_vo.go](file://internal/das-config-server/api/equipment/equipment_vo.go)
- [electricity_user_dto.go](file://internal/das-config-server/api/electricity_user/electricity_user_dto.go)
- [power_area_dto.go](file://internal/das-config-server/api/power_area/power_area_dto.go)
- [station_dto.go](file://internal/das-config-server/api/station/station_dto.go)
- [swagger.yaml](file://api-doc\swagger\das-config-server\swagger.yaml)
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
本文件为“设备管理模块”的RESTful API文档，覆盖设备台账CRUD、设备查询与分页、设备导入导出、设备类型管理，以及与电力用户、供电区域、变电站、馈线、子区域、无线区域等关联实体的管理接口。文档包含HTTP方法、URL模式、请求/响应模型、字段说明、业务约束、调用示例与错误处理建议，帮助开发者快速集成与排障。

## 项目结构
设备管理相关代码主要位于配置服务（das-config-server）中：
- 控制器层：负责路由注册、参数绑定、统一响应封装
- API DTO/VO：定义请求/响应数据结构与校验标签
- 服务层：实现业务逻辑、数据持久化与跨实体联动
- Swagger：提供OpenAPI描述，便于生成文档与客户端SDK

```mermaid
graph TB
Client["客户端"] --> Router["Gin路由组<br/>/config/base/equipment"]
Router --> Ctrl["设备控制器<br/>equipment_controller.go"]
Ctrl --> Svc["设备服务<br/>equipment_service.go"]
Svc --> Repo["仓储/数据库访问"]
ImportCtrl["导入导出控制器<br/>equipment_import_controller.go"] --> ImportSvc["导入导出服务"]
ImportSvc --> Repo
```

图表来源
- [equipment_controller.go:22-64](file://internal/das-config-server/controller/equipment_controller.go#L22-L64)
- [equipment_import_controller.go:23-33](file://internal/das-config-server/controller/equipment_import_controller.go#L23-L33)

章节来源
- [equipment_controller.go:22-64](file://internal/das-config-server/controller/equipment_controller.go#L22-L64)
- [equipment_import_controller.go:23-33](file://internal/das-config-server/controller/equipment_import_controller.go#L23-L33)

## 核心组件
- 设备控制器：提供设备台账增删改查、批量操作、克隆、导出Excel、按条件查询等能力
- 导入导出控制器：提供台区收资与专变收资的Excel模板下载与导入
- DTO/VO：定义查询、新增、更新、分页、导入导出的数据结构
- Swagger定义：提供统一的Response包装与分页元信息

章节来源
- [equipment_controller.go:22-64](file://internal/das-config-server/controller/equipment_controller.go#L22-L64)
- [equipment_import_controller.go:23-33](file://internal/das-config-server/controller/equipment_import_controller.go#L23-L33)
- [equipment_dto.go:8-44](file://internal/das-config-server/api/equipment/equipment_dto.go#L8-L44)
- [equipment_vo.go:5-83](file://internal/das-config-server/api/equipment/equipment_vo.go#L5-L83)
- [swagger.yaml:250-275](file://api-doc\swagger\das-config-server\swagger.yaml#L250-L275)

## 架构总览
设备管理采用分层架构：Controller -> Service -> Repository/DB。所有对外接口通过Gin路由暴露，统一使用YfkResponse或core.Response进行结果封装。

```mermaid
sequenceDiagram
participant C as "客户端"
participant R as "Gin路由"
participant E as "设备控制器"
participant S as "设备服务"
participant D as "数据库"
C->>R : POST /config/base/equipment/add
R->>E : 解析JSON并调用Add()
E->>S : Add(context, entity)
S->>D : 写入设备主表/台账XML
D-->>S : 成功/失败
S-->>E : 返回结果
E-->>C : YfkResponse{code,data,msg}
```

图表来源
- [equipment_controller.go:83-95](file://internal/das-config-server/controller/equipment_controller.go#L83-L95)
- [swagger.yaml:278-300](file://api-doc\swagger\das-config-server\swagger.yaml#L278-L300)

## 详细接口说明

### 通用约定
- 基础路径
  - 设备管理：/config/base/equipment
  - 导入导出：/config/equipmentImport
- 统一响应体
  - 使用YfkResponse或core.Response，包含code、data、msg；分页接口在meta中包含total、hasNext等
- 认证与鉴权
  - 由网关或中间件统一处理，本文不展开
- 错误码
  - 业务错误码见各控制器与服务中的错误构造方式，常见如“入参不能为空”、“绑定失败”等

章节来源
- [swagger.yaml:250-275](file://api-doc\swagger\das-config-server\swagger.yaml#L250-L275)
- [equipment_controller.go:83-95](file://internal/das-config-server/controller/equipment_controller.go#L83-L95)

### 设备台账管理（CRUD）
- 添加设备
  - 方法：POST
  - URL：/config/base/equipment/add
  - 请求体：设备实体（参考TBaseEquipment）
  - 响应：YfkResponse
  - 说明：创建设备主记录，可选同步生成采集点
- 更新设备
  - 方法：POST
  - URL：/config/base/equipment/updateEquipment
  - 请求体：设备实体
  - 响应：core.Response
- 删除设备
  - 方法：DELETE
  - URL：/config/base/equipment/delete
  - 查询参数：id（mrid）
  - 响应：YfkResponse
- 批量删除
  - 方法：POST
  - URL：/config/base/equipment/batchDelete
  - 请求体：mrids集合
  - 响应：YfkResponse
- 批量更新
  - 方法：PATCH
  - URL：/config/base/equipment/batchUpdate
  - 请求体：包含设备对象与更新标记
  - 响应：YfkResponse

章节来源
- [equipment_controller.go:22-64](file://internal/das-config-server/controller/equipment_controller.go#L22-L64)
- [equipment_controller.go:83-95](file://internal/das-config-server/controller/equipment_controller.go#L83-L95)
- [equipment_controller.go:129-140](file://internal/das-config-server/controller/equipment_controller.go#L129-L140)
- [equipment_controller.go:380-392](file://internal/das-config-server/controller/equipment_controller.go#L380-L392)
- [equipment_controller.go:403-419](file://internal/das-config-server/controller/equipment_controller.go#L403-L419)
- [equipment_controller.go:357-369](file://internal/das-config-server/controller/equipment_controller.go#L357-L369)

### 设备查询与分页
- 一次设备分页查询
  - 方法：GET
  - URL：/config/base/equipment/pageOneNew
  - 查询参数：page、rows、subregionMrid、stationMrid、feederMrid、radioAreaMrid、parentMrid、rtuMrid、equipmentType、snId、equipmentSmallType、electricityUserMrid、keyword
  - 响应：YfkResponse + meta(total, hasNext)
- 二次设备分页查询
  - 方法：GET
  - URL：/config/base/equipment/pageSecondNew
  - 查询参数：同一次设备
- 简易列表查询
  - 方法：GET
  - URL：/config/base/equipment/getSimpleList
  - 查询参数：subRegionMrid、name、returnMaxCount
- 按字段简易查询
  - 方法：GET
  - URL：/config/base/equipment/getSimpleListByFileds
  - 查询参数：stationMrid、feederMrid、radioAreaMrid、equipmentName、equipmentClass、returnMaxCount
- 按MRID集合查询
  - 方法：POST
  - URL：/config/base/equipment/listByMridList
  - 请求体：EquipmentQueryDTO（含mridSet）
- 按MRID数组查询
  - 方法：POST
  - URL：/config/base/equipment/listEquipmentByMrids
  - 请求体：[]string
- 获取子设备
  - 方法：GET
  - URL：/config/base/equipment/getChildren
  - 查询参数：stationMrid、mrid（父设备）
- 根据设备类型获取台账实例
  - 方法：GET
  - URL：/config/base/equipment/listCaseByEquipmentTypeId
  - 查询参数：mrid（设备类型MRID）
- 根据设备MRID获取台账实例
  - 方法：GET
  - URL：/config/base/equipment/listCaseByMrid
  - 查询参数：mrid（设备MRID）

章节来源
- [equipment_controller.go:467-511](file://internal/das-config-server/controller/equipment_controller.go#L467-L511)
- [equipment_controller.go:266-300](file://internal/das-config-server/controller/equipment_controller.go#L266-L300)
- [equipment_controller.go:568-603](file://internal/das-config-server/controller/equipment_controller.go#L568-L603)
- [equipment_controller.go:661-676](file://internal/das-config-server/controller/equipment_controller.go#L661-L676)
- [equipment_controller.go:637-649](file://internal/das-config-server/controller/equipment_controller.go#L637-L649)
- [equipment_controller.go:241-253](file://internal/das-config-server/controller/equipment_controller.go#L241-L253)

### 设备导入导出
- 台区收资导入
  - 方法：POST
  - URL：/config/equipmentImport/importRadioAssetFile
  - 请求：multipart/form-data，字段file
  - 响应：YfkResponse
- 台区收资导出模板
  - 方法：GET
  - URL：/config/equipmentImport/exportRadioAssetFile
  - 响应：YfkResponse（返回Excel文件流）
- 专变收资导入
  - 方法：POST
  - URL：/config/equipmentImport/importPowerTransformerAssetFile
  - 请求：multipart/form-data，字段file
  - 响应：YfkResponse
- 专变收资导出模板
  - 方法：GET
  - URL：/config/equipmentImport/exportPowerTransformerAssetFile
  - 响应：YfkResponse（返回Excel文件流）
- 一次设备Excel导出
  - 方法：GET
  - URL：/config/base/equipment/excelExportOne
  - 查询参数：stationMrid、fileName、fileType
  - 响应：YfkResponse（返回Excel文件流）
- 二次设备Excel导出
  - 方法：GET
  - URL：/config/base/equipment/excelExportSecond
  - 查询参数：stationMrid、fileName、fileType
  - 响应：YfkResponse（返回Excel文件流）

章节来源
- [equipment_import_controller.go:23-33](file://internal/das-config-server/controller/equipment_import_controller.go#L23-L33)
- [equipment_import_controller.go:44-92](file://internal/das-config-server/controller/equipment_import_controller.go#L44-L92)
- [equipment_import_controller.go:102-143](file://internal/das-config-server/controller/equipment_import_controller.go#L102-L143)
- [equipment_import_controller.go:399-439](file://internal/das-config-server/controller/equipment_import_controller.go#L399-L439)
- [equipment_import_controller.go:336-397](file://internal/das-config-server/controller/equipment_import_controller.go#L336-L397)
- [equipment_controller.go:690-782](file://internal/das-config-server/controller/equipment_controller.go#L690-L782)

### 设备类型管理
- 设备类型查询/维护
  - 路由前缀：/config/base/equipment
  - 典型能力：按大类/小类查询、按别名/关键字检索、分页
  - 请求/响应：使用设备类型DTO/VO（BaseEquipmentTypeDTO、BaseEquipmentSmalltypeDTO等）
- 设备小类查询
  - 支持分页、关键字、设备大类过滤
  - 请求体：EquipmentSmallTypeQueryDTO

章节来源
- [equipment_dto.go:46-92](file://internal/das-config-server/api/equipment/equipment_dto.go#L46-L92)

### 关联实体管理（电力用户、供电区域、变电站、馈线、子区域、无线区域）
- 电力用户
  - 查询/分页：BaseElectricityUserQueryDTO、BaseElectricityUserPageDTO
  - 新增/更新：BaseElectricityUserDTO（含是否生成点标志、模型实例）
  - 导出：BaseElectricityUserExportDTO
- 供电区域
  - 查询：PowerAreaQueryDTO
  - 分页：PowerAreaPageDTO
- 变电站
  - 查询：StationQueryDTO（继承分页参数）
- 馈线、子区域、无线区域
  - 在设备查询与导入流程中作为关联维度参与筛选与归属关系设置

章节来源
- [electricity_user_dto.go:8-54](file://internal/das-config-server/api/electricity_user/electricity_user_dto.go#L8-L54)
- [power_area_dto.go:5-29](file://internal/das-config-server/api/power_area/power_area_dto.go#L5-L29)
- [station_dto.go:5-13](file://internal/das-config-server/api/station/station_dto.go#L5-L13)

## 依赖分析
- 控制器依赖服务接口，服务依赖仓储与外部服务（站、馈线、台区、用户等）
- 导入导出依赖Excel工具与XML模型解析器
- 统一响应封装贯穿全链路

```mermaid
classDiagram
class EquipmentController {
+Add()
+UpdateEquipment()
+Delete()
+BatchDelete()
+BatchUpdate()
+PageOneNew()
+PageSecondNew()
+GetChildren()
+ExcelExportOne()
+ExcelExportSecond()
}
class EquipmentService {
+Add()
+UpdateEquipment()
+Delete()
+BatchDelete()
+BatchUpdate()
+PageOneNew()
+PageSecondNew()
+GetChildren()
+ImportPowerTransformerAssetFile()
+ImportRadioAssetFile()
}
class EquipmentRepository
class ExcelUtil
class XmlModelUtil
EquipmentController --> EquipmentService : "调用"
EquipmentService --> EquipmentRepository : "读写"
EquipmentService --> XmlModelUtil : "解析XML"
EquipmentController --> ExcelUtil : "导出Excel"
```

图表来源
- [equipment_controller.go:22-64](file://internal/das-config-server/controller/equipment_controller.go#L22-L64)
- [equipment_import_controller.go:23-33](file://internal/das-config-server/controller/equipment_import_controller.go#L23-L33)

章节来源
- [equipment_controller.go:22-64](file://internal/das-config-server/controller/equipment_controller.go#L22-L64)
- [equipment_import_controller.go:23-33](file://internal/das-config-server/controller/equipment_import_controller.go#L23-L33)

## 性能考虑
- 分页查询：合理设置page与rows，避免一次性拉取过多数据
- 批量操作：优先使用批量更新/删除接口，减少网络往返
- 导入导出：大文件导入时注意内存占用，必要时分片处理；导出时控制列数与行数
- 索引优化：对常用查询字段（stationMrid、feederMrid、radioAreaMrid、snId等）建立索引

[本节为通用指导，无需源码引用]

## 故障排查指南
- 参数绑定失败
  - 现象：返回绑定错误码
  - 排查：检查请求体结构与字段名是否与DTO一致
- 必填参数缺失
  - 现象：返回“入参不能为空”
  - 排查：确认mrid、stationMrid、父设备mrid等关键参数是否传递
- 导入失败
  - 现象：Excel导入报错
  - 排查：核对模板列头与顺序，确保数据类型正确（数值、日期、枚举）
- 导出异常
  - 现象：导出无文件或空文件
  - 排查：确认stationMrid是否存在，权限是否足够

章节来源
- [equipment_controller.go:83-95](file://internal/das-config-server/controller/equipment_controller.go#L83-L95)
- [equipment_controller.go:380-392](file://internal/das-config-server/controller/equipment_controller.go#L380-L392)
- [equipment_import_controller.go:44-92](file://internal/das-config-server/controller/equipment_import_controller.go#L44-L92)

## 结论
设备管理API以清晰的层次划分与统一的响应格式，提供了完整的设备台账管理与导入导出能力，并与电力用户、供电区域、变电站、馈线、子区域、无线区域等实体紧密联动。遵循本文档的请求/响应规范与字段约束，可高效完成系统集成与运维自动化。

[本节为总结性内容，无需源码引用]

## 附录

### 设备模型与字段说明（节选）
- 设备主实体关键字段
  - mrid：唯一标识（必填）
  - name：名称（必填）
  - description：描述（必填）
  - equipmentType：设备类型（关联类型ID）
  - equipmentSmalltype：设备小类
  - stationMrid：所属变电站（必填）
  - feederMrid：所属馈线
  - radioAreaMrid：所属台区
  - subregionMrid：所属子区域
  - snId：SN编号
  - objectCase/ledgerCase：模型/台账XML
  - operationStatus/operationTime/downTime：运行状态与时间戳
- 分页元信息
  - total：总数
  - hasNext：是否有下一页
  - pageState：Cassandra专用游标（可选）

章节来源
- [swagger.yaml:43-249](file://api-doc\swagger\das-config-server\swagger.yaml#L43-L249)
- [swagger.yaml:265-275](file://api-doc\swagger\das-config-server\swagger.yaml#L265-L275)

### 调用示例（文本形式）
- 添加设备
  - 请求：POST /config/base/equipment/add
  - 请求体：设备实体JSON
  - 响应：YfkResponse{code=0, data=新设备mrid, msg="成功"}
- 一次设备分页查询
  - 请求：GET /config/base/equipment/pageOneNew?page=1&rows=20&stationMrid=xxx
  - 响应：YfkResponse{code=0, data=[设备列表], meta={total=100, hasNext=true}}
- 台区收资导入
  - 请求：POST /config/equipmentImport/importRadioAssetFile
  - 表单：file=台区收资.xlsx
  - 响应：YfkResponse{code=0, data=true, msg="导入成功"}

[本节为示例说明，无需源码引用]