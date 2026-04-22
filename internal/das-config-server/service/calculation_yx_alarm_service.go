package service

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tcalculationyxalarm"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
)

type calculationYxAlarmService struct {
	repo store.CalculationYxAlarmRepository
}

func newCalculationYxAlarmService(srv srv_interface.Service) *calculationYxAlarmService {
	return &calculationYxAlarmService{
		repo: srv.Store().CalculationYxAlarmRepository(),
	}
}

func (s *calculationYxAlarmService) SaveOrUpdateBatch(list []*tcalculationyxalarm.TCalculationYxAlarm) (bool, error) {
	return s.repo.SaveOrUpdateBatch(list)
}
