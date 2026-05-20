package dataquery_task

import (
	"context"
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/dataquery_api"
	"git.utapp.cn/das-go/internal/das-config-server/enums/equipment_type_enum"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"sort"
	"time"
)

type ChargingTask struct {
	dasConfigSrv srv_interface.Service
	redisCli     *redis.Redis
}

func NewChargingTask(srv srv_interface.Service) *ChargingTask {
	redisCli, _ := datasource.GetRedisManager().GetClient("DB0")
	return &ChargingTask{
		dasConfigSrv: srv,
		redisCli:     redisCli,
	}
}

// ExecuteDailyTask 每15分钟执行的定时任务
// 充电时长:ChaW_Hours、存盘
func (ct *ChargingTask) ExecuteDailyTask() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("充电时长ChaW_Hours统计定时任务执行时出现异常: %v\n", r)
		}
	}()

	// 获取设备
	equipmentList := ct.getList()

	// 查询历史曲线 ChaW 输出功率
	for _, equipment := range equipmentList {
		singleValueList := []string{fmt.Sprintf("%s:%s", equipment.Mrid, "ChaW")}

		// 获取今天的日期
		now := time.Now()
		today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		startOfDay := today.UnixNano() / 1e6                // 转换为毫秒时间戳
		endOfDay := today.AddDate(0, 0, 1).UnixNano() / 1e6 // 明天0点的时间戳，即今天24点

		// 调用历史数据服务获取数据
		voList, err := ct.dasConfigSrv.DataQueryService().HistoryService().GetHistoryRecordVoList(
			context.Background(),
			singleValueList,
			utils.DateFormatTimestamp(startOfDay),
			utils.DateFormatTimestamp(endOfDay),
		)
		if err != nil {
			fmt.Printf("获取设备%s的历史数据失败: %v\n", equipment.Mrid, err)
			continue
		}

		var allRecords []*dataquery_api.HistoryRecordData
		for _, vo := range voList {
			allRecords = append(allRecords, vo.Data...)
		}

		// 按时间排序
		sort.Slice(allRecords, func(i, j int) bool {
			return allRecords[i].Time < allRecords[j].Time
		})

		// 统计充电时长和充电电量
		var totalEnergy float64
		var totalDuration float64

		// 单位转换因子：60 * 60 * 1000 ms = 1 hour
		unit := 60.0 * 60.0 * 1000.0

		// 计算充电量（功率*时间积分）
		for i := 0; i < len(allRecords)-1; i++ {
			current := allRecords[i]
			next := allRecords[i+1]

			// 只计算充电状态下的电量
			if current.Value > 0 {
				power := current.Value
				// 时间间隔，转换为小时
				timeInterval := float64(next.Time-current.Time) / unit
				// 功率(kW) * 时间(小时) = 电量(kWh)
				totalEnergy += power * timeInterval
				totalDuration += timeInterval
			}
		}

		// 存入redis - 充电时长
		keyChad := fmt.Sprintf("%s%s:%s", "t_dt_statistics_key:", equipment.Mrid, "ChaW_Hours")
		resultMap := map[string]interface{}{
			"value":   fmt.Sprintf("%.2f", totalDuration),
			"quality": "1",
		}
		err = ct.redisCli.Client.HMSet(context.Background(), keyChad, resultMap).Err()
		if err != nil {
			fmt.Printf("存入redis失败 - 充电时长: %v\n", err)
		}

		// 存入redis - 充电量
		keyEnergy := fmt.Sprintf("%s%s:%s", "t_dt_statistics_key:", equipment.Mrid, "ChadWh")
		energyMap := map[string]interface{}{
			"value":   fmt.Sprintf("%.2f", totalEnergy),
			"quality": "1",
		}
		err = ct.redisCli.Client.HMSet(context.Background(), keyEnergy, energyMap).Err()
		if err != nil {
			fmt.Printf("充电时长ChaW_Hours统计定时任务执行时出现异常: %v\n", err)
		}
	}
}

// getList 获取设备列表
func (ct *ChargingTask) getList() []*tbaseequipment.TBaseEquipment {
	var equipmentList []*tbaseequipment.TBaseEquipment

	// 查询条件：设备类型为充电枪
	db := ct.dasConfigSrv.Store().GetGORMDB()
	err := db.Where("equipment_type = ?", equipment_type_enum.CHARGING.GetEquipmentTypeLabel()).
		Select("mrid").
		Find(&equipmentList).Error

	if err != nil {
		fmt.Printf("获取充电桩设备列表失败: %v\n", err)
		return []*tbaseequipment.TBaseEquipment{}
	}

	return equipmentList
}
