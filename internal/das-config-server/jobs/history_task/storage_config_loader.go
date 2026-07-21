package history_task

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/constant"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/redis/go-redis/v9"
)

// LoadConfig 加载配置到 StorageManager
// 参数 ctx: 上下文
// 参数 redisClient: DB5 Redis 客户端
// 参数 configKey: 配置 Key 模式（如 "t_scada_yc:*"）
// 参数 manager: 存储管理器
func LoadConfig(ctx context.Context, redisClient *redis.Client, configKey string, manager *StorageManager) error {
	if configKey == "" {
		return nil
	}

	// 验证合法的 Key 模式
	validKeys := map[string]bool{
		constant.T_SCADA_YC_KEY:    true,
		constant.T_CALCULATION_KEY: true,
		constant.T_STATICS_CFG_KEY: true,
	}
	if !validKeys[configKey] {
		return fmt.Errorf("不支持的配置Key: %s", configKey)
	}

	log.Infof("开始缓存配置数据: %s", configKey)

	startTime := time.Now()

	// 1. Scan 获取所有匹配的 Key
	keys, err := scanAllKeys(ctx, redisClient, configKey)
	if err != nil {
		return fmt.Errorf("scan keys失败: %w", err)
	}

	if len(keys) == 0 {
		log.Warnf("未找到匹配的Key: %s", configKey)
		return nil
	}

	log.Infof("扫描到 %d 个配置Key", len(keys))

	// 2. 分批处理（每批 10000 个）
	const batchSize = 10000
	totalBatches := (len(keys) + batchSize - 1) / batchSize

	for i := 0; i < totalBatches; i++ {
		startIndex := i * batchSize
		endIndex := startIndex + batchSize
		if endIndex > len(keys) {
			endIndex = len(keys)
		}

		batchKeys := keys[startIndex:endIndex]
		if err := processBatch(ctx, redisClient, configKey, batchKeys, manager); err != nil {
			return fmt.Errorf("处理批次 %d 失败: %w", i, err)
		}

		// 释放 CPU，避免阻塞
		time.Sleep(1 * time.Millisecond)
	}

	elapsed := time.Since(startTime)
	log.Infof("缓存配置完成: %s, 耗时: %.2f秒", configKey, elapsed.Seconds())
	return nil
}

// LoadStorageConfig 将三类存储配置加载到独立候选快照。
func LoadStorageConfig(ctx context.Context, redisClient *redis.Client) (*StorageManager, error) {
	if redisClient == nil {
		return nil, fmt.Errorf("配置Redis客户端为空")
	}

	candidate := NewStorageManager()
	configKeys := []string{
		constant.T_SCADA_YC_KEY,
		constant.T_CALCULATION_KEY,
		constant.T_STATICS_CFG_KEY,
	}

	for _, key := range configKeys {
		if err := LoadConfig(ctx, redisClient, key, candidate); err != nil {
			return nil, fmt.Errorf("加载点表配置 %s 失败: %w", key, err)
		}
	}

	return candidate, nil
}

// scanAllKeys 扫描所有匹配的 Redis Key
func scanAllKeys(ctx context.Context, client *redis.Client, matchKey string) ([]string, error) {
	keySet := make(map[string]struct{}) // 使用 map 去重，对应 Java HashSet
	var cursor uint64
	const count = 5000 // 对应 Java finalLimit = 5000L

	startTime := time.Now()

	for {
		// 使用 Scan 迭代器
		var scannedKeys []string
		var err error
		scannedKeys, cursor, err = client.Scan(ctx, cursor, matchKey, count).Result()
		if err != nil {
			return nil, fmt.Errorf("scan失败: %w", err)
		}

		// 去重添加
		for _, key := range scannedKeys {
			keySet[key] = struct{}{}
		}

		// cursor 为 0 表示扫描完成
		if cursor == 0 {
			break
		}

		// 释放 CPU
		time.Sleep(1 * time.Millisecond)
	}

	// 转换为切片
	keys := make([]string, 0, len(keySet))
	for key := range keySet {
		keys = append(keys, key)
	}

	elapsed := time.Since(startTime)
	log.Debugf("scanAllKey 完成: matchKey=%s, 数量=%d, 耗时=%.2f秒", matchKey, len(keys), elapsed.Seconds())

	return keys, nil
}

// processBatch 批量处理配置数据
func processBatch(ctx context.Context, client *redis.Client, configKey string, batchKeys []string, manager *StorageManager) error {
	if len(batchKeys) == 0 {
		return nil
	}

	// 1. 使用 Pipeline 批量获取 Hash 字段
	fieldList := []string{
		constant.FILED_MRID,
		constant.SAVE_PERIOD,
		constant.STATION_MRID,
	}

	// 根据配置类型添加额外字段
	if configKey == constant.T_STATICS_CFG_KEY {
		fieldList = append(fieldList, "enable")
	} else if configKey == constant.T_CALCULATION_KEY {
		fieldList = append(fieldList, constant.ENABLE_FLAG)
	}

	// 批量获取数据
	dataList, err := utils.HPipGetValueByFields(ctx, client, batchKeys, fieldList)
	if err != nil {
		return fmt.Errorf("pipeline获取失败: %w", err)
	}

	// 2. 解析数据并写入 manager
	manager.mu.Lock()
	defer manager.mu.Unlock()

	for _, data := range dataList {
		if len(data) < 3 {
			continue
		}

		mrid := data[0]
		savePeriod := data[1]
		stationMrid := data[2]

		// 防御式编程：校验必填字段
		if mrid == "" || savePeriod == "" {
			continue
		}

		if stationMrid == "" {
			stationMrid = "-1"
		}

		// 解析保存周期
		saveTime, err := strconv.ParseInt(savePeriod, 10, 64)
		if err != nil || saveTime <= 0 {
			continue
		}

		// 非遥测类型需要检查 enable 标志
		if configKey != constant.T_SCADA_YC_KEY {
			if len(data) < 4 {
				continue
			}
			enableFlag := data[3]
			if enableFlag == "" || enableFlag == "0" {
				continue
			}
		}

		// 创建 StorageData
		storageData := &StorageData{
			Mrid:        mrid,
			StationMrid: stationMrid,
		}

		// 写入对应的列表
		storageDataMap, exists := manager.savePeriodMap[saveTime]
		if !exists {
			storageDataMap = NewStorageDataMap()
			manager.savePeriodMap[saveTime] = storageDataMap
		}

		// 根据配置类型添加到不同列表
		switch configKey {
		case constant.T_SCADA_YC_KEY:
			storageDataMap.YcList[mrid] = storageData
		case constant.T_CALCULATION_KEY:
			storageDataMap.CalcList[mrid] = storageData
		case constant.T_STATICS_CFG_KEY:
			storageDataMap.StaticsList[mrid] = storageData
		}
	}

	return nil
}

// CheckUpdateAndReload 检查配置更新并重新加载
func CheckUpdateAndReload(ctx context.Context, redisClient *redis.Client, manager *StorageManager, reloadFunc func() error) error {
	// 扫描更新的 Key
	matchKey := "update_t_scada_yc:*"
	keys, err := scanAllKeys(ctx, redisClient, matchKey)
	if err != nil {
		return fmt.Errorf("扫描更新Key失败: %w", err)
	}

	if len(keys) == 0 {
		return nil // 无更新
	}

	log.Infof("检查到遥测点变化，共 %d 个Key", len(keys))

	// 重新加载配置
	if reloadFunc != nil {
		if err := reloadFunc(); err != nil {
			return fmt.Errorf("重新加载配置失败: %w", err)
		}
	}

	return nil
}

// BuildReloadFunc 构建重新加载配置的函数
func BuildReloadFunc(ctx context.Context, redisClient *redis.Client, manager *StorageManager) func() error {
	return func() error {
		candidate, err := LoadStorageConfig(ctx, redisClient)
		if err != nil {
			return err
		}
		manager.ReplaceFrom(candidate)

		log.Info("点表配置重新加载完成")
		return nil
	}
}

// ParseCronExpression 将分钟数转换为 cron 表达式
func ParseCronExpression(saveMinutes int) string {
	return utils.GetCron(saveMinutes)
}

// ParseCronExpressionBySeconds 根据秒数解析为 cron 表达式
// 参数 saveSeconds: 保存周期（秒）
// 返回: cron 表达式
func ParseCronExpressionBySeconds(saveSeconds int) string {
	return utils.GetCronBySeconds(saveSeconds)
}

// ExtractMridsFromKeys 从 Redis Key 中提取 MRID 列表
func ExtractMridsFromKeys(keys []string, prefix string) []string {
	mrids := make([]string, 0, len(keys))
	for _, key := range keys {
		if strings.HasPrefix(key, prefix) {
			mrid := strings.TrimPrefix(key, prefix)
			if mrid != "" {
				mrids = append(mrids, mrid)
			}
		}
	}
	return mrids
}
