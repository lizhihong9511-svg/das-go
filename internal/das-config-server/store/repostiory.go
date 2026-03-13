package store

import (
	"context"
	"git.utapp.cn/das-go/internal/das-config-server/api"
	"git.utapp.cn/das-go/internal/das-config-server/api/feeder"
	"git.utapp.cn/das-go/internal/das-config-server/api/region"
	"git.utapp.cn/das-go/internal/das-config-server/api/station"
	"git.utapp.cn/das-go/internal/das-config-server/api/subregion"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipmenttype"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasefeeder"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseradioarea"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseregion"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasestation"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasesubregion"
	"github.com/gin-gonic/gin"
)

// 设备表访问接口
type EquipmentRepository interface {
	PageOne(ctx context.Context, filter *api.EquipmentReq) ([]*api.EquipmentVO, int64, error)
	PageSecond(ctx *gin.Context, filter *api.EquipmentReq) ([]*api.EquipmentVO, int64, error)
	Delete(c *gin.Context, mrid string) (bool, error)
	BatchDelete(c *gin.Context, mrids []string) (bool, error)
	Add(c *gin.Context, t *tbaseequipment.TBaseEquipment) (bool, error)
	UpdateEquipment(c *gin.Context, t *tbaseequipment.TBaseEquipment) (bool, error)
}

type EquipmentTypeRepository interface {
	GetEquipmentTypeIds(ctx context.Context, equipmentClass int) ([]*tbaseequipmenttype.TBaseEquipmentType, error)
}

type StationRepository interface {
	Add(c *gin.Context, t *tbasestation.TBaseStation) (bool, error)
	Delete(c *gin.Context, id string) (bool, error)
	BatchDelete(c *gin.Context, mrids []string) (bool, error)
	List(c *gin.Context, subregionMrid string, level int, name string) ([]*tbasestation.TBaseStation, int64, error)
	ListBySubregionChildMrid(c *gin.Context, subregionChildMrid string) ([]*tbasestation.TBaseStation, error)
	Page(c *gin.Context, dto *station.StationQueryDTO) ([]*station.StationPageVO, int64, error)
	GetStationList(c *gin.Context, dto *station.StationQueryDTO) ([]*station.StationPageVO, int64, error)
	BatchCreateOrUpdate(c *gin.Context, stations []tbasestation.TBaseStation) (bool, error)
	Update(c *gin.Context, t *tbasestation.TBaseStation) (bool, error)
}

type RegionRepository interface {
	Add(c *gin.Context, t *tbaseregion.TBaseRegion) (bool, error)
	Update(c *gin.Context, t *tbaseregion.TBaseRegion) (bool, error)
	Delete(c *gin.Context, mrid string) (bool, error)
	BatchDelete(c *gin.Context, mrids []string) (bool, error)
	List(c *gin.Context, name string, aliasName string) ([]*tbaseregion.TBaseRegion, error)
	Page(c *gin.Context, dto region.RegionPageQueryDTO) ([]*tbaseregion.TBaseRegion, int64, error)
	ListRegion(c *gin.Context, dto region.RegionPageQueryDTO) ([]*tbaseregion.TBaseRegion, error)
}

type SubregionRepository interface {
	Add(c *gin.Context, t *tbasesubregion.TBaseSubregion) (bool, error)
	Update(c *gin.Context, t *tbasesubregion.TBaseSubregion) (bool, error)
	Delete(c *gin.Context, mrid string) (bool, error)
	BatchDelete(c *gin.Context, mrids []string) (bool, error)
	List(c *gin.Context, mrid string, name string, aliasName string) ([]*subregion.SubregionVO, error)
	GetSubregion(c *gin.Context, mrid string) (*subregion.SubregionVO, error)
	Page(c *gin.Context, dto *subregion.SubregionQueryDTO) ([]*subregion.SubregionVO, int, error)
	ListSubregion(c *gin.Context, dto *subregion.SubregionQueryDTO) ([]*subregion.SubregionVO, error)
	//通过父级mrid查询子区域列表
	GetSubregionByParentMrid(c *gin.Context, mrid string) ([]*subregion.SubregionVO, error)
	GetSubregionByStation(c *gin.Context, mrid string) (subregion.SubregionVO, error)
}

type FeederRepository interface {
	ListAll(c *gin.Context) ([]*tbasefeeder.TBaseFeeder, error)
	//查询厂站下的馈线
	ListByStationMrid(c *gin.Context, stationMrid string) ([]*tbasefeeder.TBaseFeeder, error)
	Add(c *gin.Context, i *tbasefeeder.TBaseFeeder) (bool, error)
	Update(c *gin.Context, t *tbasefeeder.TBaseFeeder) (bool, error)
	Delete(c *gin.Context, mrid string) (bool, error)
	BatchDelete(c *gin.Context, mrids []string) (bool, error)
	List(c *gin.Context, f *feeder.FeederQueryDTO) ([]*tbasefeeder.TBaseFeeder, error)
	GetFeeder(c *gin.Context, mrid string) (*tbasefeeder.TBaseFeeder, error)
	GetAllFeeder(c *gin.Context, f *feeder.FeederQueryDTO) ([]*tbasefeeder.TBaseFeeder, error)
	PageNew(c *gin.Context, f *feeder.FeederQueryDTO) ([]*tbasefeeder.TBaseFeeder, int, error)
	BatchCreateOrUpdate(c *gin.Context, feeders []tbasefeeder.TBaseFeeder) (bool, error)
	ListByMridList(c *gin.Context, f *feeder.FeederQueryDTO) ([]*tbasefeeder.TBaseFeeder, error)
	Page(c *gin.Context, f *feeder.FeederQueryDTO) ([]*tbasefeeder.TBaseFeeder, int, error)
}

type RadioAreaRepository interface {
	ListAll(c *gin.Context) ([]*tbaseradioarea.TBaseRadioArea, error)
}
