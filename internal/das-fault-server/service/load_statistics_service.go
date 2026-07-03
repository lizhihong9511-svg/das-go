package service

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-fault-server/api"
	"git.utapp.cn/das-go/internal/das-fault-server/constant"
	"git.utapp.cn/das-go/internal/das-fault-server/store"
	"git.utapp.cn/das-go/internal/das-fault-server/utils"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

/**
 * @author wangshuo1
 * @time 2026/6/10 16:17
 * @desc
 * @version 1.0
 */

/**
 * 获取Redis中保存的区段负荷数据（指定区段列表）
 * 以当前时间为结束时间，调整获取最新的已完成写入的数据时间点
 * 在已完成的数据中，取负荷最大的
 *
 * @param currentTime  当前时间（作为结束时间）
 * @param sectionMrids 区段MRID列表，为空时返回空列表
 * @return 区段负荷数据列表
 */

// LoadStatisticsService 故障自愈记录服务接口
type LoadStatisticsService interface {
	GetLatestSectionDataFromRedis(ctx context.Context, currentTime time.Time, sectionMrids []string) ([]*api.LoadStatisticsVO, error)
	GetLatestLoadStatisticsByEquipmentMrids(equipmentMrids []string, currentTime string) ([]*api.LoadStatisticsVO, error)
}

type loadStatisticsService struct {
	loadStatisticsStatusRepository store.LoadStatisticsStatusRepository
	loadStatisticsRepository       store.LoadStatisticsRepository
	redisClientDB1                 *redis.Client
}

func newLoadStatisticsService(
	loadStatisticsStatusRepository store.LoadStatisticsStatusRepository,
	loadStatisticsRepository store.LoadStatisticsRepository,
) *loadStatisticsService {
	redisDB1, err := utils.RedisDB("DB1")
	if err != nil {
		log.Error("init redis db1 failed", zap.Error(err))
	}
	return &loadStatisticsService{
		loadStatisticsStatusRepository: loadStatisticsStatusRepository,
		loadStatisticsRepository:       loadStatisticsRepository,
		redisClientDB1:                 redisDB1,
	}
}

// GetLatestSectionDataFromRedis 获取Redis中保存的区段负荷数据（指定区段列表）
// 以当前时间为结束时间，调整获取最新的已完成写入的数据时间点
// 在已完成的数据中，取负荷最大的
func (s *loadStatisticsService) GetLatestSectionDataFromRedis(ctx context.Context, currentTime time.Time, sectionMrids []string) ([]*api.LoadStatisticsVO, error) {

	// 1. 参数校验
	if currentTime.IsZero() {
		return nil, fmt.Errorf("当前时间不能为空")
	}
	if len(sectionMrids) == 0 {
		log.Info("区段MRID列表为空，直接返回空结果")
		return []*api.LoadStatisticsVO{}, nil
	}

	var resultList []*api.LoadStatisticsVO

	// 时间格式化模板
	const timeFormat = "2006-01-02 15:04:05"

	// 格式化结束时间
	endTimeStr := currentTime.Format(timeFormat)

	// 调整结束时间，获取最新的已完成写入的数据时间点
	adjustedEndTimeStr := s.adjustEndTimeToCompleted(endTimeStr)
	// 解析调整后的时间
	adjustedEndTime, err := time.ParseInLocation(timeFormat, adjustedEndTimeStr, time.Local)
	if err != nil {
		log.Errorf("解析调整后时间失败: %v", err)
		return nil, errors.WithCode(code.ErrBusinessCode, "从Redis获取区段负荷数据失败")
	}

	log.Infof("从指定区段列表获取负荷数据，共%d个区段", len(sectionMrids))

	// 遍历区段
	for _, sectionMrid := range sectionMrids {
		sectionMrid := sectionMrid

		// 捕获单个区段异常，不影响整体
		err := func() error {
			defer func() {
				if err := recover(); err != nil {
					log.Warnf("处理区段[%s]时发生异常: %v", sectionMrid, err)
				}
			}()

			// 空值跳过
			if strings.TrimSpace(sectionMrid) == "" {
				return nil
			}

			// 拼接 Redis Key
			redisKey := constant.LOAD_SECTION_REDIS_KEY_PREFIX + sectionMrid
			dataList := s.getSectionDataFromRedis(ctx, redisKey)
			if err != nil || len(dataList) == 0 {
				log.Debugf("区段[%s]在Redis中无数据", sectionMrid)
				return nil
			}
			// 筛选：时间 <= 调整后结束时间
			var completedDataList []map[string]interface{}
			for _, data := range dataList {
				if data == nil {
					continue
				}
				dataTime := s.parseDataTime(data["time"])
				if dataTime.IsZero() {
					continue
				}
				if !dataTime.After(adjustedEndTime) {
					completedDataList = append(completedDataList, data)
				}
			}

			if len(completedDataList) == 0 {
				log.Debugf("区段[%s]无已完成的数据", sectionMrid)
				return nil
			}

			// 找出负荷最大的一条

			var maxLoadData map[string]interface{}
			var maxValue float64
			var hasValue bool

			for _, data := range completedDataList {
				if data == nil {
					continue
				}
				val, ok := data["value"].(float64)
				if !ok {
					continue
				}
				if !hasValue || val > maxValue {
					maxValue = val
					maxLoadData = data
					hasValue = true
				}
			}
			if maxLoadData == nil {
				return nil
			}

			// 构建结果
			dataTime := s.parseDataTime(maxLoadData["time"])
			vo := &api.LoadStatisticsVO{
				Mrid:  sectionMrid,
				Value: maxValue,
				Time:  dataTime,
			}

			resultList = append(resultList, vo)
			return nil
		}()

		if err != nil {
			log.Warnf("处理区段[%s]异常", sectionMrid)
		}
	}

	log.Infof("成功获取%d条区段负荷数据", len(resultList))
	return resultList, nil
}

// GetLatestLoadStatisticsByEquipmentMrids 获取指定设备列表在当前时刻的最新负荷统计值
func (s *loadStatisticsService) GetLatestLoadStatisticsByEquipmentMrids(equipmentMrids []string, currentTime string) ([]*api.LoadStatisticsVO, error) {
	if len(equipmentMrids) == 0 {
		return nil, errors.WithCode(code.ErrBusinessCode, "设备MRID列表不能为空")
	}

	// 调整时间，确保只查询已完成写入的数据
	adjustedTime := s.adjustEndTimeToCompleted(currentTime)

	// 查询指定设备列表在调整后时刻之前的最新负荷数据
	records, err := s.loadStatisticsRepository.SelectLatestValuesByEquipmentMridsAndTime(equipmentMrids, adjustedTime)
	if err != nil {
		log.Errorf("查询最新负荷统计数据异常:%v", err)
		return nil, errors.WithCode(code.ErrBusinessCode, "查询最新负荷统计数据异常")
	}

	// 将查询到的记录按设备MRID建立映射关系
	recordMap := make(map[string]*api.LoadStatistics, len(records))
	for _, record := range records {
		if record != nil {
			recordMap[record.Mrid] = record
		}
	}

	// 遍历设备列表，确保每个设备都有对应的记录（即使没有数据也返回空记录）
	filteredRecords := make([]*api.LoadStatistics, 0, len(equipmentMrids))
	for _, mrid := range equipmentMrids {
		record, exists := recordMap[mrid]
		if !exists {
			// 创建新记录，Value设为nil
			record = &api.LoadStatistics{
				Mrid:  mrid,
				Value: 0.0,
				Time:  s.parseDataTime(adjustedTime), // 设置时间为调整后的时间
			}
		}
		filteredRecords = append(filteredRecords, record)
	}

	return s.convertToVOList(filteredRecords), nil
}

// convertToVOList 将实体列表转换为VO列表（对应Java BeanUtils.copyProperties）
func (s *loadStatisticsService) convertToVOList(records []*api.LoadStatistics) []*api.LoadStatisticsVO {
	vos := make([]*api.LoadStatisticsVO, 0, len(records))
	for _, record := range records {
		if record == nil {
			continue
		}
		vos = append(vos, &api.LoadStatisticsVO{
			ID:            record.Id,
			Mrid:          record.Mrid,
			Name:          record.Name,
			FeederMrid:    record.FeederMrid,
			FeederName:    record.FeederName,
			Value:         record.Value,
			EquipmentType: record.EquipmentType,
			Time:          record.Time,
			RatedCurrent:  record.RatedCurrent,
		})
	}
	return vos
}

// parseDataTime 解析时间
func (s *loadStatisticsService) parseDataTime(timeVal interface{}) time.Time {
	if timeVal == nil {
		return time.Time{}
	}
	str, ok := timeVal.(string)
	if !ok {
		return time.Time{}
	}
	t, _ := time.ParseInLocation("2006-01-02 15:04:05", str, time.Local)
	return t
}

// parseValue 解析负荷值
func (s *loadStatisticsService) parseValue(val interface{}) float64 {
	if val == nil {
		return 0
	}

	// 尝试转为 string
	str, ok := val.(string)
	if !ok {
		return 0
	}

	// 解析字符串为 big.Float
	f := new(big.Float)
	if _, ok := f.SetString(str); !ok {
		return 0
	}
	// 转 float64
	f64, _ := f.Float64()
	return f64
}

// adjustEndTimeToCompleted 调整结束时间，确保只查询已完成写入的数据时间点
func (s *loadStatisticsService) adjustEndTimeToCompleted(endTime string) string {
	// 空值直接返回
	if strings.TrimSpace(endTime) == "" {
		return endTime
	}

	const timeFormat = "2006-01-02 15:04:05"

	defer func() {
		if err := recover(); err != nil {
			log.Warnf("调整结束时间时发生异常，使用原始结束时间: %v", err)
		}
	}()

	// 获取最新已完成时间（从DB查询）
	latestCompletedTime, err := s.loadStatisticsStatusRepository.SelectLatestCompletedDataTime()
	if err != nil || latestCompletedTime.IsZero() {
		log.Warn("未找到已完成写入的数据时间点")
		return endTime
	}

	// 解析传入的结束时间
	endDateTime, err := time.ParseInLocation(timeFormat, endTime, time.Local)
	if err != nil {
		return endTime
	}

	completedDateTime := latestCompletedTime.In(time.Local) // 转成本地时间

	// 如果传入时间 > 已完成时间 → 替换
	if endDateTime.After(completedDateTime) {
		newTime := completedDateTime.Format(timeFormat)
		log.Infof("调整查询结束时间，从[%s]调整为[%s]，确保查询已完成写入的数据", endTime, newTime)
		return newTime
	}

	return endTime
}

//
//// getSectionDataFromRedis 从Redis获取区段数据
//func (s *loadStatisticsService) getSectionDataFromRedis(ctx context.Context, redisKey string) []map[string]interface{} {
//	redisClient := s.redisClientDB1
//	// 1. 从 Redis 获取值
//	val, err := redisClient.Get(ctx, redisKey).Result()
//	if err != nil {
//		if err != redis.Nil {
//			log.Warnf("从Redis获取区段数据失败，key=%s, err=%v", redisKey, err)
//		}
//		return []map[string]interface{}{}
//	}
//
//	// 2. 解析 JSON 字符串 → []map[string]interface{}
//	var dataList []map[string]interface{}
//	if err := json.Unmarshal([]byte(val), &dataList); err != nil {
//		log.Warnf("Redis值解析JSON失败，key=%s, err=%v", redisKey, err)
//		return []map[string]interface{}{}
//	}
//
//	return dataList
//}

func (s *loadStatisticsService) getSectionDataFromRedis(ctx context.Context, redisKey string) []map[string]interface{} {
	redisClient := s.redisClientDB1
	val, err := redisClient.Get(ctx, redisKey).Result()
	if err != nil {
		if err != redis.Nil {
			log.Warnf("从Redis获取区段数据失败，key=%s, err=%v", redisKey, err)
		}
		return []map[string]interface{}{}
	}

	// 关键：先处理外层带双引号的转义字符串
	var rawJSON string
	if err := json.Unmarshal([]byte(val), &rawJSON); err != nil {
		// 不是字符串包裹，直接原生JSON尝试解析
		rawJSON = val
	}

	var dataList []map[string]interface{}
	if err := json.Unmarshal([]byte(rawJSON), &dataList); err != nil {
		log.Warnf("Redis业务JSON解析失败，key=%s, err=%v", redisKey, err)
		return []map[string]interface{}{}
	}

	return dataList

}
