package acq

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqdd"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtransmitdd"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk-acq/tacqtransmitrtu"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
	"sort"
	"strings"
)

type acqTransmitDdService struct {
	dasConfigSrv srv_interface.Service
	repo         store.AcqTransmitDdRepository
}

func newAcqTransmitDdService(srv srv_interface.Service) srv_interface.AcqTransmitDdService {
	return &acqTransmitDdService{
		dasConfigSrv: srv,
		repo:         srv.AcqStore().AcqTransmitDdRepository(),
	}
}
func (a acqTransmitDdService) ExcelIncImport(context *gin.Context, list []acq.TransmitExportVo) (bool, error) {
	var tranmitDdList []*tacqtransmitdd.TAcqTransmitDd
	for _, v := range list {
		var rtu *tacqtransmitrtu.TAcqTransmitRtu
		a.dasConfigSrv.AcqStore().GetGORMDB().Model(&tacqtransmitrtu.TAcqTransmitRtu{}).Where("mrid = ?", v.RtuMrid).Find(&rtu)
		if rtu == nil || rtu.Mrid == "" {
			return false, errors.WithCode(code.ErrBusinessCode, "RTU不存在:"+v.RtuMrid)
		}
		tranmitDdList = append(tranmitDdList, &tacqtransmitdd.TAcqTransmitDd{
			Mrid:    v.Mrid,
			RtuMrid: v.RtuMrid,
			PointNo: v.PointNo,
		})
	}
	res, err := a.repo.BatchInsertOrSave(context, tranmitDdList)
	if res {
		_ = a.dasConfigSrv.AcqStore().AcqSysTableRepository().Publish(context, "t_transmit_dd")
	}
	return res, err
}
func (a acqTransmitDdService) GetExportData(context *gin.Context, list []string) ([]*acq.TransmitExportVo, error) {
	return a.repo.GetExportData(context, list)
}

func (a acqTransmitDdService) SaveTransmitByRtuList(context *gin.Context, dto *acq.AddTransmitPointDTO) (bool, error) {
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
			var acqDdList []*tacqdd.TacqDd
			db := a.dasConfigSrv.AcqStore().GetGORMDB().WithContext(context)
			txSub := db.Model(&tacqtransmitdd.TAcqTransmitDd{}).Select("mrid")
			if dto.TransmitRtuMrid != "" {
				txSub = txSub.Where("rtu_mrid = ?", dto.TransmitRtuMrid)
			}
			query := db.Model(&tacqdd.TacqDd{}).Where("mrid not in (?)", txSub)
			if len(rtuList) > 0 {
				query = query.Where("rtu_mrid in (?)", rtuList)
			}
			// 排序
			query.Order("rtu_mrid, point_no").Find(&acqDdList)
			if acqDdList != nil && len(acqDdList) > 0 {
				var acqTransmitDdList []*tacqtransmitdd.TAcqTransmitDd
				for _, acqDd := range acqDdList {
					maxPointNo++
					acqTransmitDdList = append(acqTransmitDdList, &tacqtransmitdd.TAcqTransmitDd{
						Mrid:    acqDd.Mrid,
						RtuMrid: dto.TransmitRtuMrid,
						PointNo: int32(maxPointNo),
					})
				}
				res, err := a.repo.BatchInsert(context, acqTransmitDdList)
				if !res {
					return false, err
				}
				_ = a.dasConfigSrv.AcqStore().AcqSysTableRepository().Publish(context, "t_transmit_dd")
				return true, nil
			}
		}
	} else {
		// 1. 按 pointNo 升序排序
		sort.Slice(pointList, func(i, j int) bool {
			return pointList[i].PointNo < pointList[j].PointNo
		})
		var acqTransmitDdList []*tacqtransmitdd.TAcqTransmitDd
		for _, point := range pointList {
			maxPointNo++
			acqTransmitDdList = append(acqTransmitDdList, &tacqtransmitdd.TAcqTransmitDd{
				Mrid:    point.Mrid,
				RtuMrid: dto.TransmitRtuMrid,
				PointNo: int32(maxPointNo),
			})
		}
		res, err := a.repo.BatchInsert(context, acqTransmitDdList)
		if !res {
			return false, err
		}
		_ = a.dasConfigSrv.AcqStore().AcqSysTableRepository().Publish(context, "t_transmit_dd")
		return true, nil
	}
	return false, nil
}

func (a acqTransmitDdService) Update(context *gin.Context, t *tacqtransmitdd.TAcqTransmitDd) (bool, error) {
	res, err := a.repo.Update(context, t)
	if res {
		_ = a.dasConfigSrv.AcqStore().AcqSysTableRepository().Publish(context, "t_transmit_dd")
	}
	return res, err
}

func (a acqTransmitDdService) Delete(context *gin.Context, dto *acq.DeleteTransmitByIdDTO) (bool, error) {
	res, err := a.repo.Delete(context, dto)
	if res {
		_ = a.dasConfigSrv.AcqStore().AcqSysTableRepository().Publish(context, "t_transmit_dd")
	}
	return res, err
}

func (a acqTransmitDdService) BatchDelete(context *gin.Context, i *[]acq.DeleteTransmitByIdDTO) (bool, error) {
	for _, dto := range *i {
		res, err := a.repo.Delete(context, &dto)
		if !res {
			return false, err
		}
	}
	_ = a.dasConfigSrv.AcqStore().AcqSysTableRepository().Publish(context, "t_transmit_dd")
	return true, nil
}

func (a acqTransmitDdService) Page(context *gin.Context, dto *acq.TransmitPointPageDTO) (common.PageVO, error) {
	res, total, err := a.repo.Page(context, dto)
	return common.PageVO{
		Current: *dto.Page,
		Pages:   total,
		Records: res,
		Size:    *dto.Rows,
		Total:   total,
	}, err
}
