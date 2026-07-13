package acq

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtransmitdd"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtransmitrtu"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtransmitset"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtransmityc"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtransmityk"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtransmityx"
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
	res, err := a.repo.Delete(context, mrid, master)
	if res {
		a.dasConfigSrv.AcqStore().GetGORMDB().Where("rtu_mrid = ?", mrid).Delete(&tacqtransmityc.TAcqTransmitYc{})
		a.dasConfigSrv.AcqStore().GetGORMDB().Where("rtu_mrid = ?", mrid).Delete(&tacqtransmityx.TAcqTransmitYx{})
		a.dasConfigSrv.AcqStore().GetGORMDB().Where("rtu_mrid = ?", mrid).Delete(&tacqtransmityk.TAcqTransmitYk{})
		a.dasConfigSrv.AcqStore().GetGORMDB().Where("rtu_mrid = ?", mrid).Delete(&tacqtransmitset.TAcqTransmitSet{})
		a.dasConfigSrv.AcqStore().GetGORMDB().Where("rtu_mrid = ?", mrid).Delete(&tacqtransmitdd.TAcqTransmitDd{})
		_ = a.dasConfigSrv.AcqStore().AcqSysTableRepository().Publish(context, "t_transmit_rtu")
		_ = a.dasConfigSrv.AcqStore().AcqSysTableRepository().Publish(context, "t_transmit_yx")
		_ = a.dasConfigSrv.AcqStore().AcqSysTableRepository().Publish(context, "t_transmit_yc")
		_ = a.dasConfigSrv.AcqStore().AcqSysTableRepository().Publish(context, "t_transmit_yk")
		_ = a.dasConfigSrv.AcqStore().AcqSysTableRepository().Publish(context, "t_transmit_set")
		_ = a.dasConfigSrv.AcqStore().AcqSysTableRepository().Publish(context, "t_transmit_dd")
	}
	return res, err
}

func (a acqTransmitRtuService) BatchDelete(context *gin.Context, list []acq.TransmitRtuKeyDTO) (bool, error) {
	//TODO implement me
	for _, v := range list {
		res, err := a.repo.Delete(context, v.Mrid, v.Master)
		if !res {
			return false, err
		}
		a.dasConfigSrv.AcqStore().GetGORMDB().Where("rtu_mrid = ?", v.Mrid).Delete(&tacqtransmityc.TAcqTransmitYc{})
		a.dasConfigSrv.AcqStore().GetGORMDB().Where("rtu_mrid = ?", v.Mrid).Delete(&tacqtransmityx.TAcqTransmitYx{})
		a.dasConfigSrv.AcqStore().GetGORMDB().Where("rtu_mrid = ?", v.Mrid).Delete(&tacqtransmityk.TAcqTransmitYk{})
		a.dasConfigSrv.AcqStore().GetGORMDB().Where("rtu_mrid = ?", v.Mrid).Delete(&tacqtransmitset.TAcqTransmitSet{})
		a.dasConfigSrv.AcqStore().GetGORMDB().Where("rtu_mrid = ?", v.Mrid).Delete(&tacqtransmitdd.TAcqTransmitDd{})
	}
	_ = a.dasConfigSrv.AcqStore().AcqSysTableRepository().Publish(context, "t_transmit_rtu")
	_ = a.dasConfigSrv.AcqStore().AcqSysTableRepository().Publish(context, "t_transmit_yx")
	_ = a.dasConfigSrv.AcqStore().AcqSysTableRepository().Publish(context, "t_transmit_yc")
	_ = a.dasConfigSrv.AcqStore().AcqSysTableRepository().Publish(context, "t_transmit_yk")
	_ = a.dasConfigSrv.AcqStore().AcqSysTableRepository().Publish(context, "t_transmit_set")
	_ = a.dasConfigSrv.AcqStore().AcqSysTableRepository().Publish(context, "t_transmit_dd")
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
