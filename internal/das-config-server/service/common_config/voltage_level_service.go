package common_config

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasevoltagelevel"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
)

type voltageLevelService struct {
	repo store.VoltageLevelRepository
}

func NewVoltageLevelService(srv srv_interface.Service) srv_interface.VoltageLevelService {
	return &voltageLevelService{
		repo: srv.Store().VoltageLevelRepository(),
	}
}

func (v voltageLevelService) ListVoltageLevel(c *gin.Context, mrid string, base *int64, name string) ([]*tbasevoltagelevel.TBaseVoltageLevel, error) {
	return v.repo.ListVoltageLevel(c, mrid, base, name)
}
