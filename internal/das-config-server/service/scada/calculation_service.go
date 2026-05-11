package scada

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tcalculation"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
	"strings"
)

type calculationService struct {
	repo store.CalculationRepository
}

func NewCalculationService(srv srv_interface.Service) srv_interface.CalculationService {
	return &calculationService{
		repo: srv.Store().CalculationRepository(),
	}
}

func (s *calculationService) GetByMrids(set []string) ([]*tcalculation.TCalculation, error) {
	return s.repo.GetByMrids(set)
}

func (s *calculationService) SaveOrUpdateBatch(list []*tcalculation.TCalculation) (bool, error) {
	return s.repo.SaveOrUpdateBatch(list)
}

func (s *calculationService) SelectDigitalPage(context *gin.Context, dto scada_api.CalculationPageDTO) ([]*scada_api.CalculationPageVO, int, error) {
	var equipmentMridList []string
	if dto.EquipmentMrids != "" {
		equipmentMridList = strings.Split(dto.EquipmentMrids, ",")
		dto.EquipmentMridList = equipmentMridList
	}
	return s.repo.SelectDigitalPage(context, dto)
}
func (s *calculationService) GetOneById(context *gin.Context, mrid string) (*tcalculation.TCalculation, error) {
	return s.repo.GetOneById(context, mrid)
}
