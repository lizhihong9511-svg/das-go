package service

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tcalculation"
	"git.utapp.cn/das-go/internal/das-config-server/store"
)

type calculationService struct {
	repo store.CalculationRepository
}

func newCalculationService(repo store.CalculationRepository) *calculationService {
	return &calculationService{
		repo: repo,
	}
}

type CalculationService interface {
	GetByMrids(set []string) ([]*tcalculation.TCalculation, error)
	SaveOrUpdateBatch(list []*tcalculation.TCalculation) (bool, error)
}

func (s *calculationService) GetByMrids(set []string) ([]*tcalculation.TCalculation, error) {
	return s.repo.GetByMrids(set)
}

func (s *calculationService) SaveOrUpdateBatch(list []*tcalculation.TCalculation) (bool, error) {
	return s.repo.SaveOrUpdateBatch(list)
}
