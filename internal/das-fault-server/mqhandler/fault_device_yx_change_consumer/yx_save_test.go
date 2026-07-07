package fault_device_yx_change_consumer

import (
	"context"
	"testing"

	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/das-go/internal/das-fault-server/constant"
	"git.utapp.cn/das-go/internal/das-fault-server/utils"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

/**
 * @author wangshuo1
 * @time 2026/6/26 15:34
 * @desc
 * @version 1.0
 */

func TestYxChange(t *testing.T) {

	redisClient := redis.NewClient(&redis.Options{
		Addr:     "192.168.52.184:6379",
		Password: "RD5TKExE#Id2wXs1",
		DB:       1,
	})

	//yxMap, err := utils.DevYxMap("PD_1977531490490220544", "PD_1977531490490220544")
	//if err != nil {
	//	log.Error("获取遥信数据失败", zap.Error(err))
	//}
	//log.Info("遥信数据", zap.Any("yxMap", yxMap))
	//data, err := utils.GetYxData(context.Background(), redisClient, "t_fa_yx_data:PD_1977531490490220544:PTOC_Op_I")
	//if err != nil {
	//	log.Error("获取遥信数据失败", zap.Error(err))
	//}
	//log.Info("遥信数据", zap.Any("data", data))

	// ***************************************

	//item := &api.YxItem{
	//	Quality:       1,
	//	Value:         1,
	//	StationMrid:   "PD_30000000_1977730267687243776",
	//	LastTime:      1782702794848,
	//	Type:          constant.OverCurrent,
	//	Mrid:          "PD_1977748644875030528:PTOC_Op_I",
	//	EquipmentMrid: "PD_1977748644875030528",
	//}

	item := &api.YxItem{
		Quality:       1,
		Value:         1,
		StationMrid:   "PD_30000000_1222711",
		LastTime:      1783308251000,
		Type:          constant.OverCurrent,
		Mrid:          "PD_30500000_666194:PTOC_Op_I",
		EquipmentMrid: "PD_30500000_666194",
	}
	key := constant.YX_DATA_PREFIX_KEY + item.Mrid
	log.Info("key信息", zap.String("key", key))
	log.Info("item信息", zap.Any("item", item))

	_ = utils.SaveYxData(context.Background(), redisClient, key, item)
}
