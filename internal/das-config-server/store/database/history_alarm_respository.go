package database

import (
	"fmt"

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
