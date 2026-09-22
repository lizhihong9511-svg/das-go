package service

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

const (
	baseNameCacheRefreshInterval = 15 * time.Second
	cacheQueryIndexKeyPrefix     = "\x00query-index:"
)

var baseNameCacheTables = []string{
	common.TBaseStation,
	common.TBaseFeeder,
	common.TBaseRadioArea,
}

// cacheService 缓存服务实现，对应Java的 CacheServiceImpl 类。
type cacheService struct {
	srv       srv_interface.Service
	cacheUtil *utils.CacheUtil
	refreshMu sync.Mutex
	startOnce sync.Once
	stopOnce  sync.Once
	stopCh    chan struct{}
	wg        sync.WaitGroup
}

var (
	cacheServiceOnce sync.Once
	cacheServiceIns  *cacheService
)

// NewCacheService 返回进程级缓存服务单例，避免重复初始化和创建多个周期任务。
func NewCacheService(srv srv_interface.Service) srv_interface.CacheService {
	cacheServiceOnce.Do(func() {
		cacheServiceIns = &cacheService{
			srv:       srv,
			cacheUtil: utils.GlobalCache,
			stopCh:    make(chan struct{}),
		}
		if err := cacheServiceIns.ReloadTables(context.Background(), common.TBaseKeys); err != nil {
			log.Errorf("启动加载基础配置缓存失败: %v", err)
		}
	})
	return cacheServiceIns
}

// ReloadTables 从Redis加载指定表，并在全部读取成功后原子替换对应缓存。
func (s *cacheService) ReloadTables(ctx context.Context, tableKeys []string) error {
	s.refreshMu.Lock()
	defer s.refreshMu.Unlock()

	redisMgr := datasource.GetRedisManager()
	if redisMgr == nil {
		return fmt.Errorf("Redis管理器未初始化")
	}
	redisClient, err := redisMgr.GetClient("DB0")
	if err != nil {
		return fmt.Errorf("获取Redis DB0实例失败: %w", err)
	}

	replacements := make(map[string]interface{})
	prefixes := make([]string, 0, len(tableKeys))
	for _, tableKey := range tableKeys {
		if tableKey == "" {
			continue
		}

		prefix := tableKey + ":"
		prefixes = append(prefixes, prefix)
		indexedValues := make([]map[string]interface{}, 0)
		redisKeys, scanErr := utils.ScanKeys(ctx, redisClient.Client, prefix+common.SYMBOL_STAR)
		if scanErr != nil {
			return fmt.Errorf("扫描Redis表[%s]失败: %w", tableKey, scanErr)
		}

		for start := 0; start < len(redisKeys); start += 10000 {
			end := start + 10000
			if end > len(redisKeys) {
				end = len(redisKeys)
			}
			data, readErr := utils.HGetMultiByKey(ctx, redisClient.Client, redisKeys[start:end])
			if readErr != nil {
				return fmt.Errorf("批量读取Redis表[%s]失败: %w", tableKey, readErr)
			}
			for key, fields := range data {
				valueMap := make(map[string]interface{}, len(fields))
				for field, value := range fields {
					valueMap[field] = value
				}
				replacements[key] = valueMap
				indexedValues = append(indexedValues, valueMap)
			}
		}
		// 索引和数据放入同一个sync.Map快照，保证刷新时一起原子切换。
		replacements[cacheQueryIndexKeyPrefix+prefix] = indexedValues
	}

	s.cacheUtil.ReplaceByPrefixes(common.CACHE_KEY, prefixes, replacements)
	// 周期刷新每15秒执行，成功时不打印逐表和快照日志，避免正常运行时刷屏；失败由调用方记录。
	return nil
}

// Start 启动15秒一次的厂站、馈线、台区缓存同步任务。
func (s *cacheService) Start() {
	s.startOnce.Do(func() {
		s.wg.Add(1)
		go func() {
			defer s.wg.Done()
			ticker := time.NewTicker(baseNameCacheRefreshInterval)
			defer ticker.Stop()
			for {
				select {
				case <-ticker.C:
					if err := s.ReloadTables(context.Background(), baseNameCacheTables); err != nil {
						log.Errorf("周期同步基础名称缓存失败，保留上一版本快照: %v", err)
					}
				case <-s.stopCh:
					return
				}
			}
		}()
		log.Infof("基础名称缓存周期同步已启动，间隔: %v", baseNameCacheRefreshInterval)
	})
}

// Stop 停止基础名称缓存同步任务。
func (s *cacheService) Stop() {
	s.stopOnce.Do(func() {
		close(s.stopCh)
		s.wg.Wait()
		log.Info("基础名称缓存周期同步已停止")
	})
}

// QueryDataByKey 根据完整key或key前缀从缓存中查询数据。
func (s *cacheService) QueryDataByKey(key string) []map[string]interface{} {
	cacheSyncMap := s.cacheUtil.GetCache(common.CACHE_KEY)
	if cacheSyncMap == nil {
		if err := s.ReloadTables(context.Background(), common.TBaseKeys); err != nil {
			log.Errorf("缓存为空且重新加载失败: %v", err)
			return nil
		}
		cacheSyncMap = s.cacheUtil.GetCache(common.CACHE_KEY)
	}
	if cacheSyncMap == nil {
		return nil
	}

	// 告警描述查询使用完整key，这是最高频路径，直接查询即可。
	if value, ok := cacheSyncMap.Load(key); ok {
		if valueMap, ok := value.(map[string]interface{}); ok {
			return []map[string]interface{}{valueMap}
		}
	}

	// 告警分类等整表查询直接读取刷新时构建的不可变索引。
	if value, ok := cacheSyncMap.Load(cacheQueryIndexKeyPrefix + key); ok {
		if values, ok := value.([]map[string]interface{}); ok {
			return values
		}
	}

	// 保留非常规前缀查询的兼容行为；常规告警路径不会进入全量扫描。
	matchList := make([]map[string]interface{}, 0)
	cacheSyncMap.Range(func(cacheKey, value interface{}) bool {
		if k, ok := cacheKey.(string); ok && strings.HasPrefix(k, key) {
			if valueMap, ok := value.(map[string]interface{}); ok {
				matchList = append(matchList, valueMap)
			}
		}
		return true
	})
	return matchList
}
func (s *cacheService) GetCacheUtil() *utils.CacheUtil {
	return s.cacheUtil
}

func (s *cacheService) ReloadCache() {
	if err := s.ReloadTables(context.Background(), common.TBaseKeys); err != nil {
		log.Errorf("手动重新加载基础配置缓存失败: %v", err)
	}
}

var _ srv_interface.CacheService = (*cacheService)(nil)
