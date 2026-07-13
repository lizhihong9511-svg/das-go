package scada

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadaycalarm"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
	"strings"
)

type scadaYcAlarmService struct {
	repo store.ScadaYcAlarmRepository
	srv  srv_interface.Service
}

func NewScadaYcAlarmService(srv srv_interface.Service) srv_interface.ScadaYcAlarmService {
	return &scadaYcAlarmService{
		repo: srv.Store().ScadaYcAlarmRepository(),
		srv:  srv,
	}
}

func (s *scadaYcAlarmService) BatchDeleteByList(c *gin.Context, list []string) (bool, error) {
	res, err := s.repo.BatchDelete(c, list)
	if err != nil {
		return false, err
	}
	if res {
		s.srv.BaseScadaService().SetAlarmTmpRedis(c, list, scada_api.DEL.GetOperation(), scada_api.YC_ALARM_UPDATE.GetKey(), scada_api.TABLE_YC_ALARM.GetTableName())
	}
	return res, nil
}

func (s *scadaYcAlarmService) Add(context *gin.Context, alarm tscadaycalarm.TScadaYcAlarm) (bool, error) {
	res, err := s.repo.Add(context, alarm)
	if err != nil {
		return false, err
	}
	if res {
		list := make([]string, 0)
		list = append(list, alarm.Mrid)
		s.srv.BaseScadaService().SetAlarmTmpRedis(context, list, scada_api.ADD.GetOperation(), scada_api.YC_ALARM_UPDATE.GetKey(), scada_api.TABLE_YC_ALARM.GetTableName())
	}
	return res, nil
}

func (s *scadaYcAlarmService) Update(context *gin.Context, alarm tscadaycalarm.TScadaYcAlarm) (bool, error) {
	res, err := s.repo.Update(context, alarm)
	if err != nil {
		return false, err
	}
	if res {
		list := make([]string, 0)
		list = append(list, alarm.Mrid)
		s.srv.BaseScadaService().SetAlarmTmpRedis(context, list, scada_api.EDIT.GetOperation(), scada_api.YC_ALARM_UPDATE.GetKey(), scada_api.TABLE_YC_ALARM.GetTableName())
	}
	return res, nil
}

func (s *scadaYcAlarmService) Delete(context *gin.Context, mrid string) (bool, error) {
	res, err := s.repo.Delete(context, mrid)
	if err != nil {
		return false, err
	}
	if res {
		s.srv.BaseScadaService().SetAlarmTmpRedis(context, []string{mrid}, scada_api.DEL.GetOperation(), scada_api.YC_ALARM_UPDATE.GetKey(), scada_api.TABLE_YC_ALARM.GetTableName())
	}
	return res, nil
}

func (s *scadaYcAlarmService) BatchDelete(context *gin.Context, mrids string) (bool, error) {
	if mrids == "" {
		return false, errors.New("id列表为空")
	}
	mridList := strings.Split(mrids, ",")
	res, err := s.repo.BatchDelete(context, mridList)
	if err != nil {
		return false, err
	}
	if res {
		s.srv.BaseScadaService().SetAlarmTmpRedis(context, mridList, scada_api.DEL.GetOperation(), scada_api.YC_ALARM_UPDATE.GetKey(), scada_api.TABLE_YC_ALARM.GetTableName())
	}
	return res, nil
}

func (s *scadaYcAlarmService) GetById(context *gin.Context, mrid string) (*tscadaycalarm.TScadaYcAlarm, error) {
	res, err := s.repo.GetById(context, mrid)
	if err != nil {
		return &tscadaycalarm.TScadaYcAlarm{}, err
	}
	return res, nil
}
