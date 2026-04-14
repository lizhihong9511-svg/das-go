package service

import (
	"encoding/json"
	"strings"
	"time"

	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_ring_alarm"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
)

type RingAlarmService interface {
	// Page 根据条件分页查询合环告警
	Page(c *gin.Context, subregionMrid, stationMrid, feederMrid, keyword, startTime, endTime string, page int64, rows int64) ([]*t_ring_alarm.TRingAlarm, int64, error)
	// HandleMQTTMessage 处理合环告警MQTT消息
	HandleMQTTMessage(payload string) error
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

// HandleMQTTMessage 处理合环告警MQTT消息
// 对应Java方法: @Transactional public void handleMessage(String payload)
func (s *ringAlarmService) HandleMQTTMessage(payload string) error {
	// 1. 验证payload是否为空
	if strings.TrimSpace(payload) == "" {
		log.Warn("收到的MQ消息为空")
		return nil
	}

	// 2. 验证是否为JSON格式
	if !json.Valid([]byte(payload)) {
		log.Warnf("收到的MQ消息不是JSON字符串, payload: %s", payload)
		return nil
	}

	// 3. 解析JSON数据
	var ringAlarmInfo api.RingAlarmMQTTMessage
	if err := json.Unmarshal([]byte(payload), &ringAlarmInfo); err != nil {
		log.Errorf("解析合环告警MQTT消息失败: %v, payload: %s", err, payload)
		return err
	}

	// 4. 验证数据完整性：必须有至少两个站点信息
	if len(ringAlarmInfo.ItemDTOList) < 2 {
		log.Infof("不在两条母线之间，信息不完整！payload: %s", payload)
		return nil
	}

	// 5. 准备入库数据
	ringAlarm := &t_ring_alarm.TRingAlarm{
		Message:       payload,
		DateTime:      ringAlarmInfo.DateTime,
		GraphId:       ringAlarmInfo.GraphIds,
		EquipmentMrid: ringAlarmInfo.ClosedSwitchDTO.ID,
		EquipmentName: ringAlarmInfo.ClosedSwitchDTO.Name,
	}

	// 获取第一个站点信息
	stationOne := ringAlarmInfo.ItemDTOList[0]
	ringAlarm.StationOneMrid = stationOne.SubstationNodeDTO.ID
	ringAlarm.StationOneName = stationOne.SubstationNodeDTO.Name
	ringAlarm.FeederOneMrid = stationOne.FeederDTO.ID
	ringAlarm.FeederOneName = stationOne.FeederDTO.Name

	// 获取第二个站点信息
	stationTwo := ringAlarmInfo.ItemDTOList[1]
	ringAlarm.StationTwoMrid = stationTwo.SubstationNodeDTO.ID
	ringAlarm.StationTwoName = stationTwo.SubstationNodeDTO.Name
	ringAlarm.FeederTwoMrid = stationTwo.FeederDTO.ID
	ringAlarm.FeederTwoName = stationTwo.FeederDTO.Name

	// 6. 将时间字符串转换为毫秒时间戳
	if ringAlarmInfo.DateTime != "" {
		dateTime := strings.TrimSpace(ringAlarmInfo.DateTime)
		if t, err := time.ParseInLocation("2006-01-02 15:04:05", dateTime, time.Local); err == nil {
			ringAlarm.DateTimeStamp = t.UnixMilli()
		} else {
			log.Warnf("时间格式转换失败: %s, 错误: %v", dateTime, err)
		}
	}

	// 7. 保存数据（使用事务）
	ctx := gin.Context{}
	if err := s.repo.Create(&ctx, ringAlarm); err != nil {
		log.Errorf("保存合环告警信息失败: %v, payload: %s", err, payload)
		return err
	}

	log.Infof("成功保存合环告警信息: 设备=%s, 站点1=%s, 站点2=%s",
		ringAlarm.EquipmentName, ringAlarm.StationOneName, ringAlarm.StationTwoName)
	return nil
}
