-- DM8：配置数据源中的历史告警值由 INT 改为 DOUBLE。
-- 执行前核对当前模式为目标配置库，安排同库服务统一更新，备份并选择变更窗口。
-- 本脚本不放入服务自动迁移目录；现有服务不会因构建或重启而执行它。
-- 该 DDL 可能锁表，不应依赖事务 ROLLBACK 撤销。

-- 1. 只读确认目标模式和原字段类型。
SELECT SYS_CONTEXT('USERENV', 'CURRENT_SCHEMA') AS "current_schema" FROM DUAL;
SELECT OWNER, TABLE_NAME, COLUMN_NAME, DATA_TYPE, DATA_PRECISION, DATA_SCALE
FROM ALL_TAB_COLUMNS
WHERE OWNER = SYS_CONTEXT('USERENV', 'CURRENT_SCHEMA')
  AND TABLE_NAME = 't_history_alarm'
  AND COLUMN_NAME = 'value';

-- 2. 仅在上一步确认目标字段为 INT 后执行；已有 INT 值可由 DOUBLE 精确表示。
ALTER TABLE "t_history_alarm" MODIFY ("value" DOUBLE);

-- 3. 只读复核字段类型已变为 DOUBLE。
SELECT OWNER, TABLE_NAME, COLUMN_NAME, DATA_TYPE, DATA_PRECISION, DATA_SCALE
FROM ALL_TAB_COLUMNS
WHERE OWNER = SYS_CONTEXT('USERENV', 'CURRENT_SCHEMA')
  AND TABLE_NAME = 't_history_alarm'
  AND COLUMN_NAME = 'value';
