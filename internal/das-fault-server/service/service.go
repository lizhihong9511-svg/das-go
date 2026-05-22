// @File service.go
// @Description 定义服务层接口
// @Author  wuhanqin
// @Create  2023/2/11 18:15

package service

import (
	"git.utapp.cn/das-go/internal/das-fault-server/store"
	"git.utapp.cn/das-go/internal/das-fault-server/store/database"
	"git.utapp.cn/das-go/internal/das-fault-server/store/rocketmqclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
)

var globalRedisClient *redis.Redis

// SetGlobalRedisClient 设置全局Redis客户端（由app.go的initRedis调用）
func SetGlobalRedisClient(cli *redis.Redis) {
	globalRedisClient = cli
}

type Service struct {
	store       store.Factory
	mqClient    *rocketmqclient.Client // 消息队列客户端
	redisClient *redis.Redis           // Redis客户端
	// 需要的依赖可以继续添加
	// ...
}

func NewService() *Service {
	storeIns, _ := database.GetRDSFactory(nil)
	mq, _ := rocketmqclient.GetClientIns(nil)

	return &Service{
		store:    storeIns,
		mqClient: mq,
		//redisClient: redisCli,
	}
}

// FaultProcessRecordService 创建故障处理记录服务
func (s *Service) FaultProcessRecordService() FaultProcessRecordService {
	return newFaultProcessRecordService(
		s.store.FaultRecoveryRecordRepository(),
		s.store.OperationRepository(),
		s.redisClient,
	)
}
