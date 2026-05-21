package acq

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqprotocol"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
	"strconv"
)

type acqProtocolService struct {
	dasConfigSrv srv_interface.Service
	repo         store.AcqProtocolRepository
}

func newAcqProtocolService(srv srv_interface.Service) srv_interface.AcqProtocolService {
	return &acqProtocolService{
		dasConfigSrv: srv,
		repo:         srv.AcqStore().AcqProtocolRepository(),
	}
}

func (s acqProtocolService) NextId(context *gin.Context) (int32, error) {
	return s.repo.NextId(context)
}

func (s acqProtocolService) Add(context *gin.Context, protocol *tacqprotocol.TacqProtocol) (bool, error) {
	if protocol == nil {
		return false, nil
	}
	if protocol.Id <= 1000 {
		log.Info("规约ID必须大于1000!")
		return false, nil
	}
	return s.repo.Add(context, protocol)
}

func (s acqProtocolService) Update(context *gin.Context, protocol *tacqprotocol.TacqProtocol) (bool, error) {
	if protocol == nil {
		return false, nil
	}
	if protocol.Id <= 1000 {
		log.Info("规约ID必须大于1000!")
		return false, nil
	}
	return s.repo.Update(context, protocol)
}

func (s acqProtocolService) Delete(context *gin.Context, id int32) (bool, error) {
	if id <= 1000 {
		log.Info("规约ID必须大于1000!")
		return false, nil
	}
	return s.repo.Delete(context, id)
}

func (s acqProtocolService) BatchDelete(context *gin.Context, list []string) (bool, error) {
	if list == nil || len(list) == 0 {
		return false, nil
	}
	for _, id := range list {
		idInt, _ := strconv.ParseInt(id, 10, 64)
		_, _ = s.Delete(context, int32(idInt))
	}
	return true, nil
}

func (s acqProtocolService) QueryById(context *gin.Context, id int32) (*tacqprotocol.TacqProtocol, error) {
	return s.repo.QueryById(context, id)
}

func (s acqProtocolService) List(context *gin.Context) ([]*tacqprotocol.TacqProtocol, error) {
	return s.repo.List(context)
}

func (s acqProtocolService) Page(context *gin.Context, dto acq.AcqCchPageDTO) ([]*tacqprotocol.TacqProtocol, int64, error) {
	return s.repo.Page(context, dto)
}
