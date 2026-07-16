package scada

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadadd"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
	"strings"
)

type scadaDdService struct {
	repo store.ScadaDdRepository
	srv  srv_interface.Service
}

func NewScadaDdService(srv srv_interface.Service) srv_interface.ScadaDdService {
	return &scadaDdService{
		repo: srv.Store().ScadaDdRepository(),
		srv:  srv,
	}
}

func (s scadaDdService) UpdatePointStation(c *gin.Context, mrid string, station string) (bool, error) {
	return s.repo.UpdatePointStation(c, mrid, station)
}

func (s scadaDdService) Add(context *gin.Context, dd tscadadd.TScadaDd) (bool, error) {
	res, err := s.repo.Add(context, dd)
	if err != nil {
		return false, err
	}
	if res {
		s.srv.BaseScadaService().SetStringSaveOrUpdateTmpRedis(context, dd.Mrid, scada_api.ADD.GetOperation(), scada_api.UPDATE_DD.GetKey(), scada_api.TABLE_DD.GetTableName())
	}
	return res, nil
}

func (s scadaDdService) Update(context *gin.Context, dd tscadadd.TScadaDd) (bool, error) {
	res, err := s.repo.Update(context, dd)
	if err != nil {
		return false, err
	}
	if res {
		acqPoint := acq.AcqPoint{}
		acqPoint.Mrid = dd.Mrid
		acqPoint.Name = dd.Name
		acqPoint.Prefix = *dd.Prefix
		acqPoint.Description = dd.Description
		_, _ = s.srv.AcqService().AcqDdService().UpdateAcqDd(context, acqPoint)
		s.srv.BaseScadaService().SetStringSaveOrUpdateTmpRedis(context, dd.Mrid, scada_api.EDIT.GetOperation(), scada_api.UPDATE_DD.GetKey(), scada_api.TABLE_DD.GetTableName())
	}
	return res, err
}

func (s scadaDdService) Delete(context *gin.Context, mrid string) (bool, error) {
	res, err := s.repo.Delete(context, mrid)
	if err != nil {
		return false, err
	}
	if res {
		ok, err := s.srv.AcqService().AcqDdService().BatchDeleteAcqDd(context, []string{mrid})
		if err != nil || !ok {
			return false, errors.WithCode(code.ErrBusinessCode, "批量修改采集遥信点失败")
		}
		s.srv.BaseScadaService().SetStringDelTmpRedis(context, mrid, scada_api.UPDATE_DD.GetKey(), scada_api.TABLE_DD.GetTableName())
	}
	return res, nil
}
func (s scadaDdService) RemoveBatchByIds(c *gin.Context, list []string) (bool, error) {
	res, err := s.repo.BatchDelete(c, list)
	if err != nil {
		return false, err
	}
	if res {
		s.srv.BaseScadaService().SetDelTmpRedis(c, list, scada_api.UPDATE_DD.GetKey(), scada_api.TABLE_DD.GetTableName())
	}
	return res, nil
}
func (s scadaDdService) BatchDelete(context *gin.Context, mrids string) (bool, error) {
	if mrids == "" {
		return false, errors.WithCode(code.ErrBusinessCode, "id列表为空")
	}
	var idList []string
	idList = strings.Split(mrids, ",")
	res, err := s.repo.BatchDelete(context, idList)
	if err != nil {
		return false, err
	}
	if res {
		//批量删除acq信息
		ok, err := s.srv.AcqService().AcqDdService().BatchDeleteAcqDd(context, idList)
		if err != nil || !ok {
			return false, errors.WithCode(code.ErrBusinessCode, "批量修改采集遥信点失败")
		}
		s.srv.BaseScadaService().SetDelTmpRedis(context, idList, scada_api.UPDATE_DD.GetKey(), scada_api.TABLE_DD.GetTableName())
	}
	return res, nil
}
func (s scadaDdService) Page(context *gin.Context, dto scada_api.ScadaYkPageQueryDTO) ([]*scada_api.DdPageVo, int, error) {
	res := make([]*scada_api.DdPageVo, 0)
	res, total, err := s.repo.Page(context, dto)
	if err != nil {
		return res, 0, err
	}
	return res, total, nil
}
func (s scadaDdService) FindByMrid(context *gin.Context, mrid string) (*scada_api.DdPageVo, error) {
	res, err := s.repo.FindByMrid(context, mrid)
	if err != nil {
		return nil, err
	}
	return res, nil
}
func (s scadaDdService) ListByIds(context *gin.Context, list []string) ([]*tscadadd.TScadaDd, error) {
	return s.repo.ListByIds(context, list)
}
func (s scadaDdService) ListLeftJoin(c *gin.Context, mrid string) ([]string, error) {
	return s.repo.ListLeftJoin(c, mrid)
}
func (s scadaDdService) SaveOrUpdateBatch(c *gin.Context, dds []*tscadadd.TScadaDd) (bool, error) {
	res, err := s.repo.SaveOrUpdateBatch(c, dds)
	if err != nil {
		return false, err
	}
	if res {
		list := make([]string, 0)
		for _, dd := range dds {
			list = append(list, dd.Mrid)
		}
		s.srv.BaseScadaService().SetSaveOrUpdateTmpRedis(c, list, scada_api.ADD.GetOperation(), scada_api.UPDATE_DD.GetKey(), scada_api.TABLE_DD.GetTableName())
	}
	return res, nil
}
