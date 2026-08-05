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
)

type TransformerTask struct {
	dasConfigSrv srv_interface.Service
	redisCli     *redis.Redis
}

func NewTransformerTask(srv srv_interface.Service) *TransformerTask {
	redisCli, _ := datasource.GetRedisManager().GetClient("DB0")
	return &TransformerTask{
		dasConfigSrv: srv,
		redisCli:     redisCli,
	}
}

// SaveDailyData 保存当日正向有功电能和反向有功电能
func (t *TransformerTask) SaveDailyData() {
	// 从数据库查询所有配变设备
	equipmentList := t.getList()

	// 从redis查询当日数据 累计电量 SupWh RevWh SupWh_Old RevWh_Old
	ycKeys := make([]string, 0)
	for _, equipment := range equipmentList {
		if equipment.Mrid != "" {
			ycKeys = append(ycKeys, "t_dt_yc:"+equipment.Mrid+":SupWh")
			ycKeys = append(ycKeys, "t_dt_yc:"+equipment.Mrid+":RevWh")
		}
	}

	// 批量查询当日数据
	ycMap, err := utils.HPipGetData2Map(context.Background(), t.redisCli.Client, ycKeys)
	if err != nil {
		log.Errorf("查询当日数据失败: %+v", err)
		return
	}

	// 保存昨天正向有功电能和反向有功电能
	t.saveOldData(equipmentList, ":SupWh", ":SupWh_Old", ycMap)
	t.saveOldData(equipmentList, ":RevWh", ":RevWh_Old", ycMap)
}

// CalcDailyData 计算日数据
func (t *TransformerTask) CalcDailyData() {
	// 当前累计减去昨日累计
	equipmentList := t.getList()

	ycKeys := make([]string, 0)
	statKeys := make([]string, 0)

	for _, equipment := range equipmentList {
		if equipment.Mrid != "" {
			ycKeys = append(ycKeys, "t_dt_yc:"+equipment.Mrid+":SupWh")
			ycKeys = append(ycKeys, "t_dt_yc:"+equipment.Mrid+":RevWh")
			statKeys = append(statKeys, "t_dt_statistics_key:"+equipment.Mrid+":SupWh_Old")
			statKeys = append(statKeys, "t_dt_statistics_key:"+equipment.Mrid+":RevWh_Old")
		}
	}

	// 批量查询当前累计数据
	ycMap, err := utils.HPipGetData2Map(context.Background(), t.redisCli.Client, ycKeys)
	if err != nil {
		log.Errorf("查询当前累计数据失败: %+v", err)
		return
	}

	// 批量查询昨日累计数据
	statisticsMap, err := utils.HPipGetData2Map(context.Background(), t.redisCli.Client, statKeys)
	if err != nil {
		log.Errorf("查询昨日累计数据失败: %+v", err)
		return
	}

	// 计算日数据
	t.calcToday(equipmentList, ":SupWh", ":SupWh_Old", ycMap, statisticsMap)
	t.calcToday(equipmentList, ":RevWh", ":RevWh_Old", ycMap, statisticsMap)
}

// AggregateDailyDataToWeekly 将当日电量累加到周、月
func (t *TransformerTask) AggregateDailyDataToWeekly() {
	// 将当日电量累加到周、月
	equipmentList := t.getList()

	statKeys := make([]string, 0)
	for _, equipment := range equipmentList {
		if equipment.Mrid != "" {
			statKeys = append(statKeys, "t_dt_statistics_key:"+equipment.Mrid+":SupWh_Day")
			statKeys = append(statKeys, "t_dt_statistics_key:"+equipment.Mrid+":SupWh_Week")
			statKeys = append(statKeys, "t_dt_statistics_key:"+equipment.Mrid+":SupWh_Month")
			statKeys = append(statKeys, "t_dt_statistics_key:"+equipment.Mrid+":RevWh_Day")
			statKeys = append(statKeys, "t_dt_statistics_key:"+equipment.Mrid+":RevWh_Week")
			statKeys = append(statKeys, "t_dt_statistics_key:"+equipment.Mrid+":RevWh_Month")
		}
	}

	// 批量查询统计数据
	statisticsMap, err := utils.HPipGetData2Map(context.Background(), t.redisCli.Client, statKeys)
	if err != nil {
		log.Errorf("查询统计数据失败: %+v", err)
		return
	}

	// 累加到周、月数据
	t.aggregateToWeek(equipmentList, ":SupWh_Day", ":SupWh_Week", statisticsMap)
	t.aggregateToWeek(equipmentList, ":SupWh_Day", ":SupWh_Month", statisticsMap)
	t.aggregateToWeek(equipmentList, ":RevWh_Day", ":RevWh_Week", statisticsMap)
	t.aggregateToWeek(equipmentList, ":RevWh_Day", ":RevWh_Month", statisticsMap)
}

// ClearWeeklyData 清空周数据
func (t *TransformerTask) ClearWeeklyData() {
	// 从数据库查询所有配变设备
	equipmentList := t.getList()

	// 清空各项周数据
	t.clearData(equipmentList, ":SupWh_Week")
	t.clearData(equipmentList, ":RevWh_Week")

	log.Info("配变周数据已清空")
}

// MonthlyTask 清空月数据
/**
 * 任务 5：每月 00:00 执行的定时任务（每月 1 号 00:00） 清空月数据
 */
func (t *TransformerTask) MonthlyTask() {
	// 从数据库查询所有配变设备
	equipmentList := t.getList()

	// 清空各项周数据
	t.clearData(equipmentList, ":SupWh_Month")
	t.clearData(equipmentList, ":RevWh_Month")

	log.Info("配变月数据已清空")
}

// saveOldData 保存旧的电能数据
func (t *TransformerTask) saveOldData(equipmentList []*tbaseequipment.TBaseEquipment, sourceKeySuffix, targetKeySuffix string,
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
		err := utils.HSetPipelined(context.Background(), t.redisCli.Client, updateMap)
		if err != nil {
			log.Errorf("配变保存昨天正向有功电能和反向有功电能异常: %+v", err)
		}
	}
}

// getList 获取配变设备列表
func (t *TransformerTask) getList() []*tbaseequipment.TBaseEquipment {
	var equipmentList []*tbaseequipment.TBaseEquipment
	err := t.dasConfigSrv.Store().GetGORMDB().WithContext(context.Background()).
		Model(&tbaseequipment.TBaseEquipment{}).
		Where("equipment_type = ?", equipment_type_enum.TRANSFORMER.GetEquipmentTypeLabel()). // 配变设备类型
		Select("mrid").
		Find(&equipmentList).Error

	if err != nil {
		log.Errorf("查询配变设备列表失败: %+v", err)
		return []*tbaseequipment.TBaseEquipment{}
	}

	return equipmentList
}

// calcToday 计算今日发电
func (t *TransformerTask) calcToday(equipmentList []*tbaseequipment.TBaseEquipment, sourceKeySuffix, oldKeySuffix string,
	ycMap, statisticsMap map[string]map[string]string) {

	updateMap := make(map[string]map[string]string)

	for _, equipment := range equipmentList {
		if equipment.Mrid != "" {
			sourceKey := "t_dt_yc:" + equipment.Mrid + sourceKeySuffix
			oldKey := "t_dt_statistics_key:" + equipment.Mrid + oldKeySuffix

			var sourceValue map[string]string
			if val, exists := ycMap[sourceKey]; exists {
				sourceValue = val
			}

			var oldValue map[string]string
			if val, exists := statisticsMap[oldKey]; exists {
				oldValue = val
			}

			// 如果源数据或旧数据不存在，则跳过
			if sourceValue == nil || oldValue == nil {
				continue
			}

			// 计算当日电量
			temp := make(map[string]string)
			temp["quality"] = "1"

			// 解析源数据值和旧数据值
			var sourceValueFloat *float64
			if sourceValue["value"] != "" {
				if parsedValue, err := strconv.ParseFloat(sourceValue["value"], 64); err == nil {
					sourceValueFloat = &parsedValue
				}
			}

			var oldValueFloat *float64
			if oldValue["value"] != "" {
				if parsedValue, err := strconv.ParseFloat(oldValue["value"], 64); err == nil {
					oldValueFloat = &parsedValue
				}
			}
			if sourceValueFloat != nil {
				if oldValueFloat == nil {
					temp["value"] = sourceValue["value"]
					updateMap[oldKey] = temp
				} else {
					if *sourceValueFloat < *oldValueFloat {
						log.Error("昨日累计正向或反向电量大于今日，重置数据")
						temp["value"] = sourceValue["value"]
						// 今日数据设置到昨日数据
						updateMap[oldKey] = temp
					} else {
						diffValue := *sourceValueFloat - *oldValueFloat
						temp["value"] = strconv.FormatFloat(diffValue, 'f', -1, 64)
					}
				}
				// 保存到日数据
				dayKey := "t_dt_statistics_key:" + equipment.Mrid + sourceKeySuffix + "_Day"
				updateMap[dayKey] = temp
			}
		}
	}

	// 更新redis
	if len(updateMap) > 0 {
		err := utils.HSetPipelined(context.Background(), t.redisCli.Client, updateMap)
		if err != nil {
			log.Errorf("配变计算当日正向有功电能和反向有功电能累加到周、月异常: %+v", err)
		}
	}
}

// aggregateToWeek 今日发电累加到周、月
func (t *TransformerTask) aggregateToWeek(equipmentList []*tbaseequipment.TBaseEquipment, dayKeySuffix, targetKeySuffix string,
	statisticsMap map[string]map[string]string) {

	updateMap := make(map[string]map[string]string)

	for _, equipment := range equipmentList {
		if equipment.Mrid != "" {
			dayKey := "t_dt_statistics_key:" + equipment.Mrid + dayKeySuffix
			targetKey := "t_dt_statistics_key:" + equipment.Mrid + targetKeySuffix

			var dayValue map[string]string
			if val, exists := statisticsMap[dayKey]; exists {
				dayValue = val
			}

			var targetValue map[string]string
			if val, exists := statisticsMap[targetKey]; exists {
				targetValue = val
			}

			// 如果当日数据不存在，则跳过
			if dayValue == nil {
				continue
			}

			// 计算当日电量
			temp := make(map[string]string)
			temp["quality"] = "1"
			temp["value"] = "0"

			var dayValueFloat *float64
			if dayValue["value"] != "" {
				if parsedValue, err := strconv.ParseFloat(dayValue["value"], 64); err == nil {
					dayValueFloat = &parsedValue
				}
			}

			var targetValueFloat *float64
			if targetValue != nil && targetValue["value"] != "" {
				if parsedValue, err := strconv.ParseFloat(targetValue["value"], 64); err == nil {
					targetValueFloat = &parsedValue
				}
			}

			if targetValueFloat == nil {
				// 如果目标数据不存在，使用当日数据值
				if dayValueFloat != nil {
					temp["value"] = dayValue["value"]
				}
			} else {
				// 如果目标数据存在，累加当日数据值
				if dayValueFloat != nil {
					sumValue := *dayValueFloat + *targetValueFloat
					temp["value"] = strconv.FormatFloat(sumValue, 'f', -1, 64)
				}
			}

			updateMap[targetKey] = temp
		}
	}

	// 更新redis
	if len(updateMap) > 0 {
		err := utils.HSetPipelined(context.Background(), t.redisCli.Client, updateMap)
		if err != nil {
			log.Errorf("配变计算当日正向有功电能和反向有功电能累加到周、月异常: %+v", err)
		}
	}
}

// clearData 清空统计数据
func (t *TransformerTask) clearData(equipmentList []*tbaseequipment.TBaseEquipment, dataType string) {
	keys := make([]string, 0)

	for _, equipment := range equipmentList {
		if equipment.Mrid != "" {
			keys = append(keys, "t_dt_statistics_key:"+equipment.Mrid+dataType)
		}
	}

	if len(keys) == 0 {
		return
	}

	// 批量查询数据
	dataMap, err := utils.HPipGetData2Map(context.Background(), t.redisCli.Client, keys)
	if err != nil {
		log.Errorf("查询统计数据失败: %+v", err)
		return
	}

	resetMap := make(map[string]map[string]string)
	// 重置数据
	for key, _ := range dataMap {
		temp := make(map[string]string)
		temp["value"] = "0"
		temp["quality"] = "1"
		resetMap[key] = temp
	}

	// 更新redis
	if len(resetMap) > 0 {
		err = utils.HSetPipelined(context.Background(), t.redisCli.Client, resetMap)
		if err != nil {
			log.Errorf("清空周发电、充电次数统计时出现异常: %+v", err)
			return
		}
	}
}
