package service

import (
	"git.utapp.cn/das-go/internal/das-config-server/store"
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
}
