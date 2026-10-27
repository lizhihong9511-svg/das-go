package task

import (
	"context"

	"git.utapp.cn/das-go/internal/das-fault-server/service"
	"git.utapp.cn/das-go/internal/das-fault-server/store"
	"git.utapp.cn/das-go/internal/das-fault-server/store/mqttclient"
	"git.utapp.cn/das-go/internal/das-fault-server/utils"
	"git.utapp.cn/das-go/internal/pkg/httpclient/dasclient"
	"git.utapp.cn/das-go/internal/pkg/httpclient/yfkclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"go.uber.org/zap"
)

/*
*
NewLaunchTripFunc 构造遥信跳闸任务的启动回调，供各消息监听方（NATS/RocketMQ）
注入 service.HandleYxChangeSignal 复用。
*/
func NewLaunchTripFunc(srv *service.Service, storeFactory store.Factory) func(ctx context.Context, equipmentMrid string, tripTime int64) {
	return func(ctx context.Context, equipmentMrid string, tripTime int64) {
		yfkHttpClient := yfkclient.NewYfkHttpClient()
		dasGraphClient := dasclient.NewDasGraphHttpClient()
		redisClient, err := utils.RedisDB("DB1")
		if err != nil {
			log.Error("获取 Redis 客户端失败", zap.Error(err))
			return
		}
		mqttClient := mqttclient.Cli.Client

		// 开启异步任务
		tripTask := NewTripTask(
			ctx,
			equipmentMrid,
			tripTime,
			srv.FaultRecoveryRecordService(),
			srv.FaultLineConfigService(),
			srv.FaultRecoveryProcessService(),
			storeFactory.OperationRepository(),
			redisClient,
			yfkHttpClient,
			dasGraphClient,
			mqttClient,
			srv.FaBasicFunction(),
		)
		// 启动异步协程
		go func(t *TripTask) {
			// 执行任务
			t.Run()
		}(tripTask)

		log.Info("已异步启动跳闸任务", zap.String("equipmentMrid", equipmentMrid))
	}
}
