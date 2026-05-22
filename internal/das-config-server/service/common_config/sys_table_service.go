package common_config

import (
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqsystable"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
)

type sysTableConfigService struct {
	repo store.SysTableRepository
}

func NewSysTableConfigService(srv srv_interface.Service) srv_interface.SysTableConfigService {
	return &sysTableConfigService{
		repo: srv.Store().SysTableRepository(),
	}
}

func (s sysTableConfigService) Release(c *gin.Context) (bool, error) {
	return s.repo.Release(c)
}

func (s sysTableConfigService) AssignRelease(c *gin.Context, dto acq.UpdateSysTableDTO) (bool, error) {
	return s.repo.AssignRelease(c, dto.TableNames)
}

func (s sysTableConfigService) Page(c *gin.Context, dto api.PageQueryDTO) ([]*tacqsystable.TSysTable, int, error) {
	return s.repo.Page(c, dto)
}
