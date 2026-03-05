package service

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/station"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasestation"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
	"strings"
)

type stationService struct {
	repo store.StationRepository
}

func newStationService(repo store.StationRepository) *stationService {
	return &stationService{
		repo: repo,
	}
}

type StationService interface {
	Add(context *gin.Context, t *tbasestation.TBaseStation) (bool, error)
	Delete(context *gin.Context, id string) (bool, error)
	BatchDelete(context *gin.Context, mrids string) (bool, error)
	List(context *gin.Context, subregionMrid string, level int, name string) ([]*tbasestation.TBaseStation, int64, error)
	Page(context *gin.Context, s *station.StationQueryDTO) ([]*station.StationPageVO, int64, error)
	GetStationList(context *gin.Context, s *station.StationQueryDTO) ([]*station.StationPageVO, int64, error)
	BatchCreateOrUpdate(context *gin.Context, stations []tbasestation.TBaseStation) (bool, error)
	Update(context *gin.Context, t *tbasestation.TBaseStation) (bool, error)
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
