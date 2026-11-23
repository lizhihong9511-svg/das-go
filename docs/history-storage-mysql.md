# MySQL 历史存储配置

历史存储后端由 `datasource` 中历史数据源的 `database-type` 选择：`mysql`、`dm8`、`sqlite`。数据库连接参数仍放在 `datasource`，分表和保留策略放在顶层 `history-storage`。`scheduled-tasks.storage-task` 控制历史点定时入库，`scheduled-tasks.create-shard-table-job` 负责预建未来分区和清理完全过期分区。

旧版本历史 Store 仅接入 DM 和 SQLite，因此即使通用数据源成功连接 MySQL，仍会在初始化历史 Store 时报告 `使用不支持的数据库类型 "mysql"`。需要使用包含 MySQL 历史 Store 适配的新构建；仅添加 YAML 不能修复旧镜像。

## 现有配置需要补充的内容

用户提供的配置已定义 `history` MySQL 数据源并开启 `storage-task`，但没有 `history-storage`，同时关闭了 `create-shard-table-job`。缺省时选择 `history` 数据源，历史分区清理关闭、保留月数为 24，因此日志显示 `enabled=false, months=24`。`clear-data-job` 清理告警/操作历史，与历史点分区清理不同。

以下示例明确开启保留 24 个月、每天 02:00 维护。将字段合并到现有同名配置段，保留 `config`、`acq` 等其他数据源以及其他定时任务；不要新增重复的顶层 YAML 键。

```yaml
datasource:
  # 此处保留 config、acq 等原有数据源。
  - name: history
    database-type: mysql
    database: data_server
    host: ${MYSQL_HOST}:${MYSQL_PORT:3306}
    username: ${MYSQL_USERNAME}
    password: ${MYSQL_PASSWORD}
    max-idle-connections: 100
    max-open-connections: 100
    max-connection-life-time: 30m
    log-level: 2
    auto-migrate: false

history-storage:
  datasource-name: history
  retention:
    enabled: true
    months: 24
  mysql:
    table-prefix: record_
    start-date: "2024-04-18"
    interval-days: 3
    precreate-days: 90

scheduled-tasks:
  enabled: true
  storage-task:
    enabled: true
    datasource-name: history
    redis-name: DB0
    # 保留现有性能参数。
  create-shard-table-job:
    enabled: true
    cron: "0 0 2 * * *"
```

`start-date` 是分表日期计算的基准，`interval-days` 是每张表覆盖的天数，二者与 `table-prefix` 必须沿用已有 MySQL 库的规则。上例沿用所提供旧配置中的 `record_`、`2024-04-18`、3 天，并非要求所有站点使用同一基准。修改这些规则会改变相同时间戳对应的分表，导致已有数据查询不到。

为兼容未迁移的配置，新的 `history-storage.mysql` 三个对应字段缺省时会从旧 `scheduled-tasks.create-shard-table-job.table-prefix/start-date/interval-days` 读取；若旧 `table-prefix` 也为空而填写了 `logic-table`，则沿用 `logic-table` 加下划线的旧前缀规则。显式填写的新字段优先。若旧任务指向其他数据源，则不会套用其规则。`range-years` 不再控制预建范围，改用 `history-storage.mysql.precreate-days`，默认提前 90 天。

## 清理行为

代码缺省不启用清理。必须同时开启 `scheduled-tasks.enabled`、`scheduled-tasks.create-shard-table-job.enabled` 和 `history-storage.retention.enabled` 才会定时清理。配置修改后重启服务生效，启动初始化不执行过期清理。

MySQL/DM 清理整张完全过期的历史分表；SQLite 清理整个完全过期的季度库文件。跨越保留边界的分区整体保留，因此实际保留时间可能略长于配置月数。MySQL 清理仅接受与当前表前缀、日期格式和分表周期匹配的表；业务库内其他表不属于该清理范围。

如果只希望恢复 MySQL 入库，可保持 `retention.enabled: false`，不需要同时开启删除。若希望预建未来分表，可以独立开启 `create-shard-table-job`。

DM 与 SQLite 的连接配置及各自 `history-storage.dm`、`history-storage.sqlite` 参数保持原有含义，不使用 `history-storage.mysql` 参数。
