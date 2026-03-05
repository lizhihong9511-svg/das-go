package service

import (
	"context"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipmenttype"
	"git.utapp.cn/das-go/internal/das-config-server/store"
)

type EquipmentTypeService interface {
	GetEquipmentTypeIds(ctx context.Context, equipmentClass int) ([]*tbaseequipmenttype.TBaseEquipmentType, error)
}

type equipmentTypeService struct {
	repo store.EquipmentTypeRepository
}

func newEquipmentTypeService(repo store.EquipmentTypeRepository) EquipmentTypeService {
	return &equipmentTypeService{
		repo: repo,
	}
}

func (s *equipmentTypeService) GetEquipmentTypeIds(ctx context.Context, equipmentClass int) ([]*tbaseequipmenttype.TBaseEquipmentType, error) {
	list, err := s.repo.GetEquipmentTypeIds(ctx, equipmentClass)
	return list, err
}
