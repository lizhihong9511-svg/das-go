package service

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tcalculationyxalarm"
	"git.utapp.cn/das-go/internal/das-config-server/store"
)

type calculationYxAlarmService struct {
	repo store.CalculationYxAlarmRepository
}

func newCalculationYxAlarmService(repo store.CalculationYxAlarmRepository) *calculationYxAlarmService {
	return &calculationYxAlarmService{
		repo: repo,
	}
}

type CalculationYxAlarmService interface {
	SaveOrUpdateBatch(list []*tcalculationyxalarm.TCalculationYxAlarm) (bool, error)
}

func (s *calculationYxAlarmService) SaveOrUpdateBatch(list []*tcalculationyxalarm.TCalculationYxAlarm) (bool, error) {
	return s.repo.SaveOrUpdateBatch(list)
}
