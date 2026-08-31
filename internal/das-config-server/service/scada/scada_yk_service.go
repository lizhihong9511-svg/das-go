package scada

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqyk"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayk"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
	"strings"
)

type scadaYkService struct {
	repo store.ScadaYkRepository
	srv  srv_interface.Service
}

func NewScadaYkService(srv srv_interface.Service) srv_interface.ScadaYkService {
	return &scadaYkService{
		repo: srv.Store().ScadaYkRepository(),
		srv:  srv,
	}
}

func (s scadaYkService) UpdatePointStation(c *gin.Context, mrid string, station string) (bool, error) {
	res, err := s.repo.UpdatePointStation(c, mrid, station)
	if err != nil {
		return false, err
	}
	return res, err
}

func (s scadaYkService) Add(context *gin.Context, yk tscadayk.TScadaYk) (bool, error) {
	res, err := s.repo.Add(context, yk)
	if err != nil {
		return false, err
	}
	if res {
		s.srv.BaseScadaService().SetStringSaveOrUpdateTmpRedis(context, yk.Mrid, scada_api.ADD.GetOperation(), scada_api.UPDATE_YK.GetKey(), scada_api.TABLE_YK.GetTableName())
	}
	return true, nil
}

func (s scadaYkService) Update(context *gin.Context, yk tscadayk.TScadaYk) (bool, error) {
	res, err := s.repo.Update(context, yk)
	if err != nil {
		return false, err
	}
	if res {
		acqPoint := acq.AcqPoint{}
		acqPoint.Mrid = yk.Mrid
		acqPoint.Name = yk.Name
		acqPoint.Prefix = *yk.Prefix
		acqPoint.Description = yk.Description
		_, _ = s.srv.AcqService().AcqYkService().UpdateAcqYk(context, acqPoint)
		s.srv.BaseScadaService().SetStringSaveOrUpdateTmpRedis(context, yk.Mrid, scada_api.EDIT.GetOperation(), scada_api.UPDATE_YK.GetKey(), scada_api.TABLE_YK.GetTableName())
	}
	return res, err
}

func (s scadaYkService) BatchUpdateDeploy(context *gin.Context, dto scada_api.BatchUpdateYkDTO) (bool, error) {
	// 1 参数校验
	mridList := dto.MridList
	if len(mridList) == 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "id列表为空")
	}

	yk := dto.Yk
	batchMark := dto.BatchUpdateMarkYkDTO
	if yk == nil || batchMark == nil {
		return false, errors.WithCode(code.ErrBusinessCode, "参数不完整")
	}

	// 2 更新采集遥信点前缀
	if batchMark.MarkPrefix {
		var acqPoints []tacqyk.TacqYk
		for _, mrid := range mridList {
			acqPoints = append(acqPoints, tacqyk.TacqYk{
				Mrid:   mrid,
				Prefix: yk.Prefix,
			})
		}
		//批量更新前缀
		ok, err := s.srv.AcqService().AcqYkService().BatchUpdatePrefix(context, acqPoints)
		if err != nil || !ok {
			return false, errors.WithCode(code.ErrBusinessCode, "批量修改采集遥控点失败")
		}
	}

	// 3 批量更新 Yk 主表
	_, err := s.repo.UpdateByMrids(context, dto)
	if err != nil {
		return false, errors.WithCode(code.ErrBusinessCode, "批量修改遥控配置失败")
	}

	// 4 写 Redis 临时配置
	s.srv.BaseScadaService().SetSaveOrUpdateTmpRedis(context, mridList, scada_api.EDIT.GetOperation(), scada_api.UPDATE_YK.GetKey(), scada_api.TABLE_YK.GetTableName())
	return true, nil
}

func (s scadaYkService) Delete(context *gin.Context, mrid string) (bool, error) {
	res, err := s.repo.Delete(context, mrid)
	if err != nil {
		return false, err
	}
	if res {
		s.srv.BaseScadaService().SetStringDelTmpRedis(context, mrid, scada_api.UPDATE_YK.GetKey(), scada_api.TABLE_YK.GetTableName())
	}
	return res, nil
}

func (s scadaYkService) RemoveBatchByIds(context *gin.Context, list []string) (bool, error) {
	res, err := s.repo.BatchDelete(context, list)
	if err != nil {
		return false, err
	}
	if res {
		s.srv.BaseScadaService().SetDelTmpRedis(context, list, scada_api.UPDATE_YK.GetKey(), scada_api.TABLE_YK.GetTableName())
	}
	return res, nil
}
func (s scadaYkService) BatchDelete(context *gin.Context, mrids string) (bool, error) {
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
		s.srv.BaseScadaService().SetDelTmpRedis(context, idList, scada_api.UPDATE_YK.GetKey(), scada_api.TABLE_YK.GetTableName())
	}
	return res, nil
}

func (s scadaYkService) Page(context *gin.Context, dto scada_api.ScadaYkPageQueryDTO) ([]*scada_api.YkPageVO, int, error) {
	res := make([]*scada_api.YkPageVO, 0)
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
			name, prefix := s.getAssociateInfoByTypeAndMrid(context, vo.AssociateMridType, vo.AssociateMrid)
			if name != "" {
				vo.AssociateName = name
			}
			if prefix != "" {
				vo.AssociatePrefix = prefix
			}
		}
	}
	return res, total, nil
}

func (s scadaYkService) getAssociateInfoByTypeAndMrid(context *gin.Context, associateMridType int, associateMrid string) (name, prefix string) {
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

func (s scadaYkService) FindByMrid(context *gin.Context, mrid string) (*scada_api.YkPageVO, error) {
	res, err := s.repo.FindByMrid(context, mrid)
	if err != nil {
		return nil, err
	}
	if res != nil {
		// 处理关联点名称和前缀
		if res.AssociateMrid != "" && res.AssociateMridType != 0 {
			// 根据不同的关联点类型获取对应的名称和前缀
			// 示例：可根据实际需要实现具体的逻辑
			name, prefix := s.getAssociateInfoByTypeAndMrid(context, res.AssociateMridType, res.AssociateMrid)
			if name != "" {
				res.AssociateName = name
			}
			if prefix != "" {
				res.AssociatePrefix = prefix
			}
		}
	}
	return res, nil
}
func (s scadaYkService) GetOffOnAllowDesc(context *gin.Context, offAllow string, onAllow string) (scada_api.YkOffOnAllowVo, error) {
	off := s.getOneAllowDesc(context, true, offAllow)
	on := s.getOneAllowDesc(context, false, onAllow)
	return scada_api.YkOffOnAllowVo{
		OffAllowDesc: off,
		OnAllowDesc:  on,
	}, nil
}

func (s scadaYkService) getOneAllowDesc(context *gin.Context, isOff bool, allow string) string {
	if allow == "" {
		return ""
	}

	onOffStr := "on"
	if isOff {
		onOffStr = "off"
	}

	allowArr := strings.Split(allow, "=")
	if len(allowArr) != 2 {
		log.Info(fmt.Sprintf("%s允许操作条件:%s 格式有误！", onOffStr, allow))
		// 这里应该有日志记录，但Go中我们暂时忽略
		return allow
	}

	mridTypeMridArr := strings.SplitN(allowArr[0], ":", 2)
	var mridType int
	var mrid string
	var value int

	if len(mridTypeMridArr) != 2 {
		log.Info(fmt.Sprintf("%s允许操作条件:%s 格式有误!", onOffStr, allow))
		// 这里应该有日志记录，但Go中我们暂时忽略
		return allow
	}

	// 解析mridType
	_, err := fmt.Sscanf(mridTypeMridArr[0], "%d", &mridType)
	if err != nil {
		log.Info(fmt.Sprintf("%s允许操作条件:%s 格式有误!", onOffStr, allow))
		// 这里应该有日志记录，但Go中我们暂时忽略
		return allow
	}

	mrid = mridTypeMridArr[1]

	// 解析value
	_, err = fmt.Sscanf(allowArr[1], "%d", &value)
	if err != nil {
		log.Info(fmt.Sprintf("%s允许操作条件:%s 格式有误!", onOffStr, allow))
		// 这里应该有日志记录，但Go中我们暂时忽略
		return allow
	}

	// 判断mridType并处理相应的逻辑
	if mridType == scada_api.POINT_YX.GetCode() { // 遥信点
		yx, err := s.srv.ScadaYxService().GetOneById(context, mrid)
		allowDescription := allow
		if err == nil && yx != nil {
			allowDescription = fmt.Sprintf("%s=%d", yx.Description, value)
		}
		return allowDescription
	} else if mridType == scada_api.POINT_LOGICAL.GetCode() { // 逻辑计算点
		// 由于没有计算点服务，这里暂时返回原值
		// todo 添加计算点服务
		// calculation, err := s.srv.CalculationService().GetById(context, mrid)
		// allowDescription := allowExp
		// if err == nil && calculation != nil {
		// 	allowDescription = fmt.Sprintf("%s=%d", calculation.Description, value)
		// }
		// return allowDescription
		return allow
	} else {
		log.Info(fmt.Sprintf("%s允许操作条件:%s 格式有误! 不支持的点类型:%d！", onOffStr, allow, mridType))
		// 这里应该有日志记录，但Go中我们暂时忽略
		return allow
	}
}

func (s scadaYkService) ListLeftJoin(c *gin.Context, mrid string) ([]string, error) {
	return s.repo.ListLeftJoin(c, mrid)
}
func (s scadaYkService) SaveOrUpdateBatch(c *gin.Context, yks []*tscadayk.TScadaYk) (bool, error) {
	res, err := s.repo.SaveOrUpdateBatch(c, yks)
	if err != nil {
		return false, err
	}
	if res {
		list := make([]string, 0)
		for _, yk := range yks {
			list = append(list, yk.Mrid)
		}
		s.srv.BaseScadaService().SetSaveOrUpdateTmpRedis(c, list, scada_api.ADD.GetOperation(), scada_api.UPDATE_YK.GetKey(), scada_api.TABLE_YK.GetTableName())
	}
	return res, err
}
