package database

import (
	"context"
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/dataquery_api"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"gorm.io/gorm"
)

type ycRepository struct {
	db *gorm.DB
}

func NewYcRepository(ds *datastore) store.YcRepository {
	return &ycRepository{
		db: ds.db,
	}
}

func (r *ycRepository) PageQuery(ctx context.Context, page int64, rows int64, stationMrid string, equipmentMrids []string, types []int, keyword string) ([]*dataquery_api.YcPageVO, int, error) {
	// 1. 构建基础查询
	query := r.db.WithContext(ctx).Table("t_scada_yc AS yc").
		Select("yc.*, " +
			"equipment.name AS equipment_name, " +
			"equipment.description AS equipment_description, " +
			"station.name AS station_name, " +
			"station.description AS station_description").
		Joins("LEFT JOIN t_base_station AS station ON yc.station_mrid = station.mrid").
		Joins("LEFT JOIN t_base_equipment AS equipment ON yc.equipment_mrid = equipment.mrid").
		Order("yc.mrid asc")

	// 2. 应用筛选条件
	query = r.applyFilters(query, stationMrid, equipmentMrids, types, keyword)

	// 3. 统计总数
	countQuery := r.db.WithContext(ctx).Table("t_scada_yc AS yc").
		Joins("LEFT JOIN t_base_station AS station ON yc.station_mrid = station.mrid").
		Joins("LEFT JOIN t_base_equipment AS equipment ON yc.equipment_mrid = equipment.mrid")
	countQuery = r.applyFilters(countQuery, stationMrid, equipmentMrids, types, keyword)

	var total int64
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("统计遥测数据总数失败: %w", err)
	}

	// 4. 分页查询数据
	var ycList []*dataquery_api.YcPageVO
	pageConf := gormutil.GetLimitAndOffset(&page, &rows)
	if err := query.Limit(pageConf.Limit).Offset(pageConf.Offset).Order("yc.mrid ASC").Find(&ycList).Error; err != nil {
		return nil, 0, fmt.Errorf("查询遥测数据失败: %w", err)
	}

	return ycList, int(total), nil
}

func (r *ycRepository) ListQuery(ctx context.Context, stationMrid string, equipmentMrids []string, types []int, keyword string) ([]*dataquery_api.YcPageVO, error) {
	// 1. 构建基础查询
	query := r.db.WithContext(ctx).Table("t_scada_yc AS yc").
		Select("yc.*, " +
			"equipment.name AS equipment_name, " +
			"equipment.description AS equipment_description, " +
			"station.name AS station_name, " +
			"station.description AS station_description").
		Joins("LEFT JOIN t_base_station AS station ON yc.station_mrid = station.mrid").
		Joins("LEFT JOIN t_base_equipment AS equipment ON yc.equipment_mrid = equipment.mrid").
		Order("yc.mrid asc")

	// 2. 应用筛选条件
	query = r.applyFilters(query, stationMrid, equipmentMrids, types, keyword)

	// 3. 查询数据
	var ycList []*dataquery_api.YcPageVO
	if err := query.Order("yc.mrid ASC").Find(&ycList).Error; err != nil {
		return nil, fmt.Errorf("查询遥测数据失败: %w", err)
	}

	return ycList, nil
}

// PageQueryByEquipment 按设备分页查询遥测配置
// 对应 Java: getDtYcPageStatus 中 LambdaQueryWrapper.eq(equipmentMrid) + and(like name or like mrid)
func (r *ycRepository) PageQueryByEquipment(ctx context.Context, page int, rows int, equipmentMrid string, keyword string) ([]*dataquery_api.YcPageVO, int, error) {
	query := r.db.WithContext(ctx).Table("t_scada_yc AS yc").
		Select("yc.*, " +
			"equipment.name AS equipment_name, " +
			"equipment.description AS equipment_description, " +
			"station.name AS station_name, " +
			"station.description AS station_description").
		Joins("LEFT JOIN t_base_station AS station ON yc.station_mrid = station.mrid").
		Joins("LEFT JOIN t_base_equipment AS equipment ON yc.equipment_mrid = equipment.mrid")

	if equipmentMrid != "" {
		query = query.Where("yc.equipment_mrid = ?", equipmentMrid)
	}

	if keyword != "" {
		// 括号包裹 OR 条件，避免与上面的等值条件相互拆散
		kw := "%" + keyword + "%"
		query = query.Where("(yc.name LIKE ? ESCAPE '\\' OR yc.mrid LIKE ? ESCAPE '\\')", kw, kw)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if page <= 0 {
		page = 1
	}
	if rows <= 0 {
		rows = 10
	}
	offset := (page - 1) * rows

	ycPageVOs := make([]*dataquery_api.YcPageVO, 0)
	if err := query.Order("yc.mrid ASC").Offset(offset).Limit(rows).Find(&ycPageVOs).Error; err != nil {
		return nil, 0, err
	}

	return ycPageVOs, int(total), nil
}

// applyFilters 应用筛选条件
func (r *ycRepository) applyFilters(query *gorm.DB, stationMrid string, equipmentMrids []string, types []int, keyword string) *gorm.DB {
	if stationMrid != "" {
		query = query.Where("yc.station_mrid = ?", stationMrid)
	}

	if len(equipmentMrids) > 0 {
		query = query.Where("yc.equipment_mrid IN ?", equipmentMrids)
	}

	if len(types) > 0 {
		query = query.Where("yc.type IN ?", types)
	}

	if keyword != "" {
		kw := "%" + keyword + "%"
		query = query.Where("(yc.name LIKE ? ESCAPE '\\' OR yc.mrid LIKE ? ESCAPE '\\')", kw, kw)
	}

	return query
}

// ... existing code ...
