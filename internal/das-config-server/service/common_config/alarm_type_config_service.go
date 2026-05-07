package common_config

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasealarmtype"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
)

type alarmTypeConfigService struct {
	repo store.AlarmTypeConfigRepository
}

func NewAlarmTypeConfigService(srv srv_interface.Service) srv_interface.AlarmTypeConfigService {
	return &alarmTypeConfigService{
		repo: srv.Store().AlarmTypeConfigRepository(),
	}
}

func (a alarmTypeConfigService) List(context *gin.Context, mridType string) ([]*tbasealarmtype.TBaseAlarmType, error) {
	return a.repo.ListByMridType(context, mridType)
}
