package baseType

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/subregion"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasesubregiontype"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
	"strconv"
)

type subregionTypeService struct {
	repo         store.SubregionTypeRepository
	xmlModelUtil *common.XmlModelUtil
}

func NewSubregionTypeService(repo store.SubregionTypeRepository) *subregionTypeService {
	return &subregionTypeService{
		repo:         repo,
		xmlModelUtil: common.NewXmlModelUtil(),
	}
}

type SubregionTypeService interface {
	Add(context *gin.Context, s *subregion.SubregionTypeDTO) (bool, error)
	Update(context *gin.Context, s *subregion.SubregionTypeDTO) (bool, error)
	Delete(context *gin.Context, id string) (bool, error)
	IsUsedOfSmallType(context *gin.Context, mrid string) (bool, error)
	BatchDelete(context *gin.Context, list []string) (bool, error)
	List(context *gin.Context) ([]*tbasesubregiontype.TBaseSubregionType, error)
	QueryModelByid(context *gin.Context, id string) (*subregion.SubregionTypeDTO, error)
	Page(context *gin.Context, page string, size int64, keyword string) ([]*subregion.SubregionTypeVO, int, error)
}

func (s *subregionTypeService) Add(context *gin.Context, sDTO *subregion.SubregionTypeDTO) (bool, error) {
	subregionType := &tbasesubregiontype.TBaseSubregionType{}
	maxId, _ := s.repo.GetMaxId(context)
	var newId int32
	if maxId != nil {
		newId = maxId.ID + 1
	} else {
		newId = 10001
	}
	subregionType.ID = newId
	subregionType.Name = sDTO.Name
	subregionType.AliasName = sDTO.AliasName
	subregionType.Description = sDTO.Description
	subregionType.PathName = sDTO.PathName
	subregionType.PathAliasName = sDTO.PathAliasName
	objectDto := &common.XmlTypeDto{}
	objectDto.ObjectModelAccumulate = sDTO.ObjectModelAccumulate
	objectDto.ObjectModelAnalog = sDTO.ObjectModelAnalog
	objectDto.ObjectModelAnalog = sDTO.ObjectModelAnalog
	objectDto.ObjectModelCalculate = sDTO.ObjectModelCalculate
	objectDto.ObjectModelControl = sDTO.ObjectModelControl
	objectDto.ObjectModelDigital = sDTO.ObjectModelDigital
	objectDto.ObjectModelLedger = sDTO.ObjectModelLedger
	objectDto.ObjectModelSetting = sDTO.ObjectModelSetting
	objectDto.ObjectModelStatics = sDTO.ObjectModelStatics
	if objectDto != nil {
		res, err := s.xmlModelUtil.TypeToObjectModel(objectDto)
		if err != nil {
			return false, err
		}
		subregionType.ObjectModel = res
	}
	return s.repo.Add(context, subregionType)
}

func (s *subregionTypeService) Update(context *gin.Context, sDTO *subregion.SubregionTypeDTO) (bool, error) {
	subregionType := &tbasesubregiontype.TBaseSubregionType{}
	subregionType.ID = sDTO.Id
	subregionType.Name = sDTO.Name
	subregionType.AliasName = sDTO.AliasName
	subregionType.Description = sDTO.Description
	subregionType.PathName = sDTO.PathName
	subregionType.PathAliasName = sDTO.PathAliasName
	objectDto := &common.XmlTypeDto{}
	objectDto.ObjectModelAccumulate = sDTO.ObjectModelAccumulate
	objectDto.ObjectModelAnalog = sDTO.ObjectModelAnalog
	objectDto.ObjectModelAnalog = sDTO.ObjectModelAnalog
	objectDto.ObjectModelCalculate = sDTO.ObjectModelCalculate
	objectDto.ObjectModelControl = sDTO.ObjectModelControl
	objectDto.ObjectModelDigital = sDTO.ObjectModelDigital
	objectDto.ObjectModelLedger = sDTO.ObjectModelLedger
	objectDto.ObjectModelSetting = sDTO.ObjectModelSetting
	objectDto.ObjectModelStatics = sDTO.ObjectModelStatics
	if objectDto != nil {
		res, err := s.xmlModelUtil.TypeToObjectModel(objectDto)
		if err != nil {
			return false, err
		}
		subregionType.ObjectModel = res
	}
	return s.repo.Update(context, subregionType)
}

func (s *subregionTypeService) Delete(context *gin.Context, id string) (bool, error) {
	var newId int64
	newId, _ = strconv.ParseInt(id, 10, 64)
	return s.repo.Delete(context, newId)
}

func (s *subregionTypeService) IsUsedOfSmallType(context *gin.Context, mrid string) (bool, error) {
	var newMrid int64
	newMrid, _ = strconv.ParseInt(mrid, 10, 64)
	return s.repo.IsUsedOfSmallType(context, newMrid)
}

func (s *subregionTypeService) BatchDelete(context *gin.Context, list []string) (bool, error) {
	var newIdList []int64
	for _, id := range list {
		newId, _ := strconv.ParseInt(id, 10, 64)
		newIdList = append(newIdList, newId)
	}
	return s.repo.BatchDelete(context, newIdList)
}

func (s *subregionTypeService) List(context *gin.Context) ([]*tbasesubregiontype.TBaseSubregionType, error) {
	return s.repo.List(context)
}

func (s *subregionTypeService) QueryModelByid(context *gin.Context, id string) (*subregion.SubregionTypeDTO, error) {
	var newId int64
	newId, _ = strconv.ParseInt(id, 10, 64)
	res, err := s.repo.QueryModelByid(context, newId)
	if err != nil {
		return nil, err
	}
	var subregionTypeDTO subregion.SubregionTypeDTO
	subregionTypeDTO.Id = res.ID
	subregionTypeDTO.Name = res.Name
	subregionTypeDTO.AliasName = res.AliasName
	subregionTypeDTO.Description = res.Description
	subregionTypeDTO.PathName = res.PathName
	subregionTypeDTO.PathAliasName = res.PathAliasName
	objectDto := &common.XmlTypeDto{}
	err = s.xmlModelUtil.ParseXMLToModel(res.ObjectModel, objectDto)
	if err != nil {
		return nil, err
	}
	subregionTypeDTO.ObjectModelAnalog = objectDto.ObjectModelAnalog
	subregionTypeDTO.ObjectModelAnalog = objectDto.ObjectModelAnalog
	subregionTypeDTO.ObjectModelCalculate = objectDto.ObjectModelCalculate
	subregionTypeDTO.ObjectModelControl = objectDto.ObjectModelControl
	subregionTypeDTO.ObjectModelDigital = objectDto.ObjectModelDigital
	subregionTypeDTO.ObjectModelLedger = objectDto.ObjectModelLedger
	subregionTypeDTO.ObjectModelSetting = objectDto.ObjectModelSetting
	subregionTypeDTO.ObjectModelStatics = objectDto.ObjectModelStatics
	return &subregionTypeDTO, nil
}

func (s *subregionTypeService) Page(context *gin.Context, page string, size int64, keyword string) ([]*subregion.SubregionTypeVO, int, error) {
	var newPage int64
	newPage, _ = strconv.ParseInt(page, 10, 64)
	res, total, err := s.repo.Page(context, &newPage, &size, keyword)
	if err != nil {
		return nil, 0, err
	}
	subregionTypeVOList := []*subregion.SubregionTypeVO{}
	for _, res := range res {
		var subregionTypeVO subregion.SubregionTypeVO
		subregionTypeVO.Id = res.ID
		subregionTypeVO.Name = res.Name
		subregionTypeVO.AliasName = res.AliasName
		subregionTypeVO.Description = res.Description
		subregionTypeVO.PathName = res.PathName
		subregionTypeVO.PathAliasName = res.PathAliasName
		objectDto := &common.XmlTypeDto{}
		err = s.xmlModelUtil.ParseXMLToModel(res.ObjectModel, objectDto)
		if err != nil {
			return nil, 0, err
		}
		subregionTypeVO.ObjectModelAnalog = objectDto.ObjectModelAnalog
		subregionTypeVO.ObjectModelAnalog = objectDto.ObjectModelAnalog
		subregionTypeVO.ObjectModelCalculate = objectDto.ObjectModelCalculate
		subregionTypeVO.ObjectModelControl = objectDto.ObjectModelControl
		subregionTypeVO.ObjectModelDigital = objectDto.ObjectModelDigital
		subregionTypeVO.ObjectModelLedger = objectDto.ObjectModelLedger
		subregionTypeVO.ObjectModelSetting = objectDto.ObjectModelSetting
		subregionTypeVO.ObjectModelStatics = objectDto.ObjectModelStatics
		subregionTypeVOList = append(subregionTypeVOList, &subregionTypeVO)
	}
	return subregionTypeVOList, total, nil
}
