package utils

import (
	"sync"
)

// CacheUtil 缓存工具类，使用Go的sync.Map实现线程安全的缓存操作
type CacheUtil struct {
	cache       sync.Map // map[string]map[string]interface{}
	replaceLock sync.Mutex
}

// ReplaceByPrefixes 原子替换指定前缀的数据。
// 读取方要么拿到完整旧快照，要么拿到完整新快照，不会观察到先删后写的中间状态。
func (c *CacheUtil) ReplaceByPrefixes(cacheTypeKey string, prefixes []string, replacements map[string]interface{}) {
	c.replaceLock.Lock()
	defer c.replaceLock.Unlock()

	newCache := &sync.Map{}
	oldCache := c.GetCache(cacheTypeKey)
	if oldCache != nil {
		oldCache.Range(func(key, value interface{}) bool {
			keyStr, ok := key.(string)
			if !ok || !hasAnyPrefix(keyStr, prefixes) {
				newCache.Store(key, value)
			}
			return true
		})
	}

	for key, value := range replacements {
		newCache.Store(key, value)
	}
	c.cache.Store(cacheTypeKey, newCache)
}

func hasAnyPrefix(value string, prefixes []string) bool {
	for _, prefix := range prefixes {
		if len(value) >= len(prefix) && value[:len(prefix)] == prefix {
			return true
		}
	}
	return false
}

// GlobalCache 全局缓存实例
var GlobalCache = NewCacheUtil()

// NewCacheUtil 创建新的缓存工具实例
func NewCacheUtil() *CacheUtil {
	return &CacheUtil{
		cache: sync.Map{},
	}
}

// CreateCache 创建某一类型的缓存
// cacheTypeKey: 缓存类型key
// 返回值: true表示创建成功，false表示已存在
func (c *CacheUtil) CreateCache(cacheTypeKey string) bool {
	// 检查缓存是否已存在
	if _, exists := c.cache.Load(cacheTypeKey); exists {
		return false
	}

	// 创建新的子缓存
	subCache := sync.Map{}
	c.cache.Store(cacheTypeKey, &subCache)
	return true
}

// CreateSubCache 创建某个缓存类型下的子缓存
// cacheKey: 缓存key
// subCacheTypeKey: 子缓存key
// 返回值: true表示创建成功，false表示已存在
func (c *CacheUtil) CreateSubCache(cacheKey, subCacheTypeKey string) bool {
	// 获取父缓存
	parentCache, exists := c.cache.Load(cacheKey)
	if !exists {
		// 如果父缓存不存在，先创建父缓存
		if !c.CreateCache(cacheKey) {
			return false
		}
		parentCache, _ = c.cache.Load(cacheKey)
	}

	// 类型断言
	parentMap, ok := parentCache.(*sync.Map)
	if !ok {
		return false
	}

	// 检查子缓存是否已存在
	if _, exists := parentMap.Load(subCacheTypeKey); exists {
		return false
	}

	// 创建新的子缓存
	subCache := sync.Map{}
	parentMap.Store(subCacheTypeKey, &subCache)
	return true
}

// GetCache 获取某一类型的缓存
// cacheTypeKey: 缓存类型key
// 返回值: 对应的子缓存map
func (c *CacheUtil) GetCache(cacheTypeKey string) *sync.Map {
	if cache, exists := c.cache.Load(cacheTypeKey); exists {
		return cache.(*sync.Map)
	}
	return nil
}

// Get 获取某一类型缓存的某一key的值
// cacheTypeKey: 缓存类型key
// entityKey: 实体类的key
// 返回值: 对应的值，如果不存在则返回nil
func (c *CacheUtil) Get(cacheTypeKey, entityKey string) interface{} {
	cache := c.GetCache(cacheTypeKey)
	if cache != nil {
		if value, exists := cache.Load(entityKey); exists {
			return value
		}
	}
	return nil
}

// Put 存入某一类型缓存的某一key的值
// cacheTypeKey: 缓存类型key
// key: 实体类的key
// value: 存入的值
func (c *CacheUtil) Put(cacheTypeKey, key string, value interface{}) {
	cache := c.GetCache(cacheTypeKey)
	if cache != nil {
		cache.Store(key, value)
	}
}

// PutAll 存入某一类型缓存，通过map方式，会把map里的key-value展开
// cacheTypeKey: 缓存类型key
// m: 要存入的map
func (c *CacheUtil) PutAll(cacheTypeKey string, m map[string]interface{}) {
	cache := c.GetCache(cacheTypeKey)
	if cache != nil {
		for k, v := range m {
			cache.Store(k, v)
		}
	} else {
		// 如果缓存不存在，则创建一个新的缓存并存储
		newCache := sync.Map{}
		for k, v := range m {
			newCache.Store(k, v)
		}
		c.cache.Store(cacheTypeKey, &newCache)
	}
}

// Remove 移除某一类型所有的缓存
// cacheTypeKey: 缓存类型key
// 返回值: true表示移除成功，false表示移除失败
func (c *CacheUtil) Remove(cacheTypeKey string) bool {
	_, exists := c.cache.Load(cacheTypeKey)
	if !exists {
		return false
	}

	c.cache.Delete(cacheTypeKey)
	return true
}

// Clear 清空某一类型所有的缓存
// cacheTypeKey: 缓存类型key
func (c *CacheUtil) Clear(cacheTypeKey string) {
	cache := c.GetCache(cacheTypeKey)
	if cache != nil {
		// 遍历并删除所有元素
		cache.Range(func(key, value interface{}) bool {
			cache.Delete(key)
			return true
		})
	}
}

// ClearKey 清空某一类型中某一个key的缓存
// cacheTypeKey: 缓存类型key
// key: 要清空的key
func (c *CacheUtil) ClearKey(cacheTypeKey, key string) {
	cache := c.GetCache(cacheTypeKey)
	if cache != nil {
		// 删除key
		cache.Delete(key)
		// 重新创建一个空的map
		newMap := sync.Map{}
		cache.Store(key, &newMap)
	}
}

// RemoveKey 移除某一类型的某一key的缓存
// cacheTypeKey: 某一类型缓存的key
// key: 某一实体的key
// 返回值: true表示移除成功，false表示移除失败
func (c *CacheUtil) RemoveKey(cacheTypeKey, key string) bool {
	cache := c.GetCache(cacheTypeKey)
	if cache != nil {
		_, exists := cache.Load(key)
		if exists {
			cache.Delete(key)
			return true
		}
	}
	return false
}

// GetAllCacheAsMap 获取缓存的所有内容
// 返回值: 所有缓存内容的map
func (c *CacheUtil) GetAllCacheAsMap() map[string]*sync.Map {
	result := make(map[string]*sync.Map)
	c.cache.Range(func(key, value interface{}) bool {
		k, ok := key.(string)
		if !ok {
			return true
		}
		v, ok := value.(*sync.Map)
		if !ok {
			return true
		}
		result[k] = v
		return true
	})
	return result
}

// GetValuesByMatchKey 通过某一类型的key和某一实体的key模糊匹配得到所有的值
// cacheTypeKey: 某一类型缓存的key
// entityKey: 某一实体的key
// 返回值: 匹配的值列表
func (c *CacheUtil) GetValuesByMatchKey(cacheTypeKey, entityKey string) []interface{} {
	var matchList []interface{}
	cache := c.GetCache(cacheTypeKey)
	if cache != nil {
		cache.Range(func(key, value interface{}) bool {
			k, ok := key.(string)
			if ok && contains(k, entityKey) {
				matchList = append(matchList, value)
			}
			return true
		})
	}
	return matchList
}

// GetMapByMatchKey 通过某一类型的key获取对应的结果
// cacheTypeKey: 某一类型缓存的key
// entityKey: 某一实体的key
// 返回值: 匹配的键值对map
func (c *CacheUtil) GetMapByMatchKey(cacheTypeKey, entityKey string) map[string]interface{} {
	resultMap := make(map[string]interface{})
	cache := c.GetCache(cacheTypeKey)
	if cache != nil {
		cache.Range(func(key, value interface{}) bool {
			k, ok := key.(string)
			if ok && contains(k, entityKey) {
				resultMap[k] = value
			}
			return true
		})
	}
	return resultMap
}

// contains 辅助函数，判断字符串s是否包含substr
func contains(s, substr string) bool {
	if len(substr) == 0 {
		return true
	}
	if len(s) < len(substr) {
		return false
	}
	for i := 0; i <= len(s)-len(substr); i++ {
		match := true
		for j := 0; j < len(substr); j++ {
			if s[i+j] != substr[j] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}
