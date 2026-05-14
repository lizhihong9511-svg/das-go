package dataquery

import (
	"context"
	"git.utapp.cn/das-go/internal/das-config-server/api/dataquery_api"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
)

type feederMonitoringService struct {
	dasConfigSrv   srv_interface.Service
	historyService srv_interface.HistoryService
}

func (f feederMonitoringService) RadioAreaList(ctx context.Context, feederMrid string) ([]*dataquery_api.RadioAreaVO, error) {
	//TODO implement me
	panic("implement me")
}

func (f feederMonitoringService) LineOperatingByFeederMrid(ctx context.Context, feederMrid string) (*dataquery_api.LineOperatingVO, error) {
	//TODO implement me
	panic("implement me")
}

func (f feederMonitoringService) AreaOperationByFeederMrid(ctx context.Context, feederMrid string) (*dataquery_api.RadioAreaTotalVO, error) {
	//TODO implement me
	panic("implement me")
}

func (f feederMonitoringService) ElectricityUserByFeederMrid(ctx context.Context, feederMrid string) (*dataquery_api.ElectricityUserVO, error) {
	//TODO implement me
	panic("implement me")
}

// NewFeederMonitoringService 创建服务实例
func NewFeederMonitoringService(dasConfigSrv srv_interface.Service) srv_interface.FeederMonitoringService {
	return &feederMonitoringService{
		dasConfigSrv:   dasConfigSrv,
		historyService: dasConfigSrv.DataQueryService().HistoryService(),
	}
}
