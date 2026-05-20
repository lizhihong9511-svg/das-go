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

type WindTask struct {
	dasConfigSrv srv_interface.Service
	redisCli     *redis.Redis
}

func NewWindTask(srv srv_interface.Service) *WindTask {
	redisCli, _ := datasource.GetRedisManager().GetClient("DB0")
	return &WindTask{
		dasConfigSrv: srv,
		redisCli:     redisCli,
	}
}

// SaveDailyData 保存当日累计电量
func (w *WindTask) SaveDailyData() {
	equipmentList := w.getList()

	// 从redis查询 累计电量 Wh_Fan Wh_Fan_Old
	ycKeys := make([]string, 0)
	for _, equipment := range equipmentList {
		if equipment.Mrid != "" {
			ycKeys = append(ycKeys, "t_dt_yc:"+equipment.Mrid+":Wh_Fan")
		}
	}

	// 批量查询当日数据
	ycMap, err := utils.HPipGetData2Map(context.Background(), w.redisCli.Client, ycKeys)
	if err != nil {
		log.Errorf("查询当日数据失败: %+v", err)
		return
	}

	// 保存昨天累计电量
	w.saveOldData(equipmentList, ":Wh_Fan", ":Wh_Fan_Old", ycMap)
}

// CalcDailyData 计算日数据
func (w *WindTask) CalcDailyData() {
	// 当前累计减去昨日累计
	equipmentList := w.getList()

	ycKeys := make([]string, 0)
	statKeys := make([]string, 0)

	for _, equipment := range equipmentList {
		if equipment.Mrid != "" {
			ycKeys = append(ycKeys, "t_dt_yc:"+equipment.Mrid+":Wh_Fan")
			statKeys = append(statKeys, "t_dt_statistics_key:"+equipment.Mrid+":Wh_Fan_Old")
		}
	}

	// 批量查询当前累计数据
	ycMap, err := utils.HPipGetData2Map(context.Background(), w.redisCli.Client, ycKeys)
	if err != nil {
		log.Errorf("查询当前累计数据失败: %+v", err)
		return
	}

	// 批量查询昨日累计数据
	statisticsMap, err := utils.HPipGetData2Map(context.Background(), w.redisCli.Client, statKeys)
	if err != nil {
		log.Errorf("查询昨日累计数据失败: %+v", err)
		return
	}

	// 计算日数据
	w.calcToday(equipmentList, ":Wh_Fan", ":Wh_Fan_Old", ycMap, statisticsMap)
}

// AggregateDailyDataToWeekly 将当日电量累加到周、月
func (w *WindTask) AggregateDailyDataToWeekly() {
	// 将当日电量累加到周、月
	equipmentList := w.getList()

	statKeys := make([]string, 0)
	for _, equipment := range equipmentList {
		if equipment.Mrid != "" {
			statKeys = append(statKeys, "t_dt_statistics_key:"+equipment.Mrid+":Wh_Fan_Day")
			statKeys = append(statKeys, "t_dt_statistics_key:"+equipment.Mrid+":Wh_Fan_Week")
			statKeys = append(statKeys, "t_dt_statistics_key:"+equipment.Mrid+":Wh_Fan_Month")
		}
	}

	// 批量查询统计数据
	statisticsMap, err := utils.HPipGetData2Map(context.Background(), w.redisCli.Client, statKeys)
	if err != nil {
		log.Errorf("查询统计数据失败: %+v", err)
		return
	}

	// 累加到周、月数据
	w.aggregateToWeek(equipmentList, ":Wh_Fan_Day", ":Wh_Fan_Week", statisticsMap)
	w.aggregateToWeek(equipmentList, ":Wh_Fan_Day", ":Wh_Fan_Month", statisticsMap)
}

// ClearWeeklyData 清空周数据
func (w *WindTask) ClearWeeklyData() {
	// 从数据库查询所有风机设备
	equipmentList := w.getList()

	// 清空周数据
	w.clearData(equipmentList, ":Wh_Fan_Week")

	log.Info("风机周数据已清空")
}

// MonthlyTask 每月清空月数据任务
func (w *WindTask) MonthlyTask() {
	// 从数据库查询所有风机设备
	equipmentList := w.getList()

	// 清空月数据
	w.clearData(equipmentList, ":Wh_Fan_Month")

	log.Info("风机月数据已清空")
}

// clearData 清空统计数据
func (w *WindTask) clearData(equipmentList []*tbaseequipment.TBaseEquipment, dataType string) {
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
	dataMap, err := utils.HPipGetData2Map(context.Background(), w.redisCli.Client, keys)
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
		err = utils.HSetPipelined(context.Background(), w.redisCli.Client, resetMap)
		if err != nil {
			log.Errorf("风机重置数据时出现异常: %+v", err)
			return
		}
	}
}

// aggregateToWeek 今日发电累加到周、月
func (w *WindTask) aggregateToWeek(equipmentList []*tbaseequipment.TBaseEquipment, dayKeySuffix, targetKeySuffix string,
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
		err := utils.HSetPipelined(context.Background(), w.redisCli.Client, updateMap)
		if err != nil {
			log.Errorf("风机计算当日电量累加到周、月异常: %+v", err)
		}
	}
}

// calcToday 计算今日发电
func (w *WindTask) calcToday(equipmentList []*tbaseequipment.TBaseEquipment, sourceKeySuffix, oldKeySuffix string,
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

			if sourceValueFloat != nil && oldValueFloat != nil {
				diffValue := *sourceValueFloat - *oldValueFloat
				temp["value"] = strconv.FormatFloat(diffValue, 'f', -1, 64)

				// 保存到日数据
				dayKey := "t_dt_statistics_key:" + equipment.Mrid + ":Wh_Fan_Day"
				updateMap[dayKey] = temp
			}
		}
	}

	// 更新redis
	if len(updateMap) > 0 {
		err := utils.HSetPipelined(context.Background(), w.redisCli.Client, updateMap)
		if err != nil {
			log.Errorf("风机计算当日电量异常: %+v", err)
		}
	}
}

// getList 获取风机设备列表
func (w *WindTask) getList() []*tbaseequipment.TBaseEquipment {
	var equipmentList []*tbaseequipment.TBaseEquipment
	err := w.dasConfigSrv.Store().GetGORMDB().WithContext(context.Background()).
		Model(&tbaseequipment.TBaseEquipment{}).
		Where("equipment_type = ?", equipment_type_enum.WIND.GetEquipmentTypeLabel()). // 风机设备类型
		Select("mrid").
		Find(&equipmentList).Error

	if err != nil {
		log.Errorf("查询风机设备列表失败: %+v", err)
		return []*tbaseequipment.TBaseEquipment{}
	}

	return equipmentList
}

// saveOldData 保存旧的电能数据
func (w *WindTask) saveOldData(equipmentList []*tbaseequipment.TBaseEquipment, sourceKeySuffix, targetKeySuffix string,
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
		err := utils.HSetPipelined(context.Background(), w.redisCli.Client, updateMap)
		if err != nil {
			log.Errorf("更新redis数据失败: %+v", err)
		}
	}
}
