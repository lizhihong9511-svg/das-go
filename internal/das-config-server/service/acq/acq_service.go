package acq

import "git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"

type acqService struct {
	dasConfigSrv srv_interface.Service
}

func (a acqService) AcqYxService() srv_interface.AcqYxService {
	return newAcqYxService(a.dasConfigSrv)
}
func (a acqService) AcqYcService() srv_interface.AcqYcService {
	return newAcqYcService(a.dasConfigSrv)
}

func (a acqService) AcqYkService() srv_interface.AcqYkService {
	return newAcqYkService(a.dasConfigSrv)
}

func (a acqService) AcqSetService() srv_interface.AcqSetService {
	return newAcqSetService(a.dasConfigSrv)
}
func (a acqService) AcqDdService() srv_interface.AcqDdService {
	return newAcqDdService(a.dasConfigSrv)
}

func (a acqService) AcqRtuService() srv_interface.AcqRtuService {
	return newAcqRtuService(a.dasConfigSrv)
}
func (a acqService) AcqChannelService() srv_interface.AcqChannelService {
	return newAcqChannelService(a.dasConfigSrv)
}
func (a acqService) AcqSysTableService() srv_interface.AcqSysTableService {
	return newAcqSysTableService(a.dasConfigSrv)
}
func (a acqService) AcqProtocolService() srv_interface.AcqProtocolService {
	return newAcqProtocolService(a.dasConfigSrv)
}
func (a acqService) AcqNodeService() srv_interface.AcqNodeService {
	return newAcqNodeService(a.dasConfigSrv)
}

func (a acqService) BaseAcqService() srv_interface.BaseAcqService {
	return newBaseAcqService(a.dasConfigSrv)
}

func (a acqService) AcqTransmitRtuService() srv_interface.AcqTransmitRtuService {
	return newAcqTransmitRtuService(a.dasConfigSrv)
}
func (a acqService) AcqTransmitCchService() srv_interface.AcqTransmitCchService {
	return newAcqTransmitCchService(a.dasConfigSrv)
}
func (a acqService) AcqTransmitProtocolService() srv_interface.AcqTransmitProtocolService {
	return newAcqTransmitProtocolService(a.dasConfigSrv)
}
func (a acqService) AcqTransmitYxService() srv_interface.AcqTransmitYxService {
	return newAcqTransmitYxService(a.dasConfigSrv)
}
func (a acqService) AcqTransmitYcService() srv_interface.AcqTransmitYcService {
	return newAcqTransmitYcService(a.dasConfigSrv)
}
func (a acqService) AcqTransmitYkService() srv_interface.AcqTransmitYkService {
	return newAcqTransmitYkService(a.dasConfigSrv)
}
func (a acqService) AcqTransmitSetService() srv_interface.AcqTransmitSetService {
	return newAcqTransmitSetService(a.dasConfigSrv)
}
func (a acqService) AcqTransmitDdService() srv_interface.AcqTransmitDdService {
	return newAcqTransmitDdService(a.dasConfigSrv)
}

func NewAcqService(srv srv_interface.Service) srv_interface.AcqService {
	return &acqService{
		dasConfigSrv: srv,
	}
}
