package redis_writer

import (
	"context"
	"fmt"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"gorm.io/gorm"
	"sort"
	"strings"
	"time"
)

const (
	// MaxRetryTimes Redis操作最大重试次数
	MaxRetryTimes = 10
	// RetryInterval 重试间隔(毫秒)
	RetryInterval = 1000
	// BatchSize 批量写入大小
	BatchSize = 10000
	// RedisScanCount 单次SCAN建议返回数量
	RedisScanCount = 1000
)

// TableWriter 表写入器接口
type TableWriter interface {
	// TableName 获取表名
	TableName() string

	// OverWrite 全量覆盖写入
	OverWrite(ctx context.Context) error

	// CheckSecondIndex 检查二级索引(可选实现)
	CheckSecondIndex(ctx context.Context) bool
}

// BaseWriter 基础写入器
type BaseWriter struct {
	db       *gorm.DB
	redisCli *redis.Redis
}

// NewBaseWriter 创建基础写入器
func NewBaseWriter(db *gorm.DB, redisCli *redis.Redis) *BaseWriter {
	return &BaseWriter{
		db:       db,
		redisCli: redisCli,
	}
}

// TableName 获取表名(子类必须实现)
func (b *BaseWriter) TableName() string {
	return ""
}

// OverWrite 全量覆盖写入(子类必须实现)
func (b *BaseWriter) OverWrite(ctx context.Context) error {
	return fmt.Errorf("未实现OverWrite方法")
}

// CheckSecondIndex 检查二级索引(默认返回false)
func (b *BaseWriter) CheckSecondIndex(ctx context.Context) bool {
	return false
}

// deleteOldKeys 删除旧数据
func (b *BaseWriter) deleteOldKeys(ctx context.Context, tableName string) error {
	pattern := tableName + ":*"
	keys, err := b.scanKeys(ctx, pattern)
	if err != nil {
		return fmt.Errorf("查询旧keys失败: %w", err)
	}

	if len(keys) == 0 {
		loggerFromContext(ctx).Debugf("表 %s 无旧数据需要删除", tableName)
		return nil
	}

	loggerFromContext(ctx).Infof("表 %s 发现 %d 条旧数据,开始删除", tableName, len(keys))

	if err := b.deleteRedisKeys(ctx, keys); err != nil {
		return fmt.Errorf("删除旧数据失败: %w", err)
	}

	loggerFromContext(ctx).Infof("表 %s 旧数据删除完成", tableName)
	return nil
}

func (b *BaseWriter) scanKeys(ctx context.Context, pattern string) ([]string, error) {
	var (
		cursor uint64
		keys   []string
	)

	for {
		batch, nextCursor, err := b.redisCli.Client.Scan(ctx, cursor, pattern, RedisScanCount).Result()
		if err != nil {
			return nil, err
		}
		keys = append(keys, batch...)
		cursor = nextCursor
		if cursor == 0 {
			break
		}
	}

	return keys, nil
}

func (b *BaseWriter) deleteRedisKeys(ctx context.Context, keys []string) error {
	for start := 0; start < len(keys); start += BatchSize {
		end := start + BatchSize
		if end > len(keys) {
			end = len(keys)
		}
		if err := b.redisCli.Client.Del(ctx, keys[start:end]...).Err(); err != nil {
			return err
		}
	}
	return nil
}

// writeDataToRedis 批量写入数据到Redis
// tableName: 表名
// data: 数据列表(每个元素是map[string]interface{})
// primaryKey: 主键字段名
func (b *BaseWriter) writeDataToRedis(ctx context.Context, tableName string, data []map[string]interface{}, primaryKey string) error {
	return b.writeDataToRedisByKeyFields(ctx, tableName, data, []string{primaryKey})
}

func (b *BaseWriter) writeDataToRedisByKeyFields(ctx context.Context, tableName string, data []map[string]interface{}, keyFields []string) error {
	if len(data) == 0 {
		loggerFromContext(ctx).Warnf("表 %s 无数据需要写入", tableName)
		return nil
	}

	loggerFromContext(ctx).Infof("表 %s 开始写入 %d 条数据", tableName, len(data))

	// 构建Redis数据结构: tableName:primaryKeyValue -> {field1: value1, field2: value2, ...}
	batchData := make(map[string]interface{}, BatchSize)
	writtenCount := 0

	for i, item := range data {
		redisKey, err := redisRecordKey(tableName, item, keyFields)
		if err != nil {
			loggerFromContext(ctx).Warnf("表 %s 第 %d 条数据无法生成Redis key: %v", tableName, i, err)
			continue
		}

		// 将map转换为string map(Redis HSET需要)
		stringMap := make(map[string]interface{})
		for k, v := range item {
			stringMap[k] = normalizeRedisValue(v)
		}

		batchData[redisKey] = stringMap
		writtenCount++

		// 达到批量大小,执行写入
		if len(batchData) >= BatchSize {
			if err := b.flushToRedis(ctx, batchData); err != nil {
				return fmt.Errorf("批量写入Redis失败: %w", err)
			}
			batchData = make(map[string]interface{}, BatchSize)
			loggerFromContext(ctx).Infof("表 %s 已写入 %d/%d 条数据", tableName, writtenCount, len(data))
		}
	}

	// 写入剩余数据
	if len(batchData) > 0 {
		if err := b.flushToRedis(ctx, batchData); err != nil {
			return fmt.Errorf("写入剩余数据失败: %w", err)
		}
	}

	loggerFromContext(ctx).Infof("表 %s 写入完成,共 %d 条数据", tableName, writtenCount)
	return nil
}

func redisRecordKey(tableName string, item map[string]interface{}, keyFields []string) (string, error) {
	if len(keyFields) == 0 {
		return "", fmt.Errorf("redis key fields cannot be empty")
	}

	keyParts := make([]string, 0, len(keyFields)+1)
	keyParts = append(keyParts, tableName)
	for _, field := range keyFields {
		value, ok := item[field]
		if !ok {
			return "", fmt.Errorf("missing key field %s", field)
		}
		keyParts = append(keyParts, fmt.Sprintf("%v", normalizeRedisValue(value)))
	}
	return strings.Join(keyParts, ":"), nil
}

func normalizeRedisValue(value interface{}) interface{} {
	switch v := value.(type) {
	case []byte:
		return string(v)
	default:
		return value
	}
}

// flushToRedis 将批量数据刷新到Redis(带重试机制)
func secondIndexKey(name string) string {
	if strings.HasPrefix(name, "keys_") {
		return name
	}
	return "keys_" + name
}

func (b *BaseWriter) flushToRedis(ctx context.Context, batchData map[string]interface{}) error {
	for key, value := range batchData {
		stringMap, ok := value.(map[string]interface{})
		if !ok {
			return fmt.Errorf("数据格式错误: key=%s", key)
		}

		// 带重试的写入
		var err error
		for retry := 0; retry < MaxRetryTimes; retry++ {
			// 使用HSET写入hash
			err = b.redisCli.Client.HSet(ctx, key, stringMap).Err()
			if err == nil {
				break
			}

			loggerFromContext(ctx).Warnf("写入Redis失败 [key=%s], 重试次数: %d, 错误: %v", key, retry+1, err)
			time.Sleep(time.Duration(RetryInterval) * time.Millisecond)
		}

		if err != nil {
			return fmt.Errorf("写入Redis失败(已重试%d次) [key=%s]: %w", MaxRetryTimes, key, err)
		}
	}

	return nil
}

// updateSecondIndex 更新二级索引
func (b *BaseWriter) updateSecondIndex(ctx context.Context, tableName string, keys []string) error {
	indexKey := secondIndexKey(tableName)
	keys = normalizeSecondIndexKeys(keys)
	indexValue := strings.Join(keys, ";")

	// 写入二级索引
	err := b.redisCli.Client.Set(ctx, indexKey, indexValue, 0).Err()
	if err != nil {
		return fmt.Errorf("更新二级索引失败 [key=%s]: %w", indexKey, err)
	}

	loggerFromContext(ctx).Infof("表 %s 二级索引更新完成,共 %d 个keys", tableName, len(keys))
	return nil
}

func normalizeSecondIndexKeys(keys []string) []string {
	seen := make(map[string]struct{}, len(keys))
	result := make([]string, 0, len(keys))
	for _, key := range keys {
		key = strings.TrimSpace(key)
		if key == "" {
			continue
		}
		if _, exists := seen[key]; exists {
			continue
		}
		seen[key] = struct{}{}
		result = append(result, key)
	}
	sort.Strings(result)
	return result
}

// querySecondIndex 查询二级索引
func (b *BaseWriter) querySecondIndex(ctx context.Context, tableName string) ([]string, error) {
	indexKey := secondIndexKey(tableName)

	// 检查二级索引是否存在
	exists, err := b.redisCli.Client.Exists(ctx, indexKey).Result()
	if err != nil {
		return nil, fmt.Errorf("检查二级索引失败: %w", err)
	}

	if exists == 0 {
		// 二级索引不存在
		return nil, nil
	}

	// 读取二级索引
	indexValue, err := b.redisCli.Client.Get(ctx, indexKey).Result()
	if err != nil {
		return nil, fmt.Errorf("读取二级索引失败: %w", err)
	}

	// 解析keys(分号分隔)
	keys := splitString(indexValue, ';')
	return keys, nil
}

// splitString 分割字符串
func (b *BaseWriter) addSecondIndexKey(ctx context.Context, indexName string, key string) error {
	if indexName == "" || key == "" {
		return nil
	}

	keys, err := b.querySecondIndex(ctx, indexName)
	if err != nil {
		return err
	}

	for _, existingKey := range keys {
		if existingKey == key {
			return nil
		}
	}

	keys = append(keys, key)
	return b.updateSecondIndex(ctx, indexName, keys)
}

func (b *BaseWriter) removeSecondIndexKey(ctx context.Context, indexName string, key string) error {
	if indexName == "" || key == "" {
		return nil
	}

	keys, err := b.querySecondIndex(ctx, indexName)
	if err != nil {
		return err
	}
	if len(keys) == 0 {
		return nil
	}

	newKeys := make([]string, 0, len(keys))
	for _, existingKey := range keys {
		if existingKey != "" && existingKey != key {
			newKeys = append(newKeys, existingKey)
		}
	}

	if len(newKeys) == len(keys) {
		return nil
	}
	return b.updateSecondIndex(ctx, indexName, newKeys)
}

func (b *BaseWriter) updateSecondIndexKeys(ctx context.Context, indexName string, addKeys []string, removeKeys []string) error {
	if indexName == "" || (len(addKeys) == 0 && len(removeKeys) == 0) {
		return nil
	}

	keys, err := b.querySecondIndex(ctx, indexName)
	if err != nil {
		return err
	}

	keySet := make(map[string]bool, len(keys)+len(addKeys))
	newKeys := make([]string, 0, len(keys)+len(addKeys))
	removeSet := make(map[string]bool, len(removeKeys))
	for _, key := range removeKeys {
		if key != "" {
			removeSet[key] = true
		}
	}

	changed := false
	for _, key := range keys {
		if key == "" {
			continue
		}
		if removeSet[key] {
			changed = true
			continue
		}
		if !keySet[key] {
			keySet[key] = true
			newKeys = append(newKeys, key)
		}
	}

	for _, key := range addKeys {
		if key == "" || keySet[key] {
			continue
		}
		keySet[key] = true
		newKeys = append(newKeys, key)
		changed = true
	}

	if !changed {
		return nil
	}
	return b.updateSecondIndex(ctx, indexName, newKeys)
}

func splitString(s string, delimiter byte) []string {
	if s == "" {
		return []string{}
	}

	var result []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == delimiter {
			result = append(result, s[start:i])
			start = i + 1
		}
	}
	// 添加最后一个片段
	result = append(result, s[start:])
	return result
}
