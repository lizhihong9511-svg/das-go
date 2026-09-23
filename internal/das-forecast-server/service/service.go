package service

import (
	"git.utapp.cn/das-go/internal/das-forecast-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-forecast-server/store"
	"git.utapp.cn/das-go/internal/das-forecast-server/store/database"
)

type service struct {
	store store.Factory
}

func NewService() *service {
	storeIns, _ := database.GetRDSFactory()
	return &service{store: storeIns}
}

func (s *service) Store() store.Factory {
	return s.store
}

func (s *service) ForecastModelService() srv_interface.ForecastModelService {
	return newForecastModelService(s)
}
