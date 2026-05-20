package dataquery_task

import (
	"context"
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/enums/equipment_type_enum"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"strconv"
)

type BiogasTask struct {
	dasConfigSrv srv_interface.Service
	redisCli     *redis.Redis
}

func NewBiogasTask(srv srv_interface.Service) *BiogasTask {
	redisCli, _ := datasource.GetRedisManager().GetClient("DB0")
	return &BiogasTask{
		dasConfigSrv: srv,
		redisCli:     redisCli,
	}
}

// SaveDailyData 任务 1：每天 00:05 执行，将当日累计电量保存，以便于实时累计电量根据日期计算日、周、月电量
// 查询累计电量并保存
func (bt *BiogasTask) SaveDailyData() {
	defer func() {
		if r := recover(); r != nil {
			fmt.Printf("沼气保存昨天累计电量异常: %v\n", r)
		}
	}()

	// 从数据库查询所有沼气设备
	equipmentList := bt.getList()

	// 从redis查询当日数据 累计电量 SupWh_Tm SupWh_Tm_Old
	ycKeys := make(map[string]bool)
	for _, equipment := range equipmentList {
		key := fmt.Sprintf("%s%s:%s", "t_dt_yc:", equipment.Mrid, "SupWh_Tm")
		ycKeys[key] = true
	}

	// 转换为切片
	keys := make([]string, 0, len(ycKeys))
	for key := range ycKeys {
		keys = append(keys, key)
	}

	// 从redis批量获取数据
	ycMap, err := utils.HPipGetData2Map(context.Background(), bt.redisCli.Client, keys)
	if err != nil {
		fmt.Printf("从Redis批量获取沼气设备数据失败: %v\n", err)
		return
	}

	// 保存昨天累计电量
	bt.saveOldData(equipmentList, ":SupWh_Tm", ":SupWh_Tm_Old", ycMap)
}

// saveOldData 保存旧的电能数据
func (bt *BiogasTask) saveOldData(equipmentList []*tbaseequipment.TBaseEquipment, sourceKeySuffix, targetKeySuffix string,
	ycMap map[string]map[string]string) {

	updateMap := make(map[string]map[string]string)

	for _, equipment := range equipmentList {
		if equipment.Mrid != "" {
			sourceKey := "t_dt_yc:" + equipment.Mrid + sourceKeySuffix
			targetKey := "t_dt_statistics_key:" + equipment.Mrid + targetKeySuffix

			var sourceValue map[string]string
			if val, exists := ycMap[sourceKey]; exists {
				sourceValue = val
			}

			// 如果源数据不存在或质量码为0，则跳过
			if sourceValue == nil || sourceValue["quality"] == "0" {
				continue
			}

			temp := make(map[string]string)
			temp["quality"] = "1"

			// 如果源数据值不为null，则保存
			if sourceValue["value"] != "" {
				temp["value"] = sourceValue["value"]
				updateMap[targetKey] = temp
			}
		}
	}

	// 更新redis
	if len(updateMap) > 0 {
		err := utils.HSetPipelined(context.Background(), bt.redisCli.Client, updateMap)
		if err != nil {
			log.Errorf("更新redis数据失败: %+v", err)
		}
	}
}

// CalcDailyData 任务 2：每15分钟 计算当日电量
func (bt *BiogasTask) CalcDailyData() {
	// 当前累计减去昨日累计
	equipmentList := bt.getList()

	ycKeys := make([]string, 0, len(equipmentList))
	statKeys := make([]string, 0, len(equipmentList))

	for _, equipment := range equipmentList {
		if equipment.Mrid != "" {
			ycKeys = append(ycKeys, fmt.Sprintf("%s%s:%s", "t_dt_yc:", equipment.Mrid, "SupWh_Tm"))
			statKeys = append(statKeys, fmt.Sprintf("%s%s:%s", "t_dt_statistics_key:", equipment.Mrid, "SupWh_Tm_Old"))
		}
	}

	// 批量查询当前累计数据
	ycMap, err := utils.HPipGetData2Map(context.Background(), bt.redisCli.Client, ycKeys)
	if err != nil {
		log.Errorf("查询当前累计数据失败: %+v", err)
		return
	}

	// 批量查询昨日累计数据
	statisticsMap, err := utils.HPipGetData2Map(context.Background(), bt.redisCli.Client, statKeys)
	if err != nil {
		log.Errorf("查询昨日累计数据失败: %+v", err)
		return
	}

	// 计算日数据
	bt.calcToday(equipmentList, ":SupWh_Tm", ":SupWh_Tm_Old", ycMap, statisticsMap)
}

// calcToday 计算今日发电
func (bt *BiogasTask) calcToday(equipmentList []*tbaseequipment.TBaseEquipment, yc, stat string,
	ycMap, statisticsMap map[string]map[string]string) {

	defer func() {
		if r := recover(); r != nil {
			log.Errorf("沼气计算当日电量异常: %v", r)
		}
	}()

	weekMapString := make(map[string]map[string]string)
	for _, equipment := range equipmentList {
		ycKey := fmt.Sprintf("%s%s%s", "t_dt_yc:", equipment.Mrid, yc)
		oldKey := fmt.Sprintf("%s%s%s", "t_dt_statistics_key:", equipment.Mrid, stat)

		dtYc, ycExists := ycMap[ycKey]
		statistics, statExists := statisticsMap[oldKey]

		if !ycExists || !statExists {
			continue
		}

		// 计算当日电量
		temp := make(map[string]string)
		temp["quality"] = "1"

		// 检查value是否存在
		ycValueStr, ycHasValue := dtYc["value"]
		statValueStr, statHasValue := statistics["value"]

		if ycHasValue && statHasValue && ycValueStr != "" && statValueStr != "" {
			// 解析浮点数
			ycValue, ycErr := strconv.ParseFloat(ycValueStr, 64)
			statValue, statErr := strconv.ParseFloat(statValueStr, 64)

			if ycErr == nil && statErr == nil {
				if ycValue < statValue {
					log.Error("沼气昨日累计正向或反向电量大于今日，重置数据")
					temp["value"] = fmt.Sprintf("%g", ycValue)
					// 今日数据设置到昨日数据
					weekMapString[oldKey] = temp
				} else {
					temp["value"] = fmt.Sprintf("%g", ycValue-statValue)
				}

				dayKey := fmt.Sprintf("%s%s:SupWh_Tm_Day", "t_dt_statistics_key:", equipment.Mrid)
				weekMapString[dayKey] = temp
			}
		}
	}

	// 更新redis
	if len(weekMapString) > 0 {
		err := utils.HSetPipelined(context.Background(), bt.redisCli.Client, weekMapString)
		if err != nil {
			log.Errorf("沼气计算当日电量异常: %+v", err)
		}
	}
}

// AggregateDailyDataToWeekly 任务 3：每天00:00执行 将当日电量累加到周、月
func (bt *BiogasTask) AggregateDailyDataToWeekly() {
	// 将当日电量累加到周、月
	equipmentList := bt.getList()

	statKeys := make([]string, 0, len(equipmentList)*3)
	for _, equipment := range equipmentList {
		if equipment.Mrid != "" {
			statKeys = append(statKeys, fmt.Sprintf("%s%s:%s", "t_dt_statistics_key:", equipment.Mrid, "SupWh_Tm_Day"))
			statKeys = append(statKeys, fmt.Sprintf("%s%s:%s", "t_dt_statistics_key:", equipment.Mrid, "SupWh_Tm_Week"))
			statKeys = append(statKeys, fmt.Sprintf("%s%s:%s", "t_dt_statistics_key:", equipment.Mrid, "SupWh_Tm_Month"))
		}
	}

	// 批量查询统计数据
	statisticsMap, err := utils.HPipGetData2Map(context.Background(), bt.redisCli.Client, statKeys)
	if err != nil {
		log.Errorf("查询统计数据失败: %+v", err)
		return
	}

	// 累加到周、月数据
	bt.aggregateToWeek(equipmentList, ":SupWh_Tm_Day", ":SupWh_Tm_Week", statisticsMap)
	bt.aggregateToWeek(equipmentList, ":SupWh_Tm_Day", ":SupWh_Tm_Month", statisticsMap)
}

// aggregateToWeek 今日发电累加到周、月
func (bt *BiogasTask) aggregateToWeek(equipmentList []*tbaseequipment.TBaseEquipment, yc, stat string,
	statisticsMap map[string]map[string]string) {

	defer func() {
		if r := recover(); r != nil {
			log.Errorf("沼气计算当日电量累加到周、月异常: %v", r)
		}
	}()

	weekMapString := make(map[string]map[string]string)
	for _, equipment := range equipmentList {
		dayKey := fmt.Sprintf("%s%s%s", "t_dt_statistics_key:", equipment.Mrid, yc)
		oldKey := fmt.Sprintf("%s%s%s", "t_dt_statistics_key:", equipment.Mrid, stat)

		day, dayExists := statisticsMap[dayKey]
		week, weekExists := statisticsMap[oldKey]

		if !dayExists {
			continue
		}

		// 计算当日电量
		temp := make(map[string]string)
		temp["quality"] = "1"
		temp["value"] = "0"

		if !weekExists {
			// 如果周数据不存在，使用当日数据值
			if dayValueStr, dayHasValue := day["value"]; dayHasValue && dayValueStr != "" {
				temp["value"] = dayValueStr
			}
		} else {
			// 如果周数据存在，累加当日数据值和周数据值
			dayValueStr, dayHasValue := day["value"]
			weekValueStr, weekHasValue := week["value"]

			if dayHasValue && weekHasValue && dayValueStr != "" && weekValueStr != "" {
				dayValue, dayErr := strconv.ParseFloat(dayValueStr, 64)
				weekValue, weekErr := strconv.ParseFloat(weekValueStr, 64)

				if dayErr == nil && weekErr == nil {
					sumValue := dayValue + weekValue
					temp["value"] = fmt.Sprintf("%g", sumValue)
				}
			}
		}

		weekMapString[oldKey] = temp
	}

	// 更新redis
	err := utils.HSetPipelined(context.Background(), bt.redisCli.Client, weekMapString)
	if err != nil {
		log.Errorf("沼气计算当日电量累加到周、月异常: %+v", err)
	}
}

// ClearWeeklyData 任务 4：每周一 00:00 清空周数据
func (bt *BiogasTask) ClearWeeklyData() {
	defer func() {
		if r := recover(); r != nil {
			log.Errorf("沼气清空周数据时出现异常: %v", r)
		}
	}()

	// 从数据库查询所有沼气设备
	equipmentList := bt.getList()
	bt.clearData(equipmentList, ":SupWh_Tm_Week")
	log.Info("沼气周数据已清空")
}

// MonthlyTask 任务 5：每月 00:00 执行的定时任务（每月 1 号 00:00） 清空月数据
func (bt *BiogasTask) MonthlyTask() {
	defer func() {
		if r := recover(); r != nil {
			log.Errorf("沼气清空月数据时出现异常: %v", r)
		}
	}()

	// 从数据库查询所有沼气设备
	equipmentList := bt.getList()
	bt.clearData(equipmentList, ":SupWh_Tm_Month")
	log.Info("沼气月数据已清空")
}

// clearData 清空统计数据
func (bt *BiogasTask) clearData(equipmentList []*tbaseequipment.TBaseEquipment, dataType string) {
	keys := make([]string, 0)

	for _, equipment := range equipmentList {
		if equipment.Mrid != "" {
			keys = append(keys, fmt.Sprintf("%s%s%s", "t_dt_statistics_key:", equipment.Mrid, dataType))
		}
	}

	if len(keys) == 0 {
		return
	}

	// 批量查询数据
	dataMap, err := utils.HPipGetData2Map(context.Background(), bt.redisCli.Client, keys)
	if err != nil {
		log.Errorf("查询统计数据失败: %+v", err)
		return
	}

	resetMap := make(map[string]map[string]string)
	// 重置数据
	for key := range dataMap {
		temp := make(map[string]string)
		temp["value"] = "0"
		temp["quality"] = "1"
		resetMap[key] = temp
	}

	// 更新redis
	if len(resetMap) > 0 {
		err = utils.HSetPipelined(context.Background(), bt.redisCli.Client, resetMap)
		if err != nil {
			log.Errorf("清空周、月数据统计时出现异常: %+v", err)
			return
		}
	}
}

// getList 获取风机设备列表
func (bt *BiogasTask) getList() []*tbaseequipment.TBaseEquipment {
	var equipmentList []*tbaseequipment.TBaseEquipment
	err := bt.dasConfigSrv.Store().GetGORMDB().WithContext(context.Background()).
		Model(&tbaseequipment.TBaseEquipment{}).
		Where("equipment_type = ?", equipment_type_enum.BIOGAS.GetEquipmentTypeLabel()). // 风机设备类型
		Select("mrid").
		Find(&equipmentList).Error

	if err != nil {
		log.Errorf("查询风机设备列表失败: %+v", err)
		return []*tbaseequipment.TBaseEquipment{}
	}

	return equipmentList
}
