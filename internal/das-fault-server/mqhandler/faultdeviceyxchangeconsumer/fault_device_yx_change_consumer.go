package faultdeviceyxchangeconsumer

import (
	"context"
	"encoding/json"

	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/das-go/internal/das-fault-server/constant"
	"git.utapp.cn/das-go/internal/das-fault-server/service"
	"git.utapp.cn/das-go/internal/das-fault-server/store"
	"git.utapp.cn/das-go/internal/das-fault-server/store/database"
	"git.utapp.cn/das-go/internal/das-fault-server/store/mqttclient"
	"git.utapp.cn/das-go/internal/das-fault-server/store/rocketmqclient"
	"git.utapp.cn/das-go/internal/das-fault-server/task"
	"git.utapp.cn/das-go/internal/das-fault-server/utils"
	graphapi "git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/pkg/httpclient/dasclient"
	"git.utapp.cn/das-go/internal/pkg/httpclient/yfkclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/queue/rocketmqx"
	"github.com/apache/rocketmq-client-go/v2/consumer"
	"github.com/apache/rocketmq-client-go/v2/primitive"
	"go.uber.org/zap"
)

/**
 * @author wangshuo1
 * @time 2026/6/2 13:51
 * @desc
 * @version 1.0
 */

//对应：OnOffrRocketMQListener

const (
	// ConsumerGroup 消费者组名称
	ConsumerGroup = "FaChangeYXConsumerGroup-go"
	// FaultYxChangeTopic 主题名称
	FaultYxChangeTopic = "ZNYFK_DTCHG"
	// BreakerType 断路器设备类型
	BreakerType = 10007
)

var handler = func(ctx context.Context, msgs ...*primitive.MessageExt) (consumer.ConsumeResult, error) {
	for _, msg := range msgs {
		log.Infof("========== 收到消息 ==========\n")
		log.Infof("Topic: %s\n", msg.Topic)
		log.Infof("消息ID: %s\n", msg.MsgId)
		log.Infof("消息内容: %s\n", string(msg.Body))
		log.Infof("重试次数: %d\n", msg.ReconsumeTimes)

		var yxChangeSignal api.YxChangeSignal
		// 反序列化：msg.Body是JSON数组
		err := json.Unmarshal(msg.Body, &yxChangeSignal)
		if err != nil {
			log.Errorf("JSON 解析失败: %v, 原始消息: %s", err, string(msg.Body))
			// 解析失败返回失败，让 RocketMQ 重试（可选）
			return consumer.ConsumeRetryLater, err
		}

		srv := service.NewService()
		store, _ := database.GetRDSFactory(nil)
		processSignal(ctx, yxChangeSignal, srv, store)

	}

	return consumer.ConsumeSuccess, nil
}

func processSignal(ctx context.Context, yxChangeSignal api.YxChangeSignal, srv *service.Service, store store.Factory) {
	if yxChangeSignal.Code != "YXCHG" {
		return
	}

	yxItemData := yxChangeSignal.Data
	for _, item := range yxItemData {
		if item.Type != 5 || item.Quality == 0 || len(item.EquipmentMrid) <= 3 || item.EquipmentMrid[:3] != "PD_" {
			continue
		}
		log.Infof("----收到遥信变位信息RocketMQ，完整的信息为：%+v", item)

		yfkHttpClient := yfkclient.NewYfkHttpClient()
		dasGraphClient := dasclient.NewDasGraphHttpClient()
		redisClient, err := utils.RedisDB("DB1")
		if err != nil {
			log.Error("获取 Redis 客户端失败", zap.Error(err))
			return
		}
		mqttClient := mqttclient.Cli.Client

		tripTime := yxChangeSignal.Time
		equipmentMrid := item.EquipmentMrid
		yxValue := item.Value

		if yxValue == 0 {
			// 开启异步任务
			tripTask := task.NewTripTask(
				ctx,
				equipmentMrid,
				tripTime,
				srv.FaultProcessRecordService(),
				srv.FaultLineConfigService(),
				store.OperationRepository(),
				redisClient,
				yfkHttpClient,
				dasGraphClient,
				mqttClient,
			)
			// 启动异步协程
			go func(t *task.TripTask) {
				// 防止 panic 导致服务宕机
				defer func() {
					if err := recover(); err != nil {
						log.Error("异步跳闸任务执行异常", zap.Any("panic", err))
					}
				}()
				// 执行任务
				t.Run()
			}(tripTask)

			log.Info("已异步启动跳闸任务", zap.String("equipmentMrid", equipmentMrid))
		} else if yxValue == 1 {
			equipment, err := yfkHttpClient.EquipmentService().ListVo(equipmentMrid)
			if err != nil {
				log.Error("调用配置服务查询设备信息失败", zap.Error(err), zap.String("equipmentMrid", equipmentMrid))
				continue
			}
			equipmentType := equipment.EquipmentType
			if BreakerType != equipmentType {
				log.Info("设备类型不属于断路器", zap.String("equipmentMrid", equipmentMrid), zap.Int("equipmentType", equipmentType))
				continue
			}
			// 馈线信息
			feederMrid := equipment.FeederMrid
			if feederMrid == "" {
				feederDTO, err := dasGraphClient.TopoAnalysisService().QueryFeederByOutputSwitchId(equipmentMrid)
				if err != nil {
					log.Error("调用拓扑分析服务查询馈线信息失败", zap.Error(err), zap.String("equipmentMrid", equipmentMrid))
					return
				}
				feederMrid = feederDTO.ID
			}
			baseFeeder, err := yfkHttpClient.BaseFeederService().GetFeeder(feederMrid)
			if err != nil {
				log.Error("调用配置服务查询馈线信息失败", zap.Error(err), zap.String("equipmentMrid", equipmentMrid))
				continue
			}

			// 图形信息
			graphId := baseFeeder.MonitorGraph
			busbarSectionPath, err := dasGraphClient.TopoAnalysisService().QueryBusbarSectionPathBySwitchId(graphId, equipmentMrid)
			if err != nil {
				log.Error("调用图形服务查询拓扑信息失败", zap.Error(err), zap.String("equipmentMrid", equipmentMrid))
				continue
			}
			log.Info("电源点信息", zap.Any("busbarSectionPath", busbarSectionPath))
			if len(busbarSectionPath) <= 0 {
				log.Info("设备无实时电源点", zap.String("equipmentMrid", equipmentMrid))
				continue
			}
			if len(busbarSectionPath) > 1 {
				log.Info("设备所在馈线存在合环运行", zap.String("equipmentMrid", equipmentMrid))
				continue
			}

			//获取故障前合分状态
			relatedOpenSwitches, err := dasGraphClient.TopoAnalysisService().QueryRelatedOpenSwitchBySwitchId(graphId, equipmentMrid)
			if err != nil {
				log.Error("调用图形服务查询合分状态失败", zap.Error(err), zap.String("equipmentMrid", equipmentMrid))
				continue
			}

			switchSet := make(map[string]*graphapi.SwitchDTO)
			for _, list := range relatedOpenSwitches {
				for _, dto := range list {
					if dto != nil {
						switchSet[dto.ID] = dto
					}
				}
			}

			ids := make([]string, 0, len(switchSet))
			for _, sw := range switchSet {
				ids = append(ids, sw.ID)
			}
			if len(ids) > 0 {
				if err := redisClient.HDel(ctx, constant.FA_AREA_ALLLSONLINE, ids...).Err(); err != nil {
					log.Error("批量删除Redis Hash失败", zap.String("key", constant.FA_AREA_ALLLSONLINE), zap.Error(err))
				}
			}

			powerPath := busbarSectionPath[0]
			if len(powerPath) < 2 {
				log.Warn("电源点长度不足", zap.Any("powerPath", powerPath))
				return
			}
			fcbDev := powerPath[len(powerPath)-2]
			fcbDevId := fcbDev.ID
			if fcbDevId == equipmentMrid {
				executingRecords, err := store.FaultRecoveryRecordRepository().ListExecutingRecords(ctx)
				if err != nil {
					log.Error("查询执行中的自愈记录失败", zap.Error(err))
				}
				if len(executingRecords) > 0 {
					err := store.FaultRecoveryRecordRepository().UpdateExecutingRecordByFeederId(ctx, feederMrid)
					if err != nil {
						log.Error("更新执行中的自愈记录失败", zap.Error(err))
						return
					}
					log.Info("更新执行中的自愈记录成功", zap.String("feederMrid", feederMrid), zap.Int("recordCount", len(executingRecords)))

					faultId := executingRecords[0].FaultId

					singleFaultRecordTable := utils.GetSingleFaultRecordTable(ctx, faultId, redisClient)
					if singleFaultRecordTable != nil {
						feederId := singleFaultRecordTable.FeederID
						feederTopology, err := dasGraphClient.TopoAnalysisService().QueryAdjacentFaGraphAndFeederTopology(feederId, constant.REAL_TIME_STATE)
						if err != nil {
							log.Error("查询馈线拓扑信息失败", zap.String("feederId", feederId), zap.Error(err))
							return
						}

						// 组装需要释放的锁集合
						lockedFeeders := make(map[string]struct{})
						for _, v := range feederTopology {
							lockedFeeders[v] = struct{}{}
						}
						lockedFeeders[feederId] = struct{}{}

						// 转成数组批量删除 Redis lock
						var delKeys []string
						for k := range lockedFeeders {
							delKeys = append(delKeys, k)
						}
						if len(delKeys) > 0 {
							if err := redisClient.HDel(ctx, constant.FA_LOCK_DEALFEEDS, delKeys...).Err(); err != nil {
								log.Error("批量删除Redis Hash失败", zap.String("key", constant.FA_LOCK_DEALFEEDS), zap.Error(err))
							}
						}
						log.Info("故障操作完成，已释放馈线锁定", zap.String("faultId", faultId), zap.Any("lockedFeeders", lockedFeeders))
					}
				}

			}

		}

	}

}

func Consume(ctx context.Context, c *rocketmqclient.Client) error {

	topic := FaultYxChangeTopic

	log.Infof("监听主题: %s", topic)
	err := c.Consumer(ctx, topic, handler,
		rocketmqx.WithConsumerGroupName(ConsumerGroup),
		rocketmqx.WithTagExpression("*"),
	)
	if err != nil {
		return err
	}

	c.StartConsumers()

	log.Infof("消费者启动成功，正在监听消息...")
	return nil
}
