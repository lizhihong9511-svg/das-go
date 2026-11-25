package database

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/radio_area"
	"git.utapp.cn/das-go/internal/das-config-server/api/subregion"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbaseradioarea"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type radioAreaRepository struct {
	db *gorm.DB
}

// radioAreaUpdatableColumns 台区可更新字段列表（单条更新使用）。
//
// 使用 Select 显式指定更新列的原因：
//  1. Updates 传结构体时 GORM 默认会跳过零值字段，导致 type=0、object_case_flag=0、
//     alias_name="" 等"被清零/清空"的变更无法落库；
//  2. 显式列表同时限定了可写范围，mrid（主键）不会被误更新。
//
// 注意：object_case（模型实例 XML）、object_case_flag（模型模板变化标识）不在
// List/Page 查询返回的字段中，前端编辑时不一定回传，为空时会在
// buildRadioAreaUpdateColumns 中被剔除，避免把库中已有值清空
// （详见该函数注释）。
var radioAreaUpdatableColumns = []string{
	tbaseradioarea.ColName, tbaseradioarea.ColAliasName, tbaseradioarea.ColDescription,
	tbaseradioarea.ColPrefix, tbaseradioarea.ColStationMrid, tbaseradioarea.ColFeederMrid,
	tbaseradioarea.ColPowerAreaMrid, tbaseradioarea.ColPowerGridMrid, tbaseradioarea.ColPowerGridUnitMrid,
	tbaseradioarea.ColArea, tbaseradioarea.ColGraphMain, tbaseradioarea.ColGraphGf,
	tbaseradioarea.ColGraphCn, tbaseradioarea.ColGraphZq, tbaseradioarea.ColGraphCd,
	tbaseradioarea.ColGraphFh, tbaseradioarea.ColRegionMrid, tbaseradioarea.ColSubregionMrid,
	tbaseradioarea.ColType, tbaseradioarea.ColObjectCase, tbaseradioarea.ColObjectCaseFlag,
}

// buildRadioAreaUpdateColumns 根据入参生成实际参与更新的列清单。
//
// object_case（模型实例 XML）为空、object_case_flag（模型模板变化标识）为 0 时，
// 直接把该列从清单中剔除，依赖 GORM 的 restricted 机制
// （Select 非 "*" 时，未列入的列不会进入 SET），从而保留库中已有值，
// 避免把模型实例 XML、模板变化标识清空。
func buildRadioAreaUpdateColumns(area tbaseradioarea.TBaseRadioArea) []string {
	columns := make([]string, 0, len(radioAreaUpdatableColumns))
	for _, col := range radioAreaUpdatableColumns {
		switch col {
		case tbaseradioarea.ColObjectCase:
			if area.ObjectCase == "" {
				continue
			}
		}
		columns = append(columns, col)
	}
	return columns
}

func NewRadioAreaRepository(ds *datastore) store.RadioAreaRepository {
	return &radioAreaRepository{
		db: ds.db,
	}
}

func (r *radioAreaRepository) GetRouteByMrid(c *gin.Context, mrid string) (subregion.RouteVo, error) {
	var routeVo subregion.RouteVo

	err := r.db.WithContext(c).
		Table("t_base_radio_area AS A").
		Select(`
			A.mrid AS radio_area_mrid,
			A.name AS radio_area_name,
			B.mrid AS feeder_mrid,
			B.name AS feeder_name,
			C.mrid AS subregion_area_mrid,
			C.name AS subregion_area_name,
			D.mrid AS child_mrid,
			D.name AS child_name,
			E.mrid AS region_mrid,
			E.name AS region_name,
			F.mrid AS station_mrid,
			F.name AS station_name`).
		Joins("LEFT JOIN t_base_feeder AS B ON B.mrid = A.feeder_mrid").
		Joins("LEFT JOIN t_base_station AS F ON F.mrid = A.station_mrid").
		Joins("LEFT JOIN t_base_subregion AS C ON F.subregion_mrid = C.mrid").
		Joins("LEFT JOIN t_base_subregion AS D ON D.mrid = F.subregion_child_mrid").
		Joins("LEFT JOIN t_base_region AS E ON A.region_mrid = E.mrid").
		Where("A.mrid = ?", mrid).
		Scan(&routeVo).Error

	if err != nil {
		return routeVo, err
	}

	return routeVo, nil
}

func (r *radioAreaRepository) GetAllMrid(c *gin.Context) []*string {
	var mridList []*string
	result := r.db.WithContext(c).Model(&tbaseradioarea.TBaseRadioArea{}).Pluck("mrid", &mridList)
	if result.Error != nil {
		return nil
	}
	return mridList
}

func (r *radioAreaRepository) ListAll(c *gin.Context) ([]*tbaseradioarea.TBaseRadioArea, error) {
	var radioAreas []*tbaseradioarea.TBaseRadioArea
	query := r.db.WithContext(c).Model(&tbaseradioarea.TBaseRadioArea{}).
		Select("mrid, name, alias_name, description, graph_fh, prefix, region_mrid, " +
			"subregion_mrid, graph_main, graph_gf, graph_cn, graph_zq, graph_cd, " +
			"station_mrid, feeder_mrid, power_area_mrid, power_grid_mrid, " +
			"power_grid_unit_mrid, area, type")
	result := query.Find(&radioAreas)
	if result.Error != nil {
		return nil, result.Error
	}
	return radioAreas, nil
}

func (r *radioAreaRepository) Add(c *gin.Context, area tbaseradioarea.TBaseRadioArea) (bool, error) {
	var countName int64
	var countMrid int64
	r.db.WithContext(c).Model(&tbaseradioarea.TBaseRadioArea{}).Where("name = ?", area.Name).Count(&countName)
	r.db.WithContext(c).Model(&tbaseradioarea.TBaseRadioArea{}).Where("mrid = ?", area.Mrid).Count(&countMrid)
	if countName > 0 || countMrid > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "名称或MRID已存在")
	}
	result := r.db.WithContext(c).Model(&tbaseradioarea.TBaseRadioArea{}).Create(&area)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *radioAreaRepository) Update(c *gin.Context, area tbaseradioarea.TBaseRadioArea) (bool, error) {
	// 使用 Select 指定需要更新的字段，保证零值字段（如 type=0、alias_name=""）也能被更新，
	// 同时限定可写范围，mrid（主键）不会被误更新
	result := r.db.WithContext(c).
		Model(&tbaseradioarea.TBaseRadioArea{}).
		Where("mrid = ?", area.Mrid).
		Select(buildRadioAreaUpdateColumns(area)).
		Updates(area)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *radioAreaRepository) Delete(c *gin.Context, mrid string) (bool, error) {
	result := r.db.WithContext(c).Model(&tbaseradioarea.TBaseRadioArea{}).Where("mrid = ?", mrid).Delete(&tbaseradioarea.TBaseRadioArea{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *radioAreaRepository) BatchDelete(c *gin.Context, list []string) (bool, error) {
	result := r.db.WithContext(c).Model(&tbaseradioarea.TBaseRadioArea{}).Where("mrid in (?)", list).Delete(&tbaseradioarea.TBaseRadioArea{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *radioAreaRepository) List(c *gin.Context, dto radio_area.RadioAreaQueryDTO) ([]*tbaseradioarea.TBaseRadioArea, error) {
	var radioAreas []*tbaseradioarea.TBaseRadioArea
	query := r.db.WithContext(c).Model(&tbaseradioarea.TBaseRadioArea{}).
		Select("mrid, name, alias_name, description, graph_fh, prefix, region_mrid, " +
			"subregion_mrid, graph_main, graph_gf, graph_cn, graph_zq, graph_cd, " +
			"station_mrid, feeder_mrid, power_area_mrid, power_grid_mrid, " +
			"power_grid_unit_mrid, area, \"type\"")
	if dto.RegionMrid != "" {
		query = query.Where("region_mrid = ?", dto.RegionMrid)
	}
	if dto.SubregionMrid != "" {
		query = query.Where("subregion_mrid = ?", dto.SubregionMrid)
	}
	if dto.StationMrid != "" {
		query = query.Where("station_mrid = ?", dto.StationMrid)
	}
	if dto.FeederMrid != "" {
		query = query.Where("feeder_mrid = ?", dto.FeederMrid)
	}
	if dto.AreaMrid != "" {
		query = query.Where("area_mrid = ?", dto.AreaMrid)
	}
	if dto.GridMrid != "" {
		query = query.Where("grid_mrid = ?", dto.GridMrid)
	}
	if dto.GridUnitMrid != "" {
		query = query.Where("grid_unit_mrid = ?", dto.GridUnitMrid)
	}
	if dto.Keyword != "" {
		keyword := "%" + dto.Keyword + "%"
		query = query.Where("name like ? or mrid like ? or alias_name like ? or description like ?", keyword, keyword, keyword, keyword)
	}
	if dto.TypeList != nil && len(dto.TypeList) > 0 {
		query = query.Where(" type is null or type not in ? ", dto.TypeList)
	}
	result := query.Find(&radioAreas)
	if result.Error != nil {
		return nil, result.Error
	}
	return radioAreas, nil
}

func (r *radioAreaRepository) Page(c *gin.Context, dto radio_area.RadioAreaPageDTO) ([]*tbaseradioarea.TBaseRadioArea, int, error) {
	var radioAreas []*tbaseradioarea.TBaseRadioArea
	query := r.db.WithContext(c).Model(&tbaseradioarea.TBaseRadioArea{}).
		Select("mrid, name, alias_name, description, graph_fh, prefix, region_mrid, " +
			"subregion_mrid, graph_main, graph_gf, graph_cn, graph_zq, graph_cd, " +
			"station_mrid, feeder_mrid, power_area_mrid, power_grid_mrid, " +
			"power_grid_unit_mrid, area, \"type\"")
	if dto.RegionMrid != "" {
		query = query.Where("region_mrid = ?", dto.RegionMrid)
	}
	if dto.SubregionMrid != "" {
		query = query.Where("subregion_mrid = ?", dto.SubregionMrid)
	}
	if dto.StationMrid != "" {
		query = query.Where("station_mrid = ?", dto.StationMrid)
	}
	if dto.FeederMrid != "" {
		query = query.Where("feeder_mrid = ?", dto.FeederMrid)
	}
	//用于供区查询
	if dto.StationList != nil && len(dto.StationList) > 0 {
		query = query.Where("station_mrid in (?) ", dto.StationList)
	}
	if dto.Keyword != "" {
		keyword := "%" + dto.Keyword + "%"
		query = query.Where("name like ? or mrid like ? or alias_name like ? or description like ?", keyword, keyword, keyword, keyword)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}
	//查询数据
	pageConf := gormutil.GetLimitAndOffset(dto.Page, dto.Rows)
	if err := query.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Order("mrid desc").
		Find(&radioAreas).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}
	return radioAreas, int(total), nil
}

func (r *radioAreaRepository) BatchCreateOrUpdate(c *gin.Context, areas []tbaseradioarea.TBaseRadioArea) (bool, error) {
	// 1. 参数验证
	if len(areas) == 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "数据列表不能为空")
	}
	// 2. 验证必填字段
	for i, temp := range areas {
		if temp.Mrid == "" {
			return false, errors.WithCode(code.ErrBusinessCode, fmt.Sprintf("第%d条数据MRID不能为空", i+1))
		}
		if temp.Name == "" {
			return false, errors.WithCode(code.ErrBusinessCode, fmt.Sprintf("第%d条数据名称不能为空", i+1))
		}
	}

	// ===================== 【新增：不同MRID 同名判断】 =====================
	nameMap := make(map[string]string) // key=名称, value=mrid
	for _, s := range areas {
		name := s.Name
		mrid := s.Mrid

		// 检查名称是否已存在
		if existMrid, exists := nameMap[name]; exists {
			// 同名 != 同MRID → 报错
			if existMrid != mrid {
				return false, errors.WithCode(code.ErrBusinessCode, fmt.Sprintf("名称【%s】重复，不允许不同MRID使用相同名称", name))
			}
		} else {
			nameMap[name] = mrid
		}
	}

	// 可选：同时校验数据库中已存在的同名不同mrid
	var existCount int64
	nameList := make([]string, 0, len(areas))
	for _, s := range areas {
		nameList = append(nameList, s.Name)
	}
	txTemp := r.db.WithContext(c).Model(&tbaseradioarea.TBaseRadioArea{}).
		Where("name IN (?)", nameList).
		Where("mrid NOT IN (?)", func() []string {
			mrids := make([]string, 0, len(areas))
			for _, s := range areas {
				mrids = append(mrids, s.Mrid)
			}
			return mrids
		}()).Count(&existCount)

	if txTemp.Error == nil && existCount > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "数据库中已存在相同名称（不同MRID），请修改后重试")
	}
	// 3. 开启事务
	tx := r.db.WithContext(c).Begin()
	if tx.Error != nil {
		return false, fmt.Errorf("开启事务失败: %w", tx.Error)
	}
	// 确保事务回滚
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()
	// 5. 批量 Upsert
	err := tx.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "mrid"}}, // 根据 MRID 判断冲突
		DoUpdates: clause.AssignmentColumns([]string{
			"name", "alias_name", "description", "graph_fh",
			"prefix", "region_mrid", "subregion_mrid", "graph_main", "graph_gf", "graph_cn", "graph_zq", "graph_cd",
			"station_mrid", "feeder_mrid", "power_area_mrid", "power_grid_mrid", "power_grid_unit_mrid", "area", "type",
		}),
	}).CreateInBatches(areas, 200).Error // 每批200条
	if err != nil {
		tx.Rollback()
		return false, fmt.Errorf("批量保存失败: %w", err)
	}
	// 6. 提交事务
	if err := tx.Commit().Error; err != nil {
		return false, fmt.Errorf("提交事务失败: %w", err)
	}
	return true, nil
}

func (r *radioAreaRepository) ListByMridList(c *gin.Context, dto radio_area.RadioAreaQueryDTO) ([]*tbaseradioarea.TBaseRadioArea, error) {
	var radioAreas []*tbaseradioarea.TBaseRadioArea
	query := r.db.WithContext(c).Model(&tbaseradioarea.TBaseRadioArea{}).
		Select("mrid, name, alias_name, description, graph_fh, prefix, region_mrid, " +
			"subregion_mrid, graph_main, graph_gf, graph_cn, graph_zq, graph_cd, " +
			"station_mrid, feeder_mrid, power_area_mrid, power_grid_mrid, " +
			"power_grid_unit_mrid, area, \"type\"")
	if dto.MridSet != nil && len(dto.MridSet) > 0 {
		query = query.Where("mrid in (?) ", dto.MridSet)
	}
	if dto.RegionMrid != "" {
		query = query.Where("region_mrid = ?", dto.RegionMrid)
	}
	if dto.SubregionMrid != "" {
		query = query.Where("subregion_mrid = ?", dto.SubregionMrid)
	}
	if dto.StationMrid != "" {
		query = query.Where("station_mrid = ?", dto.StationMrid)
	}
	if dto.FeederMrid != "" {
		query = query.Where("feeder_mrid = ?", dto.FeederMrid)
	}
	if dto.Keyword != "" {
		keyword := "%" + dto.Keyword + "%"
		query = query.Where("name like ? or mrid like ? or alias_name like ? or description like ?", keyword, keyword, keyword, keyword)
	}
	result := query.Find(&radioAreas)
	if result.Error != nil {
		return nil, result.Error
	}
	return radioAreas, nil
}

func (r *radioAreaRepository) GetById(c *gin.Context, mrid string) (*tbaseradioarea.TBaseRadioArea, error) {
	var radioArea *tbaseradioarea.TBaseRadioArea
	result := r.db.WithContext(c).Model(&tbaseradioarea.TBaseRadioArea{}).Where("mrid = ?", mrid).First(&radioArea)
	if result.Error != nil {
		return nil, result.Error
	}
	return radioArea, nil
}
