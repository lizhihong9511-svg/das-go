package scada

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqset"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadaset"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
	"strings"
)

type scadaSetService struct {
	repo store.ScadaSetRepository
	srv  srv_interface.Service
}

func NewScadaSetService(srv srv_interface.Service) srv_interface.ScadaSetService {
	return &scadaSetService{
		repo: srv.Store().ScadaSetRepository(),
		srv:  srv,
	}
}

func (s scadaSetService) UpdatePointStation(c *gin.Context, mrid string, station string) (bool, error) {
	return s.repo.UpdatePointStation(c, mrid, station)
}

func (s scadaSetService) Add(context *gin.Context, set tscadaset.TScadaSet) (bool, error) {
	res, err := s.repo.Add(context, set)
	if err != nil {
		return false, err
	}
	if res {
		s.srv.BaseScadaService().SetStringSaveOrUpdateTmpRedis(context, set.Mrid, scada_api.ADD.GetOperation(), scada_api.UPDATE_SET.GetKey(), scada_api.TABLE_SET.GetTableName())
	}
	return res, nil
}

func (s scadaSetService) Update(context *gin.Context, set tscadaset.TScadaSet) (bool, error) {
	res, err := s.repo.Update(context, set)
	if err != nil {
		return false, err
	}
	if res {
		acqPoint := acq.AcqPoint{}
		acqPoint.Mrid = set.Mrid
		acqPoint.Name = set.Name
		acqPoint.Prefix = *set.Prefix
		acqPoint.Description = set.Description
		_, _ = s.srv.AcqService().AcqSetService().UpdateAcqSet(context, acqPoint)
		s.srv.BaseScadaService().SetStringSaveOrUpdateTmpRedis(context, set.Mrid, scada_api.EDIT.GetOperation(), scada_api.UPDATE_SET.GetKey(), scada_api.TABLE_SET.GetTableName())
	}
	return res, err
}

func (s scadaSetService) BatchUpdateDeploy(context *gin.Context, dto scada_api.BatchUpdateSetDTO) (bool, error) {
	// 1 参数校验
	mridList := dto.MridList
	if len(mridList) == 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "id列表为空")
	}

	set := dto.Set
	batchMark := dto.BatchUpdateMarkSetDto
	if set == nil || batchMark == nil {
		return false, errors.WithCode(code.ErrBusinessCode, "参数不完整")
	}

	// 2 更新采集遥信点前缀
	if batchMark.MarkPrefix {
		var acqPoints []tacqset.TacqSet
		for _, mrid := range mridList {
			acqPoints = append(acqPoints, tacqset.TacqSet{
				Mrid:   mrid,
				Prefix: set.Prefix,
			})
		}
		//批量更新前缀
		ok, err := s.srv.AcqService().AcqSetService().BatchUpdatePrefix(context, acqPoints)
		if err != nil || !ok {
			return false, errors.WithCode(code.ErrBusinessCode, "批量修改采集遥信点失败")
		}
	}

	// 3 批量更新 Yx 主表
	_, err := s.repo.UpdateByMrids(context, dto)
	if err != nil {
		return false, errors.WithCode(code.ErrBusinessCode, "批量修改遥信配置失败")
	}

	// 4 写 Redis 临时配置
	s.srv.BaseScadaService().SetSaveOrUpdateTmpRedis(context, mridList, scada_api.EDIT.GetOperation(), scada_api.UPDATE_SET.GetKey(), scada_api.TABLE_SET.GetTableName())
	return true, nil
}

func (s scadaSetService) Delete(context *gin.Context, mrid string) (bool, error) {
	res, err := s.repo.Delete(context, mrid)
	if err != nil {
		return false, err
	}
	if res {
		ok, err := s.srv.AcqService().AcqSetService().BatchDeleteAcqSet(context, []string{mrid})
		if err != nil || !ok {
			return false, errors.WithCode(code.ErrBusinessCode, "批量修改采集遥信点失败")
		}
		s.srv.BaseScadaService().SetStringDelTmpRedis(context, mrid, scada_api.UPDATE_SET.GetKey(), scada_api.TABLE_SET.GetTableName())
	}
	return res, nil
}

func (s scadaSetService) RemoveBatchByIds(c *gin.Context, list []string) (bool, error) {
	res, err := s.repo.BatchDelete(c, list)
	if err != nil {
		return false, err
	}
	if res {
		s.srv.BaseScadaService().SetDelTmpRedis(c, list, scada_api.UPDATE_SET.GetKey(), scada_api.TABLE_SET.GetTableName())
	}
	return res, nil
}

func (s scadaSetService) BatchDelete(context *gin.Context, mrids string) (bool, error) {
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
		ok, err := s.srv.AcqService().AcqSetService().BatchDeleteAcqSet(context, idList)
		if err != nil || !ok {
			return false, errors.WithCode(code.ErrBusinessCode, "批量修改采集遥信点失败")
		}
		s.srv.BaseScadaService().SetDelTmpRedis(context, idList, scada_api.UPDATE_SET.GetKey(), scada_api.TABLE_SET.GetTableName())
	}
	return res, nil
}

func (s scadaSetService) Page(context *gin.Context, dto scada_api.ScadaYkPageQueryDTO) ([]*scada_api.SetPageVo, int, error) {
	res := make([]*scada_api.SetPageVo, 0)
	res, total, err := s.repo.Page(context, dto)
	if err != nil {
		return res, 0, err
	}
	// 处理关联点名称和前缀
	for _, vo := range res {
		// 根据关联点类型获取相关信息
		// 注意：这里需要根据实际的业务逻辑实现，因为不确定PointStrategyFactory的具体实现
		// 以下是一个示例实现，需要根据实际情况调整
		if vo.AssociateMrid != "" && vo.AssociateMridType != 0 {
			// 根据不同的关联点类型获取对应的名称和前缀
			// 示例：可根据实际需要实现具体的逻辑
			name, _ := s.getAssociateInfoByTypeAndMrid(context, vo.AssociateMridType, vo.AssociateMrid)
			if name != "" {
				vo.AssociateName = name
			}
		}
	}
	return res, total, nil
}

func (s scadaSetService) getAssociateInfoByTypeAndMrid(context *gin.Context, associateMridType int, associateMrid string) (name, prefix string) {
	switch associateMridType {
	case 1: //类型1是遥信点
		// 获取遥测点名称和前缀
		yc, err := s.srv.ScadaYxService().GetOneById(context, associateMrid)
		if err == nil && yc != nil {
			name = yc.Name
			prefix = yc.Prefix
		}
	case 2: //类型2是遥测点
		// 获取遥信点名称和前缀
		yx, err := s.srv.ScadaYcService().GetOneById(context, associateMrid)
		if err == nil && yx != nil {
			name = yx.Name
			prefix = yx.Prefix
		}
	// 添加更多类型处理...
	case 6:
		clc, err := s.srv.CalculationService().GetOneById(context, associateMrid)
		if err == nil && clc != nil {
			name = clc.Name
		}
	}

	return name, prefix
}
func (s scadaSetService) FindByMrid(context *gin.Context, mrid string) (*scada_api.SetPageVo, error) {
	res, err := s.repo.FindByMrid(context, mrid)
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (s scadaSetService) ListLeftJoin(c *gin.Context, mrid string) ([]string, error) {
	return s.repo.ListLeftJoin(c, mrid)
}
func (s scadaSetService) SaveOrUpdateBatch(c *gin.Context, sets []*tscadaset.TScadaSet) (bool, error) {
	res, err := s.repo.SaveOrUpdateBatch(c, sets)
	if err != nil {
		return false, err
	}
	if res {
		list := make([]string, 0)
		for _, set := range sets {
			list = append(list, set.Mrid)
		}
		s.srv.BaseScadaService().SetSaveOrUpdateTmpRedis(c, list, scada_api.ADD.GetOperation(), scada_api.UPDATE_SET.GetKey(), scada_api.TABLE_SET.GetTableName())
	}
	return res, nil
}
