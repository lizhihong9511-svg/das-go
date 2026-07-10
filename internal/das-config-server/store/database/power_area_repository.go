package database

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/power_area"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasepowerarea"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type powerAreaRepository struct {
	db *gorm.DB
}

func NewPowerAreaRepository(ds *datastore) store.PowerAreaRepository {
	return &powerAreaRepository{
		db: ds.db,
	}
}

func (r *powerAreaRepository) Add(c *gin.Context, t *tbasepowerarea.TBasePowerArea) (bool, error) {
	var countMrid int64
	var countName int64
	r.db.WithContext(c).Model(&tbasepowerarea.TBasePowerArea{}).Where("mrid = ?", t.Mrid).Count(&countMrid)
	r.db.WithContext(c).Model(&tbasepowerarea.TBasePowerArea{}).Where("name = ?", t.Name).Count(&countName)
	if countMrid > 0 || countName > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "MRID或名称已存在")
	}
	result := r.db.WithContext(c).Create(t)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *powerAreaRepository) Update(c *gin.Context, t *tbasepowerarea.TBasePowerArea) (bool, error) {
	result := r.db.WithContext(c).Model(&tbasepowerarea.TBasePowerArea{}).Where("mrid = ?", t.Mrid).Updates(t)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *powerAreaRepository) Delete(c *gin.Context, mrid string) (bool, error) {
	result := r.db.WithContext(c).Model(&tbasepowerarea.TBasePowerArea{}).Where("mrid = ?", mrid).Delete(&tbasepowerarea.TBasePowerArea{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *powerAreaRepository) BatchDelete(c *gin.Context, list []string) (bool, error) {
	result := r.db.WithContext(c).Model(&tbasepowerarea.TBasePowerArea{}).Where("mrid in (?)", list).Delete(&tbasepowerarea.TBasePowerArea{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *powerAreaRepository) List(c *gin.Context, p *power_area.PowerAreaQueryDTO) ([]*tbasepowerarea.TBasePowerArea, error) {
	var list []*tbasepowerarea.TBasePowerArea
	query := r.db.WithContext(c).Model(&tbasepowerarea.TBasePowerArea{})
	if p.SubregionMrid != "" {
		query = query.Where("subregion_mrid = ?", p.SubregionMrid)
	}
	if p.RadioAreaMrid != "" {
		query = query.Where("radio_area_mrid = ?", p.RadioAreaMrid)
	}
	if p.FeederMrid != "" {
		query = query.Where("feeder_mrid = ?", p.FeederMrid)
	}
	if p.Keyword != "" {
		keyword := "%" + p.Keyword + "%"
		query = query.Where("name LIKE ? OR alias_name LIKE ? OR description LIKE ?", keyword, keyword, keyword)
	}
	result := query.Find(&list)
	if result.Error != nil {
		return nil, result.Error
	}
	return list, nil
}

func (r *powerAreaRepository) ListByRegion(c *gin.Context, p *power_area.PowerAreaQueryDTO) ([]*tbasepowerarea.TBasePowerArea, error) {
	var list []*tbasepowerarea.TBasePowerArea
	var feederMrids []string
	feederQuery := r.db.WithContext(c).Table("t_base_feeder").Select("mrid")
	if p.RegionMrid != "" {
		feederQuery = feederQuery.Where("region_mrid = ?", p.RegionMrid)
	}
	if p.SubregionMrid != "" {
		feederQuery = feederQuery.Where("subregion_mrid = ?", p.SubregionMrid)
	}
	if p.StationMrid != "" {
		feederQuery = feederQuery.Where("station_mrid = ?", p.StationMrid)
	}
	if err := feederQuery.Pluck("mrid", &feederMrids).Error; err != nil {
		return nil, err
	}

	// 2. 如果没有找到馈线，返回空列表
	if len(feederMrids) == 0 {
		return list, nil
	}
	// 3. 根据馈线MRID查询供区列表
	query := r.db.WithContext(c).Model(&tbasepowerarea.TBasePowerArea{}).
		Where("feeder_mrid IN (?)", feederMrids)

	result := query.Find(&list)
	if result.Error != nil {
		return nil, result.Error
	}

	return list, nil
}

func (r *powerAreaRepository) Page(c *gin.Context, p *power_area.PowerAreaPageDTO) ([]*tbasepowerarea.TBasePowerArea, int, error) {
	var list []*tbasepowerarea.TBasePowerArea
	query := r.db.WithContext(c).Model(&tbasepowerarea.TBasePowerArea{})
	if p.FeederMrid != "" {
		query = query.Where("feeder_mrid = ?", p.FeederMrid)
	}
	if p.Keyword != "" {
		keyword := "%" + p.Keyword + "%"
		query = query.Where("name LIKE ? OR alias_name LIKE ? OR description LIKE ?", keyword, keyword, keyword)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}
	//查询数据
	pageConf := gormutil.GetLimitAndOffset(p.Page, p.Rows)
	if err := query.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Order("mrid desc").
		Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}
	return list, int(total), nil
}

func (r *powerAreaRepository) GetById(c *gin.Context, id string) (*tbasepowerarea.TBasePowerArea, error) {
	var t tbasepowerarea.TBasePowerArea
	result := r.db.WithContext(c).Model(&tbasepowerarea.TBasePowerArea{}).Where("mrid = ?", id).First(&t)
	if result.Error != nil {
		return nil, result.Error
	}
	return &t, nil
}
