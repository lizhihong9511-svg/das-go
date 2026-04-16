package service

import (
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
)

type equipmentSmallTypeService struct {
	repo store.EquipmentSmallTypeRepository
}

func newEquipmentSmallTypeService(repo store.EquipmentSmallTypeRepository) EquipmentSmallTypeService {
	return &equipmentSmallTypeService{
		repo: repo,
	}
}

type EquipmentSmallTypeService interface {
	ListByEquipmentType(c *gin.Context, equipmentType int64, keyword string) ([]*common.BaseEquipmentSmalltypeDto, error)
}

func (s equipmentSmallTypeService) ListByEquipmentType(c *gin.Context, equipmentType int64, keyword string) ([]*common.BaseEquipmentSmalltypeDto, error) {
	//todo impl

	return nil, nil
}
