package jobs

import (
	"context"
	"fmt"

	"git.utapp.cn/das-go/internal/das-config-server/constant"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/redis/go-redis/v9"
)

// StorageTask 存储任务
type StorageTask struct {
	manager     *StorageManager
	redisClient *redis.Client
	cronJobs    map[string]*CronJob // 存储已注册的定时任务
}

// CronJob 定时任务结构
type CronJob struct {
	Name     string
	CronExpr string
	Interval int64 // 分钟数
}

// NewStorageTask 创建 StorageTask 实例
func NewStorageTask(manager *StorageManager, redisClient *redis.Client) *StorageTask {
	return &StorageTask{
		manager:     manager,
		redisClient: redisClient,
		cronJobs:    make(map[string]*CronJob),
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

		// 如果任务已存在则跳过
		if _, exists := s.cronJobs[taskName]; exists {
			log.Debugf("任务已存在，跳过: %s", taskName)
			continue
		}

		// 注册定时任务
		job := &CronJob{
			Name:     taskName,
			CronExpr: cronExpr,
			Interval: saveTime,
		}
		s.cronJobs[taskName] = job

		log.Infof("注册存储任务: %s (cron: %s, 数据量: YC=%d, Calc=%d, Statics=%d)",
			taskName, cronExpr, len(ycList), len(calcList), len(staticsList))

		// TODO: 接入 cron 调度器后，执行以下逻辑：
		// cron.AddFunc(cronExpr, func() {
		//     if len(ycList) > 0 {
		//         s.DoTask(ctx, ycList, "YC", saveTimeStr)
		//     }
		//     if len(calcList) > 0 {
		//         s.DoTask(ctx, calcList, "CALCULATION", saveTimeStr)
		//     }
		//     if len(staticsList) > 0 {
		//         s.DoTask(ctx, staticsList, "STATICS", saveTimeStr)
		//     }
		// })
	}

	log.Infof("定时任务初始化完成，共注册 %d 个任务", len(s.cronJobs))
}

// restartTask 重启任务
func (s *StorageTask) restartTask(ctx context.Context) error {
	log.Info("重启存储任务")

	// 1. 清空配置
	s.manager.Clear()
	s.cronJobs = make(map[string]*CronJob)

	// 2. 重新加载配置
	reloadFunc := BuildReloadFunc(ctx, s.redisClient, s.manager)
	if err := reloadFunc(); err != nil {
		return err
	}

	// 3. 重新初始化任务
	s.initTask(ctx)

	return nil
}

// doTask 执行任务主方法
// 参数 cfgList: 配置列表
// 参数 code: 数据类型（YC/CALCULATION/STATICS）
// 参数 saveTime: 保存周期（分钟）
func (s *StorageTask) doTask(ctx context.Context, cfgList map[string]*StorageData, code string, saveTime string) {
	if len(cfgList) == 0 {
		return
	}

	log.Infof("开始执行存储任务: code=%s, saveTime=%s, 数据量=%d", code, saveTime, len(cfgList))

	recordCount := 0

	for mrid, cfg := range cfgList {
		if cfg == nil {
			continue
		}

		if mrid == "" || cfg.StationMrid == "" {
			continue
		}

		// TODO: 后续优化：从 Redis 读取实时值并存储到数据库
		// 当前先记录日志，等待存储逻辑实现
		value, err := s.setValue(ctx, mrid, code)
		if err != nil {
			log.Warnf("读取实时值失败 mrid=%s: %v", mrid, err)
			continue
		}

		if value != nil {
			recordCount++
			// TODO: 构建 Record 对象并发送到 MQ 或存储到数据库
			// 发送到 MQ 或存储到数据库
		}
	}

	log.Infof("存储任务执行完成: code=%s, 有效记录数=%d", code, recordCount)
}

// setValue 从 Redis 读取实时值
func (s *StorageTask) setValue(ctx context.Context, mrid string, code string) (*float64, error) {
	// 构建 Redis Key
	var redisKey string
	switch code {
	case "YC":
		redisKey = constant.T_DT_YC + mrid
	case "CALCULATION":
		redisKey = constant.T_DT_CALC + mrid
	case "STATICS":
		redisKey = constant.T_DT_STATISTICS + mrid
	default:
		return nil, nil
	}

	// 从 Redis 读取 Hash 数据
	// 从 Redis 读取 Hash 数据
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

	// 检查质量码
	qualityStr, exists := result["quality"]
	if !exists {
		return nil, nil
	}

	// quality == 1 表示数据有效
	// TODO: 需要解析 quality 字符串为整数
	// 简化处理：假设 quality 为 "1"
	if qualityStr != "1" {
		return nil, nil
	}

	// 读取 value
	valueStr, exists := result["value"]
	if !exists || valueStr == "" {
		return nil, nil
	}

	// TODO: 需要解析 valueStr 为 float64 并保留2位小数
	// 当前返回 nil，等待后续实现
	return nil, nil
}

// saveTimeStr 将 int64 转换为字符串
func saveTimeStr(t int64) string {
	return string(rune('0' + t))
}
