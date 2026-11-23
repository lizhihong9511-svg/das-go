package acq

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtransmitrtu"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtransmityk"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqyk"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
	"sort"
	"strings"
)

type acqTransmitYkService struct {
	dasConfigSrv srv_interface.Service
	repo         store.AcqTransmitYkRepository
}

func newAcqTransmitYkService(srv srv_interface.Service) srv_interface.AcqTransmitYkService {
	return &acqTransmitYkService{
		dasConfigSrv: srv,
		repo:         srv.AcqStore().AcqTransmitYkRepository(),
	}
}

func (a acqTransmitYkService) ExcelIncImport(context *gin.Context, list []acq.TransmitExportVo) (bool, error) {
	var tranmitYkList []*tacqtransmityk.TAcqTransmitYk
	for _, v := range list {
		var rtu *tacqtransmitrtu.TAcqTransmitRtu
		a.dasConfigSrv.AcqStore().GetGORMDB().Model(&tacqtransmitrtu.TAcqTransmitRtu{}).Where("mrid = ?", v.RtuMrid).Find(&rtu)
		if rtu == nil || rtu.Mrid == "" {
			return false, errors.WithCode(code.ErrBusinessCode, "RTU不存在:"+v.RtuMrid)
		}
		tranmitYkList = append(tranmitYkList, &tacqtransmityk.TAcqTransmitYk{
			Mrid:    v.Mrid,
			RtuMrid: v.RtuMrid,
			PointNo: v.PointNo,
		})
	}
	res, err := a.repo.BatchInsertOrSave(context, tranmitYkList)
	if res {
		_ = a.dasConfigSrv.AcqStore().AcqSysTableRepository().Publish(context, "t_transmit_yk")
	}
	return res, err
}

func (a acqTransmitYkService) GetExportData(context *gin.Context, list []string) ([]*acq.TransmitExportVo, error) {
	return a.repo.GetExportData(context, list)
}

func (a acqTransmitYkService) SaveTransmitByRtuList(context *gin.Context, dto *acq.AddTransmitPointDTO) (bool, error) {
	if dto == nil {
		return false, nil
	}
	maxPointNo, _ := a.repo.GetMaxPointNoByRtuId(context, dto.TransmitRtuMrid)
	var rtuMrids = dto.RtuMrid
	if rtuMrids != "" {
		// 删除所有空白字符
		rtuMrids = strings.Map(func(r rune) rune {
			if r == ' ' || r == '\t' || r == '\n' || r == '\r' {
				return -1
			}
			return r
		}, rtuMrids)
		// 中文逗号替换为英文逗号
		rtuMrids = strings.ReplaceAll(rtuMrids, "，", ",")
	}
	rtuList := strings.Split(rtuMrids, ",")
	pointList := dto.AddPointDTOList
	if len(pointList) == 0 {
		if len(rtuList) != 0 {
			var acqYkList []*tacqyk.TacqYk
			db := a.dasConfigSrv.AcqStore().GetGORMDB().WithContext(context)
			txSub := db.Model(&tacqtransmityk.TAcqTransmitYk{}).Select("mrid")
			if dto.TransmitRtuMrid != "" {
				txSub = txSub.Where("rtu_mrid = ?", dto.TransmitRtuMrid)
			}
			query := db.Model(&tacqyk.TacqYk{}).Where("mrid not in (?)", txSub)
			if len(rtuList) > 0 {
				query = query.Where("rtu_mrid in (?)", rtuList)
			}
			// 排序
			query.Order("rtu_mrid, point_no").Find(&acqYkList)
			if acqYkList != nil && len(acqYkList) > 0 {
				var acqTransmitYkList []*tacqtransmityk.TAcqTransmitYk
				for _, acqYk := range acqYkList {
					maxPointNo++
					acqTransmitYkList = append(acqTransmitYkList, &tacqtransmityk.TAcqTransmitYk{
						Mrid:    acqYk.Mrid,
						RtuMrid: dto.TransmitRtuMrid,
						PointNo: int32(maxPointNo),
					})
				}
				res, err := a.repo.BatchInsert(context, acqTransmitYkList)
				if !res {
					return false, err
				}
				_ = a.dasConfigSrv.AcqStore().AcqSysTableRepository().Publish(context, "t_transmit_yk")
				return true, nil
			}
		}
	} else {
		// 1. 按 pointNo 升序排序
		sort.Slice(pointList, func(i, j int) bool {
			return pointList[i].PointNo < pointList[j].PointNo
		})
		var acqTransmitYkList []*tacqtransmityk.TAcqTransmitYk
		for _, point := range pointList {
			maxPointNo++
			acqTransmitYkList = append(acqTransmitYkList, &tacqtransmityk.TAcqTransmitYk{
				Mrid:    point.Mrid,
				RtuMrid: dto.TransmitRtuMrid,
				PointNo: int32(maxPointNo),
			})
		}
		res, err := a.repo.BatchInsert(context, acqTransmitYkList)
		if !res {
			return false, err
		}
		_ = a.dasConfigSrv.AcqStore().AcqSysTableRepository().Publish(context, "t_transmit_yk")
		return true, nil
	}
	return false, nil
}

func (a acqTransmitYkService) Update(context *gin.Context, t *tacqtransmityk.TAcqTransmitYk) (bool, error) {
	res, err := a.repo.Update(context, t)
	if res {
		_ = a.dasConfigSrv.AcqStore().AcqSysTableRepository().Publish(context, "t_transmit_yk")
	}
	return res, err
}

func (a acqTransmitYkService) Delete(context *gin.Context, dto *acq.DeleteTransmitByIdDTO) (bool, error) {
	res, err := a.repo.Delete(context, dto)
	if res {
		_ = a.dasConfigSrv.AcqStore().AcqSysTableRepository().Publish(context, "t_transmit_yk")
	}
	return res, err
}

func (a acqTransmitYkService) BatchDelete(context *gin.Context, i *[]acq.DeleteTransmitByIdDTO) (bool, error) {
	for _, dto := range *i {
		res, err := a.repo.Delete(context, &dto)
		if !res {
			return false, err
		}
	}
	_ = a.dasConfigSrv.AcqStore().AcqSysTableRepository().Publish(context, "t_transmit_yk")
	return true, nil
}

func (a acqTransmitYkService) Page(context *gin.Context, dto *acq.TransmitPointPageDTO) (common.PageVO, error) {
	res, total, err := a.repo.Page(context, dto)
	return common.PageVO{
		Current: *dto.Page,
		Pages:   total,
		Records: res,
		Size:    *dto.Rows,
		Total:   total,
	}, err
}
