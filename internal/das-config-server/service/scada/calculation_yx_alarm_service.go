package scada

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tcalculationyxalarm"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
	"strings"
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

func (s *calculationYxAlarmService) Add(c *gin.Context, alarm tcalculationyxalarm.TCalculationYxAlarm) (bool, error) {
	return s.repo.Add(c, alarm)
}

func (s *calculationYxAlarmService) Update(c *gin.Context, alarm tcalculationyxalarm.TCalculationYxAlarm) (bool, error) {
	return s.repo.Update(c, alarm)
}

func (s *calculationYxAlarmService) Delete(c *gin.Context, mrid string) (bool, error) {
	return s.repo.Delete(c, mrid)
}

func (s *calculationYxAlarmService) BatchDelete(c *gin.Context, mrids string) (bool, error) {
	if mrids == "" {
		return false, nil
	}
	mridList := strings.Split(mrids, ",")
	return s.repo.BatchDelete(c, mridList)
}
func (s *calculationYxAlarmService) GetById(c *gin.Context, mrid string) (*tcalculationyxalarm.TCalculationYxAlarm, error) {
	if mrid == "" {
		return nil, nil
	}
	return s.repo.GetById(c, mrid)
}
