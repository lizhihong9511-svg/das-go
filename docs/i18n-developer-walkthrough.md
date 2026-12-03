# Go 后端国际化开发手册

以一个设备模块为例：数据库里的设备类型有固定编码，列表要显示类型名称，新增设备时要生成“设备名_状态”，输入不合法还要返回错误提示。它们都涉及中英文，但发生在不同时间，分别有自己的定义和调用入口。以下路径以 `das-config-server` 为例，其他服务使用自己目录里的 `biztext`、`errcode` 和迁移脚本。

| 你手里的需求 | 什么决定语言 | 在哪里生成结果 | 从哪一节开始 |
| --- | --- | --- | --- |
| 把已有业务值 `HOUR` 显示成“小时”或“Hours” | 部署语言 | 组装返回对象的展示字段时 | ② 枚举标签 |
| 把设备名、点位标签拼成完整名称 | 部署语言和运行时参数 | 业务代码调用模板时 | ③ 业务拼接 |
| 请求缺少时间，要返回可本地化的错误 | 请求语言和固定提示的默认语言 | HTTP 响应出口 | ④ 错误码 |
| 初始化设备标识牌等内置数据 | 数据源、数据库方言和部署语言 | 初始化或版本升级执行 SQL 时 | ⑤ 基础数据 |

## ① 先确定语言从哪里来

```yaml
i18n:
  default-source-lang: en
  errors:
    default-language: zh-CN
  resource-dir: ""
```

这组配置表示服务生成英文业务文案，固定错误在请求未选语言时使用中文，语言资源来自编译进程序的文件。即使同一请求带 `lang: zh-CN`，使用 `businesslang.Current()` 的业务字段仍按英文部署生成。固定错误优先使用支持的 `lang` 请求头，其次是 `Accept-Language`，最后使用配置的默认语言。后台任务生成业务句子也可以直接使用 `businesslang.Current()`。[部署语言](../internal/pkg/businesslang/language.go) · [固定提示选语言](../internal/pkg/locale/fixed_language.go)

**启动时发生什么？** 现有服务在 `app.go` 先调用 `biztext.Register()`，它收集本服务的枚举和业务 Key、读取内嵌的双语 JSON。接着 `messageconfig.Initialize(viper.GetViper())` 读取部署语言和资源配置。之后业务函数按 Key 查标签或渲染模板。新增模块沿用这个启动入口，把自己的定义汇入现有目录即可。修改内置 Go 定义或 JSON 后重新构建并启动服务。用外部包部署时，`resource-dir` 的相对路径以服务配置文件所在目录为基准，要用实际部署的资源包验证。[服务注册](../internal/das-config-server/biztext/catalog.go) · [公共初始化](../internal/pkg/messageconfig/config.go)

## ② 枚举标签：用稳定值查展示文本

以规则的时间单位为例。数据库和业务判断使用 `HOUR`。接口组装规则时将对应文本写入 `IntervalUnitDesc`。这样调用方既能按编码筛选，也能直接显示当前语言的单位。

1. **找原始枚举。** 从模型或 DTO 确认字段和值类型。当前的 `IntervalUnits` 使用字符串值；如果自己的模型是数值枚举，映射应使用模型实际传入的类型。
2. **声明映射并登记。** 在本服务 `biztext/enums/<模块>.go` 用 `messages.NewEnumLabels` 建立“业务值 → 文案 Key”映射。在同目录 `catalog.go` 的 `Definitions()` 中将它的 `.Definitions()` 交给 `messages.CollectEnumDefinitions`。当前实例中 `string(Interval_unit_enum.HOUR)` 映射到 `config.alarm.interval_unit.hour`。[映射](../internal/das-config-server/biztext/enums/unit.go) · [汇总](../internal/das-config-server/biztext/enums/catalog.go)
3. **补两份资源。** 在 `biztext/resources/zh-CN/enums/unit.json` 将这个 Key 配为 `"小时"`，在 `biztext/resources/en/enums/unit.json` 配为 `"Hours"`。两份 JSON 的键相同。[中文](../internal/das-config-server/biztext/resources/zh-CN/enums/unit.json) · [英文](../internal/das-config-server/biztext/resources/en/enums/unit.json)
4. **在组装展示字段处调用。** 以下是已有列表调用的核心逻辑。若枚举已知，赋值给标签字段；若为历史未知值，该列表保留字段原有值。渲染错误交给调用方处理。[实际调用](../internal/das-config-server/service/intelligent_alarm_rule_service.go)

```go
label, found, err := enumtext.IntervalUnits.Label(rule.IntervalUnit, businesslang.Current())
if err != nil {
    return nil, 0, fmt.Errorf("render alarm interval unit label: %w", err)
}
if found {
    rule.IntervalUnitDesc = label
}
```

**如何验收。** 用同一条 `IntervalUnit = "HOUR"` 的规则，在两种部署下查列表，分别得到“小时”和“Hours”。再用一个未知值检查旧数据兼容。如果一句话里还需要这个单位，先取出 `label`，再把它作为下一节业务模板的参数。

## ③ 业务拼接：定义整句模板，再传入业务值

当前分支已有“发生次数”的实现。服务声明 `ZoneErrorOccurrences`，调用时传 `map[string]any{"Count": 3}`。同一份数据按中文模板 `{{.Count}}次` 得到 `3次`，按英文模板 `Count: {{.Count}}` 得到 `Count: 3`。标点、空格及参数顺序都由各自语言的模板表达。[定义](../internal/das-config-server/biztext/business/alarm.go) · [实际调用](../internal/das-config-server/service/radio_area_error_service.go)

### 跟做：生成设备点位名和重名后缀

以下是按截图编写的**新增模块示例**。这三个设备 Key 需要由接入的模块新增。下面以 Config 为例，其他服务按自己的资源命名空间命名。

**第一步，定义业务 Key。** 在 `biztext/business/equipment.go` 中按本服务现有包名定义：

```go
package businesstext

import "git.utapp.cn/das-go/internal/pkg/messages"

const (
    EquipmentSwitchPosition messages.Key = "config.equipment.point.switch_pos"
    EquipmentPointName      messages.Key = "config.equipment.point.name"
    EquipmentDuplicateName  messages.Key = "config.equipment.name.duplicate"
)

var equipmentDefinitions = []messages.BusinessDefinition{
    {Key: EquipmentSwitchPosition},
    {Key: EquipmentPointName},
    {Key: EquipmentDuplicateName},
}
```

在 `biztext/business/catalog.go` 的 `Definitions()` 里将 `equipmentDefinitions` 加入现有 `slices.Concat(...)` 的参数。服务启动时会通过这个函数收集新增定义。[现有登记位置](../internal/das-config-server/biztext/business/catalog.go)

**第二步，写双语 JSON。** 新建 `biztext/resources/zh-CN/business/equipment.json`：

```json
{
  "config.equipment.point.switch_pos": "状态",
  "config.equipment.point.name": "{{.EquipmentName}}_{{.PointLabel}}",
  "config.equipment.name.duplicate": "{{.Name}}_重名设备_{{.Index}}"
}
```

新建 `biztext/resources/en/business/equipment.json`：

```json
{
  "config.equipment.point.switch_pos": "Status",
  "config.equipment.point.name": "{{.EquipmentName}}_{{.PointLabel}}",
  "config.equipment.name.duplicate": "{{.Name}}_Duplicate_{{.Index}}"
}
```

**第三步，在原来拼名字的位置调用。** `{{.EquipmentName}}` 从参数表的 `EquipmentName` 取值，大小写也要相同。设备名使用台账值，点位标签由第一条 Key 生成。下面的函数可以放在使用该名称的服务包，导入本服务的 `biztext/business`（别名 `businesstext`）以及公共的 `messages`、`businesslang` 和标准库 `fmt`。

```go
func equipmentPointName(deviceName string) (string, error) {
    lang := businesslang.Current()
    render := func(key messages.Key, params map[string]any) (string, error) {
        text, found, err := messages.RenderBusiness(key, lang, params)
        if err != nil {
            return "", err
        }
        if !found {
            return "", fmt.Errorf("missing business template %s", key)
        }
        return text, nil
    }
    label, err := render(businesstext.EquipmentSwitchPosition, nil)
    if err != nil {
        return "", err
    }
    return render(businesstext.EquipmentPointName, map[string]any{
        "EquipmentName": deviceName,
        "PointLabel":    label,
    })
}
```

| 调用时传入的值 | 中文部署 | 英文部署 |
| --- | --- | --- |
| 点位名，`deviceName = "SW-101"` | `SW-101_状态` | `SW-101_Status` |
| 重名分支，调用 `EquipmentDuplicateName`，参数 `Name = "SW-101"`、`Index = 2` | `SW-101_重名设备_2` | `SW-101_Duplicate_2` |

**第四步，确认生成时机。** 若需求只涉及列表展示，在组装 DTO 时生成。若产品要求名称在创建设备时落库，就在创建分支生成一次并保存；之后切换部署语言不会重写已有名称。重名检测继续使用该功能原有的业务条件，模板只负责生成已判定重名后的名称。

## ④ 错误码：用数字标识失败原因，由响应出口选语言

以历史查询缺少起止时间为例。数字 `200610` 表示同一个失败原因，请求语言决定返回的提示。下面是该接口已有的实现，可用来对照自己服务的响应契约。

1. **选择编号并登记。** 先查本服务的 `errcode/definitions.go` 是否已有同义错误。新增时使用本服务可用的编号，声明常量，在同文件的定义列表登记 `Code`、`Owner` 和 `HTTPStatus`。例如 `HistoryErrTimeRangeRequired = 200610` 对应 `Owner: "das-config-server", HTTPStatus: 400`。若提示带参数，在定义的 `Params` 声明名字和类型，并在调用时通过 `bizerr.Params` 传入同名值。[错误定义](../internal/das-config-server/errcode/definitions.go)
2. **按数字写双语提示。** 在 `errcode/resources/zh-CN.json` 中写 `"200610": "开始时间和结束时间不能为空。"`，在 `en.json` 中写 `"200610": "Start time and end time are required."`。本服务的 `errcode.MustLoad()` 会将定义和两份资源一起注册。[注册及构造函数](../internal/das-config-server/errcode/catalog.go)
3. **接到真实失败分支。** 该接口发现起止时间缺失后，按已有协议创建错误并交给 YFK 响应函数。已有底层异常并需保留原因时用本服务的 `errcode.Wrap`。业务码定义中的 HTTP 状态和调用处的响应策略都要核对。[历史查询入口](../internal/das-config-server/controller/history_alarm_controller.go)

```go
err := configerr.New(configerr.HistoryErrTimeRangeRequired,
    bizerr.ResponsePolicy{HTTPStatus: http.StatusBadRequest, Success: true})
response.WriteYfkResponse(c, err, nil)
```

**验证时发两次同一个错误请求。** 在已运行的 Config 服务上调用 `GET /alarm/history/page`，省略起止时间。分别带请求头 `lang: zh-CN` 和 `lang: en`。这两次应同为 HTTP 400、业务码 `200610`，`msg` 分别匹配两份资源。这里的 `success: true` 来自该旧接口已有策略，给其他模块接入时按目标接口原有约定填写。不同响应适配器使用的字段名也应以目标接口为准。[公共响应层](../internal/pkg/response)

## ⑤ 基础数据 SQL：按数据源、方言和部署语言选脚本

以固有标识牌为例。这里的名称在初始化时就写入业务表。列表从数据库读 `type_name`，因此排查名称语言时要查数据库里的实际值。

**第一步，找数据归属。** Config 的标识牌在 `config` 数据源；采集基础数据使用 `acq`。读取配置中该项的 `database-type` 和 `sql-migrate`，结合 `i18n.default-source-lang` 定位目录。举例：`config + mysql + en` 对应 `internal/das-config-server/migrations/config/mysql/en/`。[脚本选择](../internal/das-config-server/alarm_seed_startup.go)

**第二步，在对应方言和语言目录编写脚本。** 已有例子是 `V1.0.3__固有标识牌插入.sql`。下表是同一条 INSERT 的部分字段，实际脚本还包含控制标志等列。[中文 SQL](../internal/das-config-server/migrations/config/mysql/zh-CN/V1.0.3__固有标识牌插入.sql) · [英文 SQL](../internal/das-config-server/migrations/config/mysql/en/V1.0.3__固有标识牌插入.sql)

| 字段 | 中文脚本 | 英文脚本 |
| --- | --- | --- |
| `mrid` | `2008063458729832448` | `2008063458729832448` |
| `type_code` | `JINGGAO` | `JINGGAO` |
| `type_name` | 警告牌 | Warning tag |
| `fallback_custom_msg` | 警告 | Warning |

开发新版本时，先核对当前数据源已发布的最大版本号，再新增版本脚本。公共基础数据覆盖 MySQL、DM8、SQLite 时，分别在三个方言目录下提供同版本的中文和英文脚本。逐列核对 ID、业务编码、引用关系、控制标志和字段类型。老版本已经执行过的库通过新增版本升级。若改的是初始化基线，还要核对服务的 `seedBaselines` 与对应版本的表清单。

**第三步，在测试库走服务正常启动流程。** Config 对 `config` 和 `acq` 分别准备语言绑定，按配置执行结构迁移与版本化 SQL，完成后校验绑定。空库初始化需要允许执行 SQL 迁移。若已有库绑定中文而服务改成英文，先核对绑定和升级方案；只改 YAML 不能把存量中文行改成英文。[迁移入口](../internal/das-config-server/app.go) · [语言绑定与校验](../internal/pkg/seedinit/guard.go)

**第四步，核对语言、版本和业务行。** 下面是 MySQL 测试库中的只读查询示例。用两个独立测试库分别启动中文和英文部署。先核对空库初始化，再用上一版测试库验证新增版本，最后按相同配置重启并复查行数。

```sql
SELECT source, language, state FROM seed_database_language;
SELECT * FROM schema_migrations;
SELECT mrid, type_code, type_name, fallback_custom_msg
FROM t_base_tag
WHERE type_code = 'JINGGAO';
```

业务行应与上表对应，重启后同一标识牌仍是一条记录。SQL 语法、标识符大小写和字段长度要用实际支持的数据库验证。

## 遇到问题先查哪里

| 现象 | 最短排查路径 |
| --- | --- |
| 已经加了英文 JSON，页面仍显示中文 | 找页面取的字段 → 定位赋值代码 → 确认调用了 `Label` 或 `RenderBusiness` → 查看当前部署语言及是否使用外部资源包。 |
| 已知枚举得到 `found == false` | 对比模型实际值与映射键的类型、大小写，再检查该组映射是否已加入 `Definitions()`。 |
| 模板缺参数或渲染报错 | 对照中英文模板的 `{{.参数名}}` 和 Go 参数表，逐个核对拼写、大小写及传入值。 |
| HTTP 提示语言正确，业务标签仍用部署语言 | 分别核对固定错误的请求头和业务代码读取的 `businesslang.Current()`，按产品约定验证各字段。 |
| 修改 SQL 或更换部署语言，基础名称仍是旧值 | 核对实际连接的库、绑定语言、已执行版本及业务行。对已发布库验证新增升级脚本。 |
