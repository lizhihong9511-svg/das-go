// @File service.go
// @Description 定义服务层接口
// @Author  wuhanqin
// @Create  2023/2/11 18:15

package service

import (
	"git.utapp.cn/das-go/internal/das-fault-server/store"
	"git.utapp.cn/das-go/internal/das-fault-server/store/database"
	"git.utapp.cn/das-go/internal/das-fault-server/store/rocketmqclient"
	genericoptions "git.utapp.cn/das-go/internal/pkg/options"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
)

var globalRedisClient *redis.Redis

// SetGlobalRedisClient 设置全局Redis客户端（由app.go的initRedis调用）
func SetGlobalRedisClient(cli *redis.Redis) {
	globalRedisClient = cli
}

// GetGlobalRedisClient 获取全局Redis客户端
func GetGlobalRedisClient() *redis.Redis {
	return globalRedisClient
}

var simulationIsDB bool

// SetSimulationIsDB 设置模拟数据来源（由app.go调用）
func SetSimulationIsDB(v bool) {
	simulationIsDB = v
}

// GetSimulationIsDB 获取模拟数据来源配置
func GetSimulationIsDB() bool {
	return simulationIsDB
}

type Service struct {
	store       store.Factory
	mqClient    *rocketmqclient.Client // 消息队列客户端
	redisClient *redis.Redis           // Redis客户端
	// 需要的依赖可以继续添加
	// ...
}

func NewService(redisOpts ...*genericoptions.RedisOptions) *Service {
	storeIns, _ := database.GetRDSFactory(nil)
	mq, _ := rocketmqclient.GetClientIns(nil)

	var redisCli *redis.Redis
	if globalRedisClient != nil {
		redisCli = globalRedisClient
	} else if len(redisOpts) > 0 && redisOpts[0] != nil && redisOpts[0].Enable {
		redisCli, _ = redis.GetClient(&redis.Option{
			Host:     redisOpts[0].Host,
			Port:     redisOpts[0].Port,
			Username: redisOpts[0].Username,
			Password: redisOpts[0].Password,
			Database: redisOpts[0].Database,
		})
	}

	return &Service{
		store:       storeIns,
		mqClient:    mq,
		redisClient: redisCli,
	}
}
