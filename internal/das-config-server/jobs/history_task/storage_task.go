package history_task

import (
	"context"
	"fmt"
	"math"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/api/history"
	"git.utapp.cn/das-go/internal/das-config-server/constant"
	"git.utapp.cn/das-go/internal/das-config-server/enums/mrid_type_enum"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_record"
	"git.utapp.cn/das-go/internal/das-config-server/options"
	historystore "git.utapp.cn/das-go/internal/das-config-server/store/history"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/bwmarrin/snowflake"
	"github.com/redis/go-redis/v9"
	"github.com/robfig/cron/v3"
)

// 全局雪花节点（机器ID=1）
var snowflakeNode *snowflake.Node

type batchWriteStats struct {
	successRecords atomic.Int64
	failedRecords  atomic.Int64
	failedBatches  atomic.Int64
}

func (s *batchWriteStats) recordResult(recordCount int, err error) {
	if err != nil {
		s.failedBatches.Add(1)
		s.failedRecords.Add(int64(recordCount))
		return
	}
	s.successRecords.Add(int64(recordCount))
}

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
	historyStore  historystore.Store
	stopped       bool

	// 防止不同周期(1分/5分)的同一类任务互相踩踏的排队锁
	ycMu      sync.Mutex // YC 任务互斥锁
	calcMu    sync.Mutex // CALC 任务互斥锁
	staticsMu sync.Mutex // STATISTICS 任务互斥锁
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
	return &StorageTask{
		manager:     manager,
		redisClient: redisClient,
		cronScheduler: cron.New(
			cron.WithSeconds(),
			cron.WithChain(
				cron.SkipIfStillRunning(cron.DefaultLogger), // 防止任务重叠执行
			),
		),
		config:       config,
		historyStore: historystore.Default(),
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

		// saveTime为0表示不存储，跳过该任务
		if saveTime == 0 {
			log.Debugf("保存周期为0，跳过存储任务: YC=%d, Calc=%d, Statics=%d", len(ycList), len(calcList), len(staticsList))
			continue
		}

		cronExpr := ParseCronExpression(int(saveTime))
		if cronExpr == "" {
			log.Warnf("无效的保存周期: %d 分钟", saveTime)
			continue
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

		s.cronScheduler.AddFunc(cronExpr, func() {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
			defer cancel()

			var wg sync.WaitGroup

			log.Infof("[定时任务] 开始执行 saveTime=%s", saveTimeStr)

			// ================= YC 任务 (遥测) =================
			if len(ycListCopy) > 0 {
				wg.Add(1)
				go func() {
					defer wg.Done()

					// 拿锁进房，拿不到就在门外排队，绝不给数据库添乱
					s.ycMu.Lock()
					defer s.ycMu.Unlock()

					s.doTask(ctx, ycListCopy, mrid_type_enum.YC.GetCode(), saveTimeStr)
				}()
			}

			// ================= CALC 任务 (计算) =================
			if len(calcListCopy) > 0 {
				wg.Add(1)
				go func() {
					defer wg.Done()

					s.calcMu.Lock()
					defer s.calcMu.Unlock()

					s.doTask(ctx, calcListCopy, mrid_type_enum.LOGICAL_COMPUTE.GetCode(), saveTimeStr)
				}()
			}

			// ================= TJ 任务 (统计) =================
			if len(staticsListCopy) > 0 {
				wg.Add(1)
				go func() {
					defer wg.Done()

					s.staticsMu.Lock()
					defer s.staticsMu.Unlock()

					s.doTask(ctx, staticsListCopy, mrid_type_enum.TJ.GetCode(), saveTimeStr)
				}()
			}

			// 等待三类任务全部完成
			wg.Wait()

			log.Infof("[定时任务] 执行完成 saveTime=%s", saveTimeStr)
		})
	}

	// 启动 cron 调度器（对应 Java CronUtil.start）
	s.cronScheduler.Start()
	log.Infof("定时任务初始化完成，共注册 %d 个任务", len(s.cronScheduler.Entries()))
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

	// Load into an isolated candidate first. A Redis failure must not destroy
	// the currently running scheduler or its configuration.
	candidate := NewStorageManager()
	for _, key := range []string{constant.T_SCADA_YC_KEY, constant.T_CALCULATION_KEY, constant.T_STATICS_CFG_KEY} {
		if err := LoadConfig(ctx, s.redisClient, key, candidate); err != nil {
			return fmt.Errorf("重新加载配置失败: %w", err)
		}
	}

	// 1. 先停止 cron 调度器
	if s.cronScheduler != nil {
		if len(s.cronScheduler.Entries()) > 0 {
			stopCtx := s.cronScheduler.Stop()

			// 等待停止完成（带超时保护）
			select {
			case <-stopCtx.Done():
				log.Info("cron 调度器已停止")
			case <-time.After(12 * time.Minute):
				log.Warn("cron 调度器停止超时，强制继续")
			}
		}
	}

	// 2. 重新创建 cron 调度器
	s.cronScheduler = cron.New(
		cron.WithSeconds(),
		cron.WithChain(
			cron.SkipIfStillRunning(cron.DefaultLogger), // 防止任务重叠执行
		),
	)

	// 3. 原子替换为已经完整加载的候选配置
	s.manager.Replace(candidate)

	// 4. 根据 enable 决定是否启动任务
	if s.config.Enabled {
		s.initTask(ctx)
	} else {
		log.Info("save-task.enable=false，不启动存储任务")
	}

	return nil
}

// RestartTask 公开的重启任务方法（供外部调用）
func (s *StorageTask) RestartTask(ctx context.Context) error {
	return s.restartTask(ctx)
}

// Stop stops scheduling and waits for running storage jobs to finish.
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
		return ctx.Err()
	}
}

// doTask 执行任务主方法
// 参数 cfgList: 配置列表
// 参数 code: 数据类型（YC/CALCULATION/STATICS）
// 参数 saveTime: 保存周期（分钟）
func (s *StorageTask) doTask(ctx context.Context, cfgList map[string]*StorageData, code string, saveTime string) {
	if len(cfgList) == 0 {
		return
	}

	// ========================================
	// 压力测试配置（测试完成后改为 0 即可关闭）
	// ========================================
	//pressureTestMultiplier := 80                                             // 数据放大倍数（0=关闭，10=10倍压力）
	//pressureTestTableName := "" // Store会按记录时间自动选择物理分区
	//// ========================================
	//
	//// 如果开启了压力测试
	//if pressureTestMultiplier > 0 {
	//	s.runPressureTest(ctx, cfgList, code, saveTime, pressureTestMultiplier, pressureTestTableName)
	//	return // 压力测试完成，直接返回，不执行正常逻辑
	//}
	// ========================================
	// 压力测试配置（测试完成后改为 0 即可关闭）
	// ========================================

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

	// 统一时间戳
	now := time.Now()
	baseTimeStamp := now.UnixMilli()

	// 从配置读取参数（如果配置为空则使用默认值）
	redisBatchSize := 6000
	dbCommitThreshold := 5000
	dbInsertBatchSize := 500
	chanCapacity := 1
	workerNum := 3

	if s.config != nil {
		redisBatchSize = s.config.RedisBatchSize
		dbCommitThreshold = s.config.DbCommitThreshold
		dbInsertBatchSize = s.config.DbInsertBatchSize
		chanCapacity = s.config.ChanCapacityFactor

		// 根据数据类型获取 Worker 数
		switch code {
		case mrid_type_enum.YC.GetCode():
			workerNum = s.config.Workers["yc"]
		case mrid_type_enum.LOGICAL_COMPUTE.GetCode():
			workerNum = s.config.Workers["calc"]
		case mrid_type_enum.TJ.GetCode():
			workerNum = s.config.Workers["statistics"]
		}
	}

	// 异步流水线架构：带缓冲通道 + Worker 协程池
	batchChan := make(chan []t_record.TRecord, chanCapacity)
	var workerWg sync.WaitGroup
	var writeStats batchWriteStats

	// 启动专属落盘工兵
	for w := 0; w < workerNum; w++ {
		workerWg.Add(1)
		go func(workerID int) {
			defer workerWg.Done()
			for records := range batchChan {
				insertStart := time.Now()
				err := s.batchInsert(ctx, records, dbInsertBatchSize)
				writeStats.recordResult(len(records), err)
				if err != nil {
					log.Errorf("[Worker-%d] 历史数据存储失败: %v", workerID, err)
				} else {
					log.Debugf("[Worker-%d] 批量落盘: 大小=%d, 耗时=%v", workerID, len(records), time.Since(insertStart))
				}
			}
		}(w)
	}

	totalRedisKeys := int64(0)
	queuedRecords := int64(0)
	// 预分配 Buffer，容量 = 阈值 + 单批 Redis 读取量（避免频繁扩容）
	recordBuffer := make([]t_record.TRecord, 0, dbCommitThreshold+redisBatchSize)

	// 主分拣线程（高效生产者循环）
	for i := 0; i < len(originalMrids); i += redisBatchSize {
		// 检查 context 是否已取消（超时或重启）
		if ctx.Err() != nil {
			close(batchChan)
			workerWg.Wait()
			log.Warnf("任务被取消或超时: code=%s, saveTime=%s, 已投递=%d, 成功入库=%d, 失败记录=%d, 退出执行",
				code, saveTime, queuedRecords, writeStats.successRecords.Load(), writeStats.failedRecords.Load())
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
			// 双向 Context 超时控制：防止通道写入卡死
			select {
			case batchChan <- recordBuffer:
				queuedRecords += int64(len(recordBuffer))
				// 彻底重新开辟干净内存，防止数据竞争
				recordBuffer = make([]t_record.TRecord, 0, dbCommitThreshold+redisBatchSize)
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
			queuedRecords += int64(len(recordBuffer))
		case <-ctx.Done():
			log.Warn("任务超时，放弃尾部批次投递")
		}
	}

	// 关仓门，通知所有人干完手里的活就下班
	close(batchChan)
	workerWg.Wait()

	successRecords := writeStats.successRecords.Load()
	failedRecords := writeStats.failedRecords.Load()
	failedBatches := writeStats.failedBatches.Load()
	if failedBatches > 0 {
		log.Errorf("本轮任务有 %d 个批次、%d 条记录插入失败", failedBatches, failedRecords)
	}

	totalDuration := time.Since(taskStart)

	// 防止除零：瞬间完成的任务
	var rate float64
	if totalDuration.Seconds() > 0 {
		rate = float64(successRecords) / totalDuration.Seconds()
	}

	log.Infof("存储任务结束: code=%s, saveTime=%s, Redis读取=%d, 投递=%d, 成功入库=%d, 失败记录=%d, 失败批次=%d, 总耗时=%v, 成功入库速率=%.0f 条/秒",
		code, saveTime, totalRedisKeys, queuedRecords, successRecords, failedRecords, failedBatches, totalDuration, rate)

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

// runPressureTest 压力测试（异步流水线版）
func (s *StorageTask) runPressureTest(ctx context.Context, cfgList map[string]*StorageData, code string, saveTime string, multiplier int, testTableName string) {
	// 监控初始堆内存
	memStart := getMemoryAllocMB()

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
	log.Infof("开始受控高并发压测: code=%s, saveTime=%s, 原始测点=%d, 放大倍数=%d, 预期总量=%d",
		code, saveTime, len(originalMrids), multiplier, len(originalMrids)*multiplier)

	// 统一时间戳
	now := time.Now()
	baseTimeStamp := now.UnixMilli()

	// 从配置读取参数（压测也使用相同配置）
	redisBatchSize := 6000
	dbCommitThreshold := 5000
	dbInsertBatchSize := 500
	chanCapacity := 1
	workerNum := 3

	if s.config != nil {
		redisBatchSize = s.config.RedisBatchSize
		dbCommitThreshold = s.config.DbCommitThreshold
		dbInsertBatchSize = s.config.DbInsertBatchSize
		chanCapacity = s.config.ChanCapacityFactor

		// 根据数据类型获取 Worker 数
		switch code {
		case mrid_type_enum.YC.GetCode():
			workerNum = s.config.Workers["yc"]
		case mrid_type_enum.LOGICAL_COMPUTE.GetCode():
			workerNum = s.config.Workers["calc"]
		case mrid_type_enum.TJ.GetCode():
			workerNum = s.config.Workers["statistics"]
		}
	}

	// 异步流水线架构
	batchChan := make(chan []t_record.TRecord, chanCapacity)
	var workerWg sync.WaitGroup
	var writeStats batchWriteStats

	// 启动专属落盘工兵
	for w := 0; w < workerNum; w++ {
		workerWg.Add(1)
		go func(workerID int) {
			defer workerWg.Done()
			for records := range batchChan {
				insertStart := time.Now()
				err := s.batchInsert(ctx, records, dbInsertBatchSize)
				writeStats.recordResult(len(records), err)
				if err != nil {
					log.Errorf("[压测Worker-%d] 存储失败: %v", workerID, err)
				} else {
					log.Debugf("[压测Worker-%d] 批量落盘: 大小=%d, 耗时=%v", workerID, len(records), time.Since(insertStart))
				}
			}
		}(w)
	}

	globalIdx := int64(0)
	totalRedisKeys := int64(0)
	queuedRecords := int64(0)
	// 压测场景：初始容量 = 阈值 + multiplier（防止单 mrid 放大后溢出）
	recordBuffer := make([]t_record.TRecord, 0, dbCommitThreshold+redisBatchSize)

	// 主分拣线程
	for i := 0; i < len(originalMrids); i += redisBatchSize {
		if ctx.Err() != nil {
			log.Warnf("压测超时被取消，主流程退出")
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
			log.Warnf("Pipeline压测读取失败: %v", err)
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

			// 检查质量码（quality == 1 表示数据有效，质量码不存在或不为1时跳过）
			if qualityStr, exists := result["quality"]; !exists || qualityStr == "" {
				// 质量码不存在，跳过
				continue
			} else if quality, err := strconv.Atoi(qualityStr); err != nil || quality != 1 {
				// 质量码转换失败或不为1，跳过
				continue
			}

			// 解析value
			if valueStr, exists := result["value"]; exists && valueStr != "" {
				value, err := strconv.ParseFloat(valueStr, 64)
				if err != nil {
					continue
				}
				value = math.Floor(value*100) / 100

				// 压力测试：数据翻倍
				// 优化：在循环外声明 valCopy，避免每个循环都分配堆内存
				valCopy := value
				for j := 0; j < multiplier; j++ {
					timeStamp := baseTimeStamp + globalIdx
					globalIdx++

					recordBuffer = append(recordBuffer, t_record.TRecord{
						RecordID:   snowflakeNode.Generate().Int64(),
						No:         mrid,
						Station:    cfg.StationMrid,
						Prop:       code,
						ReportTime: timeStamp,
						Value:      &valCopy,
					})
				}

				// 判断 Buffer 是否达到刷盘阈值
				if len(recordBuffer) >= dbCommitThreshold {
					select {
					case batchChan <- recordBuffer:
						queuedRecords += int64(len(recordBuffer))
						// 重新开辟纯净内存，防止数据竞争
						recordBuffer = make([]t_record.TRecord, 0, dbCommitThreshold+redisBatchSize)
					case <-ctx.Done():
						log.Warn("⚠️ 压测超时，主流程放弃通道投递")
						close(batchChan)
						workerWg.Wait()
						return
					}
				}
			}
		}
	}

	// 交付残余零头
	if len(recordBuffer) > 0 {
		select {
		case batchChan <- recordBuffer:
			queuedRecords += int64(len(recordBuffer))
		case <-ctx.Done():
			log.Warn("⚠️ 压测超时，放弃投递尾部余数")
		}
	}

	// 关仓门
	close(batchChan)
	workerWg.Wait()

	successRecords := writeStats.successRecords.Load()
	failedRecords := writeStats.failedRecords.Load()
	failedBatches := writeStats.failedBatches.Load()
	if failedBatches > 0 {
		log.Errorf("压测任务有 %d 个批次、%d 条记录插入失败", failedBatches, failedRecords)
	}

	// 释放内存：清理大对象，帮助 GC 回收
	cfgList = nil
	originalMrids = nil
	recordBuffer = nil

	totalDuration := time.Since(taskStart)
	memEnd := getMemoryAllocMB()
	memNet := memEnd - memStart

	// 防止除零：瞬间完成的任务
	var rate float64
	if totalDuration.Seconds() > 0 {
		rate = float64(successRecords) / totalDuration.Seconds()
	}

	log.Infof("异步限额高并发压测完成: code=%s, 生成=%d, 投递=%d, 成功入库=%d, 失败记录=%d, 失败批次=%d, 总耗时=%v, 成功入库速率=%.0f 条/秒, 净内存开销=%.2f MB (当前堆内存=%.2f MB)",
		code, globalIdx, queuedRecords, successRecords, failedRecords, failedBatches, totalDuration, rate, memNet, memEnd)
}

// batchInsert 批量插入记录到分表（安全、原子、具备链路超时控制）
func (s *StorageTask) batchInsert(ctx context.Context, records []t_record.TRecord, dbInsertBatchSize int) error {
	if len(records) == 0 {
		return nil
	}

	if s.historyStore == nil {
		return fmt.Errorf("history store未初始化")
	}
	insertStart := time.Now()
	storeRecords := make([]historystore.Record, 0, len(records))
	for _, record := range records {
		storeRecords = append(storeRecords, historystore.Record{
			RecordID: record.RecordID, No: record.No, Station: record.Station,
			Prop: record.Prop, ReportTime: record.ReportTime, Value: record.Value,
		})
	}

	// 重试机制：最多重试 3 次，避免无限等待
	var lastErr error
	for attempt := 1; attempt <= 3; attempt++ {
		err := s.historyStore.InsertBatch(ctx, storeRecords, dbInsertBatchSize)

		if err == nil {
			if attempt > 1 {
				log.Infof("批量插入 %d 条历史记录成功（重试 %d 次），耗时: %v", len(records), attempt-1, time.Since(insertStart))
			}
			return nil
		}

		lastErr = err

		// 判断是否是可重试的错误（死锁、连接超时、连接关闭等）
		// 转小写防止达梦报错信息的大小写随机变动导致重试拦截失效
		errMsg := strings.ToLower(err.Error())
		isRetryable := strings.Contains(errMsg, "死锁") ||
			strings.Contains(errMsg, "deadlock") ||
			strings.Contains(errMsg, "i/o timeout") ||
			strings.Contains(errMsg, "connection") ||
			strings.Contains(errMsg, "closed")

		if !isRetryable || attempt == 3 {
			// 不可重试的错误，或已达到最大重试次数
			break
		}

		// 等待后重试（指数退避：200ms, 400ms）
		//使用 select 监听 ctx.Done()，避免 time.Sleep 无法响应取消信号
		waitTime := time.Duration(attempt) * 200 * time.Millisecond
		log.Warnf("批量插入失败（第 %d/3 次），%v 后重试: %v", attempt, waitTime, err)

		select {
		case <-ctx.Done():
			// ctx 被取消，立即退出，不继续重试
			return fmt.Errorf("批量插入历史数据失败，ctx 被取消: %w", ctx.Err())
		case <-time.After(waitTime):
			// 等待完成，继续重试
		}
	}

	return fmt.Errorf("批量插入历史数据失败，已重试 3 次: %w", lastErr)
}

// getMemoryAllocMB 监控运行时物理堆内存使用量（MB）
func getMemoryAllocMB() float64 {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return float64(m.Alloc) / 1024 / 1024
}
