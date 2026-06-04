package service

import (
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
)

type graphConfigService struct {
	srv srv_interface.Service
}

func newGraphConfigService(srv srv_interface.Service) srv_interface.GraphConfigService {
	return &graphConfigService{
		srv: srv,
	}
}
