package service

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/basicAlarm"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/t_basic_alarm"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
	_ "strings"
)

type basicAlarmService struct {
	repo store.BasicAlarmRepository
}

func (s *basicAlarmService) Add(c *gin.Context, t *t_basic_alarm.TBasicAlarm) (bool, error) {
	//TODO implement me
	panic("implement me")
}

func (s *basicAlarmService) Update(c *gin.Context, t *t_basic_alarm.TBasicAlarm) (bool, error) {
	//TODO implement me
	panic("implement me")
}

func (s *basicAlarmService) Delete(c *gin.Context, mrid string) (bool, error) {
	//TODO implement me
	panic("implement me")
}

func (s *basicAlarmService) BatchDelete(c *gin.Context, mrids []string) (bool, error) {
	//TODO implement me
	panic("implement me")
}

func (s *basicAlarmService) List(c *gin.Context, name string, aliasName string) ([]*t_basic_alarm.TBasicAlarm, error) {
	//TODO implement me
	panic("implement me")
}

func newBasicAlarmService(srv srv_interface.Service) srv_interface.BasicAlarmService {
	return &basicAlarmService{
		repo: srv.Store().BasicAlarmRepository(),
	}
}

func (s *basicAlarmService) Page(context *gin.Context, req basicAlarm.BasicAlarmReqPage) ([]*t_basic_alarm.TBasicAlarm, int64, error) {
	res, total, err := s.repo.Page(context, req)
	if err != nil {
		return []*t_basic_alarm.TBasicAlarm{}, 0, err
	}
	return res, total, nil
}
