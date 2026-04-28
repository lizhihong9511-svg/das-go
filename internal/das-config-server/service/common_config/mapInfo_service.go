package common_config

import (
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tmapinfo"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
)

type mapInfoService struct {
	repo store.MapInfoRepository
}

func NewMapInfoService(srv srv_interface.Service) srv_interface.MapInfoService {
	return &mapInfoService{
		repo: srv.Store().MapInfoRepository(),
	}
}

func (s *mapInfoService) Add(context *gin.Context, info tmapinfo.TMapInfo) (bool, error) {
	return s.repo.Add(context, info)
}

func (s *mapInfoService) Update(context *gin.Context, info tmapinfo.TMapInfo) (bool, error) {
	return s.repo.Update(context, info)
}

func (s *mapInfoService) Delete(context *gin.Context, acode string) (bool, error) {
	return s.repo.Delete(context, acode)
}

func (s *mapInfoService) List(context *gin.Context) ([]*tmapinfo.TMapInfo, error) {
	return s.repo.List(context)
}

func (s *mapInfoService) GeoJson(context *gin.Context, code string) (*tmapinfo.TMapInfo, error) {
	return s.repo.GeoJson(context, code)
}
