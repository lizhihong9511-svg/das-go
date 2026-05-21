package acq

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqcch"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"github.com/gin-gonic/gin"
)

type acqChannelService struct {
	dasConfigSrv srv_interface.Service
	repo         store.AcqCchRepository
	redisCli     *redis.Redis
}

func newAcqChannelService(srv srv_interface.Service) srv_interface.AcqChannelService {
	redisCli, _ := datasource.GetRedisManager().GetClient("DB4")
	return &acqChannelService{
		dasConfigSrv: srv,
		repo:         srv.AcqStore().AcqCchRepository(),
		redisCli:     redisCli,
	}
}

func (s acqChannelService) Add(context *gin.Context, channel tacqcch.TacqCch) (bool, error) {
	res, err := s.repo.Add(context, channel)
	if err != nil {
		return false, err
	}
	if res {
		//发布
		_ = s.dasConfigSrv.AcqStore().AcqSysTableRepository().Publish(context, "t_acq_cch")
	}
	return res, err
}

func (s acqChannelService) Update(context *gin.Context, channel tacqcch.TacqCch) (bool, error) {
	res, err := s.repo.Update(context, channel)
	if err != nil {
		return false, err
	}
	if res {
		//发布
		_ = s.dasConfigSrv.AcqStore().AcqSysTableRepository().Publish(context, "t_acq_cch")
	}
	return res, err
}

func (s acqChannelService) Delete(context *gin.Context, id string) (bool, error) {
	count, _ := s.dasConfigSrv.AcqStore().AcqRtuRepository().CountByMaster(context, id)
	if count > 0 {
		log.Info("此通道已关联RTU，不允许删除")
		return false, nil
	}
	res, err := s.repo.Delete(context, id)
	if res {
		//发布
		_ = s.dasConfigSrv.AcqStore().AcqSysTableRepository().Publish(context, "t_acq_cch")
	}
	return res, err
}

func (s acqChannelService) BatchDelete(context *gin.Context, list []string) (bool, error) {
	if len(list) == 0 {
		return false, nil
	}
	for _, id := range list {
		_, _ = s.repo.Delete(context, id)
	}
	return true, nil
}

func (s acqChannelService) ListChannelView(context *gin.Context) ([]*acq.ChannelExcelVo, error) {
	res, err := s.repo.ListChannelView(context)
	if err != nil {
		return nil, err
	}
	return res, err
}

func (s acqChannelService) Count(context *gin.Context) (int64, error) {
	return s.repo.Count(context)
}

func (s acqChannelService) Page(context *gin.Context, dto acq.AcqCchPageDTO) ([]*acq.ChannelPageVo, int64, error) {
	res, total, err := s.repo.Page(context, dto)
	if err != nil {
		return []*acq.ChannelPageVo{}, 0, err
	}
	return res, total, err
}

func (s acqChannelService) BatchCreateOrUpdate(context *gin.Context, list []tacqcch.TacqCch) (bool, error) {
	return s.repo.BatchCreateOrUpdate(context, list)
}

func (s acqChannelService) ListByIds(context *gin.Context, mrid []string) ([]*tacqcch.TacqCch, error) {
	return s.repo.ListByIds(context, mrid)
}
