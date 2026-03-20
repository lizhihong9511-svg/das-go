package service

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tcalculationycalarm"
	"git.utapp.cn/das-go/internal/das-config-server/store"
)

type calculationYcAlarmService struct {
	repo store.CalculationYcAlarmRepository
}

func newCalculationYcAlarmService(repo store.CalculationYcAlarmRepository) *calculationYcAlarmService {
	return &calculationYcAlarmService{
		repo: repo,
	}
}

type CalculationYcAlarmService interface {
	SaveOrUpdateBatch(list []*tcalculationycalarm.TCalculationYcAlarm) (bool, error)
}

func (s *calculationYcAlarmService) SaveOrUpdateBatch(list []*tcalculationycalarm.TCalculationYcAlarm) (bool, error) {
	return s.repo.SaveOrUpdateBatch(list)
}
