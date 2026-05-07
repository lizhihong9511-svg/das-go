package service

import (
	"context"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"strings"
	"sync"
)

// cacheService 缓存服务实现
// 对应Java的 CacheServiceImpl 类
type cacheService struct {
	srv        srv_interface.Service
	cacheUtil  *utils.CacheUtil
	redisMutex sync.Mutex
}

// NewCacheService 创建缓存服务实例
// 对应Java的 @Service 注解和依赖注入
func NewCacheService(srv srv_interface.Service) srv_interface.CacheService {
	svc := &cacheService{
		srv:       srv,
		cacheUtil: utils.GlobalCache,
	}

	// 启动时初始化缓存（对应Java的 @PostConstruct）
	svc.init()

	return svc
}

// init 从Redis中把相关的表数据加载到本地缓存
// 对应Java的 @PostConstruct init() 方法
func (s *cacheService) init() {
	s.redisMutex.Lock()
	defer s.redisMutex.Unlock()

	log.Info("开始从Redis加载基础配置数据到本地缓存...")

	// 获取Redis DB0实例（对应Java的 redisDbUtil.getRedisTemplateByDb(OperatorConstant.REDIS_BASEDATA_DB_NO)）
	redisMgr := datasource.GetRedisManager()
	if redisMgr == nil {
		log.Error("Redis管理器未初始化")
		return
	}

	// 获取DB0实例，对应Java的0号数据库
	redisClient, err := redisMgr.GetClient("DB0")
	if err != nil {
		log.Errorf("获取Redis DB0实例失败: %v", err)
		return
	}

	ctx := context.Background()
	tbMap := make(map[string]interface{})

	// 遍历所有基础配置表的key（对应Java的反射获取TBaseKeyConstant字段）
	for _, tbKey := range common.TBaseKeys {
		if tbKey == "" {
			continue
		}

		matchKey := tbKey + common.SYMBOL_STAR
		log.Debugf("加载缓存表: %s", matchKey)

		// 使用SCAN命令匹配所有key（对应Java的 redisDb0Service.matchKeyToSet(matchKey)）
		redisKeySet, err := utils.ScanKeys(ctx, redisClient.Client, matchKey)
		if err != nil {
			log.Errorf("扫描Redis key失败: %s, 错误: %v", matchKey, err)
			continue
		}

		if len(redisKeySet) == 0 {
			log.Infof("缓存表key: %s, 数量: 0", matchKey)
			continue
		}

		// 分批获取数据，每批10000条（对应Java的批量处理逻辑）
		dataTotalSize := 0
		tmpKeySet := make([]string, 0)
		size := 0
		index := 0

		for _, key := range redisKeySet {
			tmpKeySet = append(tmpKeySet, key)
			size++

			if size >= 10000 {
				index++
				dataFromRedisMap, err := utils.HGetMultiByKey(ctx, redisClient.Client, tmpKeySet)
				if err != nil {
					log.Errorf("批量获取Redis数据失败: %v", err)
				} else if len(dataFromRedisMap) > 0 {
					dataTotalSize += len(dataFromRedisMap)
					for k, v := range dataFromRedisMap {
						// 将map[string]string转换为map[string]interface{}
						valueMap := make(map[string]interface{})
						for mk, mv := range v {
							valueMap[mk] = mv
						}
						tbMap[k] = valueMap
					}
				} else {
					log.Warnf("#%d# 缓存表数据大小: 0", index)
				}
				size = 0
				tmpKeySet = make([]string, 0)
			}
		}

		// 处理剩余的数据
		if len(tmpKeySet) > 0 {
			index++
			dataFromRedisMap, err := utils.HGetMultiByKey(ctx, redisClient.Client, tmpKeySet)
			if err != nil {
				log.Errorf("批量获取Redis数据失败: %v", err)
			} else if len(dataFromRedisMap) > 0 {
				dataTotalSize += len(dataFromRedisMap)
				for k, v := range dataFromRedisMap {
					// 将map[string]string转换为map[string]interface{}
					valueMap := make(map[string]interface{})
					for mk, mv := range v {
						valueMap[mk] = mv
					}
					tbMap[k] = valueMap
				}
			} else {
				log.Warnf("#%d# 缓存表数据大小: 0", index)
			}
		}

		log.Infof("缓存表key: %s, key数量: %d, 数据数量: %d", tbKey, len(redisKeySet), dataTotalSize)
	}

	// 存入缓存（对应Java的 cacheUtil.putAll）
	if len(tbMap) > 0 {
		log.Warnf("存入缓存成功, 缓存表数量=%d", len(tbMap))

		cacheAsMap := s.cacheUtil.GetCache(common.CACHE_KEY)
		if cacheAsMap == nil {
			s.cacheUtil.CreateCache(common.CACHE_KEY)
		}
		s.cacheUtil.PutAll(common.CACHE_KEY, tbMap)
	} else {
		log.Error("配置表信息为空,请查看Redis中相关的配置表")
	}
}

// QueryDataByKey 根据key前缀从缓存中查询数据
// 对应Java的 queryDataByKey 方法
func (s *cacheService) QueryDataByKey(key string) []map[string]interface{} {
	log.Infof("从缓存中查询数据, key: %s", key)

	cacheSyncMap := s.cacheUtil.GetCache(common.CACHE_KEY)
	if cacheSyncMap == nil {
		// 没有查询到数据时，重新初始化缓存
		log.Warn("缓存为空，重新初始化缓存...")
		s.init()
		cacheSyncMap = s.cacheUtil.GetCache(common.CACHE_KEY)
	}

	if cacheSyncMap == nil {
		return nil
	}

	// 过滤匹配的key（对应Java的 stream().filter(entry -> StrUtil.startWith(entry.getKey(), key))）
	matchList := make([]map[string]interface{}, 0)
	cacheSyncMap.Range(func(cacheKey, value interface{}) bool {
		if k, ok := cacheKey.(string); ok {
			if strings.HasPrefix(k, key) {
				if valueMap, ok := value.(map[string]interface{}); ok {
					matchList = append(matchList, valueMap)
				}
			}
		}
		return true
	})

	if len(matchList) > 0 {
		return matchList
	}

	return nil
}

// GetCacheUtil 获取缓存工具实例（供其他模块使用）
func (s *cacheService) GetCacheUtil() *utils.CacheUtil {
	return s.cacheUtil
}

// ReloadCache 重新加载缓存（对外提供的刷新缓存方法）
func (s *cacheService) ReloadCache() {
	log.Info("手动触发缓存重新加载...")
	s.init()
}

// 确保实现接口
var _ srv_interface.CacheService = (*cacheService)(nil)
