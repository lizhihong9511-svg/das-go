package common_config

import (
	"errors"
	configerr "git.utapp.cn/das-go/internal/das-config-server/errcode"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasealarmlevel"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/bizerr"
	"github.com/gin-gonic/gin"
	"strconv"
)

type alarmLevelConfigService struct {
	repo store.AlarmLevelConfigRepository
}

func NewAlarmLevelConfigService(srv srv_interface.Service) srv_interface.AlarmLevelConfigService {
	return &alarmLevelConfigService{
		repo: srv.Store().AlarmLevelConfigRepository(),
	}
}

func (s *alarmLevelConfigService) List(context *gin.Context) ([]*tbasealarmlevel.TBaseAlarmLevel, error) {
	return s.repo.List(context)
}

func (s *alarmLevelConfigService) Page(context *gin.Context, page int, rows int, name string) ([]*tbasealarmlevel.TBaseAlarmLevel, int, error) {
	var pageNew, rowsNew *int64
	pageValue := int64(page)
	pageNew = &pageValue
	rowsValue := int64(rows)
	rowsNew = &rowsValue
	return s.repo.Page(context, pageNew, rowsNew, name)
}

func (s *alarmLevelConfigService) Update(context *gin.Context, config tbasealarmlevel.TBaseAlarmLevel) (bool, error) {
	return s.repo.Update(context, config)
}

func (s *alarmLevelConfigService) ResetColor(context *gin.Context, id string) (string, error) {
	newId, _ := strconv.Atoi(id)
	res, err := s.repo.ResetColor(context, int32(newId))
	if err != nil {
		return "", err
	}
	if res != nil && res.DefaultAlarmColor != "" {
		return res.DefaultAlarmColor, nil
	}
	return "", configerr.Migrate(errors.New("根据id("+id+")查找不到对应的记录"), configerr.AlarmErrLevelRecordNotFound, bizerr.ResponsePolicy{HTTPStatus: 500, Success: true}, bizerr.Params{"ID": id})
}
