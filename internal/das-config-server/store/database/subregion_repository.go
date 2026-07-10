package database

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/subregion"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseequipment"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasestation"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasesubregion"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type subregionRepository struct {
	db *gorm.DB
}

func NewSubregionRepository(ds *datastore) store.SubregionRepository {
	return &subregionRepository{
		db: ds.db,
	}
}

func (r *subregionRepository) GetRouteByEquipmentMrid(c *gin.Context, mrids []*string) ([]*subregion.EquipmentRouteVO, error) {
	var routeVo []*subregion.EquipmentRouteVO

	if len(mrids) == 0 {
		return routeVo, nil
	}

	// 将指针切片转换为字符串切片
	var mridStrings []string
	for _, mrid := range mrids {
		if mrid != nil {
			mridStrings = append(mridStrings, *mrid)
		}
	}

	if len(mridStrings) == 0 {
		return routeVo, nil
	}

	err := r.db.WithContext(c).
		Table("t_base_equipment AS A").
		Select(`
			A.mrid AS equipment_mrid,
			A.name AS equipment_name,
			B.mrid AS station_mrid,
			B.name AS station_name,
			C.mrid AS feeder_mrid,
			C.name AS feeder_name,
			D.mrid AS radio_area_mrid,
			D.name AS radio_area_name,
			E.mrid AS subregion_mrid,
			E.name AS subregion_name,
			F.mrid AS region_mrid,
			F.name AS region_name`).
		Joins("LEFT JOIN t_base_station AS B ON A.station_mrid = B.mrid").
		Joins("LEFT JOIN t_base_feeder AS C ON A.feeder_mrid = C.mrid").
		Joins("LEFT JOIN t_base_radio_area AS D ON A.radio_area_mrid = D.mrid").
		Joins("LEFT JOIN t_base_subregion AS E ON A.subregion_mrid = E.mrid").
		Joins("LEFT JOIN t_base_region AS F ON E.region_mrid = F.mrid").
		Where("A.mrid IN (?)", mridStrings).
		Scan(&routeVo).Error

	if err != nil {
		return routeVo, err
	}

	return routeVo, nil
}

func (r *subregionRepository) GetRouteByMrid(c *gin.Context, mrid string) (subregion.RouteVo, error) {
	var routeVo subregion.RouteVo

	err := r.db.WithContext(c).
		Table("t_base_subregion AS A").
		Select(`
			A.mrid AS child_mrid,
			A.name AS child_name,
			A.region_mrid AS region_mrid,
			C.name AS region_name,
			A.parent_mrid AS subregion_area_mrid,
			B.name AS subregion_area_name`).
		Joins("LEFT JOIN t_base_subregion AS B ON B.mrid = A.parent_mrid").
		Joins("LEFT JOIN t_base_region AS C ON C.mrid = A.region_mrid").
		Where("A.mrid = ?", mrid).
		Scan(&routeVo).Error

	if err != nil {
		return routeVo, err
	}

	return routeVo, nil
}

func (r *subregionRepository) GetByName(c *gin.Context, name string) (*tbasesubregion.TBaseSubregion, bool) {
	var t tbasesubregion.TBaseSubregion
	result := r.db.WithContext(c).First(&t, "name = ?", name)
	if result.Error != nil {
		return nil, false
	}
	return &t, true
}

func (r *subregionRepository) GetAllMrid(c *gin.Context) []*string {
	var mrids []*string
	result := r.db.WithContext(c).Model(&tbasesubregion.TBaseSubregion{}).Pluck("mrid", &mrids)
	if result.Error != nil {
		return nil
	}
	return mrids
}

func (r *subregionRepository) Add(context *gin.Context, t *tbasesubregion.TBaseSubregion) (bool, error) {
	var countMrid int64
	r.db.WithContext(context).Model(&tbasesubregion.TBaseSubregion{}).Where("mrid = ?", t.Mrid).Count(&countMrid)
	if countMrid > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "mrid已存在")
	}
	var count int64
	r.db.WithContext(context).Model(&tbasesubregion.TBaseSubregion{}).Where("name = ?", t.Name).Count(&count)
	if count > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "名称已存在")
	}
	result := r.db.WithContext(context).Create(t)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *subregionRepository) Update(context *gin.Context, t *tbasesubregion.TBaseSubregion) (bool, error) {
	result := r.db.WithContext(context).Save(t)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *subregionRepository) Delete(context *gin.Context, mrid string) (bool, error) {
	var stationCount int64
	if err := r.db.WithContext(context).
		Model(&tbasestation.TBaseStation{}).
		Where("subregion_mrid = ?", mrid).
		Count(&stationCount).Error; err != nil {
		return false, err
	}
	if stationCount > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "存在关联厂站数据")
	}
	var equipmentCount int64
	if err := r.db.WithContext(context).
		Model(&tbaseequipment.TBaseEquipment{}).
		Where("subregion_mrid = ?", mrid).
		Count(&equipmentCount).Error; err != nil {
		return false, err
	}
	if equipmentCount > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "存在关联设备数据")
	}
	result := r.db.WithContext(context).Where("mrid = ?", mrid).Delete(&tbasesubregion.TBaseSubregion{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *subregionRepository) BatchDelete(context *gin.Context, mrids []string) (bool, error) {
	var stationCount int64
	if err := r.db.WithContext(context).
		Model(&tbasestation.TBaseStation{}).
		Where("subregion_mrid in (?)", mrids).
		Count(&stationCount).Error; err != nil {
		return false, err
	}
	if stationCount > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "存在关联厂站数据")
	}
	var equipmentCount int64
	if err := r.db.WithContext(context).
		Model(&tbaseequipment.TBaseEquipment{}).
		Where("subregion_mrid in (?)", mrids).
		Count(&equipmentCount).Error; err != nil {
		return false, err
	}
	if equipmentCount > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "存在关联设备数据")
	}
	result := r.db.WithContext(context).Where("mrid in (?)", mrids).Delete(&tbasesubregion.TBaseSubregion{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *subregionRepository) List(context *gin.Context, mrid string, name string, aliasName string) ([]*subregion.SubregionVO, error) {
	var list []*subregion.SubregionVO
	query := r.db.WithContext(context).
		Table("t_base_subregion AS subregion").
		Select("subregion.*, region.name AS region_name").
		Joins("LEFT JOIN t_base_region AS region ON subregion.region_mrid = region.mrid").
		Where("(subregion.parent_mrid = '' OR subregion.parent_mrid IS NULL)")
	// 动态条件：regionMrid 模糊查询
	if mrid != "" {
		query = query.Where("subregion.region_mrid LIKE ?", "%"+mrid+"%")
	}
	// 动态条件：name 模糊查询
	if name != "" {
		query = query.Where("subregion.name LIKE ?", "%"+name+"%")
	}
	// 动态条件：aliasName 模糊查询
	if aliasName != "" {
		query = query.Where("subregion.alias_name LIKE ?", "%"+aliasName+"%")
	}
	if err := query.Find(&list).Error; err != nil {
		return nil, err
	}
	return list, nil
}

func (r *subregionRepository) GetSubregion(context *gin.Context, mrid string) (*subregion.SubregionVO, error) {
	var subregionVO *subregion.SubregionVO
	query := r.db.WithContext(context).Table("t_base_subregion").Where("mrid = ?", mrid)
	if err := query.First(&subregionVO).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return subregionVO, nil
}

func (r *subregionRepository) Page(context *gin.Context, dto *subregion.SubregionQueryDTO) ([]*subregion.SubregionVO, int, error) {
	var list []*subregion.SubregionVO
	var total int64
	query := r.db.WithContext(context).Table("t_base_subregion").
		Where("(parent_mrid = '' OR parent_mrid IS NULL)")
	if dto.RegionMrid != "" {
		query = query.Where("region_mrid = ?", dto.RegionMrid)
	}
	if dto.Name != "" {
		query = query.Where("name like ?", "%"+dto.Name+"%")
	}
	if dto.AliasName != "" {
		query = query.Where("alias_name like ?", "%"+dto.AliasName+"%")
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}
	//查询数据
	pageConf := gormutil.GetLimitAndOffset(dto.Page, dto.Rows)
	if err := query.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Order("mrid desc").
		Find(&list).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}
	return list, int(total), nil
}

func (r *subregionRepository) ListSubregion(c *gin.Context, dto *subregion.SubregionQueryDTO) ([]*subregion.SubregionVO, error) {
	var list []*subregion.SubregionVO
	query := r.db.WithContext(c).Table("t_base_subregion")
	if dto.MridSet != nil && len(dto.MridSet) > 0 {
		query.Where("mrid in (?)", dto.MridSet)

	}
	if dto.RegionMrid != "" {
		query.Where("region_mrid = ?", dto.RegionMrid)
	}
	if dto.Name != "" {
		query.Where("name like ?", "%"+dto.Name+"%")
	}
	if dto.AliasName != "" {
		query.Where("alias_name like ?", "%"+dto.AliasName+"%")
	}
	if err := query.Find(&list).Error; err != nil {
		return nil, fmt.Errorf("查询数据失败: %w", err)
	}
	return list, nil
}

func (r *subregionRepository) GetSubregionByParentMrid(c *gin.Context, mrid string) ([]*subregion.SubregionVO, error) {
	list := make([]*subregion.SubregionVO, 0)
	query := r.db.WithContext(c).Table("t_base_subregion").Where("parent_mrid != '' and parent_mrid IS NOT NULL")
	if mrid != "" {
		query = query.Where("parent_mrid = ?", mrid)
	}
	if err := query.Find(&list).Error; err != nil {
		return nil, fmt.Errorf("查询数据失败: %w", err)
	}
	return list, nil
}

func (r *subregionRepository) GetSubregionByStation(c *gin.Context, mrid string) (subregion.SubregionVO, error) {
	var subregionVO subregion.SubregionVO
	// 子查询：根据 stationMrid 获取 subregion_child_mrid
	subQuery := r.db.WithContext(c).
		Table("t_base_station").
		Select("subregion_child_mrid").
		Where("mrid = ?", mrid)

	// 主查询：根据子查询结果查询子区域信息
	query := r.db.WithContext(c).
		Table("t_base_subregion AS subregion").
		Select("subregion.mrid, subregion.name, subregion.alias_name, subregion.description, "+
			"subregion.path_name, subregion.path_alias_name, subregion.region_mrid, "+
			"subregion.graph_main, subregion.type, subregion.object_case_flag, "+
			"subregion.latitude, subregion.longitude, subregion.parent_mrid, subregion.graph_contact").
		Where("mrid = (?)", subQuery)

	if err := query.First(&subregionVO).Error; err != nil {
		return subregion.SubregionVO{}, fmt.Errorf("查询数据失败: %w", err)
	}
	return subregionVO, nil
}
func (r *subregionRepository) GetById(c *gin.Context, mrid string) (*tbasesubregion.TBaseSubregion, error) {
	var t tbasesubregion.TBaseSubregion
	if err := r.db.WithContext(c).First(&t, "mrid = ?", mrid).Error; err != nil {
		return nil, err
	}
	return &t, nil
}
