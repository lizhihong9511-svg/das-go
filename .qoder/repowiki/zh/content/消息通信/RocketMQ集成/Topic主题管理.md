# Topic主题管理

<cite>
**本文引用的文件**   
- [internal/das-config-server/common/mq_message_topic.go](file://internal/das-config-server/common/mq_message_topic.go)
- [internal/das-config-server/store/rocketmqclient/topics.go](file://internal/das-config-server/store/rocketmqclient/topics.go)
- [internal/das-config-server/app.go](file://internal/das-config-server/app.go)
- [internal/das-config-server/go-control/config/constant.go](file://internal/das-config-server/go-control/config/constant.go)
- [internal/das-dispatch-server/store/rocketmqclient/topics.go](file://internal/das-dispatch-server/store/rocketmqclient/topics.go)
- [internal/das-fault-server/mqhandler/consumer/consumers.go](file://internal/das-fault-server/mqhandler/consumer/consumers.go)
- [internal/das-config-server/mqhandler/frequentalarmconsumer/frequent_alarm_consumer.go](file://internal/das-config-server/mqhandler/frequentalarmconsumer/frequent_alarm_consumer.go)
- [test_basic_alarm_producer.go](file://test_basic_alarm_producer.go)
</cite>

## 目录
1. [简介](#简介)
2. [项目结构](#项目结构)
3. [核心组件](#核心组件)
4. [架构总览](#架构总览)
5. [详细组件分析](#详细组件分析)
6. [依赖关系分析](#依赖关系分析)
7. [性能与容量规划](#性能与容量规划)
8. [故障排查指南](#故障排查指南)
9. [结论](#结论)
10. [附录：Topic清单与命名规范](#appendixtopic清单与命名规范)

## 简介
本文件面向DAS-Go系统的RocketMQ Topic主题管理，聚焦以下目标：
- 统一命名规范与分类体系（配置、调度控制、故障处理等）
- 主题创建、删除、修改流程与属性建议（最大消息大小、存储时间、重试次数等）
- 主题与路由的关系（标签路由、分区分发）
- 权限与访问控制、监控告警配置要点
- 最佳实践（主题规划、容量规划、性能优化）
- 生命周期管理与自动化运维工具使用方法

## 项目结构
DAS-Go采用多服务微服务架构，各服务在各自模块内维护与RocketMQ相关的常量、客户端与消费者。与Topic管理直接相关的代码主要分布在：
- 公共Topic常量定义：common包
- 各服务的Topic列表与自动创建逻辑：store/rocketmqclient
- 应用启动时的初始化与注册：app.go
- 业务域常量（控制、联动、历史等）：go-control/config
- 具体消费者实现与订阅参数：mqhandler/*

```mermaid
graph TB
A["公共常量<br/>common/mq_message_topic.go"] --> B["配置中心服务<br/>store/rocketmqclient/topics.go"]
C["控制域常量<br/>go-control/config/constant.go"] --> B
D["调度服务Topic列表<br/>das-dispatch-server/store/rocketmqclient/topics.go"] --> E["应用初始化<br/>app.go"]
F["故障服务消费者注册<br/>das-fault-server/mqhandler/consumer/consumers.go"] --> E
G["频繁告警消费者<br/>frequentalarmconsumer"] --> E
H["测试生产者示例<br/>test_basic_alarm_producer.go"] --> E
```

图表来源
- [internal/das-config-server/common/mq_message_topic.go:1-94](file://internal/das-config-server/common/mq_message_topic.go#L1-L94)
- [internal/das-config-server/store/rocketmqclient/topics.go:1-28](file://internal/das-config-server/store/rocketmqclient/topics.go#L1-L28)
- [internal/das-config-server/go-control/config/constant.go:13-20](file://internal/das-config-server/go-control/config/constant.go#L13-L20)
- [internal/das-dispatch-server/store/rocketmqclient/topics.go:1-17](file://internal/das-dispatch-server/store/rocketmqclient/topics.go#L1-L17)
- [internal/das-fault-server/mqhandler/consumer/consumers.go:16-28](file://internal/das-fault-server/mqhandler/consumer/consumers.go#L16-L28)
- [internal/das-config-server/mqhandler/frequentalarmconsumer/frequent_alarm_consumer.go:32-43](file://internal/das-config-server/mqhandler/frequentalarmconsumer/frequent_alarm_consumer.go#L32-L43)
- [test_basic_alarm_producer.go:98-133](file://test_basic_alarm_producer.go#L98-L133)

章节来源
- [internal/das-config-server/app.go:117-154](file://internal/das-config-server/app.go#L117-L154)
- [internal/das-config-server/store/rocketmqclient/topics.go:1-28](file://internal/das-config-server/store/rocketmqclient/topics.go#L1-L28)
- [internal/das-config-server/common/mq_message_topic.go:1-94](file://internal/das-config-server/common/mq_message_topic.go#L1-L94)

## 核心组件
- 公共Topic常量：集中定义告警推送、接收、历史操作、遥信变化等主题名称与Tag/ConsumerGroup约定
- 服务级Topic列表：每个服务维护自身需要创建的Topic集合，并在启动时尝试批量创建
- 应用初始化流程：初始化RocketMQ客户端、批量创建Topic、注册并启动消费者
- 控制域常量：定义控制请求/响应、联动、数据处理、历史等主题及MQTT主题
- 消费者订阅：按主题+消费者组+标签表达式进行订阅

章节来源
- [internal/das-config-server/common/mq_message_topic.go:1-94](file://internal/das-config-server/common/mq_message_topic.go#L1-L94)
- [internal/das-config-server/store/rocketmqclient/topics.go:1-28](file://internal/das-config-server/store/rocketmqclient/topics.go#L1-L28)
- [internal/das-config-server/go-control/config/constant.go:13-20](file://internal/das-config-server/go-control/config/constant.go#L13-L20)
- [internal/das-config-server/app.go:117-154](file://internal/das-config-server/app.go#L117-L154)

## 架构总览
下图展示“应用启动—主题创建—消费者注册—消息路由”的整体流程。

```mermaid
sequenceDiagram
participant App as "应用进程"
participant RMQ as "RocketMQ集群"
participant Client as "RocketMQ客户端"
participant Consumer as "消费者处理器"
App->>Client : 初始化客户端(NameServer/Brokers)
App->>Client : 批量创建Topic(来自TopicList)
Client-->>RMQ : CreateTopics(...)
RMQ-->>Client : 返回结果(成功/失败)
App->>Client : 注册消费者(主题/消费者组/标签表达式)
App->>Client : 启动消费者
Note over App,Consumer : 后续生产者在对应Topic发送消息
RMQ-->>Consumer : 投递消息(支持Tag过滤)
```

图表来源
- [internal/das-config-server/app.go:117-154](file://internal/das-config-server/app.go#L117-L154)
- [internal/das-config-server/store/rocketmqclient/topics.go:21-27](file://internal/das-config-server/store/rocketmqclient/topics.go#L21-L27)
- [internal/das-config-server/mqhandler/frequentalarmconsumer/frequent_alarm_consumer.go:441-457](file://internal/das-config-server/mqhandler/frequentalarmconsumer/frequent_alarm_consumer.go#L441-L457)

## 详细组件分析

### 命名规范与分类体系
- 命名风格
  - 使用大写字母、数字和下划线，避免特殊字符；对包含冒号的语义化主题名，提供符合RocketMQ规范的替代名（如将冒号替换为下划线）
  - 以业务域前缀区分，例如 ZNYFK_ 前缀用于采集/告警/控制相关主题
- 分类体系
  - 配置管理域：历史操作、历史告警、人员定位数据/告警等
  - 调度控制域：控制请求/响应、联动、数据处理请求/响应、历史查询
  - 故障处理域：遥信突变（频繁告警）、设备YX变位等
  - 通用/示例域：示例主题用于验证链路

章节来源
- [internal/das-config-server/common/mq_message_topic.go:1-94](file://internal/das-config-server/common/mq_message_topic.go#L1-L94)
- [internal/das-config-server/go-control/config/constant.go:13-20](file://internal/das-config-server/go-control/config/constant.go#L13-L20)
- [internal/das-fault-server/mqhandler/consumer/consumers.go:16-28](file://internal/das-fault-server/mqhandler/consumer/consumers.go#L16-L28)

### 主题清单与归属
- 配置中心服务
  - BASIC_ALARM（基础告警）
  - ZNYFK_DTCHG（频繁告警/遥信变化）
  - ZNYFK_ALARMMESSAGE_REV（告警消息接收）
- 调度服务
  - FWPF_EXAMPLE_TOPIC（示例主题）
- 控制域常量
  - ZNYFK_CONTROL_REQUEST / ZNYFK_CONTROL_RESPOND
  - ZNYFK_JOINCTRL
  - ZNYFK_DATASERVICE_REQUEST / ZNYFK_DATASERVICE_RESPOND
  - ZNYFK_HISTORY
- 公共常量
  - ZNYFK_YXCHG（遥信变化）
  - LOCATION_DATA_TOPIC / LOCATION_ALARM_TOPIC / LOCATION_DATA_TOPIC_TRANS
  - PERSON_TASK_TOPIC
  - ZNYFK_HISTORY:OPERATE / ZNYFK_HISTORY:ALARM（语义化主题名，另有下划线版本）
  - BLACK_START_*（黑启动相关）

章节来源
- [internal/das-config-server/store/rocketmqclient/topics.go:10-27](file://internal/das-config-server/store/rocketmqclient/topics.go#L10-L27)
- [internal/das-dispatch-server/store/rocketmqclient/topics.go:8-16](file://internal/das-dispatch-server/store/rocketmqclient/topics.go#L8-L16)
- [internal/das-config-server/go-control/config/constant.go:13-20](file://internal/das-config-server/go-control/config/constant.go#L13-L20)
- [internal/das-config-server/common/mq_message_topic.go:1-94](file://internal/das-config-server/common/mq_message_topic.go#L1-L94)

### 主题创建、删除与修改
- 创建
  - 启动时通过客户端批量创建：调用 BatchCreateTopic，传入 TopicList 与 NameServer/Brokers
  - 若自动创建失败，日志提示需手动在控制台创建或开启 autoCreateTopicEnable=true
- 删除/修改
  - 当前代码未暴露运行时删除/修改接口；建议在RocketMQ控制台或通过运维脚本执行
  - 变更主题名时需同步更新常量与消费者订阅，避免断流
- 注意事项
  - 确保NameServer可连通，否则跳过自动创建
  - 重复创建不会报错（幂等）

章节来源
- [internal/das-config-server/app.go:129-142](file://internal/das-config-server/app.go#L129-L142)
- [internal/das-config-server/store/rocketmqclient/topics.go:21-27](file://internal/das-config-server/store/rocketmqclient/topics.go#L21-L27)

### 主题属性配置建议
- 最大消息大小
  - 建议根据业务消息体大小设置，避免过大导致堆积或失败
- 存储时间（保留时长）
  - 结合合规与成本，合理设置过期时间，避免磁盘膨胀
- 重试次数与死信队列
  - 消费端应保证幂等；对不可恢复错误启用重试与死信，便于人工介入
- 分区数
  - 根据吞吐与并行度评估，提升水平扩展能力
- 顺序性
  - 如需严格顺序，请结合分区键与单分区策略设计

说明：上述为通用建议，仓库中未提供运行时动态修改属性的API。

### 路由机制：标签与分区
- 标签路由
  - 消费者可通过标签表达式过滤消息，减少无关消息处理
  - 示例：频繁告警消费者订阅时使用 TagExpression
- 分区分发
  - 基于分区键的消息会路由到同一分区，保障局部有序
  - 合理选择分区键（如设备ID、区域ID）以提升均匀性与有序性

章节来源
- [internal/das-config-server/mqhandler/frequentalarmconsumer/frequent_alarm_consumer.go:441-457](file://internal/das-config-server/mqhandler/frequentalarmconsumer/frequent_alarm_consumer.go#L441-L457)

### 权限与访问控制
- 认证凭据
  - 测试示例展示了通过AccessKey/SecretKey进行认证的生产者构造方式
- ACL与白名单
  - 若集群启用ACL，需确保生产/消费账号具备相应Topic读写权限
- 消费者组隔离
  - 不同业务域使用独立消费者组，避免相互影响

章节来源
- [test_basic_alarm_producer.go:98-111](file://test_basic_alarm_producer.go#L98-L111)

### 监控与告警
- 关键指标
  - 生产/消费延迟、堆积量、失败率、重试次数、死信数量
- 日志与追踪
  - 启动阶段输出创建结果与消费者注册信息，便于快速定位问题
- 健康检查
  - 可在消费者内部加入心跳/探针，配合外部监控系统

章节来源
- [internal/das-config-server/app.go:144-153](file://internal/das-config-server/app.go#L144-L153)

### 生命周期管理与自动化运维
- 生命周期
  - 启动：初始化客户端 → 批量创建Topic → 注册消费者 → 启动消费者
  - 运行：持续消费，异常重试与幂等处理
  - 停止：优雅关闭消费者与客户端
- 自动化
  - 通过部署脚本在容器启动时执行批量创建
  - 变更主题名/属性后，触发灰度发布与回滚预案

章节来源
- [internal/das-config-server/app.go:117-154](file://internal/das-config-server/app.go#L117-L154)

## 依赖关系分析
```mermaid
graph LR
Common["common/mq_message_topic.go"] --> TopicsCfg["config-server/store/rocketmqclient/topics.go"]
ControlConst["go-control/config/constant.go"] --> TopicsCfg
DispatchTopics["dispatch-server/store/rocketmqclient/topics.go"] --> AppInit["config-server/app.go"]
FaultConsumers["fault-server/mqhandler/consumer/consumers.go"] --> AppInit
FrequentConsumer["frequentalarmconsumer"] --> AppInit
TestProducer["test_basic_alarm_producer.go"] --> AppInit
```

图表来源
- [internal/das-config-server/common/mq_message_topic.go:1-94](file://internal/das-config-server/common/mq_message_topic.go#L1-L94)
- [internal/das-config-server/store/rocketmqclient/topics.go:1-28](file://internal/das-config-server/store/rocketmqclient/topics.go#L1-L28)
- [internal/das-config-server/go-control/config/constant.go:13-20](file://internal/das-config-server/go-control/config/constant.go#L13-L20)
- [internal/das-dispatch-server/store/rocketmqclient/topics.go:1-17](file://internal/das-dispatch-server/store/rocketmqclient/topics.go#L1-L17)
- [internal/das-fault-server/mqhandler/consumer/consumers.go:16-28](file://internal/das-fault-server/mqhandler/consumer/consumers.go#L16-L28)
- [internal/das-config-server/mqhandler/frequentalarmconsumer/frequent_alarm_consumer.go:32-43](file://internal/das-config-server/mqhandler/frequentalarmconsumer/frequent_alarm_consumer.go#L32-L43)
- [test_basic_alarm_producer.go:98-133](file://test_basic_alarm_producer.go#L98-L133)
- [internal/das-config-server/app.go:117-154](file://internal/das-config-server/app.go#L117-L154)

章节来源
- [internal/das-config-server/app.go:117-154](file://internal/das-config-server/app.go#L117-L154)

## 性能与容量规划
- 主题规划原则
  - 按业务域拆分主题，避免热点冲突
  - 控制单个Topic的写入峰值，必要时拆分为多个子主题
- 容量规划
  - 预估日增量与保留周期，计算磁盘需求
  - 根据并发消费实例数与单实例吞吐，确定分区数
- 性能优化
  - 合理设置批大小与压缩策略
  - 使用合适的分区键，避免倾斜
  - 消费端幂等与去重，降低重复处理开销

[本节为通用指导，不直接分析具体文件]

## 故障排查指南
- 自动创建失败
  - 检查NameServer是否配置且可达
  - 确认是否需要开启自动创建开关或手动在控制台创建
- 消费者无法收到消息
  - 核对主题名、消费者组、标签表达式是否与生产者一致
  - 检查ACL权限与网络连通性
- 消息堆积
  - 扩容消费者实例或增加分区
  - 检查消费端耗时与重试策略
- 主题变更
  - 同步更新常量与订阅方，避免断流

章节来源
- [internal/das-config-server/app.go:129-142](file://internal/das-config-server/app.go#L129-L142)
- [internal/das-fault-server/mqhandler/consumer/consumers.go:24-27](file://internal/das-fault-server/mqhandler/consumer/consumers.go#L24-L27)

## 结论
DAS-Go在各服务内集中维护Topic常量与列表，并通过应用启动流程完成批量创建与消费者注册。建议在生产环境采用严格的命名规范、完善的权限控制与监控告警，并结合业务特征进行容量与性能规划。对于主题属性的变更，优先通过运维平台或控制台执行，确保变更可控与可追溯。

[本节为总结性内容，不直接分析具体文件]

## 附录：Topic清单与命名规范
- 配置管理域
  - ZNYFK_HISTORY:OPERATE / ZNYFK_HISTORY:ALARM（语义化），以及对应的下划线版本
  - LOCATION_DATA_TOPIC / LOCATION_ALARM_TOPIC / LOCATION_DATA_TOPIC_TRANS
  - PERSON_TASK_TOPIC
- 调度控制域
  - ZNYFK_CONTROL_REQUEST / ZNYFK_CONTROL_RESPOND
  - ZNYFK_JOINCTRL
  - ZNYFK_DATASERVICE_REQUEST / ZNYFK_DATASERVICE_RESPOND
  - ZNYFK_HISTORY
- 故障处理域
  - ZNYFK_DTCHG（频繁告警/遥信变化）
  - ZNYFK_YXCHG（遥信变化）
- 其他
  - BASIC_ALARM（基础告警）
  - ZNYFK_ALARMMESSAGE_REV（告警消息接收）
  - FWPF_EXAMPLE_TOPIC（示例）

章节来源
- [internal/das-config-server/common/mq_message_topic.go:1-94](file://internal/das-config-server/common/mq_message_topic.go#L1-L94)
- [internal/das-config-server/store/rocketmqclient/topics.go:10-27](file://internal/das-config-server/store/rocketmqclient/topics.go#L10-L27)
- [internal/das-dispatch-server/store/rocketmqclient/topics.go:8-16](file://internal/das-dispatch-server/store/rocketmqclient/topics.go#L8-L16)
- [internal/das-config-server/go-control/config/constant.go:13-20](file://internal/das-config-server/go-control/config/constant.go#L13-L20)
- [internal/das-fault-server/mqhandler/consumer/consumers.go:16-28](file://internal/das-fault-server/mqhandler/consumer/consumers.go#L16-L28)