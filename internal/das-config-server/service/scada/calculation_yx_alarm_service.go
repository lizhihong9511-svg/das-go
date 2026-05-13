package scada

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tcalculationyxalarm"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
)

type calculationYxAlarmService struct {
	repo store.CalculationYxAlarmRepository
}

func NewCalculationYxAlarmService(srv srv_interface.Service) srv_interface.CalculationYxAlarmService {
	return &calculationYxAlarmService{
		repo: srv.Store().CalculationYxAlarmRepository(),
	}
}

func (s *calculationYxAlarmService) SaveOrUpdateBatch(list []*tcalculationyxalarm.TCalculationYxAlarm) (bool, error) {
	return s.repo.SaveOrUpdateBatch(list)
}

func (s *calculationYxAlarmService) RemoveById(context *gin.Context, mrid string) (bool, error) {
	return s.repo.RemoveById(context, mrid)
}

func (s *calculationYxAlarmService) RemoveBatchByIds(context *gin.Context, list []string) (bool, error) {
	return s.repo.RemoveBatchByIds(context, list)
}
