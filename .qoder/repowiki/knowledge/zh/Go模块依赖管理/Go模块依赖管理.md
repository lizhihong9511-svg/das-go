---
kind: dependency_management
name: Go模块依赖管理
category: dependency_management
scope:
    - '**'
source_files:
    - go.mod
    - go.sum
---

# Go模块依赖管理

该仓库使用Go Modules作为依赖管理系统，通过`go.mod`和`go.sum`文件来声明和锁定第三方库版本。

## 依赖管理工具

- **Go Modules**: 使用Go内置的模块系统进行依赖管理
- **go.mod**: 声明项目直接依赖和间接依赖
- **go.sum**: 记录依赖项的校验和，确保构建可重现性

## 核心依赖

项目包含多种功能库，包括：
- Web框架: `github.com/gin-gonic/gin`
- 数据库ORM: `gorm.io/gorm`, `github.com/glebarez/sqlite`
- 消息队列: `github.com/apache/rocketmq-client-go/v2`, `github.com/nats-io/nats.go`
- MQTT协议: `github.com/eclipse/paho.mqtt.golang`
- 监控追踪: `github.com/SkyAPM/go2sky`, `github.com/SkyAPM/go2sky-plugins/gin/v3`
- 配置管理: `github.com/spf13/viper`
- Excel处理: `github.com/xuri/excelize/v2`

## 版本控制策略

- 所有依赖都指定了具体版本号
- 使用语义化版本控制（SemVer）
- 包含大量间接依赖（标记为`// indirect`）

## 私有依赖处理

项目中存在一个依赖替换规则：
```go
replace git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base => git.utapp.cn/dtpw-go/pkg-base.git v0.0.0-20260629073155-14be8e4ff24f
```
这表明项目使用了私有仓库的包，并将其映射到另一个私有仓库地址。

## 管理规范

- 依赖按功能分组组织
- 直接依赖和间接依赖明确区分
- 定期更新依赖以获取安全修复和新功能
- 通过`go.sum`确保依赖完整性验证