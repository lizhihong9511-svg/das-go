package baseType

import (
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasestationtype"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
	"strconv"
)

type stationTypeService struct {
	repo         store.StationTypeRepository
	xmlModelUtil *common.XmlModelUtil
}

func NewStationTypeService(repo store.StationTypeRepository) *stationTypeService {
	return &stationTypeService{
		repo:         repo,
		xmlModelUtil: common.NewXmlModelUtil(),
	}
}

type StationTypeService interface {
	Add(context *gin.Context, t *tbasestationtype.TBaseStationType) (bool, error)
	Update(context *gin.Context, t *tbasestationtype.TBaseStationType) (bool, error)
	Delete(context *gin.Context, id string) (bool, error)
	BatchDelete(context *gin.Context, list []string) (bool, error)
	List(context *gin.Context, keyword string) ([]*tbasestationtype.TBaseStationType, error)
	Page(context *gin.Context, page string, rows int64, keyword string) ([]*tbasestationtype.TBaseStationType, int, error)
	BatchCreateOrUpdate(context *gin.Context, types []tbasestationtype.TBaseStationType) (bool, error)
}

func (s *stationTypeService) Add(context *gin.Context, t *tbasestationtype.TBaseStationType) (bool, error) {
	maxId, _ := s.repo.GetMaxId(context)
	if maxId != nil && maxId.ID > 0 {
		t.ID = maxId.ID + 1
	} else {
		t.ID = 10001
	}
	return s.repo.Add(context, t)
}

func (s *stationTypeService) Update(context *gin.Context, t *tbasestationtype.TBaseStationType) (bool, error) {
	return s.repo.Update(context, t)
}

func (s *stationTypeService) Delete(context *gin.Context, id string) (bool, error) {
	var newid int64
	newid, _ = strconv.ParseInt(id, 10, 64)
	return s.repo.Delete(context, newid)
}

func (s *stationTypeService) BatchDelete(context *gin.Context, list []string) (bool, error) {
	return s.repo.BatchDelete(context, list)
}

func (s *stationTypeService) List(context *gin.Context, keyword string) ([]*tbasestationtype.TBaseStationType, error) {
	return s.repo.List(context, keyword)
}

func (s *stationTypeService) Page(context *gin.Context, page string, rows int64, keyword string) ([]*tbasestationtype.TBaseStationType, int, error) {
	var newPage int64
	newPage, _ = strconv.ParseInt(page, 10, 64)
	return s.repo.Page(context, &newPage, &rows, keyword)
}

func (s *stationTypeService) BatchCreateOrUpdate(context *gin.Context, types []tbasestationtype.TBaseStationType) (bool, error) {
	return s.repo.BatchCreateOrUpdate(context, types)
}
