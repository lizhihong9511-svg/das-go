package utils

import (
	"context"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/redis/go-redis/v9"
	"time"
)

// SplitCount 分批处理的数量，避免单次请求过大
const SplitCount = 100

// HPipGetData2Map 批量从Redis获取Hash数据并转换为Map
// 参数 keys: Redis Key集合
// 返回: map[key]map[field]value 的嵌套Map
func HPipGetData2Map(ctx context.Context, client *redis.Client, keys []string) (map[string]map[string]string, error) {
	if len(keys) == 0 {
		return make(map[string]map[string]string), nil
	}

	startTime := time.Now()
	log.Debugf("hPipGetData2Map 开始执行, keys数量: %d", len(keys))

	// 将keys分批处理
	splitList := splitSlice(keys, SplitCount)
	resultList := make([]interface{}, 0, len(splitList)*SplitCount)

	// 分批获取数据
	for _, keyList := range splitList {
		list, err := HPipGetData(ctx, client, keyList)
		if err != nil {
			log.Errorf("hPipGetData2Map 批量获取Redis数据失败: %v", err)
			return nil, err
		}
		resultList = append(resultList, list...)

		// 释放CPU，避免阻塞
		time.Sleep(1 * time.Millisecond)
	}

	// 组装结果
	resultMap := make(map[string]map[string]string)
	resultIndex := 0

	for _, keyList := range splitList {
		for _, key := range keyList {
			if resultIndex < len(resultList) {
				o := resultList[resultIndex]
				resultIndex++

				// 检查结果不为空
				if o != nil {
					if fieldMap, ok := convertToMapStringString(o); ok {
						resultMap[key] = fieldMap
					}
				}
			}
		}
	}

	elapsed := time.Since(startTime)
	log.Debugf("hPipGetData2Map 执行完成, 耗时: %v, 返回数据量: %d", elapsed, len(resultMap))

	return resultMap, nil
}

// HPipGetData 使用Pipeline批量获取Redis Hash数据（单批）
// 对应Java的 hPipGetData 方法
// 参数 client: Redis客户端
// 参数 keys: Redis Key集合
// 返回: 每个key对应的Hash数据列表
func HPipGetData(ctx context.Context, client *redis.Client, keys []string) ([]interface{}, error) {
	if len(keys) == 0 {
		return []interface{}{}, nil
	}

	startTime := time.Now()
	log.Debugf("HPipGetData 开始执行, keys数量: %d", len(keys))

	// 使用Pipeline批量执行HGETALL

	pipe := client.Pipeline()
	cmds := make([]*redis.MapStringStringCmd, len(keys))

	for i, key := range keys {
		cmds[i] = pipe.HGetAll(ctx, key)
	}

	_, err := pipe.Exec(ctx)
	if err != nil {
		return nil, err
	}

	// 提取结果
	results := make([]interface{}, len(keys))
	for i, cmd := range cmds {
		results[i] = cmd.Val()
	}

	elapsed := time.Since(startTime)
	log.Debugf("HPipGetData 执行完成, 耗时: %v", elapsed)

	return results, nil
}

// splitSlice 将切片分批
func splitSlice(slice []string, batchSize int) [][]string {
	if len(slice) == 0 {
		return nil
	}

	var batches [][]string
	for batchSize < len(slice) {
		slice, batches = slice[batchSize:], append(batches, slice[0:batchSize:batchSize])
	}
	batches = append(batches, slice)

	return batches
}

// convertToMapStringString 将interface{}转换为map[string]string
func convertToMapStringString(o interface{}) (map[string]string, bool) {
	if o == nil {
		return nil, false
	}

	// go-redis 的 HGetAll 返回的是 map[string]string
	if m, ok := o.(map[string]string); ok {
		return m, true
	}

	// 如果是其他类型，记录警告
	log.Warnf("convertToMapStringString 未知类型: %T", o)
	return nil, false
}

// HScanAllToMap 获取Hash所有字段到Map
func HScanAllToMap(ctx context.Context, client *redis.Client, key string) map[string]string {
	result, err := client.HGetAll(ctx, key).Result()
	if err != nil {
		log.Errorf("HGetAll失败 key=%s, err=%v", key, err)
		return make(map[string]string)
	}

	if result == nil {
		return make(map[string]string)
	}

	return result
}

// HMSet 批量设置Hash字段
func HMSet(ctx context.Context, client *redis.Client, key string, mapData map[string]string) bool {
	if len(mapData) == 0 {
		return false
	}

	_, err := client.HMSet(ctx, key, mapData).Result()
	if err != nil {
		log.Errorf("HMSet失败 key=%s, err=%v", key, err)
		return false
	}

	return true
}

// ScanKeys 使用SCAN命令匹配Redis key
// 对应Java的 redisDb0Service.matchKeyToSet(matchKey)
// 参数 ctx: 上下文
// 参数 client: Redis客户端（go-redis原生客户端）
// 参数 pattern: 匹配模式，如 "t_base_station:*"
// 返回: 匹配到的key列表
func ScanKeys(ctx context.Context, client *redis.Client, pattern string) ([]string, error) {
	keys := make([]string, 0)
	var cursor uint64

	for {
		batch, nextCursor, err := client.Scan(ctx, cursor, pattern, 100).Result()
		if err != nil {
			return keys, err
		}

		keys = append(keys, batch...)
		cursor = nextCursor

		if cursor == 0 {
			break
		}
	}

	return keys, nil
}

// HGetMultiByKey 批量获取Redis Hash数据
// 对应Java的 redisDb0Service.hGetMutilByKey(tmpKeySet)
// 参数 ctx: 上下文
// 参数 client: Redis客户端（go-redis原生客户端）
// 参数 keys: Redis Key集合
// 返回: map[key]map[field]value 的嵌套Map
func HGetMultiByKey(ctx context.Context, client *redis.Client, keys []string) (map[string]map[string]string, error) {
	if len(keys) == 0 {
		return make(map[string]map[string]string), nil
	}

	resultMap := make(map[string]map[string]string)

	// 使用Pipeline批量执行HGETALL
	pipe := client.Pipeline()
	cmds := make([]*redis.MapStringStringCmd, len(keys))

	for i, key := range keys {
		cmds[i] = pipe.HGetAll(ctx, key)
	}

	if _, err := pipe.Exec(ctx); err != nil {
		return nil, err
	}

	// 提取结果
	for i, cmd := range cmds {
		valueMap := cmd.Val()
		if len(valueMap) > 0 {
			resultMap[keys[i]] = valueMap
		}
	}

	return resultMap, nil
}
