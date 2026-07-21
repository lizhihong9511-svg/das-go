package listener

import (
	"context"
	"strings"
	"sync"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/event"
	"git.utapp.cn/das-go/internal/das-config-server/jobs/history_task"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
)

// ConfigVersionListener 配置版本判断监听器
// 对应Java: ConfigVersionListener
type ConfigVersionListener struct {
	configVersionDb0Service srv_interface.ConfigVersionDb0Service
	redisClient             *redis.Redis // DB0 - 基础数据
	cacheUtil               *utils.CacheUtil
	storageTask             *history_task.StorageTask // 用于配置变化时重启
	tableList               []string
	cron                    string
	once                    sync.Once
}

// NewConfigVersionListener 创建配置版本监听器实例
func NewConfigVersionListener(
	configVersionDb0Service srv_interface.ConfigVersionDb0Service,
	cacheUtil *utils.CacheUtil,
	storageTask *history_task.StorageTask,
) *ConfigVersionListener {
	// 获取Redis DB0实例（参考manager_inhibition_info.go的实现）
	redisMgr := datasource.GetRedisManager()
	var redisClient *redis.Redis

	if redisMgr != nil {
		var err error
		redisClient, err = redisMgr.GetClient("DB0")
		if err != nil {
			log.Errorf("获取Redis DB0实例失败: %v", err)
		}
	}

	return &ConfigVersionListener{
		configVersionDb0Service: configVersionDb0Service,
		redisClient:             redisClient,
		cacheUtil:               cacheUtil,
		storageTask:             storageTask,
	}
}

// Init 初始化,设置要关注的表名列表
// 对应Java: @PostConstruct init()
func (l *ConfigVersionListener) Init() {
	l.once.Do(func() {
		// 从TBaseKeyConstant常量中获取所有表名
		keyList := common.TBaseKeys

		if len(keyList) > 0 {
			// 为每个表名添加前缀
			fullKeyList := make([]string, 0, len(keyList))
			for _, tbKey := range keyList {
				if !strings.HasPrefix(tbKey, common.CONFIG_VERSION_PRE_KEY) {
					tbKey = common.CONFIG_VERSION_PRE_KEY + ":" + tbKey
				}
				fullKeyList = append(fullKeyList, tbKey)
			}

			log.Infof("需要缓存的表如下: %v", fullKeyList)

			// 可选,可传入一个cron表达式来替换定时任务的默认表达式,默认为15秒取判断一次
			l.configVersionDb0Service.SetCron("0/15 * * * * ?")

			// SetKeyListenerList 会立即启动轮询，必须在设置 cron 之后调用。
			l.configVersionDb0Service.SetKeyListenerList(fullKeyList)
		}
	})
}

// ConfigListener 配置版本事件监听器
// 对应Java: @EventListener(classes = {ConfigVersionEvent.class})
func (l *ConfigVersionListener) ConfigListener(event *event.ConfigVersionEvent) {
	defer func() {
		if err := recover(); err != nil {
			log.Errorf("####处理监听配置数据失败！error: %v", err)
		}
		log.Info("结束>>>>>>>>>>>>>>监听的配置版本判断事件触发<<<<<<<<<<<<<<<<")
	}()

	if event == nil || event.ConfigVersionEntityMap == nil {
		return
	}

	configMap := event.ConfigVersionEntityMap
	if len(configMap) > 0 {
		log.Infof("监听的配置版本判断事件触发,明细信息:%v", configMap)

		// 判断是否是配置版本表变化（只有这3个表变化才重启storageTask）
		needRestart := false
		for key := range configMap {
			for _, versionKey := range common.ConfigVersionKeys {
				if strings.Contains(key, versionKey) {
					needRestart = true
					break
				}
			}
			if needRestart {
				break
			}
		}

		if needRestart && l.storageTask != nil {
			ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
			defer cancel()
			if err := l.storageTask.RestartTask(ctx); err != nil {
				log.Errorf("配置变化后重启存储任务失败: %v", err)
			}
		}

		// 检查Redis客户端是否初始化
		if l.redisClient == nil {
			log.Error("Redis客户端未初始化")
			return
		}

		ctx := context.Background()

		// 重新加载对应的表信息
		for key := range configMap {
			// 查找最后一个冒号的位置
			lastColonIndex := strings.LastIndex(key, ":")
			if lastColonIndex == -1 {
				continue
			}

			redisKey := key[lastColonIndex+1:] + ":"
			matchKey := redisKey + common.SYMBOL_STAR
			log.Infof("redisKey=%s, matchKey=%s", redisKey, matchKey)

			// 从Redis中获取匹配的key（对应Java的redisDb0Service.matchKeyToSet）
			redisKeySet, err := utils.ScanKeys(ctx, l.redisClient.Client, matchKey)
			if err != nil {
				log.Errorf("扫描Redis key失败: %s, error: %v", matchKey, err)
				continue
			}

			if len(redisKeySet) > 0 {
				// 批量获取Redis中的数据（对应Java的redisDb0Service.hGetMutilByKey）
				dataFromRedisMap, err := utils.HGetMultiByKey(ctx, l.redisClient.Client, redisKeySet)
				if err != nil {
					log.Errorf("批量获取Redis数据失败: %v", err)
					continue
				}

				if len(dataFromRedisMap) > 0 {
					// 获取缓存
					cache := l.cacheUtil.GetCache(common.CACHE_KEY)
					if cache != nil {
						// 删除以redisKey开头的旧缓存数据
						// 对应Java: cache.entrySet().removeIf(entry -> entry.getKey().startsWith(redisKey))
						l.removeCacheByPrefix(cache, redisKey)

						// 重新将Redis中的新数据put进缓存中
						// 对应Java: cache.putAll(dataFromRedisMap)
						for k, v := range dataFromRedisMap {
							// 将map[string]string转换为map[string]interface{}
							valueMap := make(map[string]interface{})
							for mk, mv := range v {
								valueMap[mk] = mv
							}
							cache.Store(k, valueMap)
						}
					}
				}
			}
		}
	}
}

// removeCacheByPrefix 删除缓存中指定前缀的所有键
// 对应Java: cache.entrySet().removeIf(entry -> entry.getKey().startsWith(redisKey))
func (l *ConfigVersionListener) removeCacheByPrefix(cache *sync.Map, prefix string) {
	keysToDelete := make([]string, 0)

	// 遍历缓存,收集需要删除的key
	cache.Range(func(key, value interface{}) bool {
		k, ok := key.(string)
		if ok && strings.HasPrefix(k, prefix) {
			keysToDelete = append(keysToDelete, k)
		}
		return true
	})

	// 删除收集的key
	for _, key := range keysToDelete {
		cache.Delete(key)
	}
}
