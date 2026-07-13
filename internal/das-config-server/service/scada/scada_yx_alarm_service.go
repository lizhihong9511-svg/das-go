package scada

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadayxalarm"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"github.com/gin-gonic/gin"
	"strings"
)

type scadaYxAlarmService struct {
	repo store.ScadaYxAlarmRepository
	srv  srv_interface.Service
}

func NewScadaYxAlarmService(srv srv_interface.Service) srv_interface.ScadaYxAlarmService {
	return &scadaYxAlarmService{
		repo: srv.Store().ScadaYxAlarmRepository(),
		srv:  srv,
	}
}

func (s scadaYxAlarmService) Add(context *gin.Context, alarm tscadayxalarm.TScadaYxAlarm) (bool, error) {
	res, err := s.repo.Add(context, alarm)
	if err != nil {
		return false, err
	}
	var yxAlarmAddList []string
	yxAlarmAddList = append(yxAlarmAddList, alarm.Mrid)
	if res {
		s.srv.BaseScadaService().SetAlarmTmpRedis(context, yxAlarmAddList, scada_api.ADD.GetOperation(), scada_api.YX_ALARM_UPDATE.GetKey(), scada_api.TABLE_YX_ALARM.GetTableName())
	}
	return res, err
}

func (s scadaYxAlarmService) Update(context *gin.Context, alarm tscadayxalarm.TScadaYxAlarm) (bool, error) {
	res, err := s.repo.Update(context, alarm)
	if err != nil {
		return false, err
	}
	var yxAlarmAddList []string
	yxAlarmAddList = append(yxAlarmAddList, alarm.Mrid)
	if res {
		s.srv.BaseScadaService().SetAlarmTmpRedis(context, yxAlarmAddList, scada_api.EDIT.GetOperation(), scada_api.YX_ALARM_UPDATE.GetKey(), scada_api.TABLE_YX_ALARM.GetTableName())
	}
	return res, err
}

func (s scadaYxAlarmService) Delete(context *gin.Context, mrids string) (bool, error) {
	res, err := s.repo.DeleteByMrid(context, mrids)
	if err != nil {
		return false, err
	}
	var yxAlarmAddList []string
	yxAlarmAddList = append(yxAlarmAddList, mrids)
	if res {
		s.srv.BaseScadaService().SetAlarmTmpRedis(context, yxAlarmAddList, scada_api.DEL.GetOperation(), scada_api.YX_ALARM_UPDATE.GetKey(), scada_api.TABLE_YX_ALARM.GetTableName())
	}
	return res, err
}

func (s scadaYxAlarmService) BatchDelete(context *gin.Context, mrids string) (bool, error) {
	var mridList []string
	// 2. 等价 Java：字符串不为null/空 → 按逗号切割
	if mrids != "" {
		// 按 , 分割字符串
		mridList = strings.Split(mrids, ",")
		// 可选：去空字符串（更健壮）
		var validMrids []string
		for _, m := range mridList {
			if trim := strings.TrimSpace(m); trim != "" {
				validMrids = append(validMrids, trim)
			}
		}
		mridList = validMrids
	}

	// 如果为空，就是空切片（等价 Java orElseGet(ArrayList::new)）
	if len(mridList) == 0 {
		return false, errors.New("mrid 列表不能为空")
	}
	res, err := s.repo.DeleteByMrids(context, mridList)
	if err != nil {
		return false, err
	}
	if res {
		s.srv.BaseScadaService().SetAlarmTmpRedis(context, mridList, scada_api.DEL.GetOperation(), scada_api.YX_ALARM_UPDATE.GetKey(), scada_api.TABLE_YX_ALARM.GetTableName())
	}
	return res, err
}

func (s scadaYxAlarmService) BatchDeleteByList(c *gin.Context, list []string) (bool, error) {
	if len(list) == 0 {
		return false, errors.New("mrid 列表不能为空")
	}
	res, err := s.repo.DeleteByMrids(c, list)
	if err != nil {
		return false, err
	}
	if res {
		s.srv.BaseScadaService().SetAlarmTmpRedis(c, list, scada_api.DEL.GetOperation(), scada_api.YX_ALARM_UPDATE.GetKey(), scada_api.TABLE_YX_ALARM.GetTableName())
	}
	return res, err
}

func (s scadaYxAlarmService) GetById(context *gin.Context, mrids string) (*tscadayxalarm.TScadaYxAlarm, error) {
	if mrids == "" {
		return nil, errors.WithCode(code.ErrBusinessCode, "mrid 不能为空")
	}
	alarmCfg := &tscadayxalarm.TScadaYxAlarm{}
	alarmCfg, err := s.repo.GetById(context, mrids)
	if err != nil {
		return nil, err
	}
	if alarmCfg == nil {
		return nil, nil
	}
	// 把 '' 清空为 null
	if alarmCfg.D0to1AlarmCfg != nil && *alarmCfg.D0to1AlarmCfg == "''" {
		alarmCfg.D0to1AlarmCfg = nil
	}
	if alarmCfg.D1to0AlarmCfg != nil && *alarmCfg.D1to0AlarmCfg == "''" {
		alarmCfg.D1to0AlarmCfg = nil
	}
	return alarmCfg, err
}

func (s scadaYxAlarmService) SaveOrUpdateBatch(c *gin.Context, list []*tscadayxalarm.TScadaYxAlarm) (bool, error) {
	res, err := s.repo.SaveOrUpdateBatch(c, list)
	if err != nil {
		return false, err
	}
	if res {
		var mridList []string
		for _, alarm := range list {
			mridList = append(mridList, alarm.Mrid)
		}
		s.srv.BaseScadaService().SetAlarmTmpRedis(c, mridList, scada_api.EDIT.GetOperation(), scada_api.YX_ALARM_UPDATE.GetKey(), scada_api.TABLE_YX_ALARM.GetTableName())
	}
	return res, err
}
