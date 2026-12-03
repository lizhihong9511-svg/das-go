package database

import (
	"context"
	"encoding/json"
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/pkg/bizerr"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	goredis "github.com/redis/go-redis/v9"
	"strings"
	"sync"

	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_history_alarm"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/das-config-server/utils"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type historyAlarmRepository struct {
	db *gorm.DB
}

func NewHistoryAlarmRepository(ds *datastore) store.HistoryAlarmRepository {
	return &historyAlarmRepository{
		db: ds.db,
	}
}

// Page 根据时间范围和厂站ID分页查询历史告警
func (r *historyAlarmRepository) Page(c *gin.Context, stationMrid string, beginTimestamp, endTimestamp, page, rows int64) ([]*t_history_alarm.THistoryAlarm, int64, error) {
	// 参数校验
	if beginTimestamp <= 0 || endTimestamp <= 0 {
		return nil, 0, fmt.Errorf("参数有误: beginTimestamp:%d, endTimestamp:%d", beginTimestamp, endTimestamp)
	}

	var total int64
	query := r.db.WithContext(c).Model(&t_history_alarm.THistoryAlarm{}).
		Where("time BETWEEN ? AND ?", beginTimestamp, endTimestamp)

	// 厂站ID条件
	if stationMrid != "" {
		query = query.Where("station_mrid = ?", stationMrid)
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}

	// 查询数据
	var records []*t_history_alarm.THistoryAlarm
	pageConf := gormutil.GetLimitAndOffset(&page, &rows)
	if err := query.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Order("time desc").
		Find(&records).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}

	return records, total, nil
}

// PageByMrids 根据条件分页查询历史告警
// 对应MyBatis: pageByMrids
func (r *historyAlarmRepository) PageByMrids(c *gin.Context, realAlarm *api.StatisticsDetailRealAlarmReqPage) ([]*t_history_alarm.THistoryAlarm, int64, error) {
	// 如果没有mrid列表，返回空结果
	if len(realAlarm.Mrids) == 0 {
		return []*t_history_alarm.THistoryAlarm{}, 0, nil
	}

	var total int64
	var records []*t_history_alarm.THistoryAlarm

	// 构建子查询：获取每个mrid+mrid_type组合的最大id记录
	subQuery := r.db.WithContext(c).Model(&t_history_alarm.THistoryAlarm{}).
		Select("IFNULL(MAX(id), -1) as id, mrid_type").
		Where("mrid IN ?", realAlarm.Mrids)

	// 告警等级条件
	if realAlarm.Level != nil {
		if *realAlarm.Level == 6 {
			subQuery = subQuery.Where("level != ?", 0)
		} else {
			subQuery = subQuery.Where("level = ?", *realAlarm.Level)
		}
	}

	// mridType列表条件
	if len(realAlarm.MridTypes) > 0 {
		subQuery = subQuery.Where("mrid_type IN ?", realAlarm.MridTypes)
	}

	subQuery = subQuery.Group("mrid, mrid_type")

	// 主查询
	query := r.db.WithContext(c).Table("t_history_alarm as a").
		Joins("INNER JOIN (?) as b ON a.id = b.id AND a.mrid_type = b.mrid_type", subQuery)

	// 厂站ID列表条件
	if len(realAlarm.StationMridList) > 0 {
		query = query.Where("a.station_mrid IN ?", realAlarm.StationMridList)
	}

	// 设备ID列表条件
	if len(realAlarm.EquipmentMridList) > 0 {
		query = query.Where("a.equipment_mrid IN ?", realAlarm.EquipmentMridList)
	}

	// 点类型条件
	if realAlarm.MridType != nil {
		query = query.Where("a.mrid_type = ?", *realAlarm.MridType)
	}

	// 告警类型条件
	if realAlarm.Type != nil {
		query = query.Where("a.type = ?", *realAlarm.Type)
	}

	// 量测类型条件
	if realAlarm.MeasureType != nil {
		query = query.Where("a.measure_type = ?", *realAlarm.MeasureType)
	}

	// 告警等级条件
	if realAlarm.AlarmLevel != nil && *realAlarm.AlarmLevel > 0 {
		query = query.Where("a.level = ?", *realAlarm.AlarmLevel)
	}

	// 关键字条件
	if realAlarm.Keyword != nil && *realAlarm.Keyword != "" {
		keyword := "%" + *realAlarm.Keyword + "%"
		query = query.Where("a.content LIKE ?", keyword)
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}

	// 分页查询数据
	pageConf := gormutil.GetLimitAndOffset(realAlarm.PageNo, realAlarm.PageSize)
	if err := query.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Order("a.time desc").
		Find(&records).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}

	return records, total, nil
}

// GetRealTimeAlarmTotal 获取实时告警统计（批量查询）
// 对应MyBatis: getRealTimeAlarmTotal
func (r *historyAlarmRepository) GetRealTimeAlarmTotal(c *gin.Context, mridList []string, startOfDayTimestamp, endOfDayTimestamp, startOfWeekTimestamp, endOfWeekTimestamp, startOfMonthTimestamp, endOfMonthTimestamp, startOfYearTimestamp, endOfYearTimestamp int64) (*api.RealAlarmTotal, error) {
	if len(mridList) == 0 {
		return &api.RealAlarmTotal{}, nil
	}

	var result api.RealAlarmTotal

	// 日异常次数（alarm_category like '%2%'）
	if err := r.db.WithContext(c).Model(&t_history_alarm.THistoryAlarm{}).
		Where("equipment_mrid IN ? AND value = 1 AND alarm_category LIKE ? AND time BETWEEN ? AND ?",
			mridList, "%2%", startOfDayTimestamp, endOfDayTimestamp).
		Count(&result.DayAbnormalTotal).Error; err != nil {
		return nil, fmt.Errorf("查询日异常次数失败: %w", err)
	}

	// 日故障次数（alarm_category like '%1%'）
	if err := r.db.WithContext(c).Model(&t_history_alarm.THistoryAlarm{}).
		Where("equipment_mrid IN ? AND value = 1 AND alarm_category LIKE ? AND time BETWEEN ? AND ?",
			mridList, "%1%", startOfDayTimestamp, endOfDayTimestamp).
		Count(&result.DayFaultTotal).Error; err != nil {
		return nil, fmt.Errorf("查询日故障次数失败: %w", err)
	}

	// 周异常次数
	if err := r.db.WithContext(c).Model(&t_history_alarm.THistoryAlarm{}).
		Where("equipment_mrid IN ? AND value = 1 AND alarm_category LIKE ? AND time BETWEEN ? AND ?",
			mridList, "%2%", startOfWeekTimestamp, endOfWeekTimestamp).
		Count(&result.WeekAbnormalTotal).Error; err != nil {
		return nil, fmt.Errorf("查询周异常次数失败: %w", err)
	}

	// 周故障次数
	if err := r.db.WithContext(c).Model(&t_history_alarm.THistoryAlarm{}).
		Where("equipment_mrid IN ? AND value = 1 AND alarm_category LIKE ? AND time BETWEEN ? AND ?",
			mridList, "%1%", startOfWeekTimestamp, endOfWeekTimestamp).
		Count(&result.WeekFaultTotal).Error; err != nil {
		return nil, fmt.Errorf("查询周故障次数失败: %w", err)
	}

	// 月异常次数
	if err := r.db.WithContext(c).Model(&t_history_alarm.THistoryAlarm{}).
		Where("equipment_mrid IN ? AND value = 1 AND alarm_category LIKE ? AND time BETWEEN ? AND ?",
			mridList, "%2%", startOfMonthTimestamp, endOfMonthTimestamp).
		Count(&result.MonthAbnormalTotal).Error; err != nil {
		return nil, fmt.Errorf("查询月异常次数失败: %w", err)
	}

	// 月故障次数
	if err := r.db.WithContext(c).Model(&t_history_alarm.THistoryAlarm{}).
		Where("equipment_mrid IN ? AND value = 1 AND alarm_category LIKE ? AND time BETWEEN ? AND ?",
			mridList, "%1%", startOfMonthTimestamp, endOfMonthTimestamp).
		Count(&result.MonthFaultTotal).Error; err != nil {
		return nil, fmt.Errorf("查询月故障次数失败: %w", err)
	}

	// 年异常次数
	if err := r.db.WithContext(c).Model(&t_history_alarm.THistoryAlarm{}).
		Where("equipment_mrid IN ? AND value = 1 AND alarm_category LIKE ? AND time BETWEEN ? AND ?",
			mridList, "%2%", startOfYearTimestamp, endOfYearTimestamp).
		Count(&result.YearAbnormalTotal).Error; err != nil {
		return nil, fmt.Errorf("查询年异常次数失败: %w", err)
	}

	// 年故障次数
	if err := r.db.WithContext(c).Model(&t_history_alarm.THistoryAlarm{}).
		Where("equipment_mrid IN ? AND value = 1 AND alarm_category LIKE ? AND time BETWEEN ? AND ?",
			mridList, "%1%", startOfYearTimestamp, endOfYearTimestamp).
		Count(&result.YearFaultTotal).Error; err != nil {
		return nil, fmt.Errorf("查询年故障次数失败: %w", err)
	}

	// 计算正常运行率（基于时间占比）
	const oneMinuteTimestamp int64 = 60 * 1000 // 一分钟的毫秒数

	// 周正常运行率
	weekAbnormalTime := (result.WeekAbnormalTotal + result.WeekFaultTotal) * oneMinuteTimestamp
	weekTimeRange := endOfWeekTimestamp - startOfWeekTimestamp
	if weekTimeRange > 0 {
		result.WeekNormalRate = 1 - float64(weekAbnormalTime)/float64(weekTimeRange)
		if result.WeekNormalRate < 0 {
			result.WeekNormalRate = 0
		}
	} else {
		result.WeekNormalRate = 1.0
	}

	// 月正常运行率
	monthAbnormalTime := (result.MonthAbnormalTotal + result.MonthFaultTotal) * oneMinuteTimestamp
	monthTimeRange := endOfMonthTimestamp - startOfMonthTimestamp
	if monthTimeRange > 0 {
		result.MonthNormalRate = 1 - float64(monthAbnormalTime)/float64(monthTimeRange)
		if result.MonthNormalRate < 0 {
			result.MonthNormalRate = 0
		}
	} else {
		result.MonthNormalRate = 1.0
	}

	// 年正常运行率
	yearAbnormalTime := (result.YearAbnormalTotal + result.YearFaultTotal) * oneMinuteTimestamp
	yearTimeRange := endOfYearTimestamp - startOfYearTimestamp
	if yearTimeRange > 0 {
		result.YearNormalRate = 1 - float64(yearAbnormalTime)/float64(yearTimeRange)
		if result.YearNormalRate < 0 {
			result.YearNormalRate = 0
		}
	} else {
		result.YearNormalRate = 1.0
	}

	return &result, nil
}

// GetRealTimeAlarm 查询用户实时告警数据（分页）
// 对应Java: baseMapper.selectPage(page, Wrappers.<HistoryAlarm>lambdaQuery().in(HistoryAlarm::getEquipmentMrid, mridList).orderByDesc(HistoryAlarm::getTime))
func (r *historyAlarmRepository) GetRealTimeAlarm(c *gin.Context, mridList []string, page, rows int64) ([]*t_history_alarm.THistoryAlarm, int64, error) {
	if len(mridList) == 0 {
		return []*t_history_alarm.THistoryAlarm{}, 0, nil
	}

	var total int64
	query := r.db.WithContext(c).Model(&t_history_alarm.THistoryAlarm{}).
		Where("equipment_mrid IN ?", mridList)

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}

	// 分页查询数据
	var records []*t_history_alarm.THistoryAlarm
	pageConf := gormutil.GetLimitAndOffset(&page, &rows)
	if err := query.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Order("time desc").
		Find(&records).Error; err != nil {
		return nil, 0, fmt.Errorf("查询实时告警数据失败: %w", err)
	}

	return records, total, nil
}

// QueryHistoryAlarmByDeviceMrid 根据设备MRID列表分页查询历史告警
// 对应MyBatis: queryHistoryAlarmByDeviceMrid
func (r *historyAlarmRepository) QueryHistoryAlarmByDeviceMrid(c *gin.Context, deviceMridList []string, page, rows int64) ([]*t_history_alarm.THistoryAlarm, int64, error) {
	if len(deviceMridList) == 0 {
		return []*t_history_alarm.THistoryAlarm{}, 0, nil
	}

	var total int64
	query := r.db.WithContext(c).Model(&t_history_alarm.THistoryAlarm{}).
		Where("equipment_mrid IN ?", deviceMridList)

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}

	// 查询数据（分页）
	var records []*t_history_alarm.THistoryAlarm
	pageConf := gormutil.GetLimitAndOffset(&page, &rows)
	if err := query.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Order("time desc").
		Find(&records).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}

	return records, total, nil
}

// QueryHistoryAlarmListByFeederId 根据馈线ID查询历史告警列表
// 对应MyBatis: queryHistoryAlarmListByFeederId
func (r *historyAlarmRepository) QueryHistoryAlarmListByFeederId(c *gin.Context, feederId, beginTime, endTime string) ([]*t_history_alarm.THistoryAlarm, error) {
	query := r.db.WithContext(c).Model(&t_history_alarm.THistoryAlarm{}).
		Where("feeder_mrid = ?", feederId)

	// 开始时间条件（假设传入的已经是毫秒时间戳）
	if beginTime != "" {
		// 如果参数是毫秒时间戳字符串，直接转换为整数比较
		query = query.Where("time >= ?", beginTime)
	}

	// 结束时间条件
	if endTime != "" {
		query = query.Where("time <= ?", endTime)
	}

	var records []*t_history_alarm.THistoryAlarm
	if err := query.Order("time desc").Find(&records).Error; err != nil {
		return nil, fmt.Errorf("查询数据失败: %w", err)
	}

	return records, nil
}

// QueryHistoryAlarm 根据多种条件分页查询历史告警
func (r *historyAlarmRepository) QueryHistoryAlarm(c *gin.Context, page, size int64, startTime, endTime, subregionMrid, feederMrid, stationMrid string) ([]*t_history_alarm.THistoryAlarm, error) {
	// 将时间字符串转换为时间戳
	startTimeStamp, err := utils.ParseDateTimeStringToLong(startTime)
	if err != nil {
		return nil, bizerr.Wrap(err, code.ErrValidation)
	}
	endTimeStamp, err := utils.ParseDateTimeStringToLong(endTime)
	if err != nil {
		return nil, bizerr.Wrap(err, code.ErrValidation)
	}

	if startTimeStamp > endTimeStamp {
		return nil, bizerr.New(code.ErrValidation)
	}

	query := r.db.WithContext(c).Model(&t_history_alarm.THistoryAlarm{}).
		Where("time BETWEEN ? AND ?", startTimeStamp, endTimeStamp)

	// 子区域MRID条件
	if subregionMrid != "" {
		query = query.Where("subregion_mrid = ?", subregionMrid)
	}

	// 馈线MRID条件
	if feederMrid != "" {
		query = query.Where("feeder_mrid = ?", feederMrid)
	}

	// 厂站MRID条件
	if stationMrid != "" {
		query = query.Where("station_mrid = ?", stationMrid)
	}

	var records []*t_history_alarm.THistoryAlarm
	// 应用分页和排序
	if err := query.Order("time desc").Limit(int(size)).Offset(int((page - 1) * size)).Find(&records).Error; err != nil {
		return nil, fmt.Errorf("查询数据失败: %w", err)
	}

	return records, nil
}

// CountByEquipmentMridsAndState 根据设备MRID列表和状态统计告警数量
func (r *historyAlarmRepository) CountByEquipmentMridsAndState(c *gin.Context, equipmentMrids []string, state int) (int64, error) {
	if len(equipmentMrids) == 0 {
		return 0, nil
	}

	var count int64
	query := r.db.WithContext(c).Model(&t_history_alarm.THistoryAlarm{}).
		Where("equipment_mrid IN ?", equipmentMrids).
		Where("state = ?", state)

	if err := query.Count(&count).Error; err != nil {
		return 0, fmt.Errorf("查询告警数量失败: %w", err)
	}

	return count, nil
}

// PageByEquipmentMridsAndState 根据设备MRID列表和状态分页查询告警
func (r *historyAlarmRepository) PageByEquipmentMridsAndState(c *gin.Context, equipmentMrids []string, state int, page, rows int64) ([]*t_history_alarm.THistoryAlarm, int64, error) {
	if len(equipmentMrids) == 0 {
		return []*t_history_alarm.THistoryAlarm{}, 0, nil
	}

	var total int64
	query := r.db.WithContext(c).Model(&t_history_alarm.THistoryAlarm{}).
		Where("equipment_mrid IN ?", equipmentMrids).
		Or("second_equipment_mrid IN ?", equipmentMrids).
		Where("state = ?", state)

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}

	// 分页查询数据
	var records []*t_history_alarm.THistoryAlarm
	pageConf := gormutil.GetLimitAndOffset(&page, &rows)
	if err := query.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Order("time desc").
		Find(&records).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}

	return records, total, nil
}

// GetHistoryAlarmByCondition 根据条件查询告警历史记录,告警分析页面专用
func (r *historyAlarmRepository) GetHistoryAlarmByCondition(c *gin.Context, historyAlarmCondition *api.HistoryAlarmCondition) ([]*t_history_alarm.THistoryAlarm, int64, error) {
	// 检查查询结构体是否为空
	if historyAlarmCondition == nil {
		return nil, 0, fmt.Errorf("getHistoryAlarmByCondition为空")
	}

	// 获取查询条件
	conditionInfo := historyAlarmCondition.Data
	if conditionInfo == nil {
		return nil, 0, fmt.Errorf("historyAlarmCondition的getData()为空")
	}

	// 构建查询条件
	query := r.db.WithContext(c).Model(&t_history_alarm.THistoryAlarm{})

	// 时间范围条件
	if conditionInfo.BeginTime != nil && conditionInfo.EndTime != nil && *conditionInfo.BeginTime <= *conditionInfo.EndTime {
		query = query.Where("time BETWEEN ? AND ?", *conditionInfo.BeginTime, *conditionInfo.EndTime)
	}

	// 单个MRID条件
	if conditionInfo.Mrid != nil && *conditionInfo.Mrid != "" {
		query = query.Where("mrid = ?", *conditionInfo.Mrid)
	}

	// Level列表条件
	if len(conditionInfo.LevelList) > 0 {
		query = query.Where("level IN ?", conditionInfo.LevelList)
	}

	// Region MRID列表条件
	if len(conditionInfo.RegionMridList) > 0 {
		query = query.Where("region_mrid IN ?", conditionInfo.RegionMridList)
	}

	// SubRegion MRID列表条件
	if len(conditionInfo.SubRegionMridList) > 0 {
		query = query.Where("subregion_mrid IN ?", conditionInfo.SubRegionMridList)
	}

	// Station MRID列表条件
	if len(conditionInfo.StationMridList) > 0 {
		query = query.Where("station_mrid IN ?", conditionInfo.StationMridList)
	}

	// Equipment MRID列表条件
	if len(conditionInfo.EquipmentMridList) > 0 {
		query = query.Where("equipment_mrid IN ?", conditionInfo.EquipmentMridList)
	}

	// ProfessionType列表条件
	if len(conditionInfo.ProfessionTypeList) > 0 {
		query = query.Where("profession_type IN ?", conditionInfo.ProfessionTypeList)
	}

	// Keyword条件
	if conditionInfo.Keyword != nil && *conditionInfo.Keyword != "" {
		query = query.Where("content LIKE ?", "%"+*conditionInfo.Keyword+"%")
	}

	// 添加告警类型条件: 告警类型(type)_点类型(mridType)_测量类型(measureType)
	if len(conditionInfo.TypeInfoList) > 0 {
		query = query.Where(func(db *gorm.DB) *gorm.DB {
			for _, typeInfo := range conditionInfo.TypeInfoList {
				if typeInfo != nil && (typeInfo.Type != nil || typeInfo.MridType != nil || typeInfo.MeasureType != nil) {
					subQuery := db.Model(&t_history_alarm.THistoryAlarm{})
					if typeInfo.Type != nil {
						subQuery = subQuery.Or("type = ?", *typeInfo.Type)
					}
					if typeInfo.MridType != nil {
						subQuery = subQuery.Or("mrid_type = ?", *typeInfo.MridType)
					}
					if typeInfo.MeasureType != nil {
						subQuery = subQuery.Or("measure_type = ?", *typeInfo.MeasureType)
					}
					query = query.Or(subQuery)
				}
			}
			return query.Session(&gorm.Session{})
		})
	}

	// 排除类型列表条件
	if len(conditionInfo.ExcludeTypeInfoList) > 0 {
		for _, typeInfo := range conditionInfo.ExcludeTypeInfoList {
			if typeInfo != nil && (typeInfo.Type != nil || typeInfo.MridType != nil || typeInfo.MeasureType != nil) {
				subQuery := r.db.Model(&t_history_alarm.THistoryAlarm{})
				if typeInfo.Type != nil {
					subQuery = subQuery.Or("type != ?", *typeInfo.Type)
				}
				if typeInfo.MridType != nil {
					subQuery = subQuery.Or("mrid_type != ?", *typeInfo.MridType)
				}
				if typeInfo.MeasureType != nil {
					subQuery = subQuery.Or("measure_type != ?", *typeInfo.MeasureType)
				}
				query = query.Not(subQuery)
			}
		}

	}

	// 统计明细附加的查询条件
	if conditionInfo.StatisticDetailFlag != nil && *conditionInfo.StatisticDetailFlag {
		if historyAlarmCondition.DetailCondition != nil {
			detailCondition := historyAlarmCondition.DetailCondition

			subQuery := r.db.Model(&t_history_alarm.THistoryAlarm{})
			if len(detailCondition.StationMridList) > 0 {
				subQuery = subQuery.Where("station_mrid IN ?", detailCondition.StationMridList)
			}
			if len(detailCondition.EquipmentMridList) > 0 {
				subQuery = subQuery.Where("equipment_mrid IN ?", detailCondition.EquipmentMridList)
			}
			if detailCondition.Type != nil {
				subQuery = subQuery.Where("type = ?", *detailCondition.Type)
			}
			if detailCondition.MridType != nil {
				subQuery = subQuery.Where("mrid_type = ?", *detailCondition.MridType)
			}
			if detailCondition.MeasureType != nil {
				subQuery = subQuery.Where("measure_type = ?", *detailCondition.MeasureType)
			}
			if detailCondition.AlarmLevel != nil {
				subQuery = subQuery.Where("level = ?", *detailCondition.AlarmLevel)
			}
			if detailCondition.Keyword != nil && *detailCondition.Keyword != "" {
				subQuery = subQuery.Where("content LIKE ?", "%"+*detailCondition.Keyword+"%")
			}
			query = query.Where(subQuery)
		}
	}

	// 排序
	if conditionInfo.OrderByAsc != nil && *conditionInfo.OrderByAsc {
		query = query.Order("time ASC")
	} else {
		query = query.Order("time DESC")
	}

	// 分页查询
	var records []*t_history_alarm.THistoryAlarm
	var total int64

	// 计算总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}

	page := *conditionInfo.Page
	pageSize := *conditionInfo.PageItem
	offset := (page - 1) * pageSize

	if err := query.Limit(pageSize).Offset(offset).Find(&records).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}

	return records, total, nil
}

// GetHistoryAlarmByIds 根据id列表查询历史告警记录
func (r *historyAlarmRepository) GetHistoryAlarmByIds(c *gin.Context, ids []string, page, size int) ([]*t_history_alarm.THistoryAlarm, int64, error) {
	// 检查ID列表是否为空
	if len(ids) == 0 {
		return nil, 0, fmt.Errorf("id列表为空")
	}

	// 构建查询条件
	query := r.db.WithContext(c).Model(&t_history_alarm.THistoryAlarm{})
	query = query.Where("id IN ?", ids)

	var records []*t_history_alarm.THistoryAlarm
	var total int64

	// 计算总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}

	offset := (page - 1) * size

	if err := query.Limit(size).Offset(offset).Find(&records).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}

	return records, total, nil
}

// GetHistoryAlarmByMrids 根据条件查询告警历史记录,统计告警明细页面专用
func (r *historyAlarmRepository) GetHistoryAlarmByMrids(c *gin.Context, statisticsDetailRealAlarmVO *api.StatisticsDetailRealAlarmVO, page, size int) ([]*t_history_alarm.THistoryAlarm, int64, error) {
	// 检查查询结构体是否为空或mrid列表是否为空
	if statisticsDetailRealAlarmVO == nil ||
		(len(statisticsDetailRealAlarmVO.YxMrids) == 0 &&
			len(statisticsDetailRealAlarmVO.YcMrids) == 0 &&
			len(statisticsDetailRealAlarmVO.YkMrids) == 0 &&
			len(statisticsDetailRealAlarmVO.CalcMrids) == 0) {
		return nil, 0, fmt.Errorf("mrids为空")
	}

	// 合并mrids和mridTypes
	mridsSlice := make([]string, 0)
	mridTypesSlice := make([]int, 0)

	if len(statisticsDetailRealAlarmVO.YxMrids) > 0 {
		for k := range statisticsDetailRealAlarmVO.YxMrids {
			mridsSlice = append(mridsSlice, k)
		}
		mridTypesSlice = append(mridTypesSlice, 1) // 遥信类型
	}

	if len(statisticsDetailRealAlarmVO.YcMrids) > 0 {
		for k := range statisticsDetailRealAlarmVO.YcMrids {
			mridsSlice = append(mridsSlice, k)
		}
		mridTypesSlice = append(mridTypesSlice, 2) // 遥测类型
	}

	if len(statisticsDetailRealAlarmVO.YkMrids) > 0 {
		for k := range statisticsDetailRealAlarmVO.YkMrids {
			mridsSlice = append(mridsSlice, k)
		}
		mridTypesSlice = append(mridTypesSlice, 3) // 遥控类型
	}

	if len(statisticsDetailRealAlarmVO.CalcMrids) > 0 {
		for k := range statisticsDetailRealAlarmVO.CalcMrids {
			mridsSlice = append(mridsSlice, k)
		}
		mridTypesSlice = append(mridTypesSlice, 6) // 计算类型
	}

	// 将切片转换为map并赋值给结构体字段
	mridsMap := make(map[string]bool)
	for _, mrid := range mridsSlice {
		mridsMap[mrid] = true
	}

	mridTypesMap := make(map[int]bool)
	for _, mridType := range mridTypesSlice {
		mridTypesMap[mridType] = true
	}

	statisticsDetailRealAlarmVO.Mrids = mridsMap
	statisticsDetailRealAlarmVO.MridTypes = mridTypesMap

	// 调用分页查询方法
	return r.PageByMridsEx(c, statisticsDetailRealAlarmVO, page, size)
}

// PageByMridsEx 根据条件分页查询历史告警扩展方法
// PageByMridsEx 根据条件分页查询历史告警扩展方法
func (r *historyAlarmRepository) PageByMridsEx(c *gin.Context, realAlarm *api.StatisticsDetailRealAlarmVO, page, size int) ([]*t_history_alarm.THistoryAlarm, int64, error) {
	// 如果没有mrid列表，返回空结果
	if realAlarm.Mrids == nil || len(realAlarm.Mrids) == 0 {
		return []*t_history_alarm.THistoryAlarm{}, 0, nil
	}

	var total int64
	var records []*t_history_alarm.THistoryAlarm

	// 将map类型的Mrids转换为切片类型
	mridsSlice := make([]string, 0, len(realAlarm.Mrids))
	for k := range realAlarm.Mrids {
		mridsSlice = append(mridsSlice, k)
	}

	// 将map类型的MridTypes转换为切片类型
	mridTypesSlice := make([]int, 0)
	if realAlarm.MridTypes != nil {
		for k := range realAlarm.MridTypes {
			mridTypesSlice = append(mridTypesSlice, k)
		}
	}

	// 构建子查询：获取每个mrid+mrid_type组合的最大id记录
	subQuery := r.db.WithContext(c).Model(&t_history_alarm.THistoryAlarm{}).
		Select("COALESCE(MAX(id), -1) as id, mrid_type").
		Where("mrid IN ?", mridsSlice)

	// 告警等级条件
	if realAlarm.Level != nil {
		if *realAlarm.Level == 6 {
			subQuery = subQuery.Where("level != ?", 0)
		} else {
			subQuery = subQuery.Where("level = ?", *realAlarm.Level)
		}
	}

	// mridType列表条件
	if len(mridTypesSlice) > 0 {
		subQuery = subQuery.Where("mrid_type IN ?", mridTypesSlice)
	}

	subQuery = subQuery.Group("mrid, mrid_type")

	// 主查询
	query := r.db.WithContext(c).Table("t_history_alarm as a").
		Joins("INNER JOIN (?) as b ON a.id = b.id AND a.mrid_type = b.mrid_type", subQuery)

	// 厂站ID列表条件
	if len(realAlarm.StationMridList) > 0 {
		query = query.Where("a.station_mrid IN ?", realAlarm.StationMridList)
	}

	// 设备ID列表条件
	if len(realAlarm.EquipmentMridList) > 0 {
		query = query.Where("a.equipment_mrid IN ?", realAlarm.EquipmentMridList)
	}

	// 点类型条件
	if realAlarm.MridType != nil {
		query = query.Where("a.mrid_type = ?", *realAlarm.MridType)
	}

	// 告警类型条件
	if realAlarm.Type != nil {
		query = query.Where("a.type = ?", *realAlarm.Type)
	}

	// 量测类型条件
	if realAlarm.MeasureType != nil {
		query = query.Where("a.measure_type = ?", *realAlarm.MeasureType)
	}

	// 告警等级条件
	if realAlarm.AlarmLevel != nil && *realAlarm.AlarmLevel > 0 {
		query = query.Where("a.level = ?", *realAlarm.AlarmLevel)
	}

	// 关键字条件
	if realAlarm.Keyword != nil && *realAlarm.Keyword != "" {
		keyword := "%" + *realAlarm.Keyword + "%"
		query = query.Where("a.content LIKE ?", keyword)
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}

	offset := (page - 1) * size

	// 分页查询数据
	if err := query.
		Limit(size).
		Offset(offset).
		Order("a.time desc").
		Find(&records).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}

	return records, total, nil
}

// GetStatistisc 根据统计点的mrid查询统计告警明细记录,C端要获取统计明细专用
func (r *historyAlarmRepository) GetStatistisc(c *gin.Context, detailDto *api.StatisticsDetailDto) ([]*api.HistoryAlarmVO, int64, error) {
	if detailDto == nil || detailDto.Mrid == nil || *detailDto.Mrid == "" {
		return []*api.HistoryAlarmVO{}, 0, nil
	}

	// 从Redis获取统计数据
	redisKey := "t_statistic_detail:" + *detailDto.Mrid
	redisMgr := datasource.GetRedisManager()
	if redisMgr == nil {
		log.Warn("Redis管理器未初始化")
		return []*api.HistoryAlarmVO{}, 0, nil
	}

	redisClient, err := redisMgr.GetClient("DB0")
	if err != nil {
		log.Warnf("获取Redis realtime实例失败: %v", err)
		return []*api.HistoryAlarmVO{}, 0, nil
	}

	// 检查key是否存在
	ctx := c.Request.Context()
	exists, err := redisClient.Client.Exists(ctx, redisKey).Result()
	if err != nil || exists == 0 {
		log.Debugf("Redis key不存在: %s", redisKey)
		return []*api.HistoryAlarmVO{}, 0, nil
	}

	// 获取Redis中的JSON字符串
	mridStr, err := redisClient.Client.Get(ctx, redisKey).Result()
	if err != nil || mridStr == "" {
		log.Debugf("获取Redis数据失败: %v", err)
		return []*api.HistoryAlarmVO{}, 0, nil
	}

	// 解析JSON到StatisticsDetailRealAlarmVO
	var statisticsDetailRealAlarmVO api.StatisticsDetailRealAlarmVO
	if err := json.Unmarshal([]byte(mridStr), &statisticsDetailRealAlarmVO); err != nil {
		log.Errorf("解析Redis JSON数据失败: %v", err)
		return []*api.HistoryAlarmVO{}, 0, fmt.Errorf("解析Redis数据失败: %w", err)
	}

	// 检查是否有有效的mrid列表
	hasValidMrids := (statisticsDetailRealAlarmVO.YxMrids != nil && len(statisticsDetailRealAlarmVO.YxMrids) > 0) ||
		(statisticsDetailRealAlarmVO.YcMrids != nil && len(statisticsDetailRealAlarmVO.YcMrids) > 0) ||
		(statisticsDetailRealAlarmVO.YkMrids != nil && len(statisticsDetailRealAlarmVO.YkMrids) > 0) ||
		(statisticsDetailRealAlarmVO.CalcMrids != nil && len(statisticsDetailRealAlarmVO.CalcMrids) > 0)

	if !hasValidMrids {
		log.Debugf("Redis数据中没有有效的mrid列表")
		return []*api.HistoryAlarmVO{}, 0, nil
	}

	// 将detailDto的条件复制到statisticsDetailRealAlarmVO
	if detailDto.StationMridList != nil {
		statisticsDetailRealAlarmVO.StationMridList = detailDto.StationMridList
	}
	if detailDto.EquipmentMridList != nil {
		statisticsDetailRealAlarmVO.EquipmentMridList = detailDto.EquipmentMridList
	}
	if detailDto.Keyword != nil {
		statisticsDetailRealAlarmVO.Keyword = detailDto.Keyword
	}
	if detailDto.MridType != nil {
		statisticsDetailRealAlarmVO.MridType = detailDto.MridType
	}
	if detailDto.Type != nil {
		statisticsDetailRealAlarmVO.Type = detailDto.Type
	}
	if detailDto.MeasureType != nil {
		statisticsDetailRealAlarmVO.MeasureType = detailDto.MeasureType
	}
	if detailDto.AlarmLevel != nil {
		statisticsDetailRealAlarmVO.AlarmLevel = detailDto.AlarmLevel
	}

	// 查询历史告警数据
	page := 1
	if detailDto.Page != nil {
		page = *detailDto.Page
	}
	size := 10
	if detailDto.Rows != nil {
		size = *detailDto.Rows
	}

	historyAlarms, total, err := r.GetHistoryAlarmByMrids(c, &statisticsDetailRealAlarmVO, page, size)
	if err != nil {
		return nil, 0, fmt.Errorf("查询历史告警失败: %w", err)
	}

	if historyAlarms == nil || len(historyAlarms) == 0 {
		return []*api.HistoryAlarmVO{}, 0, nil
	}

	// 转换为HistoryAlarmVO并填充名称信息
	results := make([]*api.HistoryAlarmVO, 0, len(historyAlarms))

	// 批量获取告警类型映射
	alarmTypeMap := r.getAlarmTypeMap(c, redisClient)

	for _, historyAlarm := range historyAlarms {
		vo := &api.HistoryAlarmVO{
			Id:             &historyAlarm.Id,
			Type:           &historyAlarm.Type,
			MridType:       &historyAlarm.MridType,
			MeasureType:    &historyAlarm.MeasureType,
			Mrid:           &historyAlarm.Mrid,
			Time:           &historyAlarm.Time,
			Content:        &historyAlarm.Content,
			AckFlag:        &historyAlarm.AckFlag,
			AckUser:        &historyAlarm.AckUser,
			AckTime:        &historyAlarm.AckTime,
			Level:          &historyAlarm.Level,
			StationMrid:    &historyAlarm.StationMrid,
			Value:          &historyAlarm.Value,
			State:          &historyAlarm.State,
			Extend:         &historyAlarm.Extend,
			EquipmentMrid:  &historyAlarm.EquipmentMrid,
			ProfessionType: &historyAlarm.ProfessionType,
			FeederMrid:     &historyAlarm.FeederMrid,
			RadioAreaMrid:  &historyAlarm.RadioAreaMrid,
			AlarmCategory:  &historyAlarm.AlarmCategory,
		}

		// 填充名称信息
		r.setName(vo, alarmTypeMap, redisClient)

		// 转换时间戳为时间字符串
		if historyAlarm.Time > 0 {
			timeStr := utils.GetDateTimeFormatByTimeStamp(historyAlarm.Time)
			vo.TimeStr = &timeStr
		}

		results = append(results, vo)
	}

	return results, total, nil
}

// QueryHistoryAlarmPage 分页查询历史告警-配网
func (r *historyAlarmRepository) QueryHistoryAlarmPage(c *gin.Context, alarmRequest *api.AlarmRequest) ([]*api.HistoryAlarmVO, int64, error) {
	if alarmRequest == nil {
		return nil, 0, fmt.Errorf("alarmRequest is nil")
	}

	query, err := buildHistoryAlarmPageQuery(r.db.WithContext(c), alarmRequest)
	if err != nil {
		return nil, 0, err
	}

	var total int64
	var records []*t_history_alarm.THistoryAlarm

	// 计算总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}

	// 分页查询数据
	pageIndex := alarmRequest.PageIndex
	pageSize := alarmRequest.PageSize
	if pageIndex <= 0 {
		pageIndex = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	offset := (pageIndex - 1) * pageSize

	if err := query.
		Limit(pageSize).
		Offset(offset).
		Order("time DESC, id DESC").
		Find(&records).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}

	// 使用缓存获取厂站、馈线、台区名称
	cache := utils.GlobalCache
	cacheMap := cache.GetCache(common.CACHE_KEY)

	mapStation := getStationMap(cacheMap)
	mapFeeder := getFeederMap(cacheMap)
	mapRadioArea := getRadioAreaMap(cacheMap)

	// 将 THistoryAlarm 转换为 HistoryAlarmVO
	results := make([]*api.HistoryAlarmVO, len(records))
	for i, record := range records {
		vo := &api.HistoryAlarmVO{}
		// 使用BeanUtils.copyProperties类似逻辑复制属性
		vo.Id = &record.Id
		vo.Type = &record.Type
		vo.MridType = &record.MridType
		vo.MeasureType = &record.MeasureType
		vo.Mrid = &record.Mrid
		vo.Time = &record.Time
		vo.Content = &record.Content
		vo.AckFlag = &record.AckFlag
		vo.AckUser = &record.AckUser
		vo.AckTime = &record.AckTime
		vo.Level = &record.Level
		vo.StationMrid = &record.StationMrid
		vo.Value = &record.Value
		vo.State = &record.State
		vo.Extend = &record.Extend
		vo.EquipmentMrid = &record.EquipmentMrid
		vo.SecondEquipmentMrid = &record.SecondEquipmentMrid
		vo.ProfessionType = &record.ProfessionType
		vo.FeederMrid = &record.FeederMrid
		vo.RadioAreaMrid = &record.RadioAreaMrid
		vo.AlarmCategory = &record.AlarmCategory
		vo.EquipmentName = &record.EquipmentName

		// 设置厂站名称
		stationName, exists := mapStation[record.StationMrid]
		if !exists || stationName == "" {
			vo.StationName = utils.PtrToString("")
		} else {
			vo.StationName = &stationName
		}

		// 设置馈线名称
		feederName, exists := mapFeeder[record.FeederMrid]
		if !exists || feederName == "" {
			vo.FeederName = utils.PtrToString("")
		} else {
			vo.FeederName = &feederName
		}

		// 设置台区名称
		radioAreaName, exists := mapRadioArea[record.RadioAreaMrid]
		if !exists || radioAreaName == "" {
			vo.RadioAreaName = utils.PtrToString("")
		} else {
			vo.RadioAreaName = &radioAreaName
		}

		// 设置告警类别 - 与Java代码保持一致
		if alarmRequest.AlarmCategory != "" {
			vo.AlarmCategory = &alarmRequest.AlarmCategory
		} else {
			vo.AlarmCategory = &record.AlarmCategory
		}

		results[i] = vo
	}

	return results, total, nil
}

// buildHistoryAlarmPageQuery 统一构建历史告警分页查询条件。
func buildHistoryAlarmPageQuery(db *gorm.DB, alarmRequest *api.AlarmRequest) (*gorm.DB, error) {
	query := db.Model(&t_history_alarm.THistoryAlarm{})

	if subregionMrid := strings.TrimSpace(alarmRequest.SubregionMrid); subregionMrid != "" {
		query = query.Where("subregion_mrid = ?", subregionMrid)
	}
	if stationMrid := strings.TrimSpace(alarmRequest.StationMrid); stationMrid != "" {
		query = query.Where("station_mrid = ?", stationMrid)
	}
	if feederMrid := strings.TrimSpace(alarmRequest.FeederMrid); feederMrid != "" {
		query = query.Where("feeder_mrid = ?", feederMrid)
	}
	if radioAreaMrid := strings.TrimSpace(alarmRequest.RadioAreaMrid); radioAreaMrid != "" {
		query = query.Where("radio_area_mrid = ?", radioAreaMrid)
	}
	if equipmentName := strings.TrimSpace(alarmRequest.EquipmentName); equipmentName != "" {
		query = query.Where("equipment_name LIKE ?", "%"+equipmentName+"%")
	}

	// 一次、二次设备列表是独立过滤维度，同时传入时使用AND组合。
	if equipmentMrids := normalizeMridList(alarmRequest.EquipmentMrids); len(equipmentMrids) > 0 {
		query = query.Where(t_history_alarm.ColEquipmentMrid+" IN ?", equipmentMrids)
	}
	if secondEquipmentMrids := normalizeMridList(alarmRequest.SecondEquipmentMrids); len(secondEquipmentMrids) > 0 {
		query = query.Where(t_history_alarm.ColSecondEquipmentMrid+" IN ?", secondEquipmentMrids)
	}

	if alarmRequest.AlarmLevel != nil {
		query = query.Where("level = ?", *alarmRequest.AlarmLevel)
	}
	if alarmRequest.AckFlag != nil {
		query = query.Where("ack_flag = ?", *alarmRequest.AckFlag)
	}
	if alarmCategory := strings.TrimSpace(alarmRequest.AlarmCategory); alarmCategory != "" {
		query = query.Where("alarm_category LIKE ?", "%"+alarmCategory+"%")
	}

	startTime, endTime, err := parseHistoryAlarmTimeRange(alarmRequest.StartTime, alarmRequest.EndTime)
	if err != nil {
		return nil, bizerr.Wrap(err, code.ErrValidation)
	}
	if startTime != nil {
		query = query.Where("time >= ?", *startTime)
	}
	if endTime != nil {
		query = query.Where("time <= ?", *endTime)
	}

	return query, nil
}

func normalizeMridList(mrids []string) []string {
	if len(mrids) == 0 {
		return nil
	}

	result := make([]string, 0, len(mrids))
	seen := make(map[string]struct{}, len(mrids))
	for _, mrid := range mrids {
		mrid = strings.TrimSpace(mrid)
		if mrid == "" {
			continue
		}
		if _, exists := seen[mrid]; exists {
			continue
		}
		seen[mrid] = struct{}{}
		result = append(result, mrid)
	}
	return result
}

func parseHistoryAlarmTimeRange(startTimeText, endTimeText string) (*int64, *int64, error) {
	var startTime, endTime *int64
	if value := strings.TrimSpace(startTimeText); value != "" {
		parsed, err := utils.ParseDateTimeStringToLong(value)
		if err != nil {
			return nil, nil, fmt.Errorf("解析开始时间失败: %w", err)
		}
		startTime = &parsed
	}
	if value := strings.TrimSpace(endTimeText); value != "" {
		parsed, err := utils.ParseDateTimeStringToLong(value)
		if err != nil {
			return nil, nil, fmt.Errorf("解析结束时间失败: %w", err)
		}
		endTime = &parsed
	}
	if startTime != nil && endTime != nil && *startTime > *endTime {
		return nil, nil, fmt.Errorf("开始时间不能晚于结束时间")
	}
	return startTime, endTime, nil
}

// extractMridName 从缓存条目中提取 mrid 和 name
// 缓存写入方可能存入 map[string]interface{} 或 map[string]string，这里做兼容处理
func extractMridName(value interface{}) (mrid, name string) {
	switch vm := value.(type) {
	case map[string]interface{}:
		mrid, _ = vm["mrid"].(string)
		name, _ = vm["name"].(string)
	case map[string]string:
		mrid = vm["mrid"]
		name = vm["name"]
	}
	return mrid, name
}

// getStationMap 获取厂站映射
func getStationMap(cacheMap *sync.Map) map[string]string {
	mapStation := make(map[string]string)
	if cacheMap == nil {
		return mapStation
	}

	cacheMap.Range(func(key, value interface{}) bool {
		if keyStr, ok := key.(string); ok {
			if strings.HasPrefix(keyStr, common.TBaseStation+":") {
				mrid, name := extractMridName(value)
				if mrid != "" {
					mapStation[mrid] = name
				}
			}
		}
		return true
	})
	return mapStation
}

// getFeederMap 获取馈线映射
func getFeederMap(cacheMap *sync.Map) map[string]string {
	mapFeeder := make(map[string]string)
	if cacheMap == nil {
		return mapFeeder
	}

	cacheMap.Range(func(key, value interface{}) bool {
		if keyStr, ok := key.(string); ok {
			if strings.HasPrefix(keyStr, common.TBaseFeeder+":") {
				mrid, name := extractMridName(value)
				if mrid != "" {
					mapFeeder[mrid] = name
				}
			}
		}
		return true
	})
	return mapFeeder
}

// getRadioAreaMap 获取台区映射
func getRadioAreaMap(cacheMap *sync.Map) map[string]string {
	mapRadioArea := make(map[string]string)
	if cacheMap == nil {
		return mapRadioArea
	}

	cacheMap.Range(func(key, value interface{}) bool {
		if keyStr, ok := key.(string); ok {
			if strings.HasPrefix(keyStr, common.TBaseRadioArea+":") {
				mrid, name := extractMridName(value)
				if mrid != "" {
					mapRadioArea[mrid] = name
				}
			}
		}
		return true
	})
	return mapRadioArea
}

// GetAlarmByPowerId 根据电源ID获取告警信息
func (r *historyAlarmRepository) GetAlarmByPowerId(c *gin.Context, pageIndex, pageSize int, id string) ([]*api.HistoryAlarmVO, int64, error) {
	// 构建查询条件
	query := r.db.WithContext(c).Model(&t_history_alarm.THistoryAlarm{})

	// 根据电源ID查询，这里假设通过radio_area_mrid关联
	query = query.Where("radio_area_mrid = ?", id)

	var total int64
	var records []*t_history_alarm.THistoryAlarm

	// 计算总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}

	// 分页查询数据
	offset := (pageIndex - 1) * pageSize

	if err := query.
		Limit(pageSize).
		Offset(offset).
		Order("time DESC").
		Find(&records).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}

	// 将 THistoryAlarm 转换为 HistoryAlarmVO
	results := make([]*api.HistoryAlarmVO, len(records))
	for i, record := range records {
		timeStr := utils.GetDateTimeFormatByTimeStamp(record.Time)
		results[i] = &api.HistoryAlarmVO{
			Id:             &record.Id,
			Type:           &record.Type,
			MridType:       &record.MridType,
			MeasureType:    &record.MeasureType,
			Mrid:           &record.Mrid,
			Time:           &record.Time,
			TimeStr:        &timeStr,
			Content:        &record.Content,
			AckFlag:        &record.AckFlag,
			AckUser:        &record.AckUser,
			AckTime:        &record.AckTime,
			Level:          &record.Level,
			StationMrid:    &record.StationMrid,
			Value:          &record.Value,
			State:          &record.State,
			Extend:         &record.Extend,
			EquipmentMrid:  &record.EquipmentMrid,
			ProfessionType: &record.ProfessionType,
			FeederMrid:     &record.FeederMrid,
			RadioAreaMrid:  &record.RadioAreaMrid,
			AlarmCategory:  &record.AlarmCategory,
		}
	}

	return results, total, nil
}

// ConfirmAlarm 告警确认
func (r *historyAlarmRepository) ConfirmAlarm(c *gin.Context, alarmConfirmVO *api.AlarmConfirmVO) (bool, error) {
	if alarmConfirmVO == nil {
		return false, fmt.Errorf("alarmConfirmVO is nil")
	}

	// 准备更新的数据
	currentTime := utils.GetMillisecond()
	updates := map[string]interface{}{
		"ack_flag": 1, // 设置为已确认
		"ack_time": currentTime,
	}

	// 如果有确认人，则添加确认人信息
	if alarmConfirmVO.AckUser != nil {
		updates["ack_user"] = *alarmConfirmVO.AckUser
	}

	// 创建更新查询
	query := r.db.WithContext(c).Model(&t_history_alarm.THistoryAlarm{})

	// 如果有子区域信息，则添加子区域条件
	if alarmConfirmVO.SubregionMrid != nil {
		query = query.Where("subregion_mrid = ?", *alarmConfirmVO.SubregionMrid)
	}

	// 判断是否是全部确认
	if alarmConfirmVO.AckAll != nil && *alarmConfirmVO.AckAll {
		// 全部确认：只更新未确认的记录
		query = query.Where("ack_flag = ?", 0)
	} else {
		// 部分确认：根据ID列表更新特定记录
		if alarmConfirmVO.AckList != nil && len(alarmConfirmVO.AckList) > 0 {
			// 提取ID列表
			ids := make([]int64, 0)
			for _, alarm := range alarmConfirmVO.AckList {
				if alarm.Id != nil {
					ids = append(ids, *alarm.Id)
				}
			}

			if len(ids) > 0 {
				query = query.Where("id IN ?", ids)
				// 只更新未确认的记录
				query = query.Where("ack_flag = ?", 0)
			} else {
				return false, fmt.Errorf("没有有效的告警ID用于确认")
			}
		} else {
			return false, fmt.Errorf("没有告警列表用于确认")
		}
	}

	// 执行更新
	result := query.Updates(updates)
	if result.Error != nil {
		return false, fmt.Errorf("更新告警确认状态失败: %w", result.Error)
	}

	// 检查是否有记录被更新
	if result.RowsAffected == 0 {
		// 没有记录被更新，但不认为是错误
		return true, nil
	}

	return true, nil
}

// GetRealTimeAlarmByMridList 用户侧设备实时告警列表
func (r *historyAlarmRepository) GetRealTimeAlarmByMridList(c *gin.Context, mridList []string) ([]*t_history_alarm.THistoryAlarm, error) {
	if len(mridList) == 0 {
		return []*t_history_alarm.THistoryAlarm{}, nil
	}

	// 构建查询条件
	query := r.db.WithContext(c).Model(&t_history_alarm.THistoryAlarm{}).
		Where("equipment_mrid IN ?", mridList)

	var records []*t_history_alarm.THistoryAlarm

	// 查询数据，按时间降序排列
	if err := query.Order("time DESC").Find(&records).Error; err != nil {
		return nil, fmt.Errorf("查询实时告警数据失败: %w", err)
	}

	return records, nil
}

// QueryHistoryAlarmByDeviceMridEx 根据设备MRID列表分页查询历史告警(重载方法)
func (r *historyAlarmRepository) QueryHistoryAlarmByDeviceMridEx(c *gin.Context, objectPage interface{}, deviceMridList []string) ([]*t_history_alarm.THistoryAlarm, int64, error) {
	if deviceMridList == nil || len(deviceMridList) == 0 {
		return []*t_history_alarm.THistoryAlarm{}, 0, nil
	}

	// 构建查询条件
	query := r.db.WithContext(c).Model(&t_history_alarm.THistoryAlarm{}).
		Where("equipment_mrid IN ?", deviceMridList)

	var total int64

	// 计算总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}

	var records []*t_history_alarm.THistoryAlarm

	// 处理分页参数，由于objectPage是interface{}类型，我们尝试从其中提取分页信息
	page := 1
	pageSize := 10

	// 如果objectPage是一个包含分页信息的结构体，我们可以尝试类型断言
	// 这里我们假设它可能是一个包含PageIndex和PageSize字段的结构体
	switch v := objectPage.(type) {
	case map[string]interface{}:
		if pageVal, ok := v["page"].(*int); ok && pageVal != nil {
			page = *pageVal
		} else if pageVal, ok := v["pageIndex"].(int); ok {
			page = pageVal
		}
		if pageSizeVal, ok := v["rows"].(*int); ok && pageSizeVal != nil {
			pageSize = *pageSizeVal
		} else if pageSizeVal, ok := v["pageSize"].(int); ok {
			pageSize = pageSizeVal
		}
	case map[string]int:
		if pageVal, ok := v["page"]; ok {
			page = pageVal
		} else if pageVal, ok := v["pageIndex"]; ok {
			page = pageVal
		}
		if pageSizeVal, ok := v["rows"]; ok {
			pageSize = pageSizeVal
		} else if pageSizeVal, ok := v["pageSize"]; ok {
			pageSize = pageSizeVal
		}
	default:
		// 如果无法确定分页信息，则使用默认值
		page = 1
		pageSize = 10
	}

	// 确保分页参数有效
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize

	// 分页查询数据
	if err := query.
		Limit(pageSize).
		Offset(offset).
		Order("time DESC").
		Find(&records).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}

	return records, total, nil
}

// getAlarmTypeMap 从Redis获取告警类型映射表
// 对应Java的 getAlarmTypeMap 方法
func (r *historyAlarmRepository) getAlarmTypeMap(c *gin.Context, redisClient *redis.Redis) map[string]string {
	resultMap := make(map[string]string)

	// 使用SCAN命令匹配所有t_base_alarm_type:*的key
	ctx := c.Request.Context()
	var cursor uint64
	var keys []string

	for {
		var batch []string
		var err error
		batch, cursor, err = redisClient.Client.Scan(ctx, cursor, "t_base_alarm_type:*", 100).Result()
		if err != nil {
			log.Errorf("扫描Redis key失败: %v", err)
			break
		}

		keys = append(keys, batch...)
		if cursor == 0 {
			break
		}
	}

	if len(keys) == 0 {
		return resultMap
	}

	// 批量获取所有key的hash数据
	pipe := redisClient.Client.Pipeline()
	cmds := make([]*goredis.MapStringStringCmd, len(keys))
	for i, key := range keys {
		cmds[i] = pipe.HGetAll(ctx, key)
	}

	if _, err := pipe.Exec(ctx); err != nil {
		log.Errorf("批量获取Redis数据失败: %v", err)
		return resultMap
	}

	// 处理结果
	for i, cmd := range cmds {
		valueMap := cmd.Val()
		if len(valueMap) > 0 {
			mridType := valueMap["mrid_type"]
			alarmType := valueMap["alarm_type"]
			name := valueMap["name"]

			if mridType != "" && alarmType != "" && name != "" {
				resultMap[mridType+":"+alarmType] = name
			}
		}
		_ = i
	}

	return resultMap
}

// setName 为HistoryAlarmVO填充名称信息
// 对应Java的 setName 方法
func (r *historyAlarmRepository) setName(vo *api.HistoryAlarmVO, alarmTypeMap map[string]string, redisClient *redis.Redis) {
	if vo == nil {
		return
	}

	ctx := context.Background()

	// 告警类型名称
	if vo.MridType != nil && vo.Type != nil && len(alarmTypeMap) > 0 {
		key := fmt.Sprintf("%d:%d", *vo.MridType, *vo.Type)
		if alarmTypeName, ok := alarmTypeMap[key]; ok && alarmTypeName != "" {
			vo.AlarmTypeName = &alarmTypeName
		}
	}

	// 告警等级名称
	if vo.Level != nil {
		levelName := r.getLevelName(ctx, *vo.Level, redisClient)
		if levelName != "" {
			vo.LevelName = &levelName
		}
	}

	// 厂站名称
	if vo.StationMrid != nil && *vo.StationMrid != "" {
		stationName := r.getStationName(ctx, *vo.StationMrid, redisClient)
		if stationName != "" {
			vo.StationName = &stationName
		}
	}

	// 设备名称
	if vo.EquipmentMrid != nil && *vo.EquipmentMrid != "" {
		equipmentName := r.getEquipmentName(ctx, *vo.EquipmentMrid, redisClient)
		if equipmentName != "" {
			vo.EquipmentName = &equipmentName
		}
	}

	// 点名称
	if vo.Mrid != nil && *vo.Mrid != "" && vo.MridType != nil {
		pointName := r.getPointName(ctx, *vo.Mrid, *vo.MridType, redisClient)
		if pointName != "" {
			vo.MridName = &pointName
		}
	}

	// 点类型名称
	if vo.MridType != nil {
		mridTypeName := r.getMridTypeName(ctx, *vo.MridType, redisClient)
		if mridTypeName != "" {
			vo.MridTypeName = &mridTypeName
		}
	}

	// 点量测类型名称
	if vo.MeasureType != nil && vo.MridType != nil {
		measureTypeName := r.getMeasureTypeName(ctx, *vo.MridType, *vo.MeasureType, redisClient)
		if measureTypeName != "" {
			vo.MeasureTypeName = &measureTypeName
		}
	}

	// 业务类型名称
	if vo.ProfessionType != nil {
		professionTypeName := r.getProfessionTypeName(ctx, *vo.ProfessionType, redisClient)
		if professionTypeName != "" {
			vo.ProfessionTypeName = &professionTypeName
		}
	}
}

// getEquipmentName 从Redis获取设备名称
func (r *historyAlarmRepository) getEquipmentName(ctx context.Context, mrid string, redisClient *redis.Redis) string {
	key := "t_base_equipment:" + mrid
	name, _ := redisClient.Client.HGet(ctx, key, "name").Result()
	return name
}

// getStationName 从Redis获取厂站名称
func (r *historyAlarmRepository) getStationName(ctx context.Context, mrid string, redisClient *redis.Redis) string {
	key := "t_base_station:" + mrid
	name, _ := redisClient.Client.HGet(ctx, key, "name").Result()
	return name
}

// getMridTypeName 从Redis获取点类型名称
func (r *historyAlarmRepository) getMridTypeName(ctx context.Context, mridType int, redisClient *redis.Redis) string {
	key := fmt.Sprintf("t_base_mrid_type:%d", mridType)
	name, _ := redisClient.Client.HGet(ctx, key, "name").Result()
	return name
}

// getPointName 从Redis获取点名称
func (r *historyAlarmRepository) getPointName(ctx context.Context, mrid string, mridType int, redisClient *redis.Redis) string {
	var key string
	switch mridType {
	case 1:
		key = "t_scada_yx:" + mrid
	case 2:
		key = "t_scada_yc:" + mrid
	case 3:
		key = "t_scada_yk:" + mrid
	default:
		return ""
	}

	name, _ := redisClient.Client.HGet(ctx, key, "name").Result()
	return name
}

// getMeasureTypeName 从Redis获取量测类型名称
func (r *historyAlarmRepository) getMeasureTypeName(ctx context.Context, mridType int, measureType int, redisClient *redis.Redis) string {
	var key string
	switch mridType {
	case 1:
		key = fmt.Sprintf("t_scada_yx_type:%d", measureType)
	case 2:
		key = fmt.Sprintf("t_scada_yc_type:%d", measureType)
	case 3:
		key = fmt.Sprintf("t_scada_yk_type:%d", measureType)
	default:
		return ""
	}

	name, _ := redisClient.Client.HGet(ctx, key, "name").Result()
	return name
}

// getProfessionTypeName 从Redis获取业务类型名称
func (r *historyAlarmRepository) getProfessionTypeName(ctx context.Context, professionType int, redisClient *redis.Redis) string {
	key := fmt.Sprintf("t_base_profession_type:%d", professionType)
	name, _ := redisClient.Client.HGet(ctx, key, "name").Result()
	return name
}

// getLevelName 从Redis获取告警等级名称
func (r *historyAlarmRepository) getLevelName(ctx context.Context, level int, redisClient *redis.Redis) string {
	// Java中是 mrid - 1，这里level可能就是从0开始的索引
	key := fmt.Sprintf("t_base_alarm_level:%d", level-1)
	name, _ := redisClient.Client.HGet(ctx, key, "name").Result()
	return name
}

// SaveOrUpdate 保存或更新历史告警
func (r *historyAlarmRepository) SaveOrUpdate(c context.Context, historyAlarm *t_history_alarm.THistoryAlarm) (bool, error) {
	if historyAlarm == nil {
		return false, fmt.Errorf("historyAlarm不能为nil")
	}

	// 使用GORM的Save方法，根据主键存在则更新，不存在则插入
	result := r.db.WithContext(c).Save(historyAlarm)
	if result.Error != nil {
		log.Errorf("保存或更新历史告警失败: %v, error: %v", historyAlarm, result.Error)
		return false, result.Error
	}

	log.Infof("保存或更新历史告警成功, id=%d, mrid=%s", historyAlarm.Id, historyAlarm.Mrid)
	return true, nil
}

// GetHistoryAlarm 根据条件查询历史告警（RPC接口专用）
// 对应Java: getHistoryAlarm
func (r *historyAlarmRepository) GetHistoryAlarm(c *gin.Context, getHistoryAlarmInfo *api.GetHistoryAlarmInfo) ([]*t_history_alarm.THistoryAlarm, int64, error) {
	if getHistoryAlarmInfo == nil || getHistoryAlarmInfo.Data == nil {
		return nil, 0, fmt.Errorf("参数为空")
	}

	conditionInfo := getHistoryAlarmInfo.Data
	query := r.db.WithContext(c).Model(&t_history_alarm.THistoryAlarm{})

	// 设置时间范围条件
	if conditionInfo.BeginTime != nil && conditionInfo.EndTime != nil && *conditionInfo.BeginTime <= *conditionInfo.EndTime {
		query = query.Where("time BETWEEN ? AND ?", *conditionInfo.BeginTime, *conditionInfo.EndTime)
	}

	// 告警类型
	if conditionInfo.Type != nil {
		query = query.Where("type = ?", *conditionInfo.Type)
	}

	// 量测类型
	if conditionInfo.MeasureType != nil {
		query = query.Where("measure_type = ?", *conditionInfo.MeasureType)
	}

	// 点唯一ID和点类型
	if conditionInfo.PointCombo != nil {
		if conditionInfo.PointCombo.Mrid != nil {
			query = query.Where("mrid = ?", *conditionInfo.PointCombo.Mrid)
		}
		if conditionInfo.PointCombo.MridType != nil {
			query = query.Where("mrid_type = ?", *conditionInfo.PointCombo.MridType)
		}
	}

	// 区域ID列表
	if len(conditionInfo.RegionMridList) > 0 {
		query = query.Where("region_mrid IN ?", conditionInfo.RegionMridList)
	}

	// 子区域ID列表
	if len(conditionInfo.SubRegionMridList) > 0 {
		query = query.Where("subregion_mrid IN ?", conditionInfo.SubRegionMridList)
	}

	// 厂站ID列表
	if len(conditionInfo.StationMridList) > 0 {
		query = query.Where("station_mrid IN ?", conditionInfo.StationMridList)
	}

	// 设备ID列表
	if len(conditionInfo.EquipmentMridList) > 0 {
		query = query.Where("equipment_mrid IN ?", conditionInfo.EquipmentMridList)
	}

	// 业务类型列表
	if len(conditionInfo.ProfessionTypeList) > 0 {
		query = query.Where("profession_type IN ?", conditionInfo.ProfessionTypeList)
	}

	// 默认按时间降序
	query = query.Order("time DESC")

	var allCount int64 = 0
	var historyAlarms []*t_history_alarm.THistoryAlarm

	// 判断是否需要分页
	if conditionInfo.Page != nil && conditionInfo.PageItem != nil &&
		*conditionInfo.Page != -1 && *conditionInfo.PageItem != -1 {
		// 获取总数
		if err := query.Count(&allCount).Error; err != nil {
			return nil, 0, fmt.Errorf("查询总数失败: %w", err)
		}

		// 分页查询
		page := int64(*conditionInfo.Page)
		pageItem := int64(*conditionInfo.PageItem)
		pageConf := gormutil.GetLimitAndOffset(&page, &pageItem)
		if err := query.Limit(pageConf.Limit).Offset(pageConf.Offset).Find(&historyAlarms).Error; err != nil {
			return nil, 0, fmt.Errorf("查询数据失败: %w", err)
		}
	} else {
		// 不分页，查询所有数据
		if err := query.Find(&historyAlarms).Error; err != nil {
			return nil, 0, fmt.Errorf("查询数据失败: %w", err)
		}
		allCount = int64(len(historyAlarms))
	}

	return historyAlarms, allCount, nil
}

// DeleteByTimeRange 根据时间范围删除历史告警记录
func (r *historyAlarmRepository) DeleteByTimeRange(ctx context.Context, beginTime, endTime int64) (int64, error) {
	result := r.db.WithContext(ctx).Where("time BETWEEN ? AND ?", beginTime, endTime).Delete(&t_history_alarm.THistoryAlarm{})
	if result.Error != nil {
		return 0, fmt.Errorf("删除历史告警数据失败: %w", result.Error)
	}
	return result.RowsAffected, nil
}

// CountByTimeRange 根据时间范围统计历史告警记录数量
func (r *historyAlarmRepository) CountByTimeRange(ctx context.Context, beginTime, endTime int64) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&t_history_alarm.THistoryAlarm{}).
		Where("time BETWEEN ? AND ?", beginTime, endTime).
		Count(&count).Error; err != nil {
		return 0, fmt.Errorf("统计历史告警数据失败: %w", err)
	}
	return count, nil
}

// SaveOrUpdateBatch 批量保存或更新历史告警记录
// 对应Java: historyAlarmService.saveOrUpdateBatch(alarmDataList)
func (r *historyAlarmRepository) SaveOrUpdateBatch(ctx context.Context, alarmList []*t_history_alarm.THistoryAlarm) (bool, error) {
	if len(alarmList) == 0 {
		return true, nil
	}

	// 逐条保存（GORM的Create方法支持批量，但这里使用逐条以确保ID正确生成）。
	// Transaction会在错误或panic时自动回滚，避免吞掉panic后返回无意义的零值结果。
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, alarm := range alarmList {
			if err := tx.Create(alarm).Error; err != nil {
				return fmt.Errorf("批量保存历史告警失败: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return false, err
	}

	return true, nil
}
