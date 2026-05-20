package acq

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqrtu"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/datasource"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/redis"
	"github.com/gin-gonic/gin"
	"strings"
)

type acqRtuService struct {
	dasConfigSrv srv_interface.Service
	repo         store.AcqRtuRepository
	redisCli     *redis.Redis
}

func newAcqRtuService(srv srv_interface.Service) srv_interface.AcqRtuService {
	redisCli, _ := datasource.GetRedisManager().GetClient("DB4")
	return &acqRtuService{
		dasConfigSrv: srv,
		repo:         srv.AcqStore().AcqRtuRepository(),
		redisCli:     redisCli,
	}
}

func (a acqRtuService) AddRtu(context *gin.Context, dto acq.AddRtuDTO) (bool, error) {
	var rtu tacqrtu.TacqRtu
	rtu.Mrid = dto.Mrid
	rtu.Name = dto.Name
	rtu.Description = &dto.Description
	rtu.Addr = dto.Addr
	rtu.YxCounts = dto.YxCounts
	rtu.YcCounts = dto.YcCounts
	rtu.YkCounts = dto.YkCounts
	rtu.DdCounts = dto.DdCounts
	rtu.FwCounts = dto.FwCounts
	rtu.Master = dto.Master
	rtu.Slave1 = dto.Slave1
	rtu.Slave2 = dto.Slave2
	rtu.Slave3 = dto.Slave3
	rtu.Slave4 = dto.Slave4
	rtu.Slave5 = dto.Slave5
	rtu.Extend = dto.Extend
	rtu.Type = dto.Type
	rtu.ChildRtuFlag = dto.ChildRtuFlag
	rtu.ParentRtu = dto.ParentRtu
	rtu.IdentifyCode = dto.IdentifyCode
	if rtu.ParentRtu != nil && *rtu.ParentRtu != "" {
		rtu.ChildRtuFlag = 1
	}
	res, err := a.repo.AddRtu(context, &rtu)
	if err != nil {
		return false, err
	}
	if res {
		//发布
		_ = a.dasConfigSrv.AcqStore().AcqSysTableRepository().Publish(context, "t_acq_rtu")
	}
	return res, nil
}

func (a acqRtuService) BatchAddRtu(context *gin.Context, rtus []*tacqrtu.TacqRtu) (bool, error) {
	res, err := a.repo.BatchAddRtu(context, rtus)
	if err != nil {
		return false, err
	}
	if res {
		//发布
		_ = a.dasConfigSrv.AcqStore().AcqSysTableRepository().Publish(context, "t_acq_rtu")
	}
	return res, nil
}

func (a acqRtuService) UpdateRtu(context *gin.Context, dto acq.AddRtuDTO) (bool, error) {
	var rtu tacqrtu.TacqRtu
	if dto.Type == nil {
		val := int32(0)
		dto.Type = &val
	}
	rtu.Mrid = dto.Mrid
	rtu.Name = dto.Name
	rtu.Description = &dto.Description
	rtu.Addr = dto.Addr
	rtu.YxCounts = dto.YxCounts
	rtu.YcCounts = dto.YcCounts
	rtu.YkCounts = dto.YkCounts
	rtu.DdCounts = dto.DdCounts
	rtu.FwCounts = dto.FwCounts
	rtu.Master = dto.Master
	rtu.Slave1 = dto.Slave1
	rtu.Slave2 = dto.Slave2
	rtu.Slave3 = dto.Slave3
	rtu.Slave4 = dto.Slave4
	rtu.Slave5 = dto.Slave5
	rtu.Extend = dto.Extend
	rtu.Type = dto.Type
	rtu.ChildRtuFlag = dto.ChildRtuFlag
	rtu.ParentRtu = dto.ParentRtu
	rtu.IdentifyCode = dto.IdentifyCode
	if rtu.ParentRtu != nil && *rtu.ParentRtu != "" {
		rtu.ChildRtuFlag = 1
	}
	res, err := a.repo.UpdateRtu(context, &rtu)
	if err != nil {
		return false, err
	}
	if res {
		//发布
		_ = a.dasConfigSrv.AcqStore().AcqSysTableRepository().Publish(context, "t_acq_rtu")
	}
	return res, nil
}

func (a acqRtuService) CascadeDelete(context *gin.Context, id string) (bool, error) {
	res, err := a.repo.RemoveById(context, id)
	if err != nil {
		return false, err
	}
	if res {
		//级联删除所有acq点
		_, _ = a.dasConfigSrv.AcqService().AcqYxService().CascadeDeleteByRtuId(context, id)
		_, _ = a.dasConfigSrv.AcqService().AcqYcService().CascadeDeleteByRtuId(context, id)
		_, _ = a.dasConfigSrv.AcqService().AcqYkService().CascadeDeleteByRtuId(context, id)
		_, _ = a.dasConfigSrv.AcqService().AcqDdService().CascadeDeleteByRtuId(context, id)
		_, _ = a.dasConfigSrv.AcqService().AcqSetService().CascadeDeleteByRtuId(context, id)
		//发布
		_ = a.dasConfigSrv.AcqStore().AcqSysTableRepository().Publish(context, "t_acq_rtu")
	}
	return res, nil
}

func (a acqRtuService) BatchDelete(context *gin.Context, list []string) (bool, error) {
	if len(list) == 0 {
		return false, nil
	}
	for _, id := range list {
		_, _ = a.CascadeDelete(context, id)
	}
	return true, nil
}

func (a acqRtuService) ListExceptChildren(context *gin.Context, keyword string) ([]*tacqrtu.TacqRtu, error) {
	idList := []int32{1}
	return a.repo.ListExceptChildren(context, idList, keyword)
}

func (a acqRtuService) Count(context *gin.Context) (int64, error) {
	return a.repo.Count(context)
}

func (a acqRtuService) BatchCreateOrUpdate(context *gin.Context, list []tacqrtu.TacqRtu) (bool, error) {
	res, err := a.repo.BatchCreateOrUpdate(context, list)
	if err != nil {
		return false, err
	}
	if res {
		//发布
		_ = a.dasConfigSrv.AcqStore().AcqSysTableRepository().Publish(context, "t_acq_rtu")
	}
	return res, nil
}

func (a acqRtuService) CloneRtu(context *gin.Context, id string) (bool, error) {
	//废弃
	return true, nil
}

func (a acqRtuService) Page(context *gin.Context, dto acq.AcqRTUPageDTO) ([]*tacqrtu.TacqRtu, int64, error) {
	return a.repo.Page(context, dto)
}

func (a acqRtuService) IotRtuList(context *gin.Context) ([]*tacqrtu.TacqRtu, error) {
	return a.repo.ListByType(context, 1)
}

func (a acqRtuService) HasChildrenRtu(context *gin.Context, mrids string) (bool, error) {
	if mrids == "" {
		return false, nil
	}
	//用逗号分割
	mridList := strings.Split(mrids, ",")
	res, err := a.repo.ListByParentIds(context, mridList)
	if err != nil {
		return false, err
	}
	return len(res) > 0, nil
}

func (a acqRtuService) ListByIds(context *gin.Context, mridList []string) ([]*tacqrtu.TacqRtu, error) {
	return a.repo.ListByIds(context, mridList)
}

func (a acqRtuService) ListExcept12(context *gin.Context, keyword string) ([]tacqrtu.TacqRtu, error) {
	var idList []string
	idList = append(idList, "1", "2")
	return a.repo.ListExcept12(context, idList, keyword)
}

func (a acqRtuService) GetRTUGroup(context *gin.Context) ([]*acq.AcqGroupDTO, error) {
	return a.repo.GetRTUGroup(context)
}
