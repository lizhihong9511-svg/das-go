package service

import (
	"context"
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
	"strings"
)

type EquipmentService interface {
	PageOne(ctx context.Context, filter *api.EquipmentReq) ([]*api.EquipmentVO, int64, error)
	PageSecond(ctx *gin.Context, filter *api.EquipmentReq) ([]*api.EquipmentVO, int64, error)
	Delete(c *gin.Context, mrid string) (bool, error)
	BatchDelete(c *gin.Context, mrids string) (bool, error)
	Add(c *gin.Context, t *tbaseequipment.TBaseEquipment) (bool, error)
	UpdateEquipment(c *gin.Context, t *tbaseequipment.TBaseEquipment) (bool, error)
}

type equipmentService struct {
	repo     store.EquipmentRepository
	repoType store.EquipmentTypeRepository
}

func newEquipmentService(repo store.EquipmentRepository, repoType store.EquipmentTypeRepository) EquipmentService {
	return &equipmentService{
		repo:     repo,
		repoType: repoType,
	}
}

func (s *equipmentService) PageOne(ctx context.Context, req *api.EquipmentReq) ([]*api.EquipmentVO, int64, error) {
	listTyp, errType := s.repoType.GetEquipmentTypeIds(ctx, 1)
	if errType != nil {
		log.Info("未查询到一次设备类型")
		return nil, 0, errType
	}
	//print(listTyp, errType)
	var typeIds []int32
	for _, typ := range listTyp {
		typeIds = append(typeIds, typ.ID)
	}
	req.EquipmentTypes = typeIds
	list, total, err := s.repo.PageOne(ctx, req)
	if err != nil {
		return nil, 0, err
	}
	return list, total, err
}

func (s *equipmentService) PageSecond(ctx *gin.Context, filter *api.EquipmentReq) ([]*api.EquipmentVO, int64, error) {
	listTyp, errType := s.repoType.GetEquipmentTypeIds(ctx, 2)
	if errType != nil {
		log.Info("未查询到二次设备类型")
		return nil, 0, errType
	}
	var typeIds []int32
	for _, typ := range listTyp {
		typeIds = append(typeIds, typ.ID)
	}
	filter.EquipmentTypes = typeIds
	list, total, err := s.repo.PageSecond(ctx, filter)
	if err != nil {
		return nil, 0, err
	}
	return list, total, err
}

func (s *equipmentService) Delete(c *gin.Context, mrid string) (bool, error) {
	res, err := s.repo.Delete(c, mrid)
	if err != nil {
		return false, err
	}
	return res, nil
}

func (s *equipmentService) BatchDelete(c *gin.Context, mrids string) (bool, error) {

	equipmentMrids := strings.Split(mrids, ",")
	res, err := s.repo.BatchDelete(c, equipmentMrids)
	if err != nil {
		return false, err
	}
	return res, nil
}

func (s *equipmentService) Add(c *gin.Context, t *tbaseequipment.TBaseEquipment) (bool, error) {
	res, err := s.repo.Add(c, t)
	if err != nil {
		return false, err
	}
	return res, nil
}

func (s *equipmentService) UpdateEquipment(c *gin.Context, t *tbaseequipment.TBaseEquipment) (bool, error) {
	res, err := s.repo.UpdateEquipment(c, t)
	if err != nil {
		return false, err
	}
	return res, nil
}
