package acq

import "git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"

type acqService struct {
	dasConfigSrv srv_interface.Service
}

func (a acqService) AcqYxService() srv_interface.AcqYxService {
	return newAcqYxService(a.dasConfigSrv)
}

func (a acqService) BaseAcqService() srv_interface.BaseAcqService {
	return newBaseAcqService(a.dasConfigSrv)
}

func NewAcqService(srv srv_interface.Service) srv_interface.AcqService {
	return &acqService{
		dasConfigSrv: srv,
	}
}
