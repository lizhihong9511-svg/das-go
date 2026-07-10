package acq

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtransmitchannel"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtransmitrtu"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
)

type acqTransmitCchService struct {
	dasConfigSrv srv_interface.Service
	repo         store.AcqTransmitCchRepository
}

func newAcqTransmitCchService(srv srv_interface.Service) srv_interface.AcqTransmitCchService {
	return &acqTransmitCchService{
		dasConfigSrv: srv,
		repo:         srv.AcqStore().AcqTransmitCchRepository(),
	}
}

func (a acqTransmitCchService) Add(context *gin.Context, channel tacqtransmitchannel.TTransmitCch) (bool, error) {
	cchName := channel.Name
	if cchName == "" {
		return false, errors.WithCode(code.ErrBusinessCode, "通道名称不能为空")
	}
	var count int64
	a.dasConfigSrv.AcqStore().GetGORMDB().Model(&tacqtransmitchannel.TTransmitCch{}).Where("name = ?", cchName).Count(&count)
	if count > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "通道名称重复")
	}
	var cchCount int64
	a.dasConfigSrv.AcqStore().GetGORMDB().Model(&tacqtransmitchannel.TTransmitCch{}).Where("node_mrid != ?", channel.NodeMrid).Where("local_ip = ?", channel.LocalIp).
		Where("local_port = ?", channel.LocalPort).Where("type = ?", channel.Type).Count(&cchCount)
	if cchCount > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "通道配置已存在")
	}
	res, err := a.repo.Add(context, channel)
	if err != nil {
		return false, err
	}
	if res {
		_ = a.dasConfigSrv.AcqStore().AcqSysTableRepository().Publish(context, "t_transmit_cch")
	}
	return res, nil
}

func (a acqTransmitCchService) Update(context *gin.Context, channel tacqtransmitchannel.TTransmitCch) (bool, error) {
	var count int64
	a.dasConfigSrv.AcqStore().GetGORMDB().Model(&tacqtransmitchannel.TTransmitCch{}).Where("nmrid != ?", channel.Mrid).Where("name = ?", channel.Name).Count(&count)
	if count > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "通道名称重复")
	}
	var cchCount int64
	a.dasConfigSrv.AcqStore().GetGORMDB().Model(&tacqtransmitchannel.TTransmitCch{}).Where("node_mrid != ?", channel.NodeMrid).Where("local_ip = ?", channel.LocalIp).
		Where("local_port = ?", channel.LocalPort).Where("type = ?", channel.Type).Where("mrid != ?", channel.Mrid).Count(&cchCount)
	if cchCount > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "通道配置已存在")
	}
	res, err := a.repo.Update(context, channel)
	if err != nil {
		return false, err
	}
	if res {
		_ = a.dasConfigSrv.AcqStore().AcqSysTableRepository().Publish(context, "t_transmit_cch")
	}
	return res, nil
}

func (a acqTransmitCchService) Delete(context *gin.Context, id string) (bool, error) {
	var count int64
	a.dasConfigSrv.AcqStore().GetGORMDB().Model(&tacqtransmitrtu.TAcqTransmitRtu{}).Where("master = ?", id).Count(&count)
	if count > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "删除失败:此通道已关联RTU")
	}
	res, err := a.repo.Delete(context, id)
	if err != nil {
		return false, err
	}
	if res {
		_ = a.dasConfigSrv.AcqStore().AcqSysTableRepository().Publish(context, "t_transmit_cch")
	}
	return res, nil
}

func (a acqTransmitCchService) BatchDelete(context *gin.Context, list []string) (bool, error) {
	var count int64
	a.dasConfigSrv.AcqStore().GetGORMDB().Model(&tacqtransmitrtu.TAcqTransmitRtu{}).Where("master in (?)", list).Count(&count)
	if count > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "删除失败:此通道已关联RTU")
	}
	res, err := a.repo.BatchDelete(context, list)
	if err != nil {
		return false, err
	}
	if res {
		_ = a.dasConfigSrv.AcqStore().AcqSysTableRepository().Publish(context, "t_transmit_cch")
	}
	return res, nil
}

func (a acqTransmitCchService) FindByMrid(context *gin.Context, mrid string) (*tacqtransmitchannel.TTransmitCch, error) {
	return a.repo.FindByMrid(context, mrid)
}

func (a acqTransmitCchService) ListChannelView(context *gin.Context) ([]*acq.ChannelExcelVO, error) {
	res, err := a.repo.ListChannelView(context)
	if err != nil {
		return nil, err
	}
	for _, v := range res {
		switch v.Type {
		case 0:
			v.TypeName = "TCP客户端"
			break
		case 1:
			v.TypeName = "TCP服务端"
			break
		case 2:
			v.TypeName = "UDP"
			break
		case 3:
			v.TypeName = "串口"
			break
		default:
			v.TypeName = "未知"
		}
	}
	return res, nil
}

func (a acqTransmitCchService) Count(context *gin.Context) (int64, error) {
	return a.repo.Count(context)
}

func (a acqTransmitCchService) UnConnectList(context *gin.Context, transmitRtuMrid string, keyword string) ([]*tacqtransmitchannel.TTransmitCch, error) {
	return a.repo.UnConnectList(context, transmitRtuMrid, keyword)
}

func (a acqTransmitCchService) Page(context *gin.Context, dto acq.AcqCchPageDTO) (common.PageVO, error) {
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
