# DAS-GO 项目编码规范与工程标准

> **文档级别**：项目根规范（适用于 `f:\das-go` 所有服务）
> **对标基准**：Effective Go、Uber Go Style Guide、12-Factor、OpenTelemetry、Cloud Native Go
> **参考模板**：`internal/das-graph-server`（分层 / DI / 错误码体系最完善）
> **维护原则**：规范随主流演进，重大变更通过 ADR（架构决策记录）讨论后修订

---

## 一、目录结构规范

### 1.1 顶层布局

```
cmd/<service>/main.go                  # 仅做启动入口
internal/
 das-<service>-server/
    app.go                            # 装配入口
    server.go                         # http server 生命周期
    router.go                         # 路由
    options/                          # 命令行参数 + 校验
    config/                           # 配置结构 + 默认值
    api/                              # 请求/响应 DTO（仅数据结构）
    model/                            # 领域模型 + 代码生成
    controller/                       # gin handler（薄）
    service/                          # 业务逻辑（interface + factory）
    store/                            # 仓储层（GORM / FalkorDB / cache）
    mqhandler/                        # 消息消费
    enums/                            # 枚举
internal/pkg/                         # 跨服务共享：errors/code/httpclient/...
api-doc/swagger/                      # swag 生成
configs/                              # yaml 配置
docs/adr/                             # 架构决策记录
docs/CODE_STYLE.md                    # 本文件
```

### 1.2 命名约定

| 对象 | 约定 | 示例 |
|------|------|------|
| 包名 | 单数、简短、小写，不用下划线 | `service`、`store`、`topograph` |
| 接口 | 行为命名（`TopoGraphService`）或 `-er` 后缀（`Reader`） | `TopoGraphService`、`StoreFactory` |
| 结构体 | 名词大写驼峰 | `Service`、`TopoGraph` |
| 函数/方法 | 动词或动宾短语 | `GetById`、`ListTopoGraph` |
| 常量 | 大写驼峰，错误码数字前缀按模块 | `ErrTopoNotFound = 100001` |
| 文件 | 小写 + 下划线 | `topo_graph.go`、`fault_recovery.go` |
| 测试文件 | `<source>_test.go` | `topo_graph_test.go` |

### 1.3 分层依赖规则（禁止跨层调用）

```
controller → service → store → database/cache
     ↓          ↓         ↓
    DTO      领域模型   持久化模型
```

- **禁止**：controller 直连 store / 直查 DB；service 之间互相调用必须通过 interface
- **允许**：同层之间通过 interface 协作

---

## 二、依赖注入规范

### 2.1 模式

采用**手写容器 + 工厂方法**模式（参考 `das-graph-server/service/service.go`）：

```go
type Service struct {
    store    store.Factory
    mqClient *rocketmqclient.Client
    graphdb  *falkordb.FalkorDB
    redisIns *redis.Redis
    graphCfg *config.GraphConfig
}

func NewService() *Service {
    storeIns, _ := database.GetRDSFactory()
    mq, _ := rocketmqclient.GetClientIns(nil)
    return &Service{
        store:    storeIns,
        mqClient: mq,
        graphdb:  graphdatabase.GetGraphDB(),
        redisIns: redisIns,
        graphCfg: config.NewGraphConfig(),
    }
}

func (s *Service) TopoGraphService() TopoGraphService {
    return newTopoGraphService(s)
}
```

### 2.2 强制要求

- ✅ 所有依赖通过构造函数注入，**禁止**在 service 内 `global := GetXxx()`
- ✅ 子 service 通过 `newXxxService(parent *Service)` 工厂方法挂在容器下
- ✅ 所有外部客户端（HTTP / MQ / Redis / DB）必须**有 interface 定义 + 至少一个实现**
- ❌ 禁止在 service 里 `import` 具体实现包，**只依赖 interface**

---

## 三、配置管理规范

### 3.1 12-Factor 合规

- ✅ 配置与代码分离：所有可调参数走 `configs/<service>.yaml`
- ✅ 敏感信息（密码 / token / DSN）**必须**通过环境变量注入，**禁止**硬编码在 yaml
- ✅ viper 启用 `AutomaticEnv()` + `SetEnvKeyReplacer(strings.NewReplacer(".", "_"))`
- ✅ 配置结构集中在 `options/options.go`，**不散落各处**

### 3.2 业务配置中心化（参考 `GraphConfig` 模式）

对于模块内的"魔法常量"，必须抽出独立配置结构体：

```go
// 注释必须包含：原值来源 + 默认值 + 注入式预留
type TopoProcessConfig struct {
    PowerSourcePrefix     string        // 原值："PD_30000000_"
    CacheTTL             time.Duration // 原值：1 * time.Minute
    MaxConcurrentImport  int           // 原值：10
}

func NewTopoProcessConfig() *TopoProcessConfig {
    return &TopoProcessConfig{
        PowerSourcePrefix:    "PD_30000000_",
        CacheTTL:             1 * time.Minute,
        MaxConcurrentImport:  10,
    }
}
```

### 3.3 配置校验

- ✅ 在 `options/validation.go` 中实现 `Validate() error`，启动时强制校验
- ✅ 必填项缺失、范围越界、格式错误必须**启动失败**，而不是运行时 panic

---

## 四、错误处理规范

### 4.1 三类错误

| 类别 | 何时用 | 工具 |
|------|--------|------|
| **业务错误** | 可预期的失败（参数错、状态冲突、资源不存在） | `errors.WithCode(code.Xxx, "msg")` |
| **底层包装** | 包装第三方/DB 错误 | `fmt.Errorf("op: %w", err)` |
| **panic** | 仅用于"不可能发生"的初始化错误 | `panic("invariant violated: ...")` |

### 4.2 强制约束

```go
// ✅ 业务错误返回 errors.WithCode
func (s *topoGraphService) GetById(ctx context.Context, id int64) (*api.TopoGraphVO, error) {
    g, err := s.repo.GetById(ctx, id)
    if errors.Is(err, gorm.ErrRecordNotFound) {
        return nil, errors.WithCode(code.ErrTopoNotFound, "topo %d not found", id)
    }
    if err != nil {
        return nil, fmt.Errorf("query topo %d: %w", id, err)
    }
    return g, nil
}

// ❌ 禁止：裸返回 err
return db.Query(...)  // 没有 code、没有上下文
```

### 4.3 错误码规范

- 5 位数字，模块前缀按服务划分
- 文档自动生成到 `docs/error_code_generated.md`
- HTTP status code 由统一中间件映射，controller **不**手动设 status

| 模块前缀 | 服务 |
|---------|------|
| 10xxxx | das-graph-server |
| 11xxxx | das-config-server |
| 12xxxx | das-fault-server |
| 13xxxx | das-dispatch-server |

---

## 五、日志规范

### 5.1 结构化日志

使用 `pkg-base/log`（字段式 zap/zerolog 风格）：

```go
log.Infow("topo graph updated",
    "graph_id", id,
    "request_id", ctxutil.RequestID(ctx),  // 必须从 ctx 取
    "duration_ms", time.Since(start).Milliseconds(),
)
```

### 5.2 强制约束

- ✅ **必须**：ctx 携带 `request_id`，日志中输出
- ✅ **必须**：每条日志有业务上下文（id、name、action）
- ❌ **禁止**：`log.Info(fmt.Sprintf("...%v", obj))`（拼字符串）
- ❌ **禁止**：打印 password / token / 身份证号等敏感字段
- ❌ **禁止**：Info 级别打印完整错误堆栈（用 Error + 短 msg）
- ✅ **错误日志**：`log.Errorw("op failed", "err", err.Error(), "stack", debug.Stack())`

### 5.3 级别使用

| 级别 | 使用场景 |
|------|---------|
| Debug | 调试细节（生产关闭） |
| Info | 关键业务事件（启动、关停、核心操作完成） |
| Warn | 可恢复异常、重试、降级 |
| Error | 需要人工介入的错误 |

---

## 六、context 传递规范

### 6.1 强制要求（CI lint 门禁）

- ✅ **所有** HTTP/RPC/DB/Cache 调用必须接受 `ctx context.Context` 作为**第一参数**
- ✅ HTTP handler：`c.Request.Context()`
- ✅ Service → Store → Client：ctx 一路透传到底，**禁止**用 `context.Background()` 中途替换
- ❌ **禁止**：`context.Background()` 出现在业务路径（仅 `main`/`init` 启动期可用 `context.TODO()`）

### 6.2 超时控制

```go
// 按业务分级
ctx, cancel := context.WithTimeout(parentCtx, 3*time.Second)
defer cancel()
result, err := s.client.Call(ctx, ...)
```

| 场景 | 推荐超时 |
|------|---------|
| 内存缓存查询 | 100ms |
| DB 简单查询 | 1s |
| DB 复杂查询/事务 | 3s |
| HTTP 下游调用 | 5s |
| 图数据库 cypher | 10s |
| 批量导入 | 60s+ |

### 6.3 值传递

仅在 ctx 传递"请求级"元数据：

```go
ctx = context.WithValue(ctx, ctxutil.RequestIDKey, rid)
ctx = context.WithValue(ctx, ctxutil.UserIDKey, uid)
```

禁止在 ctx 传递"业务参数"（业务参数走方法参数）。

---

## 七、HTTP 服务规范

### 7.1 路由

- ✅ 路由集中在 `router.go`，**禁止**在 controller 内部注册路由
- ✅ URL 路径版本化：`/api/v1/<resource>`（破坏性变更必须 `/v2/`）
- ✅ RESTful：`POST /api/v1/topo-graphs`（动词 → 名词复数）

### 7.2 统一返回结构

```go
type Response struct {
    Code      int         `json:"code"`
    Message   string      `json:"message"`
    Data      interface{} `json:"data,omitempty"`
    RequestID string      `json:"request_id"`
}
```

### 7.3 中间件链（顺序固定）

```
recovery → requestid → cors → logger → trace → authn → authz → handler
```

- ✅ **`recovery` 必须放最前端**：统一捕获 panic，避免进程崩溃
- ✅ **`requestid` 必须紧跟 recovery**：保证 panic 日志带 request_id
- ❌ **禁止**：在 controller 内手写 `defer recover`

### 7.4 HTTP server 超时（**线上安全底线**）

```go
srv := &http.Server{
    Addr:         cfg.Addr,
    Handler:      router,
    ReadTimeout:  10 * time.Second,
    WriteTimeout: 30 * time.Second,
    IdleTimeout:  60 * time.Second,
}
```

### 7.5 健康检查

- `/livez`：进程存活（仅返回 200）
- `/readyz`：依赖就绪（DB / Redis / 图库 ping 通过）
- `/metrics`：Prometheus 抓取端点

---

## 八、优雅关停（Graceful Shutdown）

### 8.1 强制流程

```go
ctx, stop := signal.NotifyContext(context.Background(),
    syscall.SIGINT, syscall.SIGTERM)
defer stop()

// 业务阻塞
<-ctx.Done()

// 带超时的关停
shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
defer cancel()

// 顺序：Drain HTTP → Close MQ Consumers → Close DB → Close Cache
srv.Shutdown(shutdownCtx)
mqClient.StopConsumers()
db.Close()
redis.Close()
```

### 8.2 强制要求

- ✅ 必须监听 SIGINT + SIGTERM
- ✅ 必须有 30s 超时，**禁止**无限等待
- ✅ 关停顺序：HTTP → MQ → DB → Cache（先停流量，后关依赖）

---

## 九、链路追踪与可观测性

### 9.1 SkyWalking / OpenTelemetry

- ✅ 接入 SkyWalking（已有），所有 HTTP/MQ 出入口有 span
- ✅ trace_id 通过 ctx 传递，日志中必须输出

### 9.2 Metrics（必须）

每个服务暴露 Prometheus metrics：

| 指标 | 类型 | 标签 |
|------|------|------|
| `http_requests_total` | Counter | method, path, status |
| `http_request_duration_seconds` | Histogram | method, path |
| `db_query_duration_seconds` | Histogram | op, table |
| `mq_consume_total` | Counter | topic, result |
| `service_up` | Gauge | - |

### 9.3 必备端点

- `/livez`、`/readyz`、`/metrics`、`/debug/pprof/`

---

## 十、测试规范

### 10.1 覆盖率门槛

| 层 | 门槛 |
|-----|------|
| service | ≥ 80% |
| controller | ≥ 50% |
| store | ≥ 60% |

### 10.2 单测规范

- ✅ **必须**用 table-driven 风格
- ✅ **必须**用 `testify/assert` 或 `testify/require`
- ✅ Mock 用 `gomock` 或 `testify/mock`，**禁止**手写全局状态 stub
- ❌ **禁止**：sleep / time.Sleep 等待异步操作（用 channel 或回调）

### 10.3 集成测试

- 放 `test/integration/`，用 docker-compose 启动真实 DB / Redis / 图库
- CI 跑集成测试必须有独立 stage

### 10.4 e2e

- 放 `test/e2e/`，HTTP 测试用 `httptest`
- 仅跑核心 happy path，不追求覆盖率

---

## 十一、API 文档规范

### 11.1 Swagger

- ✅ 所有 controller 方法必须有 swag 注解
- ✅ DTO 写在 `api/` 目录，**禁止**在 controller 内定义 struct
- ✅ 错误码必须通过 `@Failure` 注解列出

### 11.2 godoc

- ✅ 所有 exported 标识符必须有 godoc 注释
- ✅ package 注释写在 `doc.go`

---

## 十二、安全规范

### 12.1 依赖安全

- ✅ CI 必跑 `govulncheck ./...`
- ✅ 新增依赖必须经过 review

### 12.2 SQL 注入防护

- ✅ 强制参数化查询（`db.Where("id = ?", id)`）
- ❌ **禁止**字符串拼接 SQL
- ✅ CI 启用 `go-vet-sql-injection` 类 lint

### 12.3 敏感信息

- ✅ 密码 / token 走环境变量或 k8s Secret
- ❌ **禁止**提交到 git
- ✅ 日志脱敏中间件

---

## 十三、Git 提交规范（Conventional Commits）

```
<type>(<scope>): <subject>

type    : feat | fix | refactor | docs | test | chore | perf | build | ci
scope   : 服务名或模块名（如 topo、mqtt、auth）
subject : 简明扼要，不超过 50 字符，不加句号
body    : 可选，说明动机 + 关键改动点
footer  : 可选，关联 issue（如 Closes #123）
```

**示例**：

```
feat(graph-server): 新增拓扑图批量删除接口

支持一次删除最多 100 个拓扑，事务保证一致性

Closes #123
```

```
fix(fault-server): 修复故障区域着色闪烁问题 (P1-3)
```

```
refactor(graph-server): 抽取 GraphConfig 配置中心化
```

### 13.1 分支策略

- `main`：稳定分支，受保护
- `feat/<scope>-<desc>`：功能分支
- `fix/<scope>-<desc>`：修复分支
- 合并走 PR，**禁止**直推 main

---

## 十四、Code Review 必查项（PR 模板）

提交 PR 时必须勾选：

- [ ] 是否新增/修改了导出符号？是否补 godoc？
- [ ] 是否新增 HTTP 接口？是否带版本号、swagger 注解？
- [ ] 是否修改了 ctx 链路？是否全链路贯通？
- [ ] 是否新增外部依赖？是否经过漏洞扫描？
- [ ] 单测是否覆盖？覆盖率是否达标？
- [ ] 是否修改了 yaml 配置？敏感字段是否走 env？
- [ ] 是否有 panic / 死循环 / goroutine 泄漏风险？
- [ ] 错误是否走 `errors.WithCode` + HTTP status 映射？
- [ ] 是否更新了相关文档（README / ADR）？

---

## 十五、ADR（架构决策记录）

重大架构变更必须写 ADR，放 `docs/adr/NNNN-<title>.md`：

```markdown
# NNNN. 决策标题

## 状态
2026-09-17 提议 / 已接受 / 已废弃

## 背景
为什么要做这个决策？有什么问题？

## 方案对比
方案 A：...
方案 B：...

## 决策
选择哪个方案？为什么？

## 后果
带来什么好处？什么代价？
```

---

## 附录 A：合规自检清单（每个 PR 必跑）

### A.1 本地手动检查

```bash
# 1. 格式化与 lint
gofmt -l .
goimports -l -local "git.utapp.cn/das-go" .
golangci-lint run

# 2. 静态检查
go vet ./...
go build ./...

# 3. 单测与覆盖率
go test -race -coverprofile=cover.out ./...
go tool cover -func=cover.out | grep total

# 4. 安全扫描
govulncheck ./...

# 5. ctx 传播检查
# (golangci-lint 已包含 contextcheck 规则)
```

### A.2 一键安装（pre-commit）

```bash
# Linux / macOS
bash setup-pre-commit.sh

# Windows
setup-pre-commit.bat
```

脚本会：
1. 安装 `golangci-lint v2.13.2`
2. 安装 `goimports`
3. 注册 git pre-commit hook

提交时自动触发：gofmt → goimports → go vet → golangci-lint → go build。

紧急跳过：`git commit --no-verify`

### A.3 golangci-lint 启用清单

`.golangci.yml` 启用的 linter（v2.13.2 schema）：

| linter | 作用 | 级别 |
|--------|------|------|
| `contextcheck` | ctx 传递 | **error** |
| `contexttimeout` | ctx 超时配置 | warning |
| `errcheck` | 未检查的 error | **error** |
| `errorlint` | error 比较规范 | **error** |
| `bodyclose` | HTTP body 未 close | warning |
| `gofmt` | 格式 | **error** |
| `goimports` | import 排序 | **error** |
| `gocritic` | 通用审查 | warning |
| `gocyclo` | 圈复杂度 > 20 | warning |
| `gosec` | 安全检查 | **error** |
| `ineffassign` | 无效赋值 | warning |
| `nilerr` / `nilnil` | 错误返回 nil 陷阱 | warning |
| `prealloc` | slice 预分配 | warning |

豁免：自动生成代码（`model/das-topo-hb/`、`store/database/migrate_database.gen.go`）、`api-doc/`、测试文件部分规则。

---

## 附录 B：参考实施样例

| 主题 | 参考文件 |
|------|---------|
| DI 容器 | `internal/das-graph-server/service/service.go` |
| 业务配置 | `internal/das-graph-server/config/graph_config.go` |
| Repository 工厂 | `internal/das-graph-server/store/store.go` |
| ctx 传播 | `internal/pkg/httpclient/yfk_config_http.go` |
| 错误码 | `internal/pkg/code/` + `docs/error_code_generated.md` |

---

> **本规范从 2026-09-17 起生效**，新代码必须合规，老代码按 P0 → P1 → P2 优先级分批整改。