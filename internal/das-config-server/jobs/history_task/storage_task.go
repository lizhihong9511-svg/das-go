package history_task

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/constant"
	"git.utapp.cn/das-go/internal/das-config-server/enums/mrid_type_enum"
	"git.utapp.cn/das-go/internal/das-config-server/options"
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
	manager       *StorageManager
	redisClient   *redis.Client
	cronScheduler *cron.Cron
	mu            sync.Mutex
	config        *options.StorageTaskConfig

	// 季度DB管理器（新增）
	quarterlyDBManager *datasource.QuarterlyDBManager

	// 任务级别控制：防止同类型任务堆积
	// 注意：这不是 SQLite 全局写锁，只是限制 YC/CALC/STATISTICS 各自同类型任务的并发
	ycWorkerPool      chan struct{} // YC 任务控制（容量=1）
	calcWorkerPool    chan struct{} // CALC 任务控制（容量=1）
	staticsWorkerPool chan struct{} // STATISTICS 任务控制（容量=1）

	// SQLite 全局写锁：保证所有类型、所有周期的 batchInsert 全局串行
	sqliteWriteSem chan struct{}
	stopped        bool
}

// NewStorageTask 创建 StorageTask 实例
func NewStorageTask(manager *StorageManager, redisClient *redis.Client, config *options.StorageTaskConfig) *StorageTask {
	// 填充默认值（防呆）
	if config != nil {
		config.FillDefaults()
	} else {
		// 如果配置为空，创建默认配置
		config = &options.StorageTaskConfig{}
		config.FillDefaults()
	}

	// 获取已初始化的全局季度DB管理器（程序启动时已由 InitFromViper 初始化）
	quarterlyDBManager := datasource.GetQuarterlyDBManager()
	if quarterlyDBManager == nil {
		log.Warn("季度DB管理器未初始化，尝试从 storage-task 配置初始化")

		// 备用方案：使用 storage-task 配置初始化
		quarterlyDBManager = datasource.NewQuarterlyDBManager(
			config.DatabaseDir,          // DB文件目录
			config.DatabasePrefix,       // DB文件名前缀
			config.DbPastYears,          // 加载过去N年
			config.DbFutureYears,        // 预创建未来N年
			config.DbMaxIdleConns,       // 最大空闲连接
			config.DbMaxOpenConns,       // 最大打开连接
			config.DbConnectionLifeTime, // 连接最大存活时间
			config.DbLogLevel,           // GORM日志级别
			config.DbAutoMigrate,        // 自动迁移表结构
		)

		if err := quarterlyDBManager.Init(); err != nil {
			log.Errorf("初始化季度DB管理器失败: %v", err)
		}

		// 注册到全局单例
		datasource.SetQuarterlyDBManager(quarterlyDBManager)
	} else {
		log.Info("✓ 使用已初始化的全局季度DB管理器")
	}

	// 注意：定时预创建任务由 create-shard-table-job 负责，不再在这里启动

	// 根据配置初始化 worker pool 容量
	// SQLite 不支持并发写入，所有类型的写入都必须串行化
	// 因此所有 pool 的容量都固定为 1
	ycWorkers := 1
	calcWorkers := 1
	staticsWorkers := 1

	log.Infof("[存储任务] SQLite 写入控制：YC=%d, CALC=%d, STATISTICS=%d (串行写入)",
		ycWorkers, calcWorkers, staticsWorkers)

	return &StorageTask{
		manager:            manager,
		redisClient:        redisClient,
		config:             config,
		quarterlyDBManager: quarterlyDBManager,
		ycWorkerPool:       make(chan struct{}, ycWorkers),      // YC 并发控制
		calcWorkerPool:     make(chan struct{}, calcWorkers),    // CALC 并发控制
		staticsWorkerPool:  make(chan struct{}, staticsWorkers), // STATISTICS 并发控制
		sqliteWriteSem:     make(chan struct{}, 1),              // SQLite 全局写锁
	}
}

// buildScheduler 根据候选配置构建调度器，但不立即启动。
func (s *StorageTask) buildScheduler(manager *StorageManager) (*cron.Cron, error) {
	log.Info("初始化存储秒级周期数据的定时任务")
	scheduler := cron.New(
		cron.WithSeconds(),
		cron.WithChain(
			cron.SkipIfStillRunning(cron.DefaultLogger),
		),
	)

	savePeriodMap := manager.GetSavePeriodMap()
	if len(savePeriodMap) == 0 {
		log.Warn("savePeriodMap为空，跳过任务初始化")
		return scheduler, nil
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
		// TODO: 测试用 - 按秒生成 cron 表达式（假设 saveTime 是秒）
		// 测试完成后，删除下面这行，取消注释原来的那行
		//	cronExpr := ParseCronExpressionBySeconds(int(saveTime)) //按秒Cron 表达式
		cronExpr := ParseCronExpression(int(saveTime)) // 原来按分钟生成
		if cronExpr == "" {
			return nil, fmt.Errorf("无效的保存周期: %d 秒", saveTime)
		}

		taskName := "save_period_task_" + saveTimeStr

		log.Infof("注册存储任务: %s (cron: %s, 数据量: YC=%d, Calc=%d, Statics=%d)",
			taskName, cronExpr, len(ycList), len(calcList), len(staticsList))

		// 容器浅拷贝快照：隔离容器结构，共享只读指针，防止 concurrent map iteration and map write
		ycListCopy := make(map[string]*StorageData, len(ycList))
		for k, v := range ycList {
			ycListCopy[k] = v
		}
		calcListCopy := make(map[string]*StorageData, len(calcList))
		for k, v := range calcList {
			calcListCopy[k] = v
		}
		staticsListCopy := make(map[string]*StorageData, len(staticsList))
		for k, v := range staticsList {
			staticsListCopy[k] = v
		}

		if _, err := scheduler.AddFunc(cronExpr, func() {
			// 记录 cron 触发时间，避免 ReportTime 漂移
			triggerTime := time.Now()

			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
			defer cancel()

			var wg sync.WaitGroup

			log.Infof("[定时任务] 开始执行 saveTime=%s", saveTimeStr)

			// ================= YC 任务 (遥测) =================
			if len(ycListCopy) > 0 {
				wg.Add(1)
				go func() {
					defer wg.Done()

					// 使用全局 Worker Pool 控制并发
					select {
					case s.ycWorkerPool <- struct{}{}:
						// 获取 worker 许可，执行任务
						defer func() { <-s.ycWorkerPool }() // 释放 worker
						s.doTask(ctx, ycListCopy, mrid_type_enum.YC.GetCode(), saveTimeStr, triggerTime)
					case <-time.After(2 * time.Minute):
						// 超时未获取到 worker，放弃执行
						log.Warnf("[YC任务] 等待 worker 超时(2分钟)，跳过执行 saveTime=%s", saveTimeStr)
					case <-ctx.Done():
						// Context 被取消，放弃执行
						log.Warnf("[YC任务] Context 取消，跳过执行 saveTime=%s", saveTimeStr)
					}
				}()
			}

			// ================= CALC 任务 (计算) =================
			if len(calcListCopy) > 0 {
				wg.Add(1)
				go func() {
					defer wg.Done()

					select {
					case s.calcWorkerPool <- struct{}{}:
						defer func() { <-s.calcWorkerPool }()
						s.doTask(ctx, calcListCopy, mrid_type_enum.LOGICAL_COMPUTE.GetCode(), saveTimeStr, triggerTime)
					case <-time.After(2 * time.Minute):
						log.Warnf("[CALC任务] 等待 worker 超时(2分钟)，跳过执行 saveTime=%s", saveTimeStr)
					case <-ctx.Done():
						log.Warnf("[CALC任务] Context 取消，跳过执行 saveTime=%s", saveTimeStr)
					}
				}()
			}

			// ================= TJ 任务 (统计) =================
			if len(staticsListCopy) > 0 {
				wg.Add(1)
				go func() {
					defer wg.Done()

					select {
					case s.staticsWorkerPool <- struct{}{}:
						defer func() { <-s.staticsWorkerPool }()
						s.doTask(ctx, staticsListCopy, mrid_type_enum.TJ.GetCode(), saveTimeStr, triggerTime)
					case <-time.After(2 * time.Minute):
						log.Warnf("[STATISTICS任务] 等待 worker 超时(2分钟)，跳过执行 saveTime=%s", saveTimeStr)
					case <-ctx.Done():
						log.Warnf("[STATISTICS任务] Context 取消，跳过执行 saveTime=%s", saveTimeStr)
					}
				}()
			}

			// 等待三类任务全部完成
			wg.Wait()

			log.Infof("[定时任务] 执行完成 saveTime=%s", saveTimeStr)
		}); err != nil {
			return nil, fmt.Errorf("注册存储任务失败: %s (cron: %s): %w", taskName, cronExpr, err)
		}
	}

	return scheduler, nil
}

// restartTask 重启任务
func (s *StorageTask) restartTask(ctx context.Context) error {
	log.Info("准备重启存储任务")

	// 加锁防止并发重启
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped {
		return fmt.Errorf("存储任务已停止")
	}

	// 先加载到独立候选快照。加载失败时，在线任务和配置保持不变。
	candidate, err := LoadStorageConfig(ctx, s.redisClient)
	if err != nil {
		return fmt.Errorf("重新加载配置失败: %w", err)
	}
	newScheduler, err := s.buildScheduler(candidate)
	if err != nil {
		return fmt.Errorf("构建新存储任务失败: %w", err)
	}

	// 1. 停止旧调度器并等待其所有任务完成，确保新旧任务不会同时写 SQLite。
	if s.cronScheduler != nil {
		stopCtx := s.cronScheduler.Stop()
		select {
		case <-stopCtx.Done():
			log.Info("cron 调度器已停止")
		case <-ctx.Done():
			return fmt.Errorf("等待旧存储任务停止失败: %w", ctx.Err())
		}
	}

	// 2. 原子替换配置和已经校验通过的新一代调度器。
	s.manager.ReplaceFrom(candidate)
	s.cronScheduler = newScheduler

	// 3. 根据 enable 决定是否启动任务
	if s.config.Enabled {
		s.cronScheduler.Start()
		log.Infof("定时任务初始化完成，共注册 %d 个任务", len(s.cronScheduler.Entries()))
	} else {
		log.Info("save-task.enable=false，不启动存储任务")
	}

	return nil
}

// RestartTask 公开的重启任务方法（供外部调用）
func (s *StorageTask) RestartTask(ctx context.Context) error {
	return s.restartTask(ctx)
}

// Stop 停止调度器并等待正在执行的存储任务退出。
func (s *StorageTask) Stop(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.stopped {
		return nil
	}
	s.stopped = true
	if s.cronScheduler == nil {
		return nil
	}

	stopCtx := s.cronScheduler.Stop()
	select {
	case <-stopCtx.Done():
		return nil
	case <-ctx.Done():
		return fmt.Errorf("等待存储任务停止失败: %w", ctx.Err())
	}
}

// doTask 执行任务主方法
// 参数 cfgList: 配置列表
// 参数 code: 数据类型（YC/CALCULATION/STATICS）
// 参数 saveTime: 保存周期（秒）
// 参数 triggerTime: cron 触发时间（避免 ReportTime 漂移）
func (s *StorageTask) doTask(ctx context.Context, cfgList map[string]*StorageData, code string, saveTime string, triggerTime time.Time) {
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
	log.Infof("开始执行存储任务: code=%s, saveTime=%s, 原始测点量=%d", code, saveTime, len(originalMrids))

	// 统一时间戳（使用 cron 触发时间，避免排队导致的漂移）
	baseTimeStamp := triggerTime.UnixMilli()

	// 从配置读取参数(如果配置为空则使用默认值)
	redisBatchSize := 4000
	dbCommitThreshold := 3600
	dbInsertBatchSize := 300
	chanCapacity := 2
	// SQLite 单 worker 写入(避免锁竞争,通过批量大小优化性能)
	workerNum := 1

	if s.config != nil {
		redisBatchSize = s.config.RedisBatchSize
		dbCommitThreshold = s.config.DbCommitThreshold
		dbInsertBatchSize = s.config.DbInsertBatchSize
		chanCapacity = s.config.ChanCapacityFactor
		// 强制 SQLite 使用单 worker（忽略配置中的多 worker 设置）
		workerNum = 1
	}

	// 异步流水线架构：带缓冲通道 + Worker 协程池
	batchChan := make(chan []datasource.TRecord, chanCapacity)
	var workerWg sync.WaitGroup
	errChan := make(chan error, workerNum*4)

	// 启动专属落库工兵（SQLite 单 worker，避免并发写锁竞争）
	for w := 0; w < workerNum; w++ {
		workerWg.Add(1)
		go func(workerID int) {
			defer workerWg.Done()
			for records := range batchChan {
				if err := s.batchInsertToQuarterlyDB(ctx, records, dbInsertBatchSize); err != nil {
					log.Errorf("[Worker-%d] 存储到季度DB失败: %v", workerID, err)
					select {
					case errChan <- err:
					default:
					}
				}
				// 成功日志已由 batchInsertToQuarterlyDB 内部打印，不重复输出
			}
		}(w)
	}

	totalRedisKeys := int64(0)
	totalInserted := int64(0)
	// 预分配 Buffer，容量 = 阈值 + 单批 Redis 读取量（避免频繁扩容）
	recordBuffer := make([]datasource.TRecord, 0, dbCommitThreshold+redisBatchSize)

	// 主分拣线程（高效生产者循环）
	for i := 0; i < len(originalMrids); i += redisBatchSize {
		// 检查 context 是否已取消（超时或重启）
		if ctx.Err() != nil {
			log.Warnf("任务被取消或超时: code=%s, saveTime=%s, 已处理=%d 条, 退出执行", code, saveTime, totalInserted)
			close(batchChan)
			workerWg.Wait()
			return
		}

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

				recordBuffer = append(recordBuffer, datasource.TRecord{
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
			// 双向 Context 超时控制：防止通道写入卡死
			select {
			case batchChan <- recordBuffer:
				totalInserted += int64(len(recordBuffer))
				// 彻底重新开辟干净内存，防止数据竞争
				recordBuffer = make([]datasource.TRecord, 0, dbCommitThreshold+redisBatchSize)
			case <-ctx.Done():
				log.Warn("任务超时，主线程放弃投递并撤退")
				close(batchChan)
				workerWg.Wait()
				return
			}
		}
	}

	// 交付残余零头
	if len(recordBuffer) > 0 {
		select {
		case batchChan <- recordBuffer:
			totalInserted += int64(len(recordBuffer))
		case <-ctx.Done():
			log.Warn("任务超时，放弃尾部批次投递")
		}
	}

	// 关仓门，通知所有人干完手里的活就下班
	close(batchChan)
	workerWg.Wait()

	// 统计失败次数
	close(errChan)
	errorCount := 0
	for range errChan {
		errorCount++
	}
	if errorCount > 0 {
		log.Errorf("本轮任务有 %d 个批次插入失败", errorCount)
	}

	totalDuration := time.Since(taskStart)

	// 防止除零：瞬间完成的任务
	var rate float64
	if totalDuration.Seconds() > 0 {
		rate = float64(totalInserted) / totalDuration.Seconds()
	}

	log.Infof("存储任务结束: code=%s, saveTime=%s, Redis读取=%d, 成功入库=%d, 总耗时=%v, 平均每秒=%.0f 条",
		code, saveTime, totalRedisKeys, totalInserted, totalDuration, rate)

}

// batchInsertToQuarterlyDB 批量插入记录到季度DB（按日期分组，写入对应季度）
func (s *StorageTask) batchInsertToQuarterlyDB(ctx context.Context, records []datasource.TRecord, dbInsertBatchSize int) error {
	if len(records) == 0 {
		return nil
	}

	// 1. 获取 SQLite 全局写锁（确保所有 batchInsert 全局串行）
	select {
	case s.sqliteWriteSem <- struct{}{}:
		defer func() { <-s.sqliteWriteSem }()
	case <-ctx.Done():
		return fmt.Errorf("等待 SQLite 写锁失败: %w", ctx.Err())
	}

	insertStart := time.Now()

	// 2. 按日期分组（同一天可能在同一个季度）
	groupedByDate := make(map[string][]datasource.TRecord)
	for _, record := range records {
		// 将毫秒时间戳转换为 time.Time
		reportTime := time.UnixMilli(record.ReportTime)
		dateKey := reportTime.Format("2006-01-02")
		groupedByDate[dateKey] = append(groupedByDate[dateKey], record)
	}

	// 3. 按季度批量写入
	totalInserted := 0
	totalBatches := 0
	quarterStats := make(map[string]int) // 统计每个季度的插入数量

	for dateKey, dateRecords := range groupedByDate {
		// 计算该日期属于哪个季度（使用本地时区）
		reportTime, _ := time.ParseInLocation("2006-01-02", dateKey, time.Local)
		year, quarter := getYearQuarterFromDate(reportTime)
		quarterKey := fmt.Sprintf("%dQ%d", year, quarter)

		log.Debugf("准备写入季度DB: %s, 记录数=%d, 日期=%s", quarterKey, len(dateRecords), dateKey)

		// 获取对应季度的DB
		db, err := s.quarterlyDBManager.GetDB(year, quarter)
		if err != nil {
			return fmt.Errorf("获取季度DB失败 %s: %w", quarterKey, err)
		}

		// 批量插入（分批避免单次插入过多）
		quarterInserted := 0
		for i := 0; i < len(dateRecords); i += dbInsertBatchSize {
			end := i + dbInsertBatchSize
			if end > len(dateRecords) {
				end = len(dateRecords)
			}

			batch := dateRecords[i:end]

			// 重试机制：最多重试 3 次
			var lastErr error
			for attempt := 1; attempt <= 3; attempt++ {
				err = db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
					if err := tx.Session(&gorm.Session{
						SkipHooks:   true, // 禁用钩子，提升性能
						PrepareStmt: true, // 开启预编译
					}).CreateInBatches(&batch, dbInsertBatchSize).Error; err != nil {
						return fmt.Errorf("批量插入到季度DB %s 失败: %w", quarterKey, err)
					}
					return nil
				})

				if err == nil {
					// 成功
					totalInserted += len(batch)
					quarterInserted += len(batch)
					totalBatches++
					if attempt > 1 {
						log.Warnf("批量插入成功（重试 %d 次）: %s, %d条", attempt-1, quarterKey, len(batch))
					}
					break
				}

				lastErr = err

				// 判断是否是可重试的错误
				errMsg := strings.ToLower(err.Error())
				isRetryable := strings.Contains(errMsg, "database is locked") ||
					strings.Contains(errMsg, "database is busy") ||
					strings.Contains(errMsg, "sqlite_busy") ||
					strings.Contains(errMsg, "locked") ||
					strings.Contains(errMsg, "busy")

				if !isRetryable || attempt == 3 {
					break
				}

				// 等待后重试
				waitTime := time.Duration(attempt) * 200 * time.Millisecond
				log.Warnf("批量插入失败（第 %d/3 次），%v 后重试: %v", attempt, waitTime, err)

				select {
				case <-ctx.Done():
					return fmt.Errorf("批量插入到季度DB %s 失败，ctx 被取消: %w", quarterKey, ctx.Err())
				case <-time.After(waitTime):
				}
			}

			if lastErr != nil {
				return fmt.Errorf("批量插入到季度DB %s 失败，已重试 3 次: %w", quarterKey, lastErr)
			}
		}

		// 统计该季度的插入数量
		if quarterInserted > 0 {
			quarterStats[quarterKey] += quarterInserted
		}
	}

	// 打印汇总信息
	duration := time.Since(insertStart)
	if len(quarterStats) == 1 {
		// 只有一个季度，简单显示
		for quarterKey := range quarterStats {
			log.Infof("批量插入完成: 总计%d条记录, 写入%s, 分%d个批次, 耗时: %v",
				totalInserted, quarterKey, totalBatches, duration)
		}
	} else {
		// 多个季度，详细显示
		statsDetail := ""
		for quarterKey, count := range quarterStats {
			if statsDetail != "" {
				statsDetail += ", "
			}
			statsDetail += fmt.Sprintf("%s=%d条", quarterKey, count)
		}
		log.Infof("批量插入完成: 总计%d条记录 [%s], 分%d个批次, 耗时: %v",
			totalInserted, statsDetail, totalBatches, duration)
	}
	return nil
}

// getYearQuarterFromDate 根据日期计算年份和季度
func getYearQuarterFromDate(date time.Time) (int, int) {
	year := date.Year()
	month := int(date.Month())
	quarter := (month-1)/3 + 1
	return year, quarter
}

// saveTimeStr 将 int64 转换为字符串
func saveTimeStr(t int64) string {
	return string(rune('0' + t))
}
