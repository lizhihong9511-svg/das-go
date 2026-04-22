package baseType

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/electricity_user"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseelectricityusertype"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
	"strconv"
)

type electricityUserTypeService struct {
	repo         store.ElectricityUserTypeRepository
	xmlModelUtil *common.XmlModelUtil
}

func NewElectricityUserTypeService(repo store.ElectricityUserTypeRepository) *electricityUserTypeService {
	return &electricityUserTypeService{
		repo:         repo,
		xmlModelUtil: common.NewXmlModelUtil(),
	}
}

type ElectricityUserTypeService interface {
	Add(context *gin.Context, dto *electricity_user.BaseElectricityUserTypeDTO) (bool, error)
	Update(context *gin.Context, dto *electricity_user.BaseElectricityUserTypeDTO) (bool, error)
	Delete(context *gin.Context, id string) (bool, error)
	IsUsedOfSmallType(context *gin.Context, mrid string) (bool, error)
	BatchDelete(context *gin.Context, list []string) (bool, error)
	List(context *gin.Context) ([]*tbaseelectricityusertype.TBaseElectricityUserType, error)
	QueryModelByid(context *gin.Context, id string) (*electricity_user.BaseElectricityUserTypeDTO, error)
	Page(context *gin.Context, page string, rows int64, keyword string) ([]*electricity_user.BaseElectricityUserTypeDTO, int, error)
}

func (s *electricityUserTypeService) Add(context *gin.Context, dto *electricity_user.BaseElectricityUserTypeDTO) (bool, error) {
	electricityUserType := &tbaseelectricityusertype.TBaseElectricityUserType{}
	maxId, _ := s.repo.GetMaxId(context)
	var newId int64
	if maxId != nil {
		newId = maxId.ID + 1
	} else {
		newId = 10001
	}
	electricityUserType.ID = newId
	electricityUserType.Name = dto.Name
	electricityUserType.Description = dto.Description
	electricityUserType.AliasName = dto.AliasName
	electricityUserType.PathName = dto.PathName
	electricityUserType.PathAliasName = dto.PathAliasName
	objectDto := &common.XmlTypeDto{}
	objectDto.ObjectModelAccumulate = dto.ObjectModelAccumulate
	objectDto.ObjectModelAnalog = dto.ObjectModelAnalog
	objectDto.ObjectModelAnalog = dto.ObjectModelAnalog
	objectDto.ObjectModelCalculate = dto.ObjectModelCalculate
	objectDto.ObjectModelControl = dto.ObjectModelControl
	objectDto.ObjectModelDigital = dto.ObjectModelDigital
	objectDto.ObjectModelLedger = dto.ObjectModelLedger
	objectDto.ObjectModelSetting = dto.ObjectModelSetting
	objectDto.ObjectModelStatics = dto.ObjectModelStatics
	if objectDto != nil {
		res, err := s.xmlModelUtil.TypeToObjectModel(objectDto)
		if err != nil {
			return false, err
		}
		electricityUserType.ObjectModel = res
	}
	return s.repo.Add(context, electricityUserType)
}

func (s *electricityUserTypeService) Update(context *gin.Context, dto *electricity_user.BaseElectricityUserTypeDTO) (bool, error) {
	electricityUserType := &tbaseelectricityusertype.TBaseElectricityUserType{}
	electricityUserType.ID = dto.Id
	electricityUserType.Name = dto.Name
	electricityUserType.Description = dto.Description
	electricityUserType.AliasName = dto.AliasName
	electricityUserType.PathName = dto.PathName
	electricityUserType.PathAliasName = dto.PathAliasName
	objectDto := &common.XmlTypeDto{}
	objectDto.ObjectModelAccumulate = dto.ObjectModelAccumulate
	objectDto.ObjectModelAnalog = dto.ObjectModelAnalog
	objectDto.ObjectModelAnalog = dto.ObjectModelAnalog
	objectDto.ObjectModelCalculate = dto.ObjectModelCalculate
	objectDto.ObjectModelControl = dto.ObjectModelControl
	objectDto.ObjectModelDigital = dto.ObjectModelDigital
	objectDto.ObjectModelLedger = dto.ObjectModelLedger
	objectDto.ObjectModelSetting = dto.ObjectModelSetting
	objectDto.ObjectModelStatics = dto.ObjectModelStatics
	if objectDto != nil {
		res, err := s.xmlModelUtil.TypeToObjectModel(objectDto)
		if err != nil {
			return false, err
		}
		electricityUserType.ObjectModel = res
	}
	return s.repo.Update(context, electricityUserType)
}

func (s *electricityUserTypeService) Delete(context *gin.Context, id string) (bool, error) {
	var newId int64
	newId, _ = strconv.ParseInt(id, 10, 64)
	return s.repo.Delete(context, newId)
}

func (s *electricityUserTypeService) IsUsedOfSmallType(context *gin.Context, mrid string) (bool, error) {
	var newId int64
	newId, _ = strconv.ParseInt(mrid, 10, 64)
	return s.repo.IsUsedOfSmallType(context, newId)
}

func (s *electricityUserTypeService) BatchDelete(context *gin.Context, list []string) (bool, error) {
	var newIdList []int64
	for _, id := range list {
		newId, _ := strconv.ParseInt(id, 10, 64)
		newIdList = append(newIdList, newId)
	}
	return s.repo.BatchDelete(context, newIdList)
}

func (s *electricityUserTypeService) List(context *gin.Context) ([]*tbaseelectricityusertype.TBaseElectricityUserType, error) {
	return s.repo.ListAll(context)
}

func (s *electricityUserTypeService) QueryModelByid(context *gin.Context, id string) (*electricity_user.BaseElectricityUserTypeDTO, error) {
	var newId int64
	newId, _ = strconv.ParseInt(id, 10, 64)
	res, err := s.repo.GetOneById(context, newId)
	if err != nil {
		return nil, err
	}
	resDto := &electricity_user.BaseElectricityUserTypeDTO{}
	resDto.Id = res.ID
	resDto.Name = res.Name
	resDto.Description = res.Description
	resDto.AliasName = res.AliasName
	resDto.PathName = res.PathName
	resDto.PathAliasName = res.PathAliasName
	objectDto := &common.XmlTypeDto{}
	err = s.xmlModelUtil.ParseXMLToModel(res.ObjectModel, objectDto)
	if err != nil {
		return nil, err
	}
	resDto.ObjectModelAnalog = objectDto.ObjectModelAnalog
	resDto.ObjectModelAnalog = objectDto.ObjectModelAnalog
	resDto.ObjectModelCalculate = objectDto.ObjectModelCalculate
	resDto.ObjectModelControl = objectDto.ObjectModelControl
	resDto.ObjectModelDigital = objectDto.ObjectModelDigital
	resDto.ObjectModelLedger = objectDto.ObjectModelLedger
	resDto.ObjectModelSetting = objectDto.ObjectModelSetting
	resDto.ObjectModelStatics = objectDto.ObjectModelStatics
	return resDto, nil
}

func (s *electricityUserTypeService) Page(context *gin.Context, page string, rows int64, keyword string) ([]*electricity_user.BaseElectricityUserTypeDTO, int, error) {
	var newPage int64
	newPage, _ = strconv.ParseInt(page, 10, 64)
	res, total, err := s.repo.Page(context, &newPage, &rows, keyword)
	if err != nil {
		return nil, 0, err
	}
	electricityUserTypeDTOList := []*electricity_user.BaseElectricityUserTypeDTO{}
	for _, v := range res {
		electricityUserTypeDTO := &electricity_user.BaseElectricityUserTypeDTO{
			Id:            v.ID,
			Name:          v.Name,
			Description:   v.Description,
			AliasName:     v.AliasName,
			PathName:      v.PathName,
			PathAliasName: v.PathAliasName,
		}
		objectDto := &common.XmlTypeDto{}
		err = s.xmlModelUtil.ParseXMLToModel(v.ObjectModel, objectDto)
		electricityUserTypeDTO.ObjectModelAnalog = objectDto.ObjectModelAnalog
		electricityUserTypeDTO.ObjectModelAnalog = objectDto.ObjectModelAnalog
		electricityUserTypeDTO.ObjectModelCalculate = objectDto.ObjectModelCalculate
		electricityUserTypeDTO.ObjectModelControl = objectDto.ObjectModelControl
		electricityUserTypeDTO.ObjectModelDigital = objectDto.ObjectModelDigital
		electricityUserTypeDTO.ObjectModelLedger = objectDto.ObjectModelLedger
		electricityUserTypeDTO.ObjectModelSetting = objectDto.ObjectModelSetting
		electricityUserTypeDTO.ObjectModelStatics = objectDto.ObjectModelStatics
		electricityUserTypeDTOList = append(electricityUserTypeDTOList, electricityUserTypeDTO)
	}
	return electricityUserTypeDTOList, total, nil
}
