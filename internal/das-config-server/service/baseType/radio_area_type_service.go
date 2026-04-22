package baseType

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/radio_area"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseradioareatype"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
	"strconv"
)

type radioAreaTypeService struct {
	repo         store.RadioAreaTypeRepository
	xmlModelUtil *common.XmlModelUtil
}

func NewRadioAreaTypeService(repo store.RadioAreaTypeRepository) *radioAreaTypeService {
	return &radioAreaTypeService{
		repo:         repo,
		xmlModelUtil: common.NewXmlModelUtil(),
	}
}

type RadioAreaTypeService interface {
	Add(context *gin.Context, r *radio_area.RadioAreaTypeDto) (bool, error)
	Update(context *gin.Context, r *radio_area.RadioAreaTypeDto) (bool, error)
	Delete(context *gin.Context, id string) (bool, error)
	IsUsedOfSmallType(context *gin.Context, mrid string) (bool, error)
	BatchDelete(context *gin.Context, list []string) (bool, error)
	List(context *gin.Context) ([]*tbaseradioareatype.TBaseRadioAreaType, error)
	QueryModelByid(context *gin.Context, id string) (*radio_area.RadioAreaTypeDto, error)
	Page(context *gin.Context, page string, rows int64, keyword string) ([]*radio_area.RadioAreaTypeDto, int, error)
}

func (s *radioAreaTypeService) Add(context *gin.Context, r *radio_area.RadioAreaTypeDto) (bool, error) {
	radioAreaType := &tbaseradioareatype.TBaseRadioAreaType{}
	maxId, _ := s.repo.GetMaxId(context)
	var newId int64
	if maxId != nil {
		newId = maxId.ID + 1
	} else {
		newId = 10001
	}
	radioAreaType.ID = newId
	radioAreaType.Name = r.Name
	radioAreaType.Description = r.Description
	radioAreaType.AliasName = r.AliasName
	radioAreaType.PathName = r.PathName
	radioAreaType.PathAliasName = r.PathAliasName
	radioAreaType.PsrtypeID = r.PsrtypeId
	objectDto := &common.XmlTypeDto{}
	objectDto.ObjectModelAccumulate = r.ObjectModelAccumulate
	objectDto.ObjectModelAnalog = r.ObjectModelAnalog
	objectDto.ObjectModelAnalog = r.ObjectModelAnalog
	objectDto.ObjectModelCalculate = r.ObjectModelCalculate
	objectDto.ObjectModelControl = r.ObjectModelControl
	objectDto.ObjectModelDigital = r.ObjectModelDigital
	objectDto.ObjectModelLedger = r.ObjectModelLedger
	objectDto.ObjectModelSetting = r.ObjectModelSetting
	objectDto.ObjectModelStatics = r.ObjectModelStatics
	if objectDto != nil {
		res, err := s.xmlModelUtil.TypeToObjectModel(objectDto)
		if err != nil {
			return false, err
		}
		radioAreaType.ObjectModel = &res
	}
	return s.repo.Add(context, radioAreaType)
}

func (s *radioAreaTypeService) Update(context *gin.Context, r *radio_area.RadioAreaTypeDto) (bool, error) {
	radioAreaType := &tbaseradioareatype.TBaseRadioAreaType{}
	radioAreaType.ID = r.Id
	radioAreaType.Name = r.Name
	radioAreaType.Description = r.Description
	radioAreaType.AliasName = r.AliasName
	radioAreaType.PathName = r.PathName
	radioAreaType.PathAliasName = r.PathAliasName
	radioAreaType.PsrtypeID = r.PsrtypeId
	objectDto := &common.XmlTypeDto{}
	objectDto.ObjectModelAccumulate = r.ObjectModelAccumulate
	objectDto.ObjectModelAnalog = r.ObjectModelAnalog
	objectDto.ObjectModelAnalog = r.ObjectModelAnalog
	objectDto.ObjectModelCalculate = r.ObjectModelCalculate
	objectDto.ObjectModelControl = r.ObjectModelControl
	objectDto.ObjectModelDigital = r.ObjectModelDigital
	objectDto.ObjectModelLedger = r.ObjectModelLedger
	objectDto.ObjectModelSetting = r.ObjectModelSetting
	objectDto.ObjectModelStatics = r.ObjectModelStatics
	if objectDto != nil {
		res, err := s.xmlModelUtil.TypeToObjectModel(objectDto)
		if err != nil {
			return false, err
		}
		radioAreaType.ObjectModel = &res
	}
	return s.repo.Update(context, radioAreaType)
}

func (s *radioAreaTypeService) Delete(context *gin.Context, id string) (bool, error) {
	newId, _ := strconv.ParseInt(id, 10, 64)
	return s.repo.Delete(context, newId)
}

func (s *radioAreaTypeService) IsUsedOfSmallType(context *gin.Context, mrid string) (bool, error) {
	newId, _ := strconv.ParseInt(mrid, 10, 64)
	return s.repo.IsUsedOfSmallType(context, newId)
}

func (s *radioAreaTypeService) BatchDelete(context *gin.Context, list []string) (bool, error) {
	newList := make([]int64, len(list))
	for i, v := range list {
		newList[i], _ = strconv.ParseInt(v, 10, 64)
	}
	return s.repo.BatchDelete(context, newList)
}

func (s *radioAreaTypeService) List(context *gin.Context) ([]*tbaseradioareatype.TBaseRadioAreaType, error) {
	return s.repo.ListAll(context)
}

func (s *radioAreaTypeService) QueryModelByid(context *gin.Context, id string) (*radio_area.RadioAreaTypeDto, error) {
	newId, _ := strconv.ParseInt(id, 10, 64)
	res, err := s.repo.FindById(context, newId)
	if err != nil {
		return nil, err
	}
	var radioAreaTypeDTO radio_area.RadioAreaTypeDto
	radioAreaTypeDTO.Id = res.ID
	radioAreaTypeDTO.Name = res.Name
	radioAreaTypeDTO.Description = res.Description
	radioAreaTypeDTO.AliasName = res.AliasName
	radioAreaTypeDTO.PathName = res.PathName
	radioAreaTypeDTO.PathAliasName = res.PathAliasName
	radioAreaTypeDTO.PsrtypeId = res.PsrtypeID
	objectDto := &common.XmlTypeDto{}
	err = s.xmlModelUtil.ParseXMLToModel(*res.ObjectModel, objectDto)
	if err != nil {
		return nil, err
	}
	radioAreaTypeDTO.ObjectModelAnalog = objectDto.ObjectModelAnalog
	radioAreaTypeDTO.ObjectModelAnalog = objectDto.ObjectModelAnalog
	radioAreaTypeDTO.ObjectModelCalculate = objectDto.ObjectModelCalculate
	radioAreaTypeDTO.ObjectModelControl = objectDto.ObjectModelControl
	radioAreaTypeDTO.ObjectModelDigital = objectDto.ObjectModelDigital
	radioAreaTypeDTO.ObjectModelLedger = objectDto.ObjectModelLedger
	radioAreaTypeDTO.ObjectModelSetting = objectDto.ObjectModelSetting
	radioAreaTypeDTO.ObjectModelStatics = objectDto.ObjectModelStatics
	return &radioAreaTypeDTO, nil
}

func (s *radioAreaTypeService) Page(context *gin.Context, page string, rows int64, keyword string) ([]*radio_area.RadioAreaTypeDto, int, error) {
	newPage, _ := strconv.ParseInt(page, 10, 64)
	res, total, err := s.repo.Page(context, &newPage, &rows, keyword)
	if err != nil {
		return nil, 0, err
	}
	radioAreaTypeDTOList := []*radio_area.RadioAreaTypeDto{}
	for _, v := range res {
		radioAreaTypeDTO := &radio_area.RadioAreaTypeDto{
			Id:            v.ID,
			Name:          v.Name,
			Description:   v.Description,
			AliasName:     v.AliasName,
			PathName:      v.PathName,
			PathAliasName: v.PathAliasName,
			PsrtypeId:     v.PsrtypeID,
		}
		objectDto := &common.XmlTypeDto{}
		err = s.xmlModelUtil.ParseXMLToModel(*v.ObjectModel, objectDto)
		radioAreaTypeDTO.ObjectModelAnalog = objectDto.ObjectModelAnalog
		radioAreaTypeDTO.ObjectModelAnalog = objectDto.ObjectModelAnalog
		radioAreaTypeDTO.ObjectModelCalculate = objectDto.ObjectModelCalculate
		radioAreaTypeDTO.ObjectModelControl = objectDto.ObjectModelControl
		radioAreaTypeDTO.ObjectModelDigital = objectDto.ObjectModelDigital
		radioAreaTypeDTO.ObjectModelLedger = objectDto.ObjectModelLedger
		radioAreaTypeDTO.ObjectModelSetting = objectDto.ObjectModelSetting
		radioAreaTypeDTO.ObjectModelSetting = objectDto.ObjectModelSetting
		radioAreaTypeDTOList = append(radioAreaTypeDTOList, radioAreaTypeDTO)
	}
	return radioAreaTypeDTOList, total, nil
}
