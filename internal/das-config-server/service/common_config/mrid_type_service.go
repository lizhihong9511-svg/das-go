package common_config

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasemridtype"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
)

type mridTypeService struct {
	repo store.MridTypeRepository
}

func NewMridTypeService(srv srv_interface.Service) srv_interface.MridTypeService {
	return &mridTypeService{
		repo: srv.Store().MridTypeRepository(),
	}
}

func (m mridTypeService) List(context *gin.Context) ([]*tbasemridtype.TBaseMridType, error) {
	res, err := m.repo.List(context)
	if err != nil {
		return make([]*tbasemridtype.TBaseMridType, 0), err
	}
	return res, nil
}
