package service

import (
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/equipment_info"
	"git.utapp.cn/das-go/internal/das-config-server/api/frequent_alarm"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_frequent_alarm"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
)

type frequentAlarmService struct {
	repo         store.FrequentAlarmRepository
	equipmentApi srv_interface.EquipmentInfoApi
}

func newFrequentAlarmService(srv srv_interface.Service) srv_interface.FrequentAlarmService {
	return &frequentAlarmService{
		repo:         srv.Store().FrequentAlarmRepository(),
		equipmentApi: srv.EquipmentInfoApi(),
	}
}

// PageFrequentAlarm 分页查询频繁告警
func (s *frequentAlarmService) PageFrequentAlarm(c *gin.Context, query *api.FrequentAlarmQuery) (*frequent_alarm.PageResult, error) {
	result, err := s.repo.PageFrequentAlarm(c, query)
	if err != nil {
		return nil, err
	}

	// 收集厂站ID和馈线ID
	substationIds := make(map[string]bool)
	lineIds := make(map[string]bool)
	for _, record := range result.Records {
		if record.SubstationId != "" {
			substationIds[record.SubstationId] = true
		}
		if record.LineId != "" {
			lineIds[record.LineId] = true
		}
	}

	// 转换为切片
	var substationIdList []string
	for id := range substationIds {
		substationIdList = append(substationIdList, id)
	}

	var lineIdList []string
	for id := range lineIds {
		lineIdList = append(lineIdList, id)
	}

	// 获取馈线和厂站信息
	var feederMap map[string]string
	if len(lineIdList) > 0 {
		feederQuery := &equipment_info.FeederQuery{FeederIds: lineIdList}
		feederMap, err = s.equipmentApi.GetFeederInfos(feederQuery)
		if err != nil {
			feederMap = make(map[string]string) // 如果获取失败，使用空map
		}
	} else {
		feederMap = make(map[string]string)
	}

	var stationMap map[string]string
	if len(substationIdList) > 0 {
		stationQuery := &equipment_info.StationQuery{StationIds: substationIdList}
		stationMap, err = s.equipmentApi.GetStationInfos(stationQuery)
		if err != nil {
			stationMap = make(map[string]string) // 如果获取失败，使用空map
		}
	} else {
		stationMap = make(map[string]string)
	}

	// 更新记录中的馈线名称和厂站名称
	for i := range result.Records {
		record := &result.Records[i]
		if record.LineId != "" {
			if name, exists := feederMap[record.LineId]; exists {
				record.LineName = name
			}
		}
		if record.SubstationId != "" {
			if name, exists := stationMap[record.SubstationId]; exists {
				record.SubstationName = name
			}
		}
	}

	return result, nil
}

// RestoreAlarm 根据ID列表恢复告警
func (s *frequentAlarmService) RestoreAlarm(c *gin.Context, ids []string) (bool, error) {
	if len(ids) == 0 {
		return false, nil
	}

	// 验证告警是否存在
	alarms, err := s.repo.GetFrequentAlarmsByIds(c, ids)
	if err != nil {
		return false, err
	}

	if len(alarms) == 0 {
		return false, nil
	}

	// 调用仓储层恢复告警
	return s.repo.RestoreAlarm(c, ids)
}

// GetById 根据ID获取频繁告警
// 对应Java: getById
func (s *frequentAlarmService) GetById(c *gin.Context, id int64) (*t_frequent_alarm.TFrequentAlarm, error) {
	if id == 0 {
		return nil, nil
	}
	return s.repo.GetById(c, id)
}

// SaveOrUpdate 保存或更新频繁告警
// 对应Java: saveOrUpdate
func (s *frequentAlarmService) SaveOrUpdate(c *gin.Context, alarm *t_frequent_alarm.TFrequentAlarm) (bool, error) {
	if alarm == nil {
		return false, nil
	}
	return s.repo.SaveOrUpdate(c, alarm)
}

// UpdateById 根据ID更新频繁告警
// 对应Java: updateById
func (s *frequentAlarmService) UpdateById(c *gin.Context, alarm *t_frequent_alarm.TFrequentAlarm) (bool, error) {
	if alarm == nil {
		return false, nil
	}
	if alarm.Id == 0 {
		return false, nil
	}
	return s.repo.UpdateById(c, alarm)
}
