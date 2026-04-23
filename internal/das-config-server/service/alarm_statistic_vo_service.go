package service

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/alarm_statistic"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
)

type alarmStatisticVOService struct {
	repo store.AlarmStatisticVORepository
}

func newAlarmStatisticVOService(srv srv_interface.Service) srv_interface.AlarmStatisticVOService {
	return &alarmStatisticVOService{
		repo: srv.Store().AlarmStatisticVORepository(),
	}
}

// AlarmStatistic 查询告警统计数据
func (s *alarmStatisticVOService) AlarmStatistic(c *gin.Context) (*alarm_statistic.AlarmStatisticVO, error) {
	return s.repo.AlarmStatistic(c)
}

// AlarmStatisticQuery 根据条件查询告警统计数据
func (s *alarmStatisticVOService) AlarmStatisticQuery(c *gin.Context, subregionMrid string, stationMrid string, feederMrid string, radioAreaMrid string, startTime int64, endTime int64) (*alarm_statistic.AlarmStatisticVO, error) {
	return s.repo.AlarmStatisticQuery(c, subregionMrid, stationMrid, feederMrid, radioAreaMrid, startTime, endTime)
}
