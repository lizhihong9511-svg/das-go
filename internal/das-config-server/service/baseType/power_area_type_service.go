package baseType

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/power_area"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasepowerareatype"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
	"strconv"
)

type powerAreaTypeService struct {
	repo         store.PowerAreaTypeRepository
	xmlModelUtil *common.XmlModelUtil
}

func NewPowerAreaTypeService(repo store.PowerAreaTypeRepository) *powerAreaTypeService {
	return &powerAreaTypeService{
		repo:         repo,
		xmlModelUtil: common.NewXmlModelUtil(),
	}
}

type PowerAreaTypeService interface {
	Add(context *gin.Context, r *power_area.BasePowerAreaTypeDTO) (bool, error)
	Update(context *gin.Context, r *power_area.BasePowerAreaTypeDTO) (bool, error)
	Delete(context *gin.Context, id string) (bool, error)
	IsUsedOfSmallType(context *gin.Context, mrid string) (bool, error)
	BatchDelete(context *gin.Context, list []string) (bool, error)
	List(context *gin.Context) ([]*tbasepowerareatype.TBasePowerAreaType, error)
	QueryModelByid(context *gin.Context, id string) (*power_area.BasePowerAreaTypeDTO, error)
	Page(context *gin.Context, page string, rows int64, keyword string) ([]*power_area.BasePowerAreaTypeDTO, int, error)
}

func (s *powerAreaTypeService) Add(context *gin.Context, r *power_area.BasePowerAreaTypeDTO) (bool, error) {
	powerAreaType := &tbasepowerareatype.TBasePowerAreaType{}
	maxId, _ := s.repo.GetMaxId(context)
	var newId int32
	if maxId != nil {
		newId = maxId.ID + 1
	} else {
		newId = 10001
	}
	powerAreaType.ID = newId
	powerAreaType.Name = r.Name
	powerAreaType.Description = r.Description
	powerAreaType.AliasName = r.AliasName
	powerAreaType.PathName = r.PathName
	powerAreaType.PathAliasName = r.PathAliasName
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
		powerAreaType.ObjectModel = res
	}
	return s.repo.Add(context, powerAreaType)
}

func (s *powerAreaTypeService) Update(context *gin.Context, r *power_area.BasePowerAreaTypeDTO) (bool, error) {
	powerAreaType := &tbasepowerareatype.TBasePowerAreaType{}
	powerAreaType.ID = int32(r.Id)
	powerAreaType.Name = r.Name
	powerAreaType.Description = r.Description
	powerAreaType.AliasName = r.AliasName
	powerAreaType.PathName = r.PathName
	powerAreaType.PathAliasName = r.PathAliasName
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
		powerAreaType.ObjectModel = res
	}
	return s.repo.Update(context, powerAreaType)
}

func (s *powerAreaTypeService) Delete(context *gin.Context, id string) (bool, error) {
	newId, _ := strconv.ParseInt(id, 10, 64)
	return s.repo.Delete(context, newId)
}

func (s *powerAreaTypeService) IsUsedOfSmallType(context *gin.Context, mrid string) (bool, error) {
	newId, _ := strconv.ParseInt(mrid, 10, 64)
	return s.repo.IsUsedOfSmallType(context, newId)
}

func (s *powerAreaTypeService) BatchDelete(context *gin.Context, list []string) (bool, error) {
	newList := make([]int64, len(list))
	for i, v := range list {
		newList[i], _ = strconv.ParseInt(v, 10, 64)
	}
	return s.repo.BatchDelete(context, newList)
}

func (s *powerAreaTypeService) List(context *gin.Context) ([]*tbasepowerareatype.TBasePowerAreaType, error) {
	return s.repo.ListAll(context)
}

func (s *powerAreaTypeService) QueryModelByid(context *gin.Context, id string) (*power_area.BasePowerAreaTypeDTO, error) {
	newId, _ := strconv.ParseInt(id, 10, 64)
	res, err := s.repo.FindById(context, newId)
	if err != nil {
		return nil, err
	}
	var powerAreaTypeDTO power_area.BasePowerAreaTypeDTO
	powerAreaTypeDTO.Id = int64(res.ID)
	powerAreaTypeDTO.Name = res.Name
	powerAreaTypeDTO.Description = res.Description
	powerAreaTypeDTO.AliasName = res.AliasName
	powerAreaTypeDTO.PathName = res.PathName
	powerAreaTypeDTO.PathAliasName = res.PathAliasName
	objectDto := &common.XmlTypeDto{}
	err = s.xmlModelUtil.ParseXMLToModel(res.ObjectModel, objectDto)
	if err != nil {
		return nil, err
	}
	powerAreaTypeDTO.ObjectModelAnalog = objectDto.ObjectModelAnalog
	powerAreaTypeDTO.ObjectModelAnalog = objectDto.ObjectModelAnalog
	powerAreaTypeDTO.ObjectModelCalculate = objectDto.ObjectModelCalculate
	powerAreaTypeDTO.ObjectModelControl = objectDto.ObjectModelControl
	powerAreaTypeDTO.ObjectModelDigital = objectDto.ObjectModelDigital
	powerAreaTypeDTO.ObjectModelLedger = objectDto.ObjectModelLedger
	powerAreaTypeDTO.ObjectModelSetting = objectDto.ObjectModelSetting
	powerAreaTypeDTO.ObjectModelStatics = objectDto.ObjectModelStatics
	return &powerAreaTypeDTO, nil
}

func (s *powerAreaTypeService) Page(context *gin.Context, page string, rows int64, keyword string) ([]*power_area.BasePowerAreaTypeDTO, int, error) {
	newPage, _ := strconv.ParseInt(page, 10, 64)
	res, total, err := s.repo.Page(context, &newPage, &rows, keyword)
	if err != nil {
		return nil, 0, err
	}
	powerAreaTypeDTOList := []*power_area.BasePowerAreaTypeDTO{}
	for _, v := range res {
		powerAreaTypeDTO := &power_area.BasePowerAreaTypeDTO{
			Id:            int64(v.ID),
			Name:          v.Name,
			Description:   v.Description,
			AliasName:     v.AliasName,
			PathName:      v.PathName,
			PathAliasName: v.PathAliasName,
		}
		objectDto := &common.XmlTypeDto{}
		err = s.xmlModelUtil.ParseXMLToModel(v.ObjectModel, objectDto)
		powerAreaTypeDTO.ObjectModelAnalog = objectDto.ObjectModelAnalog
		powerAreaTypeDTO.ObjectModelAnalog = objectDto.ObjectModelAnalog
		powerAreaTypeDTO.ObjectModelCalculate = objectDto.ObjectModelCalculate
		powerAreaTypeDTO.ObjectModelControl = objectDto.ObjectModelControl
		powerAreaTypeDTO.ObjectModelDigital = objectDto.ObjectModelDigital
		powerAreaTypeDTO.ObjectModelLedger = objectDto.ObjectModelLedger
		powerAreaTypeDTO.ObjectModelSetting = objectDto.ObjectModelSetting
		powerAreaTypeDTO.ObjectModelStatics = objectDto.ObjectModelStatics
		powerAreaTypeDTOList = append(powerAreaTypeDTOList, powerAreaTypeDTO)
	}
	return powerAreaTypeDTOList, total, nil
}
