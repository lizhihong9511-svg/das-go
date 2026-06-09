package baseType

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/equipment"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipmentsmalltype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipmenttype"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/log"
	"github.com/gin-gonic/gin"
	"strconv"
)

type equipmentTypeService struct {
	repo    store.EquipmentTypeRepository
	srv     srv_interface.Service
	xmlUtil common.XmlModelUtil
}

func NewEquipmentTypeService(srv srv_interface.Service) srv_interface.EquipmentTypeService {
	return &equipmentTypeService{
		repo:    srv.Store().EquipmentTypeRepository(),
		srv:     srv,
		xmlUtil: common.XmlModelUtil{},
	}
}

func (s *equipmentTypeService) QueryModel(c *gin.Context) ([]*equipment.EquipmentTypeModelDTO, error) {
	var smalltypes []*tbaseequipmentsmalltype.TBaseEquipmentSmalltype
	var types []*tbaseequipmenttype.TBaseEquipmentType
	s.srv.Store().GetGORMDB().Model(&tbaseequipmentsmalltype.TBaseEquipmentSmalltype{}).Where("psrtype_id is not null and psrtype_id != ''").Find(&smalltypes)
	s.srv.Store().GetGORMDB().Model(&tbaseequipmenttype.TBaseEquipmentType{}).Where("psrtype_id is not null and psrtype_id != ''").Find(&types)
	if smalltypes == nil {
		log.Info("未查到设备小类！")
		return nil, errors.WithCode(code.ErrBusinessCode, "未查到同源id下的设备小类！")
	}
	var list []*equipment.EquipmentTypeModelDTO
	for _, smalltype := range smalltypes {
		var typeModel equipment.EquipmentTypeModelDTO
		typeModel.Id = smalltype.ID
		typeModel.Name = smalltype.Name
		typeModel.Description = smalltype.Description
		typeModel.AliasName = smalltype.AliasName
		typeModel.PathName = smalltype.PathName
		typeModel.PathAliasName = smalltype.PathAliasName
		typeModel.AttributeModel = smalltype.AttributeModel
		typeModel.PsrtypeId = smalltype.PsrtypeID
		if smalltype.ObjectModel != "" {
			_ = s.xmlUtil.ParseXMLToModel(smalltype.ObjectModel, &typeModel.XmlTypeDto)
		}
		if smalltype.LedgerModel != "" {
			_ = s.xmlUtil.ParseXMLToModel(smalltype.LedgerModel, &typeModel.XmlTypeDto)
		}
		list = append(list, &typeModel)
	}
	for _, typeBig := range types {
		var typeModel equipment.EquipmentTypeModelDTO
		typeModel.Id = int64(typeBig.ID)
		typeModel.Name = typeBig.Name
		typeModel.Description = typeBig.Description
		typeModel.AliasName = typeBig.AliasName
		typeModel.PathName = typeBig.PathName
		typeModel.PathAliasName = typeBig.PathAliasName
		typeModel.AttributeModel = typeBig.AttributeModel
		typeModel.PsrtypeId = typeBig.PsrtypeID
		if typeBig.ObjectModel != nil && *typeBig.ObjectModel != "" {
			_ = s.xmlUtil.ParseXMLToModel(*typeBig.ObjectModel, &typeModel.XmlTypeDto)
		}
		if typeBig.LedgerModel != nil && *typeBig.LedgerModel != "" {
			_ = s.xmlUtil.ParseXMLToModel(*typeBig.LedgerModel, &typeModel.XmlTypeDto)
		}
		list = append(list, &typeModel)
	}
	return list, nil
}

func (s *equipmentTypeService) GetEquipmentTypeIds(ctx *gin.Context, equipmentClass int) ([]*tbaseequipmenttype.TBaseEquipmentType, error) {
	list, err := s.repo.GetEquipmentTypeIds(ctx, equipmentClass)
	return list, err
}

func (s *equipmentTypeService) Add(context *gin.Context, dto *equipment.BaseEquipmentTypeDTO) (bool, error) {
	equipmentType := &tbaseequipmenttype.TBaseEquipmentType{}
	maxId, _ := s.repo.GetMaxId(context, equipmentType.EquipmentClass)
	var newId int32
	if maxId != nil {
		newId = maxId.ID + 1
	} else {
		newId = equipmentType.EquipmentClass*10000 + 1
	}
	equipmentType.ID = newId
	equipmentType.Name = dto.Name
	equipmentType.Description = dto.Description
	equipmentType.AliasName = dto.AliasName
	equipmentType.PathName = dto.PathName
	equipmentType.PathAliasName = dto.PathAliasName
	equipmentType.AttributeModel = dto.AttributeModel
	equipmentType.PsrtypeID = dto.PsrtypeId
	equipmentType.PsrtypeID = dto.PsrtypeId
	equipmentType.EquipmentClass = int32(dto.EquipmentClass)
	equipmentType.ShapeType = dto.ShapeType
	return s.repo.Add(context, equipmentType)
}

func (s *equipmentTypeService) Update(context *gin.Context, dto *equipment.BaseEquipmentTypeDTO) (bool, error) {
	equipmentType := &tbaseequipmenttype.TBaseEquipmentType{}
	equipmentType.ID = int32(dto.Id)
	equipmentType.Name = dto.Name
	equipmentType.Description = dto.Description
	equipmentType.AliasName = dto.AliasName
	equipmentType.PathName = dto.PathName
	equipmentType.PathAliasName = dto.PathAliasName
	equipmentType.AttributeModel = dto.AttributeModel
	equipmentType.PsrtypeID = dto.PsrtypeId
	equipmentType.PsrtypeID = dto.PsrtypeId
	equipmentType.EquipmentClass = int32(dto.EquipmentClass)
	equipmentType.ShapeType = dto.ShapeType
	return s.repo.Update(context, equipmentType)
}

func (s *equipmentTypeService) Delete(context *gin.Context, id string) (bool, error) {
	newId, _ := strconv.ParseInt(id, 10, 64)
	return s.repo.Delete(context, newId)
}

func (s *equipmentTypeService) List(context *gin.Context, class string, keyword string) ([]*tbaseequipmenttype.TBaseEquipmentType, error) {
	newId, _ := strconv.ParseInt(class, 10, 64)
	return s.repo.List(context, newId, keyword)
}

func (s *equipmentTypeService) QueryModelByid(context *gin.Context, id string) (*equipment.BaseEquipmentTypeDTO, error) {
	newId, _ := strconv.ParseInt(id, 10, 64)
	res, err := s.repo.QueryModelByid(context, newId)
	if err != nil {
		return nil, err
	}
	dto := &equipment.BaseEquipmentTypeDTO{}
	dto.Id = int64(res.ID)
	dto.Name = res.Name
	dto.Description = res.Description
	dto.AliasName = res.AliasName
	dto.PathName = res.PathName
	dto.PathAliasName = res.PathAliasName
	dto.AttributeModel = res.AttributeModel
	dto.PsrtypeId = res.PsrtypeID
	dto.EquipmentClass = int64(res.EquipmentClass)
	dto.ShapeType = res.ShapeType
	return dto, nil
}

func (s *equipmentTypeService) IsUsedOfSmallType(context *gin.Context, mrid string) (bool, error) {
	newId, _ := strconv.ParseInt(mrid, 10, 64)
	return s.repo.IsUsedOfSmallType(context, newId)
}
