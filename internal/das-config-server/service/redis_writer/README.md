# 表版本同步 - 步骤二实现说明

## 概述

步骤二实现了**全量同步表数据到Redis**的核心逻辑,参考C++的`RT_Writer`架构,使用**工厂模式 + 注册表模式**实现。

## 架构设计

### 1. 核心组件

#### 1.1 BaseWriter (基础写入器)
- 文件: `base_writer.go`
- 职责: 提供Redis操作的通用方法
- 核心方法:
  - `deleteOldKeys()`: 删除Redis旧数据
  - `writeDataToRedis()`: 批量写入数据到Redis(每10000条刷新一次)
  - `flushToRedis()`: 将批量数据刷新到Redis(带重试机制,最多10次)
  - `updateSecondIndex()`: 更新二级索引(keys_前缀)
  - `querySecondIndex()`: 查询二级索引

#### 1.2 SimpleConfigWriter (简单配置表写入器)
- 文件: `simple_config_writer.go`
- 职责: 实现简单配置表的全量同步逻辑
- 适用场景: 没有关联实时点,全量先删后写入的表
- 核心逻辑:
  ```
  1. 删除Redis旧数据 (keys: tableName:*)
  2. 从数据库全量读取数据
  3. 批量写入Redis (每10000条刷新一次)
  ```

#### 1.3 RealTimeWriter (关联实时数据Writer基类)
- 文件: `real_time_writer.go`
- 职责: 实现关联实时数据表的通用同步逻辑
- 适用场景: 配置表+实时数据表需要同步的表(遥测、遥信、遥脉、设备、计算点、统计点)
- 核心逻辑:
  ```
  1. 删除配置表旧数据(优先从二级索引)
  2. 全量写入新配置数据,收集所有key
  3. 更新配置表二级索引
  4. 同步实时数据表:
     a. 获取现有实时数据key(优先从二级索引)
     b. 遍历现有key,删除配置中不存在的
     c. 处理所有配置中的mrid:
        - 已存在的点: 只补缺失字段,不覆盖已有值
        - 新增的点: 初始化完整数据结构
     d. 批量写入(每5000条刷新)
     e. 删除残留实时数据
     f. 更新实时数据二级索引
  ```

#### 1.4 WriterRegistry (Writer注册表)
- 职责: 管理所有表的Writer实例
- 核心方法:
  - `Register()`: 注册Writer
  - `GetWriter()`: 获取指定表的Writer
  - `ListTables()`: 列出所有已注册的表

### 2. 已注册的Writer表(共53个)

#### 关联实时数据的表 (6个)
| 配置表 | 实时数据表 | Writer文件 | 二级索引 |
|--------|-----------|-----------|---------|
| t_scada_yc | t_dt_yc | t_scada_yc_writer.go | keys_t_scada_yc, keys_t_dt_yc |
| t_scada_yx | t_dt_yx | t_scada_yx_writer.go | keys_t_scada_yx, keys_t_dt_yx |
| t_scada_dd | t_dt_dd | t_scada_dd_writer.go | 无 |
| t_base_equipment | t_dt_equipment | t_base_equipment_writer.go | keys_t_base_equipment, keys_t_dt_equipment |
| t_calculation | t_dt_calc | t_calculation_writer.go | 无 |
| t_statistics_cfg | t_dt_statistics | t_statistics_cfg_writer.go | 无 |

#### 基础配置表 (11个)
- t_base_bay
- t_base_equipment_attribute
- t_base_equipment_class (主键: id)
- t_base_equipment_type (主键: id)
- t_base_mrid_type (主键: id)
- t_base_profession_type (主键: id)
- t_base_region
- t_base_station
- t_base_station_type (主键: id)
- t_base_subregion
- t_base_voltage_base (主键: id)
- t_base_voltage_level

#### SCADA配置表 (6个)
- t_scada_yx_type (主键: id)
- t_scada_yc_type (主键: id)
- t_scada_yk_type (主键: id)
- t_scada_set
- t_scada_set_type (主键: id)
- t_scada_tag (主键: id)

#### 告警配置表 (5个)
- t_base_alarm_type (主键: id)
- t_base_alarm_level (主键: id)
- t_base_alarm_category (主键: id)
- t_calculation_yc_alarm
- t_calculation_yx_alarm

#### 词表和系统配置 (3个)
- t_scada_yc_glossary (主键: id)
- t_sys_setting (主键: id)
- t_statistics_cfg_default (主键: id)

#### 电池和多状态配置 (4个)
- t_battery_setting
- t_scada_multi_state_yx
- t_scada_multi_state_yx_alarm
- t_scada_two_yx
- t_scada_two_yk

#### 电网拓扑 (5个)
- t_base_line
- t_base_node
- t_base_power_area
- t_base_power_grid
- t_base_power_grid_unit

#### 用户和设备 (6个)
- t_base_electricity_user
- t_base_ac_line_section
- t_base_feeder
- t_base_radio_area
- t_base_equipment_smalltype (主键: id)
- t_base_equipment_area

#### 告警和实时数据 (4个)
- t_scada_yc_alarm
- t_scada_fw
- t_scada_yx_alarm
- t_scada_yk

## Redis数据结构

### 三层Redis结构

```
第一层: tableName:primaryKeyValue (Hash)
  例: t_base_station:STATION001
  
第二层: Hash Field-Value对
  例: {
    "mrid": "STATION001",
    "name": "某变电站",
    "alias_name": "Station001",
    "station_type": "3",
    ...
  }

二级索引: keys_tableName (String, 分号分隔)
  例: keys_t_base_station = "t_base_station:STATION001;t_base_station:STATION002;..."
```

## 工作流程

### 全量同步流程

```
1. TableVersionSyncTask.Run() (每5秒执行)
   ↓
2. 读取t_sys_table表,对比版本
   ↓
3. 发现版本不一致且publish_flag > 0
   ↓
4. 调用fullSyncTable(tableName)
   ↓
5. 从WriterRegistry获取对应的Writer
   ↓
6. 调用Writer.OverWrite()
   ├─ 6.1 删除Redis旧数据 (deleteOldKeys)
   ├─ 6.2 从数据库读取所有数据 (loadAllFromDB)
   └─ 6.3 批量写入Redis (writeDataToRedis)
       ├─ 每10000条刷新一次
       ├─ 失败重试机制(最多10次,间隔1秒)
       └─ 更新进度日志
   ↓
7. 更新Redis版本为数据库版本
   ↓
8. 更新数据库publish_flag = 0
```

## 关键特性

### 1. 批量处理机制
- 每10000条数据刷新一次Redis
- 避免内存占用过大
- 提高写入效率

### 2. 失败重试机制
- 最大重试次数: 10次
- 重试间隔: 1秒
- 记录详细错误日志

### 3. 进度日志
```
表 t_base_station 开始写入 1234 条数据
表 t_base_station 已写入 10000/50000 条数据
表 t_base_station 已写入 20000/50000 条数据
...
表 t_base_station 写入完成,共 50000 条数据
```

### 4. 二级索引支持
- 格式: `keys_{tableName}`
- 值: 所有keys用分号分隔
- 用于快速查询表的所有数据

## 扩展新表

### 方法1: 在init_writers.go中注册(推荐)

```go
// 在InitSimpleConfigWriters函数中添加
registry.Register(factory.CreateWriter(
    "t_new_table",           // 表名
    &tnewtable.TNewTable{},  // 模型实例
    "mrid",                  // 主键字段名
))
```

### 方法2: 创建专用Writer类

如果表有特殊逻辑(如需要初始化实时数据表),可以创建专用Writer:

```go
type TNewTableWriter struct {
    *redis_writer.BaseWriter
}

func (w *TNewTableWriter) OverWrite(ctx context.Context) error {
    // 1. 删除旧数据
    w.deleteOldKeys(ctx, "t_new_table")
    
    // 2. 写入配置数据
    // ...
    
    // 3. 初始化实时数据表(如果需要)
    // ...
    
    // 4. 更新二级索引
    // ...
    
    return nil
}
```

## 配置说明

在`das-config.yaml`中配置:

```yaml
scheduled-tasks:
  table-version-sync-job:
    enabled: true               # 启用表版本同步任务
    cron: "0/5 * * * * *"       # 每5秒执行一次
    redis-name: DB0             # 使用的Redis实例名称
    table-name: t_sys_table     # Redis key前缀
```

## 日志示例

```
[INFO] 开始执行表版本同步任务...
[INFO] 共读取到 47 张表的版本信息
[INFO] 表 t_base_station 版本不一致: DB=125, Redis=120, publish_flag=1, 触发全量同步
[INFO] ========== 开始全量同步表: t_base_station ==========
[INFO] 表 t_base_station 发现 50000 条旧数据,开始删除
[INFO] 表 t_base_station 旧数据删除完成
[INFO] 表 t_base_station 从数据库读取到 50000 条数据
[INFO] 表 t_base_station 开始写入 50000 条数据
[INFO] 表 t_base_station 已写入 10000/50000 条数据
[INFO] 表 t_base_station 已写入 20000/50000 条数据
[INFO] 表 t_base_station 已写入 30000/50000 条数据
[INFO] 表 t_base_station 已写入 40000/50000 条数据
[INFO] 表 t_base_station 已写入 50000/50000 条数据
[INFO] 表 t_base_station 写入完成,共 50000 条数据
[INFO] ========== 表 t_base_station 全量同步完成 ==========
[INFO] ✓ 表 t_base_station 全量同步完成,已更新版本为 125
[INFO] 表版本同步任务执行完成,共同步 1 张表
```

## 注意事项

1. **主键字段名**: 确保在注册Writer时传入正确的主键字段名(mrid或id)
2. **内存控制**: 批量处理机制避免了一次性加载过多数据
3. **Redis重试**: 网络抖动时自动重试,提高可靠性
4. **增量同步**: 全量刷写期间会暂停增量同步(后续实现)
5. **二级索引**: 重要表建议维护二级索引,方便查询

## 下一步优化

1. **增量同步协调**: 全量刷写时暂停增量同步,完成后恢复
2. **实时数据初始化**: 对于遥测、遥信等表,初始化对应的实时数据表(t_dt_yc, t_dt_yx等)
3. **并发控制**: 支持多表并发同步
4. **性能优化**: 使用Pipeline批量写入Redis
5. **监控指标**: 添加同步成功率、耗时等监控指标
