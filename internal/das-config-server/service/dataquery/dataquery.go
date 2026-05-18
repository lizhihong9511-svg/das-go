package dataquery

import "git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"

type dataQueryService struct {
	dasConfigSrv srv_interface.Service
}

func (d *dataQueryService) MicroNetworkService() srv_interface.MicroNetworkService {
	return NewMicroNetworkService(d.dasConfigSrv)
}

func (d *dataQueryService) FeederMonitoringService() srv_interface.FeederMonitoringService {
	return NewFeederMonitoringService(d.dasConfigSrv)
}

func (d *dataQueryService) RadioAreaMonitorService() srv_interface.RadioAreaMonitorService {
	return NewRadioAreaMonitorService(d.dasConfigSrv)
}

func (d *dataQueryService) StatisticsService() srv_interface.StatisticsService {
	return NewStatisticsService(d.dasConfigSrv)
}

func (d *dataQueryService) HistoryService() srv_interface.HistoryService {
	return NewHistoryService(d.dasConfigSrv)
}

func (d *dataQueryService) OperationMonitoringService() srv_interface.OperationMonitoringService {
	return NewOperationMonitorService(d.dasConfigSrv)
}

func (d *dataQueryService) RealtimeDataQueryService() srv_interface.RealtimeDataQueryService {
	return newRealTimDataQueryService(d.dasConfigSrv)
}
func (d *dataQueryService) ConventionLoadService() srv_interface.ConventionLoadService {
	return NewConventionLoadService(d.dasConfigSrv)
}
func (d *dataQueryService) ExportDataService() srv_interface.ExportDataService {
	return NewExportDataService(d.dasConfigSrv)
}
func NewDataQueryService(srv srv_interface.Service) srv_interface.DataQueryService {
	return &dataQueryService{
		dasConfigSrv: srv,
	}
}
