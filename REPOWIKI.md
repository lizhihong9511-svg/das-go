# DAS-GO 配网自动化系统 - RepoWiki

## 📋 项目概述

**DAS-GO**（Distribution Automation System）是一个基于 Go 语言开发的**配网自动化系统**，采用微服务架构，为配电网提供设备管理、拓扑分析、故障处理、调度控制、数据采集等核心业务能力。

### 核心特性

- ✅ **微服务架构** - 4个独立服务，职责清晰，独立部署
- ✅ **多数据源支持** - SQLite、MySQL、达梦DM8、SQL Server
- ✅ **混合数据库迁移** - AutoMigration（建表）+ SQL Migration（初始数据）
- ✅ **消息中间件** - NATS（主力）+ RocketMQ（兼容）
- ✅ **HTTP服务间调用** - RESTful API + JSON数据交换
- ✅ **图形拓扑管理** - FalkorDB图数据库支持拓扑分析
- ✅ **实时监控** - MQTT物联网协议 + Redis缓存
- ✅ **链路追踪** - SkyWalking APM监控
- ✅ **历史数据分库** - 按季度自动分库策略
- ✅ **设备远程控制** - MQTT + Redis双向控制

---

## 🏗️ 系统架构

### 服务架构图

```
┌─────────────────────────────────────────────────────────────────┐
│                        DAS-GO 微服务架构                          │
├─────────────────────────────────────────────────────────────────┤
│                                                                 │
│  ┌──────────────┐  ┌──────────────┐                            │
│  │ das-config   │  │ das-graph    │                            │
│  │   -server    │  │   -server    │                            │
│  │  :41123      │  │  :10800      │                            │
│  │              │  │              │                            │
│  │ • 设备台账管理│  │ • 拓扑图形管理│                            │
│  │ • 告警处理推送│◄─┤ • CIM文件处理│                            │
│  │ • 配置版本控制│  │ • 拓扑分析计算│                            │
│  │ • SCADA监控  │  │ • FalkorDB   │                            │
│  │ • 数据采集存储│  │ • 图库模型生成│                            │
│  └────────┬─────┘  └────────┬─────┘                            │
│           │                 │                                   │
│           └────────┬────────┘                                   │
│                    │ HTTP调用                                   │
│           ┌────────┴────────┐                                   │
│           │                 │                                   │
│  ┌────────▼─────────┐  ┌───▼──────────────┐                    │
│  │ das-dispatch     │  │ das-fault        │                    │
│  │   -server        │  │   -server        │                    │
│  │  :20001          │  │  :21006          │                    │
│  │                  │  │                  │                    │
│  │ • 能源管理调度    │  │ • 故障研判分析    │                    │
│  │ • 微电网控制      │  │ • 告警智能分析    │                    │
│  │ • 潮流计算        │  │ • 频繁告警统计    │                    │
│  │ • 储能系统管理    │  │ • 环网告警处理    │                    │
│  │ • 平衡图生成      │  │ • 历史告警查询    │                    │
│  └──────────────────┘  └──────────────────┘                    │
│                                                                 │
│  ┌──────────────────────────────────────────────────┐          │
│  │              消息中间件 & 缓存                     │          │
│  │  NATS (主力)  │  RocketMQ (兼容)  │  Redis (3实例)│          │
│  │  MQTT (物联网) │  FalkorDB (图数据库)              │          │
│  └──────────────────────────────────────────────────┘          │
│                                                                 │
└─────────────────────────────────────────────────────────────────┘
```

### 技术栈详情

| 类别 | 技术 | 版本 | 用途说明 |
|------|------|------|----------|
| **开发语言** | Go | 1.24.0+ | 主要开发语言，高性能并发 |
| **Web框架** | Gin | 1.10.1 | HTTP服务，轻量高效 |
| **ORM框架** | GORM | 1.30.0 | 数据库操作，自动迁移 |
| **数据库-SQLite** | SQLite | 1.25.0 | 轻量级本地存储，WAL模式 |
| **数据库-MySQL** | MySQL | 1.6.0 | 关系型数据存储 |
| **数据库-达梦** | DM8 | 0.7.0 | 国产数据库支持 |
| **数据库-SQLServer** | SQL Server | 1.6.1 | 企业级数据库 |
| **图数据库** | FalkorDB | 2.1.0 | 拓扑关系存储与分析 |
| **消息-NATS** | NATS | 1.38.0 | 轻量级消息中间件（主力） |
| **消息-RocketMQ** | RocketMQ | 2.1.2 | 企业级消息队列（兼容） |
| **缓存** | Redis | 9.17.2 | 缓存/会话/分布式锁 |
| **物联网** | MQTT (Paho) | 1.5.0 | 设备消息推送 |
| **链路追踪** | SkyWalking | 1.5.0 | APM性能监控 |
| **配置管理** | Viper | 1.20.1 | 配置文件加载 |
| **定时任务** | Cron | 3.0.1 | 定时调度任务 |
| **API文档** | Swagger | 1.16.6 | API文档自动生成 |
| **Excel处理** | Excelize | 2.10.1 | 数据导入导出 |
| **雪花算法** | Snowflake | 0.3.0 | 分布式ID生成 |
| **验证器** | Validator | 10.27.0 | 参数校验 |

---

## 📁 项目结构

```
F:\das-go/
│
├── cmd/                                    # 🚀 服务入口（4个微服务）
│   ├── das-config-server/                  # 配置中心服务入口
│   │   └── main.go                         # go:generate swag 生成API文档
│   ├── das-graph-server/                   # 图形拓扑服务入口
│   │   └── main.go
│   ├── das-dispatch-server/                # 调度服务入口
│   │   └── main.go
│   └── das-fault-server/                   # 故障服务入口
│       └── main.go
│
├── configs/                                # ⚙️ 配置文件
│   ├── das-config.yaml                     # 配置中心配置（最全，227行）
│   ├── das-graph.yaml                      # 图形服务配置（117行）
│   ├── das-dispatch-server.yaml            # 调度服务配置（138行）
│   └── das-fault-server.yaml               # 故障服务配置（136行）
│
├── internal/                               # 🔧 内部代码（不对外暴露）
│   │
│   ├── das-config-server/                  # 📦 配置中心服务实现
│   │   ├── api/                            # API定义（DTO/VO/Request，30+文件）
│   │   │   ├── acq/                        # 数据采集API
│   │   │   ├── alarm_mq/                   # 告警消息API
│   │   │   ├── alarm_rpc/                  # 告警RPC API
│   │   │   ├── equipment/                  # 设备API
│   │   │   ├── station/                    # 站点API
│   │   │   └── ... (更多)
│   │   │
│   │   ├── controller/                     # HTTP控制器层（28个控制器）
│   │   │   ├── equipment_controller.go     # 设备管理
│   │   │   ├── basicAlarm_controller.go    # 基础告警
│   │   │   ├── frequent_alarm_controller.go# 频繁告警
│   │   │   ├── history_alarm_controller.go # 历史告警
│   │   │   ├── graph_config_controller.go  # 图形配置
│   │   │   ├── acq/                        # 数据采集控制器（9个）
│   │   │   ├── scada/                      # SCADA控制器（15个）
│   │   │   ├── dataquery/                  # 数据查询控制器（9个）
│   │   │   ├── control/                    # 控制测试控制器
│   │   │   └── ... (共28个控制器)
│   │   │
│   │   ├── service/                        # 业务逻辑层（36个服务）
│   │   │   ├── BasicAlarmService.go        # 基础告警服务
│   │   │   ├── EquipmentService.go         # 设备服务
│   │   │   └── ... (36个服务文件)
│   │   │
│   │   ├── store/                          # 数据访问层
│   │   │   ├── database/                   # 主配置数据库
│   │   │   ├── database_acq/               # 采集数据库
│   │   │   ├── constant_cache/             # 常量缓存
│   │   │   ├── mqttclient/                 # MQTT客户端
│   │   │   └── rocketmqclient/             # RocketMQ客户端
│   │   │
│   │   ├── mqhandler/                      # 消息消费者（RocketMQ）
│   │   │   ├── basicalarmconsumer/         # 基础告警消费者
│   │   │   ├── frequentalarmconsumer/      # 频繁告警消费者
│   │   │   ├── alarmmessageconsumer/       # 告警消息消费者
│   │   │   └── historyoperateconsumer/     # 历史操作消费者
│   │   │
│   │   ├── mqtthandler/                    # MQTT消息处理（5个文件）
│   │   │
│   │   ├── natsconsumer/                   # NATS消费者（新架构）
│   │   │   ├── natsconsumer.go             # 消费者注册中心
│   │   │   └── consumer_demo.go            # 消息处理示例
│   │   │
│   │   ├── jobs/                           # 定时任务
│   │   │   ├── history_task/               # 历史数据存储任务
│   │   │   └── manager.go                  # 任务管理器
│   │   │
│   │   ├── listener/                       # 事件监听器
│   │   │
│   │   ├── migrations/                     # SQL迁移文件
│   │   │   └── config/                     # 配置数据源迁移
│   │   │       └── V1.0.2__*.sql           # 版本化SQL文件
│   │   │
│   │   ├── go-control/                     # 设备控制模块
│   │   │   ├── mqtt/                       # MQTT控制
│   │   │   ├── redis/                      # Redis控制
│   │   │   └── service/                    # 控制服务
│   │   │
│   │   ├── enums/                          # 枚举定义（30+目录）
│   │   ├── utils/                          # 工具类（18个文件）
│   │   ├── options/                        # 配置选项
│   │   ├── config/                         # 配置结构
│   │   ├── model/                          # 数据模型
│   │   │
│   │   ├── app.go                          # 🎯 应用初始化入口（231行）
│   │   ├── server.go                       # 🔄 服务生命周期管理（197行）
│   │   ├── router.go                       # 🛣️ 路由配置（132行，100+路由）
│   │   └── run.go                          # 服务运行
│   │
│   ├── das-graph-server/                   # 🎨 图形拓扑服务实现
│   │   ├── api/                            # API定义（4个文件）
│   │   ├── controller/                     # 控制器（6个文件）
│   │   ├── service/                        # 业务服务（14个文件）
│   │   │   └── topo_graph.go               # 拓扑图核心服务（1593行）
│   │   ├── store/                          # 数据访问层
│   │   │   ├── graphdatabase/              # FalkorDB图数据库操作
│   │   │   ├── mqttclient/                 # MQTT客户端
│   │   │   └── rocketmqclient/             # RocketMQ客户端
│   │   ├── model/                          # 数据模型
│   │   │   └── das-topo-hb/                # 拓扑河北模型
│   │   │       ├── ttopofile/              # 拓扑文件模型
│   │   │       └── ttopograph/             # 拓扑图形模型
│   │   ├── enums/                          # 枚举定义
│   │   ├── mqhandler/                      # 消息消费者
│   │   ├── mqtthandler/                    # MQTT处理
│   │   ├── options/                        # 配置选项
│   │   ├── config/                         # 配置结构
│   │   ├── app.go                          # 应用初始化（185行）
│   │   ├── server.go                       # 服务生命周期
│   │   └── router.go                       # 路由配置
│   │
│   ├── das-dispatch-server/                # ⚡ 调度服务实现
│   │   ├── api/                            # API定义（17个文件）
│   │   ├── controller/                     # 控制器（7个文件）
│   │   ├── service/                        # 业务服务（17个文件）
│   │   ├── energy/                         # 能源管理（核心）
│   │   │   └── (7个子目录，能源调度逻辑)
│   │   ├── store/                          # 数据访问层
│   │   │   ├── database/                   # 数据库
│   │   │   ├── mqttclient/                 # MQTT客户端
│   │   │   └── rocketmqclient/             # RocketMQ客户端
│   │   ├── task/                           # 定时任务
│   │   ├── mqhandler/                      # 消息消费者
│   │   ├── mqtthandler/                    # MQTT处理
│   │   ├── utils/                          # 工具类
│   │   ├── enums/                          # 枚举定义
│   │   ├── options/                        # 配置选项
│   │   ├── config/                         # 配置结构
│   │   ├── app.go                          # 应用初始化（198行）
│   │   ├── server.go                       # 服务生命周期
│   │   └── router.go                       # 路由配置
│   │
│   ├── das-fault-server/                   # 🔍 故障服务实现
│   │   ├── api/                            # API定义（16个文件）
│   │   ├── controller/                     # 控制器（7个文件）
│   │   ├── service/                        # 业务服务（22个文件）
│   │   ├── store/                          # 数据访问层
│   │   │   ├── database/                   # 数据库
│   │   │   ├── mqttclient/                 # MQTT客户端
│   │   │   └── natsclient/                 # NATS客户端
│   │   ├── mqhandler/                      # 消息消费者
│   │   ├── mqtthandler/                    # MQTT处理
│   │   ├── natshandler/                    # NATS处理
│   │   │   └── consumer/                   # NATS消费者
│   │   ├── task/                           # 定时任务（2个文件）
│   │   ├── utils/                          # 工具类（6个文件）
│   │   ├── enums/                          # 枚举定义（18个文件）
│   │   ├── constant/                       # 常量定义
│   │   ├── options/                        # 配置选项
│   │   ├── config/                         # 配置结构
│   │   ├── app.go                          # 应用初始化（146行）
│   │   ├── server.go                       # 服务生命周期
│   │   └── router.go                       # 路由配置
│   │
│   └── pkg/                                # 📚 公共包（跨服务共享）
│       ├── message/                        # 消息中间件封装
│       │   └── nats_client.go              # NATS客户端（415行）
│       │       ├── InitNATS()              # 初始化NATS连接
│       │       ├── GetNATSClient()         # 获取单例客户端
│       │       ├── Publish()               # 发布消息（支持多种类型）
│       │       ├── PublishJSON()           # 发布JSON消息
│       │       ├── PublishJetStream()      # 发布持久化消息
│       │       ├── NATSConsumerRegistry    # 消费者注册中心
│       │       └── InitAndRegisterNATSConsumer() # 一体化初始化
│       │
│       ├── datasource/                     # 多数据源管理
│       │   └── (数据源管理器、季度分库策略)
│       │
│       ├── httpclient/                     # HTTP客户端封装
│       │   ├── api/                        # API调用封装
│       │   ├── yfkclient/                  # 云风客户端
│       │   └── yuntuclient/                # 云图客户端
│       │
│       ├── options/                        # 通用配置选项
│       │   ├── nats.go                     # NATS配置
│       │   ├── redis.go                    # Redis配置
│       │   ├── mqtt.go                     # MQTT配置
│       │   └── ... (11个配置文件)
│       │
│       ├── server/                         # 服务器框架
│       │   ├── genericapiserver/           # 通用HTTP服务器
│       │   ├── grpcserver/                 # gRPC服务器
│       │   └── buildinfo/                  # 构建信息
│       │
│       ├── code/                           # 错误码定义（5个文件）
│       ├── response/                       # 响应封装（3个文件）
│       ├── converter/                      # 类型转换工具
│       ├── collection/                     # 集合工具
│       └── httpclient/                     # HTTP客户端工具
│
├── api-doc/                                # 📖 API文档
│   └── swagger/                            # Swagger文档
│       ├── das-config-server/              # 配置中心API文档
│       │   ├── docs.go
│       │   ├── swagger.json
│       │   └── swagger.yaml
│       ├── das-graph-server/               # 图形服务API文档
│       ├── das-fault-server/               # 故障服务API文档
│       └── das-dispatch-server/            # 调度服务API文档
│
├── docs/                                   # 📝 项目文档
│   ├── images/                             # 文档图片
│   └── error_code_generated.md             # 错误码文档
│
├── build/                                  # 🏗️ 构建输出
│
├── go.mod                                  # Go模块依赖（200行）
├── go.sum                                  # 依赖校验文件
├── readme.md                               # 项目说明文档（387行）
├── requests.http                           # HTTP请求测试文件
├── pre-commit.sh                           # Git预提交钩子脚本
├── setup-pre-commit.sh                     # 设置预提交钩子
└── setup-pre-commit.bat                    # Windows设置脚本
```

---

## 🚀 核心服务详解

### 1. das-config-server（配置中心服务）

**服务端口**: 41123  
**服务定位**：配网系统的核心配置管理中心，负责设备台账、告警处理、数据采集、SCADA监控等关键业务。

#### 核心职责

- 📊 **设备台账管理** - 站点、馈线、变压器、开关等设备全生命周期管理
- 🚨 **告警处理** - 基础告警、频繁告警、历史告警、环网告警、智能告警规则
- 📡 **数据采集** - YC（遥测）、YX（遥信）、YK（遥控）、DD（电度）等实时数据
- 📈 **SCADA监控** - 实时数据查询、统计分析、历史数据、操作监控
- 📁 **图形配置** - 拓扑图形管理、版本控制、台账绑定
- 🔄 **配置版本** - 配置变更监听、版本管理、缓存同步
- 📤 **消息推送** - MQTT实时推送、NATS消息队列
- 🎮 **设备控制** - 远程控制测试、遥控操作

#### 多数据源架构

```yaml
datasource:
  - name: config                    # 配置数据源（主库）
    database: F:/data/config2.db
    database-type: sqlite
    auto-migrate: true              # 启用自动建表
    sql-migrate: true               # 启用SQL迁移
    
  - name: acq                       # 采集数据源
    database: F:/data/yfk_acq.db
    database-type: sqlite
    auto-migrate: false
    
  - name: history                   # 历史数据源（季度分库）
    database: D:/data
    database-prefix: data_server    # data_server2026Q1.db
    db-past-years: 1                # 加载过去1年
    db-future-years: 1              # 预创建未来1年
    auto-migrate: true
```

**Redis实例**：
- **DB0** - 主缓存、配置版本、控制指令
- **DB4** - 预留缓存
- **DB5** - 历史数据监听

#### 应用启动流程

```go
// internal/das-config-server/app.go
func run(opts *options.Options) app.RunFunc {
    return func(basename string) error {
        // 1. 初始化日志
        log.Init(opts.Log)
        defer log.Flush()
        
        // 2. 初始化多数据源（config、acq、history）
        datasource.GetDataSourceManager().InitFromViper()
        
        // 3. 执行数据库迁移
        runMigration()
        // - AutoMigration: 自动建表（config + acq）
        // - SQL Migration: 插入初始数据
        
        // 4. 初始化Redis（DB0、DB4、DB5）
        datasource.GetRedisManager().InitFromViper()
        
        // 5. 初始化历史数据缓存
        constant_cache.InitHistoryTableCache()
        
        // 6. 初始化链路追踪（SkyWalking）
        sky.New(&sky.Options{
            EnableType: opts.SkywalkingOptions.EnableType,
            Addr:       opts.SkywalkingOptions.Addr,
            ServerName: basename,
        })
        
        // 7. 初始化NATS消息中间件
        initNATS()
        // - 初始化NATS连接
        // - 注册消费者
        // - 启动消费者
        
        // 8. 初始化MQTT
        initMqtt(opts.MQTTOptions)
        
        // 9. 初始化ControlService单例
        initControlService()
        // - 注入Redis客户端
        // - 注入MQTT Publisher
        
        // 10. 启动HTTP服务
        cfg := config.CreateConfigFromOptions(opts)
        return Run(cfg)
    }
}
```

#### 数据库迁移实现

```go
//go:embed migrations
var migrationFS embed.FS

func runMigration() error {
    // 阶段1: AutoMigration建表
    configDb, _ := database.GetRDSFactory()
    if err := configDb.AutoMigrate(); err != nil {
        return err
    }
    
    acqDb, _ := database_acq.GetRDSFactory()
    if err := acqDb.AutoMigrate(); err != nil {
        return err
    }
    
    // 阶段2: SQL Migration插入初始数据
    if err := datasource.RunMigrationsWithFS(migrationFS, "migrations"); err != nil {
        return err
    }
    
    return nil
}
```

#### 路由清单（100+路由）

```go
// internal/das-config-server/router.go

// 设备管理（9个路由组）
controller.InstallEquipmentRouter(g)        // 设备
controller.InstallStationRouter(g)          // 站点
controller.InstallRegionRouter(g)           // 区域
controller.InstallSubregionRouter(g)        // 子区域
controller.InstallFeederRouter(g)           // 馈线
controller.InstallRadioAreaRouter(g)        // 台区
controller.InstallElectricityUserRouter(g)  // 用电户
controller.InstallPowerAreaRouter(g)        // 电源区域
controller.InstallFeederInstallPlanRouter(g)// 馈线安装计划

// 告警管理（6个路由组）
controller.InstallBasicAlarmRouter(g)       // 基础告警
controller.InstallFrequentAlarmRouter(g)    // 频繁告警
controller.InstallHistoryAlarmRouter(g)     // 历史告警
controller.InstallRingAlarmRouter(g)        // 环网告警
controller.InstallIntelligentAlarmRuleRouter(g) // 智能告警规则
controller.InstallStatisticAlarmRouter(g)   // 告警统计

// SCADA监控（13个路由组）
scada.InstallScadaYcRouter(g)               // 遥测
scada.InstallScadaYxRouter(g)               // 遥信
scada.InstallScadaYkRouter(g)               // 遥控
scada.InstallScadaYcAlarmRouter(g)          // 遥测告警
scada.InstallScadaYxAlarmRouter(g)          // 遥信告警
scada.InstallScadaSetRouter(g)              // 定值
scada.InstallScadaDdRouter(g)               // 电度
scada.InstallScadaCalculationRouter(g)      // 计算量
scada.InstallScadaCalculationRouter(g)      // 计算
// ... 等

// 数据查询（9个路由组）
dataquery.InstallRealtimeDataQueryRouter(g) // 实时数据
dataquery.InstallStatisticsRouter(g)        // 统计
dataquery.InstallHistoryDataRouter(g)       // 历史数据
dataquery.InstallRadioAreaMonitorRouter(g)  // 台区监控
dataquery.InstallFeederMonitoringRouter(g)  // 馈线监控
// ... 等

// 采集服务（9个路由组）
acq.InstallAcqYxRouter(g)                   // 采集遥信
acq.InstallAcqYcRouter(g)                   // 采集遥测
acq.InstallAcqYkRouter(g)                   // 采集遥控
acq.InstallAcqSetRouter(g)                  // 采集定值
acq.InstallAcqDdRouter(g)                   // 采集电度
acq.InstallAcqChannelRouter(g)              // 通道
acq.InstallAcqNodeRouter(g)                 // 节点
acq.InstallAcqProtocolRouter(g)             // 协议
acq.InstallAcqSysTableRouter(g)             // 系统表

// 控制服务（2个路由组）
control.InstallControlTestRouter(g)         // 控制测试
control.InstallRemoteControlRouter(g)       // 远程控制
```

#### 中间件链

```go
func installMiddleware(g *gin.Engine) {
    // 1. 链路追踪（SkyWalking）
    g.Use(v3.Middleware(g, go2sky.GetGlobalTracer()))
    
    // 2. 请求前后链路追踪
    g.Use(middleware.WrapSpanForHttp())
    
    // 3. 设置TokenId
    g.Use(middleware.SetTokenId())
}
```

#### 定时任务配置

```yaml
scheduled-tasks:
  enabled: false                    # 定时任务总开关
  
  clear-data-job:                   # 清理历史数据
    enabled: true
    cron: "0 0/15 * * * *"          # 每15分钟
    
  rejected-task-retry-job:          # 被拒绝任务重试
    enabled: false
    cron: "0/10 * * * * *"          # 每10秒
    
  update-listen-job:                # 监听配置变化
    enabled: false
    cron: "0 0/15 * * * *"
    listen-redis-name: DB5
    config-redis-name: DB0
    
  storage-task:                     # 存储分钟级数据
    enabled: true
    datasource-name: history
    redis-batch-size: 4000
    db-commit-threshold: 3600
    db-insert-batch-size: 300
    
  create-shard-table-job:           # 季度DB预创建
    enabled: true
    cron: "0 0 2 * * *"             # 每天凌晨2点
    
  radio-area-error-sync-job:        # 台区错误信息同步
    enabled: false
    cron: "0 */1 * * * ?"           # 每1分钟
```

#### 服务优雅关闭

```go
// internal/das-config-server/server.go
s.gs.AddShutdownCallback(shutdown.ShutdownFunc(func(string) error {
    // 1. 关闭所有数据源
    datasource.GetDataSourceManager().CloseAll()
    
    // 2. 关闭HTTP服务
    s.genericAPIServer.Close()
    
    // 3. 停止定时任务
    if s.manager != nil {
        s.manager.Stop()
    }
    
    return nil
}))
```

---

### 2. das-graph-server（图形拓扑服务）

**服务端口**: 10800  
**服务定位**：配网拓扑图形管理与分析服务，负责CIM文件处理、图库模型生成、拓扑计算等。

#### 核心职责

- 🗺️ **拓扑图形管理** - 图形上传、版本管理、图库生成
- 📐 **CIM文件处理** - CIM文件解析、USF转换、SVG生成
- 🔗 **拓扑分析** - 连通性分析、供电路径、故障定位
- 🎯 **图数据库** - FalkorDB图数据库操作、模型生成
- 📊 **自动成图** - 低压台区图、专变台区图、馈线平衡图
- 🖼️ **用户图管理** - 用户低压台区图生成与绑定

#### 图数据库配置

```yaml
falkordb:
  addr: ${FalkorDB_HOST:192.168.59.164}:${FalkorDB_PORT:16380}
  username: ""
  password: GD5TKExU#Iu2wXm0
```

#### 核心服务方法

```go
// internal/das-graph-server/service/topo_graph.go
type TopoGraphService interface {
    // 图形查询
    GraphPageQuery(ctx, req)              // 分页查询图形
    QueryGraphInfoByFeeder(ctx, feederId) // 根据馈线查询
    GetGraphList(ctx, drawType)           // 获取图形列表
    GetByIds(ctx, ids)                    // 批量查询
    
    // 图形管理
    DelGraph(ctx, dto)                    // 删除图形
    DelGraphByGraphName(ctx, graphName)   // 根据名称删除
    DelGraphs(ctx, graphIds)              // 批量删除
    CleanGraphModel(ctx, graphId)         // 清理图模型
    
    // 文件上传
    BatchImport(ctx, req)                 // 批量导入
    UploadCIMFiles(ctx, req)              // 上传CIM文件
    UploadCIMFileOnly(ctx, req)           // 仅上传CIM
    BindUsfFileToLedger(ctx, req)         // 绑定USF到台账
    
    // 模型生成
    ChangeVersionAndGenModel(ctx, id, version)  // 变更版本并生成模型
    UpdateModelWithCIMFile(ctx, req)      // 更新模型（带CIM）
    UpdateModelWithoutCIMFile(ctx, req)   // 更新模型（无CIM）
    RebindAnalogsToUsf(ctx, graphId)      // 重新绑定量测
    
    // 专变台区图
    GenerateDedicatedAreaDiagram(ctx, req)// 生成专变台区图
    
    // 馈线平衡图
    GenerateFeederBalanceDiagram(ctx, req)// 生成馈线平衡图
}
```

#### 模型生成队列

```go
// 单线程执行队列，保证模型生成顺序
type modelGenQueue struct {
    queue        chan func()          // 任务队列（容量1000）
    runningCount int32                // 正在执行的任务数（原子操作）
    stop         chan struct{}        // 停止信号
    once         sync.Once            // 单次执行
}

// 提交流程
modelGenQueueInstance.submit(func() {
    defer func() {
        if r := recover(); r != nil {
            log.Errorf("genModel panic: %v", r)
            entity.GraphStatus = "GENERATED_FAIL"
        }
        // 更新状态
        _, _ = s.repo.UpdateById(ctx, entity)
        // 发送MQTT消息
        mqttclient.SendMessage("/UIOT/HB/T31/GENMODEL", entity)
    }()
    
    // 1. 清理旧模型
    s.graphModelSrv.cleanModel(ctx, graphId)
    
    // 2. 生成新模型
    s.graphModelSrv.genModel(ctx, graphId, cimFilePath)
    
    // 3. 生成台账
    if generateLedger {
        s.graphModelSrv.generateLedgerAndPoint(ctx, cimFilePath, graphId)
    }
})
```

#### 应用启动流程

```go
// internal/das-graph-server/app.go
func run(opts *options.Options) app.RunFunc {
    return func(basename string) error {
        // 1. 初始化日志
        log.Init(opts.Log)
        defer log.Flush()
        
        // 2. 初始化数据源
        datasource.GetDataSourceManager().InitFromViper()
        
        // 3. 初始化图数据库（FalkorDB）
        graphdatabase.InitGraphDatabase(opts.FalkordbOptions)
        
        // 4. 初始化链路追踪
        sky.New(&sky.Options{...})
        
        // 5. 初始化Redis
        initRedis(opts.RedisOptions)
        
        // 6. 初始化MQTT
        initMqtt(opts.MQTTOptions)
        
        // 7. 启动HTTP服务
        cfg := config.CreateConfigFromOptions(opts)
        return Run(cfg)
    }
}
```

---

### 3. das-dispatch-server（调度服务）

**服务端口**: 20001  
**服务定位**：配网能源调度与微电网控制服务，负责能源管理、潮流计算、储能系统调度等。

#### 核心职责

- ⚡ **能源管理** - 能源调度、负荷预测、发电计划
- 🔋 **储能系统** - 储能充放电策略、SOC管理
- 🌐 **微电网控制** - 并网/孤岛切换、黑启动
- 📊 **潮流计算** - 网络潮流分析、电压优化
- 📈 **平衡图生成** - 有功平衡图、无功控制图
- 🎯 **模拟数据** - 模拟数据生成、测试数据管理

#### 核心配置

```yaml
# das-dispatch-server.yaml

# 数据库（达梦DM8）
database:
  database-type: dm8
  host: ${DM_HOST:192.168.59.161}:${DM_PORT:5236}
  username: SYSDBA
  password: ${DM_PASSWORD:DM3tKExa#Iu3wAi0}
  database: das_dispatch_hb
  auto-migrate: false

# 定时任务
scheduled-task:
  enable: true
  line-balance-cron: "0 */5 * * * *"        # 线路平衡计算（每5分钟）
  courts-balance-cron: "0 */5 * * * *"      # 台区平衡计算（每5分钟）
  balance-cron: "0 */15 * * * *"            # 主动平衡计算（每15分钟）
  storage-discharge-cron: "0 0 22 * * *"    # 夜间储能放电（每天22:00）
  storage-charge-cron: "0 0 16 * * *"       # 白天储能充电（每天16:00）
  clear-cache-cron: "0 0 2 * * *"           # 清除缓存（每天02:00）

# 模拟数据来源
simulation-is-db: false                     # false=从Redis读取

# 储能配置
balance-line-only-storage-enable: true      # 仅启用储能进行主动平衡

# 潮流计算服务
calc-url: "localhost:5000/calc"
```

#### 应用启动流程

```go
// internal/das-dispatch-server/app.go
func run(opts *options.Options) app.RunFunc {
    return func(basename string) error {
        // 1. 初始化日志
        log.Init(opts.Log)
        defer log.Flush()
        
        // 2. 初始化数据库
        storeIns, _ := database.GetRDSFactory(opts.DatabaseOptions)
        store.SetClient(storeIns)
        
        // 3. 初始化链路追踪
        sky.New(&sky.Options{...})
        
        // 4. 初始化RocketMQ
        initRocketMQ(opts.RocketMQOptions)
        
        // 5. 初始化Redis
        initRedis(opts.RedisOptions)
        service.SetGlobalRedisClient(redisIns)  // 注入到service层
        
        // 6. 初始化MQTT
        initMqtt(opts.MQTTOptions)
        
        // 7. 设置业务配置
        service.SetSimulationIsDB(opts.SimulationIsDB)
        service.SetOnlyStorageEnable(opts.OnlyStorageEnable)
        service.SetCalcUrl(opts.CalcUrl)
        
        // 8. 启动HTTP服务
        cfg := config.CreateConfigFromOptions(opts)
        return Run(cfg)
    }
}
```

---

### 4. das-fault-server（故障服务）

**服务端口**: 21006  
**服务定位**：配网故障研判与告警分析服务，负责故障定位、告警统计、智能分析等。

#### 核心职责

- 🔍 **故障研判** - 故障定位、故障类型判断、影响范围分析
- 🚨 **告警分析** - 告警关联分析、频繁告警统计、智能告警
- 📊 **历史告警** - 历史告警查询、告警趋势分析
- 🔄 **环网告警** - 环网柜告警处理、开关状态分析
- 📡 **消息处理** - NATS消息消费、MQTT消息推送

#### 核心配置

```yaml
# das-fault-server.yaml

# 数据库（SQLite）
datasource:
  - name: fault
    database: D:/data/fault.db
    database-type: sqlite
    auto-migrate: true
    sql-migrate: true

# Redis
redis:
  - name: DB0
    database: 0
  - name: DB1
    database: 1

# NATS
nats:
  url: nats://${HOST_IP:192.168.59.164}:${NATS_PORT:4222}
  username: ${NATS_USERNAME:mqadmin}
  password: ${NATS_PASSWORD:UrOc#39KhMUu3P@4}

# 定时任务
scheduled-task:
  enable: true
  delay-process-fault-cron: "*/5 * * * * *"  # 延迟处理故障（每5秒）
```

#### 应用启动流程

```go
// internal/das-fault-server/app.go
func run(opts *options.Options) app.RunFunc {
    return func(basename string) error {
        // 1. 初始化日志
        log.Init(opts.Log)
        defer log.Flush()
        
        // 2. 初始化多数据源
        datasource.GetDataSourceManager().InitFromViper()
        
        // 3. 执行数据库迁移
        runMigration()
        
        // 4. 初始化Redis
        datasource.GetRedisManager().InitFromViper()
        
        // 5. 初始化链路追踪
        sky.New(&sky.Options{...})
        
        // 6. 初始化MQTT
        initMqtt(opts.MQTTOptions)
        
        // 7. 初始化NATS
        initNats(opts.NATSOptions)
        
        // 8. 启动HTTP服务
        cfg := config.CreateConfigFromOptions(opts)
        return Run(cfg)
    }
}
```

---

## 🔧 公共组件详解

### 1. NATS消息中间件

**文件位置**：`internal/pkg/message/nats_client.go`（415行）

#### 架构设计

```
┌─────────────────────────────────────────┐
│          NATS Client (单例模式)          │
├─────────────────────────────────────────┤
│  • InitNATS()          - 初始化连接      │
│  • GetNATSClient()     - 获取单例        │
│  • Publish()           - 发布消息        │
│  • PublishJSON()       - 发布JSON        │
│  • PublishJetStream()  - 持久化消息      │
│  • Close()             - 优雅关闭        │
└─────────────────────────────────────────┘
                    │
                    ▼
┌─────────────────────────────────────────┐
│     NATSConsumerRegistry (注册中心)      │
├─────────────────────────────────────────┤
│  • Register()          - 注册消费者      │
│  • Start()             - 启动所有消费者  │
│  • startCoreConsumer() - 普通模式        │
│  • startJetStreamConsumer() - 持久化模式 │
└─────────────────────────────────────────┘
```

#### 核心代码

```go
// 一体化初始化（推荐）
func InitAndRegisterNATSConsumer(
    registerFunc func(registry *NATSConsumerRegistry) error,
) (*NATSConsumerRegistry, error) {
    // 1. 从Viper读取配置并初始化NATS
    if err := initNATSFromViper(); err != nil {
        return nil, err
    }
    
    // 2. 获取NATS客户端
    natsClientIns, _ := GetNATSClient()
    
    // 3. 创建注册中心
    registry := NewNATSConsumerRegistry(natsClientIns)
    
    // 4. 执行注册函数
    if err := registerFunc(registry); err != nil {
        return nil, err
    }
    
    // 5. 启动所有消费者
    if err := registry.Start(context.Background()); err != nil {
        return nil, err
    }
    
    return registry, nil
}

// 消费者配置
type ConsumerConfig struct {
    Subject      string              // 主题
    QueueGroup   string              // 消费者组（负载均衡）
    Handler      nats.MsgHandler     // 消息处理函数
    UseJetStream bool                // 是否使用JetStream
    ManualAck    bool                // 是否手动确认
}

// 发布消息（支持多种类型）
func (c *NATSClient) PublishData(ctx, subject string, data interface{}) error {
    switch v := data.(type) {
    case string:
        bytes = []byte(v)
    case []byte:
        bytes = v
    default:
        bytes, _ = json.Marshal(v)  // 自动序列化
    }
    return c.conn.Publish(subject, bytes)
}
```

#### 使用示例

```go
// 1. 定义消费者注册函数
func RegisterConsumers(registry *message.NATSConsumerRegistry) error {
    registry.Register(message.ConsumerConfig{
        Subject:      "ALARM_TOPIC",
        QueueGroup:   "das-config-consumer",
        Handler:      handleAlarm,
        UseJetStream: false,         // 普通模式（不持久化）
        ManualAck:    false,         // 自动确认
    })
    return nil
}

// 2. 在app.go中初始化
func initNATS() error {
    _, err := message.InitAndRegisterNATSConsumer(RegisterConsumers)
    return err
}

// 3. 发布消息
message.Publish("ALARM_TOPIC", alarmData)
message.PublishJSON("ALARM_TOPIC", alarmStruct)
```

---

### 2. 多数据源管理

**架构设计**：

```
┌─────────────────────────────────────────┐
│        DataSourceManager (管理器)        │
├─────────────────────────────────────────┤
│  • InitFromViper()     - 从配置初始化    │
│  • GetDataSource(name) - 获取数据源      │
│  • CloseAll()          - 关闭所有连接    │
└─────────────────────────────────────────┘
        │           │              │
        ▼           ▼              ▼
   ┌────────┐  ┌────────┐   ┌────────────┐
   │ config │  │  acq   │   │  history   │
   │ (SQLite)│  │(SQLite)│   │ (季度分库) │
   └────────┘  └────────┘   └────────────┘
```

#### 季度分库策略

```yaml
history数据源:
  database: D:/data                      # DB存储目录
  database-prefix: data_server           # 文件名前缀
  db-past-years: 1                       # 加载过去1年
  db-future-years: 1                     # 预创建未来1年
  
# 生成的数据库文件：
# - data_server2025Q3.db
# - data_server2025Q4.db
# - data_server2026Q1.db  ← 当前季度
# - data_server2026Q2.db
# - data_server2026Q3.db
# - data_server2026Q4.db
# - data_server2027Q1.db
```

---

### 3. 混合数据库迁移

**架构设计**：

```
┌─────────────────────────────────────────┐
│          混合迁移模式                     │
├─────────────────────────────────────────┤
│                                         │
│  阶段1: AutoMigration (GORM)            │
│  • 读取Go模型定义                        │
│  • 对比数据库表结构                      │
│  • 自动创建/修改表                       │
│  • 不删除字段                            │
│                                         │
│  阶段2: SQL Migration                   │
│  • 读取嵌入的SQL文件                     │
│  • 按版本号排序                          │
│  • 检查schema_migrations表              │
│  • 在事务中执行SQL                       │
│  • 记录执行结果                          │
│                                         │
└─────────────────────────────────────────┘
```

#### 代码实现

```go
//go:embed migrations
var migrationFS embed.FS

func runMigration() error {
    // 阶段1: AutoMigration建表
    configDb, _ := database.GetRDSFactory()
    if err := configDb.AutoMigrate(); err != nil {
        return err
    }
    
    acqDb, _ := database_acq.GetRDSFactory()
    if err := acqDb.AutoMigrate(); err != nil {
        return err
    }
    
    // 阶段2: SQL Migration插入初始数据
    if err := datasource.RunMigrationsWithFS(migrationFS, "migrations"); err != nil {
        return err
    }
    
    return nil
}
```

#### SQL文件命名规范

```
migrations/
└── config/
    ├── V1__init_database.sql           # 初始版本
    ├── V1.0.2__yfk_basedata_init.sql   # 基础数据初始化
    └── V2__add_user_index.sql          # 添加索引

命名格式: V{版本号}__{描述}.sql
版本号支持: V1, V1.0, V1.0.2, V20240101
```

#### 迁移记录表

```sql
CREATE TABLE schema_migrations (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    version VARCHAR(50) NOT NULL UNIQUE,
    description VARCHAR(255),
    file_name VARCHAR(255) NOT NULL,
    executed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    success BOOLEAN DEFAULT FALSE,
    execution_time BIGINT,              -- 执行时间(毫秒)
    error TEXT
);
```

---

### 4. HTTP服务间调用

**架构设计**：

```yaml
client:
  debug: true
  authority:                            # 服务间鉴权
    app-id: 5fb1d52b4701d658cb2465fe
    app-secret: 02f545494f7f46b985a844ed5bf71ee0
    
  das-graph-server:                     # 图形服务
    http:
      base-path: ${DAS_GRAPH_SERVER:http://localhost:10800}
```

#### 调用示例

```go
// 调用拓扑分析服务
mode, err := dasclient.NewDasGraphHttpClient().
    TopoAnalysisService().
    GetRunMode(graphId)

// 调用配置服务更新图形ID
yfkclient.NewYfkHttpClient().
    GraphConfigService().
    UpdateGraphId(&das_config_api.UpdateGraphIdDTO{
        GraphId: strconv.Itoa(int(graphId)),
        Mrid:    req.Mrid,
        Type:    req.Type,
    })
```

#### HTTP客户端实现

```go
func newBaseClient() *baseClient {
    return &baseClient{
        addr: viper.GetString("client.das-config-server.http.base-path"),
        httpClient: &http.Client{
            Timeout: 30 * time.Second,
            Transport: &http.Transport{
                MaxIdleConns:        100, // 最大空闲连接数
                MaxIdleConnsPerHost: 10,  // 每个主机的最大空闲连接
                IdleConnTimeout:     90 * time.Second,
            },
        },
    }
}
```

---

## 📊 数据库架构

### 数据源清单

| 服务 | 数据源 | 类型 | 用途 | 迁移策略 | 特殊配置 |
|------|--------|------|------|----------|----------|
| **das-config-server** | config | SQLite | 配置数据、设备台账 | AutoMigration + SQL Migration | WAL模式 |
| **das-config-server** | acq | SQLite | 采集实时数据 | 无迁移 | - |
| **das-config-server** | history | SQLite（季度分库） | 历史分钟级数据 | AutoMigration | 按季度分库 |
| **das-graph-server** | graph | SQLite | 图形数据 | 无迁移 | - |
| **das-graph-server** | FalkorDB | 图数据库 | 拓扑关系存储 | 无 | 图模型 |
| **das-dispatch-server** | database | DM8 | 调度数据 | 无迁移 | 达梦数据库 |
| **das-fault-server** | fault | SQLite | 故障数据 | AutoMigration + SQL Migration | - |

### Redis数据库分配

| 服务 | DB0 | DB1 | DB4 | DB5 |
|------|-----|-----|-----|-----|
| **das-config-server** | 主缓存、配置版本 | - | 预留缓存 | 历史数据监听 |
| **das-graph-server** | 缓存 | - | - | - |
| **das-dispatch-server** | 缓存、模拟数据 | - | - | - |
| **das-fault-server** | 缓存 | 预留 | - | - |

### SQLite WAL模式配置

```go
// 自动启用WAL模式，提升并发性能
func initSQLite(db *gorm.DB) {
    db.Exec("PRAGMA journal_mode=WAL")
    db.Exec("PRAGMA wal_autocheckpoint=1000")      // 自动检查点
    db.Exec("PRAGMA journal_size_limit=67108864")  // 限制WAL文件64MB
}
```

---

## 🔐 配置管理

### 环境变量支持

```yaml
# 所有敏感配置都支持环境变量
datasource:
  host: ${DM_HOST:192.168.59.164}:${DM_PORT:5236}
  username: ${DM_USERNAME:SYSDBA}
  password: ${DM_PASSWORD:DM3tKExa#Iu3wAi0}

nats:
  url: nats://${NATS_HOST:192.168.59.164}:${NATS_PORT:4222}

redis:
  host: ${REDIS_HOST:192.168.59.164}
  password: ${REDIS_PASSWORD:RD5TKExE#Id2wXs1}

mqtt:
  url: tcp://${EMQX_HOST:192.168.59.164}:${EMQX_PORT:1883}
```

### 服务端口配置

| 服务 | 默认端口 | 配置项 | 环境 |
|------|----------|--------|------|
| das-config-server | 41123 | insecure.bind-port | 开发/生产 |
| das-graph-server | 10800 | insecure.bind-port | 开发/生产 |
| das-dispatch-server | 20001 | insecure.bind-port | 开发/生产 |
| das-fault-server | 21006 | insecure.bind-port | 开发/生产 |

### 服务间调用地址

| 调用方 | 被调方 | 地址配置 | 默认值 |
|--------|--------|----------|--------|
| das-config-server | das-graph-server | client.das-graph-server.http.base-path | http://localhost:10800 |
| das-graph-server | das-config-server | client.das-config-server.http.base-path | http://192.168.59.164:41123 |
| das-dispatch-server | das-graph-server | client.das-graph-server.http.base-path | http://192.168.59.161:10800 |
| das-dispatch-server | das-config-server | client.das-config-server.http.base-path | http://localhost:41123 |
| das-fault-server | das-graph-server | client.das-graph-server.http.base-path | http://192.168.59.249:10800 |
| das-fault-server | das-config-server | client.das-config-server.http.base-path | http://192.168.59.249:41123 |

---

## 📈 监控与运维

### 健康检查

```yaml
server:
  healthz: true               # 开启健康检查
  max-ping-count: 3           # 启动自检尝试次数
```

访问：`http://localhost:41123/healthz`

### 性能分析

```yaml
feature:
  enable-metrics: true        # 开启 /metrics
  profiling: true             # 开启 /debug/pprof/
```

### 链路追踪

```yaml
skywalking:
  enable-type: 0              # 0:关闭, 1:本地日志, 2:远程服务
  addr:                       # SkyWalking服务地址
```

### 日志配置

```yaml
log:
  name: das-go-config         # Logger名字
  development: true           # 开发模式
  level: debug                # 日志级别: debug, info, warn, error
  format: console             # 输出格式: console, json
  enable-color: false         # 颜色输出
  disable-caller: false       # 显示调用位置
  disable-stacktrace: false   # panic时打印堆栈
```

---

## 🚀 部署指南

### 构建服务

```bash
# 构建配置中心服务
cd cmd/das-config-server
go build -o das-config-server

# 构建图形服务
cd cmd/das-graph-server
go build -o das-graph-server

# 构建调度服务
cd cmd/das-dispatch-server
go build -o das-dispatch-server

# 构建故障服务（Linux ARM64）
cd cmd/das-fault-server
GOOS=linux GOARCH=arm64 go build -o das-fault-server
```

### 生成API文档

```bash
# 生成配置中心API文档
go generate ./cmd/das-config-server/main.go

# 生成图形服务API文档
go generate ./cmd/das-graph-server/main.go

# 生成调度服务API文档
go generate ./cmd/das-dispatch-server/main.go

# 生成故障服务API文档
go generate ./cmd/das-fault-server/main.go
```

### 启动服务

```bash
# 1. 准备配置文件
cp configs/das-config.yaml /etc/das-config.yaml

# 2. 启动服务
./das-config-server

# 3. 查看日志
tail -f log/das-config-server.log
```

### Docker部署

```dockerfile
FROM golang:1.24-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o das-config-server cmd/das-config-server/main.go

FROM alpine:latest
COPY --from=builder /app/das-config-server /usr/local/bin/
COPY configs/das-config.yaml /etc/das-config.yaml
CMD ["das-config-server"]
```

### Docker Compose部署

```yaml
version: '3.8'
services:
  das-config-server:
    build: .
    ports:
      - "41123:41123"
    volumes:
      - ./configs/das-config.yaml:/etc/das-config.yaml
      - ./data:/data
    environment:
      - DM_HOST=192.168.59.164
      - REDIS_HOST=192.168.59.164
      - NATS_HOST=192.168.59.164
    depends_on:
      - nats
      - redis
      
  das-graph-server:
    build: .
    ports:
      - "10800:10800"
    volumes:
      - ./configs/das-graph.yaml:/etc/das-graph.yaml
    environment:
      - FalkorDB_HOST=192.168.59.164
      
  nats:
    image: nats:latest
    ports:
      - "4222:4222"
      
  redis:
    image: redis:latest
    ports:
      - "6379:6379"
```

---

## 📝 开发规范

### 代码分层

```
controller/     → HTTP请求处理，参数校验
    ↓
service/        → 业务逻辑处理
    ↓
store/          → 数据访问（Repository模式）
    ↓
model/          → 数据模型定义
```

### 错误处理

```go
// 使用统一错误码
import "git.utapp.cn/das-go/internal/pkg/code"

// 业务错误
errors.WithCode(code.ErrBusinessCode, "设备不存在")

// 包装错误
errors.Wrap(err, "查询设备失败")

// 格式化错误
errors.Wrapf(err, "查询设备失败: id=%d", id)
```

### 日志规范

```go
// 信息日志
log.Infof("设备创建成功: id=%d, name=%s", id, name)

// 警告日志
log.Warnf("设备状态异常: id=%d", id)

// 错误日志
log.Errorf("设备查询失败: %v", err)

// 调试日志
log.Debugf("查询参数: %+v", req)
```

### Git预提交钩子

```bash
# 安装预提交钩子
./setup-pre-commit.sh     # Linux/Mac
setup-pre-commit.bat      # Windows

# 预提交检查内容
# - go fmt
# - go vet
# - go mod tidy
```

---

## 🔍 常见问题

### Q1: 如何添加新的数据源？

```yaml
# 1. 在配置文件中添加
datasource:
  - name: new_datasource
    database: F:/data/new.db
    database-type: sqlite
    auto-migrate: true

# 2. 代码中使用
db, err := datasource.GetDataSourceManager().GetDataSource("new_datasource")
```

### Q2: 如何处理数据库迁移冲突？

```bash
# 1. 查看已执行的迁移
sqlite3 config.db "SELECT * FROM schema_migrations ORDER BY executed_at DESC LIMIT 10;"

# 2. 删除错误的迁移记录
sqlite3 config.db "DELETE FROM schema_migrations WHERE version='V1.0.3';"

# 3. 重新启动服务
```

### Q3: NATS消费者收不到消息？

检查清单：
1. ✅ 主题名拼写正确
2. ✅ QueueGroup配置正确
3. ✅ NATS服务器可达
4. ✅ 消费者已启动（查看日志）
5. ✅ 不同服务使用不同的queue-group

### Q4: SQLite WAL文件过大？

```bash
# 手动清理WAL文件
sqlite3 config.db "PRAGMA wal_checkpoint(TRUNCATE);"

# 检查WAL模式
sqlite3 config.db "PRAGMA journal_mode;"

# 设置自动检查点
sqlite3 config.db "PRAGMA wal_autocheckpoint=1000;"
```

### Q5: 服务间调用失败？

检查清单：
1. ✅ 被调服务已启动
2. ✅ 地址配置正确（检查yaml配置）
3. ✅ 网络可达（ping测试）
4. ✅ 防火墙端口开放
5. ✅ 服务间鉴权配置正确（app-id, app-secret）

### Q6: 如何调试定时任务？

```yaml
# 1. 开启定时任务总开关
scheduled-tasks:
  enabled: true

# 2. 开启具体任务
  storage-task:
    enabled: true

# 3. 查看日志
tail -f log/das-config-server.log | grep "定时任务"
```

---

## 📚 参考资料

- [Gin框架文档](https://gin-gonic.com/zh-cn/docs/)
- [GORM文档](https://gorm.io/zh_CN/docs/)
- [NATS文档](https://docs.nats.io/)
- [SkyWalking文档](https://skywalking.apache.org/docs/)
- [FalkorDB文档](https://docs.falkordb.com/)
- [RocketMQ文档](https://rocketmq.apache.org/docs/)

---

## 📞 联系方式

- **项目仓库**: git.utapp.cn/das-go
- **基础包**: git.utapp.cn/dtpw-go/pkg-base.git

---

**文档版本**: v2.0  
**最后更新**: 2026-07-08  
**维护者**: DAS-GO Team  
**文档生成**: RepoWiki Generator Skill
