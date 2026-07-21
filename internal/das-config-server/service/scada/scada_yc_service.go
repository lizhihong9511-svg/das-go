package scada

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/acq"
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayc"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadaycalarm"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
	"strings"
)

type scadaYcService struct {
	repo store.ScadaYcRepository
	srv  srv_interface.Service
}

func NewScadaYcService(srv srv_interface.Service) srv_interface.ScadaYcService {
	return &scadaYcService{
		repo: srv.Store().ScadaYcRepository(),
		srv:  srv,
	}
}

func (s *scadaYcService) BatchUpdate(c *gin.Context, attr scada_api.BatchUpdateYcAttr) (bool, error) {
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
	if attr.SavePeriodIsModified {
		updates["save_period"] = attr.SavePeriod
	}
	if attr.TypeIsModified {
		updates["type"] = attr.Type
	}
	if attr.UnitIsModified {
		updates["unit"] = attr.Unit
	}
	result := s.srv.Store().GetGORMDB().WithContext(c).Model(&tscadayc.TScadaYc{}).Where("mrid in ?", mrids).Updates(updates)
	if result.Error != nil {
		return false, errors.WithCode(code.ErrBusinessCode, result.Error.Error())
	}
	s.srv.BaseScadaService().SetSaveOrUpdateTmpRedis(c, mrids, scada_api.EDIT.GetOperation(), scada_api.UPDATE_YC.GetKey(), scada_api.TABLE_YC.GetTableName())
	return true, nil
}

func (s *scadaYcService) UpdatePointStation(c *gin.Context, mrid string, station string) (bool, error) {
	res, err := s.repo.UpdatePointStation(c, mrid, station)
	if err != nil {
		return false, err
	}
	return res, err
}

func (s *scadaYcService) RemoveBatchByIds(c *gin.Context, list []string) (bool, error) {
	res, err := s.repo.BatchDelete(c, list)
	if err != nil {
		return false, err
	}
	if res {
		s.srv.BaseScadaService().SetDelTmpRedis(c, list, scada_api.UPDATE_YC.GetKey(), scada_api.TABLE_YC.GetTableName())
	}
	return res, nil
}

func (s *scadaYcService) Add(context *gin.Context, yc tscadayc.TScadaYc) (bool, error) {
	res, err := s.repo.Add(context, yc)
	if err != nil {
		return false, err
	}
	if res {
		s.srv.BaseScadaService().SetStringSaveOrUpdateTmpRedis(context, yc.Mrid, scada_api.ADD.GetOperation(), scada_api.UPDATE_YC.GetKey(), scada_api.TABLE_YC.GetTableName())
	}
	return res, nil
}

func (s *scadaYcService) Update(context *gin.Context, yc tscadayc.TScadaYc) (bool, error) {
	res, err := s.repo.Update(context, yc)
	if err != nil {
		return false, err
	}
	if res {
		acqPoint := acq.AcqPoint{}
		acqPoint.Mrid = yc.Mrid
		acqPoint.Name = yc.Name
		acqPoint.Prefix = yc.Prefix
		acqPoint.Description = yc.Description
		_, _ = s.srv.AcqService().AcqYcService().UpdateAcqYc(context, acqPoint)
		s.srv.BaseScadaService().SetStringSaveOrUpdateTmpRedis(context, yc.Mrid, scada_api.EDIT.GetOperation(), scada_api.UPDATE_YC.GetKey(), scada_api.TABLE_YC.GetTableName())
	}
	return res, err
}

func (s *scadaYcService) BatchUpdateDeploy(context *gin.Context, ycdto scada_api.BatchUpdateYCDTO) (bool, error) {
	// 1 参数校验
	mridList := ycdto.MridList
	if len(mridList) == 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "id列表为空")
	}

	yc := ycdto.Yc
	batchMark := ycdto.BatchUpdateMarkYCDTO
	if yc == nil || batchMark == nil {
		return false, errors.WithCode(code.ErrBusinessCode, "参数不完整")
	}

	// 2 更新采集遥信点前缀
	if batchMark.MarkPrefix {
		var acqPoints []acq.AcqPoint
		for _, mrid := range mridList {
			acqPoints = append(acqPoints, acq.AcqPoint{
				Mrid:   mrid,
				Prefix: yc.Prefix,
			})
		}
		//批量更新前缀
		ok, err := s.srv.AcqService().AcqYcService().BatchUpdateListAcqPointPrefix(context, acqPoints)
		if err != nil || !ok {
			return false, errors.WithCode(code.ErrBusinessCode, "批量修改采集遥信点失败")
		}
	}

	// 3 批量更新 Yx 主表
	_, err := s.repo.UpdateByMrids(context, ycdto)
	if err != nil {
		return false, errors.WithCode(code.ErrBusinessCode, "批量修改遥信配置失败")
	}

	// 4 写 Redis 临时配置
	s.srv.BaseScadaService().SetSaveOrUpdateTmpRedis(context, mridList, scada_api.EDIT.GetOperation(), scada_api.UPDATE_YC.GetKey(), scada_api.TABLE_YC.GetTableName())

	// ------------------- 告警开关：开启=更新/新增；关闭=删除 -------------------
	if ycdto.AlarmSwitch {
		alarm := ycdto.YcAlarm
		alarmMark := ycdto.BatchUpdateMarkYCAlarmDTO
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
			_, err = s.srv.Store().ScadaYcAlarmRepository().UpdateByMrids(context, existMrids, alarm, alarmMark)
			if err != nil {
				return false, errors.WithCode(code.ErrBusinessCode, "批量更新遥信告警失败")
			}
		}

		// 批量新增
		if len(insertMrids) > 0 {
			var alarms []*tscadaycalarm.TScadaYcAlarm
			for _, mrid := range insertMrids {
				a := &tscadaycalarm.TScadaYcAlarm{Mrid: mrid}
				if alarmMark.MarkAlarmDelay {
					a.AlarmDelay = alarm.AlarmDelay
				}
				if alarmMark.MarkForbitTime {
					a.ForbitTime = alarm.ForbitTime
				}
				if alarmMark.MarkJoinFlag {
					a.JoinFlag = alarm.JoinFlag
				}
				if alarmMark.MarkLimit123HighLowCfg {
					a.Limit1LowCfg = alarm.Limit1LowCfg
					a.Limit1HighCfg = alarm.Limit1HighCfg
					a.Limit2LowCfg = alarm.Limit2LowCfg
					a.Limit2HighCfg = alarm.Limit2HighCfg
					a.Limit3LowCfg = alarm.Limit3LowCfg
					a.Limit3HighCfg = alarm.Limit3HighCfg
				}
				alarms = append(alarms, a)
			}
			alarmUpdate, _ := s.srv.Store().ScadaYcAlarmRepository().SaveBatch(context, alarms)
			if !alarmUpdate {
				return false, errors.WithCode(code.ErrBusinessCode, "批量新增遥信告警失败")
			}
		}

	} else {
		// 关闭告警开关 → 删除所有相关告警
		if len(mridList) > 0 {
			alarmDelete, _ := s.srv.Store().ScadaYcAlarmRepository().DeleteByMrids(context, mridList)
			if !alarmDelete {
				return false, errors.WithCode(code.ErrBusinessCode, "删除遥信告警失败")
			}
		}
	}

	return true, nil
}

func (s *scadaYcService) Delete(context *gin.Context, mrid string) (bool, error) {
	res, err := s.repo.Delete(context, mrid)
	if err != nil {
		return false, err
	}
	if res {
		s.srv.BaseScadaService().SetStringDelTmpRedis(context, mrid, scada_api.UPDATE_YC.GetKey(), scada_api.TABLE_YC.GetTableName())
		_, _ = s.srv.Store().ScadaYxAlarmRepository().DeleteByMrid(context, mrid)
	}
	return res, nil
}

func (s *scadaYcService) BatchDelete(context *gin.Context, mrids string) (bool, error) {
	if mrids == "" {
		return false, errors.WithCode(code.ErrBusinessCode, "id列表为空")
	}
	mridList := strings.Split(mrids, ",")
	res, err := s.repo.BatchDelete(context, mridList)
	if err != nil {
		return false, err
	}
	if res {
		s.srv.BaseScadaService().SetDelTmpRedis(context, mridList, scada_api.UPDATE_YC.GetKey(), scada_api.TABLE_YC.GetTableName())
		_, _ = s.srv.Store().ScadaYcAlarmRepository().DeleteByMrids(context, mridList)
	}
	return res, nil
}

func (s *scadaYcService) Page(context *gin.Context, dto scada_api.ScadaYxPageQueryDTO) ([]*scada_api.YcPageVO, int, error) {
	return s.repo.Page(context, dto)
}

func (s *scadaYcService) FindByMrid(context *gin.Context, mrid string) (*scada_api.YcPageVO, error) {
	res, err := s.repo.FindByMrid(context, mrid)
	if err != nil {
		return nil, err
	}
	if res != nil && res.EquipmentMrid != "" {
		equipment, err := s.srv.Store().EquipmentRepository().ListVO(context, res.EquipmentMrid)
		if err != nil {
			return nil, err
		}
		res.EquipmentPageVO = equipment
	}
	return res, nil
}

func (s *scadaYcService) FindByMridLists(context *gin.Context, mrids string) ([]*tscadayc.TScadaYc, error) {
	if mrids == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "id列表为空")
	}
	mridList := strings.Split(mrids, ",")
	return s.repo.FindByMridLists(context, mridList)
}

func (s *scadaYcService) GetOneById(context *gin.Context, mrid string) (*tscadayc.TScadaYc, error) {
	return s.repo.GetOneById(context, mrid)
}
func (s *scadaYcService) ListByIds(context *gin.Context, list []string) ([]*tscadayc.TScadaYc, error) {
	return s.repo.FindByMridLists(context, list)
}
func (s *scadaYcService) ListLeftJoin(c *gin.Context, mrid string) ([]string, error) {
	return s.repo.ListLeftJoin(c, mrid)
}
func (s *scadaYcService) SaveOrUpdateBatch(c *gin.Context, ycs []*tscadayc.TScadaYc) (bool, error) {
	res, err := s.repo.SaveOrUpdateBatch(c, ycs)
	if err != nil {
		return false, err
	}
	if res {
		list := make([]string, len(ycs))
		for i, yc := range ycs {
			list[i] = yc.Mrid
		}
		s.srv.BaseScadaService().SetSaveOrUpdateTmpRedis(c, list, scada_api.ADD.GetOperation(), scada_api.UPDATE_YC.GetKey(), scada_api.TABLE_YC.GetTableName())
	}
	return res, nil
}
