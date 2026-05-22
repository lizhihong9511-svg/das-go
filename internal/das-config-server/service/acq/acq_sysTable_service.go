package acq

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqsystable"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
)

type acqSysTableService struct {
	dasConfigSrv srv_interface.Service
	repo         store.AcqSysTableRepository
}

func newAcqSysTableService(srv srv_interface.Service) srv_interface.AcqSysTableService {
	return &acqSysTableService{
		dasConfigSrv: srv,
		repo:         srv.AcqStore().AcqSysTableRepository(),
	}
}

func (a acqSysTableService) Publish(context *gin.Context) (bool, error) {
	return a.repo.PublishAll(context)
}

func (a acqSysTableService) Page(context *gin.Context, dto acq.AcqCchPageDTO) ([]*tacqsystable.TSysTable, int64, error) {
	return a.repo.Page(context, dto)
}

func (a acqSysTableService) AssignRelease(context *gin.Context, dto acq.UpdateSysTableDTO) (bool, error) {
	return a.repo.AssignRelease(context, dto.TableNames)
}
