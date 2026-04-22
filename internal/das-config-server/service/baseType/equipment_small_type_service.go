package baseType

import (
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
)

type equipmentSmallTypeService struct {
	repo store.EquipmentSmallTypeRepository
}

func NewEquipmentSmallTypeService(srv srv_interface.Service) srv_interface.EquipmentSmallTypeService {
	return &equipmentSmallTypeService{
		repo: srv.Store().EquipmentSmallTypeRepository(),
	}
}

func (s equipmentSmallTypeService) ListByEquipmentType(c *gin.Context, equipmentType int64, keyword string) ([]*common.BaseEquipmentSmalltypeDto, error) {
	//todo impl

	return nil, nil
}
