package service

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/station"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasestation"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
	"strings"
)

type stationService struct {
	repo store.StationRepository
}

func newStationService(srv srv_interface.Service) srv_interface.StationService {
	return &stationService{
		repo: srv.Store().StationRepository(),
	}
}

func (s *stationService) ListByRegion(c *gin.Context, regionMrid string, subregionMrid string) ([]*tbasestation.TBaseStation, error) {
	return s.repo.ListByRegion(c, regionMrid, subregionMrid)
}

func (s *stationService) Add(context *gin.Context, t *tbasestation.TBaseStation) (bool, error) {
	res, err := s.repo.Add(context, t)
	if err != nil {
		return false, err
	}
	return res, nil
}

func (s *stationService) Delete(context *gin.Context, id string) (bool, error) {
	res, err := s.repo.Delete(context, id)
	if err != nil {
		return false, err
	}
	return res, nil
}

func (s *stationService) BatchDelete(context *gin.Context, mrids string) (bool, error) {
	stationMrids := strings.Split(mrids, ",")
	res, err := s.repo.BatchDelete(context, stationMrids)
	if err != nil {
		return false, err
	}
	return res, nil
}

func (s *stationService) List(context *gin.Context, subregionMrid string, level int, name string) ([]*tbasestation.TBaseStation, int64, error) {
	res, total, err := s.repo.List(context, subregionMrid, level, name)
	if err != nil {
		return nil, 0, err
	}
	return res, total, nil
}

func (s *stationService) Page(context *gin.Context, stationQueryDTO *station.StationQueryDTO) ([]*station.StationPageVO, int64, error) {
	list, total, err := s.repo.Page(context, stationQueryDTO)
	if err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (s *stationService) GetStationList(context *gin.Context, stationQueryDTO *station.StationQueryDTO) ([]*station.StationPageVO, int64, error) {
	list, total, err := s.repo.GetStationList(context, stationQueryDTO)
	if err != nil {
		return nil, 0, err
	}
	return list, total, nil
}

func (s *stationService) BatchCreateOrUpdate(context *gin.Context, stations []tbasestation.TBaseStation) (bool, error) {
	res, err := s.repo.BatchCreateOrUpdate(context, stations)
	if err != nil {
		return false, err
	}
	return res, nil
}

func (s *stationService) Update(context *gin.Context, t *tbasestation.TBaseStation) (bool, error) {
	res, err := s.repo.Update(context, t)
	if err != nil {
		return false, err
	}
	return res, nil
}

//func (s *stationService) ListByMridList(context *gin.Context, mrids []string) ([]*tbasestation.TBaseStation, error) {
//	return s.repo.ListByMridList(context, mrids)
//}

func (s *stationService) GetById(context *gin.Context, mrid string) (*tbasestation.TBaseStation, bool) {
	return s.repo.GetById(context, mrid)
}
