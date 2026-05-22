package common_config

import (
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
)

type voltageLevelService struct {
	repo store.VoltageLevelRepository
}

func NewVoltageLevelService(srv srv_interface.Service) srv_interface.VoltageLevelService {
	return &voltageLevelService{
		repo: srv.Store().VoltageLevelRepository(),
	}
}
