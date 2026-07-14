package service

import (
	"context"
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/event"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

// configVersionDb0Service 配置版本DB0服务实现
// 针对内存库：0号库 表版本判断
// 对应Java: ConfigVersionDb0ServiceImpl
type configVersionDb0Service struct {
	// 本地缓存 map[tableKey]ConfigVersionEntity
	cache     map[string]*api.ConfigVersionEntity
	cacheMu   sync.RWMutex
	redisCli  *redis.Redis
	cacheUtil *utils.CacheUtil
	eventPub  *event.ConfigVersionEventPublisher

	// 定时任务相关
	tableList []string
	cron      string
	ticker    *time.Ticker
	stopChan  chan struct{}
	stopOnce  sync.Once
}

// NewConfigVersionDb0Service 创建配置版本DB0服务实例
func NewConfigVersionDb0Service(srv srv_interface.Service) srv_interface.ConfigVersionDb0Service {
	redisMgr := datasource.GetRedisManager()

	var redisClient *redis.Redis
	var err error

	if redisMgr != nil {
		redisClient, err = redisMgr.GetClient("DB0")
		if err != nil {
			log.Errorf("获取Redis DB0实例失败: %v", err)
		}
	}

	svc := &configVersionDb0Service{
		cache:     make(map[string]*api.ConfigVersionEntity),
		redisCli:  redisClient,
		cacheUtil: utils.GlobalCache,
		eventPub:  event.NewConfigVersionEventPublisher(),
		stopChan:  make(chan struct{}),
		cron:      common.CRON, // 默认cron表达式
	}

	return svc
}

// SetKeyListenerList 设置要关注的表名列表
// 对应Java: setKeyListenerList
func (s *configVersionDb0Service) SetKeyListenerList(tableList []string) {
	s.tableList = tableList
	s.init()
}

// SetCron 重新设置定时器的cron表达式
// 对应Java: setCron
func (s *configVersionDb0Service) SetCron(cron string) {
	s.cron = cron
}

// init 初始化缓存和定时任务
// 对应Java: @PostConstruct init()
func (s *configVersionDb0Service) init() {
	s.cacheMu.Lock()
	defer s.cacheMu.Unlock()

	if len(s.tableList) == 0 {
		log.Info("需要用SetKeyListenerList方法设置需要监控的key")
		return
	}

	// 获取或创建缓存
	tempCache := s.cacheUtil.GetCache(common.CONFIG_VERSION_CACHE_KEY)
	if tempCache == nil || len(s.cache) == 0 {
		cacheCreateSuccess := s.cacheUtil.CreateCache(common.CONFIG_VERSION_CACHE_KEY)
		if !cacheCreateSuccess {
			log.Error("配置版本缓存创建失败")
			return
		}
	}

	// 重新获取缓存
	tempCache = s.cacheUtil.GetCache(common.CONFIG_VERSION_CACHE_KEY)

	// 清空旧缓存
	s.cache = make(map[string]*api.ConfigVersionEntity)

	// 从缓存加载数据（sync.Map需要使用Range方法遍历）
	if tempCache != nil {
		tempCache.Range(func(key, value interface{}) bool {
			if k, ok := key.(string); ok {
				if entity, ok := value.(*api.ConfigVersionEntity); ok {
					s.cache[k] = entity
				}
			}
			return true
		})
	}

	// 从Redis加载关注的表
	ctx := context.Background()
	for _, key := range s.tableList {
		currentKey := s.hasPreKey(key)
		entity := s.hBizGetToBean(ctx, currentKey)
		if entity != nil {
			s.cache[currentKey] = entity
		}
	}

	log.Info("缓存加载完成...")
	s.startTasks()
}

// startJob 执行定时任务
// 对应Java: startJob
func (s *configVersionDb0Service) startJob() {
	// 1. 获取变化的配置map
	configFromRedis := s.getConfigFromRedis()

	// 2. 比较变化
	// 是否符合配置版本判断的条件：redis有变换值和变化值符合监听的key列表
	isConfigVersionCondition := len(configFromRedis) > 0 && len(s.tableList) > 0

	if isConfigVersionCondition {
		resMap := make(map[string]*api.ConfigVersionEntity)
		for _, tbKey := range s.tableList {
			currentKey := s.hasPreKey(tbKey)
			configVersionEntity := configFromRedis[currentKey]
			if configVersionEntity != nil {
				resMap[currentKey] = configVersionEntity
			}
		}

		// 3. 发布事件
		if len(resMap) > 0 {
			log.Debug("发布configversion事件")
			configEvent := event.NewConfigVersionEvent(resMap)
			s.eventPub.Publish(configEvent)
		}
	}
}

// getConfigFromRedis 从Redis获取配置对象,有变换则更新到缓存中
// 对应Java: getConfigFromRedis
func (s *configVersionDb0Service) getConfigFromRedis() map[string]*api.ConfigVersionEntity {
	var resMap map[string]*api.ConfigVersionEntity

	if len(s.tableList) > 0 {
		resMap = s.getMatchKeyConfigFromRedis()
	} else {
		resMap = s.getAllConfigFromRedis()
	}

	if len(resMap) > 0 {
		log.Debugf("有变化的对象版本信息: %v", resMap)
	}

	return resMap
}

// getMatchKeyConfigFromRedis 获取自己关注的配置对象的map
// 对应Java: getMatchKeyConfigFromRedis
func (s *configVersionDb0Service) getMatchKeyConfigFromRedis() map[string]*api.ConfigVersionEntity {
	resMap := make(map[string]*api.ConfigVersionEntity)
	ctx := context.Background()

	for _, key := range s.tableList {
		currentKey := s.hasPreKey(key)
		redisEntity := s.hBizGetToBean(ctx, currentKey)
		cacheEntity := s.cache[currentKey]

		if redisEntity != nil && cacheEntity != nil {
			cacheVersion := cacheEntity.Version
			redisVersion := redisEntity.Version

			if cacheVersion != nil && redisVersion != nil && *redisVersion > *cacheVersion {
				resMap[currentKey] = redisEntity
			}
		}
	}

	if len(resMap) > 0 {
		s.cacheMu.Lock()
		for k, v := range resMap {
			s.cache[k] = v
		}
		s.cacheMu.Unlock()
		log.Debug("缓存更新完成...")
	}

	return resMap
}

// getAllConfigFromRedis 获取全部的配置对象
// 对应Java: getAllConfigFromRedis
func (s *configVersionDb0Service) getAllConfigFromRedis() map[string]*api.ConfigVersionEntity {
	matchKey := common.CONFIG_VERSION_PRE_KEY + ":" + common.ASTERISK
	ctx := context.Background()

	redisKeySet, err := utils.ScanKeys(ctx, s.redisCli.Client, matchKey)
	if err != nil || len(redisKeySet) == 0 {
		return nil
	}

	for _, key := range redisKeySet {
		fromRedisMap := s.hBizGetToMap(ctx, key)
		if len(fromRedisMap) > 0 {
			s.cacheMu.Lock()
			for k, v := range fromRedisMap {
				s.cache[k] = v
			}
			s.cacheMu.Unlock()
			log.Debug("缓存更新完成...")
			return fromRedisMap
		}
	}

	return nil
}

// GetConfiguration 获取单个key的表信息
// 对应Java: getConfiguration
func (s *configVersionDb0Service) GetConfiguration(tableKey string) *api.ConfigVersionEntity {
	tableKey = s.hasPreKey(tableKey)

	s.cacheMu.RLock()
	cacheResult := s.cache[tableKey]
	s.cacheMu.RUnlock()

	if cacheResult == nil {
		ctx := context.Background()
		redisResultMap := s.hBizGetToMap(ctx, tableKey)
		if redisResultMap != nil {
			return redisResultMap[tableKey]
		}
	} else {
		return cacheResult
	}

	return nil
}

// GetConfigurationMatchKey 模糊查询key,获取匹配的所有表的信息
// 对应Java: getConfigurationMatchKey
func (s *configVersionDb0Service) GetConfigurationMatchKey(matchKey string) map[string]*api.ConfigVersionEntity {
	s.cacheMu.RLock()
	cacheMap := make(map[string]*api.ConfigVersionEntity)
	for k, v := range s.cache {
		cacheMap[k] = v
	}
	s.cacheMu.RUnlock()

	cacheResult := s.matchKeyForMap(cacheMap, matchKey)
	if len(cacheResult) == 0 {
		// 为空则从redis里面取
		ctx := context.Background()
		configurationMap := s.hBizGetToMap(ctx, matchKey)
		if configurationMap != nil {
			return configurationMap
		}
	}
	return cacheResult
}

// GetVersion 获取单个key的表版本
// 对应Java: getVersion
func (s *configVersionDb0Service) GetVersion(tableKey string) *int {
	tableKey = s.hasPreKey(tableKey)

	s.cacheMu.RLock()
	cacheResult := s.cache[tableKey]
	s.cacheMu.RUnlock()

	if cacheResult == nil {
		ctx := context.Background()
		redisResultMap := s.hBizGetToMap(ctx, tableKey)
		if redisResultMap != nil {
			if entity := redisResultMap[tableKey]; entity != nil {
				return entity.Version
			}
		}
	} else {
		return cacheResult.Version
	}

	return nil
}

// GetVersionMatchKey 模糊查询key,获取匹配的所有表的版本
// 对应Java: getVersionMatchKey
func (s *configVersionDb0Service) GetVersionMatchKey(matchKey string) map[string]int {
	s.cacheMu.RLock()
	cacheMap := make(map[string]*api.ConfigVersionEntity)
	for k, v := range s.cache {
		cacheMap[k] = v
	}
	s.cacheMu.RUnlock()

	cacheResult := s.matchKeyToVersion(cacheMap, matchKey)
	if len(cacheResult) == 0 {
		// 为空则从redis里面取
		ctx := context.Background()
		configurationMap := s.hBizGetToMap(ctx, matchKey)
		if configurationMap != nil {
			concurrentMap := make(map[string]int)
			for k, v := range configurationMap {
				if v != nil && v.Version != nil {
					concurrentMap[k] = *v.Version
				}
			}
			return concurrentMap
		}
	} else {
		cacheResult = make(map[string]int)
	}
	return cacheResult
}

// matchKeyForMap 根据key模糊查询对应的map
// 对应Java: matchKeyForMap
func (s *configVersionDb0Service) matchKeyForMap(mapData map[string]*api.ConfigVersionEntity, matchKey string) map[string]*api.ConfigVersionEntity {
	// 去除特殊字符
	regEx := common.REG_EX
	finalMatchKey := matchKey
	reg := regexp.MustCompile(regEx)
	finalMatchKey = reg.ReplaceAllString(finalMatchKey, "")

	if len(mapData) > 0 {
		resultMap := make(map[string]*api.ConfigVersionEntity)
		for k, v := range mapData {
			if strings.Contains(k, finalMatchKey) {
				resultMap[k] = v
			}
		}
		return resultMap
	}

	return make(map[string]*api.ConfigVersionEntity)
}

// matchKeyToVersion 从缓存获取version
// 对应Java: matchKeyToVersion
func (s *configVersionDb0Service) matchKeyToVersion(mapData map[string]*api.ConfigVersionEntity, matchKey string) map[string]int {
	if len(mapData) > 0 {
		matchKeyMap := s.matchKeyForMap(mapData, matchKey)
		if len(matchKeyMap) > 0 {
			resMap := make(map[string]int)
			for k, v := range matchKeyMap {
				if v != nil && v.Version != nil {
					resMap[k] = *v.Version
				}
			}
			if len(resMap) > 0 {
				return resMap
			}
		}
	}
	return make(map[string]int)
}

// hasPreKey 检查并添加前缀
// 对应Java: hasPreKey
func (s *configVersionDb0Service) hasPreKey(tableKey string) string {
	if !strings.HasPrefix(tableKey, common.CONFIG_VERSION_PRE_KEY) {
		// 不包含前缀则加上
		tableKey = common.CONFIG_VERSION_PRE_KEY + ":" + tableKey
	}
	return tableKey
}

// startTasks 启动定时任务
// 对应Java: startTasks
func (s *configVersionDb0Service) startTasks() {
	// 解析cron表达式，转换为时间间隔
	// Java的cron: "0/15 * * * * ?" 表示每15秒执行一次
	// Go中使用time.Ticker实现
	interval := s.parseCronToInterval(s.cron)

	s.ticker = time.NewTicker(interval)

	go func() {
		for {
			select {
			case <-s.ticker.C:
				s.startJob()
			case <-s.stopChan:
				s.ticker.Stop()
				return
			}
		}
	}()

	log.Infof("配置版本定时任务已启动，间隔: %v", interval)
}

// parseCronToInterval 解析cron表达式为时间间隔
// 简化实现：只支持 "0/15 * * * * ?" 这种格式
func (s *configVersionDb0Service) parseCronToInterval(cron string) time.Duration {
	// 默认15秒
	if cron == "" {
		return 15 * time.Second
	}

	// 解析 "0/15 * * * * ?" 格式
	parts := strings.Split(cron, " ")
	if len(parts) >= 2 {
		secondPart := parts[0]
		if strings.HasPrefix(secondPart, "0/") {
			seconds := strings.TrimPrefix(secondPart, "0/")
			if secs, err := strconv.Atoi(seconds); err == nil {
				return time.Duration(secs) * time.Second
			}
		}
	}

	return 15 * time.Second
}

// hBizGetToBean 从Redis Hash获取数据并转换为ConfigVersionEntity
func (s *configVersionDb0Service) hBizGetToBean(ctx context.Context, key string) *api.ConfigVersionEntity {
	if s.redisCli == nil {
		log.Error("Redis客户端未初始化")
		return nil
	}

	if !s.isHashKey(ctx, key) {
		return nil
	}

	dataMap, err := utils.HGetAllData(ctx, s.redisCli.Client, key)
	if err != nil || len(dataMap) == 0 {
		return nil
	}

	entity := &api.ConfigVersionEntity{}

	if val, ok := dataMap["version"]; ok && val != "" {
		if v, err := strconv.Atoi(val); err == nil {
			entity.Version = &v
		}
	}

	if val, ok := dataMap["name"]; ok {
		entity.TableName = &val
	}

	if val, ok := dataMap["publish_time"]; ok && val != "" {
		if v, err := strconv.ParseInt(val, 10, 64); err == nil {
			entity.PublishTime = &v
		}
	}

	return entity
}

// hBizGetToMap 从Redis Hash获取数据并转换为map
func (s *configVersionDb0Service) hBizGetToMap(ctx context.Context, key string) map[string]*api.ConfigVersionEntity {
	if s.redisCli == nil {
		log.Error("Redis客户端未初始化")
		return nil
	}

	if !s.isHashKey(ctx, key) {
		return nil
	}

	dataMap, err := utils.HGetAllData(ctx, s.redisCli.Client, key)
	if err != nil || len(dataMap) == 0 {
		return nil
	}

	entity := &api.ConfigVersionEntity{}

	if val, ok := dataMap["version"]; ok && val != "" {
		if v, err := strconv.Atoi(val); err == nil {
			entity.Version = &v
		}
	}

	if val, ok := dataMap["name"]; ok {
		entity.TableName = &val
	}

	if val, ok := dataMap["publish_time"]; ok && val != "" {
		if v, err := strconv.ParseInt(val, 10, 64); err == nil {
			entity.PublishTime = &v
		}
	}

	resultMap := make(map[string]*api.ConfigVersionEntity)
	resultMap[key] = entity

	return resultMap
}

// Stop 停止定时任务
func (s *configVersionDb0Service) Stop() {
	s.stopOnce.Do(func() {
		close(s.stopChan)
		log.Info("配置版本定时任务已停止")
	})
}

// Subscribe 订阅配置版本变化事件
func (s *configVersionDb0Service) Subscribe(handler event.ConfigVersionEventHandler) {
	s.eventPub.Subscribe(handler)
}

// 确保实现接口
func (s *configVersionDb0Service) isHashKey(ctx context.Context, key string) bool {
	keyType, err := s.redisCli.Client.Type(ctx, key).Result()
	if err != nil {
		log.Errorf("获取Redis key类型失败: key=%s, error=%v", key, err)
		return false
	}
	if keyType == "none" {
		return false
	}
	if keyType != "hash" {
		log.Warnf("跳过非Hash类型的配置版本key: key=%s, type=%s", key, keyType)
		return false
	}
	return true
}

var _ srv_interface.ConfigVersionDb0Service = (*configVersionDb0Service)(nil)
