package dataquery_task

import (
	"context"
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store/constant_cache"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"strconv"
	"time"
)

type ConventionLoadTask struct {
	dasConfigSrv srv_interface.Service
	redisCli     *redis.Redis
}

func NewConventionLoadTask(srv srv_interface.Service) *ConventionLoadTask {
	redisCli, _ := datasource.GetRedisManager().GetClient("DB0")
	return &ConventionLoadTask{
		dasConfigSrv: srv,
		redisCli:     redisCli,
	}
}

// ExecuteDailyTask 计算今日绿电占用比并且存入redis
func (c *ConventionLoadTask) ExecuteDailyTask() {
	log.Info("开始定时任务，计算今日绿电占用比！")
	start := time.Now().UnixMilli()

	// 获取子区域列表
	subregionMridList, err := c.getSubregionMridList()
	if err != nil {
		log.Errorf("获取子区域列表失败: %+v", err)
		return
	}

	if len(subregionMridList) == 0 {
		log.Info("未查询到子区域")
		return
	}

	for _, subregionMrid := range subregionMridList {
		equipmentList, err := c.getEquipmentListBySubregion(subregionMrid)
		if err != nil {
			log.Errorf("查询子区域设备列表失败，子区域MRID: %s, 错误: %+v", subregionMrid, err)
			continue
		}

		if len(equipmentList) == 0 {
			log.Infof("子区域：%s未查询到设备", subregionMrid)
			continue
		}

		// 按设备类型分组
		equipmentMap := make(map[int][]*tbaseequipment.TBaseEquipment)
		for _, equipment := range equipmentList {
			if equipment.EquipmentType != nil {
				equipmentType := *equipment.EquipmentType
				equipmentMap[int(equipmentType)] = append(equipmentMap[int(equipmentType)], equipment)
			}
		}

		equipmentKeys := make([]string, 0)
		solarPac := 0.0
		storagePac := 0.0
		transformerPac := 0.0
		aliasNameConstant := constant_cache.GetAliasNameConstant()
		// 拼接所需的采集点信息
		for equipmentType, equipments := range equipmentMap {
			switch equipmentType {
			case int(aliasNameConstant.SolarType):
				for _, equipment := range equipments {
					if equipment.Mrid != "" {
						equipmentKeys = append(equipmentKeys, "t_dt_yc:"+equipment.Mrid+":DWh")
					}
				}
			case int(aliasNameConstant.StorageType):
				for _, equipment := range equipments {
					if equipment.Mrid != "" {
						equipmentKeys = append(equipmentKeys, "t_dt_yc:"+equipment.Mrid+":DisChad_Wh_Day")
					}
				}
			case int(aliasNameConstant.PowerTransformerType):
				for _, equipment := range equipments {
					if equipment.Mrid != "" {
						equipmentKeys = append(equipmentKeys, "t_dt_statistics_key:"+equipment.Mrid+":RevWh_Day") // 日下网量
					}
				}
			case int(aliasNameConstant.WindType):
				// todo 风机暂时不处理
			case int(aliasNameConstant.BiogasPowerType):
				// todo 生态发电暂时不处理
			}
		}

		// 查询实时数据
		equipmentValueMap, err := utils.HPipGetData2Map(context.Background(), c.redisCli.Client, equipmentKeys)
		if err != nil {
			log.Errorf("查询实时数据失败: %+v", err)
			continue
		}

		// 计算各类型电量
		for equipmentType, equipments := range equipmentMap {
			switch equipmentType {
			case int(aliasNameConstant.SolarType):
				for _, equipment := range equipments { // 光伏发电
					if equipment.Mrid != "" {
						key := "t_dt_yc:" + equipment.Mrid + ":DWh"
						if value, exists := utils.ParseYcFloatValue(equipmentValueMap, key); exists {
							solarPac += value
						}

					}
				}
			case int(aliasNameConstant.StorageType):
				for _, equipment := range equipments { // 储能放电
					if equipment.Mrid != "" {
						key := "t_dt_yc:" + equipment.Mrid + ":DisChad_Wh_Day"
						if value, exists := utils.ParseYcFloatValue(equipmentValueMap, key); exists {
							storagePac += value
						}
					}
				}
			case int(aliasNameConstant.PowerTransformerType):
				for _, equipment := range equipments { // 台区下网
					if equipment.Mrid != "" {
						key := "t_dt_statistics_key:" + equipment.Mrid + ":RevWh_Day"
						if value, exists := utils.ParseYcFloatValue(equipmentValueMap, key); exists {
							transformerPac += value

						}
					}
				}
			}
		}

		key := "t_history_week:" + subregionMrid + ":GreenPower"
		date := getDateStr()
		value := solarPac + storagePac + transformerPac
		// 占比
		proportion := 0.0
		if value != 0 {
			proportion = solarPac / value * 100
		}

		exists, err := c.redisCli.Client.Exists(context.Background(), key).Result()
		if err != nil {
			log.Errorf("检查Redis键是否存在失败: %+v", err)
			continue
		}

		if exists > 0 {
			// 获取已有数据
			mapData, err := utils.HGetAllData(context.Background(), c.redisCli.Client, key)
			if err != nil {
				log.Errorf("获取Redis哈希数据失败: %+v", err)
				continue
			}

			fmt.Printf("原始数据: %v\n", mapData)
			mapData = c.filterLast7Days(mapData)
			fmt.Printf("过滤后的数据: %v\n", mapData)

			mapData[date] = strconv.FormatFloat(proportion, 'f', -1, 64)

			// 删除原键并重新设置
			err = c.redisCli.Client.Del(context.Background(), key).Err()
			if err != nil {
				log.Errorf("删除Redis键失败: %+v", err)
				continue
			}

			ok := utils.HMSet(context.Background(), c.redisCli.Client, key, mapData)
			if !ok {
				log.Errorf("设置Redis哈希数据失败: %+v", err)
				continue
			}
		} else {
			mapData := make(map[string]string)
			mapData[date] = strconv.FormatFloat(proportion, 'f', -1, 64)
			ok := utils.HMSet(context.Background(), c.redisCli.Client, key, mapData)
			if !ok {
				log.Errorf("设置Redis哈希数据失败: %+v", err)
				continue
			}
		}
	}

	duration := (time.Now().UnixMilli() - start) / 1000
	log.Infof("开始定时任务，计算今日绿电占用比！共用时：%ds", duration)
}

// filterLast7Days 过滤最近7天的数据
func (c *ConventionLoadTask) filterLast7Days(originalMap map[string]string) map[string]string {
	// 获取7天前的日期（不含当天）
	sevenDaysAgo := time.Now().AddDate(0, 0, -7).Truncate(24 * time.Hour)

	filteredMap := make(map[string]string)
	for key, value := range originalMap {
		// 尝试解析日期
		if date, err := time.Parse("2006-01-02", key); err == nil {
			// 检查是否在7天内
			if !date.Before(sevenDaysAgo) {
				filteredMap[key] = value
			}
		}
	}

	return filteredMap
}

// getDateStr 获取今天的日期字符串
func getDateStr() string {
	return time.Now().Format("2006-01-02")
}

// isValidData 检查数据是否有效
func isValidData(dataMap map[string]map[string]string, key string) bool {
	if valueMap, exists := dataMap[key]; exists {
		if quality, exists := valueMap["quality"]; exists && quality == "1" {
			if value, exists := valueMap["value"]; exists && value != "" {
				return true
			}
		}
	}
	return false
}

// getSubregionMridList 获取子区域列表
func (c *ConventionLoadTask) getSubregionMridList() ([]string, error) {
	var result []string
	err := c.dasConfigSrv.Store().GetGORMDB().WithContext(context.Background()).
		Table("t_base_subregion").
		Where("parent_mrid IS NULL OR parent_mrid = ?", " ").
		Pluck("mrid", &result).Error
	if err != nil {
		return nil, err
	}
	return result, nil
}

// getEquipmentListBySubregion 根据子区域获取设备列表
func (c *ConventionLoadTask) getEquipmentListBySubregion(subregionMrid string) ([]*tbaseequipment.TBaseEquipment, error) {
	var equipmentList []*tbaseequipment.TBaseEquipment
	err := c.dasConfigSrv.Store().GetGORMDB().WithContext(context.Background()).
		Where("subregion_mrid = ?", subregionMrid).
		Find(&equipmentList).Error
	if err != nil {
		return nil, err
	}
	return equipmentList, nil
}
