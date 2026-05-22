package common_config

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasevoltagebase"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
)

type voltageBaseService struct {
	repo store.VoltageBaseRepository
}

func NewVoltageBaseService(srv srv_interface.Service) srv_interface.VoltageBaseService {
	return &voltageBaseService{
		repo: srv.Store().VoltageBaseRepository(),
	}
}

func (v voltageBaseService) List(context *gin.Context) ([]*tbasevoltagebase.TBaseVoltageBase, error) {
	return v.repo.List(context)
}
