package dataquery_task

import (
	"context"
	"git.utapp.cn/das-go/internal/das-config-server/enums/equipment_type_enum"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"strconv"
	"time"
)

type PhotovoltaicTask struct {
	dasConfigSrv srv_interface.Service
	redisCli     *redis.Redis
}

func (p *PhotovoltaicTask) AggregateDailyDataToWeekly() {
	// 从数据库查询所有光伏设备
	var equipmentList []*tbaseequipment.TBaseEquipment
	err := p.dasConfigSrv.Store().GetGORMDB().WithContext(context.Background()).
		Model(&tbaseequipment.TBaseEquipment{}).
		Where("equipment_type = ?", equipment_type_enum.PHOTOVOLTAIC.GetEquipmentTypeLabel()).
		Select("mrid").
		Find(&equipmentList).Error

	if err != nil {
		log.Errorf("查询光伏设备失败: %+v", err)
		return
	}

	// 从redis查询当日数据 日发电量 DWh
	ycKeys := make([]string, 0)
	weekKeys := make([]string, 0)
	for _, equipment := range equipmentList {
		if equipment.Mrid != "" {
			ycKeys = append(ycKeys, "t_dt_yc:"+equipment.Mrid+":DWh")
			weekKeys = append(weekKeys, "t_dt_statistics_key:"+equipment.Mrid+":WeekWh")
			weekKeys = append(weekKeys, "t_dt_statistics_key:"+equipment.Mrid+":MonthWh")
		}
	}
	// 批量查询当日数据
	ycMap, err := utils.HPipGetData2Map(context.Background(), p.redisCli.Client, ycKeys)
	if err != nil {
		log.Errorf("查询当日数据失败: %+v", err)
		return
	}

	// 查询周数据key 周发电量 WeekWh
	weekMap, err := utils.HPipGetData2Map(context.Background(), p.redisCli.Client, weekKeys)
	if err != nil {
		log.Errorf("查询周数据失败: %+v", err)
		return
	}
	weekMapString := make(map[string]map[string]string)
	// 将当日数据累加到周数据
	timeNow := time.Now().UnixMilli()
	for _, equipment := range equipmentList {
		if equipment.Mrid != "" {
			p.calcWeekMonthData(weekMapString, equipment.Mrid, ":WeekWh", weekMap, ycMap, timeNow)
			p.calcWeekMonthData(weekMapString, equipment.Mrid, ":MonthWh", weekMap, ycMap, timeNow)
		}
	}

	// 更新redis
	if len(weekMapString) > 0 {
		err = utils.HSetPipelined(context.Background(), p.redisCli.Client, weekMapString)
		if err != nil {
			log.Errorf("更新redis数据失败: %+v", err)
			return
		}
	}

}

// calcWeekMonthData 计算周月数据
func (p *PhotovoltaicTask) calcWeekMonthData(weekMapString map[string]map[string]string, id, key string,
	weekMap map[string]map[string]string, ycMap map[string]map[string]string, timeVal int64) {
	ycKey := "t_dt_yc:" + id + ":DWh"
	weekKey := "t_dt_statistics_key:" + id + key

	var statistics map[string]string
	if val, exists := weekMap[weekKey]; exists {
		statistics = val
	}

	var yc map[string]string
	if val, exists := ycMap[ycKey]; exists {
		yc = val
	}

	temp := make(map[string]string)
	temp["quality"] = "1"
	temp["time"] = strconv.FormatInt(timeVal, 10)

	if statistics == nil || statistics["value"] == "" {
		// 说明没有这个数据，需要新增
		if yc != nil && yc["value"] != "" {
			temp["value"] = yc["value"]
			weekMapString[weekKey] = temp
		}
	} else {
		// 说明存在这个数据，需要更新
		if yc != nil && yc["value"] != "" {
			ycValue, _ := strconv.ParseFloat(yc["value"], 64)
			statisticsValue, _ := strconv.ParseFloat(statistics["value"], 64)
			newValue := ycValue + statisticsValue
			temp["value"] = strconv.FormatFloat(newValue, 'f', -1, 64)
			weekMapString[weekKey] = temp
		}
	}
}

// ClearWeeklyData 清空周数据
func (p *PhotovoltaicTask) ClearWeeklyData() {
	// 从数据库查询所有光伏设备
	var equipmentList []*tbaseequipment.TBaseEquipment
	err := p.dasConfigSrv.Store().GetGORMDB().WithContext(context.Background()).
		Model(&tbaseequipment.TBaseEquipment{}).
		Where("equipment_type = ?", equipment_type_enum.PHOTOVOLTAIC.GetEquipmentTypeLabel()).
		Select("mrid").
		Find(&equipmentList).Error

	if err != nil {
		log.Errorf("查询光伏设备失败: %+v", err)
		return
	}

	// 从redis查询周数据
	weekKeys := make([]string, 0)
	timeNow := time.Now().UnixMilli()
	for _, equipment := range equipmentList {
		if equipment.Mrid != "" {
			weekKeys = append(weekKeys, "t_dt_statistics_key:"+equipment.Mrid+":WeekWh")
		}
	}

	// 批量查询周数据
	weekMap, err := utils.HPipGetData2Map(context.Background(), p.redisCli.Client, weekKeys)
	if err != nil {
		log.Errorf("查询周数据失败: %+v", err)
		return
	}

	weekMapString := make(map[string]map[string]string)
	// 重置数据
	for key, _ := range weekMap {
		temp := make(map[string]string)
		temp["value"] = "0"
		temp["quality"] = "1"
		temp["time"] = strconv.FormatInt(timeNow, 10)
		weekMapString[key] = temp
	}

	// 更新redis
	if len(weekMapString) > 0 {
		err = utils.HSetPipelined(context.Background(), p.redisCli.Client, weekMapString)
		if err != nil {
			log.Errorf("更新redis数据失败: %+v", err)
			return
		}
	}
	log.Info("光伏周数据已清空")
}

// MonthlyTask 清空月数据
func (p *PhotovoltaicTask) MonthlyTask() {
	// 从数据库查询所有光伏设备
	var equipmentList []*tbaseequipment.TBaseEquipment
	err := p.dasConfigSrv.Store().GetGORMDB().WithContext(context.Background()).
		Model(&tbaseequipment.TBaseEquipment{}).
		Where("equipment_type = ?", equipment_type_enum.PHOTOVOLTAIC.GetEquipmentTypeLabel()).
		Select("mrid").
		Find(&equipmentList).Error

	if err != nil {
		log.Errorf("查询光伏设备失败: %+v", err)
		return
	}

	// 从redis查询月数据
	monthKeys := make([]string, 0)
	for _, equipment := range equipmentList {
		if equipment.Mrid != "" {
			monthKeys = append(monthKeys, "t_dt_statistics_key:"+equipment.Mrid+":MonthWh")
		}
	}

	// 批量查询月数据
	monthMap, err := utils.HPipGetData2Map(context.Background(), p.redisCli.Client, monthKeys)
	if err != nil {
		log.Errorf("查询月数据失败: %+v", err)
		return
	}

	monthMapString := make(map[string]map[string]string)
	// 重置数据
	for key, _ := range monthMap {
		temp := make(map[string]string)
		temp["value"] = "0"
		temp["quality"] = "1"
		monthMapString[key] = temp
	}

	// 更新redis
	if len(monthMapString) > 0 {
		err = utils.HSetPipelined(context.Background(), p.redisCli.Client, monthMapString)
		if err != nil {
			log.Errorf("更新redis数据失败: %+v", err)
			return
		}
	}

	log.Info("光伏月数据已清空")
}
func NewPhotovoltaicTask(srv srv_interface.Service) *PhotovoltaicTask {
	redisCli, _ := datasource.GetRedisManager().GetClient("DB0")
	return &PhotovoltaicTask{
		dasConfigSrv: srv,
		redisCli:     redisCli,
	}
}
