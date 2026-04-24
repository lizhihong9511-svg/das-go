package dataquery

import "git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"

type dataQueryService struct {
}

func (d *dataQueryService) OperationMonitoringService() srv_interface.OperationMonitoringService {
	//TODO implement me
	panic("implement me")
}

func (d *dataQueryService) RealtimeDataQueryService() srv_interface.RealtimeDataQueryService {
	return newRealTimDataQueryService(d)
}

func NewDataQueryService() srv_interface.DataQueryService {
	return &dataQueryService{}
}
