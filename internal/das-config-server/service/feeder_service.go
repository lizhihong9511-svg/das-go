package service

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/feeder"
	"git.utapp.cn/das-go/internal/das-config-server/api/subregion"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasefeeder"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
	"strings"
)

type feederService struct {
	repo store.FeederRepository
}

func newFeederService(repo store.FeederRepository) *feederService {
	return &feederService{
		repo: repo,
	}
}

type FeederService interface {
	Add(context *gin.Context, i *tbasefeeder.TBaseFeeder) (bool, error)
	Update(context *gin.Context, t *tbasefeeder.TBaseFeeder) (bool, error)
	Delete(context *gin.Context, mrid string) (bool, error)
	BatchDelete(context *gin.Context, mrids string) (bool, error)
	List(context *gin.Context, f *feeder.FeederQueryDTO) ([]*tbasefeeder.TBaseFeeder, error)
	GetFeeder(context *gin.Context, mrid string) (*tbasefeeder.TBaseFeeder, error)
	GetAllFeeder(context *gin.Context, f *feeder.FeederQueryDTO) ([]*tbasefeeder.TBaseFeeder, error)
	PageNew(context *gin.Context, f *feeder.FeederQueryDTO) ([]*tbasefeeder.TBaseFeeder, int, error)
	BatchCreateOrUpdate(context *gin.Context, feeders []tbasefeeder.TBaseFeeder) (bool, error)
	ListByMridList(context *gin.Context, f *feeder.FeederQueryDTO) ([]*tbasefeeder.TBaseFeeder, error)
	TreeByFeederMrid(context *gin.Context, mrid string) ([]*subregion.BaseDataTreeNode, error)
}

func (s *feederService) Add(context *gin.Context, i *tbasefeeder.TBaseFeeder) (bool, error) {
	return s.repo.Add(context, i)
}

func (s *feederService) Update(context *gin.Context, t *tbasefeeder.TBaseFeeder) (bool, error) {
	return s.repo.Update(context, t)
}

func (s *feederService) Delete(context *gin.Context, mrid string) (bool, error) {
	return s.repo.Delete(context, mrid)
}

func (s *feederService) BatchDelete(context *gin.Context, mrids string) (bool, error) {
	feederMrids := strings.Split(mrids, ",")
	return s.repo.BatchDelete(context, feederMrids)
}

func (s *feederService) List(context *gin.Context, f *feeder.FeederQueryDTO) ([]*tbasefeeder.TBaseFeeder, error) {
	return s.repo.List(context, f)
}

func (s *feederService) GetFeeder(context *gin.Context, mrid string) (*tbasefeeder.TBaseFeeder, error) {
	return s.repo.GetFeeder(context, mrid)
}

func (s *feederService) GetAllFeeder(context *gin.Context, f *feeder.FeederQueryDTO) ([]*tbasefeeder.TBaseFeeder, error) {
	return s.repo.GetAllFeeder(context, f)
}

func (s *feederService) PageNew(context *gin.Context, f *feeder.FeederQueryDTO) ([]*tbasefeeder.TBaseFeeder, int, error) {
	if f.SubregionChildMrid != "" {
		return s.repo.PageNew(context, f)
	}
	return s.repo.Page(context, f)
}

func (s *feederService) BatchCreateOrUpdate(context *gin.Context, feeders []tbasefeeder.TBaseFeeder) (bool, error) {
	return s.repo.BatchCreateOrUpdate(context, feeders)
}

func (s *feederService) ListByMridList(context *gin.Context, f *feeder.FeederQueryDTO) ([]*tbasefeeder.TBaseFeeder, error) {
	return s.repo.ListByMridList(context, f)
}

func (s *feederService) TreeByFeederMrid(context *gin.Context, mrid string) ([]*subregion.BaseDataTreeNode, error) {
	var treeNodes []*subregion.BaseDataTreeNode
	return treeNodes, nil
}
