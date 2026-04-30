package database

import (
	"context"
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/dataquery_api"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/das-go/internal/pkg/converter"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"gorm.io/gorm"
)

type statisticsCfgRepository struct {
	db *gorm.DB
}

func NewStatisticsCfgRepository(ds *datastore) store.StatisticsCfgRepository {
	return &statisticsCfgRepository{db: ds.db}
}

func (r *statisticsCfgRepository) PageQuery(c context.Context, page int64, rows int64, stationMrid string, equipmentMrids []string, types []int32, keyword string) ([]*dataquery_api.StatisticsPageVO, int, error) {
	query := r.db.WithContext(c).Table("t_statistics_cfg AS stat").
		Select("stat.*, " +
			"equipment.name AS equipment_name, " +
			"station.name AS station_name").
		Joins("LEFT JOIN t_base_station AS station ON stat.station_mrid = station.mrid").
		Joins("LEFT JOIN t_base_equipment AS equipment ON stat.equipment_mrid = equipment.mrid")

	if stationMrid != "" {
		query = query.Where("stat.station_mrid = ?", stationMrid)
	}

	if len(equipmentMrids) > 0 {
		query = query.Where("stat.equipment_mrid IN ?", equipmentMrids)
	}

	if len(types) > 0 {
		query = query.Where("stat.type IN ?", types)
	}

	if keyword != "" {
		kw := "%" + keyword + "%"
		query = query.Where("(stat.name LIKE ? ESCAPE '\\' OR stat.mrid LIKE ? ESCAPE '\\')", kw, kw)
	}

	var total int64
	countQuery := r.db.WithContext(c).Table("t_statistics_cfg AS stat").
		Joins("LEFT JOIN t_base_station AS station ON stat.station_mrid = station.mrid").
		Joins("LEFT JOIN t_base_equipment AS equipment ON stat.equipment_mrid = equipment.mrid").
		Order("stat.mrid asc")

	if stationMrid != "" {
		countQuery = countQuery.Where("stat.station_mrid = ?", stationMrid)
	}
	if len(equipmentMrids) > 0 {
		countQuery = countQuery.Where("stat.equipment_mrid IN ?", equipmentMrids)
	}
	if len(types) > 0 {
		countQuery = countQuery.Where("stat.type IN ?", types)
	}
	if keyword != "" {
		kw := "%" + keyword + "%"
		countQuery = countQuery.Where("(stat.name LIKE ? ESCAPE '\\' OR stat.mrid LIKE ? ESCAPE '\\')", kw, kw)
	}
	countQuery.Count(&total)

	var statisticsList []*dataquery_api.StatisticsPageVO
	pageConf := gormutil.GetLimitAndOffset(converter.Int64Ptr(page), converter.Int64Ptr(rows))
	if err := query.Limit(pageConf.Limit).Offset(pageConf.Offset).Order("stat.mrid ASC").Find(&statisticsList).Error; err != nil {
		return nil, 0, fmt.Errorf("查询数据失败: %w", err)
	}
	return statisticsList, int(total), nil
}
