package service

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tcalculationycalarm"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
)

type calculationYcAlarmService struct {
	repo store.CalculationYcAlarmRepository
}

func newCalculationYcAlarmService(srv srv_interface.Service) *calculationYcAlarmService {
	return &calculationYcAlarmService{
		repo: srv.Store().CalculationYcAlarmRepository(),
	}
}

func (s *calculationYcAlarmService) SaveOrUpdateBatch(list []*tcalculationycalarm.TCalculationYcAlarm) (bool, error) {
	return s.repo.SaveOrUpdateBatch(list)
}
