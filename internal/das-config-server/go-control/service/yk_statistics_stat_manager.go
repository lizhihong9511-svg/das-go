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

	// stopChannel 持有 StartPeriodicCheck 启动的周期检查 goroutine 的 stop channel,
	// Close 时关闭,使周期检查 goroutine 能够退出,避免泄漏。
	stopChannel chan struct{}

	// closeOnce 保证 Close 幂等,防止并发重复 close 导致 panic。
	closeOnce sync.Once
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
		// (#14) GetObject 底层 json.Unmarshal 会把数字统一反序列化为 float64,
		// 断言 int 永远失败导致该分支永不命中;改为断言 float64 再转换。
		resetFlagF64, ok := tDtStatisticsStat["ResetFlag"].(float64)
		if !ok {
			log.Printf("Could not get ResetFlag from statistics status")
			return
		}
		resetFlag := int(resetFlagF64)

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
//
// 返回 stop channel,调用方需在服务优雅退出时 close(stop),否则周期检查 goroutine 会
// 持续运行。任何 YKStatisticsStatManager 单例重建或热重启场景都会叠加 goroutine 泄漏。
//
// 当前未在工程内被调用（统计服务尚未接入），但保持与其他 manager 一致的 stop-channel 模式，
// 便于未来接入时即拿即用。
func (sm *YKStatisticsStatManager) StartPeriodicCheck() chan struct{} {
	stop := make(chan struct{})
	sm.stopChannel = stop
	go func() {
		ticker := time.NewTicker(30 * time.Second) // 每30秒检查一次
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				sm.CheckDtStatisticsStat()
			case <-stop:
				log.Printf("[YKStatisticsStatManager] 周期检查 goroutine 收到停止信号,退出")
				return
			}
		}
	}()
	return stop
}

// Close 停止统计状态监控的周期检查 goroutine。
// 该方法是幂等的（sync.Once 保护），可在服务优雅退出路径调用。
func (sm *YKStatisticsStatManager) Close() {
	sm.closeOnce.Do(func() {
		if sm.stopChannel != nil {
			close(sm.stopChannel)
			sm.stopChannel = nil
		}
	})
}
