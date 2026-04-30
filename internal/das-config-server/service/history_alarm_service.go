package service

import (
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_history_alarm"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
)

type historyAlarmService struct {
	repo store.HistoryAlarmRepository
}

func newHistoryAlarmService(srv srv_interface.Service) srv_interface.HistoryAlarmService {
	return &historyAlarmService{
		repo: srv.Store().HistoryAlarmRepository(),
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

// GetHistoryAlarm 根据条件查询历史告警

// GetHistoryAlarmByCondition 根据条件查询告警历史记录,告警分析页面专用
func (s *historyAlarmService) GetHistoryAlarmByCondition(c *gin.Context, historyAlarmCondition *api.HistoryAlarmCondition) ([]*t_history_alarm.THistoryAlarm, int64, error) {
	return s.repo.GetHistoryAlarmByCondition(c, historyAlarmCondition)
}

// GetHistoryAlarmByIds 根据id列表查询历史告警记录
func (s *historyAlarmService) GetHistoryAlarmByIds(c *gin.Context, ids []string, page, size int) ([]*t_history_alarm.THistoryAlarm, int64, error) {
	return s.repo.GetHistoryAlarmByIds(c, ids, page, size)
}

// GetHistoryAlarmByMrids 根据条件查询告警历史记录,统计告警明细页面专用
func (s *historyAlarmService) GetHistoryAlarmByMrids(c *gin.Context, statisticsDetailRealAlarmVO *api.StatisticsDetailRealAlarmVO, page, size int) ([]*t_history_alarm.THistoryAlarm, int64, error) {
	return s.repo.GetHistoryAlarmByMrids(c, statisticsDetailRealAlarmVO, page, size)
}

// GetStatistisc 根据统计点的mrid查询统计告警明细记录,C端要获取统计明细专用
func (s *historyAlarmService) GetStatistisc(c *gin.Context, detailDto *api.StatisticsDetailDto) ([]*api.HistoryAlarmVO, int64, error) {
	return s.repo.GetStatistisc(c, detailDto)
}

// QueryHistoryAlarmPage 分页查询历史告警-配网
func (s *historyAlarmService) QueryHistoryAlarmPage(c *gin.Context, alarmRequest *api.AlarmRequest) ([]*api.HistoryAlarmVO, int64, error) {
	return s.repo.QueryHistoryAlarmPage(c, alarmRequest)
}

// GetAlarmByPowerId 根据电源ID获取告警信息
func (s *historyAlarmService) GetAlarmByPowerId(c *gin.Context, pageIndex, pageSize int, id string) ([]*api.HistoryAlarmVO, int64, error) {
	return s.repo.GetAlarmByPowerId(c, pageIndex, pageSize, id)
}

// ConfirmAlarm 告警确认
func (s *historyAlarmService) ConfirmAlarm(c *gin.Context, alarmConfirmVO *api.AlarmConfirmVO) (bool, error) {
	return s.repo.ConfirmAlarm(c, alarmConfirmVO)
}

// GetRealTimeAlarmByMridList 用户侧设备实时告警列表
func (s *historyAlarmService) GetRealTimeAlarmByMridList(c *gin.Context, mridList []string) ([]*t_history_alarm.THistoryAlarm, error) {
	return s.repo.GetRealTimeAlarmByMridList(c, mridList)
}

// QueryHistoryAlarmByDeviceMridEx 根据设备MRID列表分页查询历史告警(重载方法)
func (s *historyAlarmService) QueryHistoryAlarmByDeviceMridEx(c *gin.Context, objectPage interface{}, deviceMridList []string) ([]*t_history_alarm.THistoryAlarm, int64, error) {
	return s.repo.QueryHistoryAlarmByDeviceMridEx(c, objectPage, deviceMridList)
}
