package service

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/electricity_user"
	"git.utapp.cn/das-go/internal/das-config-server/api/equipment"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseelectricityuser"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseelectricityusertype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
	"strconv"
)

type electricityUserService struct {
	repo                    store.ElectricityUserRepository
	xmlModelUtil            *common.XmlModelUtil
	enumFuncUtil            *common.EnumFuncUtil
	repoElectricityUserType store.ElectricityUserTypeRepository
	repoEquipment           store.EquipmentRepository
	repoRadioArea           store.RadioAreaRepository
	repoEquipmentSmallType  store.EquipmentSmallTypeRepository
}

func newElectricityUserService(repo store.ElectricityUserRepository, repoElectricityUserType store.ElectricityUserTypeRepository, repoEquipment store.EquipmentRepository, repoRadioArea store.RadioAreaRepository, repoEquipmentSmallType store.EquipmentSmallTypeRepository) *electricityUserService {
	return &electricityUserService{
		repo:                    repo,
		xmlModelUtil:            common.NewXmlModelUtil(),
		enumFuncUtil:            common.NewEnumFuncUtil(),
		repoElectricityUserType: repoElectricityUserType,
		repoEquipment:           repoEquipment,
		repoRadioArea:           repoRadioArea,
		repoEquipmentSmallType:  repoEquipmentSmallType,
	}
}

type ElectricityUserService interface {
	Save(context *gin.Context, e *electricity_user.BaseElectricityUserDTO) (bool, error)
	Update(context *gin.Context, e *electricity_user.BaseElectricityUserDTO) (bool, error)
	Delete(context *gin.Context, mrid string) (bool, error)
	BatchDelete(context *gin.Context, list []string) (bool, error)
	List(context *gin.Context, dto electricity_user.BaseElectricityUserQueryDTO) ([]*tbaseelectricityuser.TBaseElectricityUser, error)
	Page(context *gin.Context, dto electricity_user.BaseElectricityUserPageDTO) ([]*tbaseelectricityuser.TBaseElectricityUser, int, error)
	GetBaseElectricityUserCase(context *gin.Context, mrid string) (common.XmlTypeDto, error)
	ListBaseElectricityUser(context *gin.Context, dto electricity_user.BaseElectricityUserQueryDTO) ([]*tbaseelectricityuser.TBaseElectricityUser, error)
	BatchCreateOrUpdate(context *gin.Context, users []tbaseelectricityuser.TBaseElectricityUser) (bool, error)
	GetUserDetailByRadioAreaMrid(context *gin.Context, mrid string, typeInt int) ([]*electricity_user.ElectricityUserGroupVO, error)
	GetUserAndEquipmentDetail(context *gin.Context, mrid string, typeInt int) ([]*electricity_user.NewEnergyInfoConfigVO, error)
	GetAllShellBreaker(context *gin.Context, mrid string, typeInt int) ([]*electricity_user.BreakerInfoVO, error)
	UserBindGraph(context *gin.Context, electricityUserId string, graphId string) (bool, error)
}

func (s *electricityUserService) Save(context *gin.Context, e *electricity_user.BaseElectricityUserDTO) (bool, error) {
	if e.ObjectCaseObject != nil {
		res, err := s.xmlModelUtil.TypeToObjectModel(e.ObjectCaseObject)
		if err != nil {
			return false, err
		}
		e.ObjectCase = res
	}
	electricityUser := e.TBaseElectricityUser
	return s.repo.Save(context, electricityUser)
}

func (s *electricityUserService) Update(context *gin.Context, e *electricity_user.BaseElectricityUserDTO) (bool, error) {
	if e.ObjectCaseObject != nil {
		res, err := s.xmlModelUtil.TypeToObjectModel(e.ObjectCaseObject)
		if err != nil {
			return false, err
		}
		e.ObjectCase = res
	}
	electricityUser := e.TBaseElectricityUser
	return s.repo.Update(context, electricityUser)
}

func (s *electricityUserService) Delete(context *gin.Context, mrid string) (bool, error) {
	return s.repo.Delete(context, mrid)
}

func (s *electricityUserService) BatchDelete(context *gin.Context, list []string) (bool, error) {
	return s.repo.BatchDelete(context, list)
}

func (s *electricityUserService) List(context *gin.Context, dto electricity_user.BaseElectricityUserQueryDTO) ([]*tbaseelectricityuser.TBaseElectricityUser, error) {
	return s.repo.List(context, dto)
}

func (s *electricityUserService) Page(context *gin.Context, dto electricity_user.BaseElectricityUserPageDTO) ([]*tbaseelectricityuser.TBaseElectricityUser, int, error) {
	return s.repo.Page(context, dto)
}

func (s *electricityUserService) GetBaseElectricityUserCase(context *gin.Context, mrid string) (common.XmlTypeDto, error) {
	res, _ := s.repo.GetById(context, mrid)
	if res.ObjectCase != "" {
		var result common.XmlTypeDto
		err := s.xmlModelUtil.ParseXMLToModel(res.ObjectCase, &result)
		if err != nil {
			return common.XmlTypeDto{}, err
		}
		return result, nil
	}
	return common.XmlTypeDto{}, nil
}

func (s *electricityUserService) ListBaseElectricityUser(context *gin.Context, dto electricity_user.BaseElectricityUserQueryDTO) ([]*tbaseelectricityuser.TBaseElectricityUser, error) {
	return s.repo.List(context, dto)
}

func (s *electricityUserService) BatchCreateOrUpdate(context *gin.Context, users []tbaseelectricityuser.TBaseElectricityUser) (bool, error) {
	res, _ := s.repoElectricityUserType.ListAll(context)
	// 将列表转换为map，key为ID，value为RadioAreaType
	electricityUserTypeMap := make(map[int64]*tbaseelectricityusertype.TBaseElectricityUserType)
	for _, electricityUserType := range res {
		electricityUserTypeMap[electricityUserType.ID] = electricityUserType
	}
	for i := range users {
		if electricityUserTypeMap[users[i].Type] != nil {
			users[i].ObjectCase = electricityUserTypeMap[users[i].Type].ObjectModel
		}
	}
	return s.repo.BatchCreateOrUpdate(context, users)
}

func (s *electricityUserService) GetUserDetailByRadioAreaMrid(context *gin.Context, mrid string, typeInt int) ([]*electricity_user.ElectricityUserGroupVO, error) {
	if typeInt == 2 {
		res, _ := s.repoEquipment.GetById(context, mrid)
		if res == nil {
			return nil, nil
		}
		mrid = *res.RadioAreaMrid
	}
	graphFh := "0"
	radio, _ := s.repoRadioArea.GetById(context, mrid)
	if radio != nil {
		graphFh = radio.GraphFh
	}
	equipmentQueryOneDTO := equipment.EquipmentQueryOneDTO{
		EquipmentType: 10001, // Transformer
		RadioAreaMrid: mrid,
	}
	equipmentTransformer, _ := s.repoEquipment.GetOneByDTO(context, equipmentQueryOneDTO)
	if equipmentTransformer == nil {
		log.Info("台区下未绑定变压器")
		return nil, nil
	}
	equipmentList, _ := s.repoEquipment.GetListByDTO(context, equipment.EquipmentQueryOneDTO{RadioAreaMrid: mrid})
	// 构建设备 map，key 为 mrid
	equipmentMap := make(map[string]*tbaseequipment.TBaseEquipment)
	for _, equip := range equipmentList {
		equipmentMap[equip.Mrid] = equip
	}

	// 按用户 mrid 分组
	equipmentElectricityMap := make(map[string][]*tbaseequipment.TBaseEquipment)
	for _, equip := range equipmentList {
		if equip.ElectricityUserMrid != nil && *equip.ElectricityUserMrid != "" {
			equipmentElectricityMap[*equip.ElectricityUserMrid] = append(equipmentElectricityMap[*equip.ElectricityUserMrid], equip)
		}
	}
	var electricityUserGroupDTOList []*electricity_user.ElectricityUserGroupVO
	baseElectricityUserList, _ := s.repo.List(context, electricity_user.BaseElectricityUserQueryDTO{RadioAreaMrid: mrid, TypeList: &[]int64{2, 3, 4, 43}})
	if baseElectricityUserList == nil || len(baseElectricityUserList) == 0 {
		log.Info("台区下无用户")
		return electricityUserGroupDTOList, errors.New("台区下无用户")
	}
	for _, item := range baseElectricityUserList {
		vo := &electricity_user.ElectricityUserGroupVO{
			Mrid:         item.Mrid,
			Name:         item.Name,
			Box:          item.MeterBarcode,
			PowerAddress: item.Description,
			Grade:        item.Grade,
			Type:         item.Type,
			TypeName:     s.enumFuncUtil.GetElectricityUserTypeName(item.Type),
			PureEnergy:   graphFh,
			PsrId:        equipmentTransformer.Mrid,
			PsrName:      equipmentTransformer.Name,
			PsrType:      equipmentTransformer.EquipmentType,
		}
		// 处理关联设备
		if equipmentLists, exists := equipmentElectricityMap[item.Mrid]; exists && len(equipmentLists) > 0 {
			tempEquipment := equipmentLists[0]
			if item.Type == 43 {
				vo.PsrId = tempEquipment.Mrid
				vo.PsrName = tempEquipment.Name
				vo.PsrType = tempEquipment.EquipmentType
			} else if tempEquipment.SuperiorUnitEquipID != nil {
				if parentEquip, ok := equipmentMap[*tempEquipment.SuperiorUnitEquipID]; ok {
					vo.PsrId = parentEquip.Mrid
					vo.PsrName = parentEquip.Name
					vo.PsrType = parentEquip.EquipmentType
				}
			}
		}
		electricityUserGroupDTOList = append(electricityUserGroupDTOList, vo)
	}
	return electricityUserGroupDTOList, nil
}

func (s *electricityUserService) GetUserAndEquipmentDetail(context *gin.Context, mrid string, typeInt int) ([]*electricity_user.NewEnergyInfoConfigVO, error) {
	if typeInt == 2 {
		res, _ := s.repoEquipment.GetById(context, mrid)
		if res == nil {
			return nil, nil
		}
		mrid = *res.RadioAreaMrid
	}
	var newEnergyInfoConfigVOList []*electricity_user.NewEnergyInfoConfigVO
	newEnergyInfo, _ := s.repoEquipment.GetEquipmentAndTypeList(context, mrid)
	equipmentList, _ := s.repoEquipment.GetListByDTO(context, equipment.EquipmentQueryOneDTO{RadioAreaMrid: mrid})
	// 构建设备 map，key 为 mrid
	equipmentMap := make(map[string]*tbaseequipment.TBaseEquipment)
	for _, equip := range equipmentList {
		equipmentMap[equip.Mrid] = equip
	}
	// 按新能源类型ID分组
	mapInfo := make(map[string][]*electricity_user.NewEnergyInfo)
	for _, info := range newEnergyInfo {
		if info.NewEnergyTypeId != "" {
			mapInfo[info.NewEnergyTypeId] = append(mapInfo[info.NewEnergyTypeId], info)
		}
	}
	// 按用户ID分组
	mapInfoXny := make(map[string][]*electricity_user.NewEnergyInfo)
	for _, info := range newEnergyInfo {
		if info.UserId != "" {
			mapInfoXny[info.UserId] = append(mapInfoXny[info.UserId], info)
		}
	}
	// 获取变压器信息（类型10001）
	var newEnergyInfoTransformer *electricity_user.NewEnergyInfo
	if transformerList, exists := mapInfo["10001"]; exists && len(transformerList) > 0 {
		newEnergyInfoTransformer = transformerList[0]
	}
	// 查询光储充负荷用户（type为2,3,4）
	electricityUsers, _ := s.repo.List(context, electricity_user.BaseElectricityUserQueryDTO{
		RadioAreaMrid: mrid,
		TypeList:      &[]int64{2, 3, 4},
	})
	if len(electricityUsers) == 0 {
		return newEnergyInfoConfigVOList, nil
	}
	// 查询新能源设备（equipmentType为10011-10017）
	newEnergyEquipmentList, _ := s.repoEquipment.GetListByDTO(context, equipment.EquipmentQueryOneDTO{EquipmentTypeList: []int64{10011, 10012, 10013, 10014, 10015, 10016, 10017}})
	newEnergyEquipmentMap := make(map[string]string)
	for _, equip := range newEnergyEquipmentList {
		if equip.LedgerCase != nil {
			newEnergyEquipmentMap[equip.Mrid] = *equip.LedgerCase
		}
	}
	// 处理每个用户
	for _, electricityUser := range electricityUsers {
		vo := &electricity_user.NewEnergyInfoConfigVO{
			UserId:   electricityUser.Mrid,
			UserName: electricityUser.Name,
		}

		// 设置变压器信息
		if newEnergyInfoTransformer != nil {
			vo.PsrId = newEnergyInfoTransformer.NewEnergyMrid
			vo.PsrName = newEnergyInfoTransformer.NewEnergyName
			vo.PsrType = newEnergyInfoTransformer.NewEnergyTypeId
		}

		// 处理关联设备
		if userNewEnergyList, exists := mapInfoXny[electricityUser.Mrid]; exists && len(userNewEnergyList) > 0 {
			newEnergyInfoTemp := userNewEnergyList[0]
			if equip, ok := equipmentMap[newEnergyInfoTemp.NewEnergyMrid]; ok && equip.SuperiorUnitEquipID != nil {
				vo.PsrId = *equip.SuperiorUnitEquipID
				if parentEquip, ok := equipmentMap[vo.PsrId]; ok {
					vo.PsrName = parentEquip.Name
					if parentEquip.EquipmentType != nil {
						vo.PsrType = strconv.FormatInt(*parentEquip.EquipmentType, 10)
					}
				}
			}
		}
		// 处理新能源分组
		vo.NewEnergyGroups = s.dealNewEnergyInfo(newEnergyEquipmentMap, mapInfoXny[electricityUser.Mrid], s.xmlModelUtil)
		newEnergyInfoConfigVOList = append(newEnergyInfoConfigVOList, vo)
	}
	return newEnergyInfoConfigVOList, nil
}

func (s *electricityUserService) dealNewEnergyInfo(equipmentMap map[string]string, infos []*electricity_user.NewEnergyInfo, util *common.XmlModelUtil) []*electricity_user.NewEnergyGroup {
	if len(infos) == 0 {
		return make([]*electricity_user.NewEnergyGroup, 0)
	}
	// 按新能源类型ID分组
	mapInfo := make(map[string][]*electricity_user.NewEnergyInfo)
	for _, info := range infos {
		if info.NewEnergyTypeId != "" {
			mapInfo[info.NewEnergyTypeId] = append(mapInfo[info.NewEnergyTypeId], info)
		}
	}
	var newEnergyGroups []*electricity_user.NewEnergyGroup
	for key, infoList := range mapInfo {
		newEnergyGroup := &electricity_user.NewEnergyGroup{
			NewEnergyTypeId:   key,
			NewEnergyTypeName: infoList[0].NewEnergyTypeName,
		}
		// 构建新能源列表
		var newEnergys []*electricity_user.NewEnergy
		for _, info := range infoList {
			newEnergys = append(newEnergys, &electricity_user.NewEnergy{
				Mrid: info.NewEnergyMrid,
				Name: info.NewEnergyName,
			})
		}
		// 充电桩类型（10017）特殊处理
		if key == "10017" && len(equipmentMap) > 0 {
			for _, newEnergy := range newEnergys {
				newEnergy.ChargingGunCount = 1
				if ledgerCase, exists := equipmentMap[newEnergy.Mrid]; exists && ledgerCase != "" {
					var xmlTypeDto common.XmlTypeDto
					if err := util.ParseXMLToModel(ledgerCase, &xmlTypeDto); err == nil {
						if xmlTypeDto.ObjectModelLedger != nil {
							for _, modelXML := range xmlTypeDto.ObjectModelLedger {
								if modelXML.Name == "ChargingGunType" {
									if modelXML.Mrid != "" {
										if count, err := strconv.Atoi(modelXML.Mrid); err == nil {
											newEnergy.ChargingGunCount = int64(count)
										}
									}
									break
								}
							}
						}
					}
				}
			}
		}
		newEnergyGroup.NewEnergys = newEnergys
		newEnergyGroups = append(newEnergyGroups, newEnergyGroup)
	}
	return newEnergyGroups
}

func (s *electricityUserService) GetAllShellBreaker(context *gin.Context, mrid string, typeInt int) ([]*electricity_user.BreakerInfoVO, error) {
	if typeInt == 2 {
		res, _ := s.repoEquipment.GetById(context, mrid)
		if res == nil {
			return nil, nil
		}
		mrid = *res.RadioAreaMrid
	}
	var breakerInfoVOS []*electricity_user.BreakerInfoVO
	equipmentSKType, _ := s.repoEquipmentSmallType.GetEquipmentSmallTypeIdsByAliasName(context, []string{"BreakerHY", "BreakerMD"})
	if len(equipmentSKType) == 0 {
		return breakerInfoVOS, nil
	}
	var skTypeIds []int64
	for _, skType := range equipmentSKType {
		skTypeIds = append(skTypeIds, skType.ID)
	}
	equipmentList, _ := s.repoEquipment.GetListByDTO(context, equipment.EquipmentQueryOneDTO{RadioAreaMrid: mrid, EquipmentSmallTypeList: skTypeIds})
	equipmentTransform, _ := s.repoEquipment.GetOneByDTO(context, equipment.EquipmentQueryOneDTO{RadioAreaMrid: mrid, EquipmentType: 10001})
	if equipmentTransform == nil {
		equipmentTransform = &tbaseequipment.TBaseEquipment{}
	}
	for _, equip := range equipmentList {
		vo := &electricity_user.BreakerInfoVO{
			Mrid:      equip.Mrid,
			ShapeName: "Breaker",
			PointName: equip.Name,
			Voltage:   "0.38kV",
		}
		// 设置父设备MRID
		if equip.SuperiorUnitEquipID != nil && *equip.SuperiorUnitEquipID != "" {
			vo.ParentMrid = *equip.SuperiorUnitEquipID
		} else {
			vo.ParentMrid = equipmentTransform.Mrid
		}
		breakerInfoVOS = append(breakerInfoVOS, vo)
	}
	return breakerInfoVOS, nil
}

func (s *electricityUserService) UserBindGraph(context *gin.Context, electricityUserId string, graphId string) (bool, error) {
	baseElectricityUser, _ := s.repo.GetById(context, electricityUserId)
	if baseElectricityUser == nil {
		return false, errors.New("用户不存在")
	}
	// 根据类型设置对应的图
	switch baseElectricityUser.Type {
	case 2: // 光伏用户
		baseElectricityUser.GraphGf = graphId
	case 3: // 储能用户
		baseElectricityUser.GraphCn = graphId
	case 4: // 充电桩用户
		baseElectricityUser.GraphCd = graphId
	}
	// 所有类型都设置主图
	baseElectricityUser.GraphMain = graphId
	_, err := s.repo.Update(context, *baseElectricityUser)
	if err != nil {
		return false, err
	}
	return true, nil
}
