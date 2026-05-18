package service

import (
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/equipment"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
	"strings"
)

type equipmentService struct {
	repo     store.EquipmentRepository
	repoType store.EquipmentTypeRepository
	srv      srv_interface.Service
}

func newEquipmentService(srv srv_interface.Service) srv_interface.EquipmentService {
	return &equipmentService{
		repo:     srv.Store().EquipmentRepository(),
		repoType: srv.Store().EquipmentTypeRepository(),
		srv:      srv,
	}
}

func (s *equipmentService) PageOne(ctx *gin.Context, req *api.EquipmentReq) ([]*api.EquipmentVO, int64, error) {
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

// List 根据条件查询设备列表
func (s *equipmentService) List(c *gin.Context, stationMrid, bayMrid string, equclassid, equipmentType, equipmentSmallType *int64,
	voltageBaseMrid string, professionType *int64, keyword, regionMrid, subregionMrid, feederMrid,
	areaMrid, gridMrid, gridUnitMrid, radioAreaMrid, electricityUserMrid, ip string) ([]*tbaseequipment.TBaseEquipment, error) {

	dto := equipment.EquipmentQueryOneDTO{
		StationMrid:         stationMrid,
		BayMrid:             bayMrid,
		Equclassid:          equclassid,
		VoltageBaseMrid:     voltageBaseMrid,
		ProfessionType:      professionType,
		Keyword:             keyword,
		RegionMrid:          regionMrid,
		SubregionMrid:       subregionMrid,
		FeederMrid:          feederMrid,
		AreaMrid:            areaMrid,
		GridMrid:            gridMrid,
		GridUnitMrid:        gridUnitMrid,
		RadioAreaMrid:       radioAreaMrid,
		ElectricityUserMrid: electricityUserMrid,
		Ip:                  ip,
	}

	// 设备类型
	if equipmentType != nil && *equipmentType != 0 {
		dto.EquipmentType = *equipmentType
	}

	// 设备小类型
	if equipmentSmallType != nil && *equipmentSmallType != 0 {
		dto.EquipmentSmallType = equipmentSmallType
	}

	// 如果指定了电气类型(equclassid)，需要查询对应的设备类型列表
	if equclassid != nil && *equclassid != 0 {
		equipmentTypeList, err := s.repoType.GetEquipmentTypeIds(c, int(*equclassid))
		if err == nil && len(equipmentTypeList) > 0 {
			var typeIds []int64
			for _, typ := range equipmentTypeList {
				typeIds = append(typeIds, int64(typ.ID))
			}
			dto.EquipmentTypeList = typeIds
		}
	}

	return s.repo.GetListByDTO(c, dto)
}

func (s *equipmentService) DeleteScadaByMrid(c *gin.Context, mrid string) (bool, error) {
	resEquipment, _ := s.repo.GetById(c, mrid)
	if resEquipment == nil {
		log.Info("设备不存在")
		return false, nil
	}
	return true, nil
}

// ListEquipmentByMrids 根据MRID列表查询设备列表（排除object_case字段）
// 对应Java: listEquipmentByMrids
func (s *equipmentService) ListEquipmentByMrids(c *gin.Context, equipmentMridSet []string) ([]*tbaseequipment.TBaseEquipment, error) {
	// 如果MRID列表为空，返回空列表
	if len(equipmentMridSet) == 0 {
		return []*tbaseequipment.TBaseEquipment{}, nil
	}
	return s.repo.ListEquipmentByMrids(c, equipmentMridSet)
}

// GetChildren 根据父设备MRID和厂站MRID查询子设备列表
// 对应Java: getChildren
func (s *equipmentService) GetChildren(c *gin.Context, stationMrid, mrid string) ([]*tbaseequipment.TBaseEquipment, error) {
	return s.repo.GetChildren(c, stationMrid, mrid)
}
