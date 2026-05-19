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
	"strings"
	"time"
)

type StorageTask struct {
	dasConfigSrv srv_interface.Service
	redisCli     *redis.Redis
}

func NewStorageTask(srv srv_interface.Service) *StorageTask {
	redisCli, _ := datasource.GetRedisManager().GetClient("DB0")
	return &StorageTask{
		dasConfigSrv: srv,
		redisCli:     redisCli,
	}
}

// ExecuteDailyTask 执行日充电放电次数统计任务
func (s *StorageTask) ExecuteDailyTask() {
	// 获取设备
	equipmentList := s.getStorageEquipmentList()
	// 查询历史曲线 TotW_SE 输出功率
	for _, equipment := range equipmentList {
		if equipment.Mrid == "" {
			continue
		}

		singleValueList := []string{equipment.Mrid + ":TotW_SE"}

		// 获取今天的日期范围
		now := time.Now()
		startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).UnixMilli()
		endOfDay := time.Date(now.Year(), now.Month(), now.Day()+1, 0, 0, 0, 0, now.Location()).UnixMilli()

		// 查询历史数据 - 注意：这里需要替换为实际的历史数据服务
		voList, err := s.dasConfigSrv.DataQueryService().HistoryService().GetHistoryRecordVoList(context.Background(), singleValueList, utils.DateFormatTimestamp(startOfDay), utils.DateFormatTimestamp(endOfDay))
		if err != nil {
			return
		}
		if len(voList) == 0 {
			continue
		}

		doubleList := make([]float64, 0)
		for _, vo := range voList {
			recordList := vo.Data
			for _, record := range recordList {
				doubleList = append(doubleList, record.Value)
			}
		}

		// 计算次数
		result := s.countContinuousSigns(doubleList)

		// 存入redis
		keyChad := "t_dt_statistics_key:" + equipment.Mrid + ":Chad_Count_Day"
		chadMap := map[string]string{
			"value":   strconv.Itoa(result.NegativeCount),
			"quality": "1",
		}
		if ok := utils.HMSet(context.Background(), s.redisCli.Client, keyChad, chadMap); !ok {
			log.Errorf("存储充电次数失败，设备ID：%s，充电次数：%d", equipment.Mrid, result.NegativeCount)
		} else {
			log.Infof("充电次数统计成功！设备ID：%s，充电次数：%d", equipment.Mrid, result.NegativeCount)
		}

		keyDisChad := "t_dt_statistics_key:" + equipment.Mrid + ":DisChad_Count_Day"
		disChadMap := map[string]string{
			"value":   strconv.Itoa(result.PositiveCount),
			"quality": "1",
		}

		if ok := utils.HMSet(context.Background(), s.redisCli.Client, keyDisChad, disChadMap); !ok {
			log.Errorf("存储放电次数失败，设备ID：%s，放电次数：%d", equipment.Mrid, result.PositiveCount)
		} else {
			log.Infof("放电次数统计成功！设备ID：%s，放电次数：%d", equipment.Mrid, result.PositiveCount)
		}
	}
}

// AggregateDailyDataToWeekly 将当日数据累加到周数据
func (s *StorageTask) AggregateDailyDataToWeekly() {
	// 从数据库查询所有储能设备
	equipmentList := s.getStorageEquipmentList()

	// 从redis查询当日数据 充放电量 Chad_Wh_Day DisChad_Wh_Day
	ycKeys := make([]string, 0)
	weekKeys := make([]string, 0)
	for _, equipment := range equipmentList {
		if equipment.Mrid != "" {
			// 1.1
			ycKeys = append(ycKeys, "t_dt_yc:"+equipment.Mrid+":Chad_Wh_Day")
			ycKeys = append(ycKeys, "t_dt_yc:"+equipment.Mrid+":DisChad_Wh_Day")
			weekKeys = append(weekKeys, "t_dt_statistics_key:"+equipment.Mrid+":Chad_Wh_Week")
			weekKeys = append(weekKeys, "t_dt_statistics_key:"+equipment.Mrid+":DisChad_Wh_Week")
			weekKeys = append(weekKeys, "t_dt_statistics_key:"+equipment.Mrid+":Chad_Wh_Month")
			weekKeys = append(weekKeys, "t_dt_statistics_key:"+equipment.Mrid+":DisChad_Wh_Month")
			weekKeys = append(weekKeys, "t_dt_statistics_key:"+equipment.Mrid+":Chad_Count_Day")
			weekKeys = append(weekKeys, "t_dt_statistics_key:"+equipment.Mrid+":DisChad_Count_Day")
			// 1.2
			weekKeys = append(weekKeys, "t_dt_statistics_key:"+equipment.Mrid+":Chad_Count_Week")
			weekKeys = append(weekKeys, "t_dt_statistics_key:"+equipment.Mrid+":DisChad_Count_Week")
			// 1.3
			weekKeys = append(weekKeys, "t_dt_statistics_key:"+equipment.Mrid+":Chad_Count_Month")
			weekKeys = append(weekKeys, "t_dt_statistics_key:"+equipment.Mrid+":DisChad_Count_Month")
			// 1.4
			weekKeys = append(weekKeys, "t_dt_statistics_key:"+equipment.Mrid+":Chad_Count_Tot")
			weekKeys = append(weekKeys, "t_dt_statistics_key:"+equipment.Mrid+":DisChad_Count_Tot")
		}
	}

	// 批量查询当日数据
	ycMap, err := utils.HPipGetData2Map(context.Background(), s.redisCli.Client, ycKeys)
	if err != nil {
		log.Errorf("查询当日数据失败: %+v", err)
		return
	}

	statisticsMap, err := utils.HPipGetData2Map(context.Background(), s.redisCli.Client, weekKeys)
	if err != nil {
		log.Errorf("查询统计数据失败: %+v", err)
		return
	}

	// 周、月、总 充放电电量统计
	s.weekWhStatistics(equipmentList, ":Chad_Wh_Day", ":Chad_Wh_Week", ycMap, statisticsMap)
	s.weekWhStatistics(equipmentList, ":DisChad_Wh_Day", ":DisChad_Wh_Week", ycMap, statisticsMap)
	s.weekWhStatistics(equipmentList, ":Chad_Wh_Day", ":Chad_Wh_Month", ycMap, statisticsMap)
	s.weekWhStatistics(equipmentList, ":DisChad_Wh_Day", ":DisChad_Wh_Month", ycMap, statisticsMap)

	// 周、月、总 充放电次数统计
	s.countStatistics(equipmentList, ":Chad_Count_Day", ":Chad_Count_Tot", statisticsMap)
	s.countStatistics(equipmentList, ":DisChad_Count_Day", ":DisChad_Count_Tot", statisticsMap)
	s.countStatistics(equipmentList, ":Chad_Count_Day", ":Chad_Count_Month", statisticsMap)
	s.countStatistics(equipmentList, ":DisChad_Count_Day", ":DisChad_Count_Month", statisticsMap)
	s.countStatistics(equipmentList, ":Chad_Count_Day", ":Chad_Count_Week", statisticsMap)
	s.countStatistics(equipmentList, ":DisChad_Count_Day", ":DisChad_Count_Week", statisticsMap)

	log.Info("当日数据已累加到周数据")
}

// ClearWeeklyData 清空周数据
func (s *StorageTask) ClearWeeklyData() {
	// 从数据库查询所有储能设备
	equipmentList := s.getStorageEquipmentList()

	// 清空各项周数据
	s.clearData(equipmentList, ":Chad_Wh_Week")
	s.clearData(equipmentList, ":DisChad_Wh_Week")
	s.clearData(equipmentList, ":Chad_Count_Week")
	s.clearData(equipmentList, ":DisChad_Count_Week")

	log.Info("周数据已清空")
}
func (s *StorageTask) MonthlyTask() {
	// 从数据库查询所有储能设备
	equipmentList := s.getStorageEquipmentList()

	// 清空各项周数据
	s.clearData(equipmentList, ":Chad_Wh_Month")
	s.clearData(equipmentList, ":DisChad_Wh_Month")
	s.clearData(equipmentList, ":Chad_Count_Month")
	s.clearData(equipmentList, ":DisChad_Count_Month")

	log.Info("月数据已清空")
}

// getList 获取储能设备列表
func (s *StorageTask) getStorageEquipmentList() []*tbaseequipment.TBaseEquipment {
	var equipmentList []*tbaseequipment.TBaseEquipment
	err := s.dasConfigSrv.Store().GetGORMDB().WithContext(context.Background()).
		Model(&tbaseequipment.TBaseEquipment{}).
		Where("equipment_type = ?", equipment_type_enum.STORAGE.GetEquipmentTypeLabel()). // 储能设备类型
		Select("mrid").
		Find(&equipmentList).Error

	if err != nil {
		log.Errorf("查询储能设备列表失败: %+v", err)
		return []*tbaseequipment.TBaseEquipment{}
	}

	return equipmentList
}

type signCount struct {
	PositiveCount int // 正数连续次数
	NegativeCount int // 负数连续次数
}

// countContinuousSigns 计算连续符号次数
func (s *StorageTask) countContinuousSigns(values []float64) *signCount {
	positiveCount := 0
	negativeCount := 0

	if len(values) == 0 {
		return &signCount{
			PositiveCount: positiveCount,
			NegativeCount: negativeCount,
		}
	}

	// 统计正数和负数的数量
	for _, value := range values {
		if value > 0 {
			positiveCount++
		} else if value < 0 {
			negativeCount++
		}
	}

	return &signCount{
		PositiveCount: positiveCount,
		NegativeCount: negativeCount,
	}
}

// weekWhStatistics 周电量统计
func (s *StorageTask) weekWhStatistics(equipmentList []*tbaseequipment.TBaseEquipment, dayKeySuffix, targetKeySuffix string,
	ycMap, statisticsMap map[string]map[string]string) {

	updateMap := make(map[string]map[string]string)
	timeNow := time.Now().UnixMilli()

	for _, equipment := range equipmentList {
		if equipment.Mrid != "" {
			dayKey := "t_dt_yc:" + equipment.Mrid + dayKeySuffix
			targetKey := "t_dt_statistics_key:" + equipment.Mrid + targetKeySuffix

			var dayValue map[string]string
			if val, exists := ycMap[dayKey]; exists {
				dayValue = val
			}

			var targetValue map[string]string
			if val, exists := statisticsMap[targetKey]; exists {
				targetValue = val
			}

			temp := make(map[string]string)
			temp["quality"] = "1"
			temp["time"] = strconv.FormatInt(timeNow, 10)

			// 获取当日值和当前统计值
			var dayValueFloat *float64
			if dayValue != nil && dayValue["value"] != "" {
				if parsedValue, err := strconv.ParseFloat(dayValue["value"], 64); err == nil {
					dayValueFloat = &parsedValue
				}
			}

			var currentStatValue *float64
			if targetValue != nil && targetValue["value"] != "" {
				if parsedValue, err := strconv.ParseFloat(targetValue["value"], 64); err == nil {
					currentStatValue = &parsedValue
				}
			}

			if currentStatValue == nil {
				// 说明没有这个数据，需要新增
				// 即使当日值为null，也要初始化为0
				if dayValueFloat != nil {
					temp["value"] = strconv.FormatFloat(*dayValueFloat, 'f', -1, 64)
				} else {
					temp["value"] = "0"
				}
				updateMap[targetKey] = temp
			} else {
				// 说明存在这个数据，需要更新
				// 即使当日值为null或0，也要保留当前统计值
				newValue := *currentStatValue
				if dayValueFloat != nil && *dayValueFloat != 0 {
					newValue += *dayValueFloat
					temp["value"] = strconv.FormatFloat(newValue, 'f', -1, 64)
					updateMap[targetKey] = temp
				}
			}
		}
	}

	// 更新redis
	if len(updateMap) > 0 {
		err := utils.HSetPipelined(context.Background(), s.redisCli.Client, updateMap)
		if err != nil {
			log.Errorf("更新redis数据失败: %+v", err)
		}
	}
}

// countStatistics 次数统计
func (s *StorageTask) countStatistics(equipmentList []*tbaseequipment.TBaseEquipment, dayKeySuffix, targetKeySuffix string,
	statisticsMap map[string]map[string]string) {

	updateMap := make(map[string]map[string]string)
	timeNow := time.Now().UnixMilli()

	for _, equipment := range equipmentList {
		if equipment.Mrid != "" {
			dayKey := "t_dt_statistics_key:" + equipment.Mrid + dayKeySuffix
			targetKey := "t_dt_statistics_key:" + equipment.Mrid + targetKeySuffix

			log.Infof("当日数据dayKey：%s，targetKey：%s", dayKey, targetKey)

			var dayValue map[string]string
			if val, exists := statisticsMap[dayKey]; exists {
				dayValue = val
			}

			var targetValue map[string]string
			if val, exists := statisticsMap[targetKey]; exists {
				targetValue = val
			}

			log.Infof("当日数据dayValue：%v，targetValue：%v", dayValue, targetValue)

			temp := make(map[string]string)
			temp["quality"] = "1"
			temp["time"] = strconv.FormatInt(timeNow, 10)

			// 获取当日值和当前统计值
			var dayValueFloat *float64
			if dayValue != nil && dayValue["value"] != "" {
				if parsedValue, err := strconv.ParseFloat(dayValue["value"], 64); err == nil {
					dayValueFloat = &parsedValue
				}
			}

			var currentStatValue *float64
			if targetValue != nil && targetValue["value"] != "" {
				if parsedValue, err := strconv.ParseFloat(targetValue["value"], 64); err == nil {
					currentStatValue = &parsedValue
				}
			}

			if currentStatValue == nil {
				// 说明没有这个数据，需要新增
				// 即使当日值为null，也要初始化为0
				if dayValueFloat != nil {
					temp["value"] = strconv.FormatFloat(*dayValueFloat, 'f', -1, 64)
				} else {
					temp["value"] = "0"
				}
				updateMap[targetKey] = temp
			} else {
				// 说明存在这个数据，需要更新
				// 即使当日值为null或0，也要保留当前统计值
				newValue := *currentStatValue
				if dayValueFloat != nil && *dayValueFloat != 0 {
					newValue += *dayValueFloat
					// 如果是周统计，需要确保不超过月统计
					if strings.HasSuffix(targetKeySuffix, "_Week") {
						monthKey := "t_dt_statistics_key:" + equipment.Mrid + strings.Replace(targetKeySuffix, "_Week", "_Month", 1)
						var monthValue map[string]string
						if val, exists := statisticsMap[monthKey]; exists {
							monthValue = val
						}

						if monthValue != nil && monthValue["value"] != "" {
							if monthValueFloat, err := strconv.ParseFloat(monthValue["value"], 64); err == nil {
								if newValue > monthValueFloat {
									newValue = monthValueFloat
								}
							}
						}
					}
					temp["value"] = strconv.FormatFloat(newValue, 'f', -1, 64)
					updateMap[targetKey] = temp
				}
			}
		}
	}

	// 更新redis
	if len(updateMap) > 0 {
		log.Infof("周数据已累加到周、月、总数据%v", updateMap)
		err := utils.HSetPipelined(context.Background(), s.redisCli.Client, updateMap)
		if err != nil {
			log.Errorf("更新redis数据失败: %+v", err)
		} else {
			log.Infof("更新redis成功")
		}
	}
}

// clearData 清空统计数据
func (s *StorageTask) clearData(equipmentList []*tbaseequipment.TBaseEquipment, dataType string) {
	keys := make([]string, 0)
	timeNow := time.Now().UnixMilli()

	for _, equipment := range equipmentList {
		if equipment.Mrid != "" {
			keys = append(keys, "t_dt_statistics_key:"+equipment.Mrid+dataType)
		}
	}

	if len(keys) == 0 {
		return
	}

	// 批量查询数据
	dataMap, err := utils.HPipGetData2Map(context.Background(), s.redisCli.Client, keys)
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
		temp["time"] = strconv.FormatInt(timeNow, 10)
		resetMap[key] = temp
	}

	// 更新redis
	if len(resetMap) > 0 {
		err = utils.HSetPipelined(context.Background(), s.redisCli.Client, resetMap)
		if err != nil {
			log.Errorf("更新redis数据失败: %+v", err)
			return
		}
	}
}
