package service

import (
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_history_alarm"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
)

type HistoryAlarmService interface {
	// Page 根据时间范围和厂站ID分页查询历史告警
	Page(c *gin.Context, stationMrid string, beginTimestamp, endTimestamp, page, rows int64) ([]*t_history_alarm.THistoryAlarm, int64, error)
	// PageByMrids 根据条件分页查询历史告警
	PageByMrids(c *gin.Context, realAlarm *api.StatisticsDetailRealAlarmReqPage) ([]*t_history_alarm.THistoryAlarm, int64, error)
	// GetRealTimeAlarmTotal 获取实时告警统计（批量查询）
	GetRealTimeAlarmTotal(c *gin.Context, mridList []string, startOfDayTimestamp, endOfDayTimestamp, startOfWeekTimestamp, endOfWeekTimestamp, startOfMonthTimestamp, endOfMonthTimestamp, startOfYearTimestamp, endOfYearTimestamp int64) (*api.RealAlarmTotal, error)
	// GetRealTimeAlarm 查询用户实时告警数据（分页）
	GetRealTimeAlarm(c *gin.Context, mridList []string, page, rows int64) ([]*t_history_alarm.THistoryAlarm, int64, error)
	// QueryHistoryAlarmByDeviceMrid 根据设备MRID列表分页查询历史告警
	QueryHistoryAlarmByDeviceMrid(c *gin.Context, deviceMridList []string, page, rows int64) ([]*t_history_alarm.THistoryAlarm, int64, error)
	// QueryHistoryAlarmListByFeederId 根据馈线ID查询历史告警列表
	QueryHistoryAlarmListByFeederId(c *gin.Context, feederId, beginTime, endTime string) ([]*t_history_alarm.THistoryAlarm, error)
	// QueryHistoryAlarm 通过条件查询历史告警数据
	QueryHistoryAlarm(c *gin.Context, page, size int64, startTime, endTime, subregionMrid, feederMrid, stationMrid string) ([]*t_history_alarm.THistoryAlarm, error)
	// CountByEquipmentMridsAndState 根据设备MRID列表和状态统计告警数量
	CountByEquipmentMridsAndState(c *gin.Context, equipmentMrids []string, state int) (int64, error)
	// PageByEquipmentMridsAndState 根据设备MRID列表和状态分页查询告警
	PageByEquipmentMridsAndState(c *gin.Context, equipmentMrids []string, state int, page, rows int64) ([]*t_history_alarm.THistoryAlarm, int64, error)
}

type historyAlarmService struct {
	repo store.HistoryAlarmRepository
}

func newHistoryAlarmService(repo store.HistoryAlarmRepository) HistoryAlarmService {
	return &historyAlarmService{
		repo: repo,
	}
}

// Page 根据时间范围和厂站ID分页查询历史告警
func (s *historyAlarmService) Page(c *gin.Context, stationMrid string, beginTimestamp, endTimestamp, page, rows int64) ([]*t_history_alarm.THistoryAlarm, int64, error) {
	res, total, err := s.repo.Page(c, stationMrid, beginTimestamp, endTimestamp, page, rows)
	if err != nil {
		return []*t_history_alarm.THistoryAlarm{}, 0, err
	}
	return res, total, nil
}

// PageByMrids 根据条件分页查询历史告警
func (s *historyAlarmService) PageByMrids(c *gin.Context, realAlarm *api.StatisticsDetailRealAlarmReqPage) ([]*t_history_alarm.THistoryAlarm, int64, error) {
	return s.repo.PageByMrids(c, realAlarm)
}

// GetRealTimeAlarmTotal 获取实时告警统计（批量查询）
func (s *historyAlarmService) GetRealTimeAlarmTotal(c *gin.Context, mridList []string, startOfDayTimestamp, endOfDayTimestamp, startOfWeekTimestamp, endOfWeekTimestamp, startOfMonthTimestamp, endOfMonthTimestamp, startOfYearTimestamp, endOfYearTimestamp int64) (*api.RealAlarmTotal, error) {
	return s.repo.GetRealTimeAlarmTotal(c, mridList, startOfDayTimestamp, endOfDayTimestamp, startOfWeekTimestamp, endOfWeekTimestamp, startOfMonthTimestamp, endOfMonthTimestamp, startOfYearTimestamp, endOfYearTimestamp)
}

// GetRealTimeAlarm 查询用户实时告警数据（分页）
func (s *historyAlarmService) GetRealTimeAlarm(c *gin.Context, mridList []string, page, rows int64) ([]*t_history_alarm.THistoryAlarm, int64, error) {
	if len(mridList) == 0 {
		return []*t_history_alarm.THistoryAlarm{}, 0, nil
	}
	return s.repo.GetRealTimeAlarm(c, mridList, page, rows)
}

// QueryHistoryAlarmByDeviceMrid 根据设备MRID列表分页查询历史告警
func (s *historyAlarmService) QueryHistoryAlarmByDeviceMrid(c *gin.Context, deviceMridList []string, page, rows int64) ([]*t_history_alarm.THistoryAlarm, int64, error) {
	return s.repo.QueryHistoryAlarmByDeviceMrid(c, deviceMridList, page, rows)
}

// QueryHistoryAlarmListByFeederId 根据馈线ID查询历史告警列表
func (s *historyAlarmService) QueryHistoryAlarmListByFeederId(c *gin.Context, feederId, beginTime, endTime string) ([]*t_history_alarm.THistoryAlarm, error) {
	return s.repo.QueryHistoryAlarmListByFeederId(c, feederId, beginTime, endTime)
}

func (s *historyAlarmService) QueryHistoryAlarm(c *gin.Context, page, size int64, startTime, endTime, subregionMrid, feederMrid, stationMrid string) ([]*t_history_alarm.THistoryAlarm, error) {
	return s.repo.QueryHistoryAlarm(c, page, size, startTime, endTime, subregionMrid, feederMrid, stationMrid)
}

// CountByEquipmentMridsAndState 根据设备MRID列表和状态统计告警数量
func (s *historyAlarmService) CountByEquipmentMridsAndState(c *gin.Context, equipmentMrids []string, state int) (int64, error) {
	return s.repo.CountByEquipmentMridsAndState(c, equipmentMrids, state)
}

// PageByEquipmentMridsAndState 根据设备MRID列表和状态分页查询告警
func (s *historyAlarmService) PageByEquipmentMridsAndState(c *gin.Context, equipmentMrids []string, state int, page, rows int64) ([]*t_history_alarm.THistoryAlarm, int64, error) {
	return s.repo.PageByEquipmentMridsAndState(c, equipmentMrids, state, page, rows)
}
