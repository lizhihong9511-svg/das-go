package history_task

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/api/history"
	"git.utapp.cn/das-go/internal/das-config-server/constant"
	"git.utapp.cn/das-go/internal/das-config-server/enums/mrid_type_enum"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_record"
	"git.utapp.cn/das-go/internal/das-config-server/store/constant_cache"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/bwmarrin/snowflake"
	"github.com/redis/go-redis/v9"
	"github.com/robfig/cron/v3"
	"gorm.io/gorm"
)

// 全局雪花节点（机器ID=1）
var snowflakeNode *snowflake.Node

func init() {
	var err error
	snowflakeNode, err = snowflake.NewNode(1)
	if err != nil {
		panic(fmt.Sprintf("初始化雪花算法失败: %v", err))
	}
}

// StorageTask 存储任务
type StorageTask struct {
	manager          *StorageManager
	redisClient      *redis.Client
	dbDatasourceName string     // 数据库实例名称
	cronScheduler    *cron.Cron // cron 调度器
	enable           bool       // 是否启用定时任务
}

// NewStorageTask 创建 StorageTask 实例
func NewStorageTask(manager *StorageManager, redisClient *redis.Client, dbDatasourceName string, enable bool) *StorageTask {
	return &StorageTask{
		manager:          manager,
		redisClient:      redisClient,
		dbDatasourceName: dbDatasourceName,
		cronScheduler:    cron.New(cron.WithSeconds()),
		enable:           enable,
	}
}

// initTask 初始化定时任务
func (s *StorageTask) initTask(ctx context.Context) {
	log.Info("初始化存储分钟级数据的定时任务")

	savePeriodMap := s.manager.GetSavePeriodMap()
	if len(savePeriodMap) == 0 {
		log.Warn("savePeriodMap为空，跳过任务初始化")
		return
	}

	for saveTime, dataMap := range savePeriodMap {
		if dataMap == nil {
			continue
		}

		ycList := dataMap.YcList
		calcList := dataMap.CalcList
		staticsList := dataMap.StaticsList

		// 三类数据都为空则跳过
		if len(ycList) == 0 && len(calcList) == 0 && len(staticsList) == 0 {
			continue
		}

		saveTimeStr := fmt.Sprintf("%d", saveTime)
		cronExpr := ParseCronExpression(int(saveTime))
		if cronExpr == "" {
			log.Warnf("无效的保存周期: %d 分钟", saveTime)
			continue
		}

		taskName := "save_period_task_" + saveTimeStr

		log.Infof("注册存储任务: %s (cron: %s, 数据量: YC=%d, Calc=%d, Statics=%d)",
			taskName, cronExpr, len(ycList), len(calcList), len(staticsList))

		// 接入 cron 调度器（对应 Java CronUtil.schedule）
		ycListCopy := ycList
		calcListCopy := calcList
		staticsListCopy := staticsList
		s.cronScheduler.AddFunc(cronExpr, func() {
			ctx := context.Background()
			if len(ycListCopy) > 0 {
				s.doTask(ctx, ycListCopy, mrid_type_enum.YC.GetCode(), saveTimeStr)
			}
			if len(calcListCopy) > 0 {
				s.doTask(ctx, calcListCopy, mrid_type_enum.LOGICAL_COMPUTE.GetCode(), saveTimeStr)
			}
			if len(staticsListCopy) > 0 {
				s.doTask(ctx, staticsListCopy, mrid_type_enum.TJ.GetCode(), saveTimeStr)
			}
		})
	}

	// 启动 cron 调度器（对应 Java CronUtil.start）
	s.cronScheduler.Start()
	log.Infof("定时任务初始化完成，共注册 %d 个任务", len(s.cronScheduler.Entries()))
}

// restartTask 重启任务
func (s *StorageTask) restartTask(ctx context.Context) error {
	log.Info("重启存储任务")

	// 1. 清空配置
	s.manager.Clear()

	// 2. 重新加载配置
	reloadFunc := BuildReloadFunc(ctx, s.redisClient, s.manager)
	if err := reloadFunc(); err != nil {
		return err
	}

	// 3. 停止 cron 调度器（如果正在运行）
	if s.cronScheduler != nil && len(s.cronScheduler.Entries()) > 0 {
		s.cronScheduler.Stop()
		s.cronScheduler = cron.New(cron.WithSeconds())
	}

	// 4. 根据 enable 决定是否启动任务
	if s.enable {
		s.initTask(ctx)
	} else {
		log.Info("save-task.enable=false,不启动存储分钟级数据的定时任务")
	}

	return nil
}

// RestartTask 公开的重启任务方法（供外部调用）
func (s *StorageTask) RestartTask(ctx context.Context) error {
	return s.restartTask(ctx)
}

// doTask 执行任务主方法
// 参数 cfgList: 配置列表
// 参数 code: 数据类型（YC/CALCULATION/STATICS）
// 参数 saveTime: 保存周期（分钟）
func (s *StorageTask) doTask(ctx context.Context, cfgList map[string]*StorageData, code string, saveTime string) {
	if len(cfgList) == 0 {
		return
	}

	// 提取 mrid 列表
	originalMrids := make([]string, 0, len(cfgList))
	for mrid, cfg := range cfgList {
		if cfg == nil || mrid == "" || cfg.StationMrid == "" {
			continue
		}
		originalMrids = append(originalMrids, mrid)
	}
	if len(originalMrids) == 0 {
		return
	}

	taskStart := time.Now()
	log.Infof("开始执行存储任务: code=%s, saveTime=%s, 数据量=%d", code, saveTime, len(originalMrids))

	// 统一时间戳
	now := time.Now()
	baseTimeStamp := now.UnixMilli()

	// 从缓存获取表名（只查一次）
	tableName := s.getTableNameFromCache(baseTimeStamp)
	if tableName == "" {
		log.Errorf("未找到对应的分表 reportTime=%d", baseTimeStamp)
		return
	}

	// 配置参数
	const redisBatchSize = 4096     // Redis 每次读取的 key 数量
	const dbCommitThreshold = 20000 // 数据库事务阈值（攒够 2 万条触发一次 DB 事务）

	// 预分配 Buffer，循环复用
	recordBuffer := make([]t_record.TRecord, 0, dbCommitThreshold+redisBatchSize)

	// 统计信息
	totalInserted := int64(0)  // 总插入数
	totalRedisKeys := int64(0) // 总读取 Redis key 数

	// 开始遍历所有 mrid
	for i := 0; i < len(originalMrids); i += redisBatchSize {
		end := i + redisBatchSize
		if end > len(originalMrids) {
			end = len(originalMrids)
		}

		batchMrids := originalMrids[i:end]

		// 1. 批量读取 Redis
		pipe := s.redisClient.Pipeline()
		cmds := make(map[string]*redis.MapStringStringCmd, len(batchMrids))
		for _, mrid := range batchMrids {
			var redisKey string
			switch code {
			case mrid_type_enum.YC.GetCode():
				redisKey = constant.T_DT_YC + mrid
			case mrid_type_enum.LOGICAL_COMPUTE.GetCode():
				redisKey = constant.T_DT_CALC + mrid
			case mrid_type_enum.TJ.GetCode():
				redisKey = constant.T_DT_STATISTICS + mrid
			}
			cmds[mrid] = pipe.HGetAll(ctx, redisKey)
		}

		if _, err := pipe.Exec(ctx); err != nil {
			log.Warnf("Pipeline执行失败，跳过此批 Redis 读取: %v", err)
			continue
		}
		totalRedisKeys += int64(len(batchMrids))

		// 2. 解析 Redis 结果并写入本地 Buffer
		for _, mrid := range batchMrids {
			cfg := cfgList[mrid]
			if cfg == nil {
				continue
			}

			result, err := cmds[mrid].Result()
			if err != nil || len(result) == 0 {
				continue
			}

			// 检查质量码
			if qualityStr, exists := result["quality"]; exists && qualityStr != "" {
				if quality, err := strconv.Atoi(qualityStr); err == nil && quality != 1 {
					continue
				}
			}

			// 解析value
			if valueStr, exists := result["value"]; exists && valueStr != "" {
				value, err := strconv.ParseFloat(valueStr, 64)
				if err != nil {
					continue
				}

				// 保留2位小数
				value = math.Floor(value*100) / 100

				// 直接追加到复用的内存 Buffer 中
				recordBuffer = append(recordBuffer, t_record.TRecord{
					RecordID:   snowflakeNode.Generate().Int64(),
					No:         mrid,
					Station:    cfg.StationMrid,
					Prop:       code,
					ReportTime: baseTimeStamp,
					Value:      &value,
				})
			}
		}

		// 判断 Buffer 是否达到刷盘阈值
		if len(recordBuffer) >= dbCommitThreshold {
			if err := s.batchInsert(ctx, tableName, recordBuffer); err != nil {
				log.Errorf("局部事务批次 (大小: %d) 存储表 %s 失败: %v", len(recordBuffer), tableName, err)
			} else {
				totalInserted += int64(len(recordBuffer))
			}
			// 清空 Buffer，但保留底层容量！内存不回收，下一批继续用这块内存
			recordBuffer = recordBuffer[:0]
		}
	}

	// 4. 收尾工作：循环结束后，Buffer 里可能还有零头，全部刷入数据库
	if len(recordBuffer) > 0 {
		if err := s.batchInsert(ctx, tableName, recordBuffer); err != nil {
			log.Errorf("尾部批次存储表 %s 失败: %v", tableName, err)
		} else {
			totalInserted += int64(len(recordBuffer))
		}
	}

	totalDuration := time.Since(taskStart)
	log.Infof("存储任务完成: code=%s, saveTime=%s, Redis读取量=%d, 成功入库量=%d, 总耗时=%v, 平均每秒=%.0f 条",
		code, saveTime, totalRedisKeys, totalInserted, totalDuration, float64(totalInserted)/totalDuration.Seconds())

}

// setValue 从 Redis 读取实时值（对应 Java setValue）
func (s *StorageTask) setValue(ctx context.Context, mrid string, code string, record *t_record.TRecord) (*float64, error) {
	// 构建 Redis Key
	var redisKey string
	switch code {
	case mrid_type_enum.YC.GetCode():
		redisKey = constant.T_DT_YC + mrid
	case mrid_type_enum.LOGICAL_COMPUTE.GetCode():
		redisKey = constant.T_DT_CALC + mrid
	case mrid_type_enum.TJ.GetCode():
		redisKey = constant.T_DT_STATISTICS + mrid
	default:
		return nil, nil
	}

	// 从 Redis 读取 Hash 数据并反序列化为 DtYc
	var dtYc history.DtYc
	result, err := s.redisClient.HGetAll(ctx, redisKey).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil // Key 不存在
		}
		return nil, err
	}

	if len(result) == 0 {
		return nil, nil
	}

	// 解析 quality（优化：使用 strconv 替代 fmt.Sscanf，提升性能）
	if qualityStr, exists := result["quality"]; exists && qualityStr != "" {
		if quality, err := strconv.ParseInt(qualityStr, 10, 64); err == nil {
			q := int(quality)
			dtYc.Quality = &q
		}
	}

	// 检查质量码（quality == 1 表示数据有效）
	if dtYc.Quality == nil || *dtYc.Quality != 1 {
		return nil, nil
	}

	// 解析 value
	if valueStr, exists := result["value"]; exists && valueStr != "" {
		value, err := strconv.ParseFloat(valueStr, 64)
		if err != nil {
			log.Warnf("解析 value 失败 mrid=%s, value=%s: %v", mrid, valueStr, err)
			return nil, nil
		}

		// 保留2位小数（对应 Java NumberUtil.roundDown）
		value = math.Floor(value*100) / 100

		dtYc.Value = &value
	}

	if dtYc.Value == nil {
		return nil, nil
	}

	// 写入 record（对应 Java po.setValue(value)）
	record.Value = dtYc.Value

	return dtYc.Value, nil
}

// saveTimeStr 将 int64 转换为字符串
func saveTimeStr(t int64) string {
	return string(rune('0' + t))
}

// getTableNameFromCache 从缓存获取表名
func (s *StorageTask) getTableNameFromCache(reportTime int64) string {
	// 将毫秒时间戳转换为 time.Time
	reportTimeMs := time.UnixMilli(reportTime)

	// 从缓存获取所有表名
	tables := constant_cache.GetHistoryTableCache().GetTables()
	if len(tables) == 0 {
		log.Warn("历史表缓存为空")
		return ""
	}

	// 从当前日期开始，向前查找 3 天（因为 3 天一张表，最多查 3 次一定能找到）
	for i := 0; i < 3; i++ {
		checkDate := reportTimeMs.AddDate(0, 0, -i)
		tableName := fmt.Sprintf("record_%s", checkDate.Format("20060102"))

		// 在缓存中查找 表数量不多直接缓存遍历就好，
		//后续如果速度有影响 遍历map
		for _, table := range tables {
			if table == tableName {
				return table
			}
		}
	}

	// 如果 3 天都没找到，说明表可能不存在
	log.Errorf("缓存中未找到 reportTime=%d 对应的分表", reportTime)
	return ""
}

// batchInsert 批量插入记录到分表（安全、原子、具备链路超时控制）
func (s *StorageTask) batchInsert(ctx context.Context, tableName string, records []t_record.TRecord) error {
	if len(records) == 0 {
		return nil
	}

	insertStart := time.Now()

	// 获取数据库实例
	gormDB, err := datasource.GetDataSourceManager().GetInstance(s.dbDatasourceName)
	if err != nil {
		return fmt.Errorf("获取数据库实例 [%s] 失败: %w", s.dbDatasourceName, err)
	}

	// 关键优化：使用 GORM 的 Transaction 闭包机制
	// 优势：自动处理 Commit/Rollback、自动处理 panic、避免连接泄漏
	// 加上 WithContext(ctx)，让整个事务生命周期受 ctx 的超时/取消控制
	err = gormDB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {

		// 批量插入（分批避免达梦参数超限）
		// 禁用钩子 + 开启预编译语句（等价于 JDBC 的 addBatch/executeBatch）
		if err := tx.Session(&gorm.Session{
			SkipHooks:   true, // 禁用钩子，提升性能
			PrepareStmt: true, // 开启预编译，等价于 JDBC addBatch
		}).Table(tableName).CreateInBatches(&records, 500).Error; err != nil {
			// 返回 error，GORM 会自动 Rollback
			return fmt.Errorf("批量插入到表 %s 失败: %w", tableName, err)
		}

		// 返回 nil，GORM 会自动 Commit
		return nil
	})

	if err != nil {
		// Transaction 闭包返回的错误（已自动 Rollback）
		return err
	}

	insertDuration := time.Since(insertStart)
	log.Infof("批量插入 %d 条记录到表 %s 成功，总耗时: %v", len(records), tableName, insertDuration)
	return nil
}
