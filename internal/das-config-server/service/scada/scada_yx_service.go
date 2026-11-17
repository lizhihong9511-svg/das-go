package scada

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayx"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayxalarm"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
	"strings"
)

type scadaYxService struct {
	repo store.ScadaYxRepository
	srv  srv_interface.Service
}

func NewScadaYxService(srv srv_interface.Service) srv_interface.ScadaYxService {
	return &scadaYxService{
		repo: srv.Store().ScadaYxRepository(),
		srv:  srv,
	}
}
func (s *scadaYxService) BatchUpdate(c *gin.Context, attr scada_api.BatchUpdateYcAttr) (bool, error) {
	mrids := attr.MridList
	if len(mrids) == 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "id列表为空")
	}
	shouldUpdate := false
	if attr.EquipmentMridIsModified || attr.SavePeriodIsModified || attr.SourceTypeIsModified || attr.TypeIsModified || attr.UnitIsModified {
		shouldUpdate = true
	}
	if !shouldUpdate {
		return false, errors.WithCode(code.ErrBusinessCode, "没有需要更新的字段")
	}
	updates := make(map[string]interface{})
	if attr.EquipmentMridIsModified {
		updates["equipment_mrid"] = attr.EquipmentMrid
	}
	if attr.TypeIsModified {
		updates["type"] = attr.Type
	}
	result := s.srv.Store().GetGORMDB().WithContext(c).Model(&tscadayx.TScadaYx{}).Where("mrid in ?", mrids).Updates(updates)
	if result.Error != nil {
		return false, errors.WithCode(code.ErrBusinessCode, result.Error.Error())
	}
	s.srv.BaseScadaService().SetSaveOrUpdateTmpRedis(c, mrids, scada_api.EDIT.GetOperation(), scada_api.UPDATE_YX.GetKey(), scada_api.TABLE_YX.GetTableName())
	return true, nil
}
func (s *scadaYxService) UpdatePointStation(c *gin.Context, mrid string, station string) (bool, error) {
	res, err := s.repo.UpdatePointStation(c, mrid, station)
	if err != nil {
		return false, err
	}
	return res, err
}

func (s *scadaYxService) RemoveBatchByIds(c *gin.Context, list []string) (bool, error) {
	res, err := s.repo.RemoveBatchByIds(c, list)
	if err != nil {
		return false, err
	}
	if res {
		s.srv.BaseScadaService().SetDelTmpRedis(c, list, scada_api.UPDATE_YX.GetKey(), scada_api.TABLE_YX.GetTableName())
	}
	return res, err
}

func (s *scadaYxService) Add(context *gin.Context, yx tscadayx.TScadaYx) (bool, error) {
	res, err := s.repo.Add(context, yx)
	if err != nil {
		return false, err
	}
	if res {
		s.srv.BaseScadaService().SetStringSaveOrUpdateTmpRedis(context, yx.Mrid, scada_api.ADD.GetOperation(), scada_api.UPDATE_YX.GetKey(), scada_api.TABLE_YX.GetTableName())
	}
	return res, err
}

func (s *scadaYxService) Update(context *gin.Context, yx tscadayx.TScadaYx) (bool, error) {
	res, err := s.repo.Update(context, yx)
	if err != nil {
		return false, err
	}
	if res {
		acqPoint := acq.AcqPoint{}
		acqPoint.Mrid = yx.Mrid
		acqPoint.Name = yx.Name
		acqPoint.Prefix = yx.Prefix
		acqPoint.Description = yx.Description
		_, _ = s.srv.AcqService().AcqYxService().UpdateAcqYx(context, acqPoint)
		s.srv.BaseScadaService().SetStringSaveOrUpdateTmpRedis(context, yx.Mrid, scada_api.EDIT.GetOperation(), scada_api.UPDATE_YX.GetKey(), scada_api.TABLE_YX.GetTableName())
	}
	return res, err
}

func (s *scadaYxService) BatchUpdateDeploy(context *gin.Context, yxdto scada_api.BatchUpdateYXDTO) (bool, error) {
	// 1 参数校验
	mridList := yxdto.MridList
	if len(mridList) == 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "id列表为空")
	}

	yx := yxdto.Yx
	batchMark := yxdto.BatchUpdateMarkYXDTO
	if yx == nil || batchMark == nil {
		return false, errors.WithCode(code.ErrBusinessCode, "参数不完整")
	}

	// 2 更新采集遥信点前缀
	if batchMark.MarkPrefix {
		var acqPoints []acq.AcqPoint
		for _, mrid := range mridList {
			acqPoints = append(acqPoints, acq.AcqPoint{
				Mrid:   mrid,
				Prefix: yx.Prefix,
			})
		}
		// 批量更新前缀
		ok, err := s.srv.AcqService().AcqYxService().BatchUpdateListAcqPointPrefix(context, acqPoints)
		if err != nil || !ok {
			return false, errors.WithCode(code.ErrBusinessCode, "批量修改采集遥信点失败")
		}
	}

	// 3 批量更新 Yx 主表
	_, err := s.repo.UpdateByMrids(context, yxdto)
	if err != nil {
		return false, errors.WithCode(code.ErrBusinessCode, "批量修改遥信配置失败")
	}

	// 4 写 Redis 临时配置
	s.srv.BaseScadaService().SetSaveOrUpdateTmpRedis(context, mridList, scada_api.EDIT.GetOperation(), scada_api.UPDATE_YX.GetKey(), scada_api.TABLE_YX.GetTableName())

	// ------------------- 告警开关：开启=更新/新增；关闭=删除 -------------------
	if yxdto.AlarmSwitch {
		alarm := yxdto.YxAlarm
		alarmMark := yxdto.BatchUpdateMarkYXAlarmDTO
		if alarm == nil || alarmMark == nil {
			return false, errors.WithCode(code.ErrBusinessCode, "告警配置不能为空")
		}

		// 查询已存在的告警 mrids
		existMrids, err := s.srv.Store().ScadaYxAlarmRepository().ListMridsByMrids(context, mridList)
		if err != nil {
			return false, err
		}

		existMap := make(map[string]bool)
		for _, m := range existMrids {
			existMap[m] = true
		}

		// 需要新增的
		var insertMrids []string
		for _, m := range mridList {
			if !existMap[m] {
				insertMrids = append(insertMrids, m)
			}
		}

		// 更新已存在的
		if len(existMrids) > 0 {
			_, err = s.srv.Store().ScadaYxAlarmRepository().UpdateByMrids(context, existMrids, alarm, alarmMark)
			if err != nil {
				return false, errors.WithCode(code.ErrBusinessCode, "批量更新遥信告警失败")
			}
		}

		// 批量新增
		if len(insertMrids) > 0 {
			var alarms []*tscadayxalarm.TScadaYxAlarm
			for _, mrid := range insertMrids {
				a := &tscadayxalarm.TScadaYxAlarm{Mrid: mrid}
				if alarmMark.MarkAlarmDelay {
					a.AlarmDelay = alarm.AlarmDelay
				}
				if alarmMark.MarkForbitTime {
					a.ForbitTime = alarm.ForbitTime
				}
				if alarmMark.MarkD01to10AlarmCfg {
					a.D1to0AlarmCfg = alarm.D1to0AlarmCfg
					a.D0to1AlarmCfg = alarm.D0to1AlarmCfg
				}
				if alarmMark.MarkJoinFlag {
					a.JoinFlag = alarm.JoinFlag
				}
				alarms = append(alarms, a)
			}
			alarmUpdate, _ := s.srv.Store().ScadaYxAlarmRepository().SaveBatch(context, alarms)
			if !alarmUpdate {
				return false, errors.WithCode(code.ErrBusinessCode, "批量新增遥信告警失败")
			}
		}

	} else {
		// 关闭告警开关 → 删除所有相关告警
		delMrids, err := s.srv.Store().ScadaYxAlarmRepository().ListMridsByMrids(context, mridList)
		if err != nil {
			return false, err
		}
		if len(delMrids) > 0 {
			alarmDelete, _ := s.srv.Store().ScadaYxAlarmRepository().DeleteByMrids(context, delMrids)
			if !alarmDelete {
				return false, errors.WithCode(code.ErrBusinessCode, "删除遥信告警失败")
			}
		}
	}

	return true, nil
}

func (s *scadaYxService) Delete(context *gin.Context, mrids string) (bool, error) {
	res, err := s.repo.Delete(context, mrids)
	if err != nil {
		return false, err
	}
	if res {
		s.srv.BaseScadaService().SetStringDelTmpRedis(context, mrids, scada_api.UPDATE_YX.GetKey(), scada_api.TABLE_YX.GetTableName())
		_, _ = s.srv.Store().ScadaYxAlarmRepository().DeleteByMrid(context, mrids)
	}
	return res, nil
}

func (s *scadaYxService) BatchDelete(context *gin.Context, mrids string) (bool, error) {
	if mrids == "" {
		return false, errors.WithCode(code.ErrBusinessCode, "id列表为空")
	}
	mridList := strings.Split(mrids, ",")
	res, err := s.repo.BatchDelete(context, mridList)
	if err != nil {
		return false, err
	}
	if res {
		s.srv.BaseScadaService().SetDelTmpRedis(context, mridList, scada_api.UPDATE_YX.GetKey(), scada_api.TABLE_YX.GetTableName())
		_, _ = s.srv.Store().ScadaYxAlarmRepository().DeleteByMrids(context, mridList)
	}
	return res, nil
}

func (s *scadaYxService) Page(context *gin.Context, dto scada_api.ScadaYxPageQueryDTO) ([]*scada_api.YxPageVO, int, error) {
	return s.repo.Page(context, dto)
}

func (s *scadaYxService) FindByMrid(context *gin.Context, mrids string) (*scada_api.YxPageVO, error) {
	yxPageVo := &scada_api.YxPageVO{}
	if mrids == "" {
		return yxPageVo, errors.WithCode(code.ErrBusinessCode, "id为空")
	}
	yxPageVo, err := s.repo.FindByMrid(context, mrids)
	if err != nil {
		return yxPageVo, err
	}
	if yxPageVo.EquipmentMrid != "" {
		equipment, err := s.srv.Store().EquipmentRepository().ListVO(context, yxPageVo.EquipmentMrid)
		if err != nil {
			return yxPageVo, err
		}
		yxPageVo.EquipmentPageVO = equipment
	}
	return yxPageVo, nil
}

func (s *scadaYxService) QueryList(context *gin.Context, mrid string, typeNew int64) ([]*scada_api.YxPageVO, error) {
	yxPageVoList := make([]*scada_api.YxPageVO, 0)
	yxPageVoList, err := s.repo.QueryList(context, mrid, typeNew)
	if err != nil {
		return yxPageVoList, err
	}
	if len(yxPageVoList) > 0 {
		for _, yxPageVo := range yxPageVoList {
			if yxPageVo.EquipmentMrid != "" {
				equipment, _ := s.srv.Store().EquipmentRepository().ListVO(context, yxPageVo.EquipmentMrid)
				yxPageVo.EquipmentPageVO = equipment
			}
		}
	}
	return yxPageVoList, nil
}

func (s *scadaYxService) GetOneById(context *gin.Context, mrid string) (*tscadayx.TScadaYx, error) {
	return s.repo.GetOneById(context, mrid)
}

func (s *scadaYxService) ListByIds(context *gin.Context, list []string) ([]*tscadayx.TScadaYx, error) {
	return s.repo.ListByIds(context, list)
}

func (s *scadaYxService) ListLeftJoin(c *gin.Context, mrid string) ([]string, error) {
	return s.repo.ListLeftJoin(c, mrid)
}
func (s *scadaYxService) SaveOrUpdateBatch(c *gin.Context, yxs []*tscadayx.TScadaYx) (bool, error) {
	var mrids []string
	for _, yx := range yxs {
		mrids = append(mrids, yx.Mrid)
	}
	res, err := s.repo.SaveOrUpdateBatch(c, yxs)
	if err != nil {
		// 错误必须打印出来：原来这里直接 return，遥信点插不进去时现场查不到任何原因
		log.Errorf("批量保存或更新遥信点失败, 数量: %d, 错误: %v", len(yxs), err)
		return false, err
	}
	if res {
		s.srv.BaseScadaService().SetSaveOrUpdateTmpRedis(c, mrids, scada_api.EDIT.GetOperation(), scada_api.UPDATE_YX.GetKey(), scada_api.TABLE_YX.GetTableName())
	}
	return res, nil
}
