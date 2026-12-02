# Go 后端国际化开发指南

适用于同时支持 MySQL、DM8 和 SQLite 的业务服务。先找到字段的生产者、存储位置和使用者，再决定改错误响应、展示标签、业务模板还是基础数据。日常集成可以使用 MySQL 8.0。是否需要实库，由本次改动触及的行为决定。

## 选什么测试

| 改动 | 日常验证 | 三库验证条件 |
| --- | --- | --- |
| 枚举标签、固定错误提示、参数化业务文案 | 不需要数据库。加载真实服务资源，分别验证中文和英文；错误经过实际响应函数，核对 HTTP 状态、业务码、详情和响应结构。 | 单纯改展示无需重复跑三库。 |
| 业务接口本来就查库或写库，SQL 和存储格式沿用现状 | 用 MySQL 8.0 跑一条正常路径和一条业务失败路径。对于“查无记录”的错误，要验证真实查询能走到该分支。 | 出现方言、驱动或存储行为差异时，在受影响数据库上复测。 |
| 改 SQL、字段类型或长度、ORM 映射、枚举持久值、基础数据迁移 | 可先用 MySQL 调试，以实际业务值验证写入、读回和筛选。 | 公共存储契约变化，分别在 MySQL、DM8、SQLite 验证；单一方言修复重点复测该库。迁移须覆盖空库初始化、已有库升级和重启。记录版本及尚未实测的库。 |

例如，把告警状态显示为英文，只需验证标签以及返回给页面的字段；把旧记录的数字状态改成字符串，还要验证每种库的旧值读取、条件筛选和新值写入。使用生产代码生成的 ID，能发现小整数样例掩盖的列宽问题。

## 错误码

1. 找到实际响应入口和目标服务已有错误目录。复用同义业务码；新增专用码前核对该服务的号段、已有定义和参数。在服务错误定义和 `errcode/resources/{zh-CN,en}.json` 中配齐文案。Config 的封装可参考[定义](../internal/das-config-server/errcode/definitions.go)和[注册入口](../internal/das-config-server/errcode/catalog.go)。
2. 按本服务现有签名调用。Config 的 `errcode.New` 适用于明确的业务失败，`errcode.Wrap` 保留底层原因；迁移已有失败时核对原 HTTP 状态和 `success`，按接口约定指定 `bizerr.ResponsePolicy`。对于下游已经给出的错误码和消息，沿用公共错误传递路径。
3. 旧业务显式返回 `errors.WithCode(code.ErrBusinessCode, "具体原因")` 时，公共响应层保留业务码 `9999`；普通业务失败返回 HTTP 200。DAS 和 ApiResult 使用 `statusCode/message`，YFK 和 Core 适配器使用 `code/msg`。不要为了显示详情把数据库异常也转成 `9999`。固定错误的缺省语言由 `i18n.errors.default-language` 配置；通过中英文请求分别核对实际响应。[公共响应实现](../internal/pkg/response)

## 枚举与业务模板

六个服务已具备 `biztext.Register()` 启动入口。业务人员在本服务完成“登记 → 补两种语言 → 接调用点”。空目录内的 `catalog.json` 可以保持 `{}`，首次接入时按业务模块新增文件。

| 内容 | 定义和登记 | 资源和调用 |
| --- | --- | --- |
| 枚举标签 | 在 `biztext/enums/<模块>.go` 用 `messages.NewEnumLabels` 将稳定枚举值映射到 Key，把映射的 `Definitions()` 加入同目录 `catalog.go`。 | 在两种语言的 `biztext/resources/<语言>/enums/<模块>.json` 写相同 Key。调用 `enumtext.IntervalUnits.Label(rule.IntervalUnit, businesslang.Current())` 可将 `HOUR` 显示为 `Hours`；保存、判断和筛选继续用 `HOUR`。[映射实例](../internal/das-config-server/biztext/enums/unit.go) |
| 完整业务句子 | 在 `biztext/business/<模块>.go` 定义 `messages.Key` 和 `messages.BusinessDefinition{Key: ...}`，汇入同目录 `catalog.go`。 | 在两种语言的 `biztext/resources/<语言>/business/<模块>.json` 写完整模板。中文 `{{.Count}}次`、英文 `Count: {{.Count}}` 共用参数 `Count`。[模板定义](../internal/das-config-server/biztext/business/alarm.go) · [英文资源](../internal/das-config-server/biztext/resources/en/business/alarm.json) |

用 `messages.RenderBusiness(businesstext.ZoneErrorOccurrences, businesslang.Current(), map[string]any{"Count": 3})` 验证结果为 `3次` 或 `Count: 3`。调用方分别处理 `err` 和 `found`：渲染错误沿用服务错误处理，未知枚举按该接口已有的未知值行为返回。部署业务语言取 `i18n.default-source-lang`，缺省为 `zh-CN`。中英文部署分别启动时验证两份结果，关闭远程翻译也要能取到内置文案。[资源初始化](../internal/pkg/messageconfig/config.go)

如果页面负责拼接，接口继续提供枚举码和原始参数。设备名、用户备注和下游自由文本保留来源内容。仅改后端固定文案时，无需同步修改表定义、查询条件或启用远程翻译。

## 基础数据 SQL

- 按 `internal/das-<服务>-server/migrations/<数据源>/<数据库类型>/<部署语言>/` 放置。Config 的数据源有 `config` 和 `acq`，Dispatch 的数据源为 `dispatch`。同一服务可以连接多种数据库，脚本方言跟随各数据源的有效 `database-type`。[Config 脚本](../internal/das-config-server/migrations) · [Dispatch 脚本](../internal/das-dispatch-server/migrations)
- 对公共基础数据，分别维护 `mysql`、`dm8`、`sqlite` 的 `zh-CN` 和 `en` 脚本。六份使用相同迁移版本、业务 ID、枚举码和关联关系，仅本地化展示内容。移植时核对真实主键范围、标识符大小写、引号和自增行为。
- 已发布库要通过新的版本脚本升级，单改已执行的初始化脚本不会让现场库重跑。按部署语言和数据源核对 `seed_database_language`、`schema_migrations` 和业务行，验证同一版本重启后没有重复数据。更改语言绑定本身不会翻译已有业务数据。[初始化校验](../internal/pkg/seedinit/guard.go)

## 给开发者和 AI 的任务模板

> 先读本指南，再改【服务 / 接口】。列出受影响的原始业务值、展示字段及已有实现。复用本服务的注册和响应入口，补齐中文和英文，按上表选择测试。交付时给出修改文件、实际输入输出、实测数据库及版本，并标明未覆盖的场景。
