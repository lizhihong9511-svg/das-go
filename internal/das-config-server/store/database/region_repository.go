package database

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/region"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseregion"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasesubregion"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type regionRepository struct {
	db *gorm.DB
}

func NewRegionRepository(ds *datastore) store.RegionRepository {
	return &regionRepository{
		db: ds.db,
	}
}

func (r *regionRepository) GetByName(c *gin.Context, name string) (*tbaseregion.TBaseRegion, error) {
	var regionRes tbaseregion.TBaseRegion
	result := r.db.WithContext(c).Where("name = ?", name).First(&regionRes)
	if result.Error != nil {
		return nil, result.Error
	}
	return &regionRes, nil
}

func (r *regionRepository) GetAllMrid(c *gin.Context) []*string {
	var mrids []*string
	result := r.db.WithContext(c).Model(&tbaseregion.TBaseRegion{}).Pluck("mrid", &mrids)
	if result.Error != nil {
		return nil
	}
	return mrids
}

func (r *regionRepository) Add(context *gin.Context, t *tbaseregion.TBaseRegion) (bool, error) {
	var countMrid int64
	var countName int64
	r.db.WithContext(context).Model(&tbaseregion.TBaseRegion{}).Where("mrid = ?", t.Mrid).Count(&countMrid)
	r.db.WithContext(context).Model(&tbaseregion.TBaseRegion{}).Where("name = ?", t.Name).Count(&countName)
	if countMrid > 0 || countName > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "MRID或名称已存在")
	}
	result := r.db.WithContext(context).Create(t)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *regionRepository) Update(context *gin.Context, t *tbaseregion.TBaseRegion) (bool, error) {
	result := r.db.WithContext(context).Save(t)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *regionRepository) Delete(context *gin.Context, mrid string) (bool, error) {
	var subCount int64
	if err := r.db.WithContext(context).
		Model(&tbasesubregion.TBaseSubregion{}).
		Where("region_mrid = ?", mrid).
		Count(&subCount).Error; err != nil {
		return false, err
	}
	if subCount > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "存在关联子区域数据")
	}
	var equipmentCount int64
	if err := r.db.WithContext(context).
		Model(&tbaseequipment.TBaseEquipment{}).
		Where("region_mrid = ?", mrid).
		Count(&equipmentCount).Error; err != nil {
		return false, err
	}
	if equipmentCount > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "存在关联设备数据")
	}
	result := r.db.WithContext(context).Where("mrid = ?", mrid).Delete(&tbaseregion.TBaseRegion{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *regionRepository) BatchDelete(context *gin.Context, mrids []string) (bool, error) {
	var subCount int64
	if err := r.db.WithContext(context).
		Model(&tbasesubregion.TBaseSubregion{}).
		Where("region_mrid in (?)", mrids).
		Count(&subCount).Error; err != nil {
		return false, err
	}
	if subCount > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "存在关联子区域数据")
	}
	var equipmentCount int64
	if err := r.db.WithContext(context).
		Model(&tbaseequipment.TBaseEquipment{}).
		Where("region_mrid in (?)", mrids).
		Count(&equipmentCount).Error; err != nil {
		return false, err
	}
	if equipmentCount > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "存在关联设备数据")
	}
	result := r.db.WithContext(context).Where("mrid in (?)", mrids).Delete(&tbaseregion.TBaseRegion{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *regionRepository) List(context *gin.Context, name string, aliasName string) ([]*tbaseregion.TBaseRegion, error) {
	var regions []*tbaseregion.TBaseRegion
	// 构建基础查询
	query := r.db.WithContext(context).Model(&tbaseregion.TBaseRegion{})
	if name != "" {
		name = "%" + name + "%"
		query.Where("name like ?", name)
	}
	if aliasName != "" {
		aliasName = "%" + aliasName + "%"
		query.Where("alias_name like ?", aliasName)
	}
	result := query.Find(&regions)
	if result.Error != nil {
		return []*tbaseregion.TBaseRegion{}, result.Error
	}
	return regions, result.Error
}

func (r *regionRepository) Page(c *gin.Context, dto region.RegionPageQueryDTO) ([]*tbaseregion.TBaseRegion, int64, error) {
	var total int64
	query := r.db.WithContext(c).Model(&tbaseregion.TBaseRegion{})
	if dto.Name != "" {
		query.Where("name like ?", "%"+dto.Name+"%")
	}
	if dto.AliasName != "" {
		query.Where("alias_name like ?", "%"+dto.AliasName+"%")
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}
	//查询数据
	var records []*tbaseregion.TBaseRegion
	pageConf := gormutil.GetLimitAndOffset(dto.Page, dto.Rows)
	if err := query.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Order("mrid desc").
		Find(&records).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}
	return records, total, nil
}

func (r *regionRepository) ListRegion(c *gin.Context, dto region.RegionPageQueryDTO) ([]*tbaseregion.TBaseRegion, error) {
	var regions []*tbaseregion.TBaseRegion
	query := r.db.WithContext(c).Model(&tbaseregion.TBaseRegion{})
	if dto.MridSet != nil && len(dto.MridSet) > 0 {
		query.Where("mrid in (?)", dto.MridSet)
	}
	if dto.Name != "" {
		query.Where("name like ?", "%"+dto.Name+"%")
	}
	if dto.AliasName != "" {
		query.Where("alias_name like ?", "%"+dto.AliasName+"%")
	}
	if err := query.Find(&regions).Error; err != nil {
		return nil, fmt.Errorf("查询数据失败: %w", err)
	}
	return regions, nil
}
