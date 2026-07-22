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
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
)

// ConfigVersionListener 配置版本判断监听器
// 对应Java: ConfigVersionListener
type ConfigVersionListener struct {
	configVersionDb0Service srv_interface.ConfigVersionDb0Service
	cacheService            srv_interface.CacheService
	cacheUtil               *utils.CacheUtil
	storageTask             *history_task.StorageTask // 用于配置变化时重启
	tableList               []string
	cron                    string
	once                    sync.Once
}

// NewConfigVersionListener 创建配置版本监听器实例
func NewConfigVersionListener(
	configVersionDb0Service srv_interface.ConfigVersionDb0Service,
	cacheService srv_interface.CacheService,
	storageTask *history_task.StorageTask,
) *ConfigVersionListener {
	return &ConfigVersionListener{
		configVersionDb0Service: configVersionDb0Service,
		cacheService:            cacheService,
		cacheUtil:               utils.GlobalCache,
		storageTask:             storageTask,
	}
}

// removeCacheByPrefix 保留给缓存工具的单元测试使用；生产刷新统一走CacheService原子替换。
func (l *ConfigVersionListener) removeCacheByPrefix(cache *sync.Map, prefix string) {
	keysToDelete := make([]string, 0)
	cache.Range(func(key, _ interface{}) bool {
		if keyStr, ok := key.(string); ok && strings.HasPrefix(keyStr, prefix) {
			keysToDelete = append(keysToDelete, keyStr)
		}
		return true
	})
	for _, key := range keysToDelete {
		cache.Delete(key)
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

		if l.cacheService == nil {
			log.Error("缓存服务未初始化")
			return
		}

		tableKeys := make([]string, 0, len(configMap))
		for key := range configMap {
			lastColonIndex := strings.LastIndex(key, ":")
			if lastColonIndex == -1 {
				continue
			}
			tableKey := key[lastColonIndex+1:]
			if tableKey != "" {
				tableKeys = append(tableKeys, tableKey)
			}
		}
		if len(tableKeys) > 0 {
			if err := l.cacheService.ReloadTables(context.Background(), tableKeys); err != nil {
				log.Errorf("配置版本变化后刷新缓存失败: tables=%v, error=%v", tableKeys, err)
			}
		}
	}
}
