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
func (s *service) ForecastDataService() srv_interface.ForecastDataService {
	return newForecastDataService(s)
}

// ForecastAccuracyService 返回预测准确率服务实例。
func (s *service) ForecastAccuracyService() srv_interface.ForecastAccuracyService {
	return newForecastAccuracyService(s)
}

// WeatherDataService 返回气象数据服务实例（按 96 点 + 月分表）。
func (s *service) WeatherDataService() srv_interface.WeatherDataService {
	return newWeatherDataService(s)
}

// HistoryRealDataService 返回历史实时数据服务实例（单表，手动维护为主）。
func (s *service) HistoryRealDataService() srv_interface.HistoryRealDataService {
	return newHistoryRealDataService(s)
}

// ColdStartModelService 返回冷启动模型参数服务实例（光伏 + 负荷同表）。
func (s *service) ColdStartModelService() srv_interface.ColdStartModelService {
	return newColdStartModelService(s)
}
