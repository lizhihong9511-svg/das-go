package scada

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tcalculationycalarm"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
)

type calculationYcAlarmService struct {
	repo store.CalculationYcAlarmRepository
}

func NewCalculationYcAlarmService(srv srv_interface.Service) srv_interface.CalculationYcAlarmService {
	return &calculationYcAlarmService{
		repo: srv.Store().CalculationYcAlarmRepository(),
	}
}

func (s *calculationYcAlarmService) SaveOrUpdateBatch(list []*tcalculationycalarm.TCalculationYcAlarm) (bool, error) {
	return s.repo.SaveOrUpdateBatch(list)
}

func (s *calculationYcAlarmService) RemoveById(context *gin.Context, mrid string) (bool, error) {
	return s.repo.RemoveById(context, mrid)
}

func (s *calculationYcAlarmService) RemoveBatchByIds(context *gin.Context, list []string) (bool, error) {
	return s.repo.RemoveBatchByIds(context, list)
}
