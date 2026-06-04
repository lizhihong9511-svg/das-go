package service

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/feeder"
	"git.utapp.cn/das-go/internal/das-config-server/api/subregion"
	"git.utapp.cn/das-go/internal/das-config-server/common"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasefeeder"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
	"strings"
)

type feederService struct {
	repo    store.FeederRepository
	xmlUtil common.XmlModelUtil
}

func newFeederService(srv srv_interface.Service) srv_interface.FeederService {
	return &feederService{
		repo:    srv.Store().FeederRepository(),
		xmlUtil: common.XmlModelUtil{},
	}
}

func (s *feederService) GetBaseFeederCase(c *gin.Context, mrid string) (common.XmlTypeDto, error) {
	res, _ := s.GetFeeder(c, mrid)
	if res == nil {
		return common.XmlTypeDto{}, nil
	}
	if res.ObjectCase != "" {
		xmlTypeDto := common.XmlTypeDto{}
		err := s.xmlUtil.ParseXMLToModel(res.ObjectCase, &xmlTypeDto)
		if err != nil {
			return common.XmlTypeDto{}, err
		}
		return xmlTypeDto, nil
	}
	return common.XmlTypeDto{}, nil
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
