---
kind: configuration_system
name: 基于Viper的多服务配置管理系统
category: configuration_system
scope:
    - '**'
source_files:
    - configs/das-config.yaml
    - internal/das-config-server/options/options.go
    - internal/pkg/options/mysql_options.go
    - internal/pkg/options/redis_options.go
    - internal/pkg/datasource/datasource.go
    - internal/pkg/datasource/redis_manager.go
    - internal/das-config-server/app.go
---

# 基于Viper的多服务配置管理系统

## 系统概述
该系统采用Viper作为核心配置管理框架，支持多种配置格式（YAML为主），实现了统一的配置加载、解析和管理机制。配置系统支持环境变量注入、多数据源配置、中间件配置等功能。

## 核心架构

### 1. 配置文件结构
- **位置**: `configs/` 目录下存放各服务的配置文件
- **格式**: YAML格式，支持环境变量注入（`${VAR:default}`语法）
- **命名规范**: `服务名.yaml`，如 `das-config.yaml`, `das-dispatch-server.yaml`

### 2. 配置加载流程
- 使用 `app.NewApp()` 创建应用时，通过 `WithOptions()` 注册配置选项
- 应用启动时自动从Viper加载配置到结构体
- 配置文件名与服务basename保持一致

### 3. 配置选项结构
每个服务定义自己的 `Options` 结构体，通常包含以下组件：
- `GenericServerRunOptions`: 通用服务器运行选项
- `InsecureServing`: HTTP服务配置
- `DatabaseOptions`: 数据库配置
- `Log`: 日志配置
- `FeatureOptions`: 功能特性配置
- `MQTT/RocketMQ/NATS`: 消息队列配置
- `Redis`: Redis配置

## 主要配置类别

### 1. 服务器配置
```yaml
server:
  name: "das-go-config"
  mode: debug
  healthz: true
  middlewares: recovery,logger,secure,nocache,cors
```

### 2. 数据库配置
支持多数据源配置，包括SQLite、MySQL、达梦等：
```yaml
datasource:
  - name: config
    database: F:/data/config2.db
    database-type: sqlite
    host: ${DM_HOST:192.168.59.164}:${DM_PORT:5236}
    username: ${DM_USERNAME:SYSDBA}
    password: ${DM_PASSWORD:...}
    max-idle-connections: 100
    max-open-connections: 100
```

### 3. 消息队列配置
支持NATS、RocketMQ、MQTT等多种消息中间件：
```yaml
nats:
  url: nats://192.168.59.164:4222
  server-name: das-config-server
  queue-group: das-config-consumer
```

### 4. Redis配置
支持多实例配置：
```yaml
redis:
  - name: DB0
    enable: true
    host: ${REDIS_HOST:192.168.59.164}
    port: ${REDIS_PORT:6379}
    database: 0
```

### 5. 定时任务配置
```yaml
scheduled-tasks:
  enabled: false
  clear-data-job:
    enabled: true
    cron: "0 0/15 * * * *"
```

## 配置管理功能

### 1. 数据源管理器
- `DataSourceManager`: 管理多个数据库实例
- 支持普通数据源和季度DB（按时间分片的SQLite数据库）
- 通过 `InitFromViper()` 方法从配置初始化

### 2. Redis管理器
- `RedisManager`: 管理多个Redis实例
- 支持按名称获取特定实例
- 通过 `InitFromViper()` 方法从配置初始化

### 3. 环境变量支持
- 使用 `${VAR:default}` 语法支持环境变量注入
- 配置优先级：环境变量 > 配置文件 > 默认值

## 开发规范

### 1. 配置定义
- 在 `options/` 目录下定义服务特定的配置结构
- 使用 `mapstructure` 标签映射YAML字段
- 提供 `NewOptions()` 函数创建默认配置

### 2. 配置使用
- 在服务中通过 `viper.GetXXX()` 或注入的配置结构访问配置
- 避免硬编码配置值
- 敏感信息（如密码）使用环境变量注入

### 3. 配置验证
- 在 `Validate()` 方法中实现配置校验逻辑
- 确保必需配置项存在且符合要求

### 4. 配置更新
- 配置变更需同步更新YAML模板文件
- 修改配置结构时注意向后兼容性

## 特殊功能

### 1. 季度DB管理
针对历史数据存储，支持按季度分片的SQLite数据库管理，可自动创建未来年度的数据库文件。

### 2. 多环境支持
通过环境变量和配置文件组合，支持开发、测试、生产等多环境部署。