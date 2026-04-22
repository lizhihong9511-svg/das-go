package baseType

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/feeder"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasefeedertype"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
	"strconv"
)

type feederTypeService struct {
	repo         store.FeederTypeRepository
	xmlModelUtil *common.XmlModelUtil
}

func NewFeederTypeService(repo store.FeederTypeRepository) *feederTypeService {
	return &feederTypeService{
		repo:         repo,
		xmlModelUtil: common.NewXmlModelUtil(),
	}
}

type FeederTypeService interface {
	Add(context *gin.Context, f *feeder.BaseFeederTypeDTO) (bool, error)
	Update(context *gin.Context, f *feeder.BaseFeederTypeDTO) (bool, error)
	Delete(context *gin.Context, id string) (bool, error)
	IsUsedOfSmallType(context *gin.Context, mrid string) (bool, error)
	BatchDelete(context *gin.Context, list []string) (bool, error)
	List(context *gin.Context) ([]*tbasefeedertype.TBaseFeederType, error)
	QueryModelByid(context *gin.Context, id string) (*feeder.BaseFeederTypeDTO, error)
	Page(context *gin.Context, page string, rows int64, keyword string) ([]*feeder.BaseFeederTypeDTO, int, error)
}

func (s *feederTypeService) Add(context *gin.Context, f *feeder.BaseFeederTypeDTO) (bool, error) {
	feederType := &tbasefeedertype.TBaseFeederType{}
	maxId, _ := s.repo.GetMaxId(context)
	var newId int32
	if maxId != nil {
		newId = maxId.ID + 1
	} else {
		newId = 10001
	}
	feederType.ID = newId
	feederType.Name = f.Name
	feederType.Description = f.Description
	feederType.AliasName = f.AliasName
	feederType.PathName = f.PathName
	feederType.PathAliasName = f.PathAliasName
	objectDto := &common.XmlTypeDto{}
	objectDto.ObjectModelAccumulate = f.ObjectModelAccumulate
	objectDto.ObjectModelAnalog = f.ObjectModelAnalog
	objectDto.ObjectModelAnalog = f.ObjectModelAnalog
	objectDto.ObjectModelCalculate = f.ObjectModelCalculate
	objectDto.ObjectModelControl = f.ObjectModelControl
	objectDto.ObjectModelDigital = f.ObjectModelDigital
	objectDto.ObjectModelLedger = f.ObjectModelLedger
	objectDto.ObjectModelSetting = f.ObjectModelSetting
	objectDto.ObjectModelStatics = f.ObjectModelStatics
	if objectDto != nil {
		res, err := s.xmlModelUtil.TypeToObjectModel(objectDto)
		if err != nil {
			return false, err
		}
		feederType.ObjectModel = res
	}
	return s.repo.Add(context, feederType)
}

func (s *feederTypeService) Update(context *gin.Context, f *feeder.BaseFeederTypeDTO) (bool, error) {
	feederType := &tbasefeedertype.TBaseFeederType{}
	feederType.ID = f.Id
	feederType.Name = f.Name
	feederType.Description = f.Description
	feederType.AliasName = f.AliasName
	feederType.PathName = f.PathName
	feederType.PathAliasName = f.PathAliasName
	objectDto := &common.XmlTypeDto{}
	objectDto.ObjectModelAccumulate = f.ObjectModelAccumulate
	objectDto.ObjectModelAnalog = f.ObjectModelAnalog
	objectDto.ObjectModelAnalog = f.ObjectModelAnalog
	objectDto.ObjectModelCalculate = f.ObjectModelCalculate
	objectDto.ObjectModelControl = f.ObjectModelControl
	objectDto.ObjectModelDigital = f.ObjectModelDigital
	objectDto.ObjectModelLedger = f.ObjectModelLedger
	objectDto.ObjectModelSetting = f.ObjectModelSetting
	objectDto.ObjectModelStatics = f.ObjectModelStatics
	if objectDto != nil {
		res, err := s.xmlModelUtil.TypeToObjectModel(objectDto)
		if err != nil {
			return false, err
		}
		feederType.ObjectModel = res
	}
	return s.repo.Update(context, feederType)
}

func (s *feederTypeService) Delete(c *gin.Context, id string) (bool, error) {
	var newId int64
	newId, _ = strconv.ParseInt(id, 10, 64)
	return s.repo.Delete(c, newId)
}

func (s *feederTypeService) IsUsedOfSmallType(context *gin.Context, mrid string) (bool, error) {
	var newMrid int64
	newMrid, _ = strconv.ParseInt(mrid, 10, 64)
	return s.repo.IsUsedOfSmallType(context, newMrid)
}

func (s *feederTypeService) BatchDelete(context *gin.Context, list []string) (bool, error) {
	var newList []int64
	for _, v := range list {
		newId, _ := strconv.ParseInt(v, 10, 64)
		newList = append(newList, newId)
	}
	return s.repo.BatchDelete(context, newList)
}

func (s *feederTypeService) List(context *gin.Context) ([]*tbasefeedertype.TBaseFeederType, error) {
	return s.repo.List(context)
}

func (s *feederTypeService) QueryModelByid(context *gin.Context, id string) (*feeder.BaseFeederTypeDTO, error) {
	var newId int64
	newId, _ = strconv.ParseInt(id, 10, 64)
	res, err := s.repo.GetOne(context, newId)
	if err != nil {
		return nil, err
	}
	var feederTypeDTO feeder.BaseFeederTypeDTO
	feederTypeDTO.Id = res.ID
	feederTypeDTO.Name = res.Name
	feederTypeDTO.Description = res.Description
	feederTypeDTO.AliasName = res.AliasName
	feederTypeDTO.PathName = res.PathName
	feederTypeDTO.PathAliasName = res.PathAliasName
	objectDto := &common.XmlTypeDto{}
	err = s.xmlModelUtil.ParseXMLToModel(res.ObjectModel, objectDto)
	if err != nil {
		return nil, err
	}
	feederTypeDTO.ObjectModelAnalog = objectDto.ObjectModelAnalog
	feederTypeDTO.ObjectModelAnalog = objectDto.ObjectModelAnalog
	feederTypeDTO.ObjectModelCalculate = objectDto.ObjectModelCalculate
	feederTypeDTO.ObjectModelControl = objectDto.ObjectModelControl
	feederTypeDTO.ObjectModelDigital = objectDto.ObjectModelDigital
	feederTypeDTO.ObjectModelLedger = objectDto.ObjectModelLedger
	feederTypeDTO.ObjectModelSetting = objectDto.ObjectModelSetting
	feederTypeDTO.ObjectModelStatics = objectDto.ObjectModelStatics
	return &feederTypeDTO, nil
}

func (s *feederTypeService) Page(context *gin.Context, page string, rows int64, keyword string) ([]*feeder.BaseFeederTypeDTO, int, error) {
	var newPage int64
	newPage, _ = strconv.ParseInt(page, 10, 64)
	res, total, err := s.repo.Page(context, &newPage, &rows, keyword)
	if err != nil {
		return nil, 0, err
	}
	feederTypeDTOList := []*feeder.BaseFeederTypeDTO{}
	for _, v := range res {
		feederTypeDTO := &feeder.BaseFeederTypeDTO{
			Id:            v.ID,
			Name:          v.Name,
			Description:   v.Description,
			AliasName:     v.AliasName,
			PathName:      v.PathName,
			PathAliasName: v.PathAliasName,
		}
		objectDto := &common.XmlTypeDto{}
		err = s.xmlModelUtil.ParseXMLToModel(v.ObjectModel, objectDto)
		feederTypeDTO.ObjectModelAnalog = objectDto.ObjectModelAnalog
		feederTypeDTO.ObjectModelAnalog = objectDto.ObjectModelAnalog
		feederTypeDTO.ObjectModelCalculate = objectDto.ObjectModelCalculate
		feederTypeDTO.ObjectModelControl = objectDto.ObjectModelControl
		feederTypeDTO.ObjectModelDigital = objectDto.ObjectModelDigital
		feederTypeDTO.ObjectModelLedger = objectDto.ObjectModelLedger
		feederTypeDTO.ObjectModelSetting = objectDto.ObjectModelSetting
		feederTypeDTO.ObjectModelStatics = objectDto.ObjectModelStatics
		feederTypeDTOList = append(feederTypeDTOList, feederTypeDTO)
	}
	return feederTypeDTOList, total, nil
}
