package service

import (
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_basic_alarm"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
)

type basicAlarmService struct {
	repository store.BasicAlarmRepository
}

func NewBasicAlarmService(srv srv_interface.Service) srv_interface.BasicAlarmService {
	return &basicAlarmService{
		repository: srv.Store().BasicAlarmRepository(),
	}
}

// GetById 根据ID获取基础告警
func (s *basicAlarmService) GetById(c *gin.Context, id string) (*t_basic_alarm.TBasicAlarm, error) {
	return s.repository.GetById(c, id)
}

// GetOne 获取单个基础告警
func (s *basicAlarmService) GetOne(c *gin.Context, condition map[string]interface{}) (*t_basic_alarm.TBasicAlarm, error) {
	return s.repository.GetOne(c, condition)
}

// Save 保存基础告警
func (s *basicAlarmService) Save(c *gin.Context, basicAlarm *t_basic_alarm.TBasicAlarm) (bool, error) {
	return s.repository.Save(c, basicAlarm)
}

// Update 更新基础告警
func (s *basicAlarmService) Update(c *gin.Context, basicAlarm *t_basic_alarm.TBasicAlarm) (bool, error) {
	return s.repository.Update(c, basicAlarm)
}

// SaveOrUpdate 保存或更新基础告警
func (s *basicAlarmService) SaveOrUpdate(c *gin.Context, basicAlarm *t_basic_alarm.TBasicAlarm) (bool, error) {
	return s.repository.SaveOrUpdate(c, basicAlarm)
}

// Page 分页查询基础告警
func (s *basicAlarmService) Page(c *gin.Context, pageNum, pageSize int, stationMrid, subregionMrid, radioAreaMrid, feederMrid *string, operationType, alarmState *int, keyword *string) ([]*t_basic_alarm.TBasicAlarm, int64, error) {
	return s.repository.Page(c, pageNum, pageSize, stationMrid, subregionMrid, radioAreaMrid, feederMrid, operationType, alarmState, keyword)
}

// CountType 统计不同类型的基础告警
func (s *basicAlarmService) CountType(c *gin.Context, stationMrid, subregionMrid, radioAreaMrid, feederMrid *string, operationType, alarmState *int, keyword *string) (*api.TBasicAlarmDTO, error) {
	return s.repository.CountType(c, stationMrid, subregionMrid, radioAreaMrid, feederMrid, operationType, alarmState, keyword)
}

// BasicAlarmInfo 获取基础告警信息
func (s *basicAlarmService) BasicAlarmInfo(c *gin.Context, pageNum, pageSize int, stationMrid, subregionMrid, radioAreaMrid, feederMrid *string, operationType, alarmState *int, keyword *string) (*api.TBasicAlarmDTO, error) {
	// 处理参数，如果是-1或空字符串则转换为nil
	if operationType != nil && *operationType == -1 {
		operationType = nil
	}
	if alarmState != nil && *alarmState == -1 {
		alarmState = nil
	}
	if keyword != nil && *keyword == "" {
		keyword = nil
	}

	// 分页查询基础告警
	basicAlarms, _, err := s.repository.Page(c, pageNum, pageSize, stationMrid, subregionMrid, radioAreaMrid, feederMrid, operationType, alarmState, keyword)
	if err != nil {
		return nil, err
	}

	// 统计不同类型的基础告警
	countResult, err := s.repository.CountType(c, stationMrid, subregionMrid, radioAreaMrid, feederMrid, operationType, alarmState, keyword)
	if err != nil {
		return nil, err
	}

	// 设置基础告警列表和总数
	countResult.BasicAlarmList = basicAlarms
	listTotal := len(basicAlarms)
	countResult.ListTotal = &listTotal

	return countResult, nil
}
