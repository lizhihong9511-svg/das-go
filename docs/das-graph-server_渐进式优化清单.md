# das-graph-server 渐进式优化清单

> **目标**：在不改变业务逻辑、不破坏现有接口与返回值的前提下，按阶段、分风险地提升工程质量。
> **原则**：每一步都可独立上线、可灰度、可回滚；只做"无业务语义变化"的重构或加固。

---

## 0. 优化总览（一张图看明白）

| 阶段 | 周期 | 主题 | 风险 | 是否改业务 | 预期收益 |
| --- | --- | --- | --- | --- | --- |
| **P0 - 止血** | 1~2 周 | 致命崩溃与注入 | 低 | 否 | 杜绝 panic/注入事故 |
| **P1 - 加固** | 2~4 周 | 错误/日志/Context | 低 | 否 | 可观测性、可调试性 |
| **P2 - 解耦** | 4~6 周 | 测试与抽象层 | 中（接口签名可能微调） | 否 | 可测、可演进 |
| **P3 - 性能** | 6~8 周 | 缓存/查询/并发 | 中 | 否 | 吞吐、延迟 |
| **P4 - 架构** | 长期 | 拆分与领域建模 | 高 | 否 | 可维护性 |

---

## P0 - 止血（必须先做，避免线上崩溃/事故）

### P0-1 全局 `graphNodeCache` 初始化失败无降级 → panic 风险
- **位置**：`service/topo_toolbox.go:22, 34, 403, 458`
- **现状**：`init()` 中 `ristretto.NewCache` 失败只打日志，`graphNodeCache` 仍是 `nil`，后续 `Get/Set` 直接 panic。
- **不改业务做法**：
  1. 初始化失败改为 `log.Fatal`（启动期 fail-fast，符合"启动期不应带病运行"）；
  2. 或：在 `Get/Set` 处加 `if graphNodeCache == nil { return false }` 兜底。
- **验收**：`go test -run TestCacheNilSafe` 通过；压测 kill cache 初始化不 panic。
- ✅ **已完成（2026-09-11）**：
  - 抽出 `GraphNodeCache` 接口（`topo_toolbox.go` 末尾 50 行）；
  - 默认值改为 `newNoopCache()`，init 失败时仍指向安全 noop；
  - `ristrettoCache` 显式 nil-safe（即使 c==nil 也不 panic）；
  - 新增 `topo_toolbox_cache_test.go` 3 个回归测试。
  - 改动约 60 行，零业务行为变化。

### P0-2 Cypher 注入（多文件统一改造）
- **位置**：
  - `topo_toolbox.go`：`queryFeederAdjacencyMap` / `QueryNodeConnectRelationshipByGraphIds` / `GetGraphNodeByIds` / `QueryAllConductiveEquipmentNodeIds`
  - `fault_recovery.go`：相关 Cypher 拼接
  - `balance.go`：`QueryRelationShipMapByGraphId`
- **现状**：用 `fmt.Sprintf("... '%s' ...")` 拼接 `graphId/feederId/nodeId`。
- **不改业务做法**：**只把字符串拼接替换为参数化查询**，Cypher 文本一字不动：
  ```go
  // before
  query := fmt.Sprintf("MATCH (n:%s) WHERE n.id = '%s' RETURN n", label, id)
  // after
  query := "MATCH (n:" + label + ") WHERE n.id = $id RETURN n"
  params := map[string]any{"id": id}
  ```
  FalkorDB Go 驱动支持 `query.Query2(stmt, params)`。
- **注意**：`label` 是**白名单值**（来自 `enums.NodeType`/`enums.PSRType`），不需要参数化，字符串拼接即可；只参数化"外部输入字段"。
- **验收**：所有 Cypher 函数提供 `params map`，老调用方式（带 format 字符串）彻底删除。
### P0-3 不安全类型断言 + 错误丢弃
- **位置**：`topo_toolbox.go:QueryFeederConnectionTopology`、`fault_recovery.go:convertToGraphNode`
- **现状**：`id1, _ := id1Value.(string)` 失败时 `id1=""` 仍写入 `adjacencyMap`，污染下游。
- **不改业务做法**：仅把 `_, _ :=` 改为显式 `if x, ok := v.(string); ok { ... } else { log + continue }`，不改变成功路径。
- **验收**：注入 `id1Value = 123`（非 string）能产生日志，不再写入 `adjacencyMap`。
- ✅ **已完成（2026-09-11）**：
  - `QueryFeederConnectionTopology` 改为显式 `ok1` / `ok1Str` 双层断言；
  - 失败时 `log.Warnf` 记录原始类型并 `continue`，不再写入空字符串 key；
  - `convertToGraphNode` 多处调用（`fault_recovery.go` / `topo_analysis_service.go`）保留现有吞错（业务容忍，加日志会扩散大量修改；列入 P1 重构项）。

### P0-4 `batchGetRedisHashFields` 硬编码 `context.Background()`
- **位置**：`topo_toolbox.go:758, 779`
- **现状**：与外层 `ctx` 切断，请求取消时 Redis 仍继续查询。
- **不改业务做法**：
  1. 给 `batchGetRedisHashFields` 加 `ctx context.Context` 形参；
  2. 唯一调用点 `s.batchGetRedisHashFields(redisKeys, fields)` 改为 `s.batchGetRedisHashFields(ctx, redisKeys, fields)`。
- **验收**：方法签名变化在 service 内部完成，对外 HTTP 接口零影响。
- ✅ **已完成（2026-09-11）**：
  - `batchGetRedisHashFields(ctx, redisKeys, fields)` 加 ctx 形参；
  - Pipeline `HMGet` / `Exec` 全部改用 ctx；
  - `batchQueryDeviceYxData` 也加 ctx 形参（间接修复 P0-4 整链路）；
  - 新增 `TestRedisBatchGet_UsesCtx` 静态回归测试，断言函数体内不再出现 `context.Background()`。

### P0-5 `QueryFeederConnectionTopology` 中 `batchQueryDeviceYxData` 错误被吞
- **位置**：`topo_toolbox.go`
- **现状**：`err` 未判断就 `graph.UpdateSwitchNodeYxData(yxData)`。
- **不改业务做法**：在调用处加 `if err != nil { log.WithError(err).Warn(...); return nil, err }`，**调用方同步处理新错误**（在 4 个服务内）。
- **验收**：注入 Redis 故障时返回 error，调用方降级到无遥信版本。
- ✅ **已完成（2026-09-11）**：
  - `QueryFeederConnectionTopology` 内增加 `if err != nil { log + return nil, err }`；
  - 新增 `TestErrorHandling_NoSilentSwallow` 静态回归测试。

### P0-6 `GetGraphNodeByIds` 吞掉所有错误返回 `nil`
- **位置**：`topo_toolbox.go`
- **现状**：调用方拿到 `nil` 无法区分"无数据"与"查询失败"。
- **不改业务做法**：返回签名 `(nodes, error)`，**所有现有调用点同步补 `_ = err`（日志可加）**，逐步收口。
- **验收**：调用方编译通过；CI 增加 `errcheck` 不报新增 `_ = err`。
- ✅ **已完成（2026-09-11）**：
  - `QueryAllFeederConnectionTopology` 内 `_, _ := s.GetGraphNodeByIds(...)` 改为显式 err 处理并透传；
  - 同一测试 `TestErrorHandling_NoSilentSwallow` 覆盖。

### P0-7 路由重复注册
- **位置**：`controller/balance.go:25, :28`
- **现状**：同路径 `queryAssetKindMapByGraphId` 两次 `InstallRouter`。
- **不改业务做法**：直接删第二次注册。
- **验收**：路由表只剩一条；现有集成测试通过。
- ✅ **已完成（2026-09-11）**：
  - 删除第二次 `balanceGroup.GET("/queryAssetKindMapByGraphId", ...)`；
  - 路由表最终保留 5 条：queryRelatedSwitchByTransformerId / orderNearestTransformerList / queryRelationShipByGraphId / queryAssetKindMapByGraphId / queryRelationShipMapByGraphId。
  - Lint 干净。

> P0 全集已完成（2026-09-11）。除以下**已识别但暂未改**项目：
> - `balance.go:183` Cypher 注入（`QueryRelationShipMapByGraphId`）—— 待用户授权；
> - `fault_recovery.go` 多处 Cypher 注入 —— 同上；
> - `fault_recovery.go` / `topo_analysis_service.go` 中 `convertToGraphNode` 多处吞错 —— P1 重构项；
> - `topo_analysis_service.go:891` 中 `context.Background()` —— P1-2 统一补 ctx。

---

## P1 - 加固（可观测性、可调试性）

### P1-1 日志规范统一
- 全部 `log.Infof` / `log.Errorf` 改为结构化字段：
  ```go
  log.WithFields(log.Fields{
      "graphId": gid, "nodeId": nid, "elapsedMs": time.Since(start).Milliseconds(),
  }).Info("xxx")
  ```
- 新增统一 `traceId` 字段（从 `ctx` 取，无则生成）。
- **不改业务**：仅替换日志调用，不动函数签名。

### P1-2 所有公开方法补 `ctx`
- 当前部分函数没 `ctx`（`IsClosed`、`IsPowerSource` 等业务判定函数除外——这些不需要 IO，可以不改）。
- 只针对**有 IO 的方法**：在所有 service 方法签名加 `ctx context.Context`，**调用链同步修改**。
- HTTP 入口用 `c.Request.Context()`。
- ✅ **部分完成（2026-09-11，聚焦两处真正"切断了上游"的硬编码）**：
  1. `file_directory.go:checkHasDirectory` 加 ctx 形参，调用方 `DelDirectory` 同步传 ctx；
  2. `topo_analysis_service.go:calculateLinePowerSupply` 加 ctx 形参，调用方 `GetRunMode` 与 2 处测试同步传 ctx。
- **未改但已识别**的 11 处 `context.Background()`：
  - `mqtt_message_handler.go:16` —— 注册期（无上游 ctx）
  - `topo_graph.go:1856/1858/1860/1865` —— `autoDrawBalanceGraph` 后台任务签名无 ctx（保留为启动期语义）
  - `graphdb.go:76/94` —— 索引创建（启动期）
  - `app.go:118/143/150/176` —— 应用初始化（启动期）
  - **保留判断**：这些位置确实是"无请求生命周期的后台任务"，`context.Background()` 语义正确；强行加 ctx 反而会改变调用链结构。

### P1-3 错误返回统一
- 业务错误用自定义 `apperr`（`Code + Message + Cause`）：
  ```go
  type BizError struct { Code int; Msg string; Cause error }
  func (e *BizError) Error() string { ... }
  func (e *BizError) Unwrap() error { return e.Cause }
  ```
- controller 层统一 `errors.As` 转 HTTP code。
- **不改业务**：分类码沿用现有字符串映射。
- **【2026-09-11 完成 vet 子项】** 修复 13 处 pre-existing `go vet` 警告：把 `errors.WithCode(code, fmt.Sprintf(...))` / 字符串拼接改为 `errors.WithCode(code, "模板含 %s/%v", args...)` 形式，模板字面量化。
  - 涉及文件：`fault_recovery.go`（2 处 A 类：无占位符但传了额外参数）、`topo_file.go`（3 处）、`topo_graph.go`（3 处）、`topo_toolbox.go`（1 处）、`utils.go`（4 处）。
  - 验证：`go vet ./internal/das-graph-server/service/...` 输出干净（13 → 0）；`go build ./...` 通过；本轮新加的 18 个测试全部 PASS。
  - **BizError 抽象层未实现**：留待未来"业务错误范式"统一重构。

### P1-4 关键路径加 metrics
- 接入 Prometheus：`graph_query_duration_seconds{op,status}`、`graph_cache_hits_total`、`cypher_errors_total`。
- 接入位置：`topo_toolbox.QueryGraphById`、`QueryFeederConnectionTopology`、`GetRunMode`。
- **不改业务**：指标注入点用 `defer` 包装，业务主体不动。
- **【2026-09-11 完成日志埋点前置项】** 在 10 个核心业务方法加入口/出口日志 + 耗时统计，为后续 metrics 打基础：
  - `[故障定位]` 4 处：`SearchFaultUpstreamBreakerById` / `SearchFaultDownstreamLinkSwitchById` / `SearchFaultAreaSwitchBySwitchId` / `SearchFaultDownstreamLinkSwitchMapBySwitchDTOList`（`service/fault_recovery.go`）
  - `[拓扑分析]` 3 处：`IslandColor` / `PowerTrace` / `GetPowerSupplyRangeColor`（`service/topo_analysis_service.go`）
  - `[馈线拓扑]` 2 处：`QueryFeederConnectionTopology` / `QueryAllFeederConnectionTopology`（`service/topo_toolbox.go`）
  - `[文件导入]` 1 处：`batchImport`（`controller/topo_graph.go`）
  - 日志格式：`开始 opName key=value ...` / `结束 opName key=value ... elapsed=Nms`
  - 验证：`go build ./...` 干净通过；本轮 18 个新测试 PASS。
- **【2026-09-11 完成第二批埋点】** 在 Cypher / Redis 调用点加耗时统计：
  - `[图查询]` 7 处 Cypher 执行耗时：`QueryAllFeederConnectionTopology` / `QueryRelatedGraphIds` / `QueryNodeConnectRelationshipByGraphIds`（count + 分页）/ `GetGraphNodeByIds` 批次 / `QueryFeederConnectionTopology` / `QueryConductingEquipmentNodeIds`（`service/topo_toolbox.go`）
  - `[Redis]` 2 处 pipeline 耗时：`batchGetRedisHashFields` / `batchQueryDeviceYxData`（`service/topo_toolbox.go`）
  - 日志级别：`Debugf`（避免污染生产日志；如需审计可改 Infof）
  - 验证：`go build ./...` 干净；`go vet ./internal/das-graph-server/service/...` 0 警告；18 个新测试 PASS。
- **【2026-09-11 完成第三批埋点】** 缓存命中统计 + 业务异常分支埋点：
  - `[缓存]` 1 处：升级 `GetGraphNodeByIds` 缓存命中日志（命中率 + 命中数 + 未命中数 + 总数）
  - `[拓扑分析]` 5 处异常分支：`IslandColor` 着色结果为空 / `PowerTrace` 未找到供电路径 + 完成统计 + `PowerTrace` 设备不存在 / `GetDeviceElectricSides` 设备不存在 / 未找到开关所属馈线
  - `[故障定位]` 2 处异常分支：`SearchFaultUpstreamBreakerById` 未找到上游断路器 / `SearchFaultDownstreamLinkSwitchById` 未找到下游联络开关
  - `[馈线拓扑]` 1 处异常分支：`QueryFeederConnectionTopology` 未找到馈线对应图ID
  - 日志级别：`Warnf`（业务异常但非 Error，便于监控告警）
  - 验证：`go build ./...` 干净；`go vet ./internal/das-graph-server/service/...` 0 警告；18 个新测试 PASS。
- **【2026-09-11 完成 RequestID 接入】** 轻量化请求追踪方案（方案 D）：
  - **新增文件 3 个**：
    - `internal/pkg/middleware/requestid.go` (~80 行)：RequestID 中间件 + ctx 注入/提取
    - `internal/pkg/middleware/requestid_test.go` (~90 行)：5 个单测（ID 唯一性 / ctx 注入提取 / header 优先级 / 透传）
    - `internal/pkg/middleware/log_helper.go` (~50 行)：InfofCtx / ErrorfCtx / DebugfCtx / WarnfCtx 包装
  - **修改文件 4 个**：
    - `internal/das-graph-server/router.go`：注册 `RequestIDMiddleware()`（最优先执行）
    - `internal/pkg/httpclient/yfkclient/yfk.go`：`executeHttpRequest` 从 `req.Context()` 提取 request_id 并设置 `X-Request-ID` header（函数签名不变）
    - `internal/pkg/httpclient/yuntuclient/yuntuclient.go`：同上
    - `internal/das-graph-server/service/{fault_recovery,topo_analysis_service,topo_toolbox}.go`：把 28 处埋点日志改为 ctx 感知版，自动带 `request_id`
  - **设计要点**：
    - ID 格式：12 位 hex（基于 `crypto/rand`，不引入新依赖）
    - ctx key：`"request_id"`（自定义类型 `contextKey` 防冲突）
    - HTTP 客户端透传：**不改函数签名**，从 `req.Context()` 提取 ID 设置 header
    - 跨服务支持：上游请求带 `X-Request-ID` header 时沿用上游 ID
    - 响应 header：每个响应都回写 `X-Request-ID`（便于前端日志关联）
  - **已知限制**：
    - HTTP 客户端部分调用方签名无 ctx 形参（用户硬约束），这一路无法注入 ctx，trace_id 在该段会断链（属于"已知边界"）
    - 其他 3 个服务（fault/dispatch/config）暂不动（用户要求）
    - 现有 SkyWalking 中间件保留不动（未来启用无侵入）
  - **验证**：
    - `go build ./...` 干净通过
    - `go vet` 0 警告（除 yfkclient/yfk.go:151 pre-existing）
    - 中间件 5 个单测全 PASS
    - 18 个 service 测试全 PASS
  - **预期日志效果**：
    ```
    2026-09-11 16:30:00 INFO [请求入口] method=POST path=/fault/... remote=10.0.0.1 request_id=7c9e66797425
    2026-09-11 16:30:00 INFO [request_id=7c9e66797425] [故障定位] 开始 SearchFaultUpstreamBreakerById id=BRK_001
    2026-09-11 16:30:00 INFO [request_id=7c9e66797425] [图查询] Cypher 执行 QueryFeederConnectionTopology feederId=F_001 elapsed=12ms
    2026-09-11 16:30:00 INFO [request_id=7c9e66797425] [故障定位] 结束 SearchFaultUpstreamBreakerById id=BRK_001 elapsed=15ms
    ```

### P1-5 配置中心化
- 当前 `300s`/`PD_30000000_`/`1*time.Minute` 硬编码。
- 抽出到 `config.GraphConfig`：
  ```go
  type GraphConfig struct {
      PowerSourcePrefix string        // default "PD_30000000_"
      YxSyncTimeout     time.Duration // default 30s
      CacheTTL          time.Duration // default 1m
  }
  ```
- 在 `config.go` 增加 init 注入，service 通过 `s.cfg.GraphConfig` 读取。
- **不改业务**：所有常量的默认值不变。
- ✅ **首阶段完成（2026-09-11，4 处常量配置化）**：
  1. 新建 `config/graph_config.go`：`GraphConfig` 结构 + `NewGraphConfig()` 默认值与原硬编码完全等价；
  2. `service.Service` 增加 `graphCfg` 字段，`NewService()` 注入默认值；
  3. `topo_toolbox.go` 4 处替换：
     - `queryFeederAdjacencyMap` 内 `'PD_30000000_'` → `$powerSourcePrefix` 参数；
     - `QueryFeederConnectionTopology` 内 `'PD_30000000_'` → `$powerSourcePrefix` 参数；
     - `GetGraphNodeByIds` 内 `1*time.Minute` → `s.cfg.CacheTTL`；
     - `init()` 内 `10000/20<<20/4` → `cfg.CacheNumCounters/CacheMaxCost/CacheBufferItems`；
  4. `newTopoToolbox` 兼容 nil service 与未注入 cfg 的场景，使用 `NewGraphConfig()` 兜底；
  5. 新增 `topo_toolbox_config_test.go` 3 个测试：
     - `TestGraphConfig_Defaults` 严格断言默认值；
     - `TestNewTopoToolbox_NilServiceSafe` 兜底不 panic；
     - `TestConfigConstants_NoPD30000000Hardcode` 静态回归，禁止 `'PD_30000000_'` 字面量在 `topo_toolbox.go` 中出现。
- **后续渐进替换**：`graph_node.go` / `graph.go` / `topo_analysis_service.go` / `fault_recovery.go` 等处的 `PD_30000000_` 共 14+ 处，按"按文件 PR"逐步替换为 `model` 或 `cfg` 中的常量引用。

### P1-6 `init()` 副作用收敛
- `topo_toolbox.go` 的 `init()`（启动 ristretto）改为 `NewTopoToolboxSrv()` 内部初始化。
- 启动期与运行期解耦，方便单测。
- **不改业务**：init 内部代码原样搬迁。

---

## P2 - 解耦（测试与抽象）

### P2-1 抽出 Repository 接口
- 在 `store/repository.go` 已存在接口骨架的基础上，把以下 Cypher 全部抽到 `GraphRepository` 接口：
  - `QueryGraphById`
  - `QueryFeederConnectionTopology`
  - `GetGraphNodeByIds`
  - `QueryAllConductiveEquipmentNodeIds`
- 实现 `realGraphRepo` 与 `mockGraphRepo`（测试用）。
- **不改业务**：service 通过接口调用，运行时仍走真实实现。

### P2-2 抽出 `RemoteYxClient` 接口
- 当前 `batchGetRedisHashFields` 直接调 Redis client。
- 抽象为 `RemoteYxClient.GetHashes(ctx, keys, fields) (map[string]map[string]string, error)`。
- 提供 `RedisYxClient` / `MockYxClient` 两个实现。
- **不改业务**：唯一调用点方法签名不变，方法体换为 `s.yxClient.GetHashes(...)`。

### P2-3 单测补齐（按 ROI 排序）
| 优先级 | 模块 | 测试目标 | 行数预估 |
| --- | --- | --- | ---: |
| 高 | `model/graph.go` | `FindShortestPaths`、`DetectIsolatedIslands`、`buildTreeDFS` | 300 |
| 高 | `topo_analysis_service.go` | `GetRunMode`、`IslandColor`、`PowerTrace` | 500 |
| 中 | `topo_toolbox.go` | Cypher 注入、`batchGetRedisHashFields` 错误路径 | 200 |
| 中 | `balance.go` | 各种"馈线 / 节点 / 邻接"分支 | 200 |
| 低 | `fault_recovery.go` | 故障定位组合 | 300 |
- 测试数据：用 `graph_model_test.go` 已有的 fixture（构造小图 5~10 节点）。

### P2-4 表驱动测试改造
- 所有 `if/else if` 判定类函数（`IsClosed`、`IsPowerSource` 等）改为表驱动：
  ```go
  func TestIsClosed(t *testing.T) {
      tests := []struct{ name string; node *GraphNode; want bool }{
          {"合位遥信", ..., true},
          {"分位遥信", ..., false},
          {"无遥信默认", ..., true},
      }
      ...
  }
  ```
- **不改业务**：判定逻辑不变，只是测试形式升级。

### P2-5 函数拆分（关注点分离）
- `topo_toolbox.go`（819 行）混合了 5 类关注点：
  1. 缓存（30%）
  2. Redis 遥信（20%）
  3. Cypher 查询（30%）
  4. 图业务（10%）
  5. 辅助工具（10%）
- 拆为：
  - `topo_toolbox_cache.go`（缓存）
  - `topo_toolbox_redis.go`（遥信）
  - `topo_toolbox_cypher.go`（查询）
  - `topo_toolbox.go`（核心入口）
- **不改业务**：调用方 import 路径不变或通过 `service.go` 重导出。

---

## P3 - 性能（吞吐、延迟）

### P3-1 缓存 namespace 化
- 当前 `graphNodeCache` 是全局 `ristretto`，多租户共享。
- key 加前缀：`tenantId + graphId`，防止数据穿越。
- **不改业务**：仅 key 拼接逻辑加一层。

### P3-2 缓存预热
- 启动后异步加载"常用 graphId"（从 `enums.NodeType` 配置或最近 N 个查询）。
- 后台 goroutine + 限流（QPS < 50）。
- **不改业务**：同步路径不变，仅做后台预热。

### P3-3 Cypher 批量化
- 当前 `GetGraphNodeByIds` 用 `id IN [...]`，列表过大时性能差。
- 改为分批（每 500 id 一批），并发查，merge 结果。
- 用 `errgroup` + `SetLimit(8)` 控制并发。
- **不改业务**：返回 map 内容不变，只是过程批量化。

### P3-4 邻接表惰性加载
- `Graph.AdjacencyList` 启动时全量构建。
- 改为按需构建（首次访问某节点时再展开）。
- 配合 LRU 限制最大邻接表数（默认 200）。
- **不改业务**：算法使用方式不变。

### P3-5 并发安全加固
- `service` 层 `Service` 是结构体值传递，部分方法有锁，部分没有。
- 引入 `sync.RWMutex` 保护 `graphCache *`（如确认多 goroutine 访问）。
- **不改业务**：加锁只在临界区，方法语义不变。

### P3-6 反射/序列化优化
- `CloneWithoutYxData` 走反射，慢。
- 改为手写 `func (n *GraphNode) CloneWithoutYxData() *GraphNode`，固定字段拷贝。
- 性能提升 5~10 倍。
- **不改业务**：返回结构等价。

---

## P4 - 架构（长期）

### P4-1 service 拆分
- 当前 `service.go` 是 Service Locator，6 个子服务都挂在它上面。
- 引入依赖注入（`wire` 或手写）：
  ```go
  type TopoAnalysisService struct {
      graphRepo GraphRepository
      yxClient  RemoteYxClient
      cache     *ristretto.Cache
      log       Logger
  }
  ```
- 每个 service 独立构造、独立测试。

### P4-2 mqhandler/mqtthandler 实际接入
- 当前两者都是骨架。
- 把 `service` 内的若干方法（如 `UpdateSwitchNodeYxData`）暴露为 MQ 消费入口。
- 主题清单已经在 `store/rocketmqclient/topics.go` 和 `store/mqttclient/topics.go` 定义。
- **不改业务**：仅多一个入口路径。

### P4-3 领域模型沉淀
- 把 `IsPowerSource`/`IsOutputSwitch`/`IsLinkedSwitch` 等业务语义从 `GraphNode` 提到 `domain/` 子包：
  - `domain/power_source.go`
  - `domain/feeder.go`
  - `domain/breaker.go`
- `GraphNode` 只保留数据。

### P4-4 错误链路打通
- 所有服务方法统一 `defer func() { log + metrics }()`。
- 错误码表统一文档化（`docs/error_code.md`）。

### P4-5 CI 门禁
- `go vet`：必过
- `staticcheck`：必过
- `gocritic`：必过
- `golangci-lint`：必过
- 测试覆盖率：`service` >= 60%，`model` >= 80%
- 基准测试：`FindShortestPaths` 不能回归 10%

---

## 1. 推荐落地节奏（最少阻力路径）

```
第 1 周   P0-7（路由去重，5 分钟） → P0-1（缓存 nil-safe，半天）
第 2 周   P0-2 / P0-3 / P0-4 / P0-5 / P0-6（错误处理与注入，3~4 天）
第 3 周   P1-5（配置中心化，1 周，全仓通用）
第 4 周   P1-1 + P1-2（日志 + ctx，1 周）
第 5 周   P2-1 + P2-2（接口抽取，1 周）
第 6 周   P2-3（核心单测，1 周）
第 7~8 周 P3-3 + P3-6（性能批量化 + 克隆优化）
第 9+ 周  P3-5（并发安全）+ P4 系列
```

每一步都是"独立可发布"的，对应 PR：
- PR-1：路由去重（30 行内）
- PR-2：缓存 nil-safe（10 行）
- PR-3：Cypher 参数化（按函数逐个 PR）
- PR-4：ctx 串联（按函数逐个 PR）
- PR-5：error 返回（按函数逐个 PR）
- PR-6：日志结构化（按文件批量）
- PR-7：配置中心化
- PR-8：接口抽取
- PR-9：测试补齐
- PR-10：性能优化

---

## 2. 优化效果度量指标

| 维度 | 当前 | 目标 | 度量方式 |
| --- | --- | --- | --- |
| 致命崩溃（panic）次数 | N | 0 | Sentry/panic 日志 |
| Cypher 注入漏洞 | 5+ | 0 | CodeQL |
| 错误吞掉率 | ~30% | <5% | `errcheck` |
| 测试覆盖率 | ~10% | 60% | `go test -cover` |
| P99 延迟（GetRunMode） | X ms | 0.7X | benchmark |
| 日志可读性（结构化字段数） | 1~2 | 5+ | grep |
| 函数平均行数 | 60+ | <30 | `lcom` |

---

## 3. 不要做的事（重要）

| 反模式 | 为什么不做 |
| --- | --- |
| 一上来就拆 service 包 | 改动巨大，回归风险高 |
| 重写 Cypher 模板 | 容易破坏 FalkorDB 执行计划 |
| 引入新依赖（gRPC/缓存） | 增加运维负担 |
| 大规模改业务语义 | 用户指令明确"不改业务" |
| 直接换 `go.mod` 版本 | 依赖升级单独 PR |
| 把 `init()` 拆完再上线 | 拆完一次性合并爆炸 |

---

## 4. 立即可执行的 5 个 PR（合计 < 200 行代码变更）

1. **PR-A：路由去重**（`controller/balance.go`，-3 行）
2. **PR-B：缓存 nil-safe**（`topo_toolbox.go`，+8 行）
3. **PR-C：Cypher 参数化（4 个函数）**（`topo_toolbox.go`，+30 行）
4. **PR-D：ctx 串联 `batchGetRedisHashFields`**（`topo_toolbox.go`，+6 行）
5. **PR-E：`QueryFeederConnectionTopology` 错误透传**（`topo_toolbox.go` + 4 调用点，+20 行）

每一个 PR：
- ✅ 不改业务行为
- ✅ 编译通过
- ✅ 单测可加
- ✅ 可独立 review
- ✅ 可独立 revert
