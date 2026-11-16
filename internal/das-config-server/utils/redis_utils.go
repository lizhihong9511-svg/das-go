package utils

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/redis/go-redis/v9"
)

// SplitCount 分批处理的数量，避免单次请求过大
const SplitCount = 100

// HPipGetData2Map 批量从Redis获取Hash数据并转换为Map
// 参数 keys: Redis Key集合
// 返回: map[key]map[field]value 的嵌套Map
// 说明: Redis 中不存在的 key（以及字段为空的 hash）不会出现在返回结果中，
// 调用方可用 map 索引的"是否存在"直接判断该 key 是否有数据，无需再判空 map。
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
						// key 在 Redis 中不存在时，HGetAll 返回空 map；
						// 这里直接跳过不赋值，避免调用方拿到"存在但内容为空"的假数据
						//（与 HGetMultiByKey 的处理方式保持一致）。
						if len(fieldMap) > 0 {
							resultMap[key] = fieldMap
						}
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

// PipGetData2Map 批量获取String类型Value并转换为Map
// 对应Java的 pipGetData2Map 方法
// 参数 ctx: 上下文
// 参数 client: Redis客户端
// 参数 keys: Redis键集合
// 返回: key->value的Map
func PipGetData2Map(ctx context.Context, client *redis.Client, keys []string) (map[string]string, error) {
	if len(keys) == 0 {
		return make(map[string]string), nil
	}

	startTime := time.Now()
	log.Debugf("PipGetData2Map 开始执行, keys数量: %d", len(keys))

	resultMap := make(map[string]string)

	// 分批次处理（避免单次操作量过大）
	const SPLIT_COUNT = 500
	batchKeysList := splitSlice(keys, SPLIT_COUNT)

	for _, batchKeys := range batchKeysList {
		// 使用管道批量获取Value
		batchValues, err := PipGetData(ctx, client, batchKeys)
		if err != nil {
			log.Errorf("PipGetData批量获取失败: %v", err)
			continue
		}

		// 将结果绑定到Key，并合并到Map
		for i, key := range batchKeys {
			if i >= len(batchValues) {
				break
			}

			valueObj := batchValues[i]
			if valueObj == nil {
				log.Debugf("Key %s 不存在或值为 Null", key)
				continue
			}

			// 处理不同类型的值
			switch v := valueObj.(type) {
			case string:
				if v != "" {
					resultMap[key] = v
				}
			case []byte:
				value := string(v)
				if value != "" {
					resultMap[key] = value
				}
			default:
				// 尝试转换为string
				value := fmt.Sprintf("%v", v)
				if value != "" {
					resultMap[key] = value
				}
				log.Warnf("Key %s 的Value类型异常，实际类型: %T", key, valueObj)
			}
		}
	}

	elapsed := time.Since(startTime)
	log.Debugf("PipGetData2Map 执行完成, 耗时: %v, 返回数据量: %d", elapsed, len(resultMap))

	return resultMap, nil
}

// PipGetData 使用Pipeline批量获取Redis String数据（单批）
// 对应Java的 pipGetData 方法
// 参数 ctx: 上下文
// 参数 client: Redis客户端
// 参数 keys: Redis键集合
// 返回: 每个key对应的Value列表
func PipGetData(ctx context.Context, client *redis.Client, keys []string) ([]interface{}, error) {
	if len(keys) == 0 {
		return []interface{}{}, nil
	}

	startTime := time.Now()
	log.Debugf("PipGetData 开始执行, keys数量: %d", len(keys))

	// 使用Pipeline批量执行GET
	pipe := client.Pipeline()
	cmds := make([]*redis.StringCmd, len(keys))

	for i, key := range keys {
		cmds[i] = pipe.Get(ctx, key)
	}

	_, err := pipe.Exec(ctx)
	if err != nil && err != redis.Nil {
		// redis.Nil表示部分key不存在，这不算错误
		if err != redis.Nil {
			return nil, err
		}
	}

	// 提取结果
	results := make([]interface{}, len(keys))
	for i, cmd := range cmds {
		val, err := cmd.Result()
		if err == nil {
			results[i] = val
		} else if err == redis.Nil {
			results[i] = nil
		} else {
			log.Errorf("获取key %s 失败: %v", keys[i], err)
			results[i] = nil
		}
	}

	elapsed := time.Since(startTime)
	log.Debugf("PipGetData 执行完成, 耗时: %v", elapsed)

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

// HSetData 写入Redis Hash数据
// 参数 ctx: 上下文
// 参数 client: Redis客户端
// 参数 key: Redis Key
// 参数 data: 要写入的数据 map[field]value
// 返回: 是否成功
func HSetData(ctx context.Context, client *redis.Client, key string, data map[string]interface{}) bool {
	if client == nil {
		log.Error("Redis客户端未初始化")
		return false
	}

	if err := client.HSet(ctx, key, data).Err(); err != nil {
		log.Errorf("写入Redis失败: key=%s, error=%v", key, err)
		return false
	}

	return true
}

// DelKey 删除Redis key
// 参数 ctx: 上下文
// 参数 client: Redis客户端
// 参数 key: 要删除的key
// 返回: 是否成功
func DelKey(ctx context.Context, client *redis.Client, key string) bool {
	if client == nil {
		log.Error("Redis客户端未初始化")
		return false
	}

	if err := client.Del(ctx, key).Err(); err != nil {
		log.Errorf("删除Redis key失败: key=%s, error=%v", key, err)
		return false
	}

	return true
}

// HasKey 检查Redis key是否存在
// 参数 ctx: 上下文
// 参数 client: Redis客户端
// 参数 key: 要检查的key
// 返回: 是否存在
func HasKey(ctx context.Context, client *redis.Client, key string) bool {
	if client == nil {
		log.Error("Redis客户端未初始化")
		return false
	}

	exists, err := client.Exists(ctx, key).Result()
	if err != nil {
		log.Errorf("检查Redis key失败: key=%s, error=%v", key, err)
		return false
	}

	return exists > 0
}

// HGetAllData 获取Redis Hash的所有数据
// 参数 ctx: 上下文
// 参数 client: Redis客户端
// 参数 key: Redis Key
// 返回: map[field]value 和 error
func HGetAllData(ctx context.Context, client *redis.Client, key string) (map[string]string, error) {
	if client == nil {
		log.Error("Redis客户端未初始化")
		return nil, fmt.Errorf("Redis客户端未初始化")
	}

	dataMap, err := client.HGetAll(ctx, key).Result()
	if err != nil {
		log.Errorf("获取Redis数据失败: key=%s, error=%v", key, err)
		return nil, err
	}

	return dataMap, nil
}

// HGet 获取Redis Hash的单个字段值
// 参数 ctx: 上下文
// 参数 client: Redis客户端
// 参数 key: Redis Key
// 参数 field: 字段名
// 返回: 字段值和 error
func HGet(ctx context.Context, client *redis.Client, key string, field string) (string, error) {
	if client == nil {
		log.Error("Redis客户端未初始化")
		return "", fmt.Errorf("Redis客户端未初始化")
	}

	value, err := client.HGet(ctx, key, field).Result()
	if err != nil {
		if err == redis.Nil {
			return "", nil // key或field不存在
		}
		log.Errorf("获取Redis Hash字段失败: key=%s, field=%s, error=%v", key, field, err)
		return "", err
	}

	return value, nil
}

// HSet 设置Redis Hash的单个字段值
// 参数 ctx: 上下文
// 参数 client: Redis客户端
// 参数 key: Redis Key
// 参数 field: 字段名
// 参数 value: 字段值
// 返回: 是否成功
func HSet(ctx context.Context, client *redis.Client, key string, field string, value string) bool {
	if client == nil {
		log.Error("Redis客户端未初始化")
		return false
	}

	if err := client.HSet(ctx, key, field, value).Err(); err != nil {
		log.Errorf("设置Redis Hash字段失败: key=%s, field=%s, error=%v", key, field, err)
		return false
	}

	return true
}

// ParseYcFloatValue 从Redis遥测数据中解析浮点数值
// 参数 ycMap: Redis遥测数据Map
// 参数 key: Redis键
// 返回: 解析后的浮点数值指针，如果数据无效则返回nil
func ParseYcFloatValue(ycMap map[string]map[string]string, key string) (float64, bool) {
	ycData, exists := ycMap[key]
	if !exists || ycData == nil {
		return 0, false
	}

	// 校验质量码是否为"1"（有效值）
	if quality, ok := ycData["quality"]; !ok || quality != "1" {
		return 0, false
	}

	// 获取并解析value值
	if valueStr, ok := ycData["value"]; ok && valueStr != "" {
		if value, err := strconv.ParseFloat(valueStr, 64); err == nil {
			return value, true
		}
	}

	return 0, false
}

// ParseYcFloatValue 从Redis遥测数据中解析int数值
// 参数 ycMap: Redis遥测数据Map
// 参数 key: Redis键
// 返回: 解析后的int数值指针，如果数据无效则返回nil
func ParseYxIntValue(yxMap map[string]map[string]string, key string) (int64, bool) {
	yxData, exists := yxMap[key]
	if !exists || yxData == nil {
		return 0, false
	}

	// 校验质量码是否为"1"（有效值）
	if quality, ok := yxData["quality"]; !ok || quality != "1" {
		return 0, false
	}

	// 获取并解析value值
	if valueStr, ok := yxData["value"]; ok && valueStr != "" {
		if value, err := strconv.ParseInt(valueStr, 10, 64); err == nil {
			return value, true
		}
	}

	return 0, false
}

// HPipGetValueByFields 使用 Pipeline 批量获取指定 Hash 字段
// 参数 client: Redis客户端
// 参数 keys: Redis Key集合
// 参数 fields: 要获取的字段列表
// 返回: [][]string，每个子数组对应一个Key的字段值
func HPipGetValueByFields(ctx context.Context, client *redis.Client, keys []string, fields []string) ([][]string, error) {
	if len(keys) == 0 {
		return nil, nil
	}

	// 使用 Pipeline 批量执行 HMGET
	pipe := client.Pipeline()
	cmds := make([]*redis.SliceCmd, len(keys))

	for i, key := range keys {
		cmds[i] = pipe.HMGet(ctx, key, fields...)
	}

	_, err := pipe.Exec(ctx)
	if err != nil && err != redis.Nil {
		return nil, fmt.Errorf("pipeline执行失败: %w", err)
	}

	// 提取结果
	results := make([][]string, 0, len(keys))
	for _, cmd := range cmds {
		vals, err := cmd.Result()
		if err != nil {
			// 单个 Key 失败不影响整体
			log.Warnf("HMGet失败: %v", err)
			results = append(results, nil)
			continue
		}

		// 转换为 []string
		strVals := make([]string, len(vals))
		for i, v := range vals {
			if v != nil {
				strVals[i] = fmt.Sprintf("%v", v)
			}
		}
		results = append(results, strVals)
	}

	return results, nil
}

// BatchSlice 将切片分批（泛型版本）
func BatchSlice[T any](slice []T, size int) [][]T {
	if len(slice) == 0 {
		return nil
	}

	var batches [][]T
	for i := 0; i < len(slice); i += size {
		end := i + size
		if end > len(slice) {
			end = len(slice)
		}
		batches = append(batches, slice[i:end])
	}

	return batches
}

// Set 设置Redis String类型的key-value
// 对应Java: redisUtil.set(key, value)
// 参数 ctx: 上下文
// 参数 client: Redis客户端
// 参数 key: Redis Key
// 参数 value: 要设置的值（可以是任意类型，会自动序列化）
// 返回: 是否成功
func Set(ctx context.Context, client *redis.Client, key string, value interface{}) bool {
	if client == nil {
		log.Error("Redis客户端未初始化")
		return false
	}

	// 如果不是字符串，需要序列化
	var strValue string
	switch v := value.(type) {
	case string:
		strValue = v
	default:
		// 对于结构体等复杂类型，序列化为JSON
		jsonBytes, err := json.Marshal(value)
		if err != nil {
			log.Errorf("序列化Redis值失败: key=%s, error=%v", key, err)
			return false
		}
		strValue = string(jsonBytes)
	}

	if err := client.Set(ctx, key, strValue, 0).Err(); err != nil {
		log.Errorf("设置Redis String失败: key=%s, error=%v", key, err)
		return false
	}

	return true
}

// Get 获取Redis String类型的value
// 对应Java: redisUtil.get(key, Class)
// 参数 ctx: 上下文
// 参数 client: Redis客户端
// 参数 key: Redis Key
// 返回: value字符串和 error
func Get(ctx context.Context, client *redis.Client, key string) (string, error) {
	if client == nil {
		log.Error("Redis客户端未初始化")
		return "", fmt.Errorf("Redis客户端未初始化")
	}

	value, err := client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return "", nil // key不存在
		}
		log.Errorf("获取Redis String失败: key=%s, error=%v", key, err)
		return "", err
	}

	return value, nil
}

// Del 删除Redis key
// 对应Java: redisUtil.del(key)
// 参数 ctx: 上下文
// 参数 client: Redis客户端
// 参数 key: 要删除的key
// 返回: 是否成功
func Del(ctx context.Context, client *redis.Client, key string) bool {
	if client == nil {
		log.Error("Redis客户端未初始化")
		return false
	}

	if err := client.Del(ctx, key).Err(); err != nil {
		log.Errorf("删除Redis key失败: key=%s, error=%v", key, err)
		return false
	}

	return true
}

// LPush 从左侧推入Redis列表
// 对应Java: redisUtil.lSet(key, value)
// 参数 ctx: 上下文
// 参数 client: Redis客户端
// 参数 key: Redis Key
// 参数 value: 要推入的值
// 返回: 是否成功
func LPush(ctx context.Context, client *redis.Client, key string, value interface{}) bool {
	if client == nil {
		log.Error("Redis客户端未初始化")
		return false
	}

	// 序列化值
	var strValue string
	switch v := value.(type) {
	case string:
		strValue = v
	default:
		jsonBytes, err := json.Marshal(value)
		if err != nil {
			log.Errorf("序列化Redis列表值失败: key=%s, error=%v", key, err)
			return false
		}
		strValue = string(jsonBytes)
	}

	if err := client.LPush(ctx, key, strValue).Err(); err != nil {
		log.Errorf("推入Redis列表失败: key=%s, error=%v", key, err)
		return false
	}

	return true
}

// HMGetAll 获取Redis Hash的所有字段和值，返回map[string]interface{}
// 对应Java: redisDb0Service.hmKv(key)
// 参数 ctx: 上下文
// 参数 client: Redis客户端
// 参数 key: Redis Key
// 返回: map[field]value
func HMGetAll(ctx context.Context, client *redis.Client, key string) map[string]interface{} {
	if client == nil {
		log.Error("Redis客户端未初始化")
		return nil
	}

	dataMap, err := client.HGetAll(ctx, key).Result()
	if err != nil {
		log.Errorf("获取Redis Hash失败: key=%s, error=%v", key, err)
		return nil
	}

	// 转换为map[string]interface{}
	result := make(map[string]interface{})
	for k, v := range dataMap {
		result[k] = v
	}

	return result
}

// HSetPipelined hash的管道的set方法
func HSetPipelined(ctx context.Context, redisClient *redis.Client, mapData map[string]map[string]string) error {
	if len(mapData) == 0 {
		return nil
	}

	// 使用pipeline进行批量操作
	pipe := redisClient.Pipeline()

	for key, val := range mapData {
		if len(val) > 0 {
			hashes := make(map[string]interface{})
			for hashKey, hashVal := range val {
				hashes[hashKey] = hashVal
			}

			if len(hashes) > 0 {
				pipe.HMSet(ctx, key, hashes)
			}
		}
	}

	// 执行管道中的所有命令
	_, err := pipe.Exec(ctx)
	if err != nil {
		return err
	}

	return nil
}
