package service

import (
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
)

type iotLedgerService struct {
	srv srv_interface.Service
}

func newIotLedgerService(srv srv_interface.Service) srv_interface.IotLedgerService {
	return &iotLedgerService{
		srv: srv,
	}
}
