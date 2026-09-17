# DAS-GO 贡献指南

> 项目根规范见 `docs/CODE_STYLE.md`（必读）。本文档是**精简上手版**，聚焦开发日常最常用的部分。

---

## 一、30 秒速览

| 场景 | 必须遵守 |
|------|---------|
| 写新代码 | controller 薄、service 厚；接口先行；ctx 必传 |
| 处理错误 | 业务错 → `WithCode()`；底层错 → `%w`；**禁止**裸返 |
| 写日志 | 结构化字段式；必须带 request_id；禁止打印密码/token |
| 改数据库 | 参数化查询（`Where("id = ?", id)`）；**禁止**字符串拼接 SQL |
| 提 PR | 走 PR 模板 9 项 checklist；CI 必须过 lint + 单测 |

---

## 二、目录速查

```
cmd/<service>/main.go              # 仅做入口
internal/das-<svc>-server/
├── app.go                          # 装配入口
├── controller/                     # gin handler（薄）
├── service/                        # 业务逻辑（interface + factory）
├── store/                          # 仓储层
├── api/                            # 请求/响应 DTO
├── model/                          # 领域模型
├── options/                        # 命令行 + 配置
└── config/                         # 业务配置
internal/pkg/                       # 跨服务共享
```

**分层规则**：`controller → service → store`，**禁止**跨层。

---

## 三、Service 接口先行（强制）

```go
// service/topo_graph.go
type TopoGraphService interface {
    GetById(ctx context.Context, id int64) (*api.TopoGraphVO, error)
    // ... 所有方法先定义
}

type topoGraphService struct {
    repo store.TopoGraphRepository
}

func newTopoGraphService(s *Service) TopoGraphService {
    return &topoGraphService{repo: s.store.TopoGraphRepository()}
}
```

---

## 四、错误处理三剑客

```go
// 1. 业务错误（参数错、状态冲突、资源不存在）
return nil, errors.WithCode(code.ErrTopoNotFound, "topo %d not found", id)

// 2. 底层错误包装
if err := db.Query(...); err != nil {
    return nil, fmt.Errorf("query topo %d: %w", id, err)
}

// 3. controller 不用手动设 HTTP status，由统一中间件根据 code 自动映射
```

**错误码前缀**：10=graph / 11=config / 12=fault / 13=dispatch。

---

## 五、ctx 传递（强制）

```go
// ✅ 所有调用必须接受 ctx
func (s *svc) GetById(ctx context.Context, id int64) (*VO, error) {
    return s.repo.GetById(ctx, id)
}

// ✅ HTTP handler 用 c.Request.Context()
func (h *Handler) Get(c *gin.Context) {
    v, err := h.svc.Get(c.Request.Context(), id)
}

// ❌ 禁止用 context.Background() 中途替换
return s.repo.GetByID(context.Background(), id)  // 错误
```

**超时分级**：缓存 100ms / DB 1-3s / HTTP 5s / 图库 10s / 批量 60s+。

---

## 六、日志规范

```go
// ✅ 结构化字段式
log.Infow("topo graph updated",
    "graph_id", id,
    "request_id", ctxutil.RequestID(ctx),  // 从 ctx 取
    "duration_ms", time.Since(start).Milliseconds(),
)

// ❌ 禁止拼字符串
log.Info(fmt.Sprintf("updated %d", id))  // 错误

// ❌ 禁止 Info 级别打印堆栈
log.Info(err.Error())  // 错误
```

---

## 七、Git 提交规范

```
<type>(<scope>): <subject>

type  : feat | fix | refactor | docs | test | chore | perf | build | ci
scope : 服务名或模块名
```

**示例**：

```bash
git commit -m "feat(graph-server): 新增拓扑图批量删除接口"
git commit -m "fix(fault-server): 修复故障区域着色闪烁 (P1-3)"
git commit -m "refactor(graph-server): 抽取 GraphConfig 配置中心化"
```

---

## 八、PR 9 项 checklist

提交 PR 前**逐项确认**：

- [ ] 新增/修改的导出符号有 godoc？
- [ ] 新增 HTTP 接口有版本号 + swagger 注解？
- [ ] ctx 链路全链路贯通？
- [ ] 新增依赖经过漏洞扫描？
- [ ] 单测覆盖？service ≥ 80% / controller ≥ 50% / store ≥ 60%？
- [ ] yaml 敏感字段走 env？
- [ ] 无 panic / 死循环 / goroutine 泄漏？
- [ ] 错误走 `errors.WithCode` + HTTP status 映射？
- [ ] 更新了相关文档？

---

## 九、常用命令

```bash
# 一次性安装所有检查工具
bash setup-pre-commit.sh        # Linux/macOS
setup-pre-commit.bat           # Windows

# 本地手动验证（提 PR 前必跑）
gofmt -l .
goimports -l -local "git.utapp.cn/das-go" .
golangci-lint run
go vet ./...
go build ./...
go test -race -coverprofile=cover.out ./...
govulncheck ./...

# 紧急跳过 pre-commit
git commit --no-verify
```

---

## 十、遇到问题怎么办

| 现象 | 怎么办 |
|------|--------|
| 不知道怎么分层 | 看 `das-graph-server` 已有 service（如 `topo_graph.go`） |
| 错误码怎么定义 | 看 `internal/pkg/code/` + `docs/error_code_generated.md` |
| ctx 不知道从哪传 | 从 controller 入口 `c.Request.Context()` 拿 |
| 日志该怎么打 | 参考 `log.Infow("event", "key", value, ...)` |
| 不确定要不要加依赖 | 先群里讨论，**禁止**私自加外部依赖 |
| 觉得规范有 bug | 提 PR 修改 `docs/CODE_STYLE.md` + 写 ADR |

---

> **强制**：所有 PR 至少 1 个 reviewer 通过 + CI 绿才能合入。