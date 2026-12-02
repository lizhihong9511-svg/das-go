package service

import (
	"context"

	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/das-go/internal/das-fault-server/constant"
	"git.utapp.cn/das-go/internal/das-fault-server/store"
	"git.utapp.cn/das-go/internal/das-fault-server/utils"
	graphapi "git.utapp.cn/das-go/internal/das-graph-server/api"
	"git.utapp.cn/das-go/internal/pkg/httpclient/dasclient"
	"git.utapp.cn/das-go/internal/pkg/httpclient/yfkclient"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"go.uber.org/zap"
)

/*
*
对应：OnOffrRocketMQListener.onMessage 的信号处理逻辑（processSignal）。
*/
// HandleYxChangeSignal 处理遥信变位信号
func (s *Service) HandleYxChangeSignal(
	ctx context.Context,
	yxChangeSignal api.YxChangeSignal,
	storeFactory store.Factory,
	launchTrip func(ctx context.Context, equipmentMrid string, tripTime int64),
) {
	if yxChangeSignal.Code != "YXCHG" {
		return
	}

	yxItemData := yxChangeSignal.Data
	for _, item := range yxItemData {
		if item.Type != 5 || item.Quality == 0 || len(item.EquipmentMrid) <= 3 || item.EquipmentMrid[:3] != "PD_" {
			log.Infof("[故障自愈]----收到遥信变位信息：%+v, 非开关位置变化", item)
			continue
		}
		log.Infof("[故障自愈]----收到遥信变位信息：%+v", item)

		yfkHttpClient := yfkclient.NewYfkHttpClient()
		dasGraphClient := dasclient.NewDasGraphHttpClient()
		redisClient, err := utils.RedisDB("DB1")
		if err != nil {
			log.Error("获取 Redis 客户端失败", zap.Error(err))
			return
		}

		tripTime := yxChangeSignal.Time
		equipmentMrid := item.EquipmentMrid
		yxValue := item.Value

		if yxValue == 0 {
			// 跳闸：通过回调异步启动跳闸任务（任务构造见各监听方注入的实现）
			if launchTrip != nil {
				launchTrip(ctx, equipmentMrid, tripTime)
			}
		} else if yxValue == 1 {
			equipment, err := yfkHttpClient.EquipmentService().ListVo(ctx, equipmentMrid)
			if err != nil {
				log.Error("调用配置服务查询设备信息失败", zap.Error(err), zap.String("equipmentMrid", equipmentMrid))
				continue
			}
			if equipment == nil {
				log.Info("设备查询不到信息", zap.String("equipmentMrid", equipmentMrid))
				continue
			}
			equipmentType := equipment.EquipmentType
			if constant.BreakerType != equipmentType {
				log.Info("设备类型不属于断路器", zap.String("equipmentMrid", equipmentMrid), zap.Int("equipmentType", equipmentType))
				continue
			}
			// 馈线信息（无条件查询馈线信息，feederMrid为空时用查询结果兜底）
			feederMrid := equipment.FeederMrid
			feederDTO, err := dasGraphClient.TopoAnalysisService().QueryFeederByOutputSwitchId(ctx, equipmentMrid)
			if err != nil {
				log.Error("调用拓扑分析服务查询馈线信息失败", zap.Error(err), zap.String("equipmentMrid", equipmentMrid))
				continue
			}
			if feederMrid == "" {
				feederMrid = feederDTO.ID
			}
			baseFeeder, err := yfkHttpClient.BaseFeederService().GetFeeder(ctx, feederMrid)
			if err != nil {
				log.Error("调用配置服务查询馈线信息失败", zap.Error(err), zap.String("equipmentMrid", equipmentMrid))
				continue
			}

			// 图形信息
			graphId := baseFeeder.MonitorGraph
			busbarSectionPath, err := dasGraphClient.TopoAnalysisService().QueryBusbarSectionPathBySwitchId(ctx, graphId, equipmentMrid)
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
			relatedOpenSwitches, err := dasGraphClient.TopoAnalysisService().QueryRelatedOpenSwitchBySwitchId(ctx, graphId, equipmentMrid)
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

			// 仅当故障区域关联的开关全部处于分闸状态时，才取消馈线段着色（删除FA_AREA_ALLLSONLINE）
			isAllOpen := true
			for _, sw := range switchSet {
				if sw == nil || !sw.IsOpen {
					isAllOpen = false
					break
				}
			}
			if isAllOpen && len(switchSet) > 0 {
				ids := make([]string, 0, len(switchSet))
				for _, sw := range switchSet {
					ids = append(ids, sw.ID)
				}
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
				executingRecords, err := storeFactory.FaultRecoveryRecordRepository().ListExecutingRecords(ctx)
				if err != nil {
					log.Error("查询执行中的自愈记录失败", zap.Error(err))
				}
				if len(executingRecords) > 0 {
					err := storeFactory.FaultRecoveryRecordRepository().UpdateExecutingRecordByFeederId(ctx, feederMrid)
					if err != nil {
						log.Error("更新执行中的自愈记录失败", zap.Error(err))
						return
					}
					log.Info("更新执行中的自愈记录成功", zap.String("feederMrid", feederMrid), zap.Int("recordCount", len(executingRecords)))

					faultId := executingRecords[0].FaultId

					singleFaultRecordTable, recErr := s.FaBasicFunction().GetSingleFaultRecordTable(faultId)
					if recErr != nil {
						singleFaultRecordTable = nil
					}
					if singleFaultRecordTable != nil {
						feederId := singleFaultRecordTable.FeederID
						feederTopology, err := dasGraphClient.TopoAnalysisService().QueryAdjacentFaGraphAndFeederTopology(ctx, feederId)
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
