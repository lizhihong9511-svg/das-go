package service

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/power_area"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasepowerarea"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
)

type powerAreaService struct {
	repo store.PowerAreaRepository
}

func newPowerAreaService(repo store.PowerAreaRepository) *powerAreaService {
	return &powerAreaService{
		repo: repo,
	}
}

type PowerAreaService interface {
	Add(context *gin.Context, t *tbasepowerarea.TBasePowerArea) (bool, error)
	Update(context *gin.Context, t *tbasepowerarea.TBasePowerArea) (bool, error)
	Delete(context *gin.Context, mrid string) (bool, error)
	BatchDelete(b *gin.Context, list []string) (bool, error)
	List(context *gin.Context, p *power_area.PowerAreaQueryDTO) ([]*tbasepowerarea.TBasePowerArea, error)
	ListByRegion(context *gin.Context, p *power_area.PowerAreaQueryDTO) ([]*tbasepowerarea.TBasePowerArea, error)
	Page(context *gin.Context, p *power_area.PowerAreaPageDTO) ([]*tbasepowerarea.TBasePowerArea, int, error)
	GetById(context *gin.Context, id string) (*tbasepowerarea.TBasePowerArea, error)
}

func (s *powerAreaService) Add(context *gin.Context, t *tbasepowerarea.TBasePowerArea) (bool, error) {
	return s.repo.Add(context, t)
}

func (s *powerAreaService) Update(context *gin.Context, t *tbasepowerarea.TBasePowerArea) (bool, error) {
	return s.repo.Update(context, t)
}

func (s *powerAreaService) Delete(context *gin.Context, mrid string) (bool, error) {
	return s.repo.Delete(context, mrid)
}

func (s *powerAreaService) BatchDelete(context *gin.Context, list []string) (bool, error) {
	return s.repo.BatchDelete(context, list)
}

func (s *powerAreaService) List(context *gin.Context, p *power_area.PowerAreaQueryDTO) ([]*tbasepowerarea.TBasePowerArea, error) {
	return s.repo.List(context, p)
}

func (s *powerAreaService) ListByRegion(context *gin.Context, p *power_area.PowerAreaQueryDTO) ([]*tbasepowerarea.TBasePowerArea, error) {
	return s.repo.ListByRegion(context, p)
}

func (s *powerAreaService) Page(context *gin.Context, p *power_area.PowerAreaPageDTO) ([]*tbasepowerarea.TBasePowerArea, int, error) {
	return s.repo.Page(context, p)
}

func (s *powerAreaService) GetById(context *gin.Context, id string) (*tbasepowerarea.TBasePowerArea, error) {
	return s.repo.GetById(context, id)
}
