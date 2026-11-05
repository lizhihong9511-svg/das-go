# 目录
- [服务启动](#服务启动)
- [服务之间的调用使用http调用方式](#服务之间的调用使用http调用方式)
- [数据库初始化](#数据库初始化)
- [NATS消息中间件使用指南](#NATS消息中间件使用指南)


### 服务启动

从仓库根目录启动配置服务：

```powershell
go run ./cmd/das-config-server -c ./configs/das-config-server.yaml
```

GoLand 选择共享运行配置 **das-config-server (NATS)**，配置文件位于 `.run/das-config-server.run.xml`。手动创建配置时，Run kind 选择 Package，Package path 填 `git.utapp.cn/das-go/cmd/das-config-server`，Working directory 为项目根目录，Program arguments 为 `-c ./configs/das-config-server.yaml`。

各服务的标准入口位于 `cmd/<service>/`。根目录的 `main.go` 同时提供配置服务的兼容入口，因此旧的 `git.utapp.cn/das-go` 包启动配置和以下命令也会运行配置服务：

```powershell
go run . -c ./configs/das-config-server.yaml
```

原根目录的 `test_basic_alarm_producer.go` 是独立的 RocketMQ 测试消息生产者，现移至 `tools/rocketmq-consumer-check/main.go`；仅手动验证 RocketMQ 时运行 `go run ./tools/rocketmq-consumer-check`，该工具会连接 RocketMQ 并发送测试消息。

配置服务通过 `mq.type: nats` 使用 `nats` 配置段中的连接信息。上游生产者也需向 NATS 发布对应 subject，当前订阅为 `BASIC_ALARM`、`ZNYFK_DTCHG.YXCHG`、`ZNYFK_HISTORY.OPERATE`、`ZNYFK_ALARMMESSAGE_REV.ALARM`。正常启动日志会显示 `业务消费链: NATS (mq.type=nats)` 和 `NATS消费者注册并启动完成`。

默认日志写入 `stdout/stderr`，可直接在 Windows 或 Linux 启动。需要文件日志时设置 `DAS_LOG_OUTPUT_PATHS` 和 `DAS_LOG_ERROR_OUTPUT_PATHS`，并先创建日志目录；Windows 绝对文件路径使用 `winfile:///E:/path/to/log.log` 格式。不要在 Windows 本地配置中直接使用容器里的 `/app/logs/...` 路径。

#### NATS 告警模拟

在 NATS Desktop 中选择与服务 `nats.url` 相同的服务器，并将 `AlarmEvent` 消息发送到完整主题 `ZNYFK_ALARMMESSAGE_REV.ALARM`。

- `data.alarmSaveFlag: 1` 才写入 `t_history_alarm`；`0` 表示不保存。
- `data.publishFlag: 1` 控制前端推送，不会自动开启历史保存。
- `mridType: 6` 的计算点告警允许 `equipmentMrid` 为空；设备和 `subregionMrid` 均缺失时，通过 `stationMrid` 查询厂站并补全所属子区域，保留消息已有的子区域，不关联其他设备。
- 遥测 `alarmValue` 支持小数（如 `430.0`、`430.75`）；存量库的 `t_history_alarm.value` 若仍为 `INT`，需按[数值类型修复说明](docs/telemetry_alarm_value_fix.md)同步调整字段并更新全部同组消费者。
- `data.time` 使用毫秒时间戳，查询历史告警时应覆盖该时间，而不是发送测试消息的当前时间。
- NATS 的 `success: true` 回复表示消息处理器已接收并提交任务，数据库结果需要另行查询确认。

同一主题、同一队列组的多个服务实例会分摊消息，因此只观察本地日志不能判断消息是否已被其他实例消费。修复版本需要同步到同组各消费者；仅修改队列组会让不同组分别收到消息，连接同一业务库时可能产生重复记录。

`AlarmEvent` 的历史记录与 `BASIC_ALARM` 主题维护的基础告警记录属于不同处理链，模拟时应查询对应的表和接口。

### 服务之间的调用使用http调用方式
服务之间的调用使用http调用方式，统一使用json格式进行数据交换。API调用方式的逻辑写在:   
```text
|-- internal
  |-- pkg
    |-- httpclient
```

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

#### 定义配置文件的路径形式如： `client.${servername}.http.base-path`，当前已定义的服务名如下：
1.das-config-server    
2.das-graph-server  
3.das-dispatch-server  
4.yuntu-server  

定义环境变量：  
1.DAS_CONFIG_SERVER // 配置中心服务  
2.DAS_GRAPH_SERVER // 图形服务  
3.DAS_DISPATCH_SERVER // 调度服务  
4.YUNTU_SERVER // 云图服务  

#### 服务启动的配置文件路径: configs/${servername}.yaml

```yaml
# 发送请求客户端配置
# 部署到生产环境建议使用**服务名+内部端口**作为地址
client:
  debug: true
  # 配网图形服务
  das-graph-server:
    http:
      base-path: ${DAS_GRAPH_SERVER:http://192.168.59.160:10800}
```

#### 服务调用实例:
```go
    // 以调用拓扑分析服务为例
	mode, err := dasclient.NewDasGraphHttpClient().TopoAnalysisService().GetRunMode(graphId)
	if err != nil {
		return nil, err
	}
```

### 数据库初始化

项目采用**混合初始化模式**：**AutoMigration（建表）** + **SQL Migration（插入初始数据）**。

#### 混合模式说明

| 功能 | 方式 | 说明 |
|------|------|------|
| 建表/修改表结构 | AutoMigration | GORM 根据模型自动创建和修改表结构 |
| 插入初始数据 | SQL Migration | 通过版本化 SQL 文件插入字典数据、配置数据等 |

**优势**：
- ✅ 建表自动化，无需手动维护 DDL
- ✅ 初始数据可控，可通过 SQL 精确管理
- ✅ 开发效率高，生产安全


#### 配置方式

在 `configs/${servername}.yaml` 中配置：  
```yaml
datasource:
  - name: config
    database: F:/data/config.db # 系统所用的数据库名
    database-type: sqlite  # 数据库类型，支持 database, , mssql, dm8, 默认为 database
    host: ${DM_HOST:192.168.59.161}:${DM_PORT:5236} # MySQL 机器 ip 和端口，默认 127.0.0.1:3306
    username: ${DM_USERNAME:SYSDBA} # MySQL 用户名(建议授权最小权限集)
    password: ${DM_PASSWORD:DM3tKExa#Iu3wAi0} # MySQL 用户密码
    max-idle-connections: 100 # MySQL 最大空闲连接数，默认 100
    max-open-connections: 100 # MySQL 最大打开的连接数，默认 100
    max-connection-life-time: 10s # 空闲连接最大存活时间，默认 10s
    log-level: 2 # GORM log level, 1: silent, 2:error, 3:warn, 4:info
    auto-migrate: true      # 是否启用 AutoMigration 建表
    sql-migrate: true       # 是否启用 SQL Migration 插入初始数据
```

**配置项说明**：
- `auto-migrate`: 控制是否执行 GORM AutoMigration，根据 Go 模型自动创建和修改表结构
  - `true`: 启用，服务启动时自动建表/改表
  - `false`: 禁用，不执行任何表结构变更
  
- `sql-migrate`: 控制是否执行 SQL Migration，读取嵌入的 SQL 文件插入初始数据
  - `true`: 启用，服务启动时执行 SQL 文件
  - `false`: 禁用，不执行任何 SQL 插入操作

**配置组合**：

| auto-migrate | sql-migrate | 说明 |
|--------------|-------------|------|
| true | true | 混合模式（推荐）：自动建表 + 插入初始数据 |
| true | false | 仅建表：只创建表结构，不插入数据 |
| false | true | 仅插入数据：依赖已有表结构，只执行 SQL |
| false | false | 完全禁用：不执行任何迁移操作 |

```  
#### 代码实现

使用版本化SQL文件管理初始数据，类似Flyway。

**代码实现**：

```go
//go:embed migrations
var migrationFS embed.FS

func runMigration() error {
  // 数据库表迁移
  configDb, _ := database.GetRDSFactory()
  if err := configDb.AutoMigrate(); err != nil {
  return err
  }
  // TODO acq表的迁移
  // 执行sql迁移
  if err := datasource.RunMigrationsWithFS(migrationFS, "migrations"); err != nil {
  return err
  }
  return nil
}

```  
#### 关键说明

1. **执行顺序**：先 AutoMigration 建表，后 SQL Migration 插入数据
2. **Embed 要求**：
  - `//go:embed` 将 SQL 文件内嵌到可执行程序中
  - 不支持绝对路径，仅支持相对路径（当前文件的子目录）
  - 嵌入的目录不能为空，必须至少包含一个文件

```text
F:\das-go/
├── internal/
│   ├── das-config-server/
│   │   ├── migrations/
│   │   │   ├── config/
│   │   │   │   └── V1.0.2__yfk_basedata_init.sql
│   │   ├── app.go


```  
**SQL文件命名规范**：
- 格式：`V{版本号}__{描述}.sql`
- 版本号支持：`V1`、`V1.0`、`V1.0.2` 等
- 描述使用下划线分隔
- 示例：
  - `V1__init_database.sql`
  - `V1.0.2__yfk_basedata_init.sql`
  - `V2__add_user_index.sql`

#### 执行流程

1. **AutoMigration 阶段**：
  - 读取 Go 模型定义
  - 对比数据库表结构
  - 自动创建/修改表（不删除字段）

2. **SQL Migration 阶段**：
  - 读取嵌入的 SQL 文件
  - 按版本号排序
  - 检查 `schema_migrations` 表，跳过已执行的版本
  - 在事务中执行 SQL 插入语句
  - 记录执行结果到 `schema_migrations` 表

#### 迁移记录表

系统会自动创建 `schema_migrations` 表记录迁移历史：

```sql
CREATE TABLE schema_migrations (
    id BIGINT AUTO_INCREMENT PRIMARY KEY,
    version VARCHAR(50) NOT NULL UNIQUE,
    description VARCHAR(255),
    file_name VARCHAR(255) NOT NULL,
    executed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    success BOOLEAN DEFAULT FALSE,
    execution_time BIGINT COMMENT '执行时间(毫秒)',
    error TEXT
);
```

#### 注意事项

1. **SQL 幂等性**：使用 `INSERT IGNORE` 或 `NOT EXISTS` 避免重复插入
2. **依赖关系**：SQL 文件依赖 AutoMigration 先完成建表
3. **空目录问题**：`migrations` 目录不能为空，必须至少包含一个 SQL 文件，否则编译失败
4. **版本管理**：SQL 版本号建议与 AutoMigration 的模型变更保持同步
5. **多数据源**：每个数据源的 SQL 文件放在对应子目录下（`migrations/{datasource-name}/`）

#### 最佳实践

1. **SQL 文件内容**：
  - ✅ 只包含 INSERT 语句（插入字典数据、配置数据等）
  - ❌ 不包含 CREATE TABLE（由 AutoMigration 处理）
  - ❌ 不包含 ALTER TABLE（由模型变更触发）

2. **数据初始化策略**：
  - 字典表数据：必须通过 SQL 插入
  - 配置参数：必须通过 SQL 插入
  - 测试数据：开发环境可用 SQL 插入

3. **幂等性保证**：

```sql
-- 方式1：使用 INSERT IGNORE（MySQL/达梦）
INSERT IGNORE INTO t_base_config (id, config_key, config_value) VALUES 
    (1, 'max_alarm_count', '10000');

-- 方式2：使用 NOT EXISTS
INSERT INTO t_base_config (id, config_key, config_value)
SELECT 1, 'max_alarm_count', '10000'
WHERE NOT EXISTS (
    SELECT 1 FROM t_base_config WHERE config_key = 'max_alarm_count'
);

-- 方式3：使用 ON DUPLICATE KEY UPDATE
INSERT INTO t_base_config (id, config_key, config_value) VALUES
    (1, 'max_alarm_count', '10000')
ON DUPLICATE KEY UPDATE config_value = '10000';
```

4. **事务安全**：
   - 每个 SQL 文件在独立事务中执行
   - 任何语句失败都会回滚整个文件
   - 已成功执行的文件不会重复执行

5. **版本规划建议**：
   - 使用语义化版本：`V1.0.0`、`V1.0.1`、`V1.1.0`
   - 或使用日期版本：`V20240101`、`V20240115`
   - 版本号必须严格递增，不能回退

### NATS消息中间件使用指南
项目使用 NATS 作为消息中间件，替代原有的 RocketMQ，提供轻量级、高性能的消息传递能力。

#### 1. 配置文件

在 `configs/${servername}.yaml` 中配置 NATS 连接信息：
```yaml
nats:
  url: nats://192.168.59.164:4222
  username: ""
  password: ""
  server-name: das-config-server
  queue-group: das-config-consumer
```

**配置项说明**：

| 配置项           | 类型     | 必填 | 说明        | 示例                           |
|---------------|--------|----|-----------|------------------------------|
| `url`         | string | ✅  | NATS服务器地址 | `nats://192.168.59.164:4222` |
| `username`    | string | ❌  | 认证用户名     | `admin`                      |
| `password`    | string | ❌  | 认证密码      | `password123`                |
| `server-name` | string | ✅  | 客户端服务名称   | `das-config-server`          |
| `queue-group` | string | ✅  | 默认消费者组    | `das-config-consumer`        |


#### 2. 服务启动初始化

在 `app.go` 中初始化 NATS 客户端和消费者：
```go
// internal/das-config-server/app.go
func initNATS() error {
    _, err := message.InitAndRegisterNATSConsumer(natsconsumer.RegisterConsumers)
    if err != nil {
    return fmt.Errorf("初始化NATS消费者失败: %w", err)
    }
    return nil
}

```
#### 3. 注册消费者

在 `natsconsumer/natsconsumer.go` 中注册所有消费者：
```go
// internal/das-config-server/natsconsumer/natsconsumer.go
func RegisterConsumers() error {
const (
	TopicA = "TopicA"
	TopicB = "TopicB"
)
const ConsumerGroup = "das-config-consumer"

func RegisterConsumers(registry *message.NATSConsumerRegistry) error {
	if err := registry.Register(message.ConsumerConfig{
		Subject:      TopicA,
		QueueGroup:   ConsumerGroup,
		Handler:      handleBasicAlarm,
		UseJetStream: false,
		ManualAck:    false,
	}); err != nil {
		return fmt.Errorf("注册基础告警消费者失败: %w", err)
	}

	if err := registry.Register(message.ConsumerConfig{
		Subject:      TopicB,
		QueueGroup:   ConsumerGroup,
		Handler:      handleFrequentAlarm,
		UseJetStream: false,
		ManualAck:    false,
	}); err != nil {
		return fmt.Errorf("注册频繁告警消费者失败: %w", err)
	}
	return nil
    }
}
```  
**ConsumerConfig 配置项**：

| 字段             | 类型                  | 说明               | 推荐值              |
|----------------|---------------------|------------------|------------------|
| `Subject`      | string              | 订阅的主题            | 业务相关主题名          |
| `QueueGroup`   | string              | 消费者组（负载均衡）       | `{服务名}-consumer` |
| `Handler`      | func(msg *nats.Msg) | 消息处理函数           | 业务处理逻辑           |
| `UseJetStream` | bool                | 是否使用JetStream持久化 | 非关键消息: false     |
| `ManualAck`    | bool                | 是否手动确认消息         | 普通模式: false      |

**重要提示**：
- ✅ **普通模式**（`UseJetStream: false`）：消息处理函数返回后自动确认，**不要**调用 `msg.Ack()`
- ✅ **JetStream 模式**（`UseJetStream: true, ManualAck: true`）：需要手动调用 `msg.Ack()` 或 `msg.Nak()`

#### 4. 发布消息

在业务代码中发布消息：

| 方法                             | 参数类型        | 自动序列化 | 使用场景     |
|--------------------------------|-------------|-------|----------|
| `Publish(subject, data)`       | interface{} | ✅ 是   | 通用场景（推荐） |
| `PublishJSON(subject, data)`   | interface{} | ✅ 是   | 明确要 JSON |
| `PublishString(subject, data)` | string      | ❌ 否   | 纯文本消息    |
| `PublishBytes(subject, data)`  | []byte      | ❌ 否   | 二进制数据    |

#### 5. Subject 命名规范

当前使用的主题：

| 主题名      | 说明       | 消费者                 |
|----------|----------|---------------------|
| `TopicA` | 基础告警（示例） | handleBasicAlarm    |
| `TopicB` | 频繁告警（示例） | handleFrequentAlarm |

**推荐的命名规范**（未来迁移）：

| 模式   | 示例                | 说明          |
|------|-------------------|-------------|
| 简单命名 | `BASIC_ALARM`     | 兼容 RocketMQ |
| 分层命名 | `DAS.ALARM.BASIC` | 支持通配符       |

#### 6. 最佳实践

**✅ 推荐做法**：

1. **幂等性**：消费者应能处理重复消息
2. **错误处理**：记录失败日志，便于排查
3. **模式选择**：
    - 普通模式：高频、可丢失的消息（日志、监控）
    - JetStream 模式：关键业务数据（告警、订单）
4. **主题设计**：按业务模块划分，避免过于臃肿

**❌ 避免的做法**：

1. ❌ 普通模式下调用 `msg.Ack()`（会报错）
2. ❌ 在 Handler 中执行耗时操作（阻塞其他消息）
3. ❌ 忽略错误日志（导致消息丢失难排查）
4. ❌ 使用过长的主题名（影响性能）
