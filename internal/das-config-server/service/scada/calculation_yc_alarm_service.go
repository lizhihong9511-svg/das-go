package scada

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tcalculationycalarm"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
	"strings"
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

func (s *calculationYcAlarmService) Add(c *gin.Context, alarm tcalculationycalarm.TCalculationYcAlarm) (bool, error) {
	return s.repo.Add(c, alarm)
}

func (s *calculationYcAlarmService) Update(c *gin.Context, alarm tcalculationycalarm.TCalculationYcAlarm) (bool, error) {
	return s.repo.Update(c, alarm)
}

func (s *calculationYcAlarmService) Delete(c *gin.Context, mrid string) (bool, error) {
	return s.repo.Delete(c, mrid)
}

func (s *calculationYcAlarmService) BatchDelete(c *gin.Context, mrids string) (bool, error) {
	if mrids == "" {
		return false, nil
	}
	mridList := strings.Split(mrids, ",")
	return s.repo.BatchDelete(c, mridList)
}
func (s *calculationYcAlarmService) GetById(c *gin.Context, mrid string) (*tcalculationycalarm.TCalculationYcAlarm, error) {
	if mrid == "" {
		return nil, nil
	}
	return s.repo.GetById(c, mrid)
}
