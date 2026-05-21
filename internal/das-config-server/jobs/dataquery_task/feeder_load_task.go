package dataquery_task

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"time"
)

type FeederLoadTask struct {
	dasConfigSrv srv_interface.Service
	redisCli     *redis.Redis
}

func NewFeederLoadTask(srv srv_interface.Service) *FeederLoadTask {
	redisCli, _ := datasource.GetRedisManager().GetClient("DB0")
	return &FeederLoadTask{
		dasConfigSrv: srv,
		redisCli:     redisCli,
	}
}

//// SyncCXFTULoad 馈线负载类型的定时任务
//// 每十分钟执行一次
//func (flt *FeederLoadTask) SyncCXFTULoad() {
//	// 调用topo接口查询所有馈线出线开关
//	switchList, err := flt.dasConfigSrv.TopoService().QueryAllOutputSwitchList(context.Background())
//	if err != nil || len(switchList) == 0 {
//		log.Debug("未查询到出线开关设备")
//		return
//	}
//
//	// 提取mrid列表
//	mrids := make([]string, 0, len(switchList))
//	for _, switchDTO := range switchList {
//		mrids = append(mrids, switchDTO.Id)
//	}
//
//	// 查询设备列表
//	var equipmentList []*tbaseequipment.TBaseEquipment
//	err = flt.dasConfigSrv.Store().GetGORMDB().
//		Where("mrid IN ?", mrids).
//		Find(&equipmentList).Error
//
//	if err != nil || len(equipmentList) == 0 {
//		log.Debug("未查询到相关设备")
//		return
//	}
//
//	tempTime := time.Now().UnixNano() / 1e6 // 毫秒时间戳
//
//	for _, equipment := range equipmentList {
//		var maxIn float64 = 0
//		ratedCurrent := 1.0 // 默认额定电流防止分母为0
//		var lineLoadingRate float64 = 0
//		loadType := -1 // 过载类型0：空载，1：轻载，2：重载，4：过载
//
//		// 获取A相电流 (FTUIA)
//		tDtYcIa, err := flt.getTDtYcFromRedis(equipment.Mrid, "FTUIA")
//		if err == nil && tDtYcIa != nil && tDtYcIa.Quality != nil && *tDtYcIa.Quality == 1 {
//			maxIn = tDtYcIa.Value
//			if equipment.LedgerCase != "" {
//				ratedCurrent, err = flt.getRatedCurrent(equipment.LedgerCase) // 解析XML模板文件获取额定电流
//				if err != nil {
//					log.Debugf("设备：%s，未获取到额定电流", equipment.Mrid)
//					continue
//				}
//				lineLoadingRate = (maxIn / ratedCurrent) * 100.0 // 计算负载率
//			}
//		} else {
//			// 如果电流数据无效则跳过
//			continue
//		}
//
//		// 根据负载率确定负载类型
//		if lineLoadingRate <= 0 {
//			loadType = 0 // 空载
//		} else if lineLoadingRate <= 30 {
//			loadType = 1 // 轻载
//		} else if lineLoadingRate >= 70 && lineLoadingRate < 100 {
//			loadType = 2 // 重载
//		} else if lineLoadingRate >= 100 {
//			loadType = 4 // 过载
//		}
//
//		// 拼接记录负载率的键
//		equipmentKey := fmt.Sprintf("%s:%s:%s", "t_dt_load", equipment.Mrid, "FTU_LOAD_RATE")
//
//		// 判断实时数据库是否有数据
//		hasKey := utils.HasKey(context.Background(), flt.redisCli.Client, equipmentKey)
//		if hasKey {
//			// 如果有效更新实时数据
//			tdLoadStatus, err := flt.getTDtLoadFromRedis(equipment.Mrid, "FTU_LOAD_RATE")
//			if err == nil && tdLoadStatus != nil {
//				if tdLoadStatus.LoadType == loadType {
//					tdLoadStatus.LoadRate = &lineLoadingRate
//				} else {
//					tdLoadStatus.LoadType = loadType
//					tdLoadStatus.LoadRate = &lineLoadingRate
//					tdLoadStatus.LastUpdateTime = &tempTime
//				}
//				// 更新到Redis
//				dataMap := map[string]interface{}{
//					"loadType":       tdLoadStatus.LoadType,
//					"loadRate":       *tdLoadStatus.LoadRate,
//					"lastUpdateTime": *tdLoadStatus.LastUpdateTime,
//					"mrid":           tdLoadStatus.Mrid,
//				}
//				utils.HSetData(context.Background(), flt.redisCli.Client, equipmentKey, dataMap)
//			}
//		} else {
//			// 如果无效则创建插入实时数据
//			tdLoadStatus := &LoadStatus{
//				LoadType:       loadType,
//				LoadRate:       &lineLoadingRate,
//				LastUpdateTime: &tempTime,
//				Mrid:           equipment.Mrid,
//			}
//			dataMap := map[string]interface{}{
//				"loadType":       tdLoadStatus.LoadType,
//				"loadRate":       *tdLoadStatus.LoadRate,
//				"lastUpdateTime": *tdLoadStatus.LastUpdateTime,
//				"mrid":           tdLoadStatus.Mrid,
//			}
//			utils.HSetData(context.Background(), flt.redisCli.Client, equipmentKey, dataMap)
//		}
//	}
//}
