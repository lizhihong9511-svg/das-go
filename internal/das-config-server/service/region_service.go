package service

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/region"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseregion"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
	"strings"
)

type regionService struct {
	repo store.RegionRepository
}

func newRegionService(srv srv_interface.Service) *regionService {
	return &regionService{
		repo: srv.Store().RegionRepository(),
	}
}

func (s *regionService) Add(context *gin.Context, t *tbaseregion.TBaseRegion) (bool, error) {
	res, err := s.repo.Add(context, t)
	if err != nil {
		return false, err
	}
	return res, nil
}

func (s *regionService) Update(context *gin.Context, t *tbaseregion.TBaseRegion) (bool, error) {
	res, err := s.repo.Update(context, t)
	if err != nil {
		return false, err
	}
	return res, nil
}

func (s *regionService) Delete(context *gin.Context, mrid string) (bool, error) {
	res, err := s.repo.Delete(context, mrid)
	if err != nil {
		return false, err
	}
	return res, nil
}

func (s *regionService) BatchDelete(context *gin.Context, mrids string) (bool, error) {
	regionMrids := strings.Split(mrids, ",")
	res, err := s.repo.BatchDelete(context, regionMrids)
	if err != nil {
		return false, err
	}
	return res, nil
}

func (s *regionService) List(context *gin.Context, name string, aliasName string) ([]*tbaseregion.TBaseRegion, error) {
	res, err := s.repo.List(context, name, aliasName)
	if err != nil {
		return nil, err
	}
	return res, nil
}

func (s *regionService) Page(context *gin.Context, dto region.RegionPageQueryDTO) ([]*tbaseregion.TBaseRegion, int64, error) {
	res, total, err := s.repo.Page(context, dto)
	if err != nil {
		return []*tbaseregion.TBaseRegion{}, 0, err
	}
	return res, total, nil
}

func (s *regionService) ListRegion(context *gin.Context, dto region.RegionPageQueryDTO) ([]*tbaseregion.TBaseRegion, error) {
	res, err := s.repo.ListRegion(context, dto)
	if err != nil {
		return []*tbaseregion.TBaseRegion{}, err
	}
	return res, nil
}
