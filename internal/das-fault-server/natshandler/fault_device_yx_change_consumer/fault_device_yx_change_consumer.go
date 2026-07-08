package fault_device_yx_change_consumer

import (
	"context"
	"encoding/json"

	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/das-go/internal/das-fault-server/constant"
	"git.utapp.cn/das-go/internal/das-fault-server/service"
	"git.utapp.cn/das-go/internal/das-fault-server/store"
	"git.utapp.cn/das-go/internal/das-fault-server/store/database"
	"git.utapp.cn/das-go/internal/das-fault-server/store/mqttclient"
	"git.utapp.cn/das-go/internal/das-fault-server/store/natsclient"
	"git.utapp.cn/das-go/internal/das-fault-server/task"
	"git.utapp.cn/das-go/internal/das-fault-server/utils"
	graphapi "git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/httpclient/dasclient"
	"git.utapp.cn/das-go/internal/pkg/httpclient/yfkclient"
	"git.utapp.cn/das-go/internal/pkg/options"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/nats-io/nats.go"
	"go.uber.org/zap"
)

/**
 * @author wangshuo1
 * @time 2026/6/2 13:51
 * @desc
 * @version 1.0
 */

const (
	// ConsumerGroup 消费者组名称
	ConsumerGroup = "fault-yx-change-consumer"
	// FaultYxChangeTopic 主题名称
	FaultYxChangeTopic = "YXCHG"
)

func RegisterNatsConsumers(natsOpt *options.NATSOptions) error {

	// 全局统一消息处理入口
	globalHandler := func(msg *nats.Msg) {
		ctx := context.Background()
		switch msg.Subject {
		case "YXCHG":
			handle(ctx, msg)
		default:
			log.Warnf("未配置对应处理逻辑，主题：%s", msg.Subject)
		}
	}
	//_, err := natsclient.Subscribe(FaultYxChangeTopic, globalHandler)
	_, err := natsclient.QueueSubscribe(FaultYxChangeTopic, ConsumerGroup, globalHandler)
	if err != nil {
		return errors.WithCode(code.ErrBusinessCode, "NATS 订阅主题%s失败: %w", FaultYxChangeTopic, err)
	}
	log.Infof("NATS 已订阅 | 主题:%s 消费组:%s", FaultYxChangeTopic, ConsumerGroup)
	return nil
}

func handle(ctx context.Context, msg *nats.Msg) {
	body := msg.Data
	log.Info("NATS收到遥信变位故障消息", zap.ByteString("body", body))

	var yxChangeSignal api.YxChangeSignal
	err := json.Unmarshal(body, &yxChangeSignal)
	if err != nil {
		log.Errorf("消息JSON反序列化失败: %v, 原始内容:%s", err, string(body))
		return
	}

	srv := service.NewService()
	repo, _ := database.GetRDSFactory()
	processSignal(ctx, yxChangeSignal, srv, repo)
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
				srv.FaultRecoveryRecordService(),
				srv.FaultLineConfigService(),
				srv.FaultRecoveryProcessService(),
				store.OperationRepository(),
				redisClient,
				yfkHttpClient,
				dasGraphClient,
				mqttClient,
			)
			// 启动异步协程
			go func(t *task.TripTask) {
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
			if constant.BreakerType != equipmentType {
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
						feederTopology, err := dasGraphClient.TopoAnalysisService().QueryAdjacentFaGraphAndFeederTopology(feederId)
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
