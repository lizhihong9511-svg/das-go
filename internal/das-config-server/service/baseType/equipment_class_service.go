package baseType

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipmentclass"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
)

type equipmentClassService struct {
	repo store.EquipmentClassRepository
}

func NewEquipmentClassService(srv srv_interface.Service) srv_interface.EquipmentClassService {
	return &equipmentClassService{
		repo: srv.Store().EquipmentClassRepository(),
	}
}

func (s *equipmentClassService) List(context *gin.Context) ([]*tbaseequipmentclass.TBaseEquipmentClass, error) {
	return s.repo.List(context)
}
