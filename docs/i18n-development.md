# Go 后端国际化开发指南

各服务负责人可将本指南交给 AI，并指定自己的服务、模块和待改功能。公共层提供语言选择、错误响应、枚举标签和业务文案渲染。各模块维护自己的错误定义、枚举映射、模板、双语资源，以及使用这些资源的业务代码。

首次接入可跟随[开发手册中的四条完整示例](i18n-developer-walkthrough.md)，从定义、资源登记走到运行时调用和结果验证。

## 在自己的模块从哪里改起

| 当前任务 | 从本服务的哪里开始 | 如何验证 |
| --- | --- | --- |
| 接口错误提示需要中英文 | 从返回错误的分支查到响应函数，复用本服务的业务错误码和语言资源。 | 对同一个失败请求切换语言，核对提示、业务码和 HTTP 状态。 |
| 状态、类型、单位需要显示名称 | 在本服务的 `biztext/enums` 登记业务值与 Key 的映射，在生成展示字段时调用 `Label`。 | 同一业务值在两种部署语言下显示对应标签，原始枚举值仍可用于判断与筛选。 |
| 系统生成的完整句子需要翻译 | 在本服务的 `biztext/business` 登记模板 Key，补齐两种语言的整句模板，在原来拼句子的位置调用 `messages.RenderBusiness`。 | 用相同参数验证两种语言的最终输出，包括参数值和语序。 |
| 初始化的基础数据需要按语言部署 | 在本服务对应数据源、方言和部署语言的迁移目录中维护脚本。 | 按下文“基础数据 SQL”验证初始化或升级后的业务行、标识和关联关系。 |

## 配置与语言来源

| 要验证的内容 | 配置或输入 | 验证方法 |
| --- | --- | --- |
| 业务枚举、业务句子 | 服务启动时用 `i18n.default-source-lang` 设置部署语言 | 分别以 `zh-CN` 和 `en` 启动，用相同业务输入检查该模块的实际输出。 |
| 固定错误提示 | 请求的 `lang`、`Accept-Language` 和响应入口使用的缺省语言配置 | 对同一失败请求切换语言，核对 HTTP 状态、业务码、提示和原响应结构。 |
| 外部语言包 | `i18n.resource-dir` 留空使用内置资源，相对路径按服务配置文件所在目录解析 | 服务先注册内置定义，再调用 `messageconfig.Initialize` 校验资源。使用外部包时，以部署使用的目录启动一次，核对 Key 和模板参数名。 |

[语言初始化](../internal/pkg/messageconfig/config.go) · [请求语言](../internal/pkg/locale/locale.go) · [外部资源](../internal/pkg/messages/external_catalog.go)

## 选什么测试

| 改动 | 日常验证 | 三库验证条件 |
| --- | --- | --- |
| 枚举标签、固定错误提示、参数化业务文案 | 不需要数据库。加载真实服务资源，分别验证中文和英文；错误经过实际响应函数，核对 HTTP 状态、业务码、详情和响应结构。 | 单纯改展示无需重复跑三库。 |
| 业务接口本来就查库或写库，SQL 和存储格式沿用现状 | 验证正常和失败两条路径。例如查询返回空结果时，核对接口返回的业务码和提示。 | 出现方言、驱动或存储行为差异时，在受影响数据库上复测。 |
| 改 SQL、字段类型或长度、ORM 映射、枚举持久值、基础数据迁移 | 用实际业务值验证写入、读回和筛选。 | 公共存储格式变化时，分别在 MySQL、DM8 和 SQLite 验证。单一方言修复重点复测该库。迁移须覆盖空库初始化、已有库升级和重启。记录版本及尚未实测的库。 |

例如，把业务状态显示为英文，只需验证标签以及返回给页面的字段；把旧记录的数字状态改成字符串，还要验证每种库的旧值读取、条件筛选和新值写入。使用生产代码生成的 ID，能发现小整数样例掩盖的列宽问题。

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

> 按本指南，为【服务名】的【模块 / 功能】适配中文和英文，涉及【用户能看到的提示或字段】。先定位这些内容由本模块哪段代码生成，找出已有错误码、枚举映射或业务模板，再按上表选择适用的改动。复用现有公共组件和本服务的注册入口，补齐两种语言的资源和实际调用点。保留原有业务值和接口契约。
>
> 用该功能的一组实际输入验证中英文输出，交付修改文件、验证结果和仍待确认的事项。只有任务涉及存储或基础数据时，才补充对应数据库的验证。
