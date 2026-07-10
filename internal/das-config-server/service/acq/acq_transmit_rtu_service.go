package acq

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtransmitrtu"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
)

type acqTransmitRtuService struct {
	dasConfigSrv srv_interface.Service
	repo         store.AcqTransmitRtuRepository
}

func newAcqTransmitRtuService(srv srv_interface.Service) srv_interface.AcqTransmitRtuService {
	return &acqTransmitRtuService{
		dasConfigSrv: srv,
		repo:         srv.AcqStore().AcqTransmitRtuRepository(),
	}
}

func (a acqTransmitRtuService) Add(context *gin.Context, rtu tacqtransmitrtu.TAcqTransmitRtu) (bool, error) {
	res, err := a.repo.Add(context, rtu)
	if err != nil {
		return false, err
	}
	if res {
		_ = a.dasConfigSrv.AcqStore().AcqSysTableRepository().Publish(context, "t_transmit_rtu")
	}
	return true, nil
}

func (a acqTransmitRtuService) Update(context *gin.Context, dto acq.UpdateTransmitRtuDTO) (bool, error) {
	res, err := a.repo.Update(context, dto)
	if err != nil {
		return false, err
	}
	if res {
		_ = a.dasConfigSrv.AcqStore().AcqSysTableRepository().Publish(context, "t_transmit_rtu")
	}
	return true, nil
}

func (a acqTransmitRtuService) Delete(context *gin.Context, mrid string, master string) (bool, error) {
	//todo
	return true, nil
}

func (a acqTransmitRtuService) BatchDelete(context *gin.Context, list []acq.TransmitRtuKeyDTO) (bool, error) {
	//TODO implement me
	return true, nil
}

func (a acqTransmitRtuService) List(context *gin.Context) ([]*tacqtransmitrtu.TAcqTransmitRtu, error) {
	return a.repo.List(context)
}

func (a acqTransmitRtuService) Count(context *gin.Context) (int64, error) {
	return a.repo.Count(context)
}

func (a acqTransmitRtuService) Page(context *gin.Context, dto acq.AcqRTUPageDTO) (common.PageVO, error) {
	res, total, err := a.repo.Page(context, dto)
	if err != nil {
		return common.PageVO{}, err
	}
	return common.PageVO{
		Current: *dto.Page,
		Pages:   total,
		Records: res,
		Size:    *dto.Rows,
		Total:   total,
	}, nil
}
