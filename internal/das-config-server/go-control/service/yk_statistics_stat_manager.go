package service

import (
	conf "git.utapp.cn/das-go/internal/das-config-server/go-control/config"
	"git.utapp.cn/das-go/internal/das-config-server/go-control/redis"
	"log"
	"sync"
	"time"
)

// YKStatisticsStatManager 遥控统计状态监控管理
type YKStatisticsStatManager struct {
	RedisUtil *redis.Client
}

var (
	statManagerInstance *YKStatisticsStatManager
	statManagerOnce     = sync.Once{}
)

// GetStatManagerInstance 获取单例实例
func GetStatManagerInstance(redisUtil *redis.Client) *YKStatisticsStatManager {
	statManagerOnce.Do(func() {
		statManagerInstance = &YKStatisticsStatManager{
			RedisUtil: redisUtil,
		}
	})
	return statManagerInstance
}

// CheckDtStatisticsStat 定期监测内存库中遥控统计状态是否为1,如果是,则开始清空所有遥控实时数据
func (sm *YKStatisticsStatManager) CheckDtStatisticsStat() {
	log.Println("checkDtStatisticsStat...")

	ykDtStatisticsStatKey := conf.RedisKeyDtStatisticsStat + ":yk"

	hasKey, err := sm.RedisUtil.HasKey(ykDtStatisticsStatKey)
	if err != nil {
		log.Printf("Error checking key existence: %v", err)
		return
	}

	if hasKey {
		// 获取统计状态
		var tDtStatisticsStat map[string]interface{}
		err = sm.RedisUtil.GetObject(ykDtStatisticsStatKey, &tDtStatisticsStat)
		if err != nil {
			log.Printf("Error getting statistics status: %v", err)
			return
		}

		// 检查是否统计完成 (假设ResetFlag字段存在)
		resetFlag, ok := tDtStatisticsStat["ResetFlag"].(int)
		if !ok {
			log.Printf("Could not get ResetFlag from statistics status")
			return
		}

		if resetFlag == conf.StatisticsStatFinish {
			log.Println("遥控统计已经完成,开始清空内存库中所有遥控实时数据！")

			ykDtKey := conf.RedisKeyYkDt + ":*"
			// 扫描所有遥控实时数据键
			keys, err := sm.RedisUtil.ScanKeys(ykDtKey)
			if err != nil {
				log.Printf("Error scanning keys: %v", err)
				return
			}

			if len(keys) == 0 {
				log.Println("没有遥控实时数据,不用处理！")
			} else {
				err = sm.RedisUtil.DelKeys(keys)
				if err != nil {
					log.Printf("清空遥控实时数据->失败！: %v", err)
				} else {
					log.Println("清空遥控实时数据->成功！")
				}
			}

			// 重置统计完成状态
			tDtStatisticsStat["ResetFlag"] = conf.StatisticsStatNoFinish
			err = sm.RedisUtil.SetObject(ykDtStatisticsStatKey, tDtStatisticsStat)
			if err != nil {
				log.Printf("重置当天统计完成状态为未完成->失败！: %v", err)
			} else {
				log.Println("重置当天统计完成状态为未完成->成功！")
			}
		}
	}
}

// StartPeriodicCheck 启动定期检查统计状态的goroutine
func (sm *YKStatisticsStatManager) StartPeriodicCheck() {
	go func() {
		ticker := time.NewTicker(30 * time.Second) // 每30秒检查一次
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				sm.CheckDtStatisticsStat()
			}
		}
	}()
}
