package database

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/common"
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
		result.WeekNormalRate = (1 - float64(weekAbnormalTime)/float64(weekTimeRange)) * 100
		if result.WeekNormalRate < 0 {
			result.WeekNormalRate = 0
		}
	} else {
		result.WeekNormalRate = 100.0
	}

	// 月正常运行率
	monthAbnormalTime := (result.MonthAbnormalTotal + result.MonthFaultTotal) * oneMinuteTimestamp
	monthTimeRange := endOfMonthTimestamp - startOfMonthTimestamp
	if monthTimeRange > 0 {
		result.MonthNormalRate = (1 - float64(monthAbnormalTime)/float64(monthTimeRange)) * 100
		if result.MonthNormalRate < 0 {
			result.MonthNormalRate = 0
		}
	} else {
		result.MonthNormalRate = 100.0
	}

	// 年正常运行率
	yearAbnormalTime := (result.YearAbnormalTotal + result.YearFaultTotal) * oneMinuteTimestamp
	yearTimeRange := endOfYearTimestamp - startOfYearTimestamp
	if yearTimeRange > 0 {
		result.YearNormalRate = (1 - float64(yearAbnormalTime)/float64(yearTimeRange)) * 100
		if result.YearNormalRate < 0 {
			result.YearNormalRate = 0
		}
	} else {
		result.YearNormalRate = 100.0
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
		return nil, fmt.Errorf("开始时间格式错误: %w", err)
	}
	endTimeStamp, err := utils.ParseDateTimeStringToLong(endTime)
	if err != nil {
		return nil, fmt.Errorf("结束时间格式错误: %w", err)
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
	if detailDto == nil {
		return nil, 0, fmt.Errorf("detailDto is nil")
	}

	// 构建查询条件
	query := r.db.WithContext(c).Model(&t_history_alarm.THistoryAlarm{})

	// 添加基本查询条件
	if detailDto.Mrid != nil && *detailDto.Mrid != "" {
		query = query.Where("mrid = ?", *detailDto.Mrid)
	}

	// 厂站ID列表条件
	if len(detailDto.StationMridList) > 0 {
		query = query.Where("station_mrid IN ?", detailDto.StationMridList)
	}

	// 设备ID列表条件
	if len(detailDto.EquipmentMridList) > 0 {
		query = query.Where("equipment_mrid IN ?", detailDto.EquipmentMridList)
	}

	// 关键字条件
	if detailDto.Keyword != nil && *detailDto.Keyword != "" {
		query = query.Where("content LIKE ?", "%"+*detailDto.Keyword+"%")
	}

	// 设备大类条件
	if detailDto.EquipClass != nil {
		query = query.Where("equipment_class = ?", *detailDto.EquipClass)
	}

	// 设备小类条件
	if detailDto.EquipType != nil {
		query = query.Where("equipment_type = ?", *detailDto.EquipType)
	}

	// 点类型条件
	if detailDto.MridType != nil {
		query = query.Where("mrid_type = ?", *detailDto.MridType)
	}

	// 告警类型条件
	if detailDto.Type != nil {
		query = query.Where("type = ?", *detailDto.Type)
	}

	// 量测类型条件
	if detailDto.MeasureType != nil {
		query = query.Where("measure_type = ?", *detailDto.MeasureType)
	}

	// 告警等级条件
	if detailDto.AlarmLevel != nil {
		query = query.Where("level = ?", *detailDto.AlarmLevel)
	}

	// 时间范围条件
	if detailDto.BeginTime != nil && detailDto.EndTime != nil && *detailDto.BeginTime <= *detailDto.EndTime {
		query = query.Where("time BETWEEN ? AND ?", *detailDto.BeginTime, *detailDto.EndTime)
	}

	var total int64
	var records []*t_history_alarm.THistoryAlarm

	// 计算总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}

	// 分页查询数据
	page := *detailDto.Page
	pageSize := *detailDto.Rows
	offset := (page - 1) * pageSize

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
		results[i] = &api.HistoryAlarmVO{
			Id:             &record.Id,
			Type:           &record.Type,
			MridType:       &record.MridType,
			MeasureType:    &record.MeasureType,
			Mrid:           &record.Mrid,
			Time:           &record.Time,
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

// QueryHistoryAlarmPage 分页查询历史告警-配网
func (r *historyAlarmRepository) QueryHistoryAlarmPage(c *gin.Context, alarmRequest *api.AlarmRequest) ([]*api.HistoryAlarmVO, int64, error) {
	if alarmRequest == nil {
		return nil, 0, fmt.Errorf("alarmRequest is nil")
	}

	// 构建查询条件
	query := r.db.WithContext(c).Model(&t_history_alarm.THistoryAlarm{})

	// 子区域条件
	if alarmRequest.SubregionMrid != "" {
		query = query.Where("subregion_mrid = ?", alarmRequest.SubregionMrid)
	}

	// 厂站条件
	if alarmRequest.StationMrid != "" {
		query = query.Where("station_mrid = ?", alarmRequest.StationMrid)
	}

	// 馈线条件
	if alarmRequest.FeederMrid != "" {
		query = query.Where("feeder_mrid = ?", alarmRequest.FeederMrid)
	}

	// 台区条件
	if alarmRequest.RadioAreaMrid != "" {
		query = query.Where("radio_area_mrid = ?", alarmRequest.RadioAreaMrid)
	}

	// 设备名称条件
	if alarmRequest.EquipmentName != "" {
		query = query.Where("equipment_name LIKE ?", "%"+alarmRequest.EquipmentName+"%")
	}

	// 告警等级条件
	if alarmRequest.AlarmLevel != nil {
		query = query.Where("level = ?", *alarmRequest.AlarmLevel)
	}

	// 确认标志条件
	if alarmRequest.AckFlag != nil {
		query = query.Where("ack_flag = ?", *alarmRequest.AckFlag)
	}

	// 告警类别条件
	if alarmRequest.AlarmCategory != "" {
		query = query.Where("alarm_category LIKE ?", "%"+alarmRequest.AlarmCategory+"%")
	}

	// 开始时间条件
	if alarmRequest.StartTime != "" {
		startTime, err := utils.ParseDateTimeStringToLong(alarmRequest.StartTime)
		if err != nil {
			return nil, 0, fmt.Errorf("解析开始时间失败: %w", err)
		}
		query = query.Where("time >= ?", startTime)
	}

	// 结束时间条件
	if alarmRequest.EndTime != "" {
		endTime, err := utils.ParseDateTimeStringToLong(alarmRequest.EndTime)
		if err != nil {
			return nil, 0, fmt.Errorf("解析结束时间失败: %w", err)
		}
		query = query.Where("time <= ?", endTime)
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
	offset := (pageIndex - 1) * pageSize

	if err := query.
		Limit(pageSize).
		Offset(offset).
		Order("time DESC").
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

// getStationMap 获取厂站映射
func getStationMap(cacheMap *sync.Map) map[string]string {
	mapStation := make(map[string]string)
	if cacheMap == nil {
		return mapStation
	}

	cacheMap.Range(func(key, value interface{}) bool {
		if keyStr, ok := key.(string); ok {
			if valueMap, ok := value.(map[string]string); ok {
				if strings.Contains(keyStr, "t_base_station") {
					mapStation[valueMap["mrid"]] = valueMap["name"]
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
			if valueMap, ok := value.(map[string]string); ok {
				if strings.Contains(keyStr, "t_base_feeder") {
					mapFeeder[valueMap["mrid"]] = valueMap["name"]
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
			if valueMap, ok := value.(map[string]string); ok {
				if strings.Contains(keyStr, "t_base_radioArea") {
					mapRadioArea[valueMap["mrid"]] = valueMap["name"]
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
