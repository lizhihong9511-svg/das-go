package service

import (
	"git.utapp.cn/das-go/internal/das-config-server/api/power_area"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasefeeder"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasepowerarea"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasepowergrid"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasepowergridunit"
	"git.utapp.cn/das-go/internal/das-config-server/service/srv_interface"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"github.com/gin-gonic/gin"
)

type powerAreaService struct {
	repo store.PowerAreaRepository
	srv  srv_interface.Service
}

func newPowerAreaService(srv srv_interface.Service) srv_interface.PowerAreaService {
	return &powerAreaService{
		repo: srv.Store().PowerAreaRepository(),
		srv:  srv,
	}
}

func (s *powerAreaService) GridList(c *gin.Context, feederMrid string, powerAreaMrid string, keyword string) ([]*tbasepowergrid.TBasePowerGrid, error) {
	var list []*tbasepowergrid.TBasePowerGrid
	query := s.srv.Store().GetGORMDB().WithContext(c).Model(&tbasepowergrid.TBasePowerGrid{})
	if feederMrid != "" {
		query = query.Where("feeder_mrid = ?", feederMrid)
	}
	if powerAreaMrid != "" {
		query = query.Where("power_area_mrid = ?", powerAreaMrid)
	}
	if keyword != "" {
		query = query.Where("name LIKE ? or alias_name LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	err := query.Find(&list).Error
	if err != nil {
		return list, err
	}
	return list, nil
}

func (s *powerAreaService) ListUnitByGrid(c *gin.Context, feederMrid string, powerAreaMrid string, powerGridMrid string, keyword string) ([]*tbasepowergridunit.TBasePowerGridUnit, error) {
	var list []*tbasepowergridunit.TBasePowerGridUnit
	query := s.srv.Store().GetGORMDB().WithContext(c).Model(&tbasepowergridunit.TBasePowerGridUnit{})
	if feederMrid != "" {
		query = query.Where("feeder_mrid = ?", feederMrid)
	}
	if powerAreaMrid != "" {
		query = query.Where("power_area_mrid = ?", powerAreaMrid)
	}
	if powerGridMrid != "" {
		query = query.Where("power_grid_mrid = ?", powerGridMrid)
	}
	if keyword != "" {
		query = query.Where("name LIKE ? or alias_name LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	err := query.Find(&list).Error
	if err != nil {
		return list, err
	}
	return list, nil
}

func (s *powerAreaService) ListGridByRegion(c *gin.Context, regionMrid string, subRegionMrid string, stationMrid string) ([]*tbasepowergrid.TBasePowerGrid, error) {
	var listBaseFeeder []*tbasefeeder.TBaseFeeder
	var list []*tbasepowergrid.TBasePowerGrid
	queryFeeder := s.srv.Store().GetGORMDB().WithContext(c).Model(&tbasefeeder.TBaseFeeder{})
	if stationMrid != "" {
		queryFeeder = queryFeeder.Where("station_mrid = ?", stationMrid)
	}
	if subRegionMrid != "" {
		queryFeeder = queryFeeder.Where("subregion_mrid = ?", subRegionMrid)
	}
	if regionMrid != "" {
		queryFeeder = queryFeeder.Where("region_mrid = ?", regionMrid)
	}
	err := queryFeeder.Find(&listBaseFeeder).Error
	if err != nil {
		return list, err
	}
	if len(listBaseFeeder) != 0 {
		var mrids []string
		for _, feeder := range listBaseFeeder {
			mrids = append(mrids, feeder.Mrid)
		}
		queryGrid := s.srv.Store().GetGORMDB().WithContext(c).Model(&tbasepowergrid.TBasePowerGrid{})
		queryGrid = queryGrid.Where("feeder_mrid IN (?)", mrids)
		err := queryGrid.Find(&list).Error
		if err != nil {
			return list, err
		}
	}
	return list, nil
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
