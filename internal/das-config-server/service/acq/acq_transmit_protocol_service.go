package acq

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtransmitprotocol"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
)

type acqTransmitProtocolService struct {
	dasConfigSrv srv_interface.Service
	repo         store.AcqTransmitProtocolRepository
}

func newAcqTransmitProtocolService(srv srv_interface.Service) srv_interface.AcqTransmitProtocolService {
	return &acqTransmitProtocolService{
		dasConfigSrv: srv,
		repo:         srv.AcqStore().AcqTransmitProtocolRepository(),
	}
}

func (a acqTransmitProtocolService) NextId(context *gin.Context) (int, error) {
	res, err := a.repo.NextId(context)
	if res <= 1000 {
		return 1001, err
	} else {
		return res + 1, err
	}
}

func (a acqTransmitProtocolService) Add(context *gin.Context, protocol tacqtransmitprotocol.TTransmitProtocol) (bool, error) {
	if protocol.Id <= 1000 {
		return false, errors.WithCode(code.ErrBusinessCode, "规约ID必须大于1000")
	}
	return a.repo.Add(context, protocol)
}

func (a acqTransmitProtocolService) Update(context *gin.Context, protocol tacqtransmitprotocol.TTransmitProtocol) (bool, error) {
	if protocol.Id <= 1000 {
		return false, errors.WithCode(code.ErrBusinessCode, "规约ID必须大于1000")
	}
	return a.repo.Update(context, protocol)
}

func (a acqTransmitProtocolService) Delete(context *gin.Context, idInt int) (bool, error) {
	if idInt <= 1000 {
		return false, errors.WithCode(code.ErrBusinessCode, "规约ID必须大于1000")
	}
	return a.repo.Delete(context, idInt)
}

func (a acqTransmitProtocolService) BatchDelete(context *gin.Context, listInt []int) (bool, error) {
	return a.repo.BatchDelete(context, listInt)
}

func (a acqTransmitProtocolService) QueryById(context *gin.Context, idInt int) (*tacqtransmitprotocol.TTransmitProtocol, error) {
	return a.repo.QueryById(context, idInt)
}

func (a acqTransmitProtocolService) List(context *gin.Context) ([]*tacqtransmitprotocol.TTransmitProtocol, error) {
	return a.repo.List(context)
}

func (a acqTransmitProtocolService) Page(context *gin.Context, dto acq.AcqPointPageQueryDTO) (common.PageVO, error) {
	res, total, err := a.repo.Page(context, dto)
	return common.PageVO{
		Current: *dto.Page,
		Pages:   total,
		Records: res,
		Size:    *dto.Rows,
		Total:   total,
	}, err
}
