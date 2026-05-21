package acq

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqnode"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
)

type acqNodeService struct {
	dasConfigSrv srv_interface.Service
	repo         store.AcqNodeRepository
}

func newAcqNodeService(srv srv_interface.Service) srv_interface.AcqNodeService {
	return &acqNodeService{
		dasConfigSrv: srv,
		repo:         srv.AcqStore().AcqNodeRepository(),
	}
}

func (a acqNodeService) BatchCreateOrUpdate(context *gin.Context, list []tacqnode.TacqNode) (bool, error) {
	return a.repo.BatchCreateOrUpdate(context, list)
}

func (a acqNodeService) Add(context *gin.Context, node tacqnode.TacqNode) (bool, error) {
	return a.repo.Add(context, node)
}

func (a acqNodeService) Update(context *gin.Context, node tacqnode.TacqNode) (bool, error) {
	return a.repo.Update(context, node)
}

func (a acqNodeService) Delete(context *gin.Context, id string) (bool, error) {
	return a.repo.Delete(context, id)
}

func (a acqNodeService) BatchDelete(context *gin.Context, list []string) (bool, error) {
	return a.repo.BatchDelete(context, list)
}

func (a acqNodeService) List(context *gin.Context) ([]*tacqnode.TacqNode, error) {
	return a.repo.List(context)
}

func (a acqNodeService) Page(context *gin.Context, dto acq.AcqPointPageQueryDTO) ([]*tacqnode.TacqNode, int64, error) {
	return a.repo.Page(context, dto)
}
