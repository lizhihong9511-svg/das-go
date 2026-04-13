package service

import (
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_ring_alarm"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
)

type RingAlarmService interface {
	// Page 根据条件分页查询合环告警
	Page(c *gin.Context, subregionMrid, stationMrid, feederMrid, keyword, startTime, endTime string, page int64, rows int64) ([]*t_ring_alarm.TRingAlarm, int64, error)
}

type ringAlarmService struct {
	repo           store.RingAlarmRepository
	stationService StationService
}

func newRingAlarmService(repo store.RingAlarmRepository, stationService StationService) RingAlarmService {
	return &ringAlarmService{
		repo:           repo,
		stationService: stationService,
	}
}

// Page 根据条件分页查询合环告警
// 对应Java方法: public Page<RingAlarm> page(Page<?> page, String subregionMrid, String stationMrid, String feederMrid, String keyword, String startTime, String endTime)
func (s *ringAlarmService) Page(c *gin.Context, subregionMrid, stationMrid, feederMrid, keyword, startTime, endTime string, page, rows int64) ([]*t_ring_alarm.TRingAlarm, int64, error) {
	// 如果传入了子区域ID，则查询该子区域下的所有厂站
	var stationMridList []string
	if subregionMrid != "" {
		stations, _, err := s.stationService.List(c, subregionMrid, 0, "")
		if err == nil && len(stations) > 0 {
			for _, station := range stations {
				stationMridList = append(stationMridList, station.Mrid)
			}
		}
	}

	// 将时间字符串转换为毫秒时间戳
	var startTimeStamp, endTimeStamp int64
	if startTime != "" {
		// 去除首尾空格
		startTime = strings.TrimSpace(startTime)
		// 验证时间格式是否为 yyyy-MM-dd HH:mm:ss
		if t, err := time.ParseInLocation("2006-01-02 15:04:05", startTime, time.Local); err == nil {
			// 转换为毫秒时间戳
			startTimeStamp = t.UnixMilli()
		}
	}
	if endTime != "" {
		// 去除首尾空格
		endTime = strings.TrimSpace(endTime)
		// 验证时间格式是否为 yyyy-MM-dd HH:mm:ss
		if t, err := time.ParseInLocation("2006-01-02 15:04:05", endTime, time.Local); err == nil {
			// 转换为毫秒时间戳
			endTimeStamp = t.UnixMilli()
		}
	}

	// 调用repository进行分页查询
	return s.repo.Page(c, stationMridList, stationMrid, feederMrid, keyword, startTimeStamp, endTimeStamp, page, rows)
}
