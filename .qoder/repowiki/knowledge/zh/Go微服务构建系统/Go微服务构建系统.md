---
kind: build_system
name: Go微服务构建系统
category: build_system
scope:
    - '**'
source_files:
    - go.mod
    - cmd/das-config-server/main.go
    - cmd/das-dispatch-server/main.go
    - cmd/das-fault-server/main.go
    - cmd/das-graph-server/main.go
    - REPOWIKI.md
---

## Go微服务构建系统

该项目采用标准的Go模块化构建方式，包含4个独立的微服务（das-config-server、das-dispatch-server、das-fault-server、das-graph-server），每个服务都有独立的构建入口。

### 构建系统架构

**主要构建方式**：
- 使用标准Go命令进行编译构建
- 每个服务通过`cmd/{service}/main.go`作为构建入口
- 支持交叉编译（如Linux ARM64平台）
- 集成了Swagger文档生成

**构建入口**：
每个服务的main.go文件都包含相同的构建模式：
- 引入`buildinfo`包以记录构建信息
- 使用`go:generate swag init`生成API文档
- 特殊情况：`das-fault-server`还包含了ARM64交叉编译的生成指令

### 关键构建配置

**go.mod**：
- Go版本：1.24.0
- 工具链：go1.24.12
- 依赖管理：标准Go Modules
- 包含了丰富的第三方依赖（Gin、GORM、NATS、Redis等）

**构建命令示例**（来自REPOWIKI.md）：
```bash
# 标准构建
go build -o das-config-server cmd/das-config-server/main.go

# 交叉编译（Linux ARM64）
GOOS=linux GOARCH=arm64 go build -o das-fault-server cmd/das-fault-server/main.go
```

### 构建约定

**目录结构**：
- `cmd/` - 服务构建入口
- `build/` - 构建输出目录（预留）
- `api-doc/swagger/` - 自动生成的API文档

**构建信息**：
- 通过`_ "git.utapp.cn/das-go/internal/pkg/server/buildinfo"`引入构建信息记录
- 所有服务都统一使用此机制记录构建元数据

### 开发者构建规则

1. **标准构建**：使用`go build`命令构建各服务
2. **API文档生成**：使用`go generate`触发swag命令生成Swagger文档
3. **交叉编译**：对于特定平台（如ARM64），使用环境变量设置GOOS和GOARCH
4. **依赖管理**：使用Go Modules管理项目依赖
5. **构建信息**：确保每个服务都引入buildinfo包以记录版本信息