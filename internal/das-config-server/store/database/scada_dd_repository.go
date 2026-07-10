package database

import (
	"context"
	"fmt"
	"git.utapp.cn/das-go/internal/das-config-server/api/dataquery_api"
	"git.utapp.cn/das-go/internal/das-config-server/api/scada_api"
	"git.utapp.cn/das-go/internal/das-config-server/model/das-yfk/tscadadd"
	"git.utapp.cn/das-go/internal/das-config-server/store"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/errors"
	"git.utapp.cn/gdbds1a-team/gdbds1a-go/pkg-base/gormutil"
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type scadaDdRepository struct {
	db *gorm.DB
}

func NewScadaDdRepository(ds *datastore) store.ScadaDdRepository {
	return &scadaDdRepository{
		db: ds.db,
	}
}

func (r *scadaDdRepository) UpdatePointStation(c *gin.Context, mrid string, station string) (bool, error) {
	result := r.db.WithContext(c).Model(&tscadadd.TScadaDd{}).Where("equipment_mrid = ?", mrid).Update("station_mrid", station)
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *scadaDdRepository) PageByEquipmentMRID(ctx context.Context, page int64, rows int64, equipmentMrid string, keyword string) ([]*dataquery_api.DtYmVO, int, error) {
	// 1. 构建基础查询
	query := r.db.WithContext(ctx).Table("t_scada_dd AS dd").
		Select(`dd.name AS name_cn,
				dd.unit,
				dd.mrid,
				dd.type,
				dd.description`).
		Order("dd.mrid asc")

	// 2. 应用筛选条件
	if keyword != "" {
		query = query.Where("(dd.name LIKE ? ESCAPE '\\' OR dd.description LIKE ? ESCAPE '\\' OR dd.mrid LIKE ? ESCAPE '\\')", keyword, keyword, keyword)
	}

	if equipmentMrid != "" {
		query = query.Where("dd.equipment_mrid = ?", equipmentMrid)
	}

	// 3. 统计总数
	countQuery := r.db.WithContext(ctx).Table("t_scada_dd AS dd")
	if keyword != "" {
		countQuery = countQuery.Where("(dd.name LIKE ? ESCAPE '\\' OR dd.description LIKE ? ESCAPE '\\' OR dd.mrid LIKE ? ESCAPE '\\')", keyword, keyword, keyword)
	}
	if equipmentMrid != "" {
		countQuery = countQuery.Where("dd.equipment_mrid = ?", equipmentMrid)
	}

	var total int64
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("统计遥脉数据总数失败: %w", err)
	}

	// 4. 分页查询
	var ddList []*dataquery_api.DtYmVO
	pageConf := gormutil.GetLimitAndOffset(&page, &rows)
	if err := query.Limit(pageConf.Limit).Offset(pageConf.Offset).Order("dd.mrid ASC").Find(&ddList).Error; err != nil {
		return nil, 0, fmt.Errorf("查询遥脉数据失败: %w", err)
	}

	return ddList, int(total), nil
}

func (r *scadaDdRepository) Add(c *gin.Context, dd tscadadd.TScadaDd) (bool, error) {
	if err := r.db.WithContext(c).Create(&dd).Error; err != nil {
		return false, err
	}
	return true, nil
}

func (r *scadaDdRepository) Update(c *gin.Context, dd tscadadd.TScadaDd) (bool, error) {
	res := r.db.WithContext(c).Model(&tscadadd.TScadaDd{}).Where("mrid = ?", dd.Mrid).Updates(dd)
	if res.Error != nil {
		return false, res.Error
	}
	return true, nil
}

func (r *scadaDdRepository) Delete(c *gin.Context, mrid string) (bool, error) {
	result := r.db.WithContext(c).Where("mrid = ?", mrid).Delete(&tscadadd.TScadaDd{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}

func (r *scadaDdRepository) BatchDelete(c *gin.Context, list []string) (bool, error) {
	result := r.db.WithContext(c).Where("mrid IN (?)", list).Delete(&tscadadd.TScadaDd{})
	if result.Error != nil {
		return false, result.Error
	}
	return true, nil
}
func (r *scadaDdRepository) Page(c *gin.Context, dto scada_api.ScadaYkPageQueryDTO) ([]*scada_api.DdPageVo, int, error) {
	db := r.db.WithContext(c)

	query := db.Table("t_scada_dd AS dd").
		Select("dd.*, equipment.name AS equipment_name").
		Joins("LEFT JOIN t_base_equipment AS equipment ON dd.equipment_mrid = equipment.mrid")

	// 根据 DTO 添加过滤条件
	if dto.StationMrid != "" {
		query = query.Where("dd.station_mrid = ?", dto.StationMrid)
	}

	if dto.EquipmentMrid != "" {
		query = query.Where("dd.equipment_mrid = ?", dto.EquipmentMrid)
	}

	if dto.Type != nil {
		query = query.Where("dd.type = ?", dto.Type)
	}

	if dto.Keyword != "" {
		keyword := "%" + dto.Keyword + "%"
		query = query.Where("(dd.mrid LIKE ? OR dd.name LIKE ? )", keyword, keyword)
	}

	// 获取总数
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	page := int64(1)
	rows := int64(10)
	if dto.Page != nil && *dto.Page > 0 {
		page = *dto.Page
	}
	if dto.Rows != nil && *dto.Rows > 0 {
		rows = *dto.Rows
	}
	offset := (page - 1) * rows

	var results []*scada_api.DdPageVo
	if err := query.Order("dd.mrid DESC").
		Limit(int(rows)).
		Offset(int(offset)).
		Scan(&results).Error; err != nil {
		return nil, 0, err
	}
	if results == nil {
		results = []*scada_api.DdPageVo{}
	}
	return results, int(total), nil
}

func (r *scadaDdRepository) FindByMrid(c *gin.Context, mrid string) (*scada_api.DdPageVo, error) {
	db := r.db.WithContext(c)

	var dd scada_api.DdPageVo
	err := db.Table("t_scada_dd AS dd").
		Select(`dd.*,
			equipment.prefix AS equipment_prefix,
			equipment.name AS equipment_name,
			equipment.description AS equipment_description,
			station.description AS station_description`).
		Joins("LEFT JOIN t_base_station AS station ON dd.station_mrid = station.mrid").
		Joins("LEFT JOIN t_base_equipment AS equipment ON dd.equipment_mrid = equipment.mrid").
		Where("dd.mrid = ?", mrid).
		Scan(&dd)
	if err != nil {
		if errors.Is(err.Error, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err.Error
	}
	return &dd, nil
}
func (r *scadaDdRepository) ListByIds(c *gin.Context, list []string) ([]*tscadadd.TScadaDd, error) {
	var results []*tscadadd.TScadaDd
	if err := r.db.WithContext(c).Model(&tscadadd.TScadaDd{}).Where("mrid IN (?)", list).Find(&results).Error; err != nil {
		return nil, err
	}
	return results, nil
}
func (r *scadaDdRepository) ListLeftJoin(c *gin.Context, mrid string) ([]string, error) {
	var result []string
	if err := r.db.WithContext(c).Table("t_scada_dd").Where("mrid like ?", mrid+":%").Pluck("mrid", &result).Error; err != nil {
		return nil, err
	}
	return result, nil
}
func (r *scadaDdRepository) SaveOrUpdateBatch(c *gin.Context, dds []*tscadadd.TScadaDd) (bool, error) {
	if len(dds) == 0 {
		return true, nil
	}

	tx := r.db.WithContext(c).Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	for _, item := range dds {
		var existing tscadadd.TScadaDd
		result := tx.Where("mrid = ?", item.Mrid).First(&existing)

		if result.Error != nil {
			if errors.Is(result.Error, gorm.ErrRecordNotFound) {
				// Record doesn't exist, create new
				if err := tx.Create(item).Error; err != nil {
					tx.Rollback()
					return false, err
				}
			} else {
				// Other error occurred
				tx.Rollback()
				return false, result.Error
			}
		} else {
			// Record exists, update it
			if err := tx.Model(&existing).Updates(item).Error; err != nil {
				tx.Rollback()
				return false, err
			}
		}
	}

	if err := tx.Commit().Error; err != nil {
		return false, err
	}

	return true, nil
}
