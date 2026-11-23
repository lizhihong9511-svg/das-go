package database

import (
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/feeder"
	"git.utapp.cn/das-go/internal/das-config-server/api/subregion"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tbasefeeder"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/code"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type feederRepository struct {
	db *gorm.DB
}

// feederUpdatableColumns 馈线可更新字段列表（单条更新使用）。
//
// 使用 Select 显式指定更新列的原因：
//  1. Updates 传结构体时 GORM 默认会跳过零值字段，导致 type=0、object_case_flag=0、
//     alias_name="" 等"被清零/清空"的变更无法落库；
//  2. 显式列表同时限定了可写范围，mrid（主键）不会被误更新。
//
// 注意：object_case（模型实例 XML）体积大且由模型模板生成，前端编辑时不一定回传，
// 为空时会在 buildFeederUpdateColumns 中被剔除，避免把库中已有值清空
// （详见该函数注释）。
var feederUpdatableColumns = []string{
	tbasefeeder.ColName, tbasefeeder.ColAliasName, tbasefeeder.ColDescription,
	tbasefeeder.ColPrefix, tbasefeeder.ColStationMrid, tbasefeeder.ColVoltageBaseMrid,
	tbasefeeder.ColBusMrid, tbasefeeder.ColMonitorGraph, tbasefeeder.ColActiveBalanceGraph,
	tbasefeeder.ColReactivePowerControlGraph, tbasefeeder.ColSubregionMrid, tbasefeeder.ColRegionMrid,
	tbasefeeder.ColObjectCase, tbasefeeder.ColType, tbasefeeder.ColObjectCaseFlag,
}

// buildFeederUpdateColumns 根据入参生成实际参与更新的列清单。
//
// object_case（模型实例 XML）为空、object_case_flag（模型模板变化标识）为 0 时，
// 直接把该列从清单中剔除，
// 依赖 GORM 的 restricted 机制（Select 非 "*" 时，未列入的列不会进入 SET），
// 从而保留库中已有值，避免把模型实例 XML、模板变化标识清空。
func buildFeederUpdateColumns(t *tbasefeeder.TBaseFeeder) []string {
	columns := make([]string, 0, len(feederUpdatableColumns))
	for _, col := range feederUpdatableColumns {
		switch col {
		case tbasefeeder.ColObjectCase:
			if t == nil || t.ObjectCase == "" {
				continue
			}
		case tbasefeeder.ColObjectCaseFlag:
			if t == nil || t.ObjectCaseFlag == 0 {
				continue
			}
		}
		columns = append(columns, col)
	}
	return columns
}

func NewFeederRepository(ds *datastore) store.FeederRepository {
	return &feederRepository{
		db: ds.db,
	}
}

func (r *feederRepository) GetRouteByMrid(c *gin.Context, mrid string) (subregion.RouteVo, error) {
	var routeVo subregion.RouteVo

	err := r.db.WithContext(c).
		Table("t_base_feeder AS A").
		Select(`
			A.mrid AS feeder_mrid,
			A.name AS feeder_name,
			B.parent_mrid AS subregion_area_mrid,
			B.name AS child_name,
			E.subregion_child_mrid AS child_mrid,
			D.name AS subregion_area_name,
			A.region_mrid AS region_mrid,
			C.name AS region_mrid,
			A.station_mrid AS station_mrid,
			E.name AS station_name`).
		Joins("LEFT JOIN t_base_station AS E ON E.mrid = A.station_mrid").
		Joins("LEFT JOIN t_base_subregion AS B ON B.mrid = E.subregion_child_mrid").
		Joins("LEFT JOIN t_base_subregion AS D ON D.mrid = B.parent_mrid").
		Joins("LEFT JOIN t_base_region AS C ON C.mrid = A.region_mrid").
		Where("A.mrid = ?", mrid).
		Scan(&routeVo).Error

	if err != nil {
		return routeVo, err
	}

	return routeVo, nil
}

func (r *feederRepository) GetByName(c *gin.Context, name string) (*tbasefeeder.TBaseFeeder, error) {
	var feederRes *tbasefeeder.TBaseFeeder
	query := r.db.WithContext(c).Model(&tbasefeeder.TBaseFeeder{})
	result := query.Where("name = ?", name).First(&feederRes)
	if result.Error != nil {
		return nil, result.Error
	}
	return feederRes, nil
}

func (r *feederRepository) GetFeederByPsrType(c *gin.Context, psrType string) (*tbasefeeder.TBaseFeeder, error) {
	var feederRes *tbasefeeder.TBaseFeeder
	query := r.db.WithContext(c).Model(&tbasefeeder.TBaseFeeder{})
	result := query.Where("psr_type = ?", psrType).First(&feederRes)
	if result.Error != nil {
		return nil, result.Error
	}
	return feederRes, nil
}

func (r *feederRepository) GetAllMrid(c *gin.Context) []*string {
	var mrids []*string
	query := r.db.WithContext(c).Model(&tbasefeeder.TBaseFeeder{})
	result := query.Pluck("mrid", &mrids)
	if result.Error != nil {
		return nil
	}
	return mrids
}

func (r *feederRepository) ListAll(context *gin.Context) ([]*tbasefeeder.TBaseFeeder, error) {
	var feeders []*tbasefeeder.TBaseFeeder
	query := r.db.WithContext(context).Model(&tbasefeeder.TBaseFeeder{})
	result := query.Find(&feeders)
	if result.Error != nil {
		return nil, result.Error
	}
	return feeders, nil
}

func (r *feederRepository) ListByStationMrid(context *gin.Context, stationMrid string) ([]*tbasefeeder.TBaseFeeder, error) {
	var feeders []*tbasefeeder.TBaseFeeder
	query := r.db.WithContext(context).Model(&tbasefeeder.TBaseFeeder{})
	result := query.Where("station_mrid = ?", stationMrid).Find(&feeders)
	if result.Error != nil {
		return nil, result.Error
	}
	return feeders, nil
}

func (r *feederRepository) Add(context *gin.Context, i *tbasefeeder.TBaseFeeder) (bool, error) {
	var countMrid int64
	var countName int64
	r.db.WithContext(context).Model(&tbasefeeder.TBaseFeeder{}).Where("mrid = ?", i.Mrid).Count(&countMrid)
	r.db.WithContext(context).Model(&tbasefeeder.TBaseFeeder{}).Where("name = ?", i.Name).Count(&countName)
	if countMrid > 0 || countName > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "mrid或name已存在")
	}
	result := r.db.WithContext(context).Model(&tbasefeeder.TBaseFeeder{}).Create(i)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *feederRepository) Update(context *gin.Context, t *tbasefeeder.TBaseFeeder) (bool, error) {
	// 使用 Select 指定需要更新的字段，保证零值字段（如 type=0、object_case_flag=0、alias_name=""）也能被更新，
	// 同时限定可写范围，mrid（主键）不会被误更新
	result := r.db.WithContext(context).
		Model(&tbasefeeder.TBaseFeeder{}).
		Where("mrid = ?", t.Mrid).
		Select(buildFeederUpdateColumns(t)).
		Updates(t)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *feederRepository) Delete(context *gin.Context, mrid string) (bool, error) {
	result := r.db.WithContext(context).Model(&tbasefeeder.TBaseFeeder{}).Where("mrid = ?", mrid).Delete(&tbasefeeder.TBaseFeeder{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *feederRepository) BatchDelete(context *gin.Context, mrids []string) (bool, error) {
	result := r.db.WithContext(context).Model(&tbasefeeder.TBaseFeeder{}).Where("mrid in (?)", mrids).Delete(&tbasefeeder.TBaseFeeder{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *feederRepository) List(context *gin.Context, f *feeder.FeederQueryDTO) ([]*tbasefeeder.TBaseFeeder, error) {
	var feeders []*tbasefeeder.TBaseFeeder
	query := r.db.WithContext(context).Model(&tbasefeeder.TBaseFeeder{})
	if f.RegionMrid != "" {
		query = query.Where("region_mrid = ?", f.RegionMrid)
	}
	if f.StationMrid != "" {
		query = query.Where("station_mrid = ?", f.StationMrid)
	}
	if f.SubRegionMrid != "" {
		query = query.Where("subregion_mrid = ?", f.SubRegionMrid)
	}
	if f.BusMrid != "" {
		query = query.Where("bus_mrid = ?", f.BusMrid)
	}
	if f.MridSet != nil && len(f.MridSet) > 0 {
		query = query.Where("mrid in (?)", f.MridSet)
	}
	if f.Keyword != "" {
		keyword := "%" + f.Keyword + "%"
		query = query.Where("name LIKE ? or alias_name LIKE ? or description LIKE ?", keyword, keyword, keyword)
	}
	result := query.Find(&feeders)
	if result.Error != nil {
		return nil, result.Error
	}
	return feeders, nil
}

func (r *feederRepository) GetFeeder(context *gin.Context, mrid string) (*tbasefeeder.TBaseFeeder, error) {
	var feeder *tbasefeeder.TBaseFeeder
	query := r.db.WithContext(context).Model(&tbasefeeder.TBaseFeeder{}).Where("mrid = ?", mrid).First(&feeder)
	if err := query.First(&feeder).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return feeder, nil
}

func (r *feederRepository) GetAllFeeder(c *gin.Context, f *feeder.FeederQueryDTO) ([]*tbasefeeder.TBaseFeeder, error) {
	var feeders []*tbasefeeder.TBaseFeeder
	query := r.db.WithContext(c).Model(&tbasefeeder.TBaseFeeder{})
	if f.RegionMrid != "" {
		query = query.Where("region_mrid = ?", f.RegionMrid)
	}
	if f.StationMrid != "" {
		query = query.Where("station_mrid = ?", f.StationMrid)
	}
	if f.SubRegionMrid != "" {
		query = query.Where("subregion_mrid = ?", f.SubRegionMrid)
	}
	if f.Type != 0 {
		query = query.Where("type = ?", f.Type)
	}
	if f.BusMrid != "" {
		query = query.Where("bus_mrid = ?", f.BusMrid)
	}
	if f.Keyword != "" {
		keyword := "%" + f.Keyword + "%"
		query = query.Where("name LIKE ? or alias_name LIKE ? or description LIKE ?", keyword, keyword, keyword)
	}
	result := query.Find(&feeders)
	if result.Error != nil {
		return nil, result.Error
	}
	return feeders, nil
}

func (r *feederRepository) PageNew(c *gin.Context, f *feeder.FeederQueryDTO) ([]*tbasefeeder.TBaseFeeder, int, error) {
	var feeders []*tbasefeeder.TBaseFeeder
	query := r.db.WithContext(c).Model(&tbasefeeder.TBaseFeeder{})
	if f.RegionMrid != "" {
		query = query.Where("region_mrid = ?", f.RegionMrid)
	}
	if f.StationMrid != "" {
		query = query.Where("station_mrid = ?", f.StationMrid)
	}
	if f.SubRegionMrid != "" {
		query = query.Where("subregion_mrid = ?", f.SubRegionMrid)
	}
	// 通过 subregion_child_mrid 查询厂站表获取厂站 mrid 列表，加入条件
	if f.SubregionChildMrid != "" {
		// 子查询：根据 subregion_child_mrid 查询厂站表获取厂站 mrid 列表
		subQuery := r.db.WithContext(c).
			Table("t_base_station").
			Select("mrid").
			Where("subregion_child_mrid = ?", f.SubregionChildMrid)
		query = query.Where("station_mrid IN (?)", subQuery)
	}
	if f.BusMrid != "" {
		query = query.Where("bus_mrid = ?", f.BusMrid)
	}
	if f.Keyword != "" {
		keyword := "%" + f.Keyword + "%"
		query = query.Where("name LIKE ? or alias_name LIKE ? or description LIKE ? or mrid LIKE ?", keyword, keyword, keyword, keyword)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}
	//查询数据
	pageConf := gormutil.GetLimitAndOffset(f.Page, f.Rows)
	if err := query.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Order("mrid desc").
		Find(&feeders).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}
	return feeders, int(total), nil
}

func (r *feederRepository) Page(c *gin.Context, f *feeder.FeederQueryDTO) ([]*tbasefeeder.TBaseFeeder, int, error) {
	var feeders []*tbasefeeder.TBaseFeeder
	query := r.db.WithContext(c).Model(&tbasefeeder.TBaseFeeder{})
	if f.RegionMrid != "" {
		query = query.Where("region_mrid = ?", f.RegionMrid)
	}
	if f.StationMrid != "" {
		query = query.Where("station_mrid = ?", f.StationMrid)
	}
	if f.SubRegionMrid != "" {
		query = query.Where("subregion_mrid = ?", f.SubRegionMrid)
	}
	if f.BusMrid != "" {
		query = query.Where("bus_mrid = ?", f.BusMrid)
	}
	if f.Keyword != "" {
		keyword := "%" + f.Keyword + "%"
		query = query.Where("name LIKE ? or alias_name LIKE ? or description LIKE ? or mrid LIKE ?", keyword, keyword, keyword, keyword)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("查询总数失败: %w", err)
	}
	//查询数据
	pageConf := gormutil.GetLimitAndOffset(f.Page, f.Rows)
	if err := query.
		Limit(pageConf.Limit).
		Offset(pageConf.Offset).
		Order("mrid desc").
		Find(&feeders).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}
	return feeders, int(total), nil
}

func (r *feederRepository) BatchCreateOrUpdate(context *gin.Context, feeders []tbasefeeder.TBaseFeeder) (bool, error) {
	// 1. 参数验证
	if len(feeders) == 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "参数不能为空")
	}
	// 2. 验证必填字段
	for i, feederEntity := range feeders {
		if feederEntity.Mrid == "" {
			return false, errors.WithCode(code.ErrBusinessCode, fmt.Sprintf("第%d条数据MRID不能为空", i+1))
		}
		if feederEntity.Name == "" {
			return false, errors.WithCode(code.ErrBusinessCode, fmt.Sprintf("第%d条数据名称不能为空", i+1))
		}
	}

	// ===================== 【新增：不同MRID 同名判断】 =====================
	nameMap := make(map[string]string) // key=名称, value=mrid
	for _, s := range feeders {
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
	nameList := make([]string, 0, len(feeders))
	for _, s := range feeders {
		nameList = append(nameList, s.Name)
	}
	txTemp := r.db.WithContext(context).Model(&tbasefeeder.TBaseFeeder{}).
		Where("name IN (?)", nameList).
		Where("mrid NOT IN (?)", func() []string {
			mrids := make([]string, 0, len(feeders))
			for _, s := range feeders {
				mrids = append(mrids, s.Mrid)
			}
			return mrids
		}()).Count(&existCount)

	if txTemp.Error == nil && existCount > 0 {
		return false, errors.WithCode(code.ErrBusinessCode, "数据库中已存在相同名称（不同MRID），请修改后重试")
	}
	// 3. 开启事务
	tx := r.db.WithContext(context).Begin()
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
			"name", "alias_name", "description",
			"prefix", "region_mrid", "subregion_mrid",
			"station_mrid", "bus_mrid",
			"monitor_graph", "active_balance_graph", "reactive_power_control_graph", "type",
		}),
	}).CreateInBatches(feeders, 200).Error // 每批200条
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

func (r *feederRepository) ListByMridList(c *gin.Context, f *feeder.FeederQueryDTO) ([]*tbasefeeder.TBaseFeeder, error) {
	var feeders []*tbasefeeder.TBaseFeeder
	query := r.db.WithContext(c).Model(&tbasefeeder.TBaseFeeder{})
	if f.MridSet != nil && len(f.MridSet) > 0 {
		query = query.Where("mrid in (?)", f.MridSet)
	}
	if f.RegionMrid != "" {
		query = query.Where("region_mrid = ?", f.RegionMrid)
	}
	if f.StationMrid != "" {
		query = query.Where("station_mrid = ?", f.StationMrid)
	}
	if f.SubRegionMrid != "" {
		query = query.Where("subregion_mrid = ?", f.SubRegionMrid)
	}
	if f.BusMrid != "" {
		query = query.Where("bus_mrid = ?", f.BusMrid)
	}
	if f.Keyword != "" {
		keyword := "%" + f.Keyword + "%"
		query = query.Where("name LIKE ? or alias_name LIKE ? or description LIKE ?", keyword, keyword, keyword)
	}
	if err := query.Find(&feeders).Error; err != nil {
		return nil, fmt.Errorf("查询数据失败: %w", err)
	}
	return feeders, nil
}
